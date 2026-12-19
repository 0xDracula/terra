package sim

import "testing"

func TestRiversAreRareButPresent(t *testing.T) {
	w := New(3, 160, 100)
	for range 300 {
		w.Step()
	}

	rivers := 0
	for y := 0; y < w.Terrain.H; y++ {
		for x := 0; x < w.Terrain.W; x++ {
			if w.River(x, y) > 0.5 {
				rivers++
			}
		}
	}
	share := float64(rivers) / float64(w.Terrain.W*w.Terrain.H)

	if rivers == 0 || share > 0.1 {
		t.Fatalf("rivers cover %.1f%% of the map", share*100)
	}
}
