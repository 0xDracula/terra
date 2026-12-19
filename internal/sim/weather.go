package sim

import "github.com/0xDracula/terra/internal/world"

var clouds = world.NewNoise(31)

func (w *World) Cloud(x, y int) float64 {
	t := w.minutes()
	v := clouds.FBM(float64(x)*0.04-t*0.012, float64(y)*0.06+100, 4)
	return smoothstep(0.5, 0.7, v)
}

func smoothstep(e0, e1, x float64) float64 {
	t := min(max((x-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}
