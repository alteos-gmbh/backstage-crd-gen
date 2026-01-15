package main

import (
	"os"

	"github.com/alteos-gmbh/backstage-crd-gen/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
