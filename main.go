package main

import (
	"os"

	"github.com/01xRezasec/scarynet-evidence-manager/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
