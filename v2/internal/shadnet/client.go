// Package shadnet adapts the Orbis OAuth grant to Ad Astra's game login.
package shadnet

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// CUSA00219 requests this OAuth audience with openid,openid:duid,psn:s2s.
const ClientID = "21d1a29e-6883-4051-bdc9-ed47ab1aa23f"
const TokenPath = "/2.0/oauth/token"

type Client struct {
	origin string
	key    [32]byte
	http   *http.Client
}

func New(origin string) (*Client, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("invalid shadNet WebAPI origin")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback()) {
		return nil, errors.New("shadNet WebAPI requires HTTPS or loopback HTTP")
	}
	c := &Client{origin: u.Scheme + "://" + u.Host, http: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	_, err = rand.Read(c.key[:])
	return c, err
}

type Tokens struct {
	Access    string `json:"access_token"`
	Type      string `json:"token_type"`
	ExpiresIn int64  `json:"expires_in"`
	Scope     string `json:"scope"`
	ID        string `json:"id_token"`
}

type Identity struct {
	UserID   string    `json:"user_id"`
	OnlineID string    `json:"online_id"`
	Audience string    `json:"client_id"`
	Expiry   time.Time `json:"expiration"`
}

func (c *Client) Issuer() string { return "shadnet:" + c.origin }

func (c *Client) request(req *http.Request, dest any) error {
	res, err := c.http.Do(req)
	if err != nil {
		return errors.New("shadNet WebAPI unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("shadNet WebAPI status %d", res.StatusCode)
	}
	const limit = 8192
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(b) > limit {
		return errors.New("invalid shadNet response")
	}
	return json.Unmarshal(b, dest)
}

// Verify obtains the subject from the trusted WebAPI on every SignOn. The
// client's copy of its identity claims is never an account identifier.
func (c *Client) Verify(ctx context.Context, access string) (Identity, error) {
	var who Identity
	if len(access) == 0 || len(access) > 1024 || strings.ContainsAny(access, "/?#%") || access == "." || access == ".." {
		return who, errors.New("invalid shadNet bearer")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+TokenPath+"/"+url.PathEscape(access), nil)
	if err != nil {
		return who, err
	}
	req.SetBasicAuth(ClientID, "")
	if err := c.request(req, &who); err != nil {
		return who, err
	}
	id, err := strconv.ParseUint(who.UserID, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != who.UserID || who.OnlineID == "" || len(who.OnlineID) > 16 || who.Audience != ClientID || !who.Expiry.After(time.Now()) {
		return Identity{}, errors.New("invalid shadNet grant")
	}
	return who, nil
}

// Exchange redeems an actual single-use shadNet code. shadNet supplies the
// access token. The private issuer supplies the ID token required by Destiny.
func (c *Client) Exchange(ctx context.Context, form url.Values) (Tokens, error) {
	var tokens Tokens
	for _, name := range []string{"client_id", "grant_type", "code", "redirect_uri"} {
		if len(form[name]) != 1 {
			return tokens, errors.New("invalid OAuth form")
		}
	}
	if form.Get("client_id") != ClientID || form.Get("grant_type") != "authorization_code" || form.Get("redirect_uri") != "orbis://games" || form.Get("code") == "" || len(form.Get("code")) > 1024 {
		return tokens, errors.New("invalid Orbis OAuth grant")
	}
	// The local shadNet API binds a code to client_id. It does not use the
	// retail application's client_secret.
	query := url.Values{"client_id": {ClientID}, "grant_type": {"authorization_code"}, "code": {form.Get("code")}, "redirect_uri": {"orbis://games"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin+TokenPath, strings.NewReader(query.Encode()))
	if err != nil {
		return tokens, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := c.request(req, &tokens); err != nil {
		return Tokens{}, err
	}
	who, err := c.Verify(ctx, tokens.Access)
	if err != nil {
		return Tokens{}, err
	}
	now := time.Now()
	if !strings.EqualFold(tokens.Type, "bearer") || tokens.ExpiresIn <= 0 {
		return Tokens{}, errors.New("invalid OAuth token response")
	}
	expires := min(who.Expiry.Unix(), now.Unix()+min(tokens.ExpiresIn, int64(600)))
	hash := sha256.Sum256([]byte(tokens.Access))
	claims := jwt.MapClaims{"iss": c.Issuer(), "sub": who.UserID, "aud": ClientID, "online_id": who.OnlineID, "iat": now.Unix(), "exp": expires, "at_hash": base64.RawURLEncoding.EncodeToString(hash[:16])}
	tokens.ID, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(c.key[:])
	return tokens, err
}
