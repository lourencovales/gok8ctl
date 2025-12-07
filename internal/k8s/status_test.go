package k8s

import (
	"context"
	"testing"
	"time"

	"git.assilvestrar.club/lourenco/gok8ctl/internal/cache"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestGetNamespaceStatus(t *testing.T) {
	replicas := int32(1)
	deploy := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "default"}, Spec: appsv1.DeploymentSpec{Replicas: &replicas}}
	svc := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"}}
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default"}}
	event := &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: "evt-1", Namespace: "default"}}

	c := &Client{
		clientset: fake.NewClientset(deploy, svc, pod, event),
		namespace: "default",
		cache:     cache.New(5 * time.Minute),
	}

	report, err := c.GetNamespaceStatus(context.Background())
	if err != nil {
		t.Fatalf("GetNamespaceStatus() error = %v", err)
	}

	if report.Namespace != "default" {
		t.Errorf("Namespace = %q; want default", report.Namespace)
	}
	if len(report.Deployments) != 1 {
		t.Errorf("Deployments = %d; want 1", len(report.Deployments))
	}
	if len(report.Services) != 1 {
		t.Errorf("Services = %d; want 1", len(report.Services))
	}
	if len(report.Pods) != 1 {
		t.Errorf("Pods = %d; want 1", len(report.Pods))
	}
	if len(report.Events) != 1 {
		t.Errorf("Events = %d; want 1", len(report.Events))
	}
	if report.FetchedAt.IsZero() {
		t.Error("FetchedAt is zero")
	}
}

func TestDeploymentHealth(t *testing.T) {
	tests := []struct {
		name       string
		deploy     appsv1.Deployment
		wantStatus HealthStatus
		wantMsg    string
	}{
		{
			name: "scaled to zero",
			deploy: appsv1.Deployment{
				Spec: appsv1.DeploymentSpec{Replicas: ptr(int32(0))},
			},
			wantStatus: HealthOK,
			wantMsg:    "scaled to zero",
		},
		{
			name: "all ready",
			deploy: appsv1.Deployment{
				Spec:   appsv1.DeploymentSpec{Replicas: ptr(int32(3))},
				Status: appsv1.DeploymentStatus{ReadyReplicas: 3},
			},
			wantStatus: HealthOK,
			wantMsg:    "ready",
		},
		{
			name: "unavailable",
			deploy: appsv1.Deployment{
				Spec:   appsv1.DeploymentSpec{Replicas: ptr(int32(3))},
				Status: appsv1.DeploymentStatus{ReadyReplicas: 1, UnavailableReplicas: 2},
			},
			wantStatus: HealthFailed,
			wantMsg:    "2/3 unavailable",
		},
		{
			name: "degraded",
			deploy: appsv1.Deployment{
				Spec:   appsv1.DeploymentSpec{Replicas: ptr(int32(3))},
				Status: appsv1.DeploymentStatus{ReadyReplicas: 2},
			},
			wantStatus: HealthDegraded,
			wantMsg:    "2/3 ready",
		},
		{
			name:       "nil replicas",
			deploy:     appsv1.Deployment{},
			wantStatus: HealthOK,
			wantMsg:    "scaled to zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, msg := DeploymentHealth(tt.deploy)
			if status != tt.wantStatus {
				t.Errorf("status = %v; want %v", status, tt.wantStatus)
			}
			if msg != tt.wantMsg {
				t.Errorf("msg = %q; want %q", msg, tt.wantMsg)
			}
		})
	}
}

func TestPodRestarts(t *testing.T) {
	tests := []struct {
		name string
		pod  corev1.Pod
		want int32
	}{
		{
			name: "no containers",
			pod:  corev1.Pod{},
			want: 0,
		},
		{
			name: "single container",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					ContainerStatuses: []corev1.ContainerStatus{{RestartCount: 5}},
				},
			},
			want: 5,
		},
		{
			name: "multiple containers",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					ContainerStatuses: []corev1.ContainerStatus{
						{RestartCount: 2},
						{RestartCount: 3},
						{RestartCount: 1},
					},
				},
			},
			want: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PodRestarts(tt.pod)
			if got != tt.want {
				t.Errorf("PodRestarts() = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestPodReadiness(t *testing.T) {
	tests := []struct {
		name      string
		pod       corev1.Pod
		wantReady int
		wantTotal int
	}{
		{
			name:      "no containers",
			pod:       corev1.Pod{},
			wantReady: 0,
			wantTotal: 0,
		},
		{
			name: "all ready",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					ContainerStatuses: []corev1.ContainerStatus{
						{Ready: true},
						{Ready: true},
					},
				},
			},
			wantReady: 2,
			wantTotal: 2,
		},
		{
			name: "partial",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					ContainerStatuses: []corev1.ContainerStatus{
						{Ready: true},
						{Ready: false},
						{Ready: true},
					},
				},
			},
			wantReady: 2,
			wantTotal: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ready, total := PodReadiness(tt.pod)
			if ready != tt.wantReady || total != tt.wantTotal {
				t.Errorf("PodReadiness() = %d/%d; want %d/%d", ready, total, tt.wantReady, tt.wantTotal)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
