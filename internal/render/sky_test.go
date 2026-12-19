package render

import "testing"

func TestSkyIsDarkerAtNight(t *testing.T) {
	night := skyFor(0)
	noon := skyFor(12)

	if !night.Night {
		t.Fatal("midnight should read as night")
	}
	if noon.Night {
		t.Fatal("noon should not read as night")
	}
	if night.Ambient[2] >= noon.Ambient[2] {
		t.Fatalf("night ambient blue %.2f is not below noon %.2f", night.Ambient[2], noon.Ambient[2])
	}
}

func TestLowSunIsWarm(t *testing.T) {
	dusk := skyFor(17)
	noon := skyFor(12)

	duskWarmth := dusk.Light[0] - dusk.Light[2]
	noonWarmth := noon.Light[0] - noon.Light[2]
	if duskWarmth <= noonWarmth {
		t.Fatalf("dusk light (warmth %.2f) is not warmer than noon (%.2f)", duskWarmth, noonWarmth)
	}
}

func TestSunDirectionHasElevation(t *testing.T) {
	noon := skyFor(12)
	if noon.Dir[2] <= 0.5 {
		t.Fatalf("noon sun elevation %.2f is too low", noon.Dir[2])
	}
}
