package sim

import (
	"math/rand/v2"

	"github.com/0xDracula/terra/internal/world"
)

const (
	fluxFade    = 0.985
	warmUpTicks = 6000
	lakeEvery   = 30
	moistEvery  = 15
	cloudRain   = 0.3
	rainLeak    = 0.25
)

type World struct {
	Terrain  *world.Heightmap
	Flux     []float64
	Lakes    []float64
	Moisture []float64
	Veg      []float64
	Fire     []float64
	Scorch   []float64
	Birds    []Bird
	Eroded   float64
	Seed     uint64

	fireBuf   []float64
	moistBuf  []float64
	lakeLevel []float64
	lakeSeen  []bool
	lakeHeap  minHeap
	birdAX    []float64
	birdAY    []float64
	burning   int
	scorched  int
	rng       *rand.Rand
	ticks     int
}

func (w *World) refillLakes() {
	hm := w.Terrain
	n := len(hm.Data)
	if w.Lakes == nil || len(w.Lakes) != n {
		w.Lakes = make([]float64, n)
		w.lakeLevel = make([]float64, n)
		w.lakeSeen = make([]bool, n)
	}
	fillLakesInto(hm, w.Lakes, w.lakeLevel, w.lakeSeen, &w.lakeHeap)
}

func New(seed uint64, w, h int) *World {
	wd := &World{
		Terrain: world.Generate(seed, w, h),
		Flux:    make([]float64, w*h),
		Seed:    seed,
		rng:     rand.New(rand.NewPCG(seed, 0x7e77a)),
	}

	for range warmUpTicks {
		wd.rain(false)
	}
	wd.Eroded = 0
	wd.refillLakes()
	wd.computeMoisture()

	wd.Veg = make([]float64, w*h)
	wd.Fire = make([]float64, w*h)
	wd.Scorch = make([]float64, w*h)
	wd.fireBuf = make([]float64, w*h)
	for range vegWarmUp {
		wd.growVeg()
	}
	wd.spawnBirds()

	return wd
}

func (w *World) Step() {
	w.rain(true)

	w.ticks++
	if w.ticks%lakeEvery == 0 {
		w.refillLakes()
	}
	if w.ticks%moistEvery == 0 {
		w.computeMoisture()
	}
	w.growVeg()
	w.updateFire()
	w.flock()
	w.moveBirds()
}

func (w *World) rain(underClouds bool) {
	for i := range w.Flux {
		w.Flux[i] *= fluxFade
	}

	drops := max(1, w.Terrain.W*w.Terrain.H/250)
	for range drops {
		x := w.rng.IntN(w.Terrain.W)
		y := w.rng.IntN(w.Terrain.H)
		if underClouds && w.Cloud(x, y) <= cloudRain && w.rng.Float64() > rainLeak {
			continue
		}
		w.Eroded += Drop(w.Terrain, w.Flux, x, y)
	}
}
