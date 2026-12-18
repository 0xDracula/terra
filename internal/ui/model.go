package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	
	"github.com/0xDracula/terra/internal/render"
	"github.com/0xDracula/terra/internal/world"
)

type Model struct {
	width, height int
	
	terrain *world.Heightmap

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
		m.terrain = world.Generate(1, m.width, max((m.height-1)*2, 2))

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
	if m.terrain == nil {
		return tea.NewView("")
	}

	terrain := render.HalfBlock(render.Terrain(m.terrain))
	status := lipgloss.NewStyle().Faint(true).
		Render(fmt.Sprintf("terra - frame %d - %.0f fps - q to quit", m.frame, m.fps))
	
	v := tea.NewView(terrain + "\n" + status)
	v.AltScreen = true
	return v
}
