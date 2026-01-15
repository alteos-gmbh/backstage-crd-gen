package schema

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/alteos-gmbh/backstage-crd-gen/pkg/fetch"
)

// JSONSchema represents a JSON Schema document
type JSONSchema struct {
	Schema      string                 `json:"$schema,omitempty"`
	ID          string                 `json:"$id,omitempty"`
	Ref         string                 `json:"$ref,omitempty"`
	Type        interface{}            `json:"type,omitempty"` // Can be string or []string
	Title       string                 `json:"title,omitempty"`
	Description string                 `json:"description,omitempty"`
	Properties  map[string]*JSONSchema `json:"properties,omitempty"`
	Required    []string               `json:"required,omitempty"`
	Items       *JSONSchema            `json:"items,omitempty"`
	AllOf       []*JSONSchema          `json:"allOf,omitempty"`
	AnyOf       []*JSONSchema          `json:"anyOf,omitempty"`
	OneOf       []*JSONSchema          `json:"oneOf,omitempty"`
	Enum        []interface{}          `json:"enum,omitempty"`
	Const       interface{}            `json:"const,omitempty"`
	Default     interface{}            `json:"default,omitempty"`

	// String validations
	MinLength *int   `json:"minLength,omitempty"`
	MaxLength *int   `json:"maxLength,omitempty"`
	Pattern   string `json:"pattern,omitempty"`

	// Numeric validations
	Minimum *float64 `json:"minimum,omitempty"`
	Maximum *float64 `json:"maximum,omitempty"`

	// Array validations
	MinItems *int `json:"minItems,omitempty"`
	MaxItems *int `json:"maxItems,omitempty"`

	// Additional properties
	AdditionalProperties interface{} `json:"additionalProperties,omitempty"`

	// Definitions for $ref resolution
	Definitions map[string]*JSONSchema `json:"definitions,omitempty"`
	Defs        map[string]*JSONSchema `json:"$defs,omitempty"`
}

// ParsedEntity represents a parsed Backstage entity schema
type ParsedEntity struct {
	Name        string
	Kind        string
	Description string
	Spec        *JSONSchema
	AllSchemas  map[string]*JSONSchema // For reference resolution
}

// ParseSchemas parses all fetched schemas and returns parsed entities
func ParseSchemas(schemas fetch.SchemaMap) ([]*ParsedEntity, error) {
	// First, parse all schemas into JSONSchema structs
	allSchemas := make(map[string]*JSONSchema)
	for name, content := range schemas {
		var schema JSONSchema
		if err := json.Unmarshal(content, &schema); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", name, err)
		}
		allSchemas[name] = &schema
	}

	// Extract entity kinds from the kinds/ schemas
	var entities []*ParsedEntity
	for name, schema := range allSchemas {
		if !strings.HasPrefix(name, "kinds/") {
			continue
		}

		// Extract kind name from filename (e.g., "kinds/Component.v1alpha1.schema.json" -> "Component")
		baseName := filepath.Base(name)
		kind := strings.Split(baseName, ".")[0]

		entity := &ParsedEntity{
			Name:        kind,
			Kind:        kind,
			Description: schema.Description,
			AllSchemas:  allSchemas,
		}

		// Extract spec from the schema
		// Backstage schemas typically use allOf to compose Entity with kind-specific fields
		entity.Spec = extractSpec(schema, allSchemas)

		entities = append(entities, entity)
	}

	return entities, nil
}

// extractSpec extracts the spec schema from an entity schema
func extractSpec(schema *JSONSchema, allSchemas map[string]*JSONSchema) *JSONSchema {
	// First check if spec is directly in properties
	if schema.Properties != nil {
		if spec, ok := schema.Properties["spec"]; ok {
			return resolveRefs(spec, allSchemas)
		}
	}

	// Check in allOf compositions
	for _, subSchema := range schema.AllOf {
		resolved := resolveRefs(subSchema, allSchemas)
		if resolved.Properties != nil {
			if spec, ok := resolved.Properties["spec"]; ok {
				return resolveRefs(spec, allSchemas)
			}
		}
	}

	return nil
}

// resolveRefs resolves $ref references in a schema
func resolveRefs(schema *JSONSchema, allSchemas map[string]*JSONSchema) *JSONSchema {
	if schema == nil {
		return nil
	}

	if schema.Ref != "" {
		resolved := resolveRef(schema.Ref, schema, allSchemas)
		if resolved != nil {
			return resolved
		}
	}

	return schema
}

// resolveRef resolves a single $ref reference
func resolveRef(ref string, currentSchema *JSONSchema, allSchemas map[string]*JSONSchema) *JSONSchema {
	// Handle local references like "#/definitions/foo" or "#/$defs/foo"
	if strings.HasPrefix(ref, "#/") {
		parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
		if len(parts) >= 2 {
			switch parts[0] {
			case "definitions":
				if currentSchema.Definitions != nil {
					if def, ok := currentSchema.Definitions[parts[1]]; ok {
						return def
					}
				}
			case "$defs":
				if currentSchema.Defs != nil {
					if def, ok := currentSchema.Defs[parts[1]]; ok {
						return def
					}
				}
			}
		}
		return nil
	}

	// Handle external file references like "EntityMeta.schema.json"
	refFile := ref
	refPath := ""
	if idx := strings.Index(ref, "#"); idx != -1 {
		refFile = ref[:idx]
		refPath = ref[idx:]
	}

	if refSchema, ok := allSchemas[refFile]; ok {
		if refPath == "" {
			return refSchema
		}
		// Resolve path within the referenced schema
		return resolveRef(refPath, refSchema, allSchemas)
	}

	return nil
}

// GetTypeString returns the Go type string for a JSON schema type
func (s *JSONSchema) GetTypeString() string {
	if s.Type == nil {
		return "interface{}"
	}

	switch t := s.Type.(type) {
	case string:
		return jsonTypeToGoType(t)
	case []interface{}:
		// Handle union types - find the first non-null type
		for _, v := range t {
			if str, ok := v.(string); ok && str != "null" {
				return jsonTypeToGoType(str)
			}
		}
		return "interface{}"
	default:
		return "interface{}"
	}
}

func jsonTypeToGoType(jsonType string) string {
	switch jsonType {
	case "string":
		return "string"
	case "integer":
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "array":
		return "[]interface{}"
	case "object":
		return "map[string]interface{}"
	default:
		return "interface{}"
	}
}

// IsRequired checks if a field name is in the required list
func (s *JSONSchema) IsRequired(fieldName string) bool {
	for _, r := range s.Required {
		if r == fieldName {
			return true
		}
	}
	return false
}

// GetEnumStrings returns enum values as strings if applicable
func (s *JSONSchema) GetEnumStrings() []string {
	var result []string
	for _, v := range s.Enum {
		if str, ok := v.(string); ok {
			result = append(result, str)
		}
	}
	return result
}
