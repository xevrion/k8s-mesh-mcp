package tools

import (
	"context"
	"fmt"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ListServicesInput struct {
	Namespace string `json:"namespace,omitempty" jsonschema:"Namespace to list services in. Empty lists all namespaces."`
}

type ServicePort struct {
	Name       string `json:"name,omitempty"`
	Port       int32  `json:"port"`
	TargetPort string `json:"targetPort,omitempty"`
	Protocol   string `json:"protocol"`
}

type Service struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      string            `json:"type"`
	ClusterIP string            `json:"clusterIP,omitempty"`
	Ports     []ServicePort     `json:"ports,omitempty"`
	Selector  map[string]string `json:"selector,omitempty"`
}

type ListServicesOutput struct {
	Services []Service `json:"services"`
}

func (t *Tools) ListServices(ctx context.Context, _ *mcp.CallToolRequest, in ListServicesInput) (*mcp.CallToolResult, ListServicesOutput, error) {
	list, err := t.client.CoreV1().Services(in.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, ListServicesOutput{}, fmt.Errorf("listing services: %w", err)
	}
	out := ListServicesOutput{Services: make([]Service, 0, len(list.Items))}
	for _, svc := range list.Items {
		out.Services = append(out.Services, Service{
			Name:      svc.Name,
			Namespace: svc.Namespace,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Ports:     servicePorts(svc.Spec.Ports),
			Selector:  svc.Spec.Selector,
		})
	}
	sort.Slice(out.Services, func(i, j int) bool {
		a, b := out.Services[i], out.Services[j]
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		return a.Name < b.Name
	})
	return nil, out, nil
}

func servicePorts(ports []corev1.ServicePort) []ServicePort {
	out := make([]ServicePort, 0, len(ports))
	for _, p := range ports {
		out = append(out, ServicePort{
			Name:       p.Name,
			Port:       p.Port,
			TargetPort: p.TargetPort.String(),
			Protocol:   string(p.Protocol),
		})
	}
	return out
}
