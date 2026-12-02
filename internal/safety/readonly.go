package safety

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
)

// ErrReadOnly is returned when a write is blocked by read-only mode.
var ErrReadOnly = errors.New("write operations are disabled: read-only lock is active")

// ReadOnlyActive reports whether mutations must be rejected for this request.
func ReadOnlyActive(spec awsinternal.ConnectionSpec, r *http.Request) bool {
	if serverReadOnly() {
		return true
	}
	if spec.ReadOnly {
		return true
	}
	if r != nil {
		if v := strings.TrimSpace(r.Header.Get("X-Dyno-Read-Only")); v != "" {
			if b, err := strconv.ParseBool(v); err == nil && b {
				return true
			}
		}
	}
	return false
}

func serverReadOnly() bool {
	v := strings.TrimSpace(os.Getenv("DYNO_DATA_READ_ONLY"))
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	return err == nil && b
}