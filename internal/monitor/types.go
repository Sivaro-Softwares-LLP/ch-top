package monitor

type ProcessInfo struct {
	QueryID     string  `ch:"query_id"`
	User        string  `ch:"user"`
	Query       string  `ch:"query"`
	Elapsed     float64 `ch:"elapsed"`
	Memory      string  `ch:"memory"`
	ReadRows    uint64  `ch:"read_rows"`
	ReadBytes   uint64  `ch:"read_bytes"`
	QueryType   string  `ch:"query_type"`
	IsCancelled uint8   `ch:"is_cancelled"`
}

type MetricSample struct {
	Name  string
	Value int64
}

type MetricsSnapshot struct {
	Processes []ProcessInfo
	Metrics   []MetricSample
	Error     error
}