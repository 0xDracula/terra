package render

import (
	"testing"

	"github.com/0xDracula/terra/internal/sim"
)

func TestShadowsAreCachedBetweenFrames(t *testing.T) {
	wd := sim.New(1, 40, 24)
	r := NewRenderer()

	r.Terrain(wd, 0)
	if r.shadowAt != 0 {
		t.Fatalf("first frame recorded shadowAt %d, want 0", r.shadowAt)
	}

	r.Terrain(wd, 1)
	if r.shadowAt != 0 {
		t.Fatal("shadows were recomputed one frame later, should be cached")
	}

	r.Terrain(wd, shadowEvery)
	if r.shadowAt != shadowEvery {
		t.Fatal("shadows were not recomputed after the sun moved")
	}
}

func TestCloudFieldMatchesWorld(t *testing.T) {
	wd := sim.New(9, 30, 20)
	f := NewRenderer().cloudField(wd)

	for y := 0; y < wd.Terrain.H; y++ {
		for x := 0; x < wd.Terrain.W; x++ {
			if f[y*wd.Terrain.W+x] != wd.Cloud(x, y) {
				t.Fatalf("cloud buffer differs from Cloud at %d,%d", x, y)
			}
		}
	}
}

func TestResizeInvalidatesShadowCache(t *testing.T) {
	small := sim.New(1, 40, 24)
	big := sim.New(1, 48, 24)
	r := NewRenderer()

	r.Terrain(small, 0)
	r.Terrain(big, 1)
	if r.shadowAt != 1 {
		t.Fatal("shadow cache survived a size change")
	}
}
