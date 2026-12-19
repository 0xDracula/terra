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

func TestVegGrowsOnSuitableLandOnly(t *testing.T) {
	w := New(42, 120, 80)

	var grown int
	for i, v := range w.Veg {
		if v < 0 || v > 1 {
			t.Fatalf("veg %.3f at cell %d is out of range", v, i)
		}
		h := w.Terrain.Data[i]
		if h < world.SeaLevel && v != 0 {
			t.Fatalf("veg %.3f on water at cell %d", v, i)
		}
		if h >= vegBandHi && v != 0 {
			t.Fatalf("veg %.3f above the growth band at cell %d", v, i)
		}
		if v > 0.5 {
			grown++
		}
	}
	if grown == 0 {
		t.Fatal("expected vegetation on suitable land after warm-up")
	}
}

func TestVegIsDeterministic(t *testing.T) {
	a := New(7, 100, 70)
	b := New(7, 100, 70)
	for range 500 {
		a.Step()
		b.Step()
	}
	for i := range a.Veg {
		if a.Veg[i] != b.Veg[i] {
			t.Fatalf("veg diverged at cell %d: %v vs %v", i, a.Veg[i], b.Veg[i])
		}
	}
}
