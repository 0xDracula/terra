package render

import (
	"image/color"

	"github.com/0xDracula/terra/internal/world"
)

func Terrain(hm *world.Heightmap) *Image {
	img := NewImage(hm.W, hm.H)
	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			img.Set(x, y, groundColor(hm.At(x, y)))
		}
	}
	return img
}

func groundColor(h float64) color.RGBA {
	if h < world.SeaLevel {
		depth := (world.SeaLevel - h) / 0.2
		return WaterRamp.At(depth)
	}
	above := (h - world.SeaLevel) / (1 - world.SeaLevel)
	return LandRamp.At(above)
}
