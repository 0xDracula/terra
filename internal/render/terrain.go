package render

import (
	"image/color"

	"github.com/0xDracula/terra/internal/world"
)

func Terrain(hm *world.Heightmap) *Image {
	img := NewImage(hm.W, hm.H)
	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			v := uint8(hm.At(x, y) * 255)
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	return img
}
