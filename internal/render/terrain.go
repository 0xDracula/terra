package render

import (
	"image/color"
	"math"

	"github.com/0xDracula/terra/internal/sim"
	"github.com/0xDracula/terra/internal/world"
)

var (
	ripples   = world.NewNoise(7)
	rainNoise = world.NewNoise(13)
	canopy    = world.NewNoise(71)
)

const (
	shadowEvery = 8
	snowLo      = 0.72
	snowHi      = 0.84
)

type Renderer struct {
	shadow    []float64
	shadowRaw []float64
	cloud     []float64
	shadowAt  int
	w, h      int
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
		n := hm.W * hm.H
		if cap(r.shadow) < n {
			r.shadow = make([]float64, n)
			r.shadowRaw = make([]float64, n)
		}
		r.shadow = r.shadow[:n]
		shadowsInto(hm, sk.Dir, relief, r.shadowRaw[:n], r.shadow)
		r.shadowAt = frame
		r.w, r.h = hm.W, hm.H
	}
	lit := r.shadow
	cloud := r.cloudField(w)
	cloudLit := sk.lit(color.RGBA{R: 255, G: 255, B: 255, A: 255}, sk.Dir[2])
	rainLit := sk.lit(color.RGBA{R: 140, G: 148, B: 160, A: 255}, sk.Dir[2])
	streakLit := sk.lit(color.RGBA{R: 175, G: 224, B: 255, A: 255}, sk.Dir[2])
	offX, offY := int(sk.Dir[0]*6+0.5), int(sk.Dir[1]*6+0.5)
	showAurora := sk.Night && auroraNight(w.Seed, w.Day())
	snowline := snowlineFor(sk.DayF)

	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			h := hm.At(x, y)
			base := groundColor(h)
			shade := diffuse(hm, x, y, relief, sk.Dir)

			if h >= world.SeaLevel {
				dry := (1 - smoothstep(0.08, 0.40, w.Moisture[y*hm.W+x])) * smoothstep(0.64, 0.42, h)
				base = mix(base, Dry, dry*0.55)
			}

			if v := w.Veg[y*hm.W+x]; v > 0 {
				fx, fy := float64(x), float64(y)
				tex := 0.80 + 0.26*canopy.Value(fx*0.3, fy*0.3) + 0.12*canopy.Value(fx*0.9+40, fy*0.9+40)
				base = mix(base, scale(Forest, tex), 0.9*smoothstep(0.25, 0.85, v))
			}

			if h > snowline-0.05 {
				base = mix(base, Snow, smoothstep(snowline-0.05, snowline+0.03, h))
			}

			if s := w.Scorch[y*hm.W+x]; s > 0 {
				base = mix(base, Char, s*0.8)
			}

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

			sx := min(max(x+offX, 0), hm.W-1)
			sy := min(max(y+offY, 0), hm.H-1)
			cloudShadow := cloud[sy*hm.W+sx]
			col := sk.lit(base, shade*lit[y*hm.W+x]*(1-0.45*cloudShadow))

			if cl := cloud[y*hm.W+x]; cl > 0 {
				dense := smoothstep(0.55, 0.85, cl)
				col = mix(col, mix(cloudLit, rainLit, dense), 0.72*cl)
				if dense > 0.1 && rainNoise.Value(float64(x)*0.8, float64(y)*0.3-t*0.5) > 0.7 {
					col = mix(col, streakLit, 0.5*dense)
				}
			}
			if f := w.Fire[y*hm.W+x]; f > 0 {
				flick := 0.82 + 0.18*ripples.Value(float64(x)*0.7+t*0.2, float64(y)*0.7+t*0.1)
				col = addc(col, scale(Ember, smoothstep(0, 0.5, f)*flick))
			}
			if showAurora {
				col = aurora(col, x, y, hm.H, t, sk, cloud[y*hm.W+x])
			}
			img.Set(x, y, col)
		}
	}

	if bf := 0.9 * sk.DayF; bf > 0.02 {
		for i := range w.Birds {
			b := w.Birds[i]
			fx, fy := 1.0, 0.0
			if s := math.Hypot(b.VX, b.VY); s > 1e-9 {
				fx, fy = b.VX/s, b.VY/s
			}
			px, py := -fy, fx
			bx, by := int(b.X), int(b.Y)
			for _, c := range birdShape {
				sx := bx + int(math.Round(c[0]*fx+c[1]*px))
				sy := by + int(math.Round(c[0]*fy+c[1]*py))
				if sx < 0 || sy < 0 || sx >= hm.W || sy >= hm.H {
					continue
				}
				img.Set(sx, sy, mix(img.At(sx, sy), Bird, bf))
			}
		}
	}
	return img
}

var birdShape = [6][2]float64{{0, 0}, {1.2, 0}, {-0.3, 0.8}, {-0.9, 1.6}, {-0.3, -0.8}, {-0.9, -1.6}}

func snowlineFor(dayF float64) float64 {
	return snowHi - (snowHi-snowLo)*(1-dayF)
}

func (r *Renderer) cloudField(w *sim.World) []float64 {
	hm := w.Terrain
	n := hm.W * hm.H
	if cap(r.cloud) < n {
		r.cloud = make([]float64, n)
	}
	f := r.cloud[:n]
	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			f[y*hm.W+x] = w.Cloud(x, y)
		}
	}
	return f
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
	return math.Max(hm.At(x, y), world.SeaLevel)
}

func normalize(x, y, z float64) [3]float64 {
	l := math.Sqrt(x*x + y*y + z*z)
	return [3]float64{x / l, y / l, z / l}
}

func addc(a, b color.RGBA) color.RGBA {
	return color.RGBA{
		R: clamp8(float64(a.R) + float64(b.R)),
		G: clamp8(float64(a.G) + float64(b.G)),
		B: clamp8(float64(a.B) + float64(b.B)),
		A: 255,
	}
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
