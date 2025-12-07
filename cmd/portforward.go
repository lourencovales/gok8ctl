package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/k8s"
	"github.com/spf13/cobra"
)

type portForwardOptions struct {
	localPort int
	address   string
}

func init() {
	rootCmd.AddCommand(newPortForwardCmd())
}

func newPortForwardCmd() *cobra.Command {
	opts := &portForwardOptions{}

	cmd := &cobra.Command{
		Use:     "port-forward <resource> <local port>:<remote port>",
		Aliases: []string{"pf"},
		Short:   "Forward local port to a pod",
		Long: `Forward a local port to a port on a pod.

The resource can be a pod name, deployment name, or service name.

Examples:
  # Forward local 8080 to pod port 80
  gok8ctl port-forward my-pod 8080:80

  # Forward to a deployment (picks first pod)
  gok8ctl port-forward deploy/my-app 3000:3000

  # Auto-select available local port
  gok8ctl port-forward my-service :8080`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPortForward(cmd.Context(), args[0], args[1], opts)
		},
	}

	cmd.Flags().StringVar(&opts.address, "address", "127.0.0.1", "Local address to bind to")

	return cmd
}

func runPortForward(ctx context.Context, resource, portSpec string, opts *portForwardOptions) error {
	localPort, remotePort, err := parsePortSpec(portSpec)
	if err != nil {
		return err
	}

	// auto-select local port if not specified

	if localPort == 0 {
		localPort, err = findAvailablePort(opts.address)
		if err != nil {
			return errors.Wrap(err, "find available port")
		}
	}

	// check if local port is available
	if err := checkPortAvailable(opts.address, localPort); err != nil {
		return errors.Wrap(err, fmt.Sprintf("port %d", localPort))
	}

	client, err := newK8sClient()
	if err != nil {
		return errors.Wrap(err, "create client")
	}

	pods, err := client.GetPodsFromResource(ctx, resource)
	if err != nil {
		return err
	}

	if len(pods) == 0 {
		return errors.NotFound("resource", resource)
	}

	// use first running pod
	var targetPod string
	for _, p := range pods {
		if p.Status.Phase == "Running" {
			targetPod = p.Name
			break
		}
	}
	if targetPod == "" {
		targetPod = pods[0].Name
	}

	readyCh := make(chan struct{})
	go func() {
		<-readyCh
		slog.Info("port forward ready",
			"local", fmt.Sprintf("%s:%d", opts.address, localPort),
			"remote", fmt.Sprintf("%s:%d", targetPod, remotePort),
		)
		fmt.Printf("Forward %s:%d -> %s:%d\n", opts.address, localPort, targetPod, remotePort)
		fmt.Println("Press Ctrl+C to stop")
	}()

	return client.PortForward(ctx, targetPod, k8s.PortForwardOptions{
		LocalPort:  localPort,
		RemotePort: remotePort,
		ReadyCh:    readyCh,
		Out:        os.Stdout,
		ErrOut:     os.Stderr,
	})
}

func parsePortSpec(spec string) (local, remote int, err error) {
	var localStr, remoteStr string

	for i, c := range spec {
		if c == ':' {
			localStr = spec[:i]
			remoteStr = spec[i+1:]
			break
		}
	}

	if remoteStr == "" {
		return 0, 0, fmt.Errorf("invalid port spec %q, expected LOCAL:REMOTE", spec)
	}

	if localStr != "" {
		local, err = strconv.Atoi(localStr)
		if err != nil {
			return 0, 0, errors.Wrap(err, "invalid local port")
		}
	}

	remote, err = strconv.Atoi(remoteStr)
	if err != nil {
		return 0, 0, errors.Wrap(err, "invalid remote port")
	}

	return local, remote, nil
}

func findAvailablePort(address string) (int, error) {
	ln, err := net.Listen("tcp", address+":0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errors.ErrInvalidInput
	}
	return tcpAddr.Port, nil
}

func checkPortAvailable(address string, port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", address, port))
	if err != nil {
		return fmt.Errorf("already in use")
	}
	ln.Close()
	return nil
}
