package app

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/memory"
)

func handleAdminContextProjectionRebuild(w http.ResponseWriter, r *http.Request, service ContextProjectionAdminService) {
	if service == nil {
		http.Error(w, "context projection admin service is not configured", http.StatusServiceUnavailable)
		return
	}
	var request contextProjectionRebuildRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	scope, ok := auth.ScopeFromContext(r.Context())
	if !ok {
		http.Error(w, "scope context is missing", http.StatusInternalServerError)
		return
	}
	projection, err := service.RebuildContextProjection(r.Context(), memory.ContextProjectionRebuildRequest{
		Scope: scope, Kind: request.Kind, Limit: request.Limit,
		SchemaVersion:   strings.TrimSpace(request.SchemaVersion),
		Policy:          memory.DefaultContextProjectionPolicy(strings.TrimSpace(request.PolicyVersion)),
		RendererVersion: strings.TrimSpace(request.RendererVersion),
	})
	if err != nil {
		writeAdminContextProjectionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, projection)
}

// writeAdminContextProjectionError classifies rebuild failures. The body is a
// fixed category so storage errors, SQL, DSNs, and driver text never reach the
// caller.
func writeAdminContextProjectionError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	category := "internal"
	switch {
	case errors.Is(err, memory.ErrContextProjectionInvalidRequest):
		status, category = http.StatusBadRequest, "invalid_request"
	case errors.Is(err, memory.ErrNotFound):
		status, category = http.StatusNotFound, "not_found"
	case errors.Is(err, memory.ErrContextProjectionUnavailable), errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		status, category = http.StatusServiceUnavailable, "dependency_unavailable"
	}
	writeJSON(w, status, map[string]string{"error": category})
}
