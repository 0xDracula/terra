package sim

import "github.com/0xDracula/terra/internal/world"

const (
	riverStart = 15.0
	riverFull = 60.0
)

func (w *World) River(x, y int) float64 {
	if w.Terrain.At(x, y) < world.SeaLevel {
		return 0
	}
	f := w.Flux[y*w.Terrain.W+x]
	return min(max((f-riverStart)/(riverFull-riverStart), 0), 1)
}
