// Package identity is the authenticated boundary between game environments and
// the independent Ad Astra account service. Game servers never accept provider
// IDs or import snapshots supplied by a browser as proof of ownership.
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

	"github.com/kallsyms/d1-server/v2/internal/observability"
)

type RPCNLink struct {
	Issuer   string `json:"issuer"`
	UserID   string `json:"user_id"`
	OnlineID string `json:"online_id"`
}
type Principal struct {
	Active   bool       `json:"active"`
	Subject  string     `json:"sub"`
	ClientID string     `json:"client_id"`
	Scope    string     `json:"scope"`
	Expires  int64      `json:"exp"`
	RPCN     []RPCNLink `json:"rpcn"`
}
type Client struct {
	Metrics         *observability.Metrics
	URL, ID, Secret string
	HTTP            *http.Client
}

func (c Client) Validate() error {
	u, e := url.Parse(c.URL)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return fmt.Errorf("identity URL must use HTTPS (HTTP permitted on loopback)")
	}
	if c.ID == "" || len(c.Secret) < 32 {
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

// Snapshot retains upstream payloads for provenance, alongside the fields the
// game can materialize. Bungie IDs remain strings throughout.
type Snapshot struct {
	MembershipType int             `json:"membershipType"`
	MembershipID   string          `json:"membershipId"`
	Character      Character       `json:"character"`
	Inventory      Inventory       `json:"inventory"`
	Progression    json.RawMessage `json:"progression"`
}
type Character struct {
	Base  CharacterBase   `json:"characterBase"`
	Level int             `json:"characterLevel"`
	Raw   json.RawMessage `json:"source,omitempty"`
}
type CharacterBase struct {
	RaceHash      uint32          `json:"raceHash"`
	MembershipID  string          `json:"membershipId"`
	CharacterID   string          `json:"characterId"`
	ClassType     int             `json:"classType"`
	RaceType      int             `json:"raceType"`
	GenderType    int             `json:"genderType"`
	PowerLevel    int             `json:"powerLevel"`
	Customization json.RawMessage `json:"customization"`
}
type Inventory struct {
	Buckets map[string][]Bucket `json:"buckets"`
}
type Bucket struct {
	Hash  uint32 `json:"bucketHash"`
	Items []Item `json:"items"`
}
type Item struct {
	EquipRequiredLevel int    `json:"equipRequiredLevel"`
	Hash               uint32 `json:"itemHash"`
	ID                 string `json:"itemInstanceId"`
	Equipped           bool   `json:"isEquipped"`
	Stack              int    `json:"stackSize"`
	Locked             bool   `json:"locked"`
	State              int    `json:"state"`
	PrimaryStat        *struct {
		Value int `json:"value"`
	} `json:"primaryStat"`
	Raw json.RawMessage `json:"source,omitempty"`
}

func (i *Item) UnmarshalJSON(b []byte) error {
	type plain Item
	var p plain
	if e := json.Unmarshal(b, &p); e != nil {
		return e
	}
	*i = Item(p)
	if len(i.Raw) == 0 {
		i.Raw = append([]byte(nil), b...)
	}
	return nil
}
func (c *Character) UnmarshalJSON(b []byte) error {
	type plain Character
	var p plain
	if e := json.Unmarshal(b, &p); e != nil {
		return e
	}
	*c = Character(p)
	if len(c.Raw) == 0 {
		c.Raw = append([]byte(nil), b...)
	}
	return nil
}
