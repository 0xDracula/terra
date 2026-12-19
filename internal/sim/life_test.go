package sim

import (
	"testing"

	"github.com/0xDracula/terra/internal/world"
)

func TestMoistureInRange(t *testing.T) {
	w := New(42, 120, 80)
	for range 200 {
		w.Step()
	}

	for i, m := range w.Moisture {
		if m < 0 || m > 1 {
			t.Fatalf("moisture %.3f at cell %d is out of range", m, i)
		}
	}
}

func TestLandIsDrierThanWater(t *testing.T) {
	w := New(42, 120, 80)
	for range 200 {
		w.Step()
	}

	var seaSum, seaN, landSum, landN float64
	for i, m := range w.Moisture {
		if w.Terrain.Data[i] < world.SeaLevel {
			seaSum += m
			seaN++
		} else {
			landSum += m
			landN++
		}
	}
	if seaN == 0 || landN == 0 {
		t.Fatal("expected both sea and land cells")
	}
	if seaSum/seaN <= landSum/landN {
		t.Fatalf("sea moisture %.3f is not above land %.3f", seaSum/seaN, landSum/landN)
	}
}
