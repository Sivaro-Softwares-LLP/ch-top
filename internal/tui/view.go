package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/sivaro/ch-top/internal/monitor"
)

var (
	titleStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("green"))
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("cyan"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("yellow"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("red"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

func (m Model) View() string {
	var sb strings.Builder

	sb.WriteString(titleStyle.Render("ch-top — ClickHouse Query Monitor"))
	sb.WriteString("\n\n")

	if m.err != nil {
		sb.WriteString(errorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		sb.WriteString("\n\n")
	}

	sb.WriteString(m.renderMetrics())
	sb.WriteString("\n\n")

	sb.WriteString(m.renderProcessTable())
	sb.WriteString("\n\n")

	sb.WriteString(helpStyle.Render("↑↓ Navigate  k Kill  / Filter  q Quit"))

	return sb.String()
}

func (m Model) renderMetrics() string {
	t := table.NewWriter()
	t.SetOutputMirror(nil)
	t.AppendHeader(table.Row{"Metric", "Value"})
	// default style

	for _, metric := range m.metrics {
		t.AppendRow(table.Row{metric.Name, fmt.Sprintf("%d", metric.Value)})
	}

	return headerStyle.Render("Metrics") + "\n" + t.Render()
}

func (m Model) renderProcessTable() string {
	t := table.NewWriter()
	t.SetOutputMirror(nil)
	t.AppendHeader(table.Row{"#", "User", "Elapsed", "Memory", "Read Rows", "Query"})
	// default style

	filtered := m.filteredProcesses()

	for i, p := range filtered {
		rowNum := fmt.Sprintf("%d", i+1)
		queryPreview := truncateQuery(p.Query, 60)

		row := table.Row{rowNum, p.User, fmt.Sprintf("%.2fs", p.Elapsed), p.Memory, fmt.Sprintf("%d", p.ReadRows), queryPreview}
		if i == m.selected {
			t.AppendRow(row)
		} else {
			t.AppendRow(row)
		}
	}

	if len(filtered) == 0 {
		return headerStyle.Render("Running Queries") + "\n" + "No queries found"
	}

	return headerStyle.Render("Running Queries") + "\n" + t.Render()
}

func (m Model) filteredProcesses() []monitor.ProcessInfo {
	if m.filter == "" {
		return m.processes
	}

	var filtered []monitor.ProcessInfo
	lowerFilter := strings.ToLower(m.filter)

	for _, p := range m.processes {
		if strings.Contains(strings.ToLower(p.Query), lowerFilter) ||
			strings.Contains(strings.ToLower(p.User), lowerFilter) ||
			strings.Contains(strings.ToLower(p.QueryID), lowerFilter) {
			filtered = append(filtered, p)
		}
	}

	return filtered
}

func truncateQuery(q string, maxLen int) string {
	q = strings.ReplaceAll(q, "\n", " ")
	q = strings.ReplaceAll(q, "\t", " ")
	if len(q) > maxLen {
		return q[:maxLen] + "..."
	}
	return q
}