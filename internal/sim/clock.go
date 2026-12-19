package sim

import "math"

const (
	ticksPerDay = 43200
	startHour   = 8
)

func (w *World) minutes() float64 {
	return startHour*60 + float64(w.ticks)*1440.0/ticksPerDay
}

func (w *World) Day() int {
	return int(w.minutes()) / 1440
}

func (w *World) Hour() float64 {
	return math.Mod(w.minutes(), 1440) / 60
}

func (w *World) daylight() float64 {
	s := math.Sin(math.Pi * (w.Hour() - 6) / 12)
	return smoothstep(-0.08, 0.12, s)
}
