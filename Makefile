.PHONY: build build-simulator build-adapters build-all test test-contract test-integration test-bench test-mcp test-all lint clean dev sim-up sim-down sim-logs

# Build
build:
	go build -o bin/edgeagent ./cmd/gateway/
	go build -o bin/edgeagent-cli ./cmd/cli/

build-simulator:
	go build -o bin/edgeagent-simulator ./cmd/simulator/

build-adapters:
	go build -o adapters/mqtt/edgeagent-adapter-mqtt ./adapters/mqtt/
	go build -o adapters/gpio/edgeagent-adapter-gpio ./adapters/gpio/
	go build -o adapters/rtsp/edgeagent-adapter-rtsp ./adapters/rtsp/

build-all: build build-simulator build-adapters

# Test
test:
	go test ./internal/... -race -cover -count=1

test-contract: build-simulator
	go test ./tests/contract/ -v -count=1

test-integration:
	go test ./tests/integration/ -v -timeout 120s -count=1

test-bench:
	go test ./tests/benchmark/ -bench=. -benchmem -count=1

test-mcp:
	go test ./tests/mcp/ -v -count=1

test-all: test test-contract test-integration test-mcp

# Lint
lint:
	golangci-lint run ./...

# Simulator
sim-up:
	cd simulator && docker compose up -d

sim-down:
	cd simulator && docker compose down

sim-logs:
	cd simulator && docker compose logs -f

# Dev
dev: build build-simulator build-adapters
	./bin/edgeagent --config edgeagent.yaml

# Clean
clean:
	rm -rf bin/
	rm -f adapters/mqtt/edgeagent-adapter-mqtt
	rm -f adapters/gpio/edgeagent-adapter-gpio
	rm -f adapters/rtsp/edgeagent-adapter-rtsp

# Cross-compile
build-linux-amd64:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o bin/edgeagent-linux-amd64 ./cmd/gateway/

build-linux-arm64:
	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -o bin/edgeagent-linux-arm64 ./cmd/gateway/
