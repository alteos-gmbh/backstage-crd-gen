package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alteos-gmbh/backstage-crd-gen/pkg/schema"
)

func TestGenerateTypes(t *testing.T) {
	// Create temp directory for output
	tempDir, err := os.MkdirTemp("", "generate-types-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func(path string) {
		_ = os.RemoveAll(path)
	}(tempDir)

	entities := []*schema.ParsedEntity{
		{
			Kind:        "Component",
			Name:        "Component",
			Description: "A software component",
			Spec: &schema.JSONSchema{
				Type: "object",
				Properties: map[string]*schema.JSONSchema{
					"type":      {Type: "string"},
					"lifecycle": {Type: "string"},
					"owner":     {Type: "string"},
				},
				Required: []string{"type", "owner"},
			},
			AllSchemas: make(map[string]*schema.JSONSchema),
		},
	}

	err = GenerateTypes(entities, tempDir)
	if err != nil {
		t.Fatalf("GenerateTypes failed: %v", err)
	}

	// Verify groupversion_info.go was created
	gvPath := filepath.Join(tempDir, "groupversion_info.go")
	if _, err := os.Stat(gvPath); os.IsNotExist(err) {
		t.Error("groupversion_info.go was not created")
	}

	// Verify types.go was created
	typesPath := filepath.Join(tempDir, "types.go")
	content, err := os.ReadFile(typesPath)
	if err != nil {
		t.Fatalf("failed to read types.go: %v", err)
	}

	// Check for expected content
	contentStr := string(content)
	if !strings.Contains(contentStr, "type ComponentSpec struct") {
		t.Error("expected ComponentSpec struct definition")
	}
	if !strings.Contains(contentStr, "type Component struct") {
		t.Error("expected Component struct definition")
	}
	if !strings.Contains(contentStr, "type ComponentList struct") {
		t.Error("expected ComponentList struct definition")
	}
	if !strings.Contains(contentStr, "+kubebuilder:object:root=true") {
		t.Error("expected kubebuilder object root marker")
	}
}

func TestGenerateShortName(t *testing.T) {
	tests := []struct {
		kind     string
		expected string
	}{
		{"Component", "bsc"},
		{"API", "bsa"},
		{"System", "bss"},
		{"Domain", "bsd"},
		{"Resource", "bsr"},
		{"Group", "bsg"},
		{"User", "bsu"},
		{"Location", "bsl"},
		{"", "bs"},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			result := generateShortName(tt.kind)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetPrintColumns(t *testing.T) {
	// Test Component print columns
	cols := getPrintColumns("Component")
	if len(cols) != 3 {
		t.Errorf("expected 3 print columns for Component, got %d", len(cols))
	}

	// Test User print columns (different structure)
	userCols := getPrintColumns("User")
	if len(userCols) != 2 {
		t.Errorf("expected 2 print columns for User, got %d", len(userCols))
	}

	// Verify column names
	hasDisplayName := false
	for _, col := range userCols {
		if col.Name == "DisplayName" {
			hasDisplayName = true
		}
	}
	if !hasDisplayName {
		t.Error("expected DisplayName print column for User")
	}
}

func TestToGoFieldName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"type", "Type"},
		{"lifecycle", "Lifecycle"},
		{"owner", "Owner"},
		{"providesApis", "ProvidesApis"},
		{"dependsOn", "DependsOn"},
		{"snake_case", "SnakeCase"},
		{"kebab-case", "KebabCase"},
		{"alreadyPascal", "AlreadyPascal"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toGoFieldName(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestSplitWords(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"camelCase", []string{"camel", "case"}},
		{"snake_case", []string{"snake", "case"}},
		{"kebab-case", []string{"kebab", "case"}},
		{"PascalCase", []string{"pascal", "case"}},
		{"simple", []string{"simple"}},
		{"XMLParser", []string{"x", "m", "l", "parser"}},
		{"", nil},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := splitWords(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d words, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for i, word := range result {
				if word != tt.expected[i] {
					t.Errorf("expected word %d to be %q, got %q", i, tt.expected[i], word)
				}
			}
		})
	}
}

func TestGenerateValidationMarkers(t *testing.T) {
	minLen := 1
	maxLen := 100
	minVal := 0.0
	maxVal := 100.0
	minItems := 1
	maxItems := 10

	tests := []struct {
		name     string
		schema   *schema.JSONSchema
		required bool
		expected []string
	}{
		{
			name:     "required field",
			schema:   &schema.JSONSchema{Type: "string"},
			required: true,
			expected: []string{"+kubebuilder:validation:Required"},
		},
		{
			name:     "optional field",
			schema:   &schema.JSONSchema{Type: "string"},
			required: false,
			expected: []string{"+optional"},
		},
		{
			name: "string with minLength",
			schema: &schema.JSONSchema{
				Type:      "string",
				MinLength: &minLen,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:MinLength=1"},
		},
		{
			name: "string with maxLength",
			schema: &schema.JSONSchema{
				Type:      "string",
				MaxLength: &maxLen,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:MaxLength=100"},
		},
		{
			name: "string with pattern",
			schema: &schema.JSONSchema{
				Type:    "string",
				Pattern: "^[a-z]+$",
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:Pattern=`^[a-z]+$`"},
		},
		{
			name: "enum values",
			schema: &schema.JSONSchema{
				Type: "string",
				Enum: []interface{}{"production", "staging", "development"},
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:Enum=production;staging;development"},
		},
		{
			name: "numeric minimum",
			schema: &schema.JSONSchema{
				Type:    "integer",
				Minimum: &minVal,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:Minimum=0"},
		},
		{
			name: "numeric maximum",
			schema: &schema.JSONSchema{
				Type:    "integer",
				Maximum: &maxVal,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:Maximum=100"},
		},
		{
			name: "array with minItems",
			schema: &schema.JSONSchema{
				Type:     "array",
				MinItems: &minItems,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:MinItems=1"},
		},
		{
			name: "array with maxItems",
			schema: &schema.JSONSchema{
				Type:     "array",
				MaxItems: &maxItems,
			},
			required: false,
			expected: []string{"+optional", "+kubebuilder:validation:MaxItems=10"},
		},
		{
			name:     "nil schema optional",
			schema:   nil,
			required: false,
			expected: []string{"+optional"},
		},
		{
			name:     "nil schema required",
			schema:   nil,
			required: true,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateValidationMarkers(tt.schema, tt.required)

			if len(result) != len(tt.expected) {
				t.Errorf("expected %d markers, got %d: %v", len(tt.expected), len(result), result)
				return
			}

			for i, marker := range result {
				if marker != tt.expected[i] {
					t.Errorf("expected marker %d to be %q, got %q", i, tt.expected[i], marker)
				}
			}
		})
	}
}

func TestGetCommonFields(t *testing.T) {
	// Test Component common fields
	componentFields := getCommonFields("Component")
	if len(componentFields) == 0 {
		t.Error("expected non-empty fields for Component")
	}

	// Verify required fields are present
	hasOwner := false
	for _, f := range componentFields {
		if f.JSONName == "owner" {
			hasOwner = true
			if !f.Required {
				t.Error("expected 'owner' to be required")
			}
		}
	}
	if !hasOwner {
		t.Error("expected 'owner' field for Component")
	}

	// Test User fields (different structure)
	userFields := getCommonFields("User")
	hasProfile := false
	for _, f := range userFields {
		if f.JSONName == "profile" {
			hasProfile = true
		}
	}
	if !hasProfile {
		t.Error("expected 'profile' field for User")
	}

	// Test Group fields
	groupFields := getCommonFields("Group")
	hasChildren := false
	for _, f := range groupFields {
		if f.JSONName == "children" {
			hasChildren = true
			if !f.Required {
				t.Error("expected 'children' to be required for Group")
			}
		}
	}
	if !hasChildren {
		t.Error("expected 'children' field for Group")
	}
}

func TestExtractFields(t *testing.T) {
	entity := &schema.ParsedEntity{
		Kind: "Component",
		Spec: &schema.JSONSchema{
			Type: "object",
			Properties: map[string]*schema.JSONSchema{
				"type":      {Type: "string", Description: "The type of component"},
				"lifecycle": {Type: "string"},
				"owner":     {Type: "string"},
			},
			Required: []string{"type", "owner"},
		},
		AllSchemas: make(map[string]*schema.JSONSchema),
	}

	fields := extractFields(entity)

	if len(fields) < 3 {
		t.Fatalf("expected at least 3 fields, got %d", len(fields))
	}

	// Verify fields are sorted alphabetically
	for i := 1; i < len(fields); i++ {
		if fields[i-1].JSONName > fields[i].JSONName {
			t.Errorf("fields not sorted: %s > %s", fields[i-1].JSONName, fields[i].JSONName)
		}
	}

	// Find the type field and verify it
	for _, f := range fields {
		if f.JSONName == "type" {
			if !f.Required {
				t.Error("expected 'type' to be required")
			}
			if f.Comment != "The type of component" {
				t.Errorf("expected comment 'The type of component', got %q", f.Comment)
			}
		}
	}
}

func TestSchemaToGoType(t *testing.T) {
	tests := []struct {
		name     string
		schema   *schema.JSONSchema
		expected string
	}{
		{
			name:     "nil schema",
			schema:   nil,
			expected: "apiextensionsv1.JSON",
		},
		{
			name:     "string type",
			schema:   &schema.JSONSchema{Type: "string"},
			expected: "string",
		},
		{
			name:     "integer type",
			schema:   &schema.JSONSchema{Type: "integer"},
			expected: "int64",
		},
		{
			name:     "boolean type",
			schema:   &schema.JSONSchema{Type: "boolean"},
			expected: "bool",
		},
		{
			name: "array of strings",
			schema: &schema.JSONSchema{
				Type:  "array",
				Items: &schema.JSONSchema{Type: "string"},
			},
			expected: "[]string",
		},
		{
			name:     "object type",
			schema:   &schema.JSONSchema{Type: "object"},
			expected: "apiextensionsv1.JSON",
		},
		{
			name:     "schema with ref",
			schema:   &schema.JSONSchema{Ref: "#/definitions/Something"},
			expected: "apiextensionsv1.JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := schemaToGoType(tt.schema, nil)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestAppendCustomFields(t *testing.T) {
	// Test Resource kind gets Alteos field
	fields := []FieldData{
		{GoName: "Type", JSONName: "type"},
	}

	result := appendCustomFields("Resource", fields)

	hasAlteos := false
	for _, f := range result {
		if f.GoName == "Alteos" {
			hasAlteos = true
			if f.GoType != "apiextensionsv1.JSON" {
				t.Errorf("expected Alteos field type to be apiextensionsv1.JSON, got %s", f.GoType)
			}
		}
	}
	if !hasAlteos {
		t.Error("expected Alteos field for Resource kind")
	}

	// Test other kind doesn't get Alteos field
	componentResult := appendCustomFields("Component", fields)
	for _, f := range componentResult {
		if f.GoName == "Alteos" {
			t.Error("Component should not have Alteos field")
		}
	}
}
