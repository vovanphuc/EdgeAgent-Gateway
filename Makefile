.PHONY: build build-adapters build-all test test-contract test-integration test-all lint clean dev sim-up sim-down sim-logs

# Build
build:
	go build -o bin/edgeagent ./cmd/gateway/
	go build -o bin/edgeagent-cli ./cmd/cli/

build-simulator:
	go build -o bin/edgeagent-simulator ./cmd/simulator/

build-adapters:
	@echo "Adapter binaries are built separately per adapter"
	@echo "  go build -o adapters/mqtt/edgeagent-adapter-mqtt ./adapters/mqtt/"

build-all: build build-simulator

# Test
test:
	go test ./internal/... -race -cover -count=1

test-contract: build-simulator
	go test ./tests/contract/ -v

test-integration:
	go test ./tests/integration/ -v -timeout 120s

test-all: test test-contract test-integration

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
dev: build build-simulator
	./bin/edgeagent --config edgeagent.yaml

# Clean
clean:
	rm -rf bin/

# Cross-compile
build-linux-amd64:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o bin/edgeagent-linux-amd64 ./cmd/gateway/

build-linux-arm64:
	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -o bin/edgeagent-linux-arm64 ./cmd/gateway/
