package tools

import (
	"context"
	"fmt"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

type DescribePodConnectivityInput struct {
	Pod       string `json:"pod" jsonschema:"Name of the pod."`
	Namespace string `json:"namespace" jsonschema:"Namespace of the pod."`
}

type ContainerPort struct {
	Container string `json:"container"`
	Name      string `json:"name,omitempty"`
	Port      int32  `json:"port"`
	Protocol  string `json:"protocol"`
}

type SelectingService struct {
	Service   string        `json:"service"`
	ClusterIP string        `json:"clusterIP,omitempty"`
	Ports     []ServicePort `json:"ports,omitempty"`
}

type DescribePodConnectivityOutput struct {
	Pod            string             `json:"pod"`
	Namespace      string             `json:"namespace"`
	Phase          string             `json:"phase"`
	PodIP          string             `json:"podIP,omitempty"`
	HostIP         string             `json:"hostIP,omitempty"`
	Node           string             `json:"node,omitempty"`
	Labels         map[string]string  `json:"labels,omitempty"`
	ContainerPorts []ContainerPort    `json:"containerPorts,omitempty"`
	SelectedBy     []SelectingService `json:"selectedBy"`
	HostNetwork    bool               `json:"hostNetwork"`
	ServiceAccount string             `json:"serviceAccount,omitempty"`
	DNSPolicy      string             `json:"dnsPolicy,omitempty"`
}

// DescribePodConnectivity is the inverse of a service's selector: it reports
// which services in the namespace select the given pod, alongside the pod's
// network-relevant metadata.
func (t *Tools) DescribePodConnectivity(ctx context.Context, _ *mcp.CallToolRequest, in DescribePodConnectivityInput) (*mcp.CallToolResult, DescribePodConnectivityOutput, error) {
	if in.Pod == "" || in.Namespace == "" {
		return nil, DescribePodConnectivityOutput{}, fmt.Errorf("pod and namespace must not be empty")
	}
	pod, err := t.client.CoreV1().Pods(in.Namespace).Get(ctx, in.Pod, metav1.GetOptions{})
	if err != nil {
		return nil, DescribePodConnectivityOutput{}, fmt.Errorf("getting pod %s/%s: %w", in.Namespace, in.Pod, err)
	}
	services, err := t.client.CoreV1().Services(in.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, DescribePodConnectivityOutput{}, fmt.Errorf("listing services in %s: %w", in.Namespace, err)
	}
	out := DescribePodConnectivityOutput{
		Pod:            pod.Name,
		Namespace:      pod.Namespace,
		Phase:          string(pod.Status.Phase),
		PodIP:          pod.Status.PodIP,
		HostIP:         pod.Status.HostIP,
		Node:           pod.Spec.NodeName,
		Labels:         pod.Labels,
		ContainerPorts: containerPorts(pod.Spec.Containers),
		SelectedBy:     selectingServices(services.Items, pod.Labels),
		HostNetwork:    pod.Spec.HostNetwork,
		ServiceAccount: pod.Spec.ServiceAccountName,
		DNSPolicy:      string(pod.Spec.DNSPolicy),
	}
	return nil, out, nil
}

func containerPorts(containers []corev1.Container) []ContainerPort {
	var out []ContainerPort
	for _, c := range containers {
		for _, p := range c.Ports {
			out = append(out, ContainerPort{
				Container: c.Name,
				Name:      p.Name,
				Port:      p.ContainerPort,
				Protocol:  string(p.Protocol),
			})
		}
	}
	return out
}

func selectingServices(services []corev1.Service, podLabels map[string]string) []SelectingService {
	out := []SelectingService{}
	for _, svc := range services {
		// A service with no selector selects no pods.
		if len(svc.Spec.Selector) == 0 {
			continue
		}
		if labels.SelectorFromSet(svc.Spec.Selector).Matches(labels.Set(podLabels)) {
			out = append(out, SelectingService{
				Service:   svc.Name,
				ClusterIP: svc.Spec.ClusterIP,
				Ports:     servicePorts(svc.Spec.Ports),
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Service < out[j].Service })
	return out
}
