package api

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBasicAuthDisabledWhenUnset(t *testing.T) {
	t.Setenv("DYNO_DATA_BASIC_AUTH_USER", "")
	t.Setenv("DYNO_DATA_BASIC_AUTH_PASS", "")
	if BasicAuthFromEnv() != nil {
		t.Fatal("expected nil middleware")
	}
}

func TestBasicAuthRejectsAndAllowsHealth(t *testing.T) {
	t.Setenv("DYNO_DATA_BASIC_AUTH_USER", "admin")
	t.Setenv("DYNO_DATA_BASIC_AUTH_PASS", "secret")
	mw := BasicAuthFromEnv()
	ok := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/defaults", nil)
	mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})).ServeHTTP(ok, req)
	if ok.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", ok.Code)
	}

	health := httptest.NewRecorder()
	hreq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})).ServeHTTP(health, hreq)
	if health.Code != 200 {
		t.Fatalf("health bypass: %d", health.Code)
	}

	good := httptest.NewRecorder()
	greq := httptest.NewRequest(http.MethodGet, "/api/profiles", nil)
	greq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("admin:secret")))
	mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})).ServeHTTP(good, greq)
	if good.Code != 200 {
		t.Fatalf("valid creds: %d", good.Code)
	}
}