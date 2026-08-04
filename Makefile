BINARY := k8s-mesh-mcp

.PHONY: build test vet lint run-stdio run-http clean

build:
	go build -o bin/$(BINARY) ./cmd/$(BINARY)

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run

run-stdio: build
	./bin/$(BINARY) -transport stdio

run-http: build
	./bin/$(BINARY) -transport http

clean:
	rm -rf bin
