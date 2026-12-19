package render

import (
	"testing"

	"github.com/0xDracula/terra/internal/world"
)

func TestWallShadowsTheGroundBehindIt(t *testing.T) {
	hm := world.NewHeightmap(20, 5)
	for i := range hm.Data {
		hm.Data[i] = 0.4
	}
	for y := 0; y < hm.H; y++ {
		hm.Set(5, y, 1.0)
	}

	sun := [3]float64{-1, 0, 0.1}
	lit := shadows(hm, sun, 0.28*float64(hm.W))

	if behind := lit[2*hm.W+12]; behind > 0.3 {
		t.Fatalf("ground east of the wall is lit %.2f, should be shadowed", behind)
	}
	if front := lit[2*hm.W+1]; front < 0.9 {
		t.Fatalf("ground west of the wall is lit %.2f, should be in full sun", front)
	}
}

func TestOverheadSunCastsNoShadow(t *testing.T) {
	hm := world.NewHeightmap(12, 12)
	for i := range hm.Data {
		hm.Data[i] = 0.4
	}
	hm.Set(6, 6, 1.0)

	lit := shadows(hm, [3]float64{0, 0, 1}, 0.28*float64(hm.W))
	for i, v := range lit {
		if v < 0.999 {
			t.Fatalf("overhead sun left cell %d at %.2f, should be fully lit", i, v)
		}
	}
}
