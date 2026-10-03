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

	"github.com/kallsyms/ad-astra/v2/internal/observability"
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

// Snapshot retains upstream payloads for provenance, alongside the fields the
// game can materialize. Bungie IDs remain strings throughout.
type Snapshot struct {
	Complete       json.RawMessage  `json:"complete,omitempty"`
	MembershipType int              `json:"membershipType"`
	MembershipID   string           `json:"membershipId"`
	Character      Character        `json:"character"`
	Inventory      Inventory        `json:"inventory"`
	Progression    json.RawMessage  `json:"progression"`
	Account        *AccountSnapshot `json:"account,omitempty"`
	Activities     json.RawMessage  `json:"activities,omitempty"`
	Advisors       json.RawMessage  `json:"advisors,omitempty"`
	Warnings       []string         `json:"warnings,omitempty"`
}
type Character struct {
	Base  CharacterBase   `json:"characterBase"`
	Level int             `json:"characterLevel"`
	Raw   json.RawMessage `json:"source,omitempty"`
}
type CharacterBase struct {
	PeerView struct {
		Equipment []struct {
			Hash uint32 `json:"itemHash"`
			Dyes []Dye  `json:"dyes"`
		} `json:"equipment"`
	} `json:"peerView"`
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
	Buckets    map[string][]Bucket `json:"buckets"`
	Currencies []Currency          `json:"currencies,omitempty"`
}
type Bucket struct {
	Hash  uint32 `json:"bucketHash"`
	Items []Item `json:"items"`
}
type Dye struct {
	ChannelHash uint32 `json:"channelHash"`
	DyeHash     uint32 `json:"dyeHash"`
}
type Item struct {
	Dyes               []Dye           `json:"dyes,omitempty"`
	Nodes              []TalentNode    `json:"nodes,omitempty"`
	Objectives         []ItemObjective `json:"objectives,omitempty"`
	TalentGridHash     uint32          `json:"talentGridHash,omitempty"`
	Progression        *Progression    `json:"progression,omitempty"`
	ItemLevel          int             `json:"itemLevel"`
	QualityLevel       int             `json:"qualityLevel"`
	EquipRequiredLevel int             `json:"equipRequiredLevel"`
	Hash               uint32          `json:"itemHash"`
	ID                 string          `json:"itemInstanceId"`
	Equipped           bool            `json:"isEquipped"`
	Stack              int             `json:"stackSize"`
	Locked             bool            `json:"locked"`
	State              int             `json:"state"`
	PrimaryStat        *struct {
		Value int `json:"value"`
	} `json:"primaryStat"`
	Raw json.RawMessage `json:"source,omitempty"`
}

type TalentNode struct {
	Hash      uint32 `json:"nodeHash"`
	Step      int    `json:"stepIndex"`
	Activated bool   `json:"isActivated"`
	State     int    `json:"state"`
	Hidden    bool   `json:"hidden"`
}

type ItemObjective struct {
	Hash     uint32 `json:"objectiveHash"`
	Progress *int32 `json:"progress"`
	Complete bool   `json:"isComplete"`
}

type Progression struct {
	Hash    uint32 `json:"progressionHash"`
	Current int32  `json:"currentProgress"`
	Daily   int32  `json:"dailyProgress"`
	Weekly  int32  `json:"weeklyProgress"`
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

// AccountSnapshot is fetched with the linked owner's OAuth token. A pointer in
// Snapshot distinguishes an older character-only snapshot from an empty vault.
type AccountSnapshot struct {
	Inventory Inventory       `json:"inventory"`
	Vault     []Bucket        `json:"vault"`
	Raw       json.RawMessage `json:"source,omitempty"`
	Advisors  json.RawMessage `json:"advisors,omitempty"`
	Triumphs  json.RawMessage `json:"triumphs,omitempty"`
}
type Currency struct {
	Hash  uint32 `json:"itemHash"`
	Value int64  `json:"value"`
}
