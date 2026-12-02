package safety

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
)

func TestReadOnlyFromConnection(t *testing.T) {
	spec := awsinternal.ConnectionSpec{ReadOnly: true}
	if !ReadOnlyActive(spec, nil) {
		t.Fatal("expected read-only from connection")
	}
}

func TestReadOnlyFromHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("X-Dyno-Read-Only", "true")
	spec := awsinternal.ConnectionSpec{}
	if !ReadOnlyActive(spec, req) {
		t.Fatal("expected read-only from header")
	}
}

func TestReadOnlyFromEnv(t *testing.T) {
	t.Setenv("DYNO_DATA_READ_ONLY", "true")
	spec := awsinternal.ConnectionSpec{}
	if !ReadOnlyActive(spec, nil) {
		t.Fatal("expected read-only from env")
	}
	os.Unsetenv("DYNO_DATA_READ_ONLY")
}