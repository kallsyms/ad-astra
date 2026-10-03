package observability_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/signon"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
)

func TestGameMetricRouteFollowsEscapedServingPathAndFallback(t *testing.T) {
	handler := d1http.New(d1http.Config{SignOn: signon.Options{ContentVersion: "test-version"}})
	for _, tc := range []struct {
		path, route, body string
		status            int
	}{
		{"/s%69gnon", "unmatched", `"status":"ok"`, 200},
		{"/retail/arbitrary", "unmatched", `"status":"ok"`, 200},
		{"/retail/content", "version", `"version":"test-version"`, 200},
		{"/upload-motd", "upload", "", 204},
	} {
		r := httptest.NewRequest("GET", tc.path, nil)
		r.Host = "example.test"
		_, route := observability.GameRoute(r)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if route != tc.route || w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatalf("%s: label=%s status=%d body=%s", tc.path, route, w.Code, w.Body.String())
		}
	}
}
