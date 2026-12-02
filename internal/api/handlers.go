package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
	ddb "github.com/codenamecreate/dyno_data/internal/dynamodb"
	"github.com/codenamecreate/dyno_data/internal/safety"
	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// Handler holds API dependencies.
type Handler struct {
	Factory      DynamoDBFactory
	ProfileLister func() ([]awsinternal.ProfileSummary, error)
}

// NewHandler returns the default handler wiring.
func NewHandler() *Handler {
	return &Handler{
		Factory: LiveFactory{},
		ProfileLister: awsinternal.DiscoverProfiles,
	}
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Version: ServerVersion})
}

func (h *Handler) Defaults(w http.ResponseWriter, r *http.Request) {
	localEndpoint := os.Getenv("AWS_ENDPOINT_URL_DYNAMODB")
	if localEndpoint == "" {
		localEndpoint = os.Getenv("AWS_ENDPOINT_URL")
	}
	hasEnv, hasSess := awsinternal.EnvCredentialsStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"localEndpoint":     localEndpoint,
		"region":            envOr("AWS_REGION", "us-east-1"),
		"hasEnvCredentials": hasEnv,
		"hasSessionToken":   hasSess,
	})
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (h *Handler) Profiles(w http.ResponseWriter, r *http.Request) {
	list, err := h.ProfileLister()
	if err != nil {
		// Missing AWS files is not fatal — return empty list
		list = []awsinternal.ProfileSummary{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": list})
}

func (h *Handler) TestConnection(w http.ResponseWriter, r *http.Request) {
	var req ConnectionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	region := req.Connection.Region
	if region == "" {
		region = "us-east-1"
	}
	result, err := svc.TestConnection(r.Context(), local, region)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type tablesListBody struct {
	ConnectionRequest
	Pagination ddb.ListTablesInput `json:"pagination,omitempty"`
}

func (h *Handler) ListTables(w http.ResponseWriter, r *http.Request) {
	var req tablesListBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, _, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	page, err := svc.ListTables(r.Context(), req.Pagination)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type describeBody struct {
	ConnectionRequest
}

func (h *Handler) DescribeTable(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req describeBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, _, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	desc, err := svc.DescribeTable(r.Context(), tableName)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, desc)
}

type queryBody struct {
	ConnectionRequest
	Query ddb.QueryInput `json:"query"`
}

func (h *Handler) QueryTable(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req queryBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, _, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	page, err := svc.Query(r.Context(), tableName, req.Query)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type scanBody struct {
	ConnectionRequest
	Scan ddb.ScanInput `json:"scan"`
}

func (h *Handler) ScanTable(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req scanBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, _, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	page, err := svc.Scan(r.Context(), tableName, req.Scan)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type seedBody struct {
	ConnectionRequest
}

func (h *Handler) SeedLocal(w http.ResponseWriter, r *http.Request) {
	var req seedBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	if !req.Connection.IsLocalEndpoint() {
		writeError(w, http.StatusForbidden, errors.New("seed is only available for local/emulated DynamoDB endpoints"))
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	if !local {
		writeError(w, http.StatusForbidden, errors.New("seed is only available for local/emulated DynamoDB endpoints"))
		return
	}
	result, err := svc.SeedLocalSample(r.Context())
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type putItemBody struct {
	ConnectionRequest
	Put ddb.PutItemInput `json:"put"`
}

func (h *Handler) PutItem(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req putItemBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	start := time.Now()
	result, err := svc.PutItem(r.Context(), tableName, req.Put)
	if err != nil {
		if mapMutationError(w, err) {
			return
		}
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	safety.LogMutation("PutItem", tableName, req.Connection, local, start)
	writeJSON(w, http.StatusOK, result)
}

type updateItemBody struct {
	ConnectionRequest
	Update ddb.UpdateItemInput `json:"update"`
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req updateItemBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	start := time.Now()
	result, err := svc.UpdateItem(r.Context(), tableName, req.Update)
	if err != nil {
		if mapMutationError(w, err) {
			return
		}
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	safety.LogMutation("UpdateItem", tableName, req.Connection, local, start)
	writeJSON(w, http.StatusOK, result)
}

type deleteItemBody struct {
	ConnectionRequest
	Delete ddb.DeleteItemInput `json:"delete"`
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req deleteItemBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	start := time.Now()
	result, err := svc.DeleteItem(r.Context(), tableName, req.Delete)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	safety.LogMutation("DeleteItem", tableName, req.Connection, local, start)
	writeJSON(w, http.StatusOK, result)
}

type importItemsBody struct {
	ConnectionRequest
	Import ddb.ImportItemsInput `json:"import"`
}

type batchDeleteBody struct {
	ConnectionRequest
	Delete ddb.BatchDeleteItemsInput `json:"delete"`
}

func (h *Handler) BatchDeleteItems(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req batchDeleteBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	start := time.Now()
	result, err := svc.BatchDeleteItems(r.Context(), tableName, req.Delete)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	safety.LogMutationCount("BatchDeleteItems", tableName, req.Connection, local, start, len(req.Delete.Keys))
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ImportItems(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req importItemsBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	start := time.Now()
	result, err := svc.ImportItems(r.Context(), tableName, req.Import)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	safety.LogMutation("ImportItems", tableName, req.Connection, local, start)
	writeJSON(w, http.StatusOK, result)
}

type partiqlBody struct {
	ConnectionRequest
	Statement      string              `json:"statement"`
	Parameters     []map[string]json.RawMessage `json:"parameters,omitempty"`
	Limit          int32               `json:"limit,omitempty"`
	NextToken      string              `json:"nextToken,omitempty"`
	ConsistentRead *bool               `json:"consistentRead,omitempty"`
}

func (h *Handler) ExecutePartiQL(w http.ResponseWriter, r *http.Request) {
	var req partiqlBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	stmt := req.Statement
	if stmt == "" {
		writeError(w, http.StatusBadRequest, errors.New("statement required"))
		return
	}
	isWrite := ddb.PartiQLIsWrite(stmt)
	if safety.ReadOnlyActive(req.Connection, r) && !ddb.PartiQLIsReadOnly(stmt) {
		writeError(w, http.StatusForbidden, safety.ErrReadOnly)
		return
	}
	if isWrite && h.rejectWriteIfReadOnly(w, r, req.Connection) {
		return
	}
	svc, local, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	params := make([]dtypes.AttrJSON, 0, len(req.Parameters))
	for i, p := range req.Parameters {
		if len(p) == 0 {
			writeError(w, http.StatusBadRequest, fmt.Errorf("parameter %d: empty", i))
			return
		}
		params = append(params, dtypes.AttrJSON(p))
	}
	in := ddb.PartiQLInput{
		Statement:      stmt,
		Parameters:     params,
		Limit:          req.Limit,
		NextToken:      req.NextToken,
		ConsistentRead: req.ConsistentRead,
	}
	start := time.Now()
	result, err := svc.ExecutePartiQL(r.Context(), in)
	if err != nil {
		if mapMutationError(w, err) {
			return
		}
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	if isWrite || result.IsWrite {
		safety.LogPartiQLMutation(req.Connection, local, start, "write")
	}
	writeJSON(w, http.StatusOK, result)
}

type exportBody struct {
	ConnectionRequest
	Export ddb.ExportInput `json:"export"`
}

func (h *Handler) ExportTable(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "name")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, errors.New("table name required"))
		return
	}
	var req exportBody
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	svc, _, err := h.Factory.New(r.Context(), req.Connection)
	if err != nil {
		h.writeAWSError(w, req.Connection.Profile, err)
		return
	}
	format := req.Export.Format
	if format == "" {
		format = "csv"
	}
	switch format {
	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	case "dynamodb_json", "plain_json":
		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown format %q", format))
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-export.%s"`, tableName, exportFileExt(format)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	stats, err := svc.StreamTableExport(r.Context(), tableName, req.Export, w)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		slog.Warn("export error", "err", err.Error(), "table", tableName)
		return
	}
	_ = stats
}

func exportFileExt(format string) string {
	switch format {
	case "csv":
		return "csv"
	case "plain_json":
		return "ndjson"
	default:
		return "ndjson"
	}
}

func (h *Handler) rejectWriteIfReadOnly(w http.ResponseWriter, r *http.Request, spec awsinternal.ConnectionSpec) bool {
	if safety.ReadOnlyActive(spec, r) {
		writeError(w, http.StatusForbidden, safety.ErrReadOnly)
		return true
	}
	return false
}

func (h *Handler) writeAWSError(w http.ResponseWriter, profile string, err error) {
	if sso, ok := awsinternal.AsSSOError(err); ok {
		if sso.Profile == "" {
			sso.Profile = profile
		}
		if sso.Remediation == "" && profile != "" {
			sso.Remediation = "aws sso login --profile " + profile
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error":       sso.APIPayload(),
		})
		return
	}
	var ssoTyped *awsinternal.SSOTokenError
	if errors.As(err, &ssoTyped) {
		writeJSON(w, ssoTyped.HTTPStatus(), map[string]any{"error": ssoTyped.APIPayload()})
		return
	}
	slog.Warn("aws error", "err", err.Error())
	writeJSON(w, http.StatusBadGateway, map[string]string{
		"error": err.Error(),
	})
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}