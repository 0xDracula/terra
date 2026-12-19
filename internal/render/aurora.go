package render

import (
	"image/color"
	"math"

	"github.com/0xDracula/terra/internal/world"
)

var auroraNoise = world.NewNoise(53)

func auroraNight(seed uint64, day int) bool {
	h := (seed + uint64(day)*0x9E3779B1) * 0xC2B2AE35
	h ^= h >> 15
	return h%100 < 40
}

func aurora(col color.RGBA, x, y, h int, t float64, sky Sky, cloud float64) color.RGBA {
	band := 1 - float64(y)/float64(h)
	wave := 0.5 + 0.5*math.Sin(float64(x)*0.08+t*0.05+auroraNoise.Value(float64(x)*0.05, t*0.02)*3)
	a := (1 - sky.DayF) * (1 - cloud) * band * wave * 0.4

	return color.RGBA{
		R: clamp8(float64(col.R) + a*40),
		G: clamp8(float64(col.G) + a*130),
		B: clamp8(float64(col.B) + a*85),
		A: 255,
	}
}
