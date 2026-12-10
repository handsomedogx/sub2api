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

func TestSidebarMenuSettingsRoundTripPublicProjectionAndOmission(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{})
	get := func() string {
		t.Helper()
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings", nil)
		h.GetSettings(c)
		require.Equal(t, http.StatusOK, rec.Code)
		return gjson.Get(rec.Body.String(), "data.sidebar_hidden_menu_items").Raw
	}
	require.JSONEq(t, `[]`, get(), "new preferences must not hide existing navigation")
	rec := doUpdateSettings(t, h, map[string]any{"sidebar_hidden_menu_items": []string{
		"/connect", "/connect", "/admin/users", "/custom/fixture", "@docs", "@announcements", "/admin/settings", "", "https://invalid.example", "//invalid.example", "/admin/settings?tab=features",
	}}, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	want := `["/connect","/admin/users","/custom/fixture","@docs","@announcements"]`
	require.JSONEq(t, want, get())
	require.JSONEq(t, want, gjson.Get(rec.Body.String(), "data.sidebar_hidden_menu_items").Raw)
	settings, err := h.settingService.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"/connect", "/custom/fixture", "@docs", "@announcements"}, settings.SidebarHiddenMenuItems)
	raw, err := h.settingService.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	require.Equal(t, settings.SidebarHiddenMenuItems, raw.(*service.PublicSettingsInjectionPayload).SidebarHiddenMenuItems)
	saved := repo.values[service.SettingKeySidebarHiddenMenuItems]
	rec = doUpdateSettings(t, h, map[string]any{"site_name": "Keep navigation"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, saved, repo.values[service.SettingKeySidebarHiddenMenuItems])
	rec = doUpdateSettings(t, h, map[string]any{"sidebar_hidden_menu_items": []string{}}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `[]`, get())
	settings, err = h.settingService.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Empty(t, settings.SidebarHiddenMenuItems)
}
