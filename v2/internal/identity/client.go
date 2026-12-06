// Package identity is the authenticated boundary between game environments and
// the independent Ad Astra account service. Game servers never accept provider
// IDs supplied by a browser as proof of ownership.
package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/observability"
)

type ShadNetLink struct {
	Issuer   string `json:"issuer"`
	UserID   string `json:"user_id"`
	OnlineID string `json:"online_id"`
}
type Principal struct {
	Active   bool          `json:"active"`
	Subject  string        `json:"sub"`
	ClientID string        `json:"client_id"`
	Scope    string        `json:"scope"`
	Expires  int64         `json:"exp"`
	ShadNet  []ShadNetLink `json:"shadnet"`
}
type Client struct {
	Metrics         *observability.Metrics
	URL, ID, Secret string
	HTTP            *http.Client
}

func (c Client) Validate() error {
	if err := ValidateServiceURL(c.URL); err != nil {
		return err
	}
	return ValidateClientCredentials(c.ID, c.Secret)
}

// ValidateServiceURL validates a trusted service endpoint independently of the
// credentials used to call it. Paths are allowed for registered redirect URIs.
func ValidateServiceURL(raw string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return fmt.Errorf("identity URL must use HTTPS (HTTP permitted on loopback)")
	}
	return nil
}

func ValidateClientCredentials(id, secret string) error {
	if id == "" || len(secret) < 32 {
		return fmt.Errorf("identity client ID and a secret of at least 32 characters are required")
	}
	return nil
}
func (c Client) Call(ctx context.Context, path string, body any, out any) error {
	b, e := json.Marshal(body)
	if e != nil {
		return e
	}
	r, e := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(c.URL, "/")+path, bytes.NewReader(b))
	if e != nil {
		return e
	}
	r.SetBasicAuth(c.ID, c.Secret)
	r.Header.Set("Content-Type", "application/json")
	h := c.HTTP
	if h == nil {
		h = &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	resp, e := c.Metrics.Client(h, "accounts").Do(r)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("identity service rejected request (%d)", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
}
func (c Client) Authenticate(ctx context.Context, token string) (Principal, error) {
	var p Principal
	e := c.Call(ctx, "/internal/introspect", map[string]string{"token": token}, &p)
	if e != nil {
		return p, e
	}
	if !p.Active || p.Subject == "" || p.ClientID != c.ID || p.Expires <= time.Now().Unix() || p.Scope != "destiny" {
		return p, fmt.Errorf("inactive or wrong-audience credential")
	}
	return p, nil
}
func Bearer(r *http.Request) string {
	p := strings.Fields(r.Header.Get("Authorization"))
	if len(p) == 2 && strings.EqualFold(p[0], "Bearer") {
		return p[1]
	}
	return ""
}

type Currency struct {
	Hash  uint32 `json:"itemHash"`
	Value int64  `json:"value"`
}
