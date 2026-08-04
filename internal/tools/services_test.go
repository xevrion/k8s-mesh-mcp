package tools

import (
	"context"
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes/fake"
)

func service(namespace, name string, selector map[string]string, ports ...corev1.ServicePort) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec: corev1.ServiceSpec{
			Type:      corev1.ServiceTypeClusterIP,
			ClusterIP: "10.96.0.10",
			Selector:  selector,
			Ports:     ports,
		},
	}
}

func TestListServices(t *testing.T) {
	web := service("default", "web", map[string]string{"app": "web"}, corev1.ServicePort{
		Name:       "http",
		Port:       80,
		TargetPort: intstr.FromInt32(8080),
		Protocol:   corev1.ProtocolTCP,
	})
	api := service("backend", "api", map[string]string{"app": "api"}, corev1.ServicePort{
		Port:     9090,
		Protocol: corev1.ProtocolTCP,
	})

	tests := []struct {
		name      string
		objects   []runtime.Object
		namespace string
		want      []Service
	}{
		{
			name:      "empty cluster",
			namespace: "",
			want:      []Service{},
		},
		{
			name:      "single namespace",
			objects:   []runtime.Object{web, api},
			namespace: "default",
			want: []Service{{
				Name:      "web",
				Namespace: "default",
				Type:      "ClusterIP",
				ClusterIP: "10.96.0.10",
				Ports:     []ServicePort{{Name: "http", Port: 80, TargetPort: "8080", Protocol: "TCP"}},
				Selector:  map[string]string{"app": "web"},
			}},
		},
		{
			name:      "all namespaces",
			objects:   []runtime.Object{web, api},
			namespace: "",
			want: []Service{
				{
					Name:      "api",
					Namespace: "backend",
					Type:      "ClusterIP",
					ClusterIP: "10.96.0.10",
					Ports:     []ServicePort{{Port: 9090, TargetPort: "0", Protocol: "TCP"}},
					Selector:  map[string]string{"app": "api"},
				},
				{
					Name:      "web",
					Namespace: "default",
					Type:      "ClusterIP",
					ClusterIP: "10.96.0.10",
					Ports:     []ServicePort{{Name: "http", Port: 80, TargetPort: "8080", Protocol: "TCP"}},
					Selector:  map[string]string{"app": "web"},
				},
			},
		},
		{
			name:      "no services in namespace",
			objects:   []runtime.Object{web},
			namespace: "other",
			want:      []Service{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := New(fake.NewClientset(tt.objects...))
			_, got, err := tr.ListServices(context.Background(), nil, ListServicesInput{Namespace: tt.namespace})
			if err != nil {
				t.Fatalf("ListServices: %v", err)
			}
			if !reflect.DeepEqual(got.Services, tt.want) {
				t.Errorf("got %+v, want %+v", got.Services, tt.want)
			}
		})
	}
}
