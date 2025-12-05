package cmd

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/output"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
)

type statusOptions struct {
	watch      bool
	interval   time.Duration
	showPods   bool
	showEvents bool
}

func init() {
	rootCmd.AddCommand(newStatusCmd())
}

func newStatusCmd() *cobra.Command {
	opts := &statusOptions{}

	cmd := &cobra.Command{
		Use:   "status [namespace]",
		Short: "Show namespace status overview",
		Long: `Display a comprehensive overview of resources in a Kubernetes namespace.

Shows:
  - Deployments with health status and replica counts
  - Services with types and endpoints
  - Recent events (with --events)
  - Pod details (with --pods)

Examples:
  gok8ctl status
  gok8ctl status production
  gok8ctl status -w              # Watch mode
  gok8ctl status --pods --events # Show all details`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ns := ""
			if len(args) > 0 {
				ns = args[0]
			}
			return runStatus(cmd.Context(), ns, opts)
		},
	}

	cmd.Flags().BoolVarP(&opts.watch, "watch", "w", false, "Watch for changes")
	cmd.Flags().DurationVarP(&opts.interval, "interval", "i", 2*time.Second, "Watch interval")
	cmd.Flags().BoolVar(&opts.showPods, "pods", false, "Show pod details")
	cmd.Flags().BoolVar(&opts.showEvents, "events", false, "Show recent events")

	return cmd
}

func runStatus(ctx context.Context, ns string, opts *statusOptions) error {
	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	// override namespace if specified
	if ns != "" {
		client, err = k8s.NewClient(kubeconfig, k8s.WithNamespace(ns))
		if err != nil {
			return err
		}
	}

	if opts.watch {
		return watchStatus(ctx, client, opts)
	}

	return showStatus(ctx, client, opts)
}

func showStatus(ctx context.Context, client *k8s.Client, opts *statusOptions) error {
	report, err := client.GetNamespaceStatus(ctx)
	if err != nil {
		return err
	}

	cw := output.NewColorWriter(os.Stdout)
	printStatusReport(cw, report, opts)
	return nil
}

func watchStatus(ctx context.Context, client *k8s.Client, opts *statusOptions) error {
	ticker := time.NewTicker(opts.interval)
	defer ticker.Stop()

	cw := output.NewColorWriter(os.Stdout)

	if err := showStatus(ctx, client, opts); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			fmt.Print("\033[2J\033[H") // ansi escape for clearing screen

			report, err := client.GetNamespaceStatus(ctx)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue
			}

			printStatusReport(cw, report, opts)
			cw.Printf(output.Cyan, "\nLast updated: %s | Press Ctrl+c to stop\n",
				time.Now().Format("15:04:05"))
		}
	}
}

func printStatusReport(cw *output.ColorWriter, report *k8s.StatusReport, opts *statusOptions) {
	// header

	cw.Printf(output.Cyan+output.Bold, "Namespace: %s\n", report.Namespace)
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("Fetched: %s\n\n", report.FetchedAt.Format("15:04:05"))

	// deployments
	printDeployments(cw, report)

	// services
	printServices(cw, report)

	// events (optional)
	if opts.showEvents && len(report.Events) > 0 {
		printEvents(cw, report)
	}

	// pods (optional)
	if opts.showPods && len(report.Pods) > 0 {
		printPods(cw, report)
	}
}

func printDeployments(cw *output.ColorWriter, report *k8s.StatusReport) {
	cw.Println(output.Cyan+output.Bold, "DEPLOYMENTS")

	if len(report.Deployments) == 0 {
		fmt.Println("  No deployments found")
		fmt.Println("")
		return
	}

	table := output.NewTable(os.Stdout, "NAME", "READY", "UP-TO-DATE", "AVAILABLE", "AGE", "STATUS")

	for _, d := range report.Deployments {
		desired := int32(0)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}

		health, msg := k8s.DeploymentHealth(d)
		icon := "✓"
		switch health {
		case k8s.HealthDegraded:
			icon = "⚠"
		case k8s.HealthFailed:
			icon = "x"
		}

		table.AddRow(
			d.Name,
			fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, desired),
			fmt.Sprintf("%d", d.Status.UpdatedReplicas),
			fmt.Sprintf("%d", d.Status.AvailableReplicas),
			output.FormatAge(d.CreationTimestamp.Time),
			fmt.Sprintf("%s %s", icon, msg),
		)
	}

	table.Render()
	fmt.Println()
}

func printServices(cw *output.ColorWriter, report *k8s.StatusReport) {
	cw.Println(output.Cyan+output.Bold, "SERVICES")

	if len(report.Services) == 0 {
		fmt.Println("  No services found")
		fmt.Println()
		return
	}

	table := output.NewTable(os.Stdout, "NAME", "TYPE", "CLUSTER-IP", "EXTERNAL-IP", "PORTS", "AGE")

	for _, s := range report.Services {
		externalIP := "<none>"
		if s.Spec.Type == corev1.ServiceTypeLoadBalancer && len(s.Status.LoadBalancer.Ingress) > 0 {
			ing := s.Status.LoadBalancer.Ingress[0]
			if ing.IP != "" {
				externalIP = ing.IP
			} else if ing.Hostname != "" {
				externalIP = ing.Hostname
			}
		} else if s.Spec.Type == corev1.ServiceTypeNodePort {
			externalIP = "<nodes>"
		}

		var ports []string
		for _, p := range s.Spec.Ports {
			portStr := fmt.Sprintf("%d/%s", p.Port, p.Protocol)
			if p.NodePort != 0 {
				portStr = fmt.Sprintf("%d:%d/%s", p.Port, p.NodePort, p.Protocol)
			}
			ports = append(ports, portStr)
		}

		table.AddRow(
			s.Name,
			string(s.Spec.Type),
			s.Spec.ClusterIP,
			externalIP,
			strings.Join(ports, ","),
			output.FormatAge(s.CreationTimestamp.Time),
		)
	}

	table.Render()
	fmt.Println()
}

func printEvents(cw *output.ColorWriter, report *k8s.StatusReport) {
	cw.Println(output.Cyan+output.Bold, "RECENT EVENTS")

	events := report.Events
	// Sort by last timestamp descending
	slices.SortFunc(events, func(a, b corev1.Event) int {
		return b.LastTimestamp.Time.Compare(a.LastTimestamp.Time)
	})

	// Limit to 10
	if len(events) > 10 {
		events = events[:10]
	}

	table := output.NewTable(os.Stdout, "AGE", "TYPE", "REASON", "OBJECT", "MESSAGE")

	for _, e := range events {
		msg := e.Message
		if len(msg) > 50 {
			msg = msg[:47] + "..."
		}

		table.AddRow(
			output.FormatAge(e.LastTimestamp.Time),
			e.Type,
			e.Reason,
			fmt.Sprintf("%s/%s", e.InvolvedObject.Kind, e.InvolvedObject.Name),
			msg,
		)
	}

	table.Render()
	fmt.Println()
}

func printPods(cw *output.ColorWriter, report *k8s.StatusReport) {
	cw.Println(output.Cyan+output.Bold, "PODS")

	table := output.NewTable(os.Stdout, "NAME", "READY", "STATUS", "RESTARTS", "AGE", "NODE")

	for _, p := range report.Pods {
		ready, total := k8s.PodReadiness(p)

		table.AddRow(
			p.Name,
			fmt.Sprintf("%d/%d", ready, total),
			string(p.Status.Phase),
			fmt.Sprintf("%d", k8s.PodRestarts(p)),
			output.FormatAge(p.CreationTimestamp.Time),
			p.Spec.NodeName,
		)
	}

	table.Render()
	fmt.Println()
}
