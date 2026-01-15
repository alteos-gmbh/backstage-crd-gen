//go:build integration

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alteos-gmbh/backstage-crd-gen/pkg/fetch"
	"github.com/alteos-gmbh/backstage-crd-gen/pkg/generate"
	"github.com/alteos-gmbh/backstage-crd-gen/pkg/schema"
)

// TestEndToEndGeneration tests the complete workflow from fetching schemas to generating CRDs.
// Run with: go test -tags=integration -v
func TestEndToEndGeneration(t *testing.T) {
	// Skip if controller-gen is not available
	if err := generate.CheckControllerGen(); err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	// Use a specific version for reproducible tests
	version := "v1.25.0"

	// Fetch schemas
	t.Log("Fetching schemas from GitHub...")
	schemas, err := fetch.FetchSchemas(version)
	if err != nil {
		t.Fatalf("Failed to fetch schemas: %v", err)
	}

	if len(schemas) == 0 {
		t.Fatal("No schemas fetched")
	}
	t.Logf("Fetched %d schemas", len(schemas))

	// Parse schemas
	t.Log("Parsing schemas...")
	entities, err := schema.ParseSchemas(schemas)
	if err != nil {
		t.Fatalf("Failed to parse schemas: %v", err)
	}

	if len(entities) == 0 {
		t.Fatal("No entities parsed")
	}
	t.Logf("Parsed %d entity types", len(entities))

	// Verify expected entity types
	expectedKinds := map[string]bool{
		"Component": false,
		"API":       false,
		"System":    false,
		"Domain":    false,
		"Resource":  false,
		"Group":     false,
		"User":      false,
		"Location":  false,
	}

	for _, entity := range entities {
		if _, ok := expectedKinds[entity.Kind]; ok {
			expectedKinds[entity.Kind] = true
		}
	}

	for kind, found := range expectedKinds {
		if !found {
			t.Errorf("Expected entity kind %s not found", kind)
		}
	}

	// Create temp directory for output
	tempDir, err := os.MkdirTemp("", "integration-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Generate Go types
	typesDir := filepath.Join(tempDir, "api", "v1alpha1")
	if err := os.MkdirAll(typesDir, 0755); err != nil {
		t.Fatalf("Failed to create types directory: %v", err)
	}

	t.Log("Generating Go types...")
	if err := generate.GenerateTypes(entities, typesDir); err != nil {
		t.Fatalf("Failed to generate types: %v", err)
	}

	// Verify generated files exist
	typesFile := filepath.Join(typesDir, "types.go")
	if _, err := os.Stat(typesFile); os.IsNotExist(err) {
		t.Error("types.go was not generated")
	}

	gvFile := filepath.Join(typesDir, "groupversion_info.go")
	if _, err := os.Stat(gvFile); os.IsNotExist(err) {
		t.Error("groupversion_info.go was not generated")
	}

	// Verify types.go content
	typesContent, err := os.ReadFile(typesFile)
	if err != nil {
		t.Fatalf("Failed to read types.go: %v", err)
	}

	contentStr := string(typesContent)
	for kind := range expectedKinds {
		if !strings.Contains(contentStr, "type "+kind+" struct") {
			t.Errorf("types.go missing struct definition for %s", kind)
		}
		if !strings.Contains(contentStr, "type "+kind+"Spec struct") {
			t.Errorf("types.go missing spec definition for %s", kind)
		}
		if !strings.Contains(contentStr, "type "+kind+"List struct") {
			t.Errorf("types.go missing list definition for %s", kind)
		}
	}

	// Generate CRDs
	crdOutputDir := filepath.Join(tempDir, "crds")
	if err := os.MkdirAll(crdOutputDir, 0755); err != nil {
		t.Fatalf("Failed to create CRD output directory: %v", err)
	}

	t.Log("Generating CRDs with controller-gen...")
	if err := generate.GenerateCRDs(tempDir, crdOutputDir); err != nil {
		t.Fatalf("Failed to generate CRDs: %v", err)
	}

	// Verify CRD files were generated
	entries, err := os.ReadDir(crdOutputDir)
	if err != nil {
		t.Fatalf("Failed to read CRD output directory: %v", err)
	}

	if len(entries) == 0 {
		t.Error("No CRD files were generated")
	}

	t.Logf("Generated %d CRD files", len(entries))

	// Verify expected CRD files
	expectedCRDs := []string{
		"backstage.io_components.yaml",
		"backstage.io_apis.yaml",
		"backstage.io_systems.yaml",
		"backstage.io_domains.yaml",
		"backstage.io_resources.yaml",
		"backstage.io_groups.yaml",
		"backstage.io_users.yaml",
		"backstage.io_locations.yaml",
	}

	crdFiles := make(map[string]bool)
	for _, entry := range entries {
		crdFiles[entry.Name()] = true
	}

	for _, expected := range expectedCRDs {
		if !crdFiles[expected] {
			t.Errorf("Expected CRD file %s not found", expected)
		}
	}

	// Verify CRD content contains expected fields
	for _, entry := range entries {
		crdPath := filepath.Join(crdOutputDir, entry.Name())
		content, err := os.ReadFile(crdPath)
		if err != nil {
			t.Errorf("Failed to read CRD file %s: %v", entry.Name(), err)
			continue
		}

		contentStr := string(content)

		// Check for required CRD structure
		if !strings.Contains(contentStr, "apiVersion: apiextensions.k8s.io/v1") {
			t.Errorf("CRD %s missing apiVersion", entry.Name())
		}
		if !strings.Contains(contentStr, "kind: CustomResourceDefinition") {
			t.Errorf("CRD %s missing kind", entry.Name())
		}
		if !strings.Contains(contentStr, "group: backstage.io") {
			t.Errorf("CRD %s missing group", entry.Name())
		}
	}

	t.Log("Integration test completed successfully")
}

// TestResolveLatestVersion tests that we can resolve the latest Backstage version.
// Run with: go test -tags=integration -v -run TestResolveLatestVersion
func TestResolveLatestVersion(t *testing.T) {
	version, err := fetch.ResolveLatestVersion()
	if err != nil {
		t.Fatalf("Failed to resolve latest version: %v", err)
	}

	if version == "" {
		t.Error("Resolved version is empty")
	}

	if !strings.HasPrefix(version, "v") {
		t.Errorf("Expected version to start with 'v', got: %s", version)
	}

	t.Logf("Latest Backstage version: %s", version)
}
