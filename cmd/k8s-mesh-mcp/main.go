// k8s-mesh-mcp is a read-only MCP server for Kubernetes service-mesh-style
// introspection. It serves three tools over stdio or streamable HTTP.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"k8s.io/client-go/kubernetes"

	"github.com/xevrion/k8s-mesh-mcp/internal/k8s"
	"github.com/xevrion/k8s-mesh-mcp/internal/tools"
)

const version = "0.1.0"

func main() {
	transport := flag.String("transport", "stdio", "transport to serve: stdio or http")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address for the http transport")
	kubeconfig := flag.String("kubeconfig", "", "path to kubeconfig (default: standard loading rules)")
	flag.Parse()

	if err := run(*transport, *addr, *kubeconfig); err != nil {
		log.Fatal(err)
	}
}

func run(transport, addr, kubeconfig string) error {
	client, err := k8s.NewClient(kubeconfig)
	if err != nil {
		return err
	}
	server := newServer(client)

	switch transport {
	case "stdio":
		return server.Run(context.Background(), &mcp.StdioTransport{})
	case "http":
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)
		log.Printf("serving MCP on http://%s/mcp", addr)
		return http.ListenAndServe(addr, mux)
	default:
		return fmt.Errorf("unknown transport %q (want stdio or http)", transport)
	}
}

func newServer(client kubernetes.Interface) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "k8s-mesh-mcp", Version: version}, nil)
	tools.New(client).Register(server)
	return server
}
