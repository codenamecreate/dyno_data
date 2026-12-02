package main

import (
	"fmt"

	"github.com/codenamecreate/dyno_data/internal/api"
)

func runVersion() {
	fmt.Println(api.ServerVersion)
}