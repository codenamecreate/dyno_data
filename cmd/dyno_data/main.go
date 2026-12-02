package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "serve":
		if err := runServe(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "version":
		runVersion()
	case "doctor":
		if err := runDoctor(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "usage: dyno_data <serve|version|doctor>\n")
	fmt.Fprintf(os.Stderr, "  serve [--addr ADDR] [--open]  start API and UI\n")
	fmt.Fprintf(os.Stderr, "  version               print version\n")
	fmt.Fprintf(os.Stderr, "  doctor                check AWS config, SSO cache, and env vars\n")
}