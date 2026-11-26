package app

import (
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
