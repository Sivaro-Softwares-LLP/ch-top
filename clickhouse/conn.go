package clickhouse

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type Client interface {
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Exec(ctx context.Context, query string, args ...interface{}) error
	Ping(ctx context.Context) error
	KillQuery(ctx context.Context, queryID string) error
}

type conn struct {
	driver.Conn
}

func NewClient(host, port, user, password, database string) (Client, error) {
	opts := &clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%s", host, port)},
		Auth: clickhouse.Auth{
			Database: database,
			Username: user,
			Password: password,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
	}

	c, err := clickhouse.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open connection: %w", err)
	}

	return &conn{Conn: c}, nil
}

func (c *conn) Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return c.Conn.Select(ctx, dest, query, args...)
}

func (c *conn) Exec(ctx context.Context, query string, args ...interface{}) error {
	return c.Conn.Exec(ctx, query, args...)
}

func (c *conn) Ping(ctx context.Context) error {
	return c.Conn.Ping(ctx)
}

func (c *conn) KillQuery(ctx context.Context, queryID string) error {
	return c.Conn.Exec(ctx, "KILL QUERY WHERE query_id = $1", queryID)
}