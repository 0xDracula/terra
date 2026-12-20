package sim

import "math"

const (
	birdArea      = 1200
	minBirds      = 12
	birdSpeed     = 0.07
	birdsPerFlock = 9
	birdSpawn     = 16.0

	birdView   = 24.0
	birdSep    = 8.0
	birdMax    = 0.10
	birdMin    = 0.05
	birdForce  = 0.004
	wSep       = 1.5
	wAli       = 1.0
	wCoh       = 0.9
	wPeak      = 2.5
	peakLook   = 7.0
	peakLo     = 0.58
	peakHi     = 0.78
	roostFloor = 0.05
)

type Bird struct {
	X, Y   float64
	VX, VY float64
	flock  int
}

func (w *World) spawnBirds() {
	hm := w.Terrain
	fw, fh := float64(hm.W), float64(hm.H)
	n := max(minBirds, hm.W*hm.H/birdArea)
	flocks := max(2, n/birdsPerFlock)

	type origin struct{ x, y, vx, vy float64 }
	cs := make([]origin, flocks)
	for f := range cs {
		ang := w.rng.Float64() * 2 * math.Pi
		cs[f] = origin{
			x:  w.rng.Float64() * fw,
			y:  w.rng.Float64() * fh,
			vx: math.Cos(ang) * birdSpeed,
			vy: math.Sin(ang) * birdSpeed,
		}
	}

	w.Birds = make([]Bird, n)
	for i := range w.Birds {
		fi := i * flocks / n
		c := cs[fi]
		w.Birds[i] = Bird{
			X:     math.Mod(c.x+(w.rng.Float64()-0.5)*birdSpawn+fw, fw),
			Y:     math.Mod(c.y+(w.rng.Float64()-0.5)*birdSpawn+fh, fh),
			VX:    c.vx,
			VY:    c.vy,
			flock: fi,
		}
	}
}

func (w *World) flock() {
	n := len(w.Birds)
	if cap(w.birdAX) < n {
		w.birdAX = make([]float64, n)
		w.birdAY = make([]float64, n)
	}
	ax, ay := w.birdAX[:n], w.birdAY[:n]
	fw, fh := float64(w.Terrain.W), float64(w.Terrain.H)
	rest := roostFloor + (1-roostFloor)*w.daylight()
	hi, lo := birdMax*rest, birdMin*rest

	for i := range w.Birds {
		b := w.Birds[i]
		var cohX, cohY, aliX, aliY, sepX, sepY float64
		var cnt, scnt int
		for j := range w.Birds {
			if i == j {
				continue
			}
			o := w.Birds[j]
			dx := wrapDelta(b.X-o.X, fw)
			dy := wrapDelta(b.Y-o.Y, fh)
			d2 := dx*dx + dy*dy
			if d2 == 0 {
				continue
			}
			if d2 < birdSep*birdSep {
				d := math.Sqrt(d2)
				sepX += dx / d
				sepY += dy / d
				scnt++
			}
			if b.flock == o.flock && d2 < birdView*birdView {
				cohX -= dx
				cohY -= dy
				aliX += o.VX
				aliY += o.VY
				cnt++
			}
		}

		var fx, fy float64
		if cnt > 0 {
			sx, sy := steer(cohX, cohY, b.VX, b.VY)
			fx += wCoh * sx
			fy += wCoh * sy
			sx, sy = steer(aliX, aliY, b.VX, b.VY)
			fx += wAli * sx
			fy += wAli * sy
		}
		if scnt > 0 {
			sx, sy := steer(sepX, sepY, b.VX, b.VY)
			fx += wSep * sx
			fy += wSep * sy
		}
		if s := math.Hypot(b.VX, b.VY); s > 1e-9 {
			lx := int(b.X + b.VX/s*peakLook)
			ly := int(b.Y + b.VY/s*peakLook)
			if h := w.heightAt(lx, ly); h > peakLo {
				gx := w.heightAt(lx+1, ly) - w.heightAt(lx-1, ly)
				gy := w.heightAt(lx, ly+1) - w.heightAt(lx, ly-1)
				sx, sy := steer(-gx, -gy, b.VX, b.VY)
				str := smoothstep(peakLo, peakHi, h)
				fx += wPeak * str * sx
				fy += wPeak * str * sy
			}
		}
		ax[i], ay[i] = fx, fy
	}

	for i := range w.Birds {
		b := &w.Birds[i]
		b.VX += ax[i]
		b.VY += ay[i]
		s := math.Hypot(b.VX, b.VY)
		switch {
		case s > hi:
			b.VX, b.VY = b.VX/s*hi, b.VY/s*hi
		case s > 0 && s < lo:
			b.VX, b.VY = b.VX/s*lo, b.VY/s*lo
		}
	}
}

func steer(dx, dy, vx, vy float64) (float64, float64) {
	l := math.Hypot(dx, dy)
	if l == 0 {
		return 0, 0
	}
	sx := dx/l*birdMax - vx
	sy := dy/l*birdMax - vy
	if sl := math.Hypot(sx, sy); sl > birdForce {
		sx, sy = sx/sl*birdForce, sy/sl*birdForce
	}
	return sx, sy
}

func (w *World) heightAt(x, y int) float64 {
	hm := w.Terrain
	if x < 0 {
		x = 0
	} else if x >= hm.W {
		x = hm.W - 1
	}
	if y < 0 {
		y = 0
	} else if y >= hm.H {
		y = hm.H - 1
	}
	return hm.At(x, y)
}

func wrapDelta(d, size float64) float64 {
	if d > size/2 {
		return d - size
	}
	if d < -size/2 {
		return d + size
	}
	return d
}

func (w *World) moveBirds() {
	fw := float64(w.Terrain.W)
	fh := float64(w.Terrain.H)
	for i := range w.Birds {
		b := &w.Birds[i]
		b.X = math.Mod(b.X+b.VX+fw, fw)
		b.Y = math.Mod(b.Y+b.VY+fh, fh)
	}
}
