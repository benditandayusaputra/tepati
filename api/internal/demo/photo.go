package demo

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

const photoSize = 96

var (
	paperColor = color.RGBA{R: 0xF1, G: 0xF4, B: 0xF9, A: 0xFF}
	breadColor = color.RGBA{R: 0xF2, G: 0xC1, B: 0x4E, A: 0xFF}
)

func evidencePhoto() []byte {
	canvas := image.NewRGBA(image.Rect(0, 0, photoSize, photoSize))
	for y := range photoSize {
		for x := range photoSize {
			canvas.Set(x, y, colorAt(x, y))
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, canvas); err != nil {
		return nil
	}
	return encoded.Bytes()
}

func colorAt(x, y int) color.Color {
	margin := photoSize / 4
	if x > margin && x < photoSize-margin && y > margin && y < photoSize-margin {
		return breadColor
	}
	return paperColor
}
