package sim

import (
	"testing"

	"github.com/0xDracula/terra/internal/world"
)

func TestDropLowersTheHilltop(t *testing.T) {
	hm := world.Generate(3, 60, 40)
	x, y := heighest(hm)
	before := hm.At(x, y)

	Drop(hm, make([]float64, len(hm.Data)), x, y)

	if hm.At(x, y) >= before {
		t.Fatalf("hilltop went from %v to %v, should be lower", before, hm.At(x, y))
	}
}

func TestDropNeverCreatesMaterial(t *testing.T) {
	hm := world.Generate(3, 60, 40)
	flux := make([]float64, len(hm.Data))
	before := total(hm)

	for y := 0; y < hm.H; y +=3 {
		for x := 0; x < hm.W; x+= 3 {
			Drop(hm, flux, x, y)
		}
	}

	if after := total(hm); after > before+1e-9 {
		t.Fatalf("material grew from %v to %v", before, after)
	}
}

func heighest(hm *world.Heightmap) (int, int) {
	bx, by := 0, 0
	for y := 0; y < hm.H; y++ {
		for x := 0; x < hm.W; x++ {
			if hm.At(x, y) > hm.At(bx, by) {
				bx, by = x, y
			}
		}
	}
	return bx, by
}

func total(hm *world.Heightmap) float64 {
	sum := 0.0
	for _, v := range hm.Data {
		sum += v
	}
	return sum
}
