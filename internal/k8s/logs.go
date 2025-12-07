package k8s

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// LogOptions configure log streaming
type LogOptions struct {
	Follow       bool
	TailLine     int64
	Previous     bool
	Container    string
	SinceSeconds int64
	SinceTime    *time.Time
	Timestamps   bool
}

// LogLine represents a single log line with metadata
type LogLine struct {
	PodName   string
	Container string
	Line      string
	Timestamp time.Time
}

// StreamPodLogs streams logs from a pod to the provided channel. The channel is
// closed when streaming ends or context is canceled
func (c *Client) StreamPodLogs(ctx context.Context, pod *corev1.Pod, opts LogOptions, out chan<- LogLine) error {
	logOpts := &corev1.PodLogOptions{
		Follow:     opts.Follow,
		Previous:   opts.Previous,
		Timestamps: opts.Timestamps,
	}

	if opts.TailLine > 0 {
		logOpts.TailLines = &opts.TailLine
	}
	if opts.Container != "" {
		logOpts.Container = opts.Container
	}
	if opts.SinceSeconds > 0 {
		logOpts.SinceSeconds = &opts.SinceSeconds
	}
	if opts.SinceTime != nil {
		t := opts.SinceTime
		logOpts.SinceTime = &metav1.Time{Time: *t}
	}

	req := c.clientset.CoreV1().Pods(c.namespace).GetLogs(pod.Name, logOpts)
	stream, err := req.Stream(ctx)
	if err != nil {
		return fmt.Errorf("open log stream %s: %w", pod.Name, err)
	}
	defer stream.Close()

	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024) // maybe we have big lines

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- LogLine{
			PodName:   pod.Name,
			Container: opts.Container,
			Line:      scanner.Text(),
			Timestamp: time.Now(),
		}:
		}
	}

	return scanner.Err()
}

// StreamLogsMultiple stream logs from multiple pods concurrently
func (c *Client) StreamLogsMultiple(ctx context.Context, pods []*corev1.Pod, opts LogOptions) (<-chan LogLine, <-chan error) {
	out := make(chan LogLine, 100)
	errs := make(chan error, len(pods))

	var wg sync.WaitGroup
	for _, pod := range pods {
		wg.Add(1)
		go func(p *corev1.Pod) {
			defer wg.Done()
			if err := c.StreamPodLogs(ctx, p, opts, out); err != nil {
				select {
				case errs <- fmt.Errorf("pod %s: %w", p.Name, err):
				default:
					// in case buffered channel gets full for some reason
					slog.Warn("error channel full, dropping error", "pod", p.Name, "error", err)
				}
			}
		}(pod)
	}

	go func() {
		wg.Wait()
		close(out)
		close(errs)
	}()

	return out, errs
}
