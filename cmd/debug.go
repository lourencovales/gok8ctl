package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/uuid"
)

type debugOptions struct {
	image     string
	container string
	target    string
}

func init() {
	rootCmd.AddCommand(newDebugCmd())
}

func newDebugCmd() *cobra.Command {
	opts := &debugOptions{}

	cmd := &cobra.Command{
		Use:   "debug <pod>",
		Short: "Debug a pod with ephemeral container",
		Long: `Attach a debug container to a running pod.

This creates an ephemeral container in the target pod with debugging tools.
Requires Kubernetes 1.23+ with ephemeral containers enabled.

Examples:
  gok8ctl debug my-pod
  gok8ctl debug my-pod --image=busybox
  gok8ctl debug my-pod --image=nicolaka/netshoot --target=app`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDebug(cmd.Context(), args[0], opts)
		},
	}

	cmd.Flags().StringVar(&opts.image, "image", "busybox:latest", "Debug container image")
	cmd.Flags().StringVar(&opts.target, "target", "", "Target container to share process namespace")

	return cmd
}

func runDebug(ctx context.Context, podName string, opts *debugOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	pod, err := client.GetPod(ctx, podName)
	if err != nil {
		return fmt.Errorf("get pod: %w", err)
	}

	// generate unique debug container name
	debugName := fmt.Sprintf("debug-%s", uuid.NewUUID()[:8])

	fmt.Printf("Creating debug container %q in pod %q...\n", debugName, podName)

	ec := corev1.EphemeralContainer{
		EphemeralContainerCommon: corev1.EphemeralContainerCommon{
			Name:                     debugName,
			Image:                    opts.image,
			ImagePullPolicy:          corev1.PullIfNotPresent,
			Stdin:                    true,
			TTY:                      true,
			TerminationMessagePolicy: corev1.TerminationMessageReadFile,
		},
	}

	if opts.target != "" {
		ec.TargetContainerName = opts.target
	}

	pod.Spec.EphemeralContainers = append(pod.Spec.EphemeralContainers, ec)

	_, err = client.Clientset().CoreV1().Pods(client.Namespace()).UpdateEphemeralContainers(
		ctx, podName, pod, metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("create ephemeral container: %w", err)
	}

	// wait for container to be running
	fmt.Println("Waiting for container to start...")
	if err := waitForEphemeralContainer(ctx, client, podName, debugName); err != nil {
		return err
	}

	// attach to the debug container
	return client.Exec(ctx, podName, k8s.ExecOptions{
		Container: debugName,
		Command:   []string{"/bin/sh"},
		Stdin:     os.Stdin,
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		TTY:       true,
	})
}

func waitForEphemeralContainer(ctx context.Context, client *k8s.Client, podName, containerName string) error {
	for i := 0; i < 30; i++ {
		pod, err := client.GetPodWithRetry(ctx, podName)
		if err != nil {
			return err
		}

		for _, status := range pod.Status.EphemeralContainerStatuses {
			if status.Name == containerName {
				if status.State.Running != nil {
					return nil
				}
				if status.State.Terminated != nil {
					return fmt.Errorf("container terminated: %s", status.State.Terminated.Reason)
				}
			}
		}

		// polling with cancellation support
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}

	return fmt.Errorf("timeout waiting for a container to start")
}
