package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sivaro/ch-top/internal/monitor"
)

func (m Model) Init() tea.Cmd {
	return m.poller.StartPolling()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
	case m.filtering:
		// In filter mode, only handle filter-affecting keys
		switch msg.String() {
		case "enter", "esc":
			m.filtering = false
		case "backspace":
			if len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		default:
			m.filter += msg.String()
		}
	default:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.processes)-1 {
				m.selected++
			}
		case "/":
			m.filtering = true
			m.filter = ""
		case "enter":
			// no-op outside filter mode
		case "K":
			filtered := m.filteredProcesses()
			if len(filtered) == 0 {
				break
			}
			if m.selected < len(filtered) {
				proc := filtered[m.selected]
				m.poller.KillQuery(proc.QueryID)
			}
		}
	}

	case monitor.MetricsSnapshot:
		if msg.Error != nil {
			m.err = msg.Error
		} else {
			m.processes = msg.Processes
			m.metrics = msg.Metrics
			m.err = nil
		}
		return m, m.poller.StartPolling()
	}

	return m, nil
}
