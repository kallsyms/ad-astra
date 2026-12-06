package http

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	nethttp "net/http"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

type Config struct {
	ShadNet        *shadnet.Client
	OrbisManifest  *manifest.OrbisCatalog
	Metrics        *observability.Metrics
	IssueLogin     func(context.Context, string, string, string, time.Time) ([]byte, error)
	LoginTokenKeys func(context.Context, []byte) (bapwire.TokenKeys, error)
	SignOn         signon.Options
}

type Server struct {
	cfg Config
}

func New(cfg Config) *Server {
	if cfg.SignOn.RefreshSeconds == 0 {
		cfg.SignOn.RefreshSeconds = signon.DefaultRefreshSeconds
	}
	return &Server{cfg: cfg}
}

func (s *Server) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) {
	start := time.Now()
	body, truncated, err := httpcommon.ReadBody(r)
	if err != nil {
		nethttp.Error(w, "failed to read request body", nethttp.StatusBadRequest)
		return
	}
	if truncated {
		nethttp.Error(w, "request too large", nethttp.StatusRequestEntityTooLarge)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	host := httpcommon.NormalizeHost(r.Host)
	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}

	attrs := []any{
		"method", r.Method,
		"host", host,
		"path", path,

		"content_type", r.Header.Get("Content-Type"),
		"user_agent", r.UserAgent(),
		"body_len", len(body),
	}
	slog.Info("request", attrs...)
	rec := &httpcommon.StatusRecorder{ResponseWriter: w, Status: nethttp.StatusOK}
	switch {
	case path == shadnet.TokenPath:
		if s.cfg.ShadNet == nil {
			nethttp.NotFound(rec, r)
		} else {
			s.orbisToken(rec, r)
		}
	case path == orbisManifestPath:
		s.orbisManifest(rec, r)
	case httpcommon.IsContentManifestRequest(path), httpcommon.IsDemonwareAuthRequest(host, path):
		nethttp.NotFound(rec, r)
	case httpcommon.IsSignOnRequest(host, path):
		s.handleSignOn(rec, r, body)
	default:
		httpcommon.Fallback(rec, r, s.cfg.SignOn.ContentVersion)
	}

	slog.Info("response",
		"method", r.Method,
		"host", host,
		"path", path,
		"status", rec.Status,
		"duration_ms", time.Since(start).Milliseconds(),
	)
}

func (s *Server) handleSignOn(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	if r.URL.Query().Get("platform") != "orbis" || r.URL.Query().Get("build") != orbisBuild ||
		s.cfg.ShadNet == nil || s.cfg.OrbisManifest == nil {
		nethttp.Error(w, "unsupported Orbis client", nethttp.StatusForbidden)
		return
	}
	if r.TLS == nil {
		nethttp.Error(w, "TLS required", nethttp.StatusForbidden)
		return
	}
	if r.Method != nethttp.MethodPost {
		w.Header().Set("Allow", nethttp.MethodPost)
		nethttp.Error(w, "POST required", nethttp.StatusMethodNotAllowed)
		return
	}
	fields, err := wire.Parse(body)
	if err != nil {
		nethttp.Error(w, "invalid signon", nethttp.StatusBadRequest)
		return
	}
	var ticket []byte
	for _, f := range fields {
		if f.Number == 2 {
			if len(ticket) != 0 || f.Type != wire.TypeBytes || len(f.Bytes) == 0 {
				nethttp.Error(w, "invalid platform ticket", nethttp.StatusBadRequest)
				return
			}
			ticket = f.Bytes
		}
	}

	opts := s.cfg.SignOn
	// Each HTTP request issues a fresh lease. Normalize once before persistence so
	// the stored expiry equals the whole-second value serialized to the client.
	opts.ServerTime = time.Now()
	opts.SessionExpires = time.Time{}
	opts = signon.NormalizeOptions(opts)
	// The socket peer is the observed address. Forwarded headers are not a
	// trusted source of identity in this server's direct-listener contract.
	opts.ObservedClientIP = nil
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		opts.ObservedClientIP = net.ParseIP(host)
	}
	credential, ok := s.orbisLogin(w, r, ticket, opts.SessionExpires)
	if !ok {
		return
	}
	opts.SessionBlob = credential
	opts.RetailContentPath = orbisManifestPath
	opts.RetailManifestGUID = s.cfg.OrbisManifest.GUID
	if s.cfg.LoginTokenKeys == nil {
		nethttp.Error(w, "login keys unavailable", nethttp.StatusServiceUnavailable)
		return
	}
	keys, err := s.cfg.LoginTokenKeys(r.Context(), credential)
	if err != nil {
		nethttp.Error(w, "login keys unavailable", nethttp.StatusServiceUnavailable)
		return
	}
	opts.TokenKeys = &keys
	response := signon.ResponseForRequest(opts, body)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "signon")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(response)
}
