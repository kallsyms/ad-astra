package http

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"github.com/kallsyms/ad-astra/internal/demonware"
	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"io"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"sync/atomic"
	"time"
)

type Config struct {
	LogBodies       bool
	SignOn          signon.Options
	ContentManifest manifest.Options
}

type Server struct {
	cfg            Config
	signOnRequests atomic.Uint64
}

func New(cfg Config) *Server {
	if cfg.SignOn.RefreshSeconds == 0 {
		cfg.SignOn.RefreshSeconds = uint64((4 * time.Hour).Seconds())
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
		"query", r.URL.RawQuery,
		"content_type", r.Header.Get("Content-Type"),
		"user_agent", r.UserAgent(),
		"body_len", len(body),
	}
	if truncated {
		attrs = append(attrs, "body_truncated", true)
	}
	if s.cfg.LogBodies && len(body) > 0 {
		attrs = append(attrs, "body_hex", hex.EncodeToString(body))
	}
	slog.Info("request", attrs...)

	rec := &httpcommon.StatusRecorder{ResponseWriter: w, Status: nethttp.StatusOK}
	switch {
	case httpcommon.IsContentManifestRequest(path):
		httpcommon.ContentManifest(rec, s.cfg.ContentManifest)
	case httpcommon.IsSignOnRequest(host, path):
		s.handleSignOn(rec, r, body)
	case httpcommon.IsDemonwareAuthRequest(host, path):
		s.handleDemonwareAuth(rec, r, body)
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
	if fields, err := wire.Parse(body); err == nil {
		slog.Info("decoded signon request", "fields", wire.Summary(fields))
	} else if len(body) != 0 {
		slog.Warn("failed to decode signon request", "err", err)
	}

	attempt := s.signOnRequests.Add(1)
	response := signon.ResponseForRequest(s.cfg.SignOn, attempt, body)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "signon")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(response)
}

func (s *Server) handleDemonwareAuth(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	req := demonware.ParseAuthRequest(body)
	req.UserID = 1
	req.SessionKey = demonware.FixedSessionKey
	if len(req.DecodedToken) >= 56 {
		demonware.SetTokenSessionKey(req.DecodedToken[32:56])
	}
	clientTicket := req.ClientTicket(uint32(time.Now().Unix())).Marshal()
	serverTicket := demonware.NewServerTicket(req.SessionKey, req.IVSeed).Marshal()

	reply := map[string]any{
		"auth_task":     19,
		"code":          700,
		"iv_seed":       req.IVSeed,
		"client_ticket": base64.StdEncoding.EncodeToString(clientTicket),
		"server_ticket": base64.StdEncoding.EncodeToString(serverTicket),
	}

	httpcommon.WriteJSON(w, nethttp.StatusOK, reply)
}
