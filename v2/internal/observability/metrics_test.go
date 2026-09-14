package observability

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func metricValue(t *testing.T, r *prometheus.Registry, name string, labels map[string]string) float64 {
	t.Helper()
	families, err := r.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() != name {
			continue
		}
		for _, m := range f.Metric {
			ok := true
			for k, v := range labels {
				found := false
				for _, p := range m.Label {
					if p.GetName() == k && p.GetValue() == v {
						found = true
					}
				}
				ok = ok && found
			}
			if ok {
				if m.Gauge != nil {
					return m.Gauge.GetValue()
				}
				return m.Counter.GetValue()
			}
		}
	}
	t.Fatalf("missing %s %v", name, labels)
	return 0
}
func TestHTTPMetricsBoundedAndPreserveResponse(t *testing.T) {
	m := New("test", nil)
	h := m.HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := w.(http.Flusher); !ok {
			t.Error("lost Flusher")
		}
		if got := metricValue(t, m.Registry, "ad_astra_http_requests_in_flight", map[string]string{"surface": "api"}); got != 1 {
			t.Errorf("in flight %v", got)
		}
		w.Header().Set("X-Test", "preserved")
		w.WriteHeader(403)
		io.WriteString(w, "denied")
	}), GameRoute)
	for i := 0; i < 100; i++ {
		path := "/D1/Platform/Destiny/2/Account/" + strconv.Itoa(i) + "/Character/secret-character/Inventory/?token=secret-token"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 403 || w.Body.String() != "denied" || w.Header().Get("X-Test") != "preserved" {
			t.Fatal(w)
		}
	}
	if got := metricValue(t, m.Registry, "ad_astra_http_requests_total", map[string]string{"route": "/2/Account/*/Character/*/Inventory", "status": "403"}); got != 100 {
		t.Fatal(got)
	}
	if got := metricValue(t, m.Registry, "ad_astra_http_requests_in_flight", map[string]string{"surface": "api"}); got != 0 {
		t.Fatal(got)
	}
	scrape := httptest.NewRecorder()
	promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{}).ServeHTTP(scrape, httptest.NewRequest("GET", "/metrics", nil))
	if scrape.Code != 200 || strings.Contains(scrape.Body.String(), "secret-") {
		t.Fatal("bad scrape or secret leaked")
	}
	if !strings.Contains(scrape.Body.String(), "go_memstats_heap_alloc_bytes") || !strings.Contains(scrape.Body.String(), "process_cpu_seconds_total") {
		t.Fatal("missing runtime/process collectors")
	}
}
func TestHTTPPanicAndUnknownRoutes(t *testing.T) {
	m := New("test", nil)
	h := m.HTTP(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("test") }), AuthRoute)
	func() {
		defer func() {
			if recover() == nil {
				t.Error("panic swallowed")
			}
		}()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/attacker-path", nil))
	}()
	if metricValue(t, m.Registry, "ad_astra_http_requests_total", map[string]string{"route": "unmatched", "status": "500"}) != 1 {
		t.Fatal("panic not counted")
	}
	if metricValue(t, m.Registry, "ad_astra_http_requests_in_flight", map[string]string{"surface": "auth"}) != 0 {
		t.Fatal("in flight leak")
	}
	for i := 0; i < 100; i++ {
		r := httptest.NewRequest("GET", "/oauth/arbitrary"+strconv.Itoa(i), nil)
		_, route := AuthRoute(r)
		if route != "unmatched" {
			t.Fatal(route)
		}
	}
	a, r := GameRoute(httptest.NewRequest("GET", "/Platform/Destiny/2/Account/999/Inventory", nil))
	if a != "api" || r != "unmatched" {
		t.Fatal(a, r)
	}
}
func TestConnectionsAndUpstream(t *testing.T) {
	m := New("test", nil)
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	conn := m.Conn(a, "bap_main")
	done := m.Connection("bap_main")
	sent := make(chan struct{})
	go func() { b.Write([]byte("wire")); close(sent) }()
	data := make([]byte, 4)
	if _, e := io.ReadFull(conn, data); e != nil {
		t.Fatal(e)
	}
	<-sent
	done("peer_closed")
	if metricValue(t, m.Registry, "ad_astra_transport_bytes_total", map[string]string{"transport": "bap_main", "direction": "in"}) != 4 {
		t.Fatal("bytes")
	}
	if metricValue(t, m.Registry, "ad_astra_connections_active", map[string]string{"transport": "bap_main"}) != 0 {
		t.Fatal("connection leak")
	}
	state := m.HTTPConnState("http")
	state(a, http.StateNew)
	state(a, http.StateActive)
	state(a, http.StateIdle)
	state(a, http.StateClosed)
	state(a, http.StateClosed)
	if metricValue(t, m.Registry, "ad_astra_connections_active", map[string]string{"transport": "http"}) != 0 {
		t.Fatal("HTTP connection leak")
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer upstream.Close()
	client := m.Client(upstream.Client(), "accounts")
	res, e := client.Get(upstream.URL)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if metricValue(t, m.Registry, "ad_astra_upstream_requests_total", map[string]string{"upstream": "accounts", "status": "503"}) != 1 {
		t.Fatal("upstream status")
	}
	upstream.Close()
	if _, e = client.Get(upstream.URL); e == nil {
		t.Fatal("expected transport failure")
	}
	if metricValue(t, m.Registry, "ad_astra_upstream_requests_total", map[string]string{"status": "error"}) != 1 {
		t.Fatal("upstream failure")
	}
}
func TestMetricsListenerBinding(t *testing.T) {
	m := New("test", nil)
	ch, stop, e := m.Listen("")
	if e != nil || ch != nil {
		t.Fatal(e)
	}
	stop()
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	if _, _, e = m.Listen(ln.Addr().String()); e == nil {
		t.Fatal("bind failure must fail startup")
	}
}
