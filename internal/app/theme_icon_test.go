package app

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func testThemeIcon(t *testing.T, source *image.NRGBA) []byte {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatalf("encode test icon: %v", err)
	}
	return encodeThemeIconFrames([]themeIconFrame{{
		width:  source.Bounds().Dx(),
		height: source.Bounds().Dy(),
		data:   encoded.Bytes(),
	}})
}

func testThemeIconFrame(t *testing.T, icon []byte) image.Image {
	t.Helper()
	if len(icon) < 6+16 {
		t.Fatalf("tinted icon is too short: %d", len(icon))
	}
	if got := binary.LittleEndian.Uint16(icon[4:6]); got != 1 {
		t.Fatalf("tinted icon frame count = %d, want 1", got)
	}
	size := binary.LittleEndian.Uint32(icon[6+8 : 6+12])
	offset := binary.LittleEndian.Uint32(icon[6+12 : 6+16])
	decoded, err := png.Decode(bytes.NewReader(icon[offset : offset+size]))
	if err != nil {
		t.Fatalf("decode tinted icon: %v", err)
	}
	return decoded
}

func TestTintThemeICOFollowsAccentAndKeepsShape(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	source.SetNRGBA(0, 0, color.NRGBA{R: 0x52, G: 0x66, B: 0x42, A: 0xFF})
	source.SetNRGBA(1, 0, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF})
	source.SetNRGBA(0, 1, color.NRGBA{})
	source.SetNRGBA(1, 1, color.NRGBA{R: 0x55, G: 0x6B, B: 0x45, A: 0x80})

	const accent = "#247BEB"
	tinted, err := tintThemeICO(testThemeIcon(t, source), accent)
	if err != nil {
		t.Fatalf("tintThemeICO: %v", err)
	}
	frame := testThemeIconFrame(t, tinted)
	if frame.Bounds().Dx() != 2 || frame.Bounds().Dy() != 2 {
		t.Fatalf("tinted frame bounds = %v, want 2x2", frame.Bounds())
	}

	wantColor, err := themeIconColorFromHex(accent)
	if err != nil {
		t.Fatalf("parse accent: %v", err)
	}
	wantR, wantG, wantB := themeIconColorToRGB(wantColor.hue, wantColor.saturation, wantColor.lightness)
	got := color.NRGBAModel.Convert(frame.At(0, 0)).(color.NRGBA)
	if absInt(int(got.R)-int(wantR)) > 1 || absInt(int(got.G)-int(wantG)) > 1 || absInt(int(got.B)-int(wantB)) > 1 {
		t.Fatalf("accent pixel = %v, want #%02X%02X%02X", got, wantR, wantG, wantB)
	}
	if got.A != 0xFF {
		t.Fatalf("accent pixel alpha = %d, want 255", got.A)
	}

	white := color.NRGBAModel.Convert(frame.At(1, 0)).(color.NRGBA)
	if white != (color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}) {
		t.Fatalf("white highlight = %v, want opaque white", white)
	}
	transparent := color.NRGBAModel.Convert(frame.At(0, 1)).(color.NRGBA)
	if transparent.A != 0 {
		t.Fatalf("transparent pixel alpha = %d, want 0", transparent.A)
	}
	partial := color.NRGBAModel.Convert(frame.At(1, 1)).(color.NRGBA)
	if partial.A != 0x80 {
		t.Fatalf("partial pixel alpha = %d, want 128", partial.A)
	}
	if partial.R == 0x55 && partial.G == 0x6B && partial.B == 0x45 {
		t.Fatalf("partial colored pixel was not tinted: %v", partial)
	}
}

func TestTintThemeICORejectsInvalidData(t *testing.T) {
	if _, err := tintThemeICO([]byte("not an icon"), "#247BEB"); err == nil {
		t.Fatal("tintThemeICO accepted invalid ICO data")
	}
	if _, err := tintThemeICO(nil, "#247BEB"); err == nil {
		t.Fatal("tintThemeICO accepted empty ICO data")
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
