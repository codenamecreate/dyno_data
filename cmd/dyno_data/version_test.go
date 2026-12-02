package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/codenamecreate/dyno_data/internal/api"
)

func TestRunVersionOutput(t *testing.T) {
	api.ServerVersion = "1.2.3"
	buildCommit = "abcdef1"
	buildDate = "2026-01-02T03:04:05Z"

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	runVersion()
	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	out := buf.String()
	if !strings.Contains(out, "version 1.2.3") {
		t.Fatalf("missing version line: %q", out)
	}
	if !strings.Contains(out, "commit abcdef1") {
		t.Fatalf("missing commit line: %q", out)
	}
	if !strings.Contains(out, "built 2026-01-02T03:04:05Z") {
		t.Fatalf("missing build date line: %q", out)
	}
}