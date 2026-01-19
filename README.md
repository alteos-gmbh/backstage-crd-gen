# backstage-crd-gen

A CLI tool that generates Kubernetes Custom Resource Definitions (CRDs) from Backstage catalog entity schemas.

## Overview

This tool fetches JSON schemas from the [Backstage](https://backstage.io/) repository and generates Kubernetes CRDs for all catalog entity types.
The generated CRDs allow you to store Backstage catalog entities as native Kubernetes resources.

Source: [https://github.com/backstage/backstage/tree/master/packages/catalog-model/src/schema/kinds]

> **Note:** Kubernetes CRDs only allow `name` and `generateName` in the metadata schema. Backstage-specific metadata fields
> (`title`, `description`, `tags`, `links`) cannot be included in the CRD and must be stored elsewhere (e.g., in annotations or a separate field) if needed.
> See below

## Usage

You need
- Go 1.25+
- [controller-gen](https://book.kubebuilder.io/reference/controller-gen) (installed automatically with `go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest`)

This resolves the latest Backstage release and generates CRDs in `crds-gen/<version>/` (e.g., `crds-gen/v1.46.2/`).

```shell
backstage-crd-gen generate
```

Using a specific Backstage release

```shell
backstage-crd-gen generate --version v1.46.2 --output ./crds
```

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
| `resources.backstage.io` | Resource | bsr | Infrastructure resources |
| `groups.backstage.io` | Group | bsg | Teams and groups |
| `users.backstage.io` | User | bsu | Individual users |
| `locations.backstage.io` | Location | bsl | Catalog locations |

> **Note**: All entity specs support arbitrary additional fields (via `x-kubernetes-preserve-unknown-fields`), matching Backstage's flexibility. For example, you can add custom fields like `spec.alteos` to store organization-specific configuration.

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

---

## Stripping Backstage.io manifests for Kubernetes

Utilizing [kustomize](https://kubectl.docs.kubernetes.io/references/kustomize/), one can use `catalog-info.yaml` as a `resources` entry and then `remove` or `move` unsupported `metadata` fields

**See this in action**: `kubectl kustomize ./example`

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - catalog-info.yaml

# The below is needed to strip Backstage.io's catalog down to kubernetes manifests
# Note: for the `remove` operation, the target MUST exist (https://datatracker.ietf.org/doc/html/rfc6902#section-4.2)
patches:
  # metadata.tags
  - patch: |-
      - op: add
        path: /metadata/tags
        value: foo
      - op: remove
        path: /metadata/tags
    target:
      group: &group backstage.io
      version: &version v1alpha1
  # metadata.links
  - patch: |-
      - op: add
        path: /metadata/links
        value: foo
      - op: remove
        path: /metadata/links
    target:
      group: *group
      version: *version
  # metadata.description
  - patch: |-
      - op: add
        path: /metadata/description
        value: foo
      - op: remove
        path: /metadata/description
    target:
      group: *group
      version: *version
  # metadata.title
  - patch: |-
      - op: add
        path: /metadata/title
        value: foo
      - op: remove
        path: /metadata/title
    target:
      group: *group
      version: *version
  # --- kind:API ------------------------------------------------------
  # APIs may have `spec.definition` references as $text, $json, $yaml, but CRD defines `spec.definition` as string
  # strategies:
  #  - have a specific `move` (if all use same reference)
  - patch: |-
      - op: move
        from: /spec/definition/$text
        path: /spec/definition
    target:
      group: *group
      version: *version
      kind: API
  #  - as `spec.definition` is required for `kind:API`, replace with a comment
  - patch: |-
      - op: replace
        path: /spec/definition
        value: placeholder to satisfy kubernetes CRD
    target:
      group: *group
      version: *version
      kind: API
```

## License

MIT
