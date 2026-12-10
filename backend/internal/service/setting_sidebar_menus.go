package service

import (
	"encoding/json"
	"strings"
)

const SettingKeySidebarHiddenMenuItems = "sidebar_hidden_menu_items"

// Visibility preferences never change route authorization or background jobs.
func normalizeSidebarHiddenMenuItems(items []string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, path := range items {
		path = strings.TrimSpace(path)
		if path == "/admin/settings" || strings.HasPrefix(path, "/admin/settings/") ||
			(!strings.HasPrefix(path, "/") && path != "@docs" && path != "@announcements") ||
			strings.HasPrefix(path, "//") || strings.ContainsAny(path, "?#\\\r\n") || len(path) > 160 {
			continue
		}
		if !seen[path] {
			result = append(result, path)
			seen[path] = true
		}
	}
	return result
}

func parseSidebarHiddenMenuItems(raw string) []string {
	var items []string
	_ = json.Unmarshal([]byte(raw), &items)
	return normalizeSidebarHiddenMenuItems(items)
}

// User settings do not need the administrative navigation catalog.
func publicSidebarHiddenMenuItems(items []string) []string {
	result := make([]string, 0, len(items))
	for _, path := range normalizeSidebarHiddenMenuItems(items) {
		if !strings.HasPrefix(path, "/admin/") {
			result = append(result, path)
		}
	}
	return result
}
