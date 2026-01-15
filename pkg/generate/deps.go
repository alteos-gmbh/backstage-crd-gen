package generate

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// MinControllerGenVersion is the minimum required version of controller-gen
const MinControllerGenVersion = "0.16.0"

// Version represents a semantic version
type Version struct {
	Major int
	Minor int
	Patch int
}

// ParseVersion parses a version string like "v0.16.0" or "0.16.0"
func ParseVersion(s string) (Version, error) {
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return Version{}, fmt.Errorf("invalid version format: %s", s)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return Version{}, fmt.Errorf("invalid major version: %s", parts[0])
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return Version{}, fmt.Errorf("invalid minor version: %s", parts[1])
	}

	patch := 0
	if len(parts) >= 3 {
		// Handle versions like "0.16.0-rc.1" by taking only the numeric part
		patchStr := strings.Split(parts[2], "-")[0]
		patch, err = strconv.Atoi(patchStr)
		if err != nil {
			return Version{}, fmt.Errorf("invalid patch version: %s", parts[2])
		}
	}

	return Version{Major: major, Minor: minor, Patch: patch}, nil
}

// Compare returns -1 if v < other, 0 if v == other, 1 if v > other
func (v Version) Compare(other Version) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}
	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}
	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}
	return 0
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// CheckControllerGen verifies that controller-gen is installed and meets the minimum version requirement
func CheckControllerGen() error {
	// Check if controller-gen is in PATH
	path, err := exec.LookPath("controller-gen")
	if err != nil {
		return fmt.Errorf("controller-gen not found in PATH. Please install it with: go install sigs.k8s.io/controller-tools/cmd/controller-gen@v%s", MinControllerGenVersion)
	}

	// Get the version
	cmd := exec.Command(path, "--version")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to get controller-gen version: %w\nstderr: %s", err, stderr.String())
	}

	// Parse version from output (format: "Version: v0.16.0")
	output := strings.TrimSpace(stdout.String())
	versionRegex := regexp.MustCompile(`(?:Version:\s*)?v?(\d+\.\d+\.\d+)`)
	matches := versionRegex.FindStringSubmatch(output)
	if len(matches) < 2 {
		return fmt.Errorf("could not parse controller-gen version from output: %s", output)
	}

	installedVersion, err := ParseVersion(matches[1])
	if err != nil {
		return fmt.Errorf("failed to parse installed version: %w", err)
	}

	minVersion, err := ParseVersion(MinControllerGenVersion)
	if err != nil {
		return fmt.Errorf("failed to parse minimum version: %w", err)
	}

	if installedVersion.Compare(minVersion) < 0 {
		return fmt.Errorf("controller-gen version %s is below minimum required version %s. Please upgrade with: go install sigs.k8s.io/controller-tools/cmd/controller-gen@v%s",
			installedVersion.String(), minVersion.String(), MinControllerGenVersion)
	}

	return nil
}

// GetControllerGenVersion returns the installed controller-gen version
func GetControllerGenVersion() (string, error) {
	path, err := exec.LookPath("controller-gen")
	if err != nil {
		return "", fmt.Errorf("controller-gen not found in PATH")
	}

	cmd := exec.Command(path, "--version")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get controller-gen version: %w", err)
	}

	output := strings.TrimSpace(stdout.String())
	versionRegex := regexp.MustCompile(`(?:Version:\s*)?v?(\d+\.\d+\.\d+)`)
	matches := versionRegex.FindStringSubmatch(output)
	if len(matches) < 2 {
		return output, nil // Return raw output if we can't parse it
	}

	return matches[1], nil
}
