package sim

import "github.com/0xDracula/terra/internal/world"

const (
	moistBand = 6.0
	vegGrow   = 0.004
	vegDie    = 0.001
	vegMoist  = 0.08
	vegBandHi = 0.75
	vegWarmUp = 400

	fireRate        = 0.00013
	fireVeg         = 0.55
	fireMoist       = 0.22
	fireMoistSpread = 0.30
	fireSpread      = 0.30
	fireBurn        = 0.05
	fireDecay       = 0.03
	scorchFade      = 0.0025
	scorchHold      = 0.4
)

var fireNeighbors = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func (w *World) updateFire() {
	if w.rng.Float64() < fireRate {
		w.tryIgnite()
	}
	if w.burning > 0 {
		w.spreadFire()
	}
	if w.scorched > 0 {
		w.fadeScorch()
	}
}

func (w *World) tryIgnite() {
	hm := w.Terrain
	n := hm.W * hm.H
	for try := 0; try < 8; try++ {
		i := w.rng.IntN(n)
		if w.Fire[i] == 0 && w.Veg[i] > fireVeg && w.Moisture[i] < fireMoist && hm.Data[i] >= world.SeaLevel {
			w.Fire[i] = 1
			w.burning++
			return
		}
	}
}

func (w *World) spreadFire() {
	hm := w.Terrain
	next := w.fireBuf
	copy(next, w.Fire)
	burning := 0
	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			i := y*hm.W + x
			if w.Fire[i] == 0 {
				continue
			}
			if w.Scorch[i] == 0 {
				w.scorched++
			}
			w.Scorch[i] = 1
			w.Veg[i] = max(0, w.Veg[i]-fireBurn)

			nf := w.Fire[i] - fireDecay
			if w.Veg[i] < 0.05 {
				nf = 0
			}
			next[i] = max(0, nf)
			if next[i] > 0 {
				burning++
			}

			if w.Fire[i] < 1 {
				continue
			}
			for _, d := range fireNeighbors {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= hm.W || ny >= hm.H {
					continue
				}
				j := ny*hm.W + nx
				if next[j] == 0 && w.Fire[j] == 0 && w.Veg[j] > fireVeg && w.Moisture[j] < fireMoistSpread {
					if w.rng.Float64() < fireSpread {
						next[j] = 1
						burning++
					}
				}
			}
		}
	}
	copy(w.Fire, next)
	w.burning = burning
}

func (w *World) fadeScorch() {
	left := 0
	for i := range w.Scorch {
		if w.Scorch[i] > 0 {
			w.Scorch[i] = max(0, w.Scorch[i]-scorchFade)
			if w.Scorch[i] > 0 {
				left++
			}
		}
	}
	w.scorched = left
}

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
		if w.Scorch[i] > scorchHold {
			continue
		}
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
