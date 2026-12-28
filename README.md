# ch-top

A terminal monitor for ClickHouse queries, written in Go.

It shows the queries in `system.processes` (user, elapsed time, memory, rows read, query text) and selected values from `system.metrics`.

## Build

Requires Go 1.23 or later.

```bash
git clone https://github.com/Sivaro-Softwares-LLP/ch-top.git
cd ch-top
go build ./cmd/chtop
./chtop
```

## Configuration

The connection uses the ClickHouse native protocol and is set with environment variables.

| Variable | Default |
|----------|---------|
| `CH_HOST` | `localhost` |
| `CH_PORT` | `9000` |
| `CH_USER` | `default` |
| `CH_PASSWORD` | (empty) |
| `CH_DB` | `default` |

## Keys

| Key | Action |
|-----|--------|
| `↑` / `k`, `↓` / `j` | Move the selection |
| `K` | Kill the selected query |
| `/` | Filter by query text, user or query ID (`Enter` or `Esc` to finish) |
| `q`, `Ctrl+C` | Quit |

## Status

Early stage. Be aware that:

- The selected row is not highlighted yet, so check carefully before pressing `K`. It kills the query without asking for confirmation.
- The screen is refreshed continuously, with no delay between polls.

## Built by Sivaro Labs

Maintained by [Sivaro Labs](https://sivarolabs.com/data/clickhouse/) — diagnostics-first ClickHouse, Kubernetes, and cloud infrastructure engineering.
