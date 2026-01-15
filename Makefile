# backstage-crd-gen Makefile

# Variables
BINARY_NAME := backstage-crd-gen
GO := go
GOFLAGS := -v
CONTROLLER_GEN_VERSION := 0.20.0

# Build info
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X github.com/alteos-gmbh/backstage-crd-gen/internal/versions.Version=$(VERSION) -X github.com/alteos-gmbh/backstage-crd-gen/internal/versions.BuildTime=$(BUILD_TIME)"

.PHONY: all build clean test test-verbose test-integration test-coverage lint fmt vet deps install help generate

## Default target
all: deps fmt vet test build

## Build the binary
build:
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o bin/$(BINARY_NAME) .

## Install the binary to $GOPATH/bin
install:
	$(GO) install $(LDFLAGS) .

## Clean build artifacts
clean:
	rm -rf bin/
	rm -rf dist/
	rm -rf coverage.out
	$(GO) clean

## Run unit tests
test:
	$(GO) test ./... -race

## Run unit tests with verbose output
test-verbose:
	$(GO) test ./... -v -race

## Run integration tests (requires controller-gen and network access)
test-integration:
	$(GO) test -tags=integration -v -race ./...

## Run all tests with coverage
test-coverage:
	$(GO) test ./... -race -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -func=coverage.out

## Run all tests with coverage and open HTML report
test-coverage-html: test-coverage
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

## Format code
fmt:
	$(GO) fmt ./...

## Run go vet
vet:
	$(GO) vet ./...

## Download dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy

## Install development dependencies
deps-dev: deps
	@echo "Installing controller-gen..."
	$(GO) install sigs.k8s.io/controller-tools/cmd/controller-gen@v$(CONTROLLER_GEN_VERSION)
	@echo "Installing golangci-lint..."
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

## Generate CRDs for latest Backstage version
generate:
	$(GO) run . generate

## Generate CRDs for a specific version (usage: make generate-version VERSION=v1.25.0)
generate-version:
	$(GO) run . generate --version $(VERSION)

## Check if controller-gen is installed
check-deps:
	@which controller-gen > /dev/null || (echo "controller-gen not found. Run 'make deps-dev' to install." && exit 1)
	@echo "controller-gen: $$(controller-gen --version)"

## Show help
help:
	@echo "backstage-crd-gen - Generate Kubernetes CRDs from Backstage catalog schemas"
	@echo ""
	@echo "Usage:"
	@echo "  make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  all              Run deps, fmt, vet, test, and build (default)"
	@echo "  build            Build the binary"
	@echo "  install          Install the binary to GOPATH/bin"
	@echo "  clean            Remove build artifacts"
	@echo "  test             Run unit tests"
	@echo "  test-verbose     Run unit tests with verbose output"
	@echo "  test-integration Run integration tests"
	@echo "  test-coverage    Run tests with coverage report"
	@echo "  lint             Run golangci-lint"
	@echo "  fmt              Format code"
	@echo "  vet              Run go vet"
	@echo "  deps             Download dependencies"
	@echo "  deps-dev         Install development dependencies"
	@echo "  generate         Generate CRDs for latest Backstage version"
	@echo "  generate-version Generate CRDs for specific version (VERSION=v1.25.0)"
	@echo "  check-deps       Check if required tools are installed"
	@echo "  help             Show this help message"
