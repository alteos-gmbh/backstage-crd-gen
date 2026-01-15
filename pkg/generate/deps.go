package generate

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
)

var versionRegex = regexp.MustCompile(`(?:Version:\s*)?v?(\d+)\.(\d+)\.(\d+)`)

// CheckControllerGen verifies controller-gen is installed and meets minimum version.
// Returns the installed version string, or an error if not found or too old.
func CheckControllerGen() (string, error) {
	path, err := exec.LookPath("controller-gen")
	if err != nil {
		return "", fmt.Errorf("controller-gen not found. Install with: go install sigs.k8s.io/controller-tools/cmd/controller-gen@v%s", versions.MinControllerGenVersion)
	}

	cmd := exec.Command(path, "--version")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get controller-gen version: %w", err)
	}

	output := strings.TrimSpace(stdout.String())
	matches := versionRegex.FindStringSubmatch(output)
	if len(matches) < 4 {
		return "", fmt.Errorf("unparseable version output from controller-gen: %q", output)
	}

	installedVersion := fmt.Sprintf("%s.%s.%s", matches[1], matches[2], matches[3])

	if !isVersionAtLeast(installedVersion, versions.MinControllerGenVersion) {
		return "", fmt.Errorf("controller-gen %s is below minimum %s. Upgrade with: go install sigs.k8s.io/controller-tools/cmd/controller-gen@v%s",
			installedVersion, versions.MinControllerGenVersion, versions.MinControllerGenVersion)
	}

	return installedVersion, nil
}

// isVersionAtLeast returns true if version >= minVersion (simple major.minor.patch comparison)
func isVersionAtLeast(version, minVersion string) bool {
	v := parseVersionParts(version)
	min := parseVersionParts(minVersion)

	if v[0] != min[0] {
		return v[0] > min[0]
	}
	if v[1] != min[1] {
		return v[1] > min[1]
	}
	return v[2] >= min[2]
}

// parseVersionParts extracts [major, minor, patch] as ints, defaults to 0 on error
func parseVersionParts(s string) [3]int {
	s = strings.TrimPrefix(s, "v")
	parts := strings.Split(s, ".")
	var result [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		_, _ = fmt.Sscanf(strings.Split(parts[i], "-")[0], "%d", &result[i])
	}
	return result
}
