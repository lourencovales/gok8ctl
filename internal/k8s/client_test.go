package k8s

import (
	"context"
	"testing"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/cache"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

func newTestClient(objs ...runtime.Object) *Client {
	return &Client{
		clientset: fake.NewClientset(objs...),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}
}

func TestWithNamespace(t *testing.T) {
	c := &Client{namespace: "default"}

	WithNamespace("custom")(c)
	if c.namespace != "custom" {
		t.Errorf("namespace = %q; want custom", c.namespace)
	}

	WithNamespace("")(c)
	if c.namespace != "custom" {
		t.Errorf("empty namespace changed value to %q", c.namespace)
	}
}

func TestClient_Namespace(t *testing.T) {
	c := &Client{namespace: "test-ns"}
	if got := c.Namespace(); got != "test-ns" {
		t.Errorf("Namespace() = %q; want test-ns", got)
	}
}

func TestClient_GetPod(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "nginx", Namespace: "default"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "nginx", Image: "nginx:latest"}}},
	}
	c := newTestClient(pod)

	got, err := c.GetPod(context.Background(), "nginx")
	if err != nil {
		t.Fatalf("GetPod() error = %v", err)
	}
	if got.Name != "nginx" {
		t.Errorf("GetPod().Name = %q; want nginx", got.Name)
	}
}

func TestClient_GetPod_NotFound(t *testing.T) {
	c := newTestClient()

	_, err := c.GetPod(context.Background(), "missing")
	if err == nil {
		t.Error("GetPod() expected error for missing pod")
	}
}

func TestClient_ListPods(t *testing.T) {
	pods := []corev1.Pod{
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default", Labels: map[string]string{"app": "web"}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-2", Namespace: "default", Labels: map[string]string{"app": "web"}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-3", Namespace: "default", Labels: map[string]string{"app": "api"}}},
	}
	c := newTestClient(&pods[0], &pods[1], &pods[2])

	list, err := c.ListPods(context.Background(), "app=web")
	if err != nil {
		t.Fatalf("ListPods() error = %v", err)
	}
	if len(list.Items) != 2 {
		t.Errorf("ListPods() = %d items; want 2", len(list.Items))
	}
}

func TestClient_GetDeployment(t *testing.T) {
	replicas := int32(3)
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "default"},
		Spec:       appsv1.DeploymentSpec{Replicas: &replicas},
	}
	c := newTestClient(deploy)

	got, err := c.GetDeployment(context.Background(), "web")
	if err != nil {
		t.Fatalf("GetDeployment() error = %v", err)
	}
	if got.Name != "web" {
		t.Errorf("GetDeployment().Name = %q; want web", got.Name)
	}
}

func TestClient_GetService(t *testing.T) {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
		Spec:       corev1.ServiceSpec{Ports: []corev1.ServicePort{{Port: 80}}},
	}
	c := newTestClient(svc)

	got, err := c.GetService(context.Background(), "api")
	if err != nil {
		t.Fatalf("GetService() error = %v", err)
	}
	if got.Name != "api" {
		t.Errorf("GetService().Name = %q; want api", got.Name)
	}
}

func TestClient_GetPodsFromResource_Deployment(t *testing.T) {
	replicas := int32(2)
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}},
		},
	}
	pod1 := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "web-abc", Namespace: "default", Labels: map[string]string{"app": "web"}}}
	pod2 := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "web-def", Namespace: "default", Labels: map[string]string{"app": "web"}}}

	c := newTestClient(deploy, pod1, pod2)

	pods, err := c.GetPodsFromResource(context.Background(), "web")
	if err != nil {
		t.Fatalf("GetPodsFromResource() error = %v", err)
	}
	if len(pods) != 2 {
		t.Errorf("GetPodsFromResource() = %d pods; want 2", len(pods))
	}
}

func TestClient_GetPodsFromResource_Service(t *testing.T) {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
		Spec:       corev1.ServiceSpec{Selector: map[string]string{"app": "api"}},
	}
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "api-pod", Namespace: "default", Labels: map[string]string{"app": "api"}}}

	c := newTestClient(svc, pod)

	pods, err := c.GetPodsFromResource(context.Background(), "api")
	if err != nil {
		t.Fatalf("GetPodsFromResource() error = %v", err)
	}
	if len(pods) != 1 || pods[0].Name != "api-pod" {
		t.Errorf("GetPodsFromResource() = %v; want [api-pod]", pods)
	}
}

func TestClient_GetPodsFromResource_DirectPod(t *testing.T) {
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "standalone", Namespace: "default"}}

	c := newTestClient(pod)

	pods, err := c.GetPodsFromResource(context.Background(), "standalone")
	if err != nil {
		t.Fatalf("GetPodsFromResource() error = %v", err)
	}
	if len(pods) != 1 || pods[0].Name != "standalone" {
		t.Errorf("GetPodsFromResource() = %v; want [standalone]", pods)
	}
}

func TestClient_GetPodsFromResource_NotFound(t *testing.T) {
	c := newTestClient()

	_, err := c.GetPodsFromResource(context.Background(), "missing")
	if err == nil {
		t.Error("GetPodsFromResource() expected error for missing resource")
	}
}

func TestClient_GetPodWithRetry_Cached(t *testing.T) {
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "nginx", Namespace: "default"}}
	c := newTestClient(pod)

	// first call
	got1, err := c.GetPodWithRetry(context.Background(), "nginx")
	if err != nil {
		t.Fatalf("first call error = %v", err)
	}

	// second call should use cache
	got2, err := c.GetPodWithRetry(context.Background(), "nginx")
	if err != nil {
		t.Fatalf("second call error = %v", err)
	}

	if got1 != got2 {
		t.Error("expected same pointer from cache")
	}
}

func TestClient_GetDeploymentWithRetry(t *testing.T) {
	replicas := int32(1)
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default"},
		Spec:       appsv1.DeploymentSpec{Replicas: &replicas},
	}
	c := newTestClient(deploy)

	got, err := c.GetDeploymentWithRetry(context.Background(), "app")
	if err != nil {
		t.Fatalf("GetDeploymentWithRetry() error = %v", err)
	}
	if got.Name != "app" {
		t.Errorf("Name = %q; want app", got.Name)
	}
}

func TestClient_GetServiceWithRetry(t *testing.T) {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: "svc", Namespace: "default"},
	}
	c := newTestClient(svc)

	got, err := c.GetServiceWithRetry(context.Background(), "svc")
	if err != nil {
		t.Fatalf("GetServiceWithRetry() error = %v", err)
	}
	if got.Name != "svc" {
		t.Errorf("Name = %q; want svc", got.Name)
	}
}

func TestClient_ListPodsWithCache(t *testing.T) {
	pods := []corev1.Pod{
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default", Labels: map[string]string{"app": "web"}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-2", Namespace: "default", Labels: map[string]string{"app": "web"}}},
	}
	c := newTestClient(&pods[0], &pods[1])

	// first call
	got1, err := c.ListPodsWithCache(context.Background(), "app=web")
	if err != nil {
		t.Fatalf("first call error = %v", err)
	}
	if len(got1) != 2 {
		t.Errorf("first call = %d pods; want 2", len(got1))
	}

	// second call should use cache
	got2, err := c.ListPodsWithCache(context.Background(), "app=web")
	if err != nil {
		t.Fatalf("second call error = %v", err)
	}

	// same slice pointer from cache
	if &got1[0] != &got2[0] {
		t.Error("expected same slice from cache")
	}
}

func TestClient_ListPodsWithCache_DifferentSelectors(t *testing.T) {
	pods := []corev1.Pod{
		{ObjectMeta: metav1.ObjectMeta{Name: "web-1", Namespace: "default", Labels: map[string]string{"app": "web"}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "api-1", Namespace: "default", Labels: map[string]string{"app": "api"}}},
	}
	c := newTestClient(&pods[0], &pods[1])

	web, _ := c.ListPodsWithCache(context.Background(), "app=web")
	api, _ := c.ListPodsWithCache(context.Background(), "app=api")

	if len(web) != 1 || web[0].Name != "web-1" {
		t.Errorf("web pods = %v; want [web-1]", web)
	}
	if len(api) != 1 || api[0].Name != "api-1" {
		t.Errorf("api pods = %v; want [api-1]", api)
	}
}
