package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestSettingsMonitorCacheWindowRoundTrip(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{})
	read := func(want string) {
		t.Helper()
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings", nil)
		h.GetSettings(c)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, want, gjson.Get(rec.Body.String(), "data.channel_monitor_cache_window").String())
		runtime := h.settingService.GetChannelMonitorRuntime(context.Background())
		require.Equal(t, want, runtime.CacheRateWindow)
	}
	read("1h")
	for _, window := range []string{"24h", "1h"} {
		rec := doUpdateSettings(t, h, map[string]any{"channel_monitor_cache_window": window}, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, window, gjson.Get(rec.Body.String(), "data.channel_monitor_cache_window").String())
		require.Equal(t, window, repo.values[service.SettingKeyChannelMonitorCacheWindow])
		read(window)
		rec = doUpdateSettings(t, h, map[string]any{"site_name": "Cache Window Fixture"}, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		read(window)
	}
	for _, invalid := range []string{"", "7d", "24H"} {
		rec := doUpdateSettings(t, h, map[string]any{"channel_monitor_cache_window": invalid}, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		read("1h")
	}
}
