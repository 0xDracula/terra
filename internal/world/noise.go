package world

import "math"

type Noise struct {
	seed uint64
}

func NewNoise(seed uint64) Noise {
	return Noise{seed: seed}
}

func (n Noise) FBM(x, y float64, octaves int) float64 {
	sum, amp, freq, total := 0.0, 0.5, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * n.Value(x*freq, y*freq)
		total += amp
		amp *= 0.5
		freq *= 2
	}
	return sum / total
}

func (n Noise) hash(x, y int) float64 {
	h := n.seed ^ uint64(x)*0x9E3779B97F4A7C15 ^ uint64(y)^0xC2B2AE3D27D4EB4F
	h ^= h >> 33
	h *= 0xFF51AFD7ED558CCD
	h ^= h >> 33
	h *= 0xC4CEB9FE1A85EC53
	h ^= h >> 33
	return float64(h>>11) / (1 << 53)
}

func (n Noise) Value(x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	ix, iy := int(x0), int(y0)
	fx, fy := smooth(x-x0), smooth(y-y0)

	a := n.hash(ix, iy)
	b := n.hash(ix+1, iy)
	c := n.hash(ix, iy+1)
	d := n.hash(ix+1, iy+1)

	return lerp(lerp(a, b, fx), lerp(c, d, fx), fy)
}

func smooth(t float64) float64 {
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
