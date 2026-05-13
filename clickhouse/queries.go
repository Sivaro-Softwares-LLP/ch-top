package clickhouse

const ListProcesses = `
SELECT
    query_id,
    user,
    query,
    elapsed,
    formatReadableSize(memory_usage) AS memory,
    read_rows,
    read_bytes,
    query_type,
    is_cancelled
FROM system.processes
ORDER BY elapsed DESC
`

const ListMetrics = `
SELECT
    metric,
    value
FROM system.metrics
WHERE metric IN ('Query', 'Merge', 'PartsActive', 'PartsTemporary', 'MemoryTracking')
ORDER BY metric
`

const KillQuery = "KILL QUERY WHERE query_id = $1"