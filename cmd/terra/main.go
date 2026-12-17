package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/0xDracula/terra/internal/ui"
)
func main() {
	p := tea.NewProgram(ui.New())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "terra:", err)
		os.Exit(1)
	}
}
