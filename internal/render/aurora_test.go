package render

import "testing"

func TestAuroraOnSomeNightsNotAll(t *testing.T) {
	count := 0
	for d := 0; d < 200; d++ {
		if auroraNight(42, d) {
			count++
		}
	}
	if count == 0 || count == 200 {
		t.Fatalf("aurora on %d of 200 nights, want some but not all", count)
	}
}

func TestAuroraIsStablePerNight(t *testing.T) {
	for d := 0; d < 50; d++ {
		if auroraNight(42, d) != auroraNight(42, d) {
			t.Fatalf("aurora for day %d is not stable", d)
		}
	}
}
