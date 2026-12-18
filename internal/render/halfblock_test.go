package render

import (
	"image/color"
	"testing"
)

func BenchmarkHalfBlock(b *testing.B) {
	img := NewImage(200, 100)
	for i := range img.Pix {
		v := uint8(i % 256)
		img.Pix[i] = color.RGBA{v, v / 2, 255 - v, 255}
	}

	for b.Loop() {
		HalfBlock(img)
	}
}
