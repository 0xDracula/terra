package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const frameRate = 30

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second/frameRate, func(t time.Time) tea.Msg{
		return tickMsg(t)
	})
}
