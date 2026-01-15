package schema

import (
	"testing"

	"github.com/alteos-gmbh/backstage-crd-gen/pkg/fetch"
)

func TestParseSchemas(t *testing.T) {
	schemas := fetch.SchemaMap{
		"Entity.schema.json": []byte(`{
			"$schema": "http://json-schema.org/draft-07/schema",
			"type": "object",
			"properties": {
				"apiVersion": {"type": "string"},
				"kind": {"type": "string"},
				"metadata": {"type": "object"},
				"spec": {"type": "object"}
			}
		}`),
		"kinds/Component.v1alpha1.schema.json": []byte(`{
			"$schema": "http://json-schema.org/draft-07/schema",
			"type": "object",
			"description": "A Component entity",
			"properties": {
				"spec": {
					"type": "object",
					"properties": {
						"type": {"type": "string"},
						"lifecycle": {"type": "string"},
						"owner": {"type": "string"}
					},
					"required": ["type", "lifecycle", "owner"]
				}
			}
		}`),
	}

	entities, err := ParseSchemas(schemas)
	if err != nil {
		t.Fatalf("ParseSchemas failed: %v", err)
	}

	if len(entities) != 1 {
		t.Fatalf("expected 1 entity, got %d", len(entities))
	}

	entity := entities[0]
	if entity.Kind != "Component" {
		t.Errorf("expected kind 'Component', got '%s'", entity.Kind)
	}

	if entity.Spec == nil {
		t.Fatal("expected spec to be non-nil")
	}

	if len(entity.Spec.Properties) != 3 {
		t.Errorf("expected 3 properties in spec, got %d", len(entity.Spec.Properties))
	}
}

func TestParseSchemas_MultipleKinds(t *testing.T) {
	schemas := fetch.SchemaMap{
		"kinds/Component.v1alpha1.schema.json": []byte(`{
			"type": "object",
			"properties": {
				"spec": {
					"type": "object",
					"properties": {"type": {"type": "string"}}
				}
			}
		}`),
		"kinds/API.v1alpha1.schema.json": []byte(`{
			"type": "object",
			"properties": {
				"spec": {
					"type": "object",
					"properties": {"definition": {"type": "string"}}
				}
			}
		}`),
	}

	entities, err := ParseSchemas(schemas)
	if err != nil {
		t.Fatalf("ParseSchemas failed: %v", err)
	}

	if len(entities) != 2 {
		t.Fatalf("expected 2 entities, got %d", len(entities))
	}

	kindsSeen := make(map[string]bool)
	for _, e := range entities {
		kindsSeen[e.Kind] = true
	}

	if !kindsSeen["Component"] {
		t.Error("expected Component kind")
	}
	if !kindsSeen["API"] {
		t.Error("expected API kind")
	}
}

func TestJSONSchema_GetTypeString(t *testing.T) {
	tests := []struct {
		name     string
		schema   JSONSchema
		expected string
	}{
		{
			name:     "nil type",
			schema:   JSONSchema{Type: nil},
			expected: "interface{}",
		},
		{
			name:     "string type",
			schema:   JSONSchema{Type: "string"},
			expected: "string",
		},
		{
			name:     "integer type",
			schema:   JSONSchema{Type: "integer"},
			expected: "int64",
		},
		{
			name:     "number type",
			schema:   JSONSchema{Type: "number"},
			expected: "float64",
		},
		{
			name:     "boolean type",
			schema:   JSONSchema{Type: "boolean"},
			expected: "bool",
		},
		{
			name:     "array type",
			schema:   JSONSchema{Type: "array"},
			expected: "[]interface{}",
		},
		{
			name:     "object type",
			schema:   JSONSchema{Type: "object"},
			expected: "map[string]interface{}",
		},
		{
			name:     "union type with null",
			schema:   JSONSchema{Type: []interface{}{"string", "null"}},
			expected: "string",
		},
		{
			name:     "union type without null",
			schema:   JSONSchema{Type: []interface{}{"integer", "string"}},
			expected: "int64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.schema.GetTypeString()
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestJSONSchema_IsRequired(t *testing.T) {
	schema := JSONSchema{
		Required: []string{"name", "type"},
	}

	if !schema.IsRequired("name") {
		t.Error("expected 'name' to be required")
	}
	if !schema.IsRequired("type") {
		t.Error("expected 'type' to be required")
	}
	if schema.IsRequired("optional") {
		t.Error("expected 'optional' to not be required")
	}
}

func TestJSONSchema_GetEnumStrings(t *testing.T) {
	schema := JSONSchema{
		Enum: []interface{}{"production", "staging", "development", 123},
	}

	result := schema.GetEnumStrings()
	if len(result) != 3 {
		t.Fatalf("expected 3 enum strings, got %d", len(result))
	}

	expected := []string{"production", "staging", "development"}
	for i, exp := range expected {
		if result[i] != exp {
			t.Errorf("expected %q at index %d, got %q", exp, i, result[i])
		}
	}
}

func TestResolveRefs_LocalDefinition(t *testing.T) {
	schema := &JSONSchema{
		Ref: "#/definitions/MyType",
		Definitions: map[string]*JSONSchema{
			"MyType": {
				Type:        "string",
				Description: "My custom type",
			},
		},
	}

	result := resolveRefs(schema, nil, schema.Definitions, schema.Defs)

	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Type != "string" {
		t.Errorf("expected type 'string', got %v", result.Type)
	}
}

func TestResolveRefs_ExternalFile(t *testing.T) {
	allSchemas := map[string]*JSONSchema{
		"EntityMeta.schema.json": {
			Type:        "object",
			Description: "Entity metadata",
			Properties: map[string]*JSONSchema{
				"name": {Type: "string"},
			},
		},
	}

	schema := &JSONSchema{
		Ref: "EntityMeta.schema.json",
	}

	result := resolveRefs(schema, allSchemas, nil, nil)

	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Description != "Entity metadata" {
		t.Errorf("expected description 'Entity metadata', got %q", result.Description)
	}
}

func TestExtractSpec(t *testing.T) {
	allSchemas := map[string]*JSONSchema{}

	// Test direct spec in properties
	schema := &JSONSchema{
		Properties: map[string]*JSONSchema{
			"spec": {
				Type: "object",
				Properties: map[string]*JSONSchema{
					"owner": {Type: "string"},
				},
			},
		},
	}

	result := extractSpec(schema, allSchemas)
	if result == nil {
		t.Fatal("expected non-nil spec")
	}
	if result.Properties["owner"] == nil {
		t.Error("expected 'owner' property in spec")
	}
}

func TestExtractSpec_AllOf(t *testing.T) {
	allSchemas := map[string]*JSONSchema{}

	// Test spec in allOf composition
	schema := &JSONSchema{
		AllOf: []*JSONSchema{
			{
				Properties: map[string]*JSONSchema{
					"apiVersion": {Type: "string"},
				},
			},
			{
				Properties: map[string]*JSONSchema{
					"spec": {
						Type: "object",
						Properties: map[string]*JSONSchema{
							"type": {Type: "string"},
						},
					},
				},
			},
		},
	}

	result := extractSpec(schema, allSchemas)
	if result == nil {
		t.Fatal("expected non-nil spec")
	}
	if result.Properties["type"] == nil {
		t.Error("expected 'type' property in spec")
	}
}
