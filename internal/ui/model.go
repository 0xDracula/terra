package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Model struct {
	width, height int

	frame int
	fps float64
	fpsFrames int
	fpsSince time.Time
}

func New() Model {
	return Model{}
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case tickMsg:
		m.frame++
		m.measureFPS(time.Time(msg))
		return m, tick()
	}
	return m, nil
}

func (m *Model) measureFPS(now time.Time) {
	if m.fpsSince.IsZero() {
		m.fpsSince = now
	}
	m.fpsFrames++

	elapsed := now.Sub(m.fpsSince)
	if elapsed >= time.Second {
		m.fps = float64(m.fpsFrames) / elapsed.Seconds()
		m.fpsFrames = 0
		m.fpsSince = now
	}
}

func (m Model) View() tea.View {
	text := fmt.Sprintf("terra - %d×%d\n\nframe %d - %.0f fps\n\npress q to quit", m.width, m.height, m.frame, m.fps)
	centered := lipgloss.NewStyle().Align(lipgloss.Center).Render(text)

	v := tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, centered))
	v.AltScreen = true
	return v
}
