package k8s

import (
	"context"
	"fmt"
	"io"
	"os"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"golang.org/x/term"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// ExecOptions configures command execution in a pod
type ExecOptions struct {
	Container string
	Command   []string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	TTY       bool
}

// Exec executes a command in a container
func (c *Client) Exec(ctx context.Context, podName string, opts ExecOptions) error {
	req := c.clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(c.namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: opts.Container,
			Command:   opts.Command,
			Stdin:     opts.Stdin != nil,
			Stdout:    opts.Stdout != nil,
			Stderr:    opts.Stderr != nil,
			TTY:       opts.TTY,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(c.config, "POST", req.URL())
	if err != nil {
		return errors.Wrap(err, "create executor")
	}

	streamOpts := remotecommand.StreamOptions{
		Stdin:  opts.Stdin,
		Stdout: opts.Stdout,
		Stderr: opts.Stderr,
		Tty:    opts.TTY,
	}

	// handle TTY resize
	if opts.TTY {
		if f, ok := opts.Stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			oldState, err := term.MakeRaw(int(f.Fd()))
			if err != nil {
				return errors.Wrap(err, "set terminal raw mode")
			}
			defer term.Restore(int(f.Fd()), oldState)
		}
	}

	return exec.StreamWithContext(ctx, streamOpts)
}

// GetContainerName returns the container name to use. If container is empty,
// returns the file first container if there's only one, otherwise returns an
// error.
func (c *Client) GetContainerName(ctx context.Context, podName, container string) (string, error) {
	if container != "" {
		return container, nil
	}

	pod, err := c.GetPodWithRetry(ctx, podName)
	if err != nil {
		return "", err
	}

	if len(pod.Spec.Containers) == 1 {
		return pod.Spec.Containers[0].Name, nil
	}

	var names []string
	for _, ct := range pod.Spec.Containers {
		names = append(names, ct.Name)
	}

	return "", fmt.Errorf("pod has multiple containers (%v), specify one with -c", names)

}
