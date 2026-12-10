package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestChannelMonitorCacheRatesUseBoundGroupsAndRollingWindows(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	end := time.Date(2026, 12, 9, 8, 37, 12, 345000000, time.UTC)
	mock.ExpectQuery(`(?s)WITH targets AS .*SELECT id, group_id FROM channel_monitors.*FROM usage_logs.*created_at >= \$2 AND created_at < \$3.*group_id IN \(SELECT group_id FROM targets\)`).
		WithArgs(pq.Array([]int64{10, 20, 30}), end.Add(-24*time.Hour), end, end.Add(-time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "rate_1h", "rate_24h"}).AddRow(10, 0, 0.2).AddRow(20, 0.8, 0.4).AddRow(30, nil, 0.6))
	repo := &channelMonitorRepository{db: db}
	rates, err := repo.MonitorUsageCacheRates(context.Background(), []int64{10, 20, 30}, end)
	require.NoError(t, err)
	require.Zero(t, *rates[10].OneHour)
	require.InDelta(t, 0.2, *rates[10].Day, 1e-12)
	require.InDelta(t, 0.8, *rates[20].OneHour, 1e-12)
	require.InDelta(t, 0.4, *rates[20].Day, 1e-12)
	require.Nil(t, rates[30].OneHour, "absent hourly usage must remain unknown")
	require.InDelta(t, 0.6, *rates[30].Day, 1e-12)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestChannelMonitorCacheRateQueryFailureIsNotZero(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery("WITH targets AS").WillReturnError(errors.New("database unavailable"))
	rates, err := (&channelMonitorRepository{db: db}).MonitorUsageCacheRates(context.Background(), []int64{1}, time.Now())
	require.Error(t, err)
	require.Nil(t, rates)
}
