package config

import (
	errorsOut "errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"gopkg.in/yaml.v2"
)

// configCache holds the cached configuration
var (
	configCache   *Config
	configModTime time.Time
	configMu      sync.RWMutex
)

// Config represents the CLI configuration
type Config struct {
	Clusters map[string]ClusterConfig `yaml:"clusters" json:"clusters"`
	Defaults Defaults                 `yaml:"defaults" json:"defaults"`
	Aliases  map[string]string        `yaml:"aliases" json:"aliases"`
}

// ClusterConfig represents a specific cluster
type ClusterConfig struct {
	Context   string `yaml:"context" json:"context"`
	Namespace string `yaml:"namespace" json:"namespace"`
}

// Defaults contains default values for commands
type Defaults struct {
	Kubeconfig string         `yaml:"kubeconfig" json:"kubeconfig"`
	Namespace  string         `yaml:"namespace" json:"namespace"`
	Verbose    string         `yaml:"verbose" json:"verbose"`
	Logs       LogDefaults    `yaml:"logs" json:"logs"`
	Status     StatusDefaults `yaml:"status" json:"status"`
	Retry      RetryDefaults  `yaml:"retry" json:"retry"`
}

// LogDefaults contains defaults fro the logs command
type LogDefaults struct {
	Tail       int64 `yaml:"tail" json:"tail"`
	Follow     bool  `yaml:"follow" json:"follow"`
	Timestamps bool  `yaml:"timestamps" json:"timestamps"`
}

// StatusDefaults contains defaults for the status command
type StatusDefaults struct {
	Interval   time.Duration `yaml:"interval" json:"interval"`
	ShowPods   bool          `yaml:"showPods" json:"showPods"`
	ShowEvents bool          `yaml:"showEvents" json:"showEvents"`
}

type RetryDefaults struct {
	MaxAttempts int           `yaml:"maxAttempts" json:"maxAttempts"`
	InitialWait time.Duration `yaml:"initialWait" json:"initialWait"`
	MaxWait     time.Duration `yaml:"maxWait" json:"maxWait"`
	Multiplier  float64       `yaml:"multiplier" json:"multiplier"`
}

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Clusters: make(map[string]ClusterConfig),
		Defaults: Defaults{
			Logs: LogDefaults{
				Tail:   100,
				Follow: false,
			},
			Status: StatusDefaults{
				Interval: 2 * time.Second,
			},
		},
		Aliases: make(map[string]string),
	}
}

// Load reads the configuration from the standard location. Returns default
// config if file doesn't exist. Results are cached and invalidated when the
// file is modified
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return DefaultConfig(), nil
	}

	info, err := os.Stat(path)
	if err != nil {
		if errorsOut.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return nil, errors.Wrap(err, "stat config")
	}

	configMu.RLock()
	if configCache != nil && info.ModTime().Equal(configModTime) {
		defer configMu.RUnlock()
		return configCache, nil
	}
	configMu.RUnlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrap(err, "read config")
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, errors.Wrap(err, "parse config")
	}

	configMu.Lock()
	configCache = cfg
	configModTime = info.ModTime()
	configMu.Unlock()

	return cfg, nil
}

// InvalidateCache clears the config cache, forcing a reload on the next Load()
// call
func InvalidateCache() {
	configMu.Lock()
	configCache = nil
	configModTime = time.Time{}
	configMu.Unlock()
}

// Save writes the configuration to the standard location
func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return errors.Wrap(err, "create config directory")
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return errors.Wrap(err, "marshal config")
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	InvalidateCache()
	return nil
}

func configPath() (string, error) {
	// check XDG_CONFIG_HOME
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "gok8ctl", "config.yaml"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".config", "gok8ctl", "config.yaml"), nil
}

// ConfigPath returns the path to the configuration file. It returns the path
// even if the file doesn't exist
func ConfigPath() string {
	path, err := configPath()
	if err != nil {
		// fallback
		return filepath.Join(os.Getenv("HOME"), ".config", "gok8ctl", "config.yaml")
	}
	return path
}

// ResolveAlias returns the resolved name for an alias, or the original is not
// found
func (c *Config) ResolveAlias(name string) string {
	if resolved, ok := c.Aliases[name]; ok {
		return resolved
	}
	return name
}
