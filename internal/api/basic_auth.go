package api

import (
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"os"
	"strings"
)

// BasicAuthFromEnv returns middleware when DYNO_DATA_BASIC_AUTH_USER and
// DYNO_DATA_BASIC_AUTH_PASS are both set; otherwise nil (disabled).
func BasicAuthFromEnv() func(http.Handler) http.Handler {
	user := os.Getenv("DYNO_DATA_BASIC_AUTH_USER")
	pass := os.Getenv("DYNO_DATA_BASIC_AUTH_PASS")
	if user == "" || pass == "" {
		return nil
	}
	return basicAuthMiddleware(user, pass)
}

func basicAuthMiddleware(expectedUser, expectedPass string) func(http.Handler) http.Handler {
	expectUser := []byte(expectedUser)
	expectPass := []byte(expectedPass)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/health" {
				next.ServeHTTP(w, r)
				return
			}
			u, p, ok := parseBasicAuth(r)
			if !ok || !secureCompare([]byte(u), expectUser) || !secureCompare([]byte(p), expectPass) {
				w.Header().Set("WWW-Authenticate", `Basic realm="dyno_data"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func parseBasicAuth(r *http.Request) (user, pass string, ok bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Basic ") {
		return "", "", false
	}
	dec, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(h, "Basic "))
	if err != nil {
		return "", "", false
	}
	parts := strings.SplitN(string(dec), ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func secureCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare(a, b) == 1
}