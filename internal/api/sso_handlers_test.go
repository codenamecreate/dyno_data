package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSSOPollRequiresLoginId(t *testing.T) {
	h := NewHandler()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/sso/poll", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	h.SSOPoll(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rec.Code)
	}
}