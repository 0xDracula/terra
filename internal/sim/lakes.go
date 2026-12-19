package sim

import "github.com/0xDracula/terra/internal/world"

const minLakeDepth = 0.002

type cell struct {
	i     int
	level float64
}

type minHeap []cell

func (q *minHeap) push(c cell) {
	h := append(*q, c)
	i := len(h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h[p].level <= h[i].level {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
	*q = h
}

func (q *minHeap) pop() cell {
	h := *q
	top := h[0]
	last := len(h) - 1
	h[0] = h[last]
	h = h[:last]
	i := 0
	for {
		l, r, s := 2*i+1, 2*i+2, i
		if l < len(h) && h[l].level < h[s].level {
			s = l
		}
		if r < len(h) && h[r].level < h[s].level {
			s = r
		}
		if s == i {
			break
		}
		h[i], h[s] = h[s], h[i]
		i = s
	}
	*q = h
	return top
}

func FillLakes(hm *world.Heightmap) []float64 {
	depth := make([]float64, len(hm.Data))
	fillLakesInto(hm, depth, make([]float64, len(hm.Data)), make([]bool, len(hm.Data)), &minHeap{})
	return depth
}

func fillLakesInto(hm *world.Heightmap, depth, level []float64, seen []bool, q *minHeap) {
	for i := range seen {
		seen[i] = false
	}
	*q = (*q)[:0]

	for i, h := range hm.Data {
		x, y := i%hm.W, i/hm.W
		edge := x == 0 || y == 0 || x == hm.W-1 || y == hm.H-1
		if h < world.SeaLevel || edge {
			level[i] = h
			seen[i] = true
			q.push(cell{i, h})
		}
	}

	for len(*q) > 0 {
		c := q.pop()
		x, y := c.i%hm.W, c.i/hm.W

		for _, d := range neighbours {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= hm.W || ny >= hm.H {
				continue
			}
			n := ny*hm.W + nx
			if seen[n] {
				continue
			}
			seen[n] = true
			level[n] = max(hm.Data[n], c.level)
			q.push(cell{n, level[n]})
		}
	}

	for i, h := range hm.Data {
		d := level[i] - h
		if h >= world.SeaLevel && d > minLakeDepth {
			depth[i] = d
		} else {
			depth[i] = 0
		}
	}
}
