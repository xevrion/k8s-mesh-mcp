// Package tools implements the three MCP tools. All of them only list and
// get objects; nothing here mutates the cluster.
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"k8s.io/client-go/kubernetes"
)

// Tools holds the shared Kubernetes client. Tests inject a fake clientset.
type Tools struct {
	client kubernetes.Interface
}

func New(client kubernetes.Interface) *Tools {
	return &Tools{client: client}
}

// Register adds all tools to the server. ReadOnlyHint makes the read-only
// contract visible to clients in-protocol, not just in documentation.
func (t *Tools) Register(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_services",
		Description: "List Kubernetes services with their cluster IPs, ports and label selectors.",
		Annotations: readOnly,
	}, t.ListServices)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_service_endpoints",
		Description: "Get the backing endpoints of a service: pod names, addresses, readiness and nodes.",
		Annotations: readOnly,
	}, t.GetServiceEndpoints)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "describe_pod_connectivity",
		Description: "Describe a pod's network position: which services select it, its container ports, IPs and network-relevant metadata.",
		Annotations: readOnly,
	}, t.DescribePodConnectivity)
}
