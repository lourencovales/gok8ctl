package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/config"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
)

var (
	kubeconfig string
	namespace  string
	verbose    bool

	versionInfo struct {
		Version string
		Commit  string
		Date    string
	}
)

// SetVersionInfo sets version information from build flags
func SetVersionInfo(version, commit, date string) {
	versionInfo.Version = version
	versionInfo.Commit = commit
	versionInfo.Date = date
}

var rootCmd = &cobra.Command{
	Use:           "gok8ctl",
	Short:         "Kubernetes Control CLI",
	Long:          "A CLI tool for common Kubernetes dev workflows.",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		setupLogging(verbose)
		return nil
	},
}

// setupLogging is a helper for setting up logging
func setupLogging(verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}

	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))
}

// Execute runs the root cmd with signal handling
func Execute() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	return rootCmd.ExecuteContext(ctx)
}

func init() {
	cfg, _ := config.Load()
	if cfg == nil {
		cfg = config.DefaultConfig()
	}

	rootCmd.PersistentFlags().StringVar(&kubeconfig, "kubeconfig", cfg.Defaults.Kubeconfig, "Path to kubeconfig file")
	rootCmd.PersistentFlags().StringVarP(&namespace, "namespace", "n", cfg.Defaults.Nameppace, "Kubernetes namespace")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", cfg.Defaults.Verbose, "Enable verbose output")

	rootCmd.AddCommand(newVersionCmd())
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "gok8ctl %s\n", versionInfo.Version)
			fmt.Fprintf(cmd.OutOrStdout(), " commit: %s\n", versionInfo.Commit)
			fmt.Fprintf(cmd.OutOrStdout(), " built: %s\n", versionInfo.Date)
		},
	}
}

// newK8sClient creates a new Kubernetes client using global flags
func newK8sClient() (*k8s.Client, error) {
	opts := []k8s.ClientOption{}
	if namespace != "" {
		opts = append(opts, k8s.WithNamespace(namespace))
	}
	return k8s.NewClient(kubeconfig, opts...)
}
