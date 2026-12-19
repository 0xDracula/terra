package sim

import (
	"container/heap"

	"github.com/0xDracula/terra/internal/world"
)

const minLakeDepth = 0.002

type cell struct {
	i     int
	level float64
}

type queue []cell

func (q queue) Len() int           { return len(q) }
func (q queue) Less(a, b int) bool { return q[a].level < q[b].level }
func (q queue) Swap(a, b int)      { q[a], q[b] = q[b], q[a] }
func (q *queue) Push(c any)        { *q = append(*q, c.(cell)) }

func (q *queue) Pop() any {
	old := *q
	c := old[len(old)-1]
	*q = old[:len(old)-1]
	return c
}

func FillLakes(hm *world.Heightmap) []float64 {
	level := make([]float64, len(hm.Data))
	seen := make([]bool, len(hm.Data))
	q := &queue{}

	for i, h := range hm.Data {
		x, y := i%hm.W, i/hm.W
		edge := x == 0 || y == 0 || x == hm.W-1 || y == hm.H-1
		if h < world.SeaLevel || edge {
			level[i] = h
			seen[i] = true
			heap.Push(q, cell{i, h})
		}
	}

	for q.Len() > 0 {
		c := heap.Pop(q).(cell)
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
			heap.Push(q, cell{n, level[n]})
		}
	}

	depth := make([]float64, len(hm.Data))
	for i, h := range hm.Data {
		if d := level[i] - h; h >= world.SeaLevel && d > minLakeDepth {
			depth[i] = d
		}
	}
	return depth
}
