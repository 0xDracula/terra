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
