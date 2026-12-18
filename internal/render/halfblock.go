package render

import (
	"strings"
	"strconv"
	"image/color"
)

func HalfBlock(img *Image) string {
	var b strings.Builder
	b.Grow(img.W * img.H * 20)

	for y := 0; y+1 < img.H; y +=2 {
		var lastFg, lastBg color.RGBA
		first := true

		for x := 0; x < img.W; x++ {
			fg, bg := img.At(x, y), img.At(x, y+1)

			if first || fg != lastFg {
				writeColor(&b, "38", fg)
				lastFg = fg
			}
			if first || bg != lastBg {
				writeColor(&b, "48", bg)
				lastBg = bg
			}
			first = false

			b.WriteString("▀")
		}

		b.WriteString("\x1b[0m")
		if y+2 < img.H {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func writeColor(b *strings.Builder, layer string, c color.RGBA) {
	b.WriteString("\x1b[")
	b.WriteString(layer)
	b.WriteString(";2;")
	b.WriteString(strconv.Itoa(int(c.R)))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(int(c.G)))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(int(c.B)))
	b.WriteByte('m')
}
