package sim

import "math"

const (
	birdArea  = 1200
	minBirds  = 12
	birdSpeed = 0.07
)

type Bird struct {
	X, Y   float64
	VX, VY float64
}

func (w *World) spawnBirds() {
	hm := w.Terrain
	n := max(minBirds, hm.W*hm.H/birdArea)
	w.Birds = make([]Bird, n)
	for i := range w.Birds {
		ang := w.rng.Float64() * 2 * math.Pi
		w.Birds[i] = Bird{
			X:  w.rng.Float64() * float64(hm.W),
			Y:  w.rng.Float64() * float64(hm.H),
			VX: math.Cos(ang) * birdSpeed,
			VY: math.Sin(ang) * birdSpeed,
		}
	}
}

func (w *World) moveBirds() {
	fw := float64(w.Terrain.W)
	fh := float64(w.Terrain.H)
	for i := range w.Birds {
		b := &w.Birds[i]
		b.X = math.Mod(b.X+b.VX+fw, fw)
		b.Y = math.Mod(b.Y+b.VY+fh, fh)
	}
}
