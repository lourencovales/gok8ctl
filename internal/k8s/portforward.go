package k8s

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
)

// PortForwardOptions configures port forwarding
type PortForwardOptions struct {
	LocalPort  int
	RemotePort int
	StopCh     <-chan struct{}
	ReadyCh    chan struct{}
	Out        io.Writer
	ErrOut     io.Writer
}

// PortForward establishes a port forward connection to a pod
func (c *Client) PortForward(ctx context.Context, podName string, opts PortForwardOptions) error {
	path := fmt.Sprintf("/api/v1/namespaces/%s/pods/%s/portfoward", c.namespace, podName)
	hostURL, err := url.Parse(c.config.Host)
	if err != nil {
		return fmt.Errorf("parse host URL: %w", err)
	}
	hostURL.Path = path

	transport, upgrader, err := spdy.RoundTripperFor(c.config)
	if err != nil {
		return fmt.Errorf("create round tripper: %w", err)
	}

	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: transport}, http.MethodPost, hostURL)

	ports := []string{fmt.Sprintf("%d:%d", opts.LocalPort, opts.RemotePort)}

	stopCh := opts.StopCh
	if stopCh == nil {
		// using ctx cancelation as stop signal
		ch := make(chan struct{})
		go func() {
			<-ctx.Done()
			close(ch)
		}()
		stopCh = ch
	}

	readyCh := opts.ReadyCh
	if readyCh == nil {
		readyCh = make(chan struct{})
	}

	fw, err := portforward.New(dialer, ports, stopCh, readyCh, opts.Out, opts.ErrOut)
	if err != nil {
		return fmt.Errorf("create port forwarder: %w", err)
	}

	return fw.ForwardPorts()
}
