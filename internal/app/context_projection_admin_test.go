package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/memory"
)

type failingContextProjectionAdminService struct {
	err error
}

func (s failingContextProjectionAdminService) RebuildContextProjection(context.Context, memory.ContextProjectionRebuildRequest) (memory.ContextProjection, error) {
	return memory.ContextProjection{}, s.err
}

func TestContextProjectionRebuildErrorsAreBoundedAndClassified(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		status   int
		category string
	}{
		{
			name:     "validation",
			err:      fmt.Errorf("%w: limit must be greater than zero", memory.ErrContextProjectionInvalidRequest),
			status:   http.StatusBadRequest,
			category: "invalid_request",
		},
		{
			name:     "missing",
			err:      memory.ErrNotFound,
			status:   http.StatusNotFound,
			category: "not_found",
		},
		{
			name:     "dependency",
			err:      fmt.Errorf("%w: list projection source candidates", memory.ErrContextProjectionUnavailable),
			status:   http.StatusServiceUnavailable,
			category: "dependency_unavailable",
		},
		{
			name:     "cancelled",
			err:      context.DeadlineExceeded,
			status:   http.StatusServiceUnavailable,
			category: "dependency_unavailable",
		},
		{
			name:     "internal",
			err:      errors.New(`pq: password authentication failed for user "operator"`),
			status:   http.StatusInternalServerError,
			category: "internal",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewHTTPHandler(HTTPDependencies{
				AdminAPIKeys:           auth.StaticAPIKeys{"admin-key": {}},
				ContextProjectionAdmin: failingContextProjectionAdminService{err: tc.err},
			})
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/context-projections:rebuild", strings.NewReader(`{"kind":"always_visible","limit":12,"schema_version":"schema-v1","policy_version":"policy-v1","renderer_version":"renderer-v1"}`))
			setAdminActionHeaders(req)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.status, rec.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
			}
			if body["error"] != tc.category {
				t.Fatalf("error category = %q, want %q", body["error"], tc.category)
			}
			response := rec.Body.String()
			for _, forbidden := range []string{"pq:", "password", "operator", "SELECT", "postgres://"} {
				if strings.Contains(response, forbidden) {
					t.Fatalf("error body leaked %q: %s", forbidden, response)
				}
			}
		})
	}
}
