package render

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func HalfBlock(img *Image) string {
	var b strings.Builder

	for y := 0; y + 1 < img.H; y += 2 {
		for x := 0; x < img.W; x++ {
			cell := lipgloss.NewStyle().
				Foreground(img.At(x, y)).
				Background(img.At(x, y+1))
			b.WriteString(cell.Render("▀"))
		}
		if y + 2 < img.H {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
