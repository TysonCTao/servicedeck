package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
)

// The app icon artwork was originally colored for the default accent. Shifting
// its hue/saturation/lightness relative to that accent gives every theme the
// same shading and white highlights without keeping a separate icon per theme.
const defaultThemeIconAccent = "#526642"

type themeIconColor struct {
	hue        float64
	saturation float64
	lightness  float64
}

type themeIconFrame struct {
	width  int
	height int
	data   []byte
}

// tintThemeICO recolors every PNG frame of an ICO container to match accentHex.
// The ICO wrapper is kept so Windows can still pick the right frame for tray,
// taskbar, title-bar and high-DPI sizes.
func tintThemeICO(icon []byte, accentHex string) ([]byte, error) {
	accent, err := themeIconColorFromHex(accentHex)
	if err != nil {
		return nil, err
	}
	base, err := themeIconColorFromHex(defaultThemeIconAccent)
	if err != nil {
		return nil, err
	}

	if len(icon) < 6 || binary.LittleEndian.Uint16(icon[0:2]) != 0 || binary.LittleEndian.Uint16(icon[2:4]) != 1 {
		return nil, errors.New("invalid theme icon: not an ICO file")
	}
	count := int(binary.LittleEndian.Uint16(icon[4:6]))
	if count == 0 || len(icon) < 6+count*16 {
		return nil, errors.New("invalid theme icon: empty ICO directory")
	}

	frames := make([]themeIconFrame, 0, count)
	for index := 0; index < count; index++ {
		entry := icon[6+index*16 : 6+(index+1)*16]
		width := int(entry[0])
		if width == 0 {
			width = 256
		}
		height := int(entry[1])
		if height == 0 {
			height = 256
		}
		size := binary.LittleEndian.Uint32(entry[8:12])
		offset := binary.LittleEndian.Uint32(entry[12:16])
		if size == 0 || uint64(offset)+uint64(size) > uint64(len(icon)) {
			return nil, fmt.Errorf("invalid theme icon: frame %d is outside the file", index)
		}
		raw := icon[offset : offset+size]
		if len(raw) < 4 || !bytes.Equal(raw[:4], []byte("\x89PNG")) {
			return nil, fmt.Errorf("invalid theme icon: frame %d is not PNG", index)
		}
		source, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("decode theme icon frame %d: %w", index, err)
		}
		tinted := tintThemeIconImage(source, accent, base)

		var encoded bytes.Buffer
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		if err := encoder.Encode(&encoded, tinted); err != nil {
			return nil, fmt.Errorf("encode theme icon frame %d: %w", index, err)
		}
		frames = append(frames, themeIconFrame{width: width, height: height, data: encoded.Bytes()})
	}
	return encodeThemeIconFrames(frames), nil
}

func tintThemeIconImage(source image.Image, accent, base themeIconColor) *image.NRGBA {
	bounds := source.Bounds()
	tinted := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			pixel := color.NRGBAModel.Convert(source.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			tinted.SetNRGBA(x, y, tintThemeIconPixel(pixel, accent, base))
		}
	}
	return tinted
}

func tintThemeIconPixel(pixel color.NRGBA, accent, base themeIconColor) color.NRGBA {
	if pixel.A == 0 {
		return color.NRGBA{}
	}
	source := rgbToThemeIconColor(pixel.R, pixel.G, pixel.B)
	// The small near-white highlights have no meaningful hue; leave them white.
	if source.saturation < 0.05 {
		return pixel
	}
	hue := math.Mod(source.hue+accent.hue-base.hue+360, 360)
	saturation := clampUnit(source.saturation * accent.saturation / base.saturation)
	lightness := clampUnit(source.lightness + accent.lightness - base.lightness)
	red, green, blue := themeIconColorToRGB(hue, saturation, lightness)
	return color.NRGBA{R: red, G: green, B: blue, A: pixel.A}
}

func themeIconColorFromHex(value string) (themeIconColor, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 {
		return themeIconColor{}, fmt.Errorf("invalid theme accent %q", value)
	}
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return themeIconColor{}, fmt.Errorf("invalid theme accent %q: %w", value, err)
	}
	return rgbToThemeIconColor(uint8(parsed>>16), uint8(parsed>>8), uint8(parsed)), nil
}

func rgbToThemeIconColor(red, green, blue uint8) themeIconColor {
	r := float64(red) / 255
	g := float64(green) / 255
	b := float64(blue) / 255
	maximum := math.Max(r, math.Max(g, b))
	minimum := math.Min(r, math.Min(g, b))
	lightness := (maximum + minimum) / 2
	if maximum == minimum {
		return themeIconColor{lightness: lightness}
	}
	delta := maximum - minimum
	saturation := delta / (1 - math.Abs(2*lightness-1))
	var hue float64
	switch maximum {
	case r:
		hue = math.Mod((g-b)/delta, 6)
	case g:
		hue = (b-r)/delta + 2
	default:
		hue = (r-g)/delta + 4
	}
	hue *= 60
	if hue < 0 {
		hue += 360
	}
	return themeIconColor{hue: hue, saturation: saturation, lightness: lightness}
}

func themeIconColorToRGB(hue, saturation, lightness float64) (uint8, uint8, uint8) {
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	segment := math.Mod(hue/60, 6)
	secondary := chroma * (1 - math.Abs(math.Mod(segment, 2)-1))
	var red, green, blue float64
	switch {
	case segment < 1:
		red, green = chroma, secondary
	case segment < 2:
		red, green = secondary, chroma
	case segment < 3:
		green, blue = chroma, secondary
	case segment < 4:
		green, blue = secondary, chroma
	case segment < 5:
		red, blue = secondary, chroma
	default:
		red, blue = chroma, secondary
	}
	match := lightness - chroma/2
	return channelByte(red + match), channelByte(green + match), channelByte(blue + match)
}

func channelByte(value float64) uint8 {
	return uint8(math.Round(math.Max(0, math.Min(1, value)) * 255))
}

func clampUnit(value float64) float64 {
	return math.Max(0, math.Min(1, value))
}

func encodeThemeIconFrames(frames []themeIconFrame) []byte {
	headerSize := 6 + len(frames)*16
	totalSize := headerSize
	for _, frame := range frames {
		totalSize += len(frame.data)
	}
	output := make([]byte, 0, totalSize)
	output = binary.LittleEndian.AppendUint16(output, 0)
	output = binary.LittleEndian.AppendUint16(output, 1)
	output = binary.LittleEndian.AppendUint16(output, uint16(len(frames)))
	offset := uint32(headerSize)
	for _, frame := range frames {
		output = append(output, iconDimensionByte(frame.width), iconDimensionByte(frame.height), 0, 0)
		output = binary.LittleEndian.AppendUint16(output, 1)
		output = binary.LittleEndian.AppendUint16(output, 32)
		output = binary.LittleEndian.AppendUint32(output, uint32(len(frame.data)))
		output = binary.LittleEndian.AppendUint32(output, offset)
		offset += uint32(len(frame.data))
	}
	for _, frame := range frames {
		output = append(output, frame.data...)
	}
	return output
}

func iconDimensionByte(size int) byte {
	if size >= 256 {
		return 0
	}
	return byte(size)
}
