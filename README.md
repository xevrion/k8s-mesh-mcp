# k8s-mesh-mcp

A read-only MCP server for Kubernetes service-mesh-style introspection, built as groundwork for Kmesh's MCP server LFX mentorship project.

It exposes three tools that answer the questions you ask when tracing traffic through a cluster: what services exist, which pods actually back a service, and which services select a given pod. All three go through client-go against whatever cluster your kubeconfig points at. Nothing here writes to the cluster.

## Tools

| Tool | Input | Returns |
| --- | --- | --- |
| `list_services` | `namespace` (optional, empty = all) | services with cluster IPs, ports, selectors |
| `get_service_endpoints` | `service`, `namespace` | backing pods with addresses, readiness, nodes |
| `describe_pod_connectivity` | `pod`, `namespace` | services selecting the pod, container ports, IPs, network metadata |

## Quickstart

You need Go 1.25+, [kind](https://kind.sigs.k8s.io/) and kubectl.

```sh
kind create cluster --name demo
kubectl create deployment web --image=nginx --replicas=2 --port=80
kubectl expose deployment web --port=80 --target-port=80

make build
./bin/k8s-mesh-mcp -transport stdio    # or: -transport http -addr 127.0.0.1:8080
```

`make test` runs the unit tests (no cluster needed, they use client-go's fake clientset). `make vet` and `make lint` do what they say.

## Claude Desktop (stdio)

```json
{
  "mcpServers": {
    "k8s-mesh": {
      "command": "/absolute/path/to/bin/k8s-mesh-mcp",
      "args": ["-transport", "stdio"]
    }
  }
}
```

The server inherits your kubeconfig ($KUBECONFIG or ~/.kube/config), or pass `-kubeconfig /path/to/config` explicitly.

## HTTP mode with curl

Start the server with `-transport http`, then initialize a session and call a tool. The session ID comes back in the `Mcp-Session-Id` response header:

```sh
SESSION=$(curl -si http://127.0.0.1:8080/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"0.0"}}}' \
  | grep -i '^mcp-session-id:' | tr -d '\r' | cut -d' ' -f2)

curl -s http://127.0.0.1:8080/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H "Mcp-Session-Id: $SESSION" \
  -d '{"jsonrpc":"2.0","method":"notifications/initialized"}'

curl -s http://127.0.0.1:8080/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H "Mcp-Session-Id: $SESSION" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_services","arguments":{"namespace":"default"}}}'
```

## Design notes

**Read-only by construction.** The handlers only call List and Get. There is no code path that mutates the cluster, so the blast radius of a confused or over-eager model is zero. Each tool also sets the MCP `readOnlyHint` annotation, so the contract is visible to clients in-protocol rather than only in this README.

**Transport is a deployment detail.** Both transports serve the same `mcp.Server`; the tool handlers never know which one is in use. Stdio suits desktop clients that spawn the server as a child process, HTTP suits anything remote. The HTTP side implements the MCP streamable HTTP spec, the successor to the older HTTP+SSE transport.

**EndpointSlices, not Endpoints.** `get_service_endpoints` reads `discovery.k8s.io/v1` EndpointSlices instead of the legacy Endpoints API, which is deprecated since Kubernetes 1.33. Slices are also what service mesh dataplanes actually consume.

**Inverse selector lookup.** `describe_pod_connectivity` answers "which services route to this pod" by matching every service selector in the namespace against the pod's labels. kubectl has no direct command for this; it is the question you actually ask when a pod isn't receiving traffic.

## Layout

```
cmd/k8s-mesh-mcp/    flag parsing, transport selection
internal/k8s/        kubeconfig loading -> clientset
internal/tools/      the three tool handlers + table-driven tests
```
