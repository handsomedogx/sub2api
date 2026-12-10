package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// MonitorUsageCacheRates computes both rolling windows in one batch query.
// Weight by exclusive prompt tokens; output tokens do not enter the denominator.
func (r *channelMonitorRepository) MonitorUsageCacheRates(ctx context.Context, ids []int64, end time.Time) (map[int64]service.MonitorUsageCacheRates, error) {
	out := map[int64]service.MonitorUsageCacheRates{}
	if len(ids) == 0 {
		return out, nil
	}
	const query = `WITH targets AS (
 SELECT id, group_id FROM channel_monitors WHERE id = ANY($1) AND group_id IS NOT NULL
), totals AS (
 SELECT group_id, SUM(cache_read_tokens)::float8 AS hits,
 SUM(input_tokens::bigint + cache_read_tokens::bigint + cache_creation_tokens::bigint)::float8 AS prompt,
 SUM(cache_read_tokens) FILTER (WHERE created_at >= $4)::float8 AS hits_1h,
 SUM(input_tokens::bigint + cache_read_tokens::bigint + cache_creation_tokens::bigint)
 FILTER (WHERE created_at >= $4)::float8 AS prompt_1h
 FROM usage_logs
 WHERE created_at >= $2 AND created_at < $3
 AND group_id IN (SELECT group_id FROM targets)
 GROUP BY group_id
)
SELECT t.id, u.hits_1h / NULLIF(u.prompt_1h, 0), u.hits / u.prompt
 FROM targets t JOIN totals u USING (group_id) WHERE u.prompt > 0`
	rows, err := r.db.QueryContext(ctx, query, pq.Array(ids), end.Add(-24*time.Hour), end, end.Add(-time.Hour))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var hour, day sql.NullFloat64
		if err := rows.Scan(&id, &hour, &day); err != nil {
			return nil, err
		}
		rates := service.MonitorUsageCacheRates{}
		if hour.Valid && hour.Float64 >= 0 && hour.Float64 <= 1 {
			rates.OneHour = &hour.Float64
		}
		if day.Valid && day.Float64 >= 0 && day.Float64 <= 1 {
			rates.Day = &day.Float64
		}
		out[id] = rates
	}
	return out, rows.Err()
}
