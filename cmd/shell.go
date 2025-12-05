package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
)

type shellOptions struct {
	container string
	shell     string
}

func init() {
	rootCmd.AddCommand(newShellCmd())
}

func newShellCmd() *cobra.Command {
	opts := &shellOptions{}

	cmd := &cobra.Command{
		Use:   "shell <pod>",
		Short: "Start interactive shell in a pod",
		Long: `Start an interactive shell session in a running pod.

Automatically tries common shells: bash, sh, ash.

Examples:
  gok8ctl shell my-pod
  gok8ctl shell my-pod -c sidecar
  gok8ctl shell my-pod --shell=/bin/zsh`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runShell(cmd.Context(), args[0], opts)
		},
	}

	cmd.Flags().StringVarP(&opts.container, "container", "c", "", "Container name")
	cmd.Flags().StringVar(&opts.shell, "shell", "", "Shell to use (default: auto-detect)")

	return cmd
}

func runShell(ctx context.Context, podName string, opts *shellOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	container, err := client.GetContainerName(ctx, podName, opts.container)
	if err != nil {
		return errors.Wrap(err, "get container name")
	}

	shell := opts.shell
	if shell == "" {
		shell = detectShell(ctx, client, podName, container)
	}

	fmt.Printf("Connecting to %s/%s...\n", podName, container)

	return client.Exec(ctx, podName, k8s.ExecOptions{
		Container: container,
		Command:   []string{shell},
		Stdin:     os.Stdin,
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		TTY:       true,
	})
}

// detectShell tries common shells and returns the first available one
func detectShell(ctx context.Context, client *k8s.Client, podName, container string) string {
	shells := []string{"/bin/bash", "/bin/sh", "/bin/ash"}

	for _, sh := range shells {
		err := client.Exec(ctx, podName, k8s.ExecOptions{
			Container: container,
			Command:   []string{sh, "-c", "exit 0"},
			Stdout:    io.Discard,
			Stderr:    io.Discard,
		})
		if err == nil {
			return sh
		}
	}

	return "/bin/sh" // TODO: this fallback doesn't make a lot of sense but...
}
