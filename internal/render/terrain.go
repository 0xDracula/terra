package render

import (
	"image/color"
	"math"

	"github.com/0xDracula/terra/internal/sim"
	"github.com/0xDracula/terra/internal/world"
)

var sun = normalize(-0.6, -0.6, 0.55)

const ambient = 0.45

func Terrain(w *sim.World) *Image {
	hm := w.Terrain
	img := NewImage(hm.W, hm.H)
	relief := 0.28 * float64(hm.W)

	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			base := groundColor(hm.At(x, y))
			shade := diffuse(hm, x, y, relief)

			if r := w.River(x, y); r > 0 {
				base = mix(base, River, r)
				shade = mix1(shade, sun[2], r)
			}

			if d := w.Lakes[y*hm.W+x]; d > 0 {
				base = WaterRamp.At(d / 0.12)
				shade = sun[2]
			}

			light := ambient + (1-ambient)*shade
			img.Set(x, y, scale(base, light*1.1))
		}
	}
	return img
}

func mix1(a, b, t float64) float64 {
	return a + (b-a)*t
}

func groundColor(h float64) color.RGBA {
	if h < world.SeaLevel {
		depth := (world.SeaLevel - h) / 0.2
		return WaterRamp.At(depth)
	}
	above := (h - world.SeaLevel) / (1 - world.SeaLevel)
	return LandRamp.At(above)
}

func diffuse(hm *world.Heightmap, x, y int, relief float64) float64 {
	dx := surface(hm, x+1, y) - surface(hm, x-1, y)
	dy := surface(hm, x, y+1) - surface(hm, x, y-1)
	n := normalize(-dx*relief*0.5, -dy*relief*0.5, 1)

	return math.Max(0, n[0]*sun[0]+n[1]*sun[1]+n[2]*sun[2])
}

func surface(hm *world.Heightmap, x, y int) float64 {
	x = min(max(x, 0), hm.W-1)
	y = min(max(y, 0), hm.H-1)
	return math.Max(hm.At(x,y), world.SeaLevel)
}

func normalize(x, y, z float64) [3]float64 {
	l := math.Sqrt(x*x + y*y + z*z)
	return [3]float64{x / l, y / l, z / l}
}

func scale(c color.RGBA, k float64) color.RGBA {
	return color.RGBA{
		R: clamp8(float64(c.R) * k),
		G: clamp8(float64(c.G) * k),
		B: clamp8(float64(c.B) * k),
		A: 255,
	}
}

func clamp8(v float64) uint8 {
	return uint8(math.Min(255, math.Max(0, v)))
}
