package sim

import "testing"

func TestCloudCoverInRange(t *testing.T) {
	w := New(5, 60, 40)

	for y := 0; y < w.Terrain.H; y++ {
		for x := 0; x < w.Terrain.W; x++ {
			if c := w.Cloud(x, y); c < 0 || c > 1 {
				t.Fatalf("cloud %.3f at %d,%d is out of range", c, x, y)
			}
		}
	}
}

func TestCloudsGateTheRain(t *testing.T) {
	gated := New(7, 120, 80)
	open := New(7, 120, 80)
	gated.Eroded, open.Eroded = 0, 0

	for range 400 {
		gated.Step()
		open.rain(false)
	}

	if gated.Eroded >= open.Eroded {
		t.Fatalf("cloud-gated erosion %.3f is not below raining everywhere %.3f", gated.Eroded, open.Eroded)
	}
}

func TestCloudsDriftOverTime(t *testing.T) {
	w := New(5, 60, 40)
	sum := func() float64 {
		s := 0.0
		for y := 0; y < w.Terrain.H; y++ {
			for x := 0; x < w.Terrain.W; x++ {
				s += w.Cloud(x, y)
			}
		}
		return s
	}

	before := sum()
	w.ticks = ticksPerDay / 6
	if after := sum(); after == before {
		t.Fatal("cloud field did not drift as time passed")
	}
}
