package tui

import (
	"github.com/sivaro/ch-top/internal/monitor"
)

type Model struct {
	poller      *monitor.Poller
	processes   []monitor.ProcessInfo
	metrics     []monitor.MetricSample
	selected    int
	err         error
	filter      string
	filtering   bool
}

func NewModel(poller *monitor.Poller) Model {
	return Model{
		poller:    poller,
		processes: []monitor.ProcessInfo{},
		metrics:   []monitor.MetricSample{},
		selected:  0,
		filter:    "",
		err:       nil,
		filtering: false,
	}
}

func (m Model) SelectedProcess() *monitor.ProcessInfo {
	if m.selected >= 0 && m.selected < len(m.processes) {
		return &m.processes[m.selected]
	}
	return nil
}