package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// neutralShieldPNG generates a minimal 16x16 neutral shield/lock PNG in memory.
func neutralShieldPNG() []byte {
	const size = 16
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	border := color.NRGBA{R: 70, G: 85, B: 105, A: 255}
	fill := color.NRGBA{R: 230, G: 236, B: 245, A: 255}

	for y := 2; y < 14; y++ {
		for x := 3; x < 13; x++ {
			if y == 2 || y == 13 || x == 3 || x == 12 {
				img.Set(x, y, border)
			} else {
				img.Set(x, y, fill)
			}
		}
	}
	// Small keyhole/lock accent in center.
	for y := 6; y <= 10; y++ {
		for x := 7; x <= 8; x++ {
			img.Set(x, y, border)
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
