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
