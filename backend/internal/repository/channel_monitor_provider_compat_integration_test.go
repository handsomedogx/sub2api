//go:build integration

package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestChannelMonitorProviderCompatUpgradeAndFreshInstall(t *testing.T) {
	for _, fresh := range []bool{false, true} {
		name := "upgrade"
		if fresh {
			name = "fresh"
		}
		t.Run(name, func(t *testing.T) {
			db := newMigrationCheckDatabase(t)
			_, err := db.Exec(`
CREATE TABLE channel_monitors (provider text NOT NULL,
    CONSTRAINT channel_monitors_provider_check CHECK (provider IN ('openai', 'composite', 'custom_provider')));
CREATE TABLE channel_monitor_request_templates (provider text NOT NULL,
    CONSTRAINT channel_monitor_request_templates_provider_check CHECK (provider IN ('openai', 'custom_provider')));
INSERT INTO channel_monitors(provider) VALUES ('openai');
INSERT INTO channel_monitor_request_templates(provider) VALUES ('custom_provider');`)
			require.NoError(t, err)
			if !fresh {
				_, err = db.Exec("ALTER TABLE channel_monitors ADD COLUMN group_id bigint; INSERT INTO channel_monitors(provider) VALUES ('composite'), ('custom_provider')")
				require.NoError(t, err)
			}
			apply := func(name string) {
				t.Helper()
				content, err := migrations.FS.ReadFile(name)
				require.NoError(t, err)
				_, err = db.Exec(string(content))
				require.NoError(t, err, name)
			}
			apply("243_channel_monitor_provider_compat.sql")
			apply("243_ollama_cloud_channel_monitor_provider.sql")
			if fresh {
				apply("338_channel_monitor_group_probe.sql")
			}
			apply("412_channel_monitor_provider_compat.sql")
			apply("243_channel_monitor_provider_compat.sql")
			apply("243_ollama_cloud_channel_monitor_provider.sql")
			apply("412_channel_monitor_provider_compat.sql")
			for _, table := range []string{"channel_monitors", "channel_monitor_request_templates"} {
				_, err = db.Exec("INSERT INTO " + table + "(provider) VALUES ('composite'), ('ollama_cloud')")
				require.NoError(t, err, table)
				_, err = db.Exec("INSERT INTO " + table + "(provider) VALUES ('invalid_provider')")
				require.Error(t, err, "provider validation must remain enabled")
			}
			var count int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM channel_monitor_request_templates WHERE provider='custom_provider'").Scan(&count))
			require.Equal(t, 1, count, "existing providers and rows must be retained")
			if !fresh {
				_, err = db.Exec("INSERT INTO channel_monitors(provider) VALUES ('custom_provider')")
				require.NoError(t, err, "the upgrade must preserve custom installed providers")
			}
		})
	}
}
