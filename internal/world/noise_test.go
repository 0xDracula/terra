package world

import "testing"

func TestNoiseIsDeterministic(t *testing.T) {
	a := NewNoise(42)
	b := NewNoise(42)

	for i := 0; i < 100; i++ {
		x, y := float64(i)*0.37, float64(i)*0.91
		if a.Value(x, y) != b.Value(x, y) {
			t.Fatalf("same seed gave diff values at (%v, %v)", x, y)
		}
	}
}

func TestNoiseStaysInRange(t *testing.T) {
	n := NewNoise(7)

	for y := -50.0; y < 50; y += 0.3 {
		for x := -50.0; x < 50; x+= 0.3 {
			v := n.Value(x, y)
			if v < 0 || v > 1 {
				t.Fatalf("value %v at (%v, %v) is outside 0..1", v, x, y)
			}
		}
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	a := NewNoise(1)
	b := NewNoise(2)

	if a.Value(3.5, 7.25) == b.Value(3.5, 7.25) {
		t.Fatal("different seeds gave same value")
	}
}
