package sim

import (
	"math"
	"testing"
)

func meanBirdSpeed(w *World) float64 {
	var sum float64
	for _, b := range w.Birds {
		sum += math.Hypot(b.VX, b.VY)
	}
	return sum / float64(len(w.Birds))
}

func TestBirdsSpawn(t *testing.T) {
	w := New(1, 80, 60)
	if len(w.Birds) < minBirds {
		t.Fatalf("spawned %d birds, want at least %d", len(w.Birds), minBirds)
	}
}

func TestBirdsAreDeterministic(t *testing.T) {
	a := New(42, 80, 60)
	b := New(42, 80, 60)
	for range 500 {
		a.Step()
		b.Step()
	}
	for i := range a.Birds {
		if a.Birds[i] != b.Birds[i] {
			t.Fatalf("bird %d diverged: %+v vs %+v", i, a.Birds[i], b.Birds[i])
		}
	}
}

func TestBirdsRoostAtNight(t *testing.T) {
	day := New(3, 64, 48)
	for range 7200 {
		day.Step()
	}
	night := New(3, 64, 48)
	for range 21600 {
		night.Step()
	}
	ds, ns := meanBirdSpeed(day), meanBirdSpeed(night)
	if ns > ds*0.4 {
		t.Fatalf("birds not roosting: night speed %.4f vs day %.4f (hour %.1f vs %.1f)", ns, ds, night.Hour(), day.Hour())
	}
}

func TestBirdsStayInBounds(t *testing.T) {
	w := New(7, 100, 70)
	fw, fh := float64(w.Terrain.W), float64(w.Terrain.H)
	for range 2000 {
		w.Step()
		for i, b := range w.Birds {
			if b.X < 0 || b.X >= fw || b.Y < 0 || b.Y >= fh {
				t.Fatalf("bird %d out of bounds: (%g, %g)", i, b.X, b.Y)
			}
		}
	}
}
