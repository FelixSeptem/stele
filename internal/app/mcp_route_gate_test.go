package app

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/config"
)

func TestDisclosureRouteGateAdmitsConfiguredMCPPathForPublic(t *testing.T) {
	principal := auth.Principal{ID: "principal-mcp", Role: auth.PrincipalRolePublic, Status: auth.PrincipalStatusActive}
	admitted := false
	h := NewHTTPHandler(HTTPDependencies{
		PrincipalAuthorizer: providerLifecycleAuthorizer{principals: map[string]auth.Principal{"mcp-key": principal}},
		MCP:                 config.MCPConfig{Enabled: true, Path: "/v1/mcp"},
		MCPAdapter: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			admitted = true
			w.WriteHeader(http.StatusNoContent)
		}),
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/mcp", strings.NewReader(`{}`))
	r.Header.Set(auth.HeaderAPIKey, "mcp-key")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || !admitted {
		t.Fatalf("configured MCP path was not admitted for a public principal: %d %s", w.Code, w.Body.String())
	}
}

func TestMCPPathConflictWithNativeRouteIsRefused(t *testing.T) {
	admitted := false
	handler := NewHTTPHandler(HTTPDependencies{
		Logger: log.New(io.Discard, "", 0),
		MCP:    config.MCPConfig{Enabled: true, Path: "/v1/memories"},
		MCPAdapter: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			admitted = true
			w.WriteHeader(http.StatusNoContent)
		}),
		APIKeys: auth.StaticAPIKeys{"public-key": {}},
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/memories", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if admitted {
		t.Fatal("MCP adapter shadowed a native route")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want native route response 401", rec.Code)
	}
}

func TestMCPPathConflictWithHealthRouteIsRefused(t *testing.T) {
	admitted := false
	handler := NewHTTPHandler(HTTPDependencies{
		Logger: log.New(io.Discard, "", 0),
		MCP:    config.MCPConfig{Enabled: true, Path: "/health"},
		MCPAdapter: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			admitted = true
			w.WriteHeader(http.StatusNoContent)
		}),
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if admitted {
		t.Fatal("MCP adapter shadowed the health route")
	}
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("health response = %d %s, want native handler", rec.Code, rec.Body.String())
	}
}

func TestMCPPathConflictProbeDetectsMethodRoutes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/mcp", http.NotFound)
	if !mcpPathConflicts(mux, "/v1/mcp") {
		t.Fatal("POST-only route was not detected as a conflict")
	}
	mux = http.NewServeMux()
	mux.HandleFunc("GET /v1/mcp/status", http.NotFound)
	if mcpPathConflicts(mux, "/v1/mcp") {
		t.Fatal("sibling path was reported as a conflict")
	}
}
