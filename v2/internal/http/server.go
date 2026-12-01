package http

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net"
	nethttp "net/http"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/demonware"
	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

type Config struct {
	ShadNet         *shadnet.Client
	OrbisManifest   *manifest.OrbisCatalog
	Metrics         *observability.Metrics
	RPCN            *rpcnauth.Verifier
	IssueLogin      func(context.Context, string, string, string, time.Time, bapwire.ClientBuild) ([]byte, error)
	IssueLocalLogin func(context.Context, net.IP, time.Time) ([]byte, error)
	LoginTokenKeys  func(context.Context, []byte) (bapwire.TokenKeys, error)
	SignOn          signon.Options
	ContentManifest manifest.Options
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
	// Unsigned research logins only: bodies can carry session material.
	if s.cfg.RPCN == nil && s.cfg.ShadNet == nil && path != shadnet.TokenPath && r.URL.Query().Get("platform") != "orbis" && len(body) > 0 {
		slog.Debug("request body", "path", path, "body_hex", hex.EncodeToString(body))
	}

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
	orbis := r.URL.Query().Get("platform") == "orbis"
	if fields, err := wire.Parse(body); err == nil && s.cfg.RPCN == nil && s.cfg.ShadNet == nil && !orbis {
		slog.Debug("decoded signon request", "fields", wire.Summary(fields))
	} else if len(body) != 0 && err != nil {
		slog.Warn("failed to decode signon request", "err", err)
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
	var ticket []byte
	if orbis || s.cfg.RPCN != nil {
		if r.TLS == nil {
			nethttp.Error(w, "TLS required", nethttp.StatusForbidden)
			return
		}
		if r.Method != nethttp.MethodPost {
			w.Header().Set("Allow", "POST")
			nethttp.Error(w, "POST required", nethttp.StatusMethodNotAllowed)
			return
		}
		fields, err := wire.Parse(body)
		for _, f := range fields {
			if f.Number != 2 {
				continue
			}
			if len(ticket) != 0 || f.Type != wire.TypeBytes || len(f.Bytes) == 0 {
				err = fmt.Errorf("invalid platform ticket")
				break
			}
			ticket = f.Bytes
		}
		if err != nil {
			nethttp.Error(w, "invalid signon", nethttp.StatusBadRequest)
			return
		}
	}
	if orbis {
		if s.cfg.ShadNet == nil || s.cfg.OrbisManifest == nil || r.URL.Query().Get("build") != orbisBuild {
			nethttp.Error(w, "unsupported Orbis client", nethttp.StatusForbidden)
			return
		}
		credential, ok := s.orbisLogin(w, r, ticket, opts.SessionExpires)
		if !ok {
			return
		}
		opts.SessionBlob = credential
		opts.RetailContentPath = orbisManifestPath
		opts.RetailManifestGUID = s.cfg.OrbisManifest.GUID
	} else if s.cfg.RPCN != nil {
		identity, err := s.cfg.RPCN.Verify(ticket, time.Now())
		if err == nil && bytes.HasPrefix(identity.Cookie, []byte("ad-astra:link:")) {
			err = fmt.Errorf("ticket is for account linking")
		}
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
		credential, err := s.cfg.IssueLogin(r.Context(), identity.Issuer, identity.UserID, identity.OnlineID, opts.SessionExpires, bapwire.ClientBuildPS3)
		if err != nil {
			nethttp.Error(w, "authentication unavailable", nethttp.StatusServiceUnavailable)
			return
		}
		opts.SessionBlob = credential
	} else if s.cfg.ShadNet != nil {
		nethttp.Error(w, "unsupported login platform", nethttp.StatusForbidden)
		return
	} else {
		var err error
		if s.cfg.IssueLocalLogin != nil {
			opts.SessionBlob, err = s.cfg.IssueLocalLogin(r.Context(), opts.ObservedClientIP, opts.SessionExpires)
		} else {
			opts.SessionBlob = make([]byte, 32)
			_, err = rand.Read(opts.SessionBlob)
		}
		if err != nil {
			nethttp.Error(w, "local session unavailable", nethttp.StatusServiceUnavailable)
			return
		}
	}
	if s.cfg.LoginTokenKeys != nil {
		keys, err := s.cfg.LoginTokenKeys(r.Context(), opts.SessionBlob)
		if err != nil {
			nethttp.Error(w, "login keys unavailable", nethttp.StatusServiceUnavailable)
			return
		}
		opts.TokenKeys = &keys
	} else if s.cfg.RPCN != nil || s.cfg.ShadNet != nil {
		nethttp.Error(w, "login keys unavailable", nethttp.StatusServiceUnavailable)
		return
	}
	response := signon.ResponseForRequest(opts, body)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "signon")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(response)
}

func (s *Server) handleDemonwareAuth(w nethttp.ResponseWriter, r *nethttp.Request, body []byte) {
	if s.cfg.ShadNet != nil && s.cfg.RPCN == nil {
		nethttp.Error(w, "unsupported platform ticket", nethttp.StatusForbidden)
		return
	}
	if s.cfg.RPCN != nil && r.TLS == nil {
		nethttp.Error(w, "TLS required", nethttp.StatusForbidden)
		return
	}
	req := demonware.ParseAuthRequest(body)
	if s.cfg.RPCN != nil {
		identity, err := s.cfg.RPCN.Verify(req.DecodedToken, time.Now())
		if err == nil && bytes.HasPrefix(identity.Cookie, []byte("ad-astra:link:")) {
			err = fmt.Errorf("ticket is for account linking")
		}
		if err == nil {
			req.Username = identity.OnlineID
			req.UserID, err = strconv.ParseUint(identity.UserID, 10, 64)
		}
		result := "success"
		if err != nil {
			result = "rejected"
		}
		s.cfg.Metrics.Auth("rpcn_demonware", result)
		if err != nil {
			nethttp.Error(w, "RPCN authentication failed", nethttp.StatusUnauthorized)
			return
		}
	}
	if _, err := rand.Read(req.SessionKey[:]); err != nil {
		nethttp.Error(w, "session unavailable", nethttp.StatusServiceUnavailable)
		return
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
