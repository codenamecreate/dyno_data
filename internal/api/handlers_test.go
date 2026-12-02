package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
	ddb "github.com/codenamecreate/dyno_data/internal/dynamodb"
)

type mockTableAPI struct {
	tables *ddb.ListTablesPage
}

func (m *mockTableAPI) TestConnection(ctx context.Context, local bool, region string) (*ddb.ConnectionTestResult, error) {
	return &ddb.ConnectionTestResult{Source: "local", Local: true, Region: region}, nil
}

func (m *mockTableAPI) ListTables(ctx context.Context, in ddb.ListTablesInput) (*ddb.ListTablesPage, error) {
	if m.tables != nil {
		return m.tables, nil
	}
	return &ddb.ListTablesPage{TableNames: []string{"users"}}, nil
}

func (m *mockTableAPI) DescribeTable(ctx context.Context, tableName string) (*ddb.TableDescription, error) {
	return &ddb.TableDescription{TableName: tableName}, nil
}

func (m *mockTableAPI) Query(ctx context.Context, tableName string, in ddb.QueryInput) (*ddb.ReadPage, error) {
	return &ddb.ReadPage{Items: nil, Count: 0}, nil
}

func (m *mockTableAPI) Scan(ctx context.Context, tableName string, in ddb.ScanInput) (*ddb.ReadPage, error) {
	return &ddb.ReadPage{Items: nil, Count: 0}, nil
}

func (m *mockTableAPI) SeedLocalSample(ctx context.Context) (*ddb.SeedLocalResult, error) {
	return &ddb.SeedLocalResult{TableName: ddb.SampleTableName, ItemsSeeded: 1}, nil
}

func (m *mockTableAPI) PutItem(ctx context.Context, tableName string, in ddb.PutItemInput) (*ddb.MutationResult, error) {
	return &ddb.MutationResult{DurationMs: 1}, nil
}

func (m *mockTableAPI) UpdateItem(ctx context.Context, tableName string, in ddb.UpdateItemInput) (*ddb.MutationResult, error) {
	return &ddb.MutationResult{DurationMs: 1}, nil
}

func (m *mockTableAPI) DeleteItem(ctx context.Context, tableName string, in ddb.DeleteItemInput) (*ddb.MutationResult, error) {
	return &ddb.MutationResult{DurationMs: 1}, nil
}

func (m *mockTableAPI) ImportItems(ctx context.Context, tableName string, in ddb.ImportItemsInput) (*ddb.ImportResult, error) {
	return &ddb.ImportResult{ImportedCount: len(in.Items), DurationMs: 1}, nil
}

func (m *mockTableAPI) BatchDeleteItems(ctx context.Context, tableName string, in ddb.BatchDeleteItemsInput) (*ddb.BatchDeleteResult, error) {
	return &ddb.BatchDeleteResult{DeletedCount: len(in.Keys), DurationMs: 1}, nil
}

func (m *mockTableAPI) ExecutePartiQL(ctx context.Context, in ddb.PartiQLInput) (*ddb.PartiQLResult, error) {
	return &ddb.PartiQLResult{Count: 0, DurationMs: 1, IsWrite: ddb.PartiQLIsWrite(in.Statement)}, nil
}

func (m *mockTableAPI) StreamTableExport(ctx context.Context, tableName string, in ddb.ExportInput, w io.Writer) (*ddb.ExportStats, error) {
	_, _ = w.Write([]byte("id\na\n"))
	return &ddb.ExportStats{ItemsExported: 1, DurationMs: 1}, nil
}

type mockFactory struct {
	client TableAPI
	local  bool
}

func (f mockFactory) New(ctx context.Context, spec awsinternal.ConnectionSpec) (TableAPI, bool, error) {
	return f.client, f.local, nil
}

func TestHealth(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	h.Health(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestListTablesPOST(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":        "local",
			"region":      "us-east-1",
			"endpointUrl": "http://localhost:8000",
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ListTables(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestProfilesEndpoint(t *testing.T) {
	h := &Handler{
		Factory: LiveFactory{},
		ProfileLister: func() ([]awsinternal.ProfileSummary, error) {
			return []awsinternal.ProfileSummary{{Name: "dev", SSO: true, Region: "us-east-1"}}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/profiles", nil)
	rec := httptest.NewRecorder()
	h.Profiles(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

func TestSeedLocalForbiddenForAWS(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: false},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":   "profile",
			"region": "us-east-1",
			"profile": "default",
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/local/seed", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.SeedLocal(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d want 403", rec.Code)
	}
}

func TestSeedLocalOK(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":        "local",
			"region":      "us-east-1",
			"endpointUrl": "http://localhost:8000",
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/local/seed", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.SeedLocal(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestPutItemReadOnlyForbidden(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":     "local",
			"region":   "us-east-1",
			"readOnly": true,
		},
		"put": map[string]any{
			"partitionKeyAttribute": "id",
			"item": map[string]any{
				"id": map[string]any{"S": "x"},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/put", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.PutItem(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestPutItemOK(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":   "local",
			"region": "us-east-1",
		},
		"put": map[string]any{
			"partitionKeyAttribute": "id",
			"item": map[string]any{
				"id": map[string]any{"S": "x"},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/put", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.PutItem(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestImportReadOnlyEnvForbidden(t *testing.T) {
	t.Setenv("DYNO_DATA_READ_ONLY", "true")
	defer t.Setenv("DYNO_DATA_READ_ONLY", "")

	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":   "local",
			"region": "us-east-1",
		},
		"import": map[string]any{
			"items": []map[string]any{
				{"id": map[string]any{"S": "a"}},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/import", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.ImportItems(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateItemHandler(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{"mode": "local", "region": "us-east-1"},
		"update": map[string]any{
			"key": map[string]any{"id": map[string]any{"S": "1"}},
			"changes": map[string]any{
				"set": map[string]any{
					"status": map[string]any{"S": "active"},
				},
				"remove": []string{"temp"},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/update", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.UpdateItem(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteItemHandler(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{"mode": "local", "region": "us-east-1"},
		"delete": map[string]any{
			"key": map[string]any{"id": map[string]any{"S": "1"}},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/delete", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.DeleteItem(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestBatchDeleteReadOnlyForbidden(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{
			"mode":     "local",
			"region":   "us-east-1",
			"readOnly": true,
		},
		"delete": map[string]any{
			"keys": []map[string]any{
				{"id": map[string]any{"S": "a"}},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/batch-delete", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.BatchDeleteItems(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestBatchDeleteOK(t *testing.T) {
	h := &Handler{
		Factory: mockFactory{client: &mockTableAPI{}, local: true},
	}
	body := map[string]any{
		"connection": map[string]any{"mode": "local", "region": "us-east-1"},
		"delete": map[string]any{
			"keys": []map[string]any{
				{"id": map[string]any{"S": "a"}},
				{"id": map[string]any{"S": "b"}},
			},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/tables/t/items/batch-delete", bytes.NewReader(b))
	rec := httptest.NewRecorder()
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "t")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	h.BatchDeleteItems(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var result ddb.BatchDeleteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.DeletedCount != 2 {
		t.Fatalf("deleted %d want 2", result.DeletedCount)
	}
}

func TestSSOErrorResponse(t *testing.T) {
	h := &Handler{}
	rec := httptest.NewRecorder()
	h.writeAWSError(rec, "corp", &awsinternal.SSOTokenError{
		Profile:     "corp",
		Remediation: "aws sso login --profile corp",
		Err:         errors.New("expired"),
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}