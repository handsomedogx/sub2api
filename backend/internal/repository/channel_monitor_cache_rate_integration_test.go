//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChannelMonitorCacheRatesRollingOneHourBoundaries(t *testing.T) {
	db := newMigrationCheckDatabase(t)
	_, err := db.Exec(`
CREATE TABLE channel_monitors (id bigint PRIMARY KEY, group_id bigint);
CREATE TABLE usage_logs (group_id bigint, created_at timestamptz, input_tokens bigint,
    cache_read_tokens bigint, cache_creation_tokens bigint, output_tokens bigint);
INSERT INTO channel_monitors VALUES (1, 10), (2, 20), (3, 30), (4, NULL), (5, 40), (6, 10);`)
	require.NoError(t, err)
	end := time.Date(2026, 12, 9, 8, 37, 12, 345000000, time.UTC)
	for _, row := range []struct {
		group                      int64
		at                         time.Time
		input, read, write, output int64
	}{
		{10, end.Add(-time.Hour), 100, 900, 0, 10000},
		{10, end.Add(-10 * time.Minute), 800, 0, 200, 1},
		{10, end.Add(-time.Hour - time.Microsecond), 0, 100000, 0, 0},
		{10, end, 0, 100000, 0, 0},
		{20, end.Add(-time.Minute), 100, 0, 0, 500},
		{30, end.Add(-2 * time.Hour), 0, 100, 0, 0},
		{40, end.Add(-time.Minute), 0, 0, 0, 100},
		{99, end.Add(-time.Minute), 0, 100000, 0, 0},
	} {
		_, err := db.Exec(`INSERT INTO usage_logs VALUES ($1, $2, $3, $4, $5, $6)`,
			row.group, row.at, row.input, row.read, row.write, row.output)
		require.NoError(t, err)
	}
	rates, err := (&channelMonitorRepository{db: db}).MonitorUsageCacheRates(context.Background(), []int64{1, 2, 3, 4, 5, 6}, end)
	require.NoError(t, err)
	require.Len(t, rates, 4)
	require.InDelta(t, 0.45, *rates[1].OneHour, 1e-12, "use token totals, include the hour boundary, exclude older and end-boundary rows")
	require.InDelta(t, *rates[1].OneHour, *rates[6].OneHour, 1e-12, "monitors bound to the same group share its rate")
	require.Contains(t, rates, int64(2))
	require.Zero(t, *rates[2].OneHour, "recent prompt tokens with no cache reads are zero hits")
	require.Nil(t, rates[3].OneHour, "usage older than one hour must not supply an hourly rate")
	require.InDelta(t, 1.0, *rates[3].Day, 1e-12)
	require.InDelta(t, 100900.0/102000.0, *rates[1].Day, 1e-12, "daily rate includes older usage and excludes the end boundary")
	require.NotContains(t, rates, int64(4), "unbound monitors remain unknown")
	require.NotContains(t, rates, int64(5), "output-only usage remains unknown")
}
