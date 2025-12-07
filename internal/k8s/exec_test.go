package k8s

import (
	"context"
	"testing"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/cache"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestGetContainerName_Explicit(t *testing.T) {
	c := &Client{
		clientset: fake.NewClientset(),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	got, err := c.GetContainerName(context.Background(), "any-pod", "my-container")
	if err != nil {
		t.Fatalf("GetContainerName() error = %v", err)
	}
	if got != "my-container" {
		t.Errorf("GetContainerName() = %q; want my-container", got)
	}
}

func TestGetContainerName_SingleContainer(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "nginx", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "nginx"}},
		},
	}
	c := &Client{
		clientset: fake.NewClientset(pod),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	got, err := c.GetContainerName(context.Background(), "nginx", "")
	if err != nil {
		t.Fatalf("GetContainerName() error = %v", err)
	}
	if got != "nginx" {
		t.Errorf("GetContainerName() = %q; want nginx", got)
	}
}

func TestGetContainerName_MultipleContainers(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "multi", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{Name: "app"},
				{Name: "sidecar"},
			},
		},
	}
	c := &Client{
		clientset: fake.NewClientset(pod),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	_, err := c.GetContainerName(context.Background(), "multi", "")
	if err == nil {
		t.Error("GetContainerName() expected error for multiple containers")
	}
}

func TestGetContainerName_PodNotFound(t *testing.T) {
	c := &Client{
		clientset: fake.NewClientset(),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	_, err := c.GetContainerName(context.Background(), "missing", "")
	if err == nil {
		t.Error("GetContainerName() expected error for missing pod")
	}
}
