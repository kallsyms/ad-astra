package accountservice

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
)

//go:embed web/*
var websiteFiles embed.FS
var webAssets = func() fs.FS {
	f, err := fs.Sub(websiteFiles, "web")
	if err != nil {
		panic(err)
	}
	return f
}()

//go:embed nav.html
var navHTML string

//go:embed inventory.html
var inventoryHTML string
var inventoryTemplate = template.Must(template.New("inventory").Parse(navHTML + inventoryHTML))

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	if s.uid(r) != "" {
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	s.home(w, r)
}

func (s *Server) accountPage(w http.ResponseWriter, r *http.Request) {
	if s.uid(r) == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.home(w, r)
}

func (s *Server) inventoryPage(w http.ResponseWriter, r *http.Request) {
	if s.uid(r) == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	inventoryTemplate.Execute(w, map[string]any{"Page": "inventory", "CSRF": s.Sessions.GetString(r.Context(), "csrf"), "Consumers": s.Config.Consumers})
}

// Browser inventory actions use the HttpOnly web session. Bearer credentials
// remain in the encrypted server-side session and are sent only to registered
// environment URLs. There is no arbitrary proxy or cross-origin token handoff.
func (s *Server) inventoryToken(ctx context.Context, uid string, c Consumer) (string, error) {
	cacheKey := "inventory_token:" + c.ID
	if token := s.Sessions.GetString(ctx, cacheKey); token != "" {
		if info, err := s.Manager.LoadAccessToken(ctx, token); err == nil && info.GetUserID() == uid && info.GetClientID() == c.ID {
			return token, nil
		}
	}
	token, err := s.issueForUI(ctx, uid, c)
	if err == nil {
		s.Sessions.Put(ctx, cacheKey, token)
	}
	return token, err
}

func (s *Server) inventoryData(w http.ResponseWriter, r *http.Request) {
	if uid := s.require(w, r); uid == "" {
		return
	} else {
		links, err := s.links(r.Context(), uid)
		if err != nil {
			http.Error(w, "account unavailable", http.StatusInternalServerError)
			return
		}
		if len(links) == 0 {
			send(w, 200, map[string]any{"Response": map[string]any{"data": map[string]any{"accounts": []any{}, "characters": []any{}, "items": []any{}, "linkRequired": true}}, "ErrorCode": 1})
			return
		}
	}
	path := "/AdAstra/Inventory/?" + url.Values{"membershipId": {r.URL.Query().Get("membershipId")}}.Encode()
	s.inventoryProxy(w, r, r.URL.Query().Get("environment"), http.MethodGet, path, nil)
}

func (s *Server) inventoryAction(w http.ResponseWriter, r *http.Request) {
	if s.require(w, r) == "" {
		return
	}
	var path string
	switch r.FormValue("operation") {
	case "move":
		path = "/AdAstra/Inventory/Move/"
	case "lock":
		path = "/D1/Platform/Destiny/SetLockState/"
	default:
		http.Error(w, "unknown inventory action", http.StatusBadRequest)
		return
	}
	raw := []byte(r.FormValue("payload"))
	if !json.Valid(raw) {
		http.Error(w, "invalid inventory request", http.StatusBadRequest)
		return
	}
	s.inventoryProxy(w, r, r.FormValue("environment"), http.MethodPost, path, raw)
}

func (s *Server) inventoryProxy(w http.ResponseWriter, r *http.Request, environment, method, path string, body []byte) {
	c, ok := s.consumer(environment)
	if !ok {
		http.Error(w, "unknown environment", http.StatusBadRequest)
		return
	}
	token, err := s.inventoryToken(r.Context(), s.uid(r), c)
	if err != nil {
		http.Error(w, "inventory authorization unavailable", http.StatusServiceUnavailable)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), method, strings.TrimRight(c.APIURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "invalid environment URL", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.HTTP.Do(req)
	if err != nil {
		http.Error(w, "game server unavailable; try refreshing", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	// Never follow an upstream redirect or expose its Location/Set-Cookie headers.
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		http.Error(w, "unexpected game server redirect", http.StatusBadGateway)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
	if err != nil || len(raw) > 16<<20 || !json.Valid(raw) {
		http.Error(w, "invalid game server response", http.StatusBadGateway)
		return
	}
	if resp.Header.Get("X-Ad-Astra-Delivery") == "deferred" {
		w.Header().Set("X-Ad-Astra-Delivery", "deferred")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(raw)
}
