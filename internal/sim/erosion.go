package sim

import (
	"math"

	"github.com/0xDracula/terra/internal/world"
)

const (
	maxSteps = 70
	capacity = 0.6
	pickUp = 0.001
	maxDig = 0.007
	settle = 0.3
	pitKeep = 0.1
	delta = 0.5
)

var neighbours = [8][2]int{
	{-1, -1}, {0, -1}, {1, -1},
	{-1, 0}, {1, 0},
	{-1, 1}, {0, 1}, {1, 1},
}

func Drop(hm *world.Heightmap, flux []float64, x, y int) float64 {
	sediment, eroded := 0.0, 0.0

	for step := 0; step < maxSteps; step++ {
		h := hm.At(x, y)
		if h < world.SeaLevel {
			room := max(world.SeaLevel-0.001-h, 0)
			hm.Set(x, y, h+min(sediment*delta, room))
			return eroded
		}

		nx, ny, low := lowestNeightbour(hm, x, y)
		if low >= h {
			break
		}

		drop := h - low
		limit := drop * capacity
		if sediment < limit {
			dig := carve(hm, x, y, min((limit-sediment)*pickUp, drop*maxDig))
			sediment += dig
			eroded += dig
		} else {
			put := (sediment - limit) * settle
			hm.Set(x, y, h+put)
			sediment -= put
		}

		flux[y*hm.W+x]++

		x, y = nx, ny
	}

	hm.Set(x, y, hm.At(x, y)+sediment*pitKeep)
	return eroded
}

func lowestNeightbour(hm *world.Heightmap, x, y int) (int, int, float64) {
	bx, by, low := x, y, math.Inf(1)

	for _, d := range neighbours {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= hm.W || ny >= hm.H {
			continue
		}

		if h := hm.At(nx, ny); h < low {
			bx, by, low = nx, ny, h
		}
	}
	return bx, by, low
}

var brush = [9][3]float64{
	{-1, -1, 0.05}, {0, -1, 0.1}, {1, -1, 0.05},
	{-1, 0, 0.1}, {0, 0, 0.4}, {1, 0, 0.1},
	{-1, 1, 0.05}, {0, 1, 0.1}, {1, 1, 0.05},
}

func carve(hm *world.Heightmap, x, y int, amount float64) float64 {
	taken := 0.0
	for _, b := range brush {
		nx, ny := x+int(b[0]), y+int(b[1])
		if nx < 0 || ny < 0 || nx >= hm.W || ny >= hm.H {
			continue
		}
		h := hm.At(nx, ny)
		if h < world.SeaLevel {
			continue
		}
		dig := amount * b[2]
		hm.Set(nx, ny, h-dig)
		taken += dig
	}
	return taken
}
