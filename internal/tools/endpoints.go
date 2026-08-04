package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type GetServiceEndpointsInput struct {
	Service   string `json:"service" jsonschema:"Name of the service."`
	Namespace string `json:"namespace" jsonschema:"Namespace of the service."`
}

type Endpoint struct {
	Pod     string `json:"pod,omitempty"`
	Address string `json:"address"`
	Ready   bool   `json:"ready"`
	Node    string `json:"node,omitempty"`
}

type GetServiceEndpointsOutput struct {
	Service   string     `json:"service"`
	Namespace string     `json:"namespace"`
	Endpoints []Endpoint `json:"endpoints"`
}

// GetServiceEndpoints reads EndpointSlices rather than the legacy Endpoints
// API, which is deprecated since Kubernetes 1.33.
func (t *Tools) GetServiceEndpoints(ctx context.Context, _ *mcp.CallToolRequest, in GetServiceEndpointsInput) (*mcp.CallToolResult, GetServiceEndpointsOutput, error) {
	if in.Service == "" || in.Namespace == "" {
		return nil, GetServiceEndpointsOutput{}, fmt.Errorf("service and namespace must not be empty")
	}
	if _, err := t.client.CoreV1().Services(in.Namespace).Get(ctx, in.Service, metav1.GetOptions{}); err != nil {
		return nil, GetServiceEndpointsOutput{}, fmt.Errorf("getting service %s/%s: %w", in.Namespace, in.Service, err)
	}
	slices, err := t.client.DiscoveryV1().EndpointSlices(in.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: discoveryv1.LabelServiceName + "=" + in.Service,
	})
	if err != nil {
		return nil, GetServiceEndpointsOutput{}, fmt.Errorf("listing endpoint slices for %s/%s: %w", in.Namespace, in.Service, err)
	}
	out := GetServiceEndpointsOutput{
		Service:   in.Service,
		Namespace: in.Namespace,
		Endpoints: []Endpoint{},
	}
	for _, slice := range slices.Items {
		for _, ep := range slice.Endpoints {
			// Per the EndpointSlice API, a nil Ready condition means
			// "unknown" and should be treated as serving.
			ready := ep.Conditions.Ready == nil || *ep.Conditions.Ready
			var pod, node string
			if ep.TargetRef != nil && ep.TargetRef.Kind == "Pod" {
				pod = ep.TargetRef.Name
			}
			if ep.NodeName != nil {
				node = *ep.NodeName
			}
			for _, addr := range ep.Addresses {
				out.Endpoints = append(out.Endpoints, Endpoint{
					Pod:     pod,
					Address: addr,
					Ready:   ready,
					Node:    node,
				})
			}
		}
	}
	return nil, out, nil
}
