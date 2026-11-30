package accountservice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func TestInactiveTokenMetricsDespiteHTTP200(t *testing.T) {
	s, _ := testService(t)
	m := observability.New("auth", s.Store.SQL.DB)
	s.Config.Metrics = m
	h := m.HTTP(s, observability.AuthRoute)
	r := httptest.NewRequest("POST", "/internal/introspect", strings.NewReader(`{"token":"never-issued-secret"}`))
	c := s.Config.Consumers[0]
	r.SetBasicAuth(c.ID, c.Secret)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var introspect struct {
		Active bool `json:"active"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &introspect); err != nil || introspect.Active {
		t.Fatalf("introspect = %+v err=%v", introspect, err)
	}
	scrape := httptest.NewRecorder()
	promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{}).ServeHTTP(scrape, httptest.NewRequest("GET", "/metrics", nil))
	body := scrape.Body.String()
	for _, want := range []string{`ad_astra_auth_attempts_total{mechanism="introspection",result="rejected",service="auth"} 1`, `route="/internal/introspect"`, `status="200"`, `go_sql_open_connections`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(body, "never-issued-secret") || strings.Contains(body, c.Secret) {
		t.Fatal("metrics leaked credentials")
	}
	// Metrics must not become a public account-service route.
	public := httptest.NewRecorder()
	s.ServeHTTP(public, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if public.Code != 404 {
		t.Fatal("public metrics endpoint")
	}
}
