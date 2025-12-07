package k8s

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/cache"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/errors"
	"git.assilvestrar.club/lourenco/gok8ctl/internal/retry"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client is a struct that wraps the K8s clientset with convenience methods.
type Client struct {
	cache     *cache.Cache
	clientset kubernetes.Interface
	config    *rest.Config
	namespace string
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithNamespace sets the default namespace for operations.
func WithNamespace(ns string) ClientOption {
	return func(c *Client) {
		if ns != "" {
			c.namespace = ns
		}
	}
}

// NewClient creates a new K8s client.
func NewClient(kcfg string, opts ...ClientOption) (*Client, error) {
	config, err := loadConfig(kcfg) // we first try to load the kubeconfig
	if err != nil {
		return nil, errors.Wrap(err, "load kubeconfig")
	}

	clientset, err := kubernetes.NewForConfig(config) // load the clientset
	if err != nil {
		return nil, errors.Wrap(err, "create clientset")
	}

	c := &Client{
		clientset: clientset,
		config:    config,
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	for _, opt := range opts {
		opt(c) // here we pass each new *Client as an argument
	}

	return c, nil
}

// loadConfig loads the kubeconfig in order from either: explicit path, then the
// env variable, then the default location, and finally the in-cluster config
func loadConfig(kubeconfig string) (*rest.Config, error) {
	paths := []string{kubeconfig}

	if envPath := os.Getenv("KUBECONFIG"); envPath != "" {
		paths = append(paths, envPath) // load the env path if not empty
	}

	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".kube", "config"))
	}

	var lastErr error
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			cfg, errCfg := clientcmd.BuildConfigFromFlags("", p)
			if errCfg == nil {
				return cfg, nil
			}
			lastErr = errCfg
		}
	}

	// we try in-cluster config as fallback
	if cfg, err := rest.InClusterConfig(); err == nil {
		return cfg, nil
	}

	if lastErr != nil {
		return nil, lastErr
	}

	return nil, errors.ErrNotFound
}

// Namespace returns the client's configured namespace.
func (c *Client) Namespace() string {
	return c.namespace
}

// Clientset returns the underlying kubernetes.Interface for advanced operations.
func (c *Client) Clientset() kubernetes.Interface {
	return c.clientset
}

// RESTConfig returns the underlying rest.Config for operations requiring it.
func (c *Client) RESTConfig() *rest.Config {
	return c.config
}

// GetPod retrieves a single pod by name.
func (c *Client) GetPod(ctx context.Context, name string) (*corev1.Pod, error) {
	return c.clientset.CoreV1().Pods(c.namespace).Get(ctx, name, metav1.GetOptions{})
}

// ListPods lists pods matching the given label selector.
func (c *Client) ListPods(ctx context.Context, selector string) (*corev1.PodList, error) {
	return c.clientset.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
}

// GetDeployment retrieves a deployment by name.
func (c *Client) GetDeployment(ctx context.Context, name string) (*appsv1.Deployment, error) {
	return c.clientset.AppsV1().Deployments(c.namespace).Get(ctx, name, metav1.GetOptions{})
}

// GetService retrieves a service by name.
func (c *Client) GetService(ctx context.Context, name string) (*corev1.Service, error) {
	return c.clientset.CoreV1().Services(c.namespace).Get(ctx, name, metav1.GetOptions{})
}

// GetPodsForResource finds all pods matching a deployment, service, or direct
// pod name. It tries resources in order: deployment -> service -> direct pod.
func (c *Client) GetPodsFromResource(ctx context.Context, name string) ([]*corev1.Pod, error) {
	// we try the deployment first
	if deployment, err := c.GetDeploymentWithRetry(ctx, name); err == nil {
		selector, err := metav1.LabelSelectorAsSelector(deployment.Spec.Selector)
		if err != nil {
			return nil, errors.NewResourceError("deployment", name, err)
		}
		return c.getPodsForSelector(ctx, selector)
	}

	// we try to get the service
	if svc, err := c.GetServiceWithRetry(ctx, name); err == nil && len(svc.Spec.Selector) > 0 {
		selector := labels.SelectorFromSet(svc.Spec.Selector)
		return c.getPodsForSelector(ctx, selector)
	}

	// try directly the pod name
	if pod, err := c.GetPodWithRetry(ctx, name); err == nil {
		return []*corev1.Pod{pod}, nil
	}

	return nil, errors.NotFound("resource", name)
}

// getPodsForSelector finds all pods from a given selector
func (c *Client) getPodsForSelector(ctx context.Context, selector labels.Selector) ([]*corev1.Pod, error) {
	return c.ListPodsWithCache(ctx, selector.String())
}

func (c *Client) ListPodsWithCache(ctx context.Context, selector string) ([]*corev1.Pod, error) {
	cacheKey := fmt.Sprintf("podlist:%s:%s", c.namespace, selector)

	if cached, ok := c.cache.Get(cacheKey); ok {
		if pods, ok := cached.([]*corev1.Pod); ok {
			return pods, nil
		}
	}

	var pods []*corev1.Pod
	err := retry.Do(ctx, retry.DefaultConfig(), func() error {
		list, err := c.ListPods(ctx, selector)
		if err != nil {
			return errors.Wrap(err, "listing pods")
		}

		pods = make([]*corev1.Pod, len(list.Items))
		for i := range list.Items {
			pods[i] = &list.Items[i]
		}
		return nil
	})

	if err == nil {
		c.cache.Set(cacheKey, pods)
	}

	return pods, err
}

func (c *Client) GetPodWithRetry(ctx context.Context, name string) (*corev1.Pod, error) {
	cacheKey := fmt.Sprintf("pod:%s:%s", c.namespace, name)

	// checking cache first
	if cached, ok := c.cache.Get(cacheKey); ok {
		if pod, ok := cached.(*corev1.Pod); ok {
			return pod, nil
		}
	}

	// not cached
	var pod *corev1.Pod
	err := retry.Do(ctx, retry.DefaultConfig(), func() error {
		p, err := c.GetPod(ctx, name)
		if err != nil {
			return errors.Wrap(err, "getting pod")
		}
		pod = p
		return nil
	})

	// caching successful result
	if err == nil {
		c.cache.Set(cacheKey, pod)
	}

	return pod, err
}

func (c *Client) GetDeploymentWithRetry(ctx context.Context, name string) (*appsv1.Deployment, error) {
	cacheKey := fmt.Sprintf("deployment:%s:%s", c.namespace, name)

	// checking cache first
	if cached, ok := c.cache.Get(cacheKey); ok {
		if deploy, ok := cached.(*appsv1.Deployment); ok {
			return deploy, nil
		}
	}

	// not cached
	var deployment *appsv1.Deployment
	err := retry.Do(ctx, retry.DefaultConfig(), func() error {
		d, err := c.GetDeployment(ctx, name)
		if err != nil {
			return errors.Wrap(err, "getting deployment")
		}
		deployment = d
		return nil
	})

	// caching successful result
	if err == nil {
		c.cache.Set(cacheKey, deployment)
	}

	return deployment, err
}

func (c *Client) GetServiceWithRetry(ctx context.Context, name string) (*corev1.Service, error) {
	cacheKey := fmt.Sprintf("service:%s:%s", c.namespace, name)

	// checking cache first
	if cached, ok := c.cache.Get(cacheKey); ok {
		if service, ok := cached.(*corev1.Service); ok {
			return service, nil
		}
	}

	// not cached
	var service *corev1.Service
	err := retry.Do(ctx, retry.DefaultConfig(), func() error {
		s, err := c.GetService(ctx, name)
		if err != nil {
			return errors.Wrap(err, "getting service")
		}
		service = s
		return nil
	})

	// caching successful result
	if err == nil {
		c.cache.Set(cacheKey, service)
	}

	return service, err
}
