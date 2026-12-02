package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/codenamecreate/dyno_data/internal/api"
)

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", defaultAddr(), "listen address")
	_ = fs.Parse(args)

	handler := api.NewRouter()
	log.Printf("dyno_data listening on %s", *addr)
	return http.ListenAndServe(*addr, handler)
}

func defaultAddr() string {
	if v := os.Getenv("DYNO_DATA_ADDR"); v != "" {
		return v
	}
	return ":8080"
}

func init() {
	// Allow ldflags to set version via api.ServerVersion from main if needed.
	_ = fmt.Sprintf
}