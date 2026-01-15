# backstage-crd-gen

A CLI tool that generates Kubernetes Custom Resource Definitions (CRDs) from Backstage catalog entity schemas.

## Overview

This tool fetches JSON schemas from the [Backstage](https://backstage.io/) repository and generates Kubernetes CRDs for all catalog entity types.
The generated CRDs allow you to store Backstage catalog entities as native Kubernetes resources.

Source: [https://github.com/backstage/backstage/tree/master/packages/catalog-model/src/schema/kinds]

> **Note:** Kubernetes CRDs only allow `name` and `generateName` in the metadata schema. Backstage-specific metadata fields (`title`, `description`, `tags`, `links`) cannot be included in the CRD and must be stored elsewhere (e.g., in annotations or a separate field) if needed.

## Installation

### From Source

```bash
go install github.com/alteos-gmbh/backstage-crd-gen@latest
```

### Prerequisites

- Go 1.25+
- [controller-gen](https://book.kubebuilder.io/reference/controller-gen) (installed automatically with `go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest`)

## Usage

### Generate CRDs for the Latest Backstage Version

```bash
backstage-crd-gen generate
```

This resolves the latest Backstage release and generates CRDs in `crds-gen/<version>/` (e.g., `crds-gen/v1.46.2/`).

### Generate CRDs for a Specific Version

```bash
backstage-crd-gen generate --version v1.46.2 --output ./crds
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--version` | `-v` | `latest` | Backstage version (e.g., `v1.46.2`) |
| `--output` | `-o` | `crds-gen/<version>` | Output directory for CRD files |

## Generated CRDs

The tool generates CRDs for all Backstage catalog entity types:

| CRD | Kind | Short Name | Description |
|-----|------|------------|-------------|
| `components.backstage.io` | Component | bsc | Software components |
| `apis.backstage.io` | API | bsa | API definitions |
| `systems.backstage.io` | System | bss | Systems grouping components |
| `domains.backstage.io` | Domain | bsd | Business domains |
| `resources.backstage.io` | Resource | bsr | Infrastructure resources (includes `spec.alteos` for custom config) |
| `groups.backstage.io` | Group | bsg | Teams and groups |
| `users.backstage.io` | User | bsu | Individual users |
| `locations.backstage.io` | Location | bsl | Catalog locations |

## Example

### Generate and Apply CRDs

```bash
# Generate CRDs
backstage-crd-gen generate --version v1.46.2 --output ./crds

# Apply to cluster
kubectl apply -f ./crds/
```

### Create a Component

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: my-service
  namespace: default
spec:
  type: service
  lifecycle: production
  owner: team-platform
  system: my-system
```

### Create a Resource with Alteos Configuration

```yaml
apiVersion: backstage.io/v1alpha1
kind: Resource
metadata:
  name: my-database
  namespace: default
spec:
  type: database
  lifecycle: production
  owner: team-platform
  system: my-system
  alteos:
    monitoring:
      enabled: true
      interval: 30s
    backup:
      schedule: "0 2 * * *"
      retention: 7d
```

The `spec.alteos` field accepts arbitrary JSON, allowing you to store custom Alteos-specific configuration.


## Development

### Setup

```bash
# Clone the repository
git clone https://github.com/alteos-gmbh/backstage-crd-gen.git
cd backstage-crd-gen

# Install dependencies (including controller-gen)
make deps-dev
```

### Makefile Targets

| Target | Description |
|--------|-------------|
| `make` | Run full pipeline: deps, fmt, vet, test, build |
| `make build` | Build binary to `bin/backstage-crd-gen` |
| `make install` | Install to `$GOPATH/bin` |
| `make test` | Run unit tests with race detector |
| `make test-verbose` | Run unit tests with verbose output |
| `make test-integration` | Run integration tests (requires network) |
| `make test-coverage` | Generate coverage report |
| `make lint` | Run golangci-lint |
| `make fmt` | Format code |
| `make vet` | Run go vet |
| `make deps` | Download dependencies |
| `make deps-dev` | Install dev tools (controller-gen, linter) |
| `make generate` | Generate CRDs for latest Backstage |
| `make generate-version VERSION=v1.25.0` | Generate CRDs for specific version |
| `make clean` | Remove build artifacts |
| `make help` | Show all available targets |

### Testing

```bash
# Run unit tests
make test

# Run with verbose output
make test-verbose

# Run integration tests (requires controller-gen and network)
make test-integration

# Generate coverage report
make test-coverage
```

### Building

```bash
# Build binary
make build

# Binary is output to bin/backstage-crd-gen
./bin/backstage-crd-gen --help
```

## Architecture

```text
backstage-crd-gen/
├── cmd/
│   ├── root.go          # CLI root command
│   └── generate.go      # Generate subcommand
├── pkg/
│   ├── fetch/
│   │   └── schema.go    # Fetch schemas from GitHub
│   ├── schema/
│   │   └── parser.go    # JSON schema parsing
│   └── generate/
│       ├── types.go     # Go type generation
│       ├── crds.go      # CRD generation via controller-gen
│       └── deps.go      # Dependency version checking
├── main.go
├── Makefile
└── go.mod
```

## How It Works

1. **Fetch Schemas**: Downloads JSON schemas from the Backstage GitHub repository for the specified version
2. **Parse Schemas**: Parses JSON schemas and resolves `$ref` references
3. **Generate Go Types**: Creates Go structs with kubebuilder markers for each entity type
4. **Generate CRDs**: Runs `controller-gen` to produce OpenAPI v3 CRD YAML files

### Validation Markers

The tool automatically converts JSON schema constraints to Kubernetes validation:

| JSON Schema | Kubebuilder Marker |
|-------------|-------------------|
| `required` | `+kubebuilder:validation:Required` |
| `minLength` / `maxLength` | `+kubebuilder:validation:MinLength` / `MaxLength` |
| `pattern` | `+kubebuilder:validation:Pattern` |
| `enum` | `+kubebuilder:validation:Enum` |
| `minimum` / `maximum` | `+kubebuilder:validation:Minimum` / `Maximum` |
| `minItems` / `maxItems` | `+kubebuilder:validation:MinItems` / `MaxItems` |

## License

MIT
