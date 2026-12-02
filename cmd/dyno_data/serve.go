package main

import (
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/codenamecreate/dyno_data/internal/api"
)

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", defaultListenAddr(), "listen address")
	openUI := fs.Bool("open", false, "open the UI in the default browser once the listener is ready")
	_ = fs.Parse(args)

	handler := api.NewRouter()
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	actual := ln.Addr().String()
	log.Printf("dyno_data listening on %s", actual)

	if *openUI {
		url, err := uiURL(actual)
		if err != nil {
			log.Printf("warning: could not resolve UI URL for %q: %v", actual, err)
		} else {
			tryOpenBrowser(url)
		}
	}

	return http.Serve(ln, handler)
}