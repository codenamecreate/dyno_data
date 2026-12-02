package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPartiQLSelectOK(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{"mode": "local", "region": "us-east-1"},
		"statement":  `SELECT * FROM "t"`,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/partiql", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ExecutePartiQL(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestPartiQLWriteReadOnlyForbidden(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":     "local",
			"region":   "us-east-1",
			"readOnly": true,
		},
		"statement": `DELETE FROM "t" WHERE id = 'x'`,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/partiql", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ExecutePartiQL(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestPartiQLWriteReadOnlyEnv(t *testing.T) {
	t.Setenv("DYNO_DATA_READ_ONLY", "true")
	defer os.Unsetenv("DYNO_DATA_READ_ONLY")

	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{"mode": "local", "region": "us-east-1"},
		"statement":  `UPDATE "t" SET x = 'y' WHERE id = 'a'`,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/partiql", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ExecutePartiQL(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}