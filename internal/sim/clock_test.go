package sim

import (
	"math"
	"testing"
)

func TestClockStartsInMorning(t *testing.T) {
	w := New(1, 32, 20)

	if h := w.Hour(); h != startHour {
		t.Fatalf("world starts at hour %.2f, want %d", h, startHour)
	}
	if w.Day() != 0 {
		t.Fatalf("world starts on day %d, want 0", w.Day())
	}
}

func TestClockAdvancesAndWraps(t *testing.T) {
	w := New(1, 32, 20)

	w.ticks = ticksPerDay / 4
	if h := w.Hour(); math.Abs(h-14) > 1e-9 {
		t.Fatalf("a quarter day in, hour is %.4f, want 14", h)
	}
	if w.Day() != 0 {
		t.Fatalf("a quarter day in, day is %d, want 0", w.Day())
	}

	w.ticks = ticksPerDay
	if w.Day() != 1 {
		t.Fatalf("a full day in, day is %d, want 1", w.Day())
	}
	if h := w.Hour(); math.Abs(h-startHour) > 1e-9 {
		t.Fatalf("a full day in, hour is %.4f, want %d", h, startHour)
	}
}
