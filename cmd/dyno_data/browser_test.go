package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestUIURL(t *testing.T) {
	tests := []struct {
		addr string
		want string
	}{
		{"127.0.0.1:8080", "http://127.0.0.1:8080"},
		{":8080", "http://127.0.0.1:8080"},
		{"0.0.0.0:8080", "http://127.0.0.1:8080"},
		{"[::]:8080", "http://127.0.0.1:8080"},
	}
	for _, tc := range tests {
		got, err := uiURL(tc.addr)
		if err != nil {
			t.Fatalf("uiURL(%q): %v", tc.addr, err)
		}
		if got != tc.want {
			t.Fatalf("uiURL(%q) = %q, want %q", tc.addr, got, tc.want)
		}
	}
}

func TestBrowserHost(t *testing.T) {
	if browserHost("0.0.0.0") != "127.0.0.1" {
		t.Fatal("expected 0.0.0.0 to map to 127.0.0.1")
	}
	if browserHost("10.0.0.5") != "10.0.0.5" {
		t.Fatal("expected explicit host preserved")
	}
}

func TestBrowserOpenCommand(t *testing.T) {
	cmd := browserOpenCommand("http://127.0.0.1:8080")
	switch runtime.GOOS {
	case "darwin":
		if cmd[0] != "open" || cmd[1] != "http://127.0.0.1:8080" {
			t.Fatalf("darwin cmd = %v", cmd)
		}
	case "windows":
		if len(cmd) != 3 || cmd[0] != "rundll32" || !strings.Contains(cmd[1], "url.dll") {
			t.Fatalf("windows cmd = %v", cmd)
		}
	default:
		if cmd[0] != "xdg-open" {
			t.Fatalf("linux cmd = %v", cmd)
		}
	}
}