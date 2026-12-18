package render

import (
	"image/color"
	"testing"
)

func TestRampHitsItsStops(t *testing.T) {
	r := Ramp{{0, hex(0x000000)}, {1, hex(0xffffff)}}

	if got := r.At(0); got != hex(0x000000) {
		t.Fatalf("At(0) = %v, should be black", got)
	}
	if got := r.At(1); got != hex(0xffffff) {
		t.Fatalf("At(1) = %v, should be white", got)
	}
}

func TestRampBlendsBetweenStops(t *testing.T) {
	r := Ramp{{0, hex(0x000000)}, {1, hex(0xc8c8c8)}}

	want := color.RGBA{100, 100, 100, 255}
	if got := r.At(0.5); got != want {
		t.Fatalf("At(0.5) = %v, should be %v", got, want)
	}
}

func TestRampClampsOutsideRange(t *testing.T) {
	r := Ramp{{0, hex(0x112233)}, {1, hex(0x445566)}}

	if r.At(-3) != hex(0x112233) || r.At(9) != hex(0x445566) {
		t.Fatalf("ramp doesn't clamp to it's end colors")
	}
}
