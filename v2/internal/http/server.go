package http

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/manifest"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/signon"
	"github.com/kallsyms/ad-astra/v2/internal/wire"
)

const maxLoggedBody = 4096

type Config struct {
	Metrics         *observability.Metrics
	RPCN            *rpcnauth.Verifier
	IssueLogin      func(context.Context, string, string, string, time.Time) ([]byte, error)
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
		cfg.SignOn.RefreshSeconds = signon.DefaultRefreshSeconds
	}
	return &Server{cfg: cfg}
}

func (s *Server) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) {
	start := time.Now()
	body, truncated, err := readBody(r)
	if err != nil {
		nethttp.Error(w, "failed to read request body", nethttp.StatusBadRequest)
		return
	}
	if truncated {
		nethttp.Error(w, "request too large", nethttp.StatusRequestEntityTooLarge)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	host := normalizeHost(r.Host)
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
	if s.cfg.LogBodies && s.cfg.RPCN == nil && len(body) > 0 {
		attrs = append(attrs, "body_hex", hex.EncodeToString(body))
	}
	slog.Info("request", attrs...)

	rec := &statusRecorder{ResponseWriter: w, status: nethttp.StatusOK}
	switch {
	case isContentManifestRequest(path):
		s.handleContentManifest(rec, r, body)
	case isSignOnRequest(host, path):
		s.handleSignOn(rec, r, body)
	case isDemonwareAuthRequest(host, path):
		s.handleDemonwareAuth(rec, r, body)
	default:
		s.handleFallback(rec, r, body)
	}

	slog.Info("response",
		"method", r.Method,
		"host", host,
		"path", path,
		"status", rec.status,
		"duration_ms", time.Since(start).Milliseconds(),
	)
}

func (s *Server) handleSignOn(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	if fields, err := wire.Parse(body); err == nil && s.cfg.RPCN == nil {
		slog.Info("decoded signon request", "fields", wire.Summary(fields))
	} else if len(body) != 0 && err != nil {
		slog.Warn("failed to decode signon request", "err", err)
	}

	opts := s.cfg.SignOn
	opts.ServerTime = time.Now()
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = signon.DefaultRefreshSeconds
	}
	opts.SessionExpires = opts.ServerTime.Add(time.Duration(opts.RefreshSeconds) * time.Second)
	if s.cfg.RPCN != nil {
		if r.TLS == nil {
			nethttp.Error(w, "TLS required", nethttp.StatusForbidden)
			return
		}
		fields, err := wire.Parse(body)
		var ticket []byte
		for _, f := range fields {
			if f.Number == 2 {
				if ticket != nil || f.Type != wire.TypeBytes {
					err = fmt.Errorf("duplicate or invalid ticket")
					break
				}
				ticket = f.Bytes
			}
		}
		if err != nil {
			nethttp.Error(w, "invalid signon", nethttp.StatusBadRequest)
			return
		}
		identity, err := s.cfg.RPCN.Verify(ticket, time.Now())
		result := "success"
		if err != nil {
			result = "rejected"
		}
		s.cfg.Metrics.Auth("rpcn_signon", result)
		if err != nil {
			nethttp.Error(w, "RPCN authentication failed", nethttp.StatusUnauthorized)
			return
		}
		if s.cfg.IssueLogin == nil {
			nethttp.Error(w, "authentication unavailable", nethttp.StatusServiceUnavailable)
			return
		}
		credential, err := s.cfg.IssueLogin(r.Context(), identity.Issuer, identity.UserID, identity.OnlineID, opts.SessionExpires)
		if err != nil {
			nethttp.Error(w, "authentication unavailable", nethttp.StatusServiceUnavailable)
			return
		}
		opts.SessionBlob = credential
		opts.RetailLocalSession = true
	}
	attempt := s.signOnRequests.Add(1)
	response := signon.ResponseForRequest(opts, attempt, body)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "signon")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(response)
}

func (s *Server) handleContentManifest(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	response, stats, err := manifest.Response(s.cfg.ContentManifest)
	if err != nil {
		slog.Warn("content manifest package scan failed",
			"package_dir", stats.PackageDir,
			"err", err,
		)
	}
	slog.Info("content manifest response",
		"package_dir", stats.PackageDir,
		"file", stats.File,
		"package_count", stats.Packages,
		"bytes", len(response),
	)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "content-manifest")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(response)
}

func (s *Server) handleDemonwareAuth(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	req := parseDemonwareAuthRequest(body)
	if s.cfg.RPCN != nil {
		identity, err := s.cfg.RPCN.Verify(req.DecodedToken, time.Now())
		if err != nil {
			nethttp.Error(w, "RPCN authentication failed", nethttp.StatusUnauthorized)
			return
		}
		req.Username = identity.OnlineID
		req.UserID, err = strconv.ParseUint(identity.UserID, 10, 64)
		if err != nil {
			nethttp.Error(w, "invalid RPCN user ID", nethttp.StatusUnauthorized)
			return
		}
	}
	if _, err := rand.Read(req.SessionKey[:]); err != nil {
		nethttp.Error(w, "session unavailable", nethttp.StatusServiceUnavailable)
		return
	}
	clientTicket := buildClientTicket(req)
	serverTicket := buildServerTicket(req)

	reply := map[string]any{
		"auth_task":     19,
		"code":          700,
		"iv_seed":       req.IVSeed,
		"client_ticket": base64.StdEncoding.EncodeToString(clientTicket),
		"server_ticket": base64.StdEncoding.EncodeToString(serverTicket),
	}

	writeJSON(w, nethttp.StatusOK, reply)
}

type demonwareAuthRequest struct {
	UserID       uint64
	Username     string
	Token        string
	AuthTask     uint64
	IVSeed       uint64
	TitleID      string
	SessionKey   [24]byte
	DecodedToken []byte
}

type demonwareAuthEnvelope struct {
	ExtraData json.RawMessage `json:"extra_data"`
	AuthTask  json.RawMessage `json:"auth_task"`
	IVSeed    json.RawMessage `json:"iv_seed"`
	TitleID   json.RawMessage `json:"title_id"`
}

type demonwareAuthExtraData struct {
	Token   string          `json:"token"`
	Version json.RawMessage `json:"version"`
}

func parseDemonwareAuthRequest(body []byte) demonwareAuthRequest {
	req := demonwareAuthRequest{
		AuthTask: 18,
		IVSeed:   1,
		TitleID:  "5378",
	}
	if len(body) == 0 {
		return req
	}

	var env demonwareAuthEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		slog.Warn("failed to decode demonware auth envelope", "err", err)
		return req
	}

	if v, ok := parseJSONUint(env.AuthTask); ok {
		req.AuthTask = v
	}
	if v, ok := parseJSONUint(env.IVSeed); ok {
		req.IVSeed = v
	}
	if v, ok := parseJSONString(env.TitleID); ok {
		req.TitleID = v
	}

	var extra demonwareAuthExtraData
	if len(env.ExtraData) > 0 {
		if extraJSON, ok := parseJSONString(env.ExtraData); ok {
			if err := json.Unmarshal([]byte(extraJSON), &extra); err != nil {
				slog.Warn("failed to decode demonware auth extra_data", "err", err)
			}
		} else if err := json.Unmarshal(env.ExtraData, &extra); err != nil {
			slog.Warn("failed to decode demonware auth extra_data", "err", err)
		}
	}
	req.Token = extra.Token
	if token, err := base64.StdEncoding.DecodeString(req.Token); err == nil {
		req.DecodedToken = token
	}

	slog.Info("decoded demonware auth request",
		"auth_task", req.AuthTask,
		"iv_seed", req.IVSeed,
		"title_id", req.TitleID,
		"token_len", len(req.Token),
		"decoded_token_len", len(req.DecodedToken),
	)
	return req
}

func parseJSONUint(raw json.RawMessage) (uint64, bool) {
	text, ok := parseJSONString(raw)
	if !ok {
		text = strings.TrimSpace(string(raw))
	}
	if text == "" {
		return 0, false
	}
	value, err := strconv.ParseUint(text, 10, 64)
	return value, err == nil
}

func parseJSONString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, true
	}
	return "", false
}

func buildClientTicket(req demonwareAuthRequest) []byte {
	ticket := make([]byte, 0x91)
	binary.LittleEndian.PutUint32(ticket[0x00:0x04], 0xefbdadde)
	ticket[0x04] = 0
	binary.BigEndian.PutUint32(ticket[0x05:0x09], 1)
	now := uint32(time.Now().Unix())
	binary.BigEndian.PutUint32(ticket[0x09:0x0d], now)
	binary.BigEndian.PutUint32(ticket[0x0d:0x11], now+30000)
	binary.BigEndian.PutUint64(ticket[0x11:0x19], 0)
	binary.BigEndian.PutUint64(ticket[0x19:0x21], req.UserID)

	username := "d1-local"
	if len(req.DecodedToken) > 64 {
		if idx := bytes.IndexByte(req.DecodedToken[64:], 0); idx > 0 {
			username = string(req.DecodedToken[64 : 64+idx])
		}
	}
	if req.Username != "" {
		username = req.Username
	}
	copy(ticket[0x21:0x61], []byte(username))
	copy(ticket[0x61:0x79], req.SessionKey[:])
	copy(ticket[0x79:0x80], []byte{1, 0, 0, 0, 1, 0, 0})
	binary.BigEndian.PutUint32(ticket[0x80:0x84], 1)
	binary.BigEndian.PutUint32(ticket[0x84:0x88], 1)
	copy(ticket[0x88:0x91], []byte{1, 1, 1, 'D', '1', 'P', 'S', '3', 0})
	return ticket
}

func buildServerTicket(req demonwareAuthRequest) []byte {
	ticket := make([]byte, 0x80)
	copy(ticket, []byte("d1-local-server-ticket"))
	copy(ticket[0x20:], req.SessionKey[:])
	binary.BigEndian.PutUint64(ticket[0x78:0x80], req.IVSeed)
	return ticket
}

func (s *Server) handleFallback(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	path := strings.ToLower(r.URL.EscapedPath())
	if r.Method == nethttp.MethodHead {
		w.WriteHeader(nethttp.StatusOK)
		return
	}

	switch {
	case strings.Contains(path, "ticket_drop") || strings.Contains(path, "upload"):
		w.WriteHeader(nethttp.StatusNoContent)
	case strings.Contains(path, "motd"):
		writeJSON(w, nethttp.StatusOK, map[string]any{
			"motd":    "Destiny private server development environment",
			"enabled": true,
		})
	case strings.Contains(path, "version") || strings.Contains(path, "manifest") || strings.Contains(path, "content"):
		writeJSON(w, nethttp.StatusOK, map[string]any{
			"version": s.cfg.SignOn.ContentVersion,
			"status":  "ok",
		})
	default:
		writeJSON(w, nethttp.StatusOK, map[string]any{
			"status": "ok",
			"host":   normalizeHost(r.Host),
			"path":   r.URL.EscapedPath(),
		})
	}
}

func isSignOnRequest(host, path string) bool {
	lowerPath := strings.ToLower(path)
	return strings.Contains(host, "signon.") || lowerPath == "/signon" || strings.HasSuffix(lowerPath, "/signon")
}

func isContentManifestRequest(path string) bool {
	lowerPath := strings.ToLower(path)
	return lowerPath == "/m" || strings.Contains(lowerPath, "manifest")
}

func isDemonwareAuthRequest(host, path string) bool {
	lowerPath := strings.ToLower(path)
	return strings.Contains(host, "demonware.net") && strings.Contains(lowerPath, "/auth")
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if h, _, found := strings.Cut(host, ":"); found {
		return h
	}
	return host
}

func readBody(r *nethttp.Request) ([]byte, bool, error) {
	if r.Body == nil {
		return nil, false, nil
	}
	limited := io.LimitReader(r.Body, maxLoggedBody+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, false, err
	}
	if len(body) > maxLoggedBody {
		return body[:maxLoggedBody], true, nil
	}
	return body, false, nil
}

func writeJSON(w nethttp.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("failed to write json response", "err", err)
	}
}

type statusRecorder struct {
	nethttp.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = nethttp.StatusOK
	}
	return r.ResponseWriter.Write(body)
}
