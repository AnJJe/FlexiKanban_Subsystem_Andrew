package http

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequireDeleteAccess_AllowsRegularRequests(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest("DELETE", "http://example.com/projects/123", nil)
	if err := requireDeleteAccess(req); err != nil {
		t.Fatalf("expected regular request to pass delete guard: %v", err)
	}
}

func TestRequireDeleteAccess_RejectsImpersonationWithoutDeleteConsent(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest("DELETE", "http://example.com/projects/123", nil)
	ctx := withRequestImpersonation(req.Context(), requestImpersonation{
		Active:         true,
		ImpersonatedBy: "admin@example.com",
		DeleteAllowed:  false,
	})

	if err := requireDeleteAccess(req.WithContext(ctx)); err == nil {
		t.Fatalf("expected delete guard to reject impersonation without delete consent")
	}
}

func TestRequireDeleteAccess_RejectsExpiredDeleteConsent(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest("DELETE", "http://example.com/projects/123", nil)
	ctx := withRequestImpersonation(req.Context(), requestImpersonation{
		Active:                true,
		ImpersonatedBy:        "admin@example.com",
		DeleteAllowed:         true,
		DeleteAccessExpiresAt: time.Now().UTC().Add(-1 * time.Minute),
	})

	if err := requireDeleteAccess(req.WithContext(ctx)); err == nil {
		t.Fatalf("expected delete guard to reject expired delete consent")
	}
}

func TestRequireDeleteAccess_AllowsActiveDeleteConsent(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest("DELETE", "http://example.com/projects/123", nil)
	ctx := withRequestImpersonation(context.Background(), requestImpersonation{
		Active:                true,
		ImpersonatedBy:        "admin@example.com",
		DeleteAllowed:         true,
		DeleteAccessExpiresAt: time.Now().UTC().Add(10 * time.Minute),
	})

	if err := requireDeleteAccess(req.WithContext(ctx)); err != nil {
		t.Fatalf("expected delete guard to allow active delete consent: %v", err)
	}
}
