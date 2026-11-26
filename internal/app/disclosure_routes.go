package app

import (
	"errors"
	"net/http"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/config"
	"github.com/FelixSeptem/stele/internal/memory"
)

// All registered public data routes are denied unless listed here. This keeps
// future native/Provider additions closed until they implement PC2 projections.
// mcpActive is false when the adapter was refused registration because its path
// would shadow a native route, so that path is not exempted from disclosure.
func disclosureRouteGate(next http.Handler, mcp config.MCPConfig, mcpActive bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PrincipalFromContext(r.Context())
		if ok && p.Role != auth.PrincipalRoleAdmin {
			allowed := mcpActive && r.URL.Path == mcp.Path
			allowed = allowed || (r.Method == "POST" && (r.URL.Path == "/v1/provider/runtime" || r.URL.Path == "/v1/provider/context" || r.URL.Path == "/v1/provider/retrieve" || r.URL.Path == "/v1/provider/turns" || r.URL.Path == "/v1/provider/events" || r.URL.Path == "/v1/provider/intents" || r.URL.Path == "/v1/provider/corrections" || r.URL.Path == "/v1/events"))
			allowed = allowed || (r.Method == "POST" && (r.URL.Path == "/v1/provider/references" || r.URL.Path == "/v1/provider/references/status" || r.URL.Path == "/v1/provider/references/lookup"))
			allowed = allowed || (r.Method == "POST" && (r.URL.Path == "/v1/provider/projections" || r.URL.Path == "/v1/provider/projections/history"))
			allowed = allowed || (r.Method == "GET" && (r.URL.Path == "/v1/provider/status" || r.URL.Path == "/v1/provider/capabilities" || r.URL.Path == "/v1/reasoning/capabilities"))
			if !allowed {
				writeProviderError(w, 403, "scope", "disclosure_denied", "disclosure denied", false)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func currentDisclosure(w http.ResponseWriter, r *http.Request, authorizer auth.PrincipalAuthorizer, principalID string, scope memory.Scope) (auth.DisclosureEntitlements, bool) {
	a, ok := authorizer.(auth.ScopeDisclosureAuthorizer)
	if !ok {
		writeProviderError(w, 503, "dependency", "disclosure_unavailable", "disclosure authority unavailable", true)
		return auth.DisclosureEntitlements{}, false
	}
	e, err := a.AuthorizeScopeDisclosure(r.Context(), principalID, scope)
	if err != nil || e.Validate() != nil {
		if errors.Is(err, auth.ErrDisclosureDenied) || err == nil {
			writeProviderError(w, 403, "scope", "disclosure_denied", "disclosure denied", false)
		} else {
			writeProviderError(w, 503, "dependency", "disclosure_unavailable", "disclosure authority unavailable", true)
		}
		return auth.DisclosureEntitlements{}, false
	}
	return e, true
}
