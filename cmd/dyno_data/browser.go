package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// uiURL builds the HTTP URL to open in a browser for a listen address (e.g. 127.0.0.1:8080).
func uiURL(listenAddr string) (string, error) {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		// Bare ":8080" or missing host.
		if strings.HasPrefix(listenAddr, ":") {
			return fmt.Sprintf("http://127.0.0.1%s", listenAddr), nil
		}
		return "", err
	}
	host = browserHost(host)
	return fmt.Sprintf("http://%s:%s", host, port), nil
}

// browserHost maps wildcard bind addresses to localhost for browser navigation.
func browserHost(host string) string {
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		return "127.0.0.1"
	default:
		return host
	}
}

// browserOpenCommand returns argv to open url in the default browser on this OS.
func browserOpenCommand(url string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"open", url}
	case "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	default:
		return []string{"xdg-open", url}
	}
}

func openInBrowser(url string) error {
	argv := browserOpenCommand(url)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func tryOpenBrowser(url string) {
	if err := openInBrowser(url); err != nil {
		log.Printf("warning: could not open browser for %s: %v", url, err)
	}
}