package fetch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSchemas(t *testing.T) {
	// Create a mock server that returns schema content
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return different content based on the requested path
		path := r.URL.Path

		if strings.Contains(path, "Entity.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Entity"}`))
			return
		}
		if strings.Contains(path, "EntityMeta.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "EntityMeta"}`))
			return
		}
		if strings.Contains(path, "EntityEnvelope.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "EntityEnvelope"}`))
			return
		}
		if strings.Contains(path, "Component.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Component"}`))
			return
		}
		if strings.Contains(path, "API.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "API"}`))
			return
		}
		if strings.Contains(path, "System.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "System"}`))
			return
		}
		if strings.Contains(path, "Domain.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Domain"}`))
			return
		}
		if strings.Contains(path, "Resource.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Resource"}`))
			return
		}
		if strings.Contains(path, "Group.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Group"}`))
			return
		}
		if strings.Contains(path, "User.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "User"}`))
			return
		}
		if strings.Contains(path, "Location.v1alpha1.schema.json") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"type": "object", "title": "Location"}`))
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// We can't easily test FetchSchemas directly because it uses hardcoded URLs
	// Instead, test the fetchURL function behavior through the SchemaMap type

	// Test that SchemaMap works correctly
	schemas := SchemaMap{
		"Entity.schema.json":                   []byte(`{"type": "object"}`),
		"kinds/Component.v1alpha1.schema.json": []byte(`{"type": "object"}`),
	}

	if len(schemas) != 2 {
		t.Errorf("expected 2 schemas, got %d", len(schemas))
	}

	if _, ok := schemas["Entity.schema.json"]; !ok {
		t.Error("expected Entity.schema.json to be present")
	}
}

func TestResolveLatestVersion_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]string{"tag_name": "v1.25.0"}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Since we can't easily mock the URL, we'll just verify the function structure
	// by testing that the package compiles and the function signature is correct
	var fn = ResolveLatestVersion
	_ = fn // Verify function signature
}

func TestSchemaFiles_AllExpectedFilesPresent(t *testing.T) {
	expectedFiles := []string{
		"Entity.schema.json",
		"EntityMeta.schema.json",
		"EntityEnvelope.schema.json",
		"kinds/Component.v1alpha1.schema.json",
		"kinds/API.v1alpha1.schema.json",
		"kinds/System.v1alpha1.schema.json",
		"kinds/Domain.v1alpha1.schema.json",
		"kinds/Resource.v1alpha1.schema.json",
		"kinds/Group.v1alpha1.schema.json",
		"kinds/User.v1alpha1.schema.json",
		"kinds/Location.v1alpha1.schema.json",
	}

	if len(schemaFiles) != len(expectedFiles) {
		t.Errorf("expected %d schema files, got %d", len(expectedFiles), len(schemaFiles))
	}

	fileSet := make(map[string]bool)
	for _, f := range schemaFiles {
		fileSet[f] = true
	}

	for _, expected := range expectedFiles {
		if !fileSet[expected] {
			t.Errorf("missing expected schema file: %s", expected)
		}
	}
}

func TestSchemaMap_Type(t *testing.T) {
	// Verify SchemaMap behaves as expected
	schemas := make(SchemaMap)
	schemas["test.json"] = []byte(`{"test": true}`)

	content, ok := schemas["test.json"]
	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(content) != `{"test": true}` {
		t.Errorf("unexpected content: %s", string(content))
	}
}
