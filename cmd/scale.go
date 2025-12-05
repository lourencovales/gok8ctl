package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type scaleOptions struct {
	timeout time.Duration
	wait    bool
}

func init() {
	rootCmd.AddCommand(newScaleCmd())
}

func newScaleCmd() *cobra.Command {
	opts := &scaleOptions{}

	cmd := &cobra.Command{
		Use:   "scale <deployment> <replicas>",
		Short: "Scale a deployment",
		Long: `Scale a deployment to the specified number of replicas.

Examples:
  gok8ctl scale my-deployment 3
  gok8ctl scale my-deployment 0     # scale to zero
  gok8ctl scale my-deployment 5 --wait`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			replicas, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil || replicas < 0 {
				return errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("invalid replica count: %s", args[1]))
			}
			return runScale(cmd.Context(), args[0], int32(replicas), opts)
		},
	}

	cmd.Flags().DurationVar(&opts.timeout, "timeout", 5*time.Minute, "Timeout waiting for scale")
	cmd.Flags().BoolVar(&opts.wait, "wait", false, "Wait for scaling to complete")

	return cmd
}

func runScale(ctx context.Context, deploymentName string, replicas int32, opts *scaleOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	deployment, err := client.GetDeployment(ctx, deploymentName)
	if err != nil {
		return errors.NewResourceError("deployment", deploymentName, err)
	}

	current := int32(0)
	if deployment.Spec.Replicas != nil {
		current = *deployment.Spec.Replicas
	}

	if current == replicas {
		fmt.Printf("Deployment %q already at %d replicas\n", deploymentName, replicas)
		return nil
	}

	slog.Info("scaling deployment", "name", deploymentName, "from", current, "to", replicas)

	deployment.Spec.Replicas = &replicas
	_, err = client.Clientset().AppsV1().Deployments(client.Namespace()).Update(
		ctx, deployment, metav1.UpdateOptions{},
	)
	if err != nil {
		return errors.NewResourceError("deployment", deploymentName, err)
	}

	if !opts.wait {
		fmt.Printf("Deployment %q scaled to %d replicas\n", deploymentName, replicas)
		return nil
	}

	return waitForScale(ctx, client, deploymentName, replicas, opts.timeout)
}

func waitForScale(ctx context.Context, client *k8s.Client, name string, target int32, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	fmt.Printf("Waiting for scale to complete...\n")

	for {
		select {
		case <-ctx.Done():
			return errors.ErrTimeout
		case <-ticker.C:
			d, err := client.GetDeploymentWithRetry(ctx, name)
			if err != nil {
				return err
			}

			ready := d.Status.ReadyReplicas
			fmt.Printf("  %d/%d pods ready\n", ready, target)

			if ready == target {
				fmt.Printf("Deployment %q scaled to %d replicas\n", name, target)
				return nil
			}
		}
	}
}
