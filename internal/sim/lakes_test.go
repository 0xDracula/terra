package sim

import (
	"testing"

	"github.com/0xDracula/terra/internal/world"
)

func TestBowlFillsToItsRim(t *testing.T) {
	hm := world.NewHeightmap(5, 5)
	for i := range hm.Data {
		hm.Data[i] = 0.8
	}
	hm.Set(2, 2, 0.5)

	depth := FillLakes(hm)

	if got := depth[2*5+2]; got < 0.29 || got > 0.31 {
		t.Fatalf("bowl is %.3f deep", got)
	}
}

func TestSlopeHasNoLake(t *testing.T) {
	hm := world.NewHeightmap(6, 6)
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			hm.Set(x, y, 0.4+0.05*float64(x))
		}
	}

	for i, d := range FillLakes(hm) {
		if d > 0 {
			t.Fatalf("found a lake %.3f deep at cell %d on a plain slope", d, i)
		}
	}
}

func TestLakeSpillsAtTheLowestGap(t *testing.T) {
	hm := world.NewHeightmap(5, 5)
	for i := range hm.Data {
		hm.Data[i] = 0.9
	}

	hm.Set(2, 2, 0.5)
	hm.Set(2, 1, 0.6)
	hm.Set(2, 0, 0.6)

	depth := FillLakes(hm)

	if got := depth[2*5+2]; got < 0.09 || got > 0.11 {
		t.Fatalf("lake is %.3f deep", got)
	}
}
