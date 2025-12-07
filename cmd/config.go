package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/config"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

func init() {
	rootCmd.AddCommand(newConfigCmd())
}

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage CLI configuration",
		Long: `Manage gok8ctl configuration file.

The configuration file is located at:
- $XDG_CONFIG_HOME/gok8ctl/config.yaml
- ~/.config/gok8ctl/config.yaml (fallback)`,
	}

	cmd.AddCommand(
		newConfigInitCmd(),
		newConfigShowCmd(),
		newConfigSetCmd(),
	)

	return cmd
}

func newConfigInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create initial configuration file",
		Long: `Create the configuration file with default values.

This will create ~/.config/gok8ctl/config.yaml it it doesn't exist.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// check if config already exists
			if _, err := config.Load(); err == nil {
				return errors.ErrInvalidInput
			}

			cfg := config.DefaultConfig()
			if err := cfg.Save(); err != nil {
				return errors.Wrap(err, "save config")
			}

			fmt.Println("Created config file at:", config.ConfigPath())
			return nil
		},
	}
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Shot current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return errors.Wrap(err, "load config")
			}

			data, err := yaml.Marshal(cfg)
			if err != nil {
				return errors.Wrap(err, "marshal config")
			}

			fmt.Printf("Configuration file: %s\n\n", config.ConfigPath())
			fmt.Println(string(data))
			return nil
		},
	}
}

func newConfigSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set configuration value",
		Long: `Set a configuration value.

Examples:
	gok8ctl config set defaults.namespace production
	gok8ctl config set defaults.logs.tail 200
	gok8ctl config set defaults.verbose true`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return errors.Wrap(err, "load config")
			}

			key, value := args[0], args[1]

			// parse and set nested values
			if err := setConfigValues(cfg, key, value); err != nil {
				return errors.Wrap(err, "set config value")
			}

			if err := cfg.Save(); err != nil {
				return errors.Wrap(err, "save config")
			}

			fmt.Printf("Set %s = %s\n", key, value)
			return nil
		},
	}
}

// setConfigValue sets nested config values using dot notation
func setConfigValues(cfg *config.Config, key, value string) error {
	parts := strings.Split(key, ".")
	if len(parts) < 2 {
		return errors.Wrap(errors.ErrInvalidInput, "invalid key format, expected 'selection.field'")
	}

	switch parts[0] {
	case "defaults":
		return setDefaultsValue(&cfg.Defaults, parts[1:], value)
	default:
		return errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("unknown config section: %s", parts[0]))
	}
}

func setDefaultsValue(defaults *config.Defaults, parts []string, value string) error {
	if len(parts) == 0 {
		return errors.Wrap(errors.ErrInvalidInput, "incomplete key")
	}

	switch parts[0] {
	case "namespace":
		defaults.Namespace = value
		return nil
	case "logs":
		if len(parts) < 2 {
			return errors.Wrap(errors.ErrInvalidInput, "logs require a subfield")
		}
		return setLogDefaultsValue(&defaults.Logs, parts[1:], value)
	case "status":
		if len(parts) < 2 {
			return errors.Wrap(errors.ErrInvalidInput, "status require a subfield")
		}
		return setStatusDefaultsValue(&defaults.Status, parts[1:], value)
	default:
		return errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("unknown field: %s", parts[0]))
	}

	return nil
}

func setLogDefaultsValue(logs *config.LogDefaults, parts []string, value string) error {
	if len(parts) != 1 {
		return errors.Wrap(errors.ErrInvalidInput, "too many parts for logs field")
	}

	switch parts[0] {
	case "tail":
		tail, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid tail value")
		}
		logs.Tail = tail
	case "follow":
		follow, err := strconv.ParseBool(value)
		if err != nil {
			return errors.Wrap(err, "invalid follow value")
		}
		logs.Follow = follow
	case "timestamps":
		timestamps, err := strconv.ParseBool(value)
		if err != nil {
			return errors.Wrap(err, "invalid timestamps value")
		}
		logs.Timestamps = timestamps
	default:
		return errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("unkown logs field: %s", parts[0]))
	}

	return nil
}

func setStatusDefaultsValue(status *config.StatusDefaults, parts []string, value string) error {
	if len(parts) != 1 {
		return errors.Wrap(errors.ErrInvalidInput, "too many parts for status field")
	}

	switch parts[0] {
	case "interval":
		interval, err := time.ParseDuration(value)
		if err != nil {
			return errors.Wrap(err, "invalid interval value")
		}
		status.Interval = interval

	case "showPods":
		showPods, err := strconv.ParseBool(value)
		if err != nil {
			return errors.Wrap(err, "invalid showPods value")
		}
		status.ShowPods = showPods

	case "showEvents":
		showEvents, err := strconv.ParseBool(value)
		if err != nil {
			return errors.Wrap(err, "invalid showEvents value")
		}
		status.ShowEvents = showEvents

	default:
		return errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("unknown status field: %s", parts[0]))
	}

	return nil
}
