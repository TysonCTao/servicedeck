//go:build darwin

package platform

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
)

// Dock tiles draw the running application icon from
// NSApplication.applicationIconImage, which Wails fills from
// application.Options.Icon. That bypasses the bundle's .icns, so the artwork is
// padded here instead: macOS application icons carry a margin, and a full-bleed
// source reads noticeably larger than its neighbours in the Dock.
const (
	appIconCanvas = 1024
	appIconInk    = 780 // 76% of the canvas
)

// PrepareAppIcon pads the source artwork so the Dock tile matches the system
// grid. Other platforms return the icon unchanged.
func PrepareAppIcon(icon []byte) []byte {
	if len(icon) == 0 {
		return icon
	}
	source, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		return icon
	}
	scaled := scaleToSquare(source, appIconInk)
	canvas := image.NewNRGBA(image.Rect(0, 0, appIconCanvas, appIconCanvas))
	offset := (appIconCanvas - appIconInk) / 2
	draw.Draw(
		canvas,
		image.Rect(offset, offset, offset+appIconInk, offset+appIconInk),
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
