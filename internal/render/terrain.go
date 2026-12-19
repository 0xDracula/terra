package render

import (
	"image/color"
	"math"

	"github.com/0xDracula/terra/internal/sim"
	"github.com/0xDracula/terra/internal/world"
)

var ripples = world.NewNoise(7)

const shadowEvery = 8

type Renderer struct {
	shadow   []float64
	shadowAt int
	w, h     int
}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Terrain(w *sim.World, frame int) *Image {
	hm := w.Terrain
	img := NewImage(hm.W, hm.H)
	relief := 0.28 * float64(hm.W)
	t := float64(frame)
	sk := skyFor(w.Hour())

	if r.shadow == nil || r.w != hm.W || r.h != hm.H || frame-r.shadowAt >= shadowEvery {
		r.shadow = shadows(hm, sk.Dir, relief)
		r.shadowAt = frame
		r.w, r.h = hm.W, hm.H
	}
	lit := r.shadow
	cloudLit := sk.lit(color.RGBA{R: 255, G: 255, B: 255, A: 255}, sk.Dir[2])

	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			base := groundColor(hm.At(x, y))
			shade := diffuse(hm, x, y, relief, sk.Dir)

			if r := w.River(x, y); r > 0 {
				base = mix(base, River, r)
				shade = mix1(shade, sk.Dir[2], r)
			}

			if d := w.Lakes[y*hm.W+x]; d > 0 {
				base = WaterRamp.At(d / 0.12)
				shade = sk.Dir[2]
			}

			if isWater(w, x, y) {
				if onShore(w, x, y) {
					base = mix(base, Foam, 0.3+0.2*math.Sin(t*0.06+float64(x+y)*0.5))
				}
				wave := ripples.Value(float64(x)*0.35+t*0.015, float64(y)*0.6+t*0.01)
				base = scale(base, 1+(wave-0.5)*0.12)
			}

			col := sk.lit(base, shade*lit[y*hm.W+x])
			if cl := w.Cloud(x, y); cl > 0 {
				col = mix(col, cloudLit, 0.72*cl)
			}
			img.Set(x, y, col)
		}
	}
	return img
}

func mix1(a, b, t float64) float64 {
	return a + (b-a)*t
}

func smoothstep(e0, e1, x float64) float64 {
	t := math.Min(1, math.Max(0, (x-e0)/(e1-e0)))
	return t * t * (3 - 2*t)
}

func isWater(w *sim.World, x, y int) bool {
	return w.Terrain.At(x, y) < world.SeaLevel || w.Lakes[y*w.Terrain.W+x] > 0
}

func onShore(w *sim.World, x, y int) bool {
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.Terrain.W || ny >= w.Terrain.H {
			continue
		}
		if !isWater(w, nx, ny) {
			return true
		}
	}
	return false
}

func groundColor(h float64) color.RGBA {
	if h < world.SeaLevel {
		depth := (world.SeaLevel - h) / 0.2
		return WaterRamp.At(depth)
	}
	above := (h - world.SeaLevel) / (1 - world.SeaLevel)
	return LandRamp.At(above)
}

func diffuse(hm *world.Heightmap, x, y int, relief float64, sun [3]float64) float64 {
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
