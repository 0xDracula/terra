package render

import "image/color"

type stop struct {
	at float64
	c color.RGBA
}

type Ramp []stop

func (r Ramp) At(t float64) color.RGBA {
	if t <= r[0].at {
		return r[0].c
	}
	for i := 1; i < len(r); i++ {
		if t <= r[i].at {
			a, b := r[i-1], r[i]
			return mix(a.c, b.c, (t-a.at)/(b.at-a.at))
		}
	}
	return r[len(r)-1].c
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA {
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

func hex(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

var LandRamp = Ramp{
	{0.000, hex(0xe0cf94)},
	{0.010, hex(0xa9c46a)},
	{0.200, hex(0x7aa64b)},
	{0.420, hex(0x557f39)},
	{0.560, hex(0x7d6d55)},
	{0.700, hex(0x8f867e)},
	{0.800, hex(0xbdb8b2)},
	{0.860, hex(0xf2f5f8)},
	{1.000, hex(0xffffff)},
}

var WaterRamp = Ramp{
	{0.00, hex(0x79cfcf)},
	{0.15, hex(0x48a3bf)},
	{0.50, hex(0x23679a)},
	{1.00, hex(0x0f3358)},
}

var (
	River  = hex(0x4fa6dc)
	Foam   = hex(0xebf5f5)
	Dry    = hex(0xc2b56e)
	Forest = hex(0x2b5026)
	Snow   = hex(0xf0f4fa)
	Char   = hex(0x241c17)
	Ember  = hex(0xff6a1e)
	Bird   = hex(0x20201e)
)
