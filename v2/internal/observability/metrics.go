// Package observability provides per-service registries. It never uses the
// global Prometheus registry or labels containing client identities or secrets.
package observability

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/felixge/httpsnoop"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	events           *prometheus.CounterVec
	upstream         *prometheus.CounterVec
	upstreamDuration *prometheus.HistogramVec
	Registry         *prometheus.Registry
	requests         *prometheus.CounterVec
	duration         *prometheus.HistogramVec
	responseBytes    *prometheus.CounterVec
	inFlight         *prometheus.GaugeVec
	auth             *prometheus.CounterVec
	connections      *prometheus.CounterVec
	open             *prometheus.GaugeVec
	lifetime         *prometheus.HistogramVec
	disconnects      *prometheus.CounterVec
	traffic          *prometheus.CounterVec
	packets          *prometheus.CounterVec
	errors           *prometheus.CounterVec
}

func New(service string, db *sql.DB) *Metrics {
	m := &Metrics{Registry: prometheus.NewRegistry()}
	r := prometheus.WrapRegistererWith(prometheus.Labels{"service": service}, m.Registry)
	m.events = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_world_events_total", Help: "World lifecycle changes and committed mission completions."}, []string{"activity", "event"})
	m.upstream = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_upstream_requests_total", Help: "Outgoing HTTP requests by configured dependency and status; error denotes transport failure."}, []string{"upstream", "status"})
	m.upstreamDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "ad_astra_upstream_request_duration_seconds", Help: "Outgoing HTTP time to response headers.", Buckets: prometheus.DefBuckets}, []string{"upstream"})
	m.requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_http_requests_total", Help: "Completed HTTP requests by bounded route, method and status."}, []string{"surface", "route", "method", "status"})
	m.duration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "ad_astra_http_request_duration_seconds", Help: "HTTP handler latency, including response writing.", Buckets: prometheus.DefBuckets}, []string{"surface", "route", "method"})
	m.responseBytes = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_http_response_bytes_total", Help: "HTTP response body bytes written."}, []string{"surface"})
	m.inFlight = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "ad_astra_http_requests_in_flight", Help: "Currently executing HTTP handlers."}, []string{"surface"})
	m.auth = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_auth_attempts_total", Help: "Authentication or token validation results; bypasses are separate."}, []string{"mechanism", "result"})
	m.connections = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_connections_total", Help: "Accepted transport connections, including unauthenticated attempts."}, []string{"transport"})
	m.open = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "ad_astra_connections_active", Help: "Open transport connections, including handshakes."}, []string{"transport"})
	m.lifetime = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "ad_astra_connection_duration_seconds", Help: "Lifetime of closed connections.", Buckets: []float64{1, 5, 15, 30, 60, 300, 900, 3600, 14400}}, []string{"transport"})
	m.disconnects = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_disconnects_total", Help: "Closed connections by bounded termination reason."}, []string{"transport", "reason"})
	m.traffic = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_transport_bytes_total", Help: "Transport bytes read or written; BAP includes framing."}, []string{"transport", "direction"})
	m.packets = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_protocol_messages_total", Help: "BAP decoded messages or received UDP datagrams."}, []string{"transport", "direction"})
	m.errors = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ad_astra_protocol_errors_total", Help: "Protocol read, decode, handle or write failures."}, []string{"transport", "operation"})
	r.MustRegister(m.events, m.upstream, m.upstreamDuration, m.requests, m.duration, m.responseBytes, m.inFlight, m.auth, m.connections, m.open, m.lifetime, m.disconnects, m.traffic, m.packets, m.errors, collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), collectors.NewBuildInfoCollector())
	if db != nil {
		r.MustRegister(collectors.NewDBStatsCollector(db, "primary"))
	}
	for _, transport := range []string{"bap_main", "bap_activity", "http", "https", "auth_http"} {
		m.open.WithLabelValues(transport).Set(0)
		m.connections.WithLabelValues(transport).Add(0)
	}
	return m
}

func (m *Metrics) Auth(mechanism, result string) {
	if m != nil {
		m.auth.WithLabelValues(mechanism, result).Inc()
	}
}
func (m *Metrics) Error(transport, operation string) {
	if m != nil {
		m.errors.WithLabelValues(transport, operation).Inc()
	}
}
func (m *Metrics) Message(transport, direction string) {
	if m != nil {
		m.packets.WithLabelValues(transport, direction).Inc()
	}
}
func (m *Metrics) Bytes(transport, direction string, n int) {
	if m != nil {
		m.traffic.WithLabelValues(transport, direction).Add(float64(n))
	}
}
func (m *Metrics) Connection(transport string) func(string) {
	if m == nil {
		return func(string) {}
	}
	start := time.Now()
	m.connections.WithLabelValues(transport).Inc()
	m.open.WithLabelValues(transport).Inc()
	return func(reason string) {
		m.open.WithLabelValues(transport).Dec()
		m.lifetime.WithLabelValues(transport).Observe(time.Since(start).Seconds())
		m.disconnects.WithLabelValues(transport, reason).Inc()
	}
}

type meteredConn struct {
	net.Conn
	m         *Metrics
	transport string
}

func (c *meteredConn) Read(p []byte) (int, error) {
	n, e := c.Conn.Read(p)
	c.m.Bytes(c.transport, "in", n)
	return n, e
}
func (c *meteredConn) Write(p []byte) (int, error) {
	n, e := c.Conn.Write(p)
	c.m.Bytes(c.transport, "out", n)
	return n, e
}
func (m *Metrics) Conn(c net.Conn, transport string) net.Conn {
	if m == nil {
		return c
	}
	return &meteredConn{c, m, transport}
}

func (m *Metrics) HTTP(next http.Handler, classify func(*http.Request) (string, string)) http.Handler {
	if m == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		surface, route := classify(r)
		method := r.Method
		switch method {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		default:
			method = "other"
		}
		m.inFlight.WithLabelValues(surface).Inc()
		start := time.Now()
		status := 500
		var written int64
		defer func() {
			m.inFlight.WithLabelValues(surface).Dec()
			m.requests.WithLabelValues(surface, route, method, strconv.Itoa(status)).Inc()
			m.duration.WithLabelValues(surface, route, method).Observe(time.Since(start).Seconds())
			m.responseBytes.WithLabelValues(surface).Add(float64(written))
		}()
		// httpsnoop preserves optional interfaces (Flush, Hijack, ReaderFrom, etc.).
		stats := httpsnoop.CaptureMetrics(next, w, r)
		status, written = stats.Code, stats.Written
	})
}

// Listen binds synchronously so address conflicts fail startup. Metrics are
// intentionally served on a separate operator listener, never on the public API.
// Empty address disables exposition. Call stop before closing the database.
func (m *Metrics) Listen(address string) (failed <-chan error, stop func(), err error) {
	if address == "" {
		return nil, func() {}, nil
	}
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, nil, err
	}
	slog.Info("metrics listening", "addr", ln.Addr().String())
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{Timeout: 10 * time.Second, MaxRequestsInFlight: 2}))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	result := make(chan error, 1)
	go func() {
		if e := srv.Serve(ln); e != nil && !errors.Is(e, http.ErrServerClosed) {
			result <- e
		}
	}()
	return result, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if srv.Shutdown(ctx) != nil {
			srv.Close()
		}
	}, nil
}

func (m *Metrics) WorldEvent(activity, event string) {
	if m != nil {
		m.events.WithLabelValues(activity, event).Inc()
	}
}

// HTTPConnState tracks keep-alive connections separately from active requests.
func (m *Metrics) HTTPConnState(transport string) func(net.Conn, http.ConnState) {
	var mu sync.Mutex
	open := map[net.Conn]func(string){}
	return func(c net.Conn, state http.ConnState) {
		mu.Lock()
		defer mu.Unlock()
		switch state {
		case http.StateNew:
			if open[c] == nil {
				open[c] = m.Connection(transport)
			}
		case http.StateClosed, http.StateHijacked:
			if done := open[c]; done != nil {
				reason := "closed"
				if state == http.StateHijacked {
					reason = "hijacked"
				}
				done(reason)
				delete(open, c)
			}
		}
	}
}

type roundTripper struct {
	m        *Metrics
	upstream string
	next     http.RoundTripper
}

func (t roundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.next.RoundTrip(r)
	status := "error"
	if err == nil && resp != nil {
		status = strconv.Itoa(resp.StatusCode)
	}
	t.m.upstream.WithLabelValues(t.upstream, status).Inc()
	t.m.upstreamDuration.WithLabelValues(t.upstream).Observe(time.Since(start).Seconds())
	return resp, err
}

// Client clones the configuration, preserving TLS, timeout and redirect policy.
func (m *Metrics) Client(client *http.Client, upstream string) *http.Client {
	if m == nil {
		return client
	}
	copy := *client
	next := copy.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	copy.Transport = roundTripper{m, upstream, next}
	return &copy
}
