package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sivaro/ch-top/internal/monitor"
	"github.com/sivaro/ch-top/internal/tui"
)

func main() {
	host := getEnv("CH_HOST", "localhost")
	port := getEnv("CH_PORT", "9000")
	user := getEnv("CH_USER", "default")
	pass := getEnv("CH_PASSWORD", "")
	db := getEnv("CH_DB", "default")

	conn, err := monitor.NewConnection(host, port, user, pass, db)
	if err != nil {
		log.Fatalf("Failed to create connection: %v", err)
	}
	if err := conn.Ping(); err != nil {
		log.Fatalf("Cannot connect to ClickHouse at %s:%s: %v", host, port, err)
	}

	poller := monitor.NewPoller(conn)
	m := tui.NewModel(poller)

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}