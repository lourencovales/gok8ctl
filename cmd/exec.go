package cmd

import (
	"context"
	"os"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
)

type execOptions struct {
	container string
	tty       bool
	stdin     bool
}

func init() {
	rootCmd.AddCommand(newExecCommand())
}

func newExecCommand() *cobra.Command {
	opts := &execOptions{}

	cmd := &cobra.Command{
		Use:   "exec <pod> -- <command> [args...]",
		Short: "Execute a command in a pod",
		Long: `Execute a command in a running pod container.

Examples:
  gok8ctl exec my-pod -- ls -la
  gok8ctl exec my-pod -c sidecar -- cat /etc/config
  gok8ctl exec my-pod -it -- bash`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			podName := args[0]
			command := args[1:]

			// handle -- separator
			if cmd.ArgsLenAtDash() > 0 {
				command = args[cmd.ArgsLenAtDash():]
			}

			if len(command) == 0 {
				return errors.ErrInvalidInput
			}

			return runExec(cmd.Context(), podName, command, opts)
		},
	}

	cmd.Flags().StringVarP(&opts.container, "container", "c", "", "Container name")
	cmd.Flags().BoolVarP(&opts.tty, "tty", "t", false, "Allocate TTY")
	cmd.Flags().BoolVarP(&opts.stdin, "stdin", "i", false, "Pass stdin to container")

	return cmd
}

func runExec(ctx context.Context, podName string, command []string, opts *execOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	container, err := client.GetContainerName(ctx, podName, opts.container)
	if err != nil {
		return errors.Wrap(err, "get container name")
	}

	execOpts := k8s.ExecOptions{
		Container: container,
		Command:   command,
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		TTY:       opts.tty,
	}

	if opts.stdin || opts.tty {
		execOpts.Stdin = os.Stdin
	}

	return client.Exec(ctx, podName, execOpts)
}
