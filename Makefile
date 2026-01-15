# backstage-crd-gen Makefile

BINARY_NAME := backstage-crd-gen
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X github.com/alteos-gmbh/backstage-crd-gen/internal/versions.Version=$(VERSION) -X github.com/alteos-gmbh/backstage-crd-gen/internal/versions.BuildTime=$(BUILD_TIME)"

.PHONY: all build install clean test lint fmt deps deps-dev

all: deps fmt lint test build

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) .

install:
	go install $(LDFLAGS) .

clean:
	rm -rf bin/
	go clean

test:
	go test ./... -race

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

deps:
	go mod download
	go mod tidy

deps-dev: deps
	go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
