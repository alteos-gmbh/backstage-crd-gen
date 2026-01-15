package cmd

import (
	"fmt"

	"github.com/alteos-gmbh/backstage-crd-gen/internal/versions"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "backstage-crd-gen",
	Short: "Generate Kubernetes CRDs from Backstage catalog schemas",
	Long: `backstage-crd-gen is a CLI tool that generates Kubernetes Custom Resource Definitions (CRDs) from Backstage catalog entity schemas.

The generated CRDs allow storing Backstage catalog entities as Kubernetes resources.`,
}

func Execute() error {
	return rootCmd.Execute()
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("backstage-crd-gen %s\n", versions.Version)
		fmt.Printf("Build time: %s\n", versions.BuildTime)
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)
	rootCmd.AddCommand(versionCmd)
}
