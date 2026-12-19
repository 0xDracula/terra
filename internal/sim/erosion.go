package sim

import (
	"math"

	"github.com/0xDracula/terra/internal/world"
)

const (
	maxSteps = 70
	capacity = 0.6
	pickUp = 0.1
	maxDig = 0.4
	settle = 0.3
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
			return eroded
		}

		nx, ny, low := lowestNeightbour(hm, x, y)
		if low >= h {
			break
		}

		drop := h - low
		limit := drop * capacity
		if sediment < limit {
			dig := min((limit-sediment)*pickUp, drop*maxDig)
			hm.Set(x, y, h-dig)
			sediment += dig
			eroded += dig
		} else {
			put := (sediment - limit) * settle
			hm.Set(x, y, h+put)
			sediment -= put
		}

		flux[y+hm.W+x]++

		x, y = nx, ny
	}

	hm.Set(x, y, hm.At(x, y)+sediment)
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
