package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/FelixSeptem/stele/internal/memory"
)

type WhoAmIResponse struct {
	PrincipalID          string             `json:"principal_id"`
	Role                 string             `json:"role"`
	AccessMode           string             `json:"access_mode"`
	ActiveScopeAvailable bool               `json:"active_scope_available"`
	Writable             bool               `json:"writable"`
	ScopeDigest          string             `json:"scope_digest,omitempty"`
	Disclosure           *DisclosureSummary `json:"disclosure,omitempty"`
	Credential           string             `json:"-"`
	Scope                memory.Scope       `json:"-"`
}

// DisclosureSummary publishes only the current grant's profile ceiling. It is
// returned for a resolved scope so an agent can select reference-only or
// authorized bounded content without a separate Provider bootstrap call.
type DisclosureSummary struct {
	PolicyVersion   string   `json:"policy_version"`
	AllowedProfiles []string `json:"allowed_profiles"`
	DefaultProfile  string   `json:"default_profile"`
}

func BuildWhoAmI(dispatch DispatchContext, activeScopeAvailable bool) WhoAmIResponse {
	return WhoAmIResponse{
		PrincipalID:          dispatch.PrincipalID,
		Role:                 dispatch.Role,
		AccessMode:           dispatch.AccessMode,
		ActiveScopeAvailable: activeScopeAvailable,
		Writable:             dispatch.Writable,
		ScopeDigest:          scopeDigest(dispatch.Scope),
	}
}

func scopeDigest(scope memory.Scope) string {
	if scope.Tenant == "" && scope.Project == "" && scope.Namespace == "" {
		return ""
	}
	value := fmt.Sprintf("%s\x00%s\x00%s", scope.Tenant, scope.Project, scope.Namespace)
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:24]
}
