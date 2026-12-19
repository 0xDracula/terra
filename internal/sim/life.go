package sim

import "github.com/0xDracula/terra/internal/world"

const (
	moistBand = 6.0
	vegGrow   = 0.004
	vegDie    = 0.001
	vegMoist  = 0.08
	vegBandHi = 0.75
	vegWarmUp = 400
)

func (w *World) computeMoisture() {
	hm := w.Terrain
	n := hm.W * hm.H
	if w.Moisture == nil {
		w.Moisture = make([]float64, n)
	}
	m := w.Moisture
	for i := 0; i < n; i++ {
		if hm.Data[i] < world.SeaLevel || w.Lakes[i] > 0 {
			m[i] = 1
		} else {
			m[i] = min(1, w.Flux[i]/moistBand)
		}
	}
	if w.moistBuf == nil {
		w.moistBuf = make([]float64, n)
	}
	for pass := 0; pass < 3; pass++ {
		blur3(hm.W, hm.H, m, w.moistBuf)
	}
}

func (w *World) growVeg() {
	hm := w.Terrain
	for i := range w.Veg {
		h := hm.Data[i]
		if h >= world.SeaLevel && h < vegBandHi && w.Moisture[i] > vegMoist {
			w.Veg[i] = min(1, w.Veg[i]+vegGrow)
		} else {
			w.Veg[i] = max(0, w.Veg[i]-vegDie)
		}
	}
}

func blur3(w, h int, a, tmp []float64) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					sum += a[ny*w+nx]
					n++
				}
			}
			tmp[y*w+x] = sum / n
		}
	}
	copy(a, tmp)
}
