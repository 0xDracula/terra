package render

import (
	"image/color"
	"math"
)

type Sky struct {
	Dir     [3]float64
	Ambient [3]float64
	Light   [3]float64
	DayF    float64
	Night   bool
}

func skyFor(hour float64) Sky {
	a := math.Pi * (hour - 6) / 12
	s := math.Sin(a)
	night := s < 0

	la := a
	if night {
		la = a + math.Pi
	}
	dir := normalize(math.Cos(la), 0.35+0.3*math.Sin(la), math.Max(0.06, 0.95*math.Sin(la)))

	dayF := smoothstep(-0.08, 0.12, s)
	ambient := mixv([3]float64{0.09, 0.11, 0.22}, [3]float64{0.40, 0.45, 0.55}, dayF)

	var light [3]float64
	if night {
		light = scalev([3]float64{0.45, 0.55, 0.8}, 0.35)
	} else {
		light = mixv([3]float64{1, 0.62, 0.38}, [3]float64{1, 0.97, 0.9}, smoothstep(0, 0.6, s))
	}

	return Sky{Dir: dir, Ambient: ambient, Light: light, DayF: dayF, Night: night}
}

func (sk Sky) lit(base color.RGBA, k float64) color.RGBA {
	return color.RGBA{
		R: clamp8(float64(base.R) * (sk.Ambient[0] + sk.Light[0]*k) * 1.15),
		G: clamp8(float64(base.G) * (sk.Ambient[1] + sk.Light[1]*k) * 1.15),
		B: clamp8(float64(base.B) * (sk.Ambient[2] + sk.Light[2]*k) * 1.15),
		A: 255,
	}
}

func mixv(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

func scalev(a [3]float64, k float64) [3]float64 {
	return [3]float64{a[0] * k, a[1] * k, a[2] * k}
}
