package world

import "testing"

func TestGenerateIsDeterministic(t *testing.T) {
	a := Generate(99, 80, 40)
	b := Generate(99, 80, 40)

	for i := range a.Data {
		if a.Data[i] != b.Data[i] {
			t.Fatalf("same seed gave different terrian index %d", i)
		}
	}
}

func TestGenerateFillsZeroToOne(t *testing.T) {
	hm := Generate(5, 80, 40)

	lo, hi := 1.0, 0.0
	for _, v := range hm.Data {
		lo = min(lo, v)
		hi = max(hi, v)
	}
	if lo != 0 || hi != 1 {
		t.Fatalf("heights span %v..%v", lo, hi)
	}
}

func TestGenerateHasLandAndSea(t *testing.T) {
	hm := Generate(5, 80, 40)

	land := 0
	for _, v := range hm.Data {
		if v >= SeaLevel {
			land++
		}
	}

	share := float64(land) / float64(len(hm.Data))
	if share < 0.2 || share > 0.9 {
		t.Fatalf("land covers %.0f%% of the map", share*100)
	}
}
