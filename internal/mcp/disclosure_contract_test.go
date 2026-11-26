package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/memory"
	protocolmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPublicMCPReadsDenyUndisclosedScopeBeforeLookup(t *testing.T) {
	ctx := context.Background()
	principal := auth.Principal{ID: "public-reader", Role: auth.PrincipalRolePublic, Status: auth.PrincipalStatusActive}
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	key := principal.ID + "/tenant/project/namespace"
	searcher := &contractSearcher{}
	adapter := NewAdapter(AdapterOptions{
		Enabled: true,
		Authorizer: scopeAuthorizerStub{
			grants:   map[string]bool{key: true},
			readOnly: map[string]bool{key: true},
		},
		Searcher: searcher,
		Limits:   Limits{MaxQueryBytes: 128, MaxPayloadBytes: 4096, MaxResults: 10, MaxIDs: 10},
	})
	session := connectMCPContractSession(t, adapter, principal, "")
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{ToolSearch, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "private-query-marker"}},
		{ToolContext, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "private-query-marker"}},
		{ToolBrowse, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(ctx, &protocolmcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if !result.IsError || !strings.Contains(string(data), "disclosure_denied") || strings.Contains(string(data), "marker") {
				t.Fatalf("public read reached scope/dependency lookup or leaked input: %s", data)
			}
		})
	}
	if searcher.got.Query != "" {
		t.Fatalf("search executed before disclosure authorization: %+v", searcher.got)
	}
}

func TestPublicMCPWritesStayAdministratorOnly(t *testing.T) {
	ctx := context.Background()
	principal := auth.Principal{ID: "public-writer", Role: auth.PrincipalRolePublic, Status: auth.PrincipalStatusActive}
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	key := principal.ID + "/tenant/project/namespace"
	adapter := NewAdapter(AdapterOptions{
		Enabled:    true,
		Authorizer: scopeAuthorizerStub{grants: map[string]bool{key: true}},
		Limits:     Limits{MaxQueryBytes: 128, MaxPayloadBytes: 4096, MaxResults: 10, MaxIDs: 10},
	})
	session := connectMCPContractSession(t, adapter, principal, "")
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{ToolRemember, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "content": "private-content-marker", "reason": "fixture", "idempotency_key": "key"}},
		{ToolForget, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "memory_id": "private-memory-marker", "reason": "fixture", "idempotency_key": "key"}},
		{ToolForgetPreview, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "private-query-marker"}},
		{ToolForgetApply, map[string]any{"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "preview_id": "private-preview-marker", "memory_ids": []string{"private-memory-marker"}, "reason": "fixture", "idempotency_key": "key"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(ctx, &protocolmcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if !result.IsError || !strings.Contains(string(data), "lifecycle_forbidden") || strings.Contains(string(data), "marker") {
				t.Fatalf("public write was not denied with a bounded error: %s", data)
			}
		})
	}
}

func TestPublicWhoAmIReportsScopeDigestAndDisclosureCeiling(t *testing.T) {
	ctx := context.Background()
	principal := auth.Principal{ID: "public-reader", Role: auth.PrincipalRolePublic, Status: auth.PrincipalStatusActive}
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	key := principal.ID + "/tenant/project/namespace"
	adapter := NewAdapter(AdapterOptions{
		Enabled: true,
		Authorizer: scopeAuthorizerStub{
			grants:   map[string]bool{key: true},
			readOnly: map[string]bool{key: true},
			disclosure: map[string]auth.DisclosureEntitlements{key: {
				AllowedProfiles: []string{auth.DisclosureProfileReference}, DefaultProfile: auth.DisclosureProfileReference,
			}},
		},
		Limits: Limits{MaxQueryBytes: 128, MaxPayloadBytes: 4096, MaxResults: 10, MaxIDs: 10},
	})
	session := connectMCPContractSession(t, adapter, principal, "")
	result, err := session.CallTool(ctx, &protocolmcp.CallToolParams{Name: ToolWhoAmI, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace,
	}})
	if err != nil || result.IsError {
		t.Fatalf("who_am_i result=%+v error=%v", result, err)
	}
	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	response := string(encoded)
	for _, required := range []string{"public-reader", `"role":"public"`, `"active_scope_available":true`, `"writable":false`, `"scope_digest"`, `"default_profile":"memory-reference-v1"`} {
		if !strings.Contains(response, required) {
			t.Errorf("who_am_i omitted %q: %s", required, response)
		}
	}
	for _, forbidden := range []string{"tenant", "project", "namespace"} {
		if strings.Contains(response, `"`+forbidden+`"`) {
			t.Errorf("who_am_i leaked raw scope field %q: %s", forbidden, response)
		}
	}
}
