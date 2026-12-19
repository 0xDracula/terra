package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	
	"github.com/0xDracula/terra/internal/render"
	"github.com/0xDracula/terra/internal/sim"
)

var speeds = []int{1, 8, 64}

type Model struct {
	width, height int

	seed uint64
	world *sim.World
	renderer *render.Renderer
	paused bool
	speed int

	frame int
	fps float64
	fpsFrames int
	fpsSince time.Time
}

func New(seed uint64) Model {
	return Model{seed: seed, renderer: render.NewRenderer()}
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.world = sim.New(m.seed, m.width, max((m.height-1)*2, 2))

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "space":
			m.paused = !m.paused
		case "t":
			m.speed = (m.speed + 1) % len(speeds)
		}

	case tickMsg:
		if m.world != nil && !m.paused {
			for range speeds[m.speed] {
				m.world.Step()
			}
		}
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
	if m.world == nil {
		return tea.NewView("")
	}

	terrain := render.HalfBlock(m.renderer.Terrain(m.world, m.frame))
	hour := m.world.Hour()
	hh := int(hour)
	mm := int((hour - float64(hh)) * 60)
	status := lipgloss.NewStyle().Faint(true).
		Render(fmt.Sprintf("terra - seed %d - day %d %02d:%02d - eroded %.1f - %.0f fps - space pause - t speed - q quit", m.seed, m.world.Day(), hh, mm, m.world.Eroded, m.fps))
	
	v := tea.NewView(terrain + "\n" + status)
	v.AltScreen = true
	return v
}
