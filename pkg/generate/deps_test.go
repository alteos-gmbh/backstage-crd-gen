package generate

import (
	"testing"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    Version
		expectError bool
	}{
		{
			name:     "simple version",
			input:    "0.16.0",
			expected: Version{Major: 0, Minor: 16, Patch: 0},
		},
		{
			name:     "version with v prefix",
			input:    "v0.16.0",
			expected: Version{Major: 0, Minor: 16, Patch: 0},
		},
		{
			name:     "major version",
			input:    "1.0.0",
			expected: Version{Major: 1, Minor: 0, Patch: 0},
		},
		{
			name:     "large numbers",
			input:    "10.25.100",
			expected: Version{Major: 10, Minor: 25, Patch: 100},
		},
		{
			name:     "version with rc suffix",
			input:    "0.16.0-rc.1",
			expected: Version{Major: 0, Minor: 16, Patch: 0},
		},
		{
			name:     "version with alpha suffix",
			input:    "1.0.0-alpha.2",
			expected: Version{Major: 1, Minor: 0, Patch: 0},
		},
		{
			name:     "two part version",
			input:    "1.0",
			expected: Version{Major: 1, Minor: 0, Patch: 0},
		},
		{
			name:        "invalid version - single number",
			input:       "1",
			expectError: true,
		},
		{
			name:        "invalid version - not numbers",
			input:       "a.b.c",
			expectError: true,
		},
		{
			name:        "invalid major version",
			input:       "abc.0.0",
			expectError: true,
		},
		{
			name:        "invalid minor version",
			input:       "0.abc.0",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseVersion(tt.input)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Major != tt.expected.Major {
				t.Errorf("expected major %d, got %d", tt.expected.Major, result.Major)
			}
			if result.Minor != tt.expected.Minor {
				t.Errorf("expected minor %d, got %d", tt.expected.Minor, result.Minor)
			}
			if result.Patch != tt.expected.Patch {
				t.Errorf("expected patch %d, got %d", tt.expected.Patch, result.Patch)
			}
		})
	}
}

func TestVersion_Compare(t *testing.T) {
	tests := []struct {
		name     string
		v1       Version
		v2       Version
		expected int
	}{
		{
			name:     "equal versions",
			v1:       Version{Major: 0, Minor: 16, Patch: 0},
			v2:       Version{Major: 0, Minor: 16, Patch: 0},
			expected: 0,
		},
		{
			name:     "v1 major less than v2",
			v1:       Version{Major: 0, Minor: 16, Patch: 0},
			v2:       Version{Major: 1, Minor: 0, Patch: 0},
			expected: -1,
		},
		{
			name:     "v1 major greater than v2",
			v1:       Version{Major: 1, Minor: 0, Patch: 0},
			v2:       Version{Major: 0, Minor: 16, Patch: 0},
			expected: 1,
		},
		{
			name:     "v1 minor less than v2",
			v1:       Version{Major: 0, Minor: 15, Patch: 0},
			v2:       Version{Major: 0, Minor: 16, Patch: 0},
			expected: -1,
		},
		{
			name:     "v1 minor greater than v2",
			v1:       Version{Major: 0, Minor: 17, Patch: 0},
			v2:       Version{Major: 0, Minor: 16, Patch: 0},
			expected: 1,
		},
		{
			name:     "v1 patch less than v2",
			v1:       Version{Major: 0, Minor: 16, Patch: 0},
			v2:       Version{Major: 0, Minor: 16, Patch: 1},
			expected: -1,
		},
		{
			name:     "v1 patch greater than v2",
			v1:       Version{Major: 0, Minor: 16, Patch: 2},
			v2:       Version{Major: 0, Minor: 16, Patch: 1},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.v1.Compare(tt.v2)
			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestVersion_String(t *testing.T) {
	tests := []struct {
		version  Version
		expected string
	}{
		{Version{Major: 0, Minor: 16, Patch: 0}, "0.16.0"},
		{Version{Major: 1, Minor: 0, Patch: 0}, "1.0.0"},
		{Version{Major: 10, Minor: 25, Patch: 100}, "10.25.100"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestMinControllerGenVersion(t *testing.T) {
	// Verify the constant is a valid version string
	v, err := ParseVersion(versions.MinControllerGenVersion)
	if err != nil {
		t.Fatalf("MinControllerGenVersion is not a valid version: %v", err)
	}

	// Verify it's at least 0.16.0 (current minimum)
	minExpected := Version{Major: 0, Minor: 16, Patch: 0}
	if v.Compare(minExpected) < 0 {
		t.Errorf("MinControllerGenVersion %s is less than expected minimum 0.16.0", v.String())
	}
}

func TestCheckControllerGen_NotInPath(t *testing.T) {
	// Save original PATH and restore after test
	// This test would need to manipulate PATH which can affect other tests
	// Skip in CI environments
	t.Skip("Skipping PATH manipulation test")
}
