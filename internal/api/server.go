package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/codenamecreate/dyno_data/embed"
)

// ServerVersion is injected at link time; default for dev builds.
var ServerVersion = "dev"

// NewRouter builds the HTTP mux with API routes, CORS, and SPA fallback.
func NewRouter() http.Handler {
	staticFS := embed.StaticFS()
	h := NewHandler()
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	if ba := BasicAuthFromEnv(); ba != nil {
		r.Use(ba)
	}
	r.Use(corsMiddleware)

	r.Get("/api/health", h.Health)
	r.Get("/api/defaults", h.Defaults)
	r.Get("/api/profiles", h.Profiles)
	r.Post("/api/sso/start", h.SSOStart)
	r.Post("/api/sso/poll", h.SSOPoll)
	r.Post("/api/sso/accounts", h.SSOAccounts)
	r.Post("/api/sso/roles", h.SSORoles)
	r.Post("/api/sso/role-credentials", h.SSORoleCredentials)
	r.Post("/api/connection/test", h.TestConnection)
	r.Post("/api/tables", h.ListTables)
	r.Post("/api/tables/{name}/describe", h.DescribeTable)
	r.Post("/api/tables/{name}/query", h.QueryTable)
	r.Post("/api/tables/{name}/scan", h.ScanTable)
	r.Post("/api/tables/{name}/items/put", h.PutItem)
	r.Post("/api/tables/{name}/items/update", h.UpdateItem)
	r.Post("/api/tables/{name}/items/delete", h.DeleteItem)
	r.Post("/api/tables/{name}/items/import", h.ImportItems)
	r.Post("/api/tables/{name}/items/batch-delete", h.BatchDeleteItems)
	r.Post("/api/tables/{name}/export", h.ExportTable)
	r.Post("/api/partiql", h.ExecutePartiQL)
	r.Post("/api/local/seed", h.SeedLocal)

	spa := embed.SPAHandler{Root: staticFS}
	r.NotFound(spa.ServeHTTP)
	r.MethodNotAllowed(spa.ServeHTTP)

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Dyno-Read-Only")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}