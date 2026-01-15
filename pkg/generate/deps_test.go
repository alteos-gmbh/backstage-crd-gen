package generate

import (
	"testing"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
)

func TestIsVersionAtLeast(t *testing.T) {
	tests := []struct {
		version    string
		minVersion string
		expected   bool
	}{
		{"0.20.0", "0.20.0", true},  // equal
		{"0.21.0", "0.20.0", true},  // minor greater
		{"1.0.0", "0.20.0", true},   // major greater
		{"0.20.1", "0.20.0", true},  // patch greater
		{"0.19.0", "0.20.0", false}, // minor less
		{"0.20.0", "1.0.0", false},  // major less
		{"0.20.0", "0.20.1", false}, // patch less
		{"v0.20.0", "0.20.0", true}, // with v prefix
	}

	for _, tt := range tests {
		t.Run(tt.version+"_vs_"+tt.minVersion, func(t *testing.T) {
			result := isVersionAtLeast(tt.version, tt.minVersion)
			if result != tt.expected {
				t.Errorf("isVersionAtLeast(%q, %q) = %v, want %v", tt.version, tt.minVersion, result, tt.expected)
			}
		})
	}
}

func TestParseVersionParts(t *testing.T) {
	tests := []struct {
		input    string
		expected [3]int
	}{
		{"0.20.0", [3]int{0, 20, 0}},
		{"v0.20.0", [3]int{0, 20, 0}},
		{"1.2.3", [3]int{1, 2, 3}},
		{"0.20.0-rc.1", [3]int{0, 20, 0}}, // strips suffix
		{"10.25.100", [3]int{10, 25, 100}},
		{"invalid", [3]int{0, 0, 0}}, // defaults to zeros
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseVersionParts(tt.input)
			if result != tt.expected {
				t.Errorf("parseVersionParts(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMinControllerGenVersion(t *testing.T) {
	// Verify the constant parses correctly
	parts := parseVersionParts(versions.MinControllerGenVersion)
	if parts[0] == 0 && parts[1] == 0 && parts[2] == 0 {
		t.Errorf("MinControllerGenVersion %q parsed to zeros", versions.MinControllerGenVersion)
	}
}
