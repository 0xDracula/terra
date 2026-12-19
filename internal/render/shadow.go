package render

import (
	"math"

	"github.com/0xDracula/terra/internal/world"
)

const shadowSteps = 50

func shadows(hm *world.Heightmap, sun [3]float64, relief float64) []float64 {
	lit := make([]float64, len(hm.Data))
	hxy := math.Hypot(sun[0], sun[1])
	if hxy < 1e-6 {
		for i := range lit {
			lit[i] = 1
		}
		return lit
	}

	sx, sy := sun[0]/hxy, sun[1]/hxy
	rise := (sun[2] / hxy) / relief

	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			fx, fy := float64(x), float64(y)
			rayH := surface(hm, x, y)
			lv := 1.0

			for step := 1; step <= shadowSteps; step++ {
				fx += sx
				fy += sy
				rayH += rise
				ix, iy := int(fx+0.5), int(fy+0.5)
				if ix < 0 || iy < 0 || ix >= hm.W || iy >= hm.H {
					break
				}
				if surface(hm, ix, iy) > rayH {
					lv = 0
					break
				}
			}
			lit[y*hm.W+x] = lv
		}
	}
	return boxBlur(hm.W, hm.H, lit)
}

func boxBlur(w, h int, src []float64) []float64 {
	out := make([]float64, len(src))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					sum += src[ny*w+nx]
					n++
				}
			}
			out[y*w+x] = sum / n
		}
	}
	return out
}
