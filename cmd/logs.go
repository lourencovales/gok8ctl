package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/output"
	"github.com/spf13/cobra"
)

type logsOptions struct {
	follow     bool
	tail       int64
	previous   bool
	timeout    time.Duration
	container  string
	since      time.Duration
	sinceTime  string
	timestamps bool
}

func init() {
	rootCmd.AddCommand(newLogsCmd())
}

func newLogsCmd() *cobra.Command {
	opts := &logsOptions{}

	cmd := &cobra.Command{
		Use:   "logs <resource-name>",
		Short: "Stream logs from pods",
		Long: `Stream logs from all pods matching a deployment, service, or pod name.

Examples:
  # Stream logs from all pods of a deployment
  gok8ctl logs my-deployment

  # Follow logs with custom tail
  gok8ctl logs -f --tail=50 my-service

  # Show logs from specific container
  gok8ctl logs -c sidecar my-pod

  # Show logs from last 5 minutes
  gok8ctl logs --since=5m my-deployment`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLogs(cmd.Context(), args[0], opts)
		},
	}

	cmd.Flags().BoolVarP(&opts.follow, "follow", "f", false, "Follow log output")
	cmd.Flags().Int64Var(&opts.tail, "tail", 100, "Lines to show from end of logs (-1 for all)")
	cmd.Flags().BoolVarP(&opts.previous, "previous", "p", false, "Show previous container logs")
	cmd.Flags().DurationVar(&opts.timeout, "timeout", 0, "Timeout for log streaming")
	cmd.Flags().StringVarP(&opts.container, "container", "c", "", "Container name")
	cmd.Flags().DurationVar(&opts.since, "since", 0, "Show logs since duration (e.g., 5m, 1h)")
	cmd.Flags().StringVar(&opts.sinceTime, "since-time", "", "Show logs since timestamp (RFC3339)")
	cmd.Flags().BoolVar(&opts.timestamps, "timestamps", false, "Show timestamps")

	return cmd
}

func runLogs(ctx context.Context, resourceName string, opts *logsOptions) error {
	if opts.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.timeout)
		defer cancel()
	}

	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	pods, err := client.GetPodsFromResource(ctx, resourceName)
	if err != nil {
		return err
	}

	if len(pods) == 0 {
		return errors.NotFound("resource", resourceName)
	}

	slog.Info("streaming logs", "pods", len(pods), "resource", resourceName)

	logOpts := k8s.LogOptions{
		Follow:     opts.follow,
		TailLine:   opts.tail,
		Previous:   opts.previous,
		Container:  opts.container,
		Timestamps: opts.timestamps,
	}

	if opts.since > 0 {
		logOpts.SinceSeconds = int64(opts.since.Seconds())
	}

	if opts.sinceTime != "" {
		t, err := time.Parse(time.RFC3339, opts.sinceTime)
		if err != nil {
			return errors.Wrap(err, "parse since-time")
		}
		logOpts.SinceTime = &t
	}

	lines, errs := client.StreamLogsMultiple(ctx, pods, logOpts)
	cw := output.NewColorWriter(os.Stdout)

	podColors := make(map[string]string)
	for i, pod := range pods {
		podColors[pod.Name] = output.ColorFor(i)
	}

	var mu sync.Mutex
	showPrefix := len(pods) > 1

	for line := range lines {
		mu.Lock()
		if showPrefix {
			prefix := cw.Colored(podColors[line.PodName]+output.Bold, fmt.Sprintf("[%s]", line.PodName))
			fmt.Printf("%s %s\n", prefix, line.Line)
		} else {
			fmt.Println(line.Line)
		}
		mu.Unlock()
	}

	var finalErr error
	for err := range errs {
		if finalErr == nil {
			finalErr = err
		}
		slog.Warn("log stream error", "error", err)
	}

	return finalErr
}
