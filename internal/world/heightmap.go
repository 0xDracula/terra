package world

import "math"

const SeaLevel = 0.36

type Heightmap struct {
	W, H int
	Data []float64
}

func NewHeightmap(w, h int) *Heightmap {
	return &Heightmap{W: w, H: h, Data: make([]float64, w*h)}
}

func (hm *Heightmap) At(x, y int) float64 {
	return hm.Data[y*hm.W+x]
}

func (hm *Heightmap) Set(x, y int, v float64) {
	hm.Data[y*hm.W+x] = v
}

func Generate(seed uint64, w, h int) *Heightmap {
	hm := NewHeightmap(w, h)
	base := NewNoise(seed)
	ridges := NewNoise(seed + 1)
	scale := 4.5 / float64(w)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			nx, ny := float64(x)*scale, float64(y)*scale

			land := base.FBM(nx, ny, 5)
			ridge := 1 - math.Abs(ridges.FBM(nx*0.66+50, ny*0.66+50, 4)*2-1)
			slope := 0.35*(1-float64(y)/float64(h)) - 0.15*float64(x)/float64(w)

			hm.Set(x, y, land*0.75+ridge*ridge*0.35+slope)
		}
	}

	hm.normalize()
	for i, v := range hm.Data {
		hm.Data[i] = math.Pow(v, 1.25)
	}

	return hm
}

func (hm *Heightmap) normalize() {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range hm.Data {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}

	for i, v := range hm.Data {
		hm.Data[i] = (v - lo) / (hi - lo)
	}
}
