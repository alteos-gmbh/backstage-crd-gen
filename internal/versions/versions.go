// Package versions centralizes all version constants for the project.
package versions

// CLI version info - set via LDFLAGS at build time
var (
	Version   = "dev"
	BuildTime = "unknown"
)

// Dependency versions for generated CRD modules
const (
	// GoVersion is the Go version used in generated go.mod files
	GoVersion = "1.25"

	// MinControllerGenVersion is the minimum required version of controller-gen
	MinControllerGenVersion = "0.20.0"

	// Kubernetes library versions
	// controller-runtime v0.20.x requires k8s.io libs v0.32.x
	K8sAPIExtensionsVersion  = "0.32.0"
	K8sAPIMachineryVersion   = "0.32.0"
	ControllerRuntimeVersion = "0.20.0"
)
