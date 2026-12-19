package sim

import "testing"

func TestFluxGathersIntoChannels(t *testing.T) {
	w := New(3, 120, 80)
	for range 300 {
		w.Step()
	}

	peak, sum := 0.0, 0.0
	for _, f := range w.Flux {
		peak = max(peak, f)
		sum += f
	}
	mean := sum / float64(len(w.Flux))

	if peak < 20*mean {
		t.Fatalf("busiest cell has %.1f flow, mean is %.2f: water isn't gathering", peak, mean)
	}
}

func TestStepIsDeterministic(t *testing.T) {
	a := New(42, 100, 60)
	b := New(42, 100, 60)

	for range 200 {
		a.Step()
		b.Step()
	}

	for i := range a.Terrain.Data {
		if a.Terrain.Data[i] != b.Terrain.Data[i] {
			t.Fatalf("worlds with the same seed differ at cell %d", i)
		}
	}
}
