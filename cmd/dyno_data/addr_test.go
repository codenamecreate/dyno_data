package main

import (
	"os"
	"testing"
)

func TestDefaultListenAddr(t *testing.T) {
	t.Setenv("DYNO_DATA_ADDR", "")
	if got := defaultListenAddr(); got != "127.0.0.1:8080" {
		t.Fatalf("defaultListenAddr() = %q, want 127.0.0.1:8080", got)
	}
}

func TestDefaultListenAddrFromEnv(t *testing.T) {
	t.Setenv("DYNO_DATA_ADDR", "0.0.0.0:9090")
	if got := defaultListenAddr(); got != "0.0.0.0:9090" {
		t.Fatalf("defaultListenAddr() = %q, want 0.0.0.0:9090", got)
	}
}

func TestRunningInDockerMarker(t *testing.T) {
	if _, err := os.Stat("/.dockerenv"); err != nil {
		if runningInDocker() {
			t.Fatal("expected not running in docker on dev VM without /.dockerenv")
		}
		return
	}
	if !runningInDocker() {
		t.Fatal("expected runningInDocker with /.dockerenv present")
	}
}