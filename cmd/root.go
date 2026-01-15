package cmd

import (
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

func init() {
	rootCmd.AddCommand(generateCmd)
}
