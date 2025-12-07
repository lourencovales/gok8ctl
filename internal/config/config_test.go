package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig returned nil")
	}
	if cfg.Clusters == nil {
		t.Error("Clusters map is nil")
	}
	if cfg.Aliases == nil {
		t.Error("Aliases map is nil")
	}
	if cfg.Defaults.Logs.Tail != 100 {
		t.Errorf("Logs.Tail = %d; want 100", cfg.Defaults.Logs.Tail)
	}
	if cfg.Defaults.Status.Interval != 2*time.Second {
		t.Errorf("Status.Interval = %v; want 2s", cfg.Defaults.Status.Interval)
	}
}

func TestConfig_ResolveAlias(t *testing.T) {
	cfg := &Config{
		Aliases: map[string]string{
			"ng":  "nginx",
			"app": "my-application",
		},
	}

	tests := []struct {
		input string
		want  string
	}{
		{"ng", "nginx"},
		{"app", "my-application"},
		{"other", "other"}, // not found, returns original
	}

	for _, tt := range tests {
		got := cfg.ResolveAlias(tt.input)
		if got != tt.want {
			t.Errorf("ResolveAlias(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}

func TestLoad_NonExistent(t *testing.T) {
	// set XDG to a temp dir that doesn't contain config
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	// should return defaults
	if cfg.Defaults.Logs.Tail != 100 {
		t.Error("expected default config values")
	}
}

func TestConfig_SaveLoad(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cfg := DefaultConfig()
	cfg.Defaults.Namespace = "test-ns"
	cfg.Aliases["foo"] = "bar"

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// verify file exists
	path := filepath.Join(tmp, "gok8ctl", "config.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file not created: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Defaults.Namespace != "test-ns" {
		t.Errorf("Namespace = %q; want test-ns", loaded.Defaults.Namespace)
	}
	if loaded.Aliases["foo"] != "bar" {
		t.Errorf("Alias foo = %q; want bar", loaded.Aliases["foo"])
	}
}

func TestConfigPath(t *testing.T) {
	t.Run("with XDG", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "/custom/config")
		path := ConfigPath()
		want := "/custom/config/gok8ctl/config.yaml"
		if path != want {
			t.Errorf("ConfigPath() = %q; want %q", path, want)
		}
	})

	t.Run("without XDG", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		path := ConfigPath()
		if !filepath.IsAbs(path) {
			t.Errorf("ConfigPath() = %q; want absolute path", path)
		}
		if filepath.Base(path) != "config.yaml" {
			t.Errorf("ConfigPath() should end with config.yaml")
		}
	})
}

func TestLoad_Cached(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	InvalidateCache()

	cfg := DefaultConfig()
	cfg.Defaults.Namespace = "cached-ns"
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// first load
	cfg1, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// second load should return cached
	cfg2, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg1 != cfg2 {
		t.Error("expected same pointer from cache")
	}
}

func TestInvalidateCache(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	InvalidateCache()

	cfg := DefaultConfig()
	cfg.Defaults.Namespace = "test"
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	cfg1, _ := Load()
	InvalidateCache()
	cfg2, _ := Load()

	if cfg1 == cfg2 {
		t.Error("expected different pointer after InvalidateCache")
	}
}
