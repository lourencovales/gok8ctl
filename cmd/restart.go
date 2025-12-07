package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

type restartOptions struct {
	timeout time.Duration
	wait    bool
}

func init() {
	rootCmd.AddCommand(newRestartCmd())
}

func newRestartCmd() *cobra.Command {
	opts := &restartOptions{}

	cmd := &cobra.Command{
		Use:   "restart <deployment>",
		Short: "restart a deployment",
		Long: `Perform a rolling restart of a deployment.

This triggers a rollout by updating the pod template annotation.

Examples:
  gok8ctl restart my-deployment
  gok8ctl restart my-deployment --wait
  gok8ctl restart my-deployment --timeout=5m`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRestart(cmd.Context(), args[0], opts)
		},
	}

	cmd.Flags().DurationVar(&opts.timeout, "timeout", 5*time.Minute, "Timeout waiting for rollout")
	cmd.Flags().BoolVar(&opts.wait, "wait", false, "Wait for rollout to complete")

	return cmd
}

func runRestart(ctx context.Context, deploymentName string, opts *restartOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	// patch deployment to trigger rollout
	patch := []byte(fmt.Sprintf(
		`{"spec":{"template":{"metadata":{"annotations":{"gok8ctl.restart-time":"%s"}}}}}`,
		time.Now().Format(time.RFC3339),
	))

	_, err = client.Clientset().AppsV1().Deployments(client.Namespace()).Patch(
		ctx,
		deploymentName,
		types.StrategicMergePatchType,
		patch,
		metav1.PatchOptions{},
	)
	if err != nil {
		return errors.NewResourceError("deployment", deploymentName, err)
	}

	slog.Info("triggered restart", "deployment", deploymentName)

	if !opts.wait {
		fmt.Printf("Deployment %q restart triggered\n", deploymentName)
		return nil
	}

	fmt.Printf("Waiting for rollout to complete...\n")
	return waitForRollout(ctx, client, deploymentName, opts.timeout)
}

func waitForRollout(ctx context.Context, client *k8s.Client, name string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return errors.ErrTimeout
		case <-ticker.C:
			d, err := client.GetDeploymentWithRetry(ctx, name)
			if err != nil {
				return err
			}

			desired := int32(0)
			if d.Spec.Replicas != nil {
				desired = *d.Spec.Replicas // avoiding null pointer deref
			}

			// check if rollout is complete
			if d.Status.UpdatedReplicas == desired &&
				d.Status.ReadyReplicas == desired &&
				d.Status.AvailableReplicas == desired &&
				d.Status.ObservedGeneration >= d.Generation {
				fmt.Printf("Deployment %q successfully rolled out\n", name)
				return nil
			}

			fmt.Printf("  %d/%d pods ready\n", d.Status.ReadyReplicas, desired)
		}
	}
}
