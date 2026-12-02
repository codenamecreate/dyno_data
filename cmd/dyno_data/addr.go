package main

import (
	"os"
	"strings"
)

// defaultListenAddr returns the bind address when --addr is omitted and DYNO_DATA_ADDR is unset.
func defaultListenAddr() string {
	if v := os.Getenv("DYNO_DATA_ADDR"); v != "" {
		return v
	}
	if runningInDocker() {
		return "0.0.0.0:8080"
	}
	return "127.0.0.1:8080"
}

// runningInDocker detects common container runtime markers without external dependencies.
func runningInDocker() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	data, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	s := string(data)
	for _, marker := range []string{"docker", "containerd", "kubepods"} {
		if strings.Contains(s, marker) {
			return true
		}
	}
	return false
}