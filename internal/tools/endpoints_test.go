package tools

import (
	"context"
	"reflect"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

func endpointSlice(namespace, name, serviceName string, endpoints ...discoveryv1.Endpoint) *discoveryv1.EndpointSlice {
	return &discoveryv1.EndpointSlice{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: namespace,
			Name:      name,
			Labels:    map[string]string{discoveryv1.LabelServiceName: serviceName},
		},
		AddressType: discoveryv1.AddressTypeIPv4,
		Endpoints:   endpoints,
	}
}

func podEndpoint(podName, address, nodeName string, ready *bool) discoveryv1.Endpoint {
	return discoveryv1.Endpoint{
		Addresses:  []string{address},
		Conditions: discoveryv1.EndpointConditions{Ready: ready},
		TargetRef:  &corev1.ObjectReference{Kind: "Pod", Name: podName},
		NodeName:   &nodeName,
	}
}

func boolPtr(b bool) *bool { return &b }

func TestGetServiceEndpoints(t *testing.T) {
	web := service("default", "web", map[string]string{"app": "web"})

	tests := []struct {
		name    string
		objects []runtime.Object
		input   GetServiceEndpointsInput
		want    []Endpoint
		wantErr string
	}{
		{
			name:    "service not found",
			input:   GetServiceEndpointsInput{Service: "missing", Namespace: "default"},
			wantErr: "not found",
		},
		{
			name:    "empty input rejected",
			input:   GetServiceEndpointsInput{},
			wantErr: "must not be empty",
		},
		{
			name:    "service with no endpoints",
			objects: []runtime.Object{web},
			input:   GetServiceEndpointsInput{Service: "web", Namespace: "default"},
			want:    []Endpoint{},
		},
		{
			name: "ready and unready endpoints",
			objects: []runtime.Object{
				web,
				endpointSlice("default", "web-abc", "web",
					podEndpoint("web-1", "10.244.1.5", "node-a", boolPtr(true)),
					podEndpoint("web-2", "10.244.2.7", "node-b", boolPtr(false)),
				),
			},
			input: GetServiceEndpointsInput{Service: "web", Namespace: "default"},
			want: []Endpoint{
				{Pod: "web-1", Address: "10.244.1.5", Ready: true, Node: "node-a"},
				{Pod: "web-2", Address: "10.244.2.7", Ready: false, Node: "node-b"},
			},
		},
		{
			name: "nil ready condition treated as ready",
			objects: []runtime.Object{
				web,
				endpointSlice("default", "web-abc", "web",
					podEndpoint("web-1", "10.244.1.5", "node-a", nil),
				),
			},
			input: GetServiceEndpointsInput{Service: "web", Namespace: "default"},
			want:  []Endpoint{{Pod: "web-1", Address: "10.244.1.5", Ready: true, Node: "node-a"}},
		},
		{
			name: "slices for other services ignored",
			objects: []runtime.Object{
				web,
				endpointSlice("default", "other-abc", "other",
					podEndpoint("other-1", "10.244.9.9", "node-a", boolPtr(true)),
				),
			},
			input: GetServiceEndpointsInput{Service: "web", Namespace: "default"},
			want:  []Endpoint{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := New(fake.NewClientset(tt.objects...))
			_, got, err := tr.GetServiceEndpoints(context.Background(), nil, tt.input)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got err %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetServiceEndpoints: %v", err)
			}
			if !reflect.DeepEqual(got.Endpoints, tt.want) {
				t.Errorf("got %+v, want %+v", got.Endpoints, tt.want)
			}
		})
	}
}
