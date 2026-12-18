package world

import (
	"testing"
	"time"
)

func TestDailySeedReadsAsADate(t *testing.T) {
	day := time.Date(2026, time.December, 18, 15, 30, 0, 0, time.UTC)

	if got := DailySeed(day); got != 20261218 {
		t.Fatalf("DailySeed = %d, should be 20261218", got)
	}
}

func TestDailySeedIsTheSameAllDay(t *testing.T) {
	morning := time.Date(2026, time.December, 18, 0, 5, 0, 0, time.UTC)
	night := time.Date(2026, time.December, 18, 23, 55, 0, 0, time.UTC)

	if DailySeed(morning) != DailySeed(night) {
		t.Fatal("seed changed during day")
	}
}
