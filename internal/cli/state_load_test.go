package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/steipete/ordercli/internal/config"
)

func TestStateLoad_MigratesLegacyConfig(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpHome, ".config"))
	current, legacy, err := config.Paths()
	if err != nil {
		t.Fatalf("legacy path: %v", err)
	}
	legacyPath := legacy[0]
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	legacyCfg := config.FoodoraConfig{
		BaseURL:      "https://hu.fd-api.com/api/v5/",
		AccessToken:  "a",
		RefreshToken: "r",
	}
	if err := config.Save(legacyPath, config.Config{Providers: config.Providers{Foodora: &legacyCfg}, Version: 1}); err != nil {
		t.Fatalf("save legacy: %v", err)
	}

	var st state
	if err := st.load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if !st.dirty {
		t.Fatalf("expected dirty migration")
	}
	if st.configPath != current {
		t.Fatalf("expected configPath set")
	}

	if err := st.save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(st.configPath); err != nil {
		t.Fatalf("expected new config file: %v", err)
	}
}
