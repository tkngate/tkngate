package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tkngate/internal/logging"
)

const testMasterKey = "0123456789abcdef0123456789abcdef"

func TestDashboardPageDoesNotContainMasterKey(t *testing.T) {
	logging.InitLogger()
	t.Setenv("TKNGATE_MASTER_KEY", testMasterKey)
	h := newTelemetryHandler()
	for _, path := range []string{"/", "/index.html", "/some/dashboard/route"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `id="root"`) {
			t.Errorf("%s: dashboard not served (status %d)", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), testMasterKey) {
			t.Errorf("%s: page contains the master key", path)
		}
	}
}

func TestEveryAPIRouteNeedsTheMasterKey(t *testing.T) {
	logging.InitLogger()
	t.Setenv("TKNGATE_MASTER_KEY", testMasterKey)
	h := newTelemetryHandler()
	for _, path := range []string{"overview", "sessions", "audit", "pool", "mesh/stats", "mesh/reputation", "vkeys", "orgs",
		"security", "budget/reset", "cache/clear", "providers", "providers/test", "pool/donate", "config", "waf/rules",
		"fleet/status", "shadow/stream", "billing/export/csv", "billing/forecast"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/"+path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("/api/v1/%s without a key: status %d, want 401", path, rec.Code)
		}
	}
}
