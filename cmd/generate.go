package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
	"github.com/alteos-gmbh/backstage-crd-gen/pkg/fetch"
	"github.com/alteos-gmbh/backstage-crd-gen/pkg/generate"
	"github.com/alteos-gmbh/backstage-crd-gen/pkg/schema"
	"github.com/spf13/cobra"
)

var (
	backstageVersion string
	outputDir        string
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate CRDs from Backstage schemas",
	Long: `Fetches Backstage catalog entity schemas from GitHub and generates
Kubernetes Custom Resource Definitions (CRDs) for each entity type.

Requirements:
  controller-gen >= v` + versions.MinControllerGenVersion + `

Install controller-gen with:
  go install sigs.k8s.io/controller-tools/cmd/controller-gen@v` + versions.MinControllerGenVersion,
	RunE: runGenerate,
}

func init() {
	generateCmd.Flags().StringVarP(&backstageVersion, "version", "v", "latest", "Backstage version (e.g., v1.23.0)")
	generateCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (defaults to version name)")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	// Check controller-gen dependency
	if err := generate.CheckControllerGen(); err != nil {
		return err
	}

	controllerGenVersion, err := generate.GetControllerGenVersion()
	if err == nil {
		fmt.Printf("Using controller-gen version: %s\n", controllerGenVersion)
	}

	// Resolve latest version if needed
	resolvedVersion := backstageVersion
	if backstageVersion == "latest" {
		var err error
		resolvedVersion, err = fetch.ResolveLatestVersion()
		if err != nil {
			return fmt.Errorf("failed to resolve latest version: %w", err)
		}
		fmt.Printf("Resolved latest version to: %s\n", resolvedVersion)
	}

	// Set output directory
	outDir := outputDir
	if outDir == "" {
		outDir = filepath.Join("crds-gen", resolvedVersion)
	}

	// Create output directory
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("Fetching schemas for Backstage %s...\n", resolvedVersion)

	// Fetch schemas from GitHub
	schemas, err := fetch.FetchSchemas(resolvedVersion)
	if err != nil {
		return fmt.Errorf("failed to fetch schemas: %w", err)
	}

	fmt.Printf("Fetched %d schemas\n", len(schemas))

	// Parse schemas
	parsedSchemas, err := schema.ParseSchemas(schemas)
	if err != nil {
		return fmt.Errorf("failed to parse schemas: %w", err)
	}

	// Create temp directory for Go types
	tempDir, err := os.MkdirTemp("", "backstage-crd-gen-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer func(path string) {
		_ = os.RemoveAll(path)
	}(tempDir)

	// Generate Go types
	typesDir := filepath.Join(tempDir, "api", "v1alpha1")
	if err := os.MkdirAll(typesDir, 0755); err != nil {
		return fmt.Errorf("failed to create types directory: %w", err)
	}

	fmt.Println("Generating Go types...")
	if err := generate.GenerateTypes(parsedSchemas, typesDir); err != nil {
		return fmt.Errorf("failed to generate types: %w", err)
	}

	// Generate CRDs using controller-gen
	fmt.Println("Generating CRDs...")
	if err := generate.GenerateCRDs(tempDir, outDir); err != nil {
		return fmt.Errorf("failed to generate CRDs: %w", err)
	}

	fmt.Printf("CRDs written to: %s\n", outDir)
	return nil
}
