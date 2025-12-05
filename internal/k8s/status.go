package k8s

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// StatusReport contains a snapshot of namespace resources
type StatusReport struct {
	Namespace   string
	Deployments []appsv1.Deployment
	Services    []corev1.Service
	Pods        []corev1.Pod
	Events      []corev1.Event
	FetchedAt   time.Time
}

// HealthStatus represents resource health
type HealthStatus int

const (
	HealthOK HealthStatus = iota
	HealthDegraded
	HealthFailed
)

// GetNamespaceStatus fetches status of all resources in a namespace
// concurrently
func (c *Client) GetNamespaceStatus(ctx context.Context) (*StatusReport, error) {
	report := &StatusReport{
		Namespace: c.namespace,
		FetchedAt: time.Now(),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	errs := make([]error, 0, 4)

	// fetch deployments
	wg.Add(1)
	go func() {
		defer wg.Done()
		list, err := c.clientset.AppsV1().Deployments(c.namespace).List(ctx, metav1.ListOptions{})
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, errors.Wrap(err, "list deployments"))
			return
		}
		report.Deployments = list.Items
	}()

	// fetch services
	wg.Add(1)
	go func() {
		defer wg.Done()
		list, err := c.clientset.CoreV1().Services(c.namespace).List(ctx, metav1.ListOptions{})
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, errors.Wrap(err, "list services"))
			return
		}
		report.Services = list.Items
	}()

	// fetch pods
	wg.Add(1)
	go func() {
		defer wg.Done()
		list, err := c.clientset.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{})
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, errors.Wrap(err, "list pods"))
			return
		}
		report.Pods = list.Items
	}()

	// fetch recent events
	wg.Add(1)
	go func() {
		defer wg.Done()
		list, err := c.clientset.CoreV1().Events(c.namespace).List(ctx, metav1.ListOptions{
			Limit: 50,
		})
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			errs = append(errs, errors.Wrap(err, "list events"))
			return
		}
		report.Events = list.Items
	}()

	wg.Wait()

	if len(errs) > 0 {
		return report, fmt.Errorf("partial fetch: %v", errs)
	}

	return report, nil
}

// DeploymentHealth returns the health satus and a description for a deployment
func DeploymentHealth(d appsv1.Deployment) (HealthStatus, string) {
	desired := int32(0)
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}

	if desired == 0 {
		return HealthOK, "scaled to zero"
	}

	ready := d.Status.ReadyReplicas
	if ready == desired {
		return HealthOK, "ready"
	}

	if d.Status.UnavailableReplicas > 0 {
		return HealthFailed, fmt.Sprintf("%d/%d unavailable", d.Status.UnavailableReplicas, desired)
	}

	return HealthDegraded, fmt.Sprintf("%d/%d ready", ready, desired)
}

// PodRestarts returns total restart count across all containers
func PodRestarts(p corev1.Pod) int32 {
	var total int32
	for _, cs := range p.Status.ContainerStatuses {
		total += cs.RestartCount
	}
	return total
}

// PodReadiness returns ready/total container counts
func PodReadiness(p corev1.Pod) (ready, total int) {
	total = len(p.Status.ContainerStatuses)
	for _, cs := range p.Status.ContainerStatuses {
		if cs.Ready {
			ready++
		}
	}
	return
}
