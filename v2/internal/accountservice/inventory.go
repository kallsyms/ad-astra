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
	"regexp"
	"strings"
	"sync"
	"time"

	oauth "github.com/go-oauth2/oauth2/v4"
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
	inventoryTemplate.Execute(w, map[string]any{"Page": "inventory", "CSRF": s.ensureCSRF(r.Context()), "Consumers": s.Config.Consumers})
}

type inventorySlotKey struct {
	uid      string
	consumer string
}

type inventoryTokenSlot struct {
	mu       sync.Mutex
	token    string
	refs     int
	lastUsed time.Time
}

func (s *Server) acquireInventorySlot(key inventorySlotKey) *inventoryTokenSlot {
	now := time.Now()
	s.inventoryMu.Lock()
	defer s.inventoryMu.Unlock()
	if s.inventorySlots == nil {
		s.inventorySlots = map[inventorySlotKey]*inventoryTokenSlot{}
	}
	if len(s.inventorySlots) > 1024 {
		for k, v := range s.inventorySlots {
			if k != key && v.refs == 0 && now.Sub(v.lastUsed) > 20*time.Minute {
				delete(s.inventorySlots, k)
			}
		}
	}
	slot := s.inventorySlots[key]
	if slot == nil {
		slot = &inventoryTokenSlot{}
		s.inventorySlots[key] = slot
	}
	slot.refs++
	slot.lastUsed = now
	return slot
}

func (s *Server) releaseInventorySlot(slot *inventoryTokenSlot) {
	s.inventoryMu.Lock()
	defer s.inventoryMu.Unlock()
	slot.refs--
	slot.lastUsed = time.Now()
}

// Browser inventory actions use the HttpOnly web session. Bearer credentials
// remain in the encrypted server-side session and are sent only to registered
// environment URLs. There is no arbitrary proxy or cross-origin token handoff.
func (s *Server) inventoryToken(ctx context.Context, uid string, c Consumer) (string, error) {
	slot := s.acquireInventorySlot(inventorySlotKey{uid: uid, consumer: c.ID})
	defer s.releaseInventorySlot(slot)

	slot.mu.Lock()
	defer slot.mu.Unlock()

	cacheKey := "inventory_token:" + c.ID
	sessionToken := s.Sessions.GetString(ctx, cacheKey)
	candidates := make([]string, 0, 2)
	if slot.token != "" {
		candidates = append(candidates, slot.token)
	}
	if sessionToken != "" && sessionToken != slot.token {
		candidates = append(candidates, sessionToken)
	}
	for _, candidate := range candidates {
		var current string
		err := s.Store.atomic(ctx, func(ctx context.Context) error {
			current = ""
			info, err := s.Store.GetByAccess(ctx, candidate)
			if err != nil {
				return err
			}
			if info == nil || info.GetUserID() != uid || info.GetClientID() != c.ID {
				return nil
			}
			if time.Now().Before(info.GetAccessCreateAt().Add(info.GetAccessExpiresIn())) {
				current = candidate
				return nil
			}
			if info.GetRefresh() == "" || !time.Now().Before(info.GetRefreshCreateAt().Add(info.GetRefreshExpiresIn())) {
				return nil
			}
			// The manager does not check refresh audience itself; validate above,
			// and rotate the pair in the same serializable transaction as /oauth/token.
			renewed, err := s.Manager.RefreshAccessToken(ctx, &oauth.TokenGenerateRequest{ClientID: c.ID, ClientSecret: c.Secret, Refresh: info.GetRefresh()})
			if err == nil {
				current = renewed.GetAccess()
			}
			return err
		})
		if err != nil {
			return "", err
		}
		if current != "" {
			slot.token = current
			if current != sessionToken {
				s.Sessions.Put(ctx, cacheKey, current)
			}
			return current, nil
		}
	}
	token, err := s.issueForUI(ctx, uid, c)
	if err == nil {
		slot.token = token
		s.Sessions.Put(ctx, cacheKey, token)
	} else {
		slot.token = ""
	}
	return token, err
}

// This is a credential-holding transport, not an inventory API. Requests and
// responses retain their public Destiny API shapes, including errors. The
// browser orchestrates equip/transfer calls exactly as an external consumer does.
var inventoryReadPath = regexp.MustCompile(`^/D1/Platform/(User/GetMembershipsForCurrentUser/|Destiny/2/(Account/[0-9]+/|Account/[0-9]+/Character/[0-9]+/Inventory/Summary/|MyAccount/Vault/(Summary/)?))$`)

func (s *Server) inventoryAPI(w http.ResponseWriter, r *http.Request) {
	if s.require(w, r) == "" {
		return
	}
	path := r.FormValue("path")
	if r.Method == http.MethodGet {
		if !inventoryReadPath.MatchString(path) {
			http.Error(w, "unsupported API read", http.StatusBadRequest)
			return
		}
		// Forward only documented query parameters, never an arbitrary URL.
		query := r.URL.Query()
		query.Del("environment")
		query.Del("path")
		for key := range query {
			if key != "membershipId" && key != "definitions" {
				query.Del(key)
			}
		}
		s.inventoryProxy(w, r, r.FormValue("environment"), http.MethodGet, path+"?"+query.Encode(), nil)
		return
	}
	switch path {
	case "/D1/Platform/Destiny/EquipItem/", "/D1/Platform/Destiny/TransferItem/", "/D1/Platform/Destiny/SetLockState/":
	default:
		http.Error(w, "unsupported API action", http.StatusBadRequest)
		return
	}
	raw := []byte(r.FormValue("payload"))
	if !json.Valid(raw) {
		http.Error(w, "invalid API request", http.StatusBadRequest)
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
