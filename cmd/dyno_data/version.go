package main

import (
	"fmt"

	"github.com/codenamecreate/dyno_data/internal/api"
)

func runVersion() {
	// Single-line output remains api.ServerVersion for scripts that only read one field.
	fmt.Printf("version %s\n", api.ServerVersion)
	fmt.Printf("commit %s\n", buildCommit)
	fmt.Printf("built %s\n", buildDate)
}