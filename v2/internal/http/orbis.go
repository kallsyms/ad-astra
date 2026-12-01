package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/httpcommon"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

const orbisBuild = "56578.17.04.12.1251.evil"

const orbisManifestPath = "/orbis/content_manifest/m"

func (s *Server) orbisToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if r.TLS == nil {
		http.Error(w, "TLS required", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	tokens, err := s.cfg.ShadNet.Exchange(r.Context(), r.PostForm)
	if err != nil {
		httpcommon.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	httpcommon.WriteJSON(w, http.StatusOK, tokens)
}

func (s *Server) orbisLogin(w http.ResponseWriter, r *http.Request, raw []byte, expires time.Time) ([]byte, bool) {
	var tokens shadnet.Tokens
	if json.Unmarshal(raw, &tokens) != nil || tokens.Access == "" {
		http.Error(w, "invalid Orbis token", http.StatusUnauthorized)
		return nil, false
	}
	who, err := s.cfg.ShadNet.Verify(r.Context(), tokens.Access)
	if err != nil {
		s.cfg.Metrics.Auth("shadnet_signon", "rejected")
		http.Error(w, "shadNet authentication failed", http.StatusUnauthorized)
		return nil, false
	}
	if s.cfg.IssueLogin == nil {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return nil, false
	}
	credential, err := s.cfg.IssueLogin(r.Context(), s.cfg.ShadNet.Issuer(), who.UserID, who.OnlineID, expires, bapwire.ClientBuildOrbis56578)
	if err != nil {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return nil, false
	}
	s.cfg.Metrics.Auth("shadnet_signon", "success")
	return credential, true
}

func (s *Server) orbisManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.cfg.OrbisManifest == nil {
		http.NotFound(w, r)
		return
	}
	body := s.cfg.OrbisManifest.Body
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet {
		_, _ = w.Write(body)
	}
}
