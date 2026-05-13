package monitor

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sivaro/ch-top/clickhouse"
)

type Connection struct {
	client clickhouse.Client
}

type Client interface {
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Exec(ctx context.Context, query string, args ...interface{}) error
	Ping(ctx context.Context) error
}

func NewConnection(host, port, user, password, database string) (*Connection, error) {
	client, err := clickhouse.NewClient(host, port, user, password, database)
	if err != nil {
		return nil, fmt.Errorf("clickhouse client: %w", err)
	}
	return &Connection{client: client}, nil
}

func (c *Connection) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.client.Ping(ctx)
}

func (c *Connection) Select(dest interface{}, query string, args ...interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.client.Select(ctx, dest, query, args...)
}

func (c *Connection) Exec(query string, args ...interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.client.Exec(ctx, query, args...)
}

type Poller struct {
	conn *Connection
}

func NewPoller(conn *Connection) *Poller {
	return &Poller{conn: conn}
}

func (p *Poller) Poll() MetricsSnapshot {
	var snapshot MetricsSnapshot

	var processes []ProcessInfo
	err := p.conn.Select(&processes, clickhouse.ListProcesses)
	if err != nil {
		snapshot.Error = err
		return snapshot
	}
	snapshot.Processes = processes

	var metrics []MetricSample
	err = p.conn.Select(&metrics, clickhouse.ListMetrics)
	if err != nil {
		snapshot.Error = err
		return snapshot
	}
	snapshot.Metrics = metrics

	return snapshot
}

func (p *Poller) KillQuery(queryID string) error {
	return p.conn.Exec(clickhouse.KillQuery, queryID)
}

func (p *Poller) StartPolling() tea.Cmd {
	return func() tea.Msg {
		snapshot := p.Poll()
		return snapshot
	}
}