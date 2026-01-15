package generate

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
)

func goModTemplate() string {
	return fmt.Sprintf(`module backstage-crds

go %s

require (
	k8s.io/apiextensions-apiserver v%s
	k8s.io/apimachinery v%s
	sigs.k8s.io/controller-runtime v%s
)
`, versions.GoVersion, versions.K8sAPIExtensionsVersion, versions.K8sAPIMachineryVersion, versions.ControllerRuntimeVersion)
}

// GenerateCRDs generates CRD YAML files using controller-gen
func GenerateCRDs(typesDir, outputDir string) error {
	// Create go.mod in the temp directory
	goModPath := filepath.Join(typesDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(goModTemplate()), 0644); err != nil {
		return fmt.Errorf("failed to write go.mod: %w", err)
	}

	// Run go mod tidy to resolve dependencies
	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = typesDir
	tidyCmd.Env = append(os.Environ(), "GO111MODULE=on")
	var tidyStderr bytes.Buffer
	tidyCmd.Stderr = &tidyStderr
	if err := tidyCmd.Run(); err != nil {
		return fmt.Errorf("go mod tidy failed: %w\n%s", err, tidyStderr.String())
	}

	// Create output directory for CRDs
	crdOutputDir := filepath.Join(typesDir, "crds")
	if err := os.MkdirAll(crdOutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create CRD output directory: %w", err)
	}

	// Run controller-gen to generate CRDs
	// controller-gen crd paths=./api/... output:crd:dir=./crds
	controllerGenCmd := exec.Command(
		"controller-gen",
		"crd",
		"paths=./api/...",
		fmt.Sprintf("output:crd:dir=%s", crdOutputDir),
	)
	controllerGenCmd.Dir = typesDir
	controllerGenCmd.Env = append(os.Environ(), "GO111MODULE=on")
	var stderr bytes.Buffer
	controllerGenCmd.Stderr = &stderr
	var stdout bytes.Buffer
	controllerGenCmd.Stdout = &stdout

	if err := controllerGenCmd.Run(); err != nil {
		return fmt.Errorf("controller-gen failed: %w\nstderr: %s\nstdout: %s", err, stderr.String(), stdout.String())
	}

	// Copy generated CRDs to output directory
	entries, err := os.ReadDir(crdOutputDir)
	if err != nil {
		return fmt.Errorf("failed to read CRD output directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		srcPath := filepath.Join(crdOutputDir, entry.Name())
		dstPath := filepath.Join(outputDir, entry.Name())

		content, err := os.ReadFile(srcPath)
		if err != nil {
			return fmt.Errorf("failed to read CRD file %s: %w", entry.Name(), err)
		}

		if err := os.WriteFile(dstPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write CRD file %s: %w", entry.Name(), err)
		}
	}

	return nil
}
