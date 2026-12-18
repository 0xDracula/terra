package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/0xDracula/terra/internal/ui"
	"github.com/0xDracula/terra/internal/world"
)

func main() {
	seed := flag.Uint64("seed", 0, "world seed (default: today's date)")
	flag.Parse()

	if *seed == 0 {
		*seed = world.DailySeed(time.Now())
	}

	p := tea.NewProgram(ui.New(*seed))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "terra:", err)
		os.Exit(1)
	}
}
