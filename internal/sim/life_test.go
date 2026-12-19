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

func TestFireAndScorchStayInRange(t *testing.T) {
	w := New(7, 120, 80)
	for range 6000 {
		w.Step()
		for i := range w.Fire {
			if w.Fire[i] < 0 || w.Fire[i] > 1 {
				t.Fatalf("fire %.3f at cell %d is out of range", w.Fire[i], i)
			}
			if w.Scorch[i] < 0 || w.Scorch[i] > 1 {
				t.Fatalf("scorch %.3f at cell %d is out of range", w.Scorch[i], i)
			}
		}
	}
}

func TestFireIsDeterministic(t *testing.T) {
	a := New(7, 110, 70)
	b := New(7, 110, 70)
	for range 6000 {
		a.Step()
		b.Step()
	}
	for i := range a.Fire {
		if a.Fire[i] != b.Fire[i] || a.Scorch[i] != b.Scorch[i] {
			t.Fatalf("fire diverged at cell %d: fire %v/%v scorch %v/%v",
				i, a.Fire[i], b.Fire[i], a.Scorch[i], b.Scorch[i])
		}
	}
}

func TestVegetationStableOver10kTicks(t *testing.T) {
	w := New(1312, 140, 90)

	land := 0
	for i := range w.Veg {
		if w.Terrain.Data[i] >= world.SeaLevel {
			land++
		}
	}
	cover := func() float64 {
		veg := 0
		for i, v := range w.Veg {
			if w.Terrain.Data[i] >= world.SeaLevel && v > 0.5 {
				veg++
			}
		}
		return float64(veg) / float64(land)
	}

	lo, hi := 1.0, 0.0
	for tick := 1; tick <= 10000; tick++ {
		w.Step()
		if tick%250 == 0 && tick >= 1000 {
			c := cover()
			lo = min(lo, c)
			hi = max(hi, c)
		}
	}

	if lo < 0.30 {
		t.Fatalf("vegetation collapsed to %.0f%% coverage over 10k ticks", lo*100)
	}
	if hi > 0.95 {
		t.Fatalf("vegetation overgrew to %.0f%% coverage over 10k ticks", hi*100)
	}
}

func TestWildfireScarsThenHeals(t *testing.T) {
	w := New(7, 120, 80)

	burned := -1
	for tick := 0; tick < 20000 && burned < 0; tick++ {
		w.Step()
		for i, f := range w.Fire {
			if f > 0 {
				burned = i
				break
			}
		}
	}
	if burned < 0 {
		t.Fatal("no wildfire started within 20000 ticks")
	}

	for w.Fire[burned] > 0 {
		w.Step()
	}
	if w.Scorch[burned] == 0 {
		t.Fatalf("burnt cell %d left no scorch", burned)
	}
	if w.Veg[burned] > 0.1 {
		t.Fatalf("burnt cell %d kept vegetation %.2f", burned, w.Veg[burned])
	}

	healed := false
	for tick := 0; tick < 2000; tick++ {
		w.Step()
		if w.Scorch[burned] == 0 {
			healed = true
			break
		}
	}
	if !healed {
		t.Fatal("burn scar never healed")
	}
}
