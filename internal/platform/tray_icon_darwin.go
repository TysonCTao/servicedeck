//go:build darwin

package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// trayIconSide is the status bar canvas at 2x; AppKit draws it at 22pt.
// trayIconGlyph is the artwork size inside that canvas: menu bar icons read as
// larger than system items when the artwork fills the whole square.
const (
	trayIconSide  = 44
	trayIconGlyph = 30
)

// PrepareTrayIcon downscales the app icon for the macOS menu bar. The embedded
// icon is a 1024px application icon, and the status item would otherwise draw it
// far too large.
func PrepareTrayIcon(icon []byte) []byte {
	if len(icon) == 0 {
		return icon
	}
	source, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		return icon
	}
	if source.Bounds().Dx() <= trayIconSide && source.Bounds().Dy() <= trayIconSide {
		return icon
	}
	scaled := scaleToSquare(source, trayIconGlyph)
	canvas := image.NewNRGBA(image.Rect(0, 0, trayIconSide, trayIconSide))
	offset := (trayIconSide - trayIconGlyph) / 2
	draw.Draw(
		canvas,
		image.Rect(offset, offset, offset+trayIconGlyph, offset+trayIconGlyph),
		scaled,
		image.Point{},
		draw.Over,
	)
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, canvas); err != nil {
		return icon
	}
	return buffer.Bytes()
}

// scaleToSquare box-averages the source into a side-by-side icon, which keeps
// the rounded corners of the artwork smooth enough for a menu bar.
func scaleToSquare(source image.Image, side int) *image.NRGBA {
	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	target := image.NewNRGBA(image.Rect(0, 0, side, side))

	for y := 0; y < side; y++ {
		y0 := bounds.Min.Y + y*height/side
		y1 := bounds.Min.Y + (y+1)*height/side
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < side; x++ {
			x0 := bounds.Min.X + x*width/side
			x1 := bounds.Min.X + (x+1)*width/side
			if x1 <= x0 {
				x1 = x0 + 1
			}

			var red, green, blue, alpha, count uint32
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					pixel := color.NRGBAModel.Convert(source.At(sx, sy)).(color.NRGBA)
					red += uint32(pixel.R)
					green += uint32(pixel.G)
					blue += uint32(pixel.B)
					alpha += uint32(pixel.A)
					count++
				}
			}
			if count == 0 {
				continue
			}
			target.SetNRGBA(x, y, color.NRGBA{
				R: uint8(red / count),
				G: uint8(green / count),
				B: uint8(blue / count),
				A: uint8(alpha / count),
			})
		}
	}
	return target
}
