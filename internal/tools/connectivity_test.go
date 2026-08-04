package tools

import (
	"context"
	"reflect"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

func pod(namespace, name string, podLabels map[string]string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: podLabels},
		Spec: corev1.PodSpec{
			NodeName:           "node-a",
			ServiceAccountName: "default",
			DNSPolicy:          corev1.DNSClusterFirst,
			Containers: []corev1.Container{{
				Name: "app",
				Ports: []corev1.ContainerPort{{
					Name:          "http",
					ContainerPort: 8080,
					Protocol:      corev1.ProtocolTCP,
				}},
			}},
		},
		Status: corev1.PodStatus{
			Phase:  corev1.PodRunning,
			PodIP:  "10.244.1.5",
			HostIP: "172.18.0.2",
		},
	}
}

func TestDescribePodConnectivity(t *testing.T) {
	webPod := pod("default", "web-1", map[string]string{"app": "web", "tier": "frontend"})

	webSvc := service("default", "web", map[string]string{"app": "web"})
	allFrontend := service("default", "frontend", map[string]string{"tier": "frontend"})
	apiSvc := service("default", "api", map[string]string{"app": "api"})
	headless := service("default", "external", nil)

	tests := []struct {
		name    string
		objects []runtime.Object
		input   DescribePodConnectivityInput
		want    DescribePodConnectivityOutput
		wantErr string
	}{
		{
			name:    "pod not found",
			input:   DescribePodConnectivityInput{Pod: "missing", Namespace: "default"},
			wantErr: "not found",
		},
		{
			name:    "empty input rejected",
			input:   DescribePodConnectivityInput{},
			wantErr: "must not be empty",
		},
		{
			name:    "selected by matching services only",
			objects: []runtime.Object{webPod, webSvc, allFrontend, apiSvc, headless},
			input:   DescribePodConnectivityInput{Pod: "web-1", Namespace: "default"},
			want: DescribePodConnectivityOutput{
				Pod:            "web-1",
				Namespace:      "default",
				Phase:          "Running",
				PodIP:          "10.244.1.5",
				HostIP:         "172.18.0.2",
				Node:           "node-a",
				Labels:         map[string]string{"app": "web", "tier": "frontend"},
				ContainerPorts: []ContainerPort{{Container: "app", Name: "http", Port: 8080, Protocol: "TCP"}},
				SelectedBy: []SelectingService{
					{Service: "frontend", ClusterIP: "10.96.0.10", Ports: []ServicePort{}},
					{Service: "web", ClusterIP: "10.96.0.10", Ports: []ServicePort{}},
				},
				HostNetwork:    false,
				ServiceAccount: "default",
				DNSPolicy:      "ClusterFirst",
			},
		},
		{
			name:    "selected by nothing",
			objects: []runtime.Object{pod("default", "lonely", map[string]string{"app": "lonely"}), apiSvc},
			input:   DescribePodConnectivityInput{Pod: "lonely", Namespace: "default"},
			want: DescribePodConnectivityOutput{
				Pod:            "lonely",
				Namespace:      "default",
				Phase:          "Running",
				PodIP:          "10.244.1.5",
				HostIP:         "172.18.0.2",
				Node:           "node-a",
				Labels:         map[string]string{"app": "lonely"},
				ContainerPorts: []ContainerPort{{Container: "app", Name: "http", Port: 8080, Protocol: "TCP"}},
				SelectedBy:     []SelectingService{},
				HostNetwork:    false,
				ServiceAccount: "default",
				DNSPolicy:      "ClusterFirst",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := New(fake.NewClientset(tt.objects...))
			_, got, err := tr.DescribePodConnectivity(context.Background(), nil, tt.input)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got err %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("DescribePodConnectivity: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
