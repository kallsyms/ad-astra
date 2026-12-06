package shadnet

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"
)

const EntitlementTitle = "CUSA00219"
const EntitlementServiceLabel = 0

// Entitlement contains only public ownership metadata. The read-only provider
// endpoint returns active rows for the OAuth grant's exact title and service;
// no admin token, account.token or protected entitlement key is involved.
type Entitlement struct {
	ID           string    `json:"id"`
	Type         string    `json:"entitlement_type"`
	Active       bool      `json:"active_flag"`
	ActiveDate   int64     `json:"active_date"`
	InactiveDate *int64    `json:"inactive_date"`
	Consumable   bool      `json:"is_consumable"`
	ExpiresAt    time.Time `json:"-"` // Effective lifetime of the verified observation.
}

type entitlementResponse struct {
	UserID          string           `json:"user_id"`
	ClientID        string           `json:"client_id"`
	TitleID         string           `json:"title_id"`
	ServiceLabel    *int             `json:"service_label"`
	Expiration      time.Time        `json:"expiration"`
	Entitlements    []Entitlement    `json:"entitlements"`
	PrivateFeatures *PrivateFeatures `json:"private_features"`
}

type PrivateFeatures struct {
	MultiplayerAllowed bool      `json:"multiplayer_allowed"`
	Policy             string    `json:"policy"`
	ExpiresAt          time.Time `json:"expires_at"`
}

func (c *Client) ActiveEntitlements(ctx context.Context, access string) (Identity, []Entitlement, error) {
	who, err := c.Verify(ctx, access)
	if err != nil {
		return Identity{}, nil, err
	}
	rows, err := c.EntitlementsForVerifiedIdentity(ctx, access, who)
	return who, rows, err
}

// EntitlementsForVerifiedIdentity is used after the application binds Verify's
// subject to its authenticated game account, before reading ownership metadata.
// The provider independently enforces that same OAuth grant/title/service.
func (c *Client) EntitlementsForVerifiedIdentity(ctx context.Context, access string, who Identity) ([]Entitlement, error) {
	response, err := c.entitlementStateForVerifiedIdentity(ctx, access, who)
	if err != nil {
		return nil, err
	}
	if response.Entitlements == nil {
		return nil, errors.New("missing commercial entitlement list")
	}
	now := time.Now()
	var active []Entitlement
	seen := map[string]bool{}
	for _, row := range response.Entitlements {
		if row.ID == "" || len(row.ID) > 64 || seen[row.ID] {
			return nil, errors.New("invalid entitlement response")
		}
		seen[row.ID] = true
		if row.Type != "unified" || !row.Active || row.Consumable || row.ActiveDate > now.Unix() ||
			row.InactiveDate != nil && *row.InactiveDate <= now.Unix() {
			continue
		}
		row.ExpiresAt = response.Expiration
		if row.InactiveDate != nil && time.Unix(*row.InactiveDate, 0).Before(row.ExpiresAt) {
			row.ExpiresAt = time.Unix(*row.InactiveDate, 0).UTC()
		}
		active = append(active, row)
	}
	return active, nil
}

// A separately declared private network feature is not a commercial entitlement.
// Missing older-provider metadata denies it; all enclosing subject/title/service
// and OAuth expiry checks are shared with the ordinary entitlement request.
func (c *Client) PrivateFeaturesForVerifiedIdentity(ctx context.Context, access string, who Identity) (PrivateFeatures, error) {
	response, err := c.entitlementStateForVerifiedIdentity(ctx, access, who)
	if err != nil {
		return PrivateFeatures{}, err
	}
	feature := response.PrivateFeatures
	if feature == nil {
		return PrivateFeatures{}, nil
	}
	if feature.Policy != "authenticated-private-network" || !feature.ExpiresAt.After(time.Now()) ||
		feature.ExpiresAt.After(response.Expiration) {
		return PrivateFeatures{}, errors.New("invalid private feature decision")
	}
	return *feature, nil
}

func (c *Client) entitlementStateForVerifiedIdentity(ctx context.Context, access string, who Identity) (entitlementResponse, error) {
	query := url.Values{"title_id": {EntitlementTitle}, "service_label": {"0"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.origin+TokenPath+"/"+url.PathEscape(access)+"/entitlements?"+query.Encode(), nil)
	if err != nil {
		return entitlementResponse{}, errors.New("invalid entitlement request")
	}
	req.SetBasicAuth(ClientID, "")
	res, err := c.http.Do(req)
	if err != nil {
		return entitlementResponse{}, errors.New("entitlement provider unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return entitlementResponse{}, errors.New("entitlement provider rejected request")
	}
	const limit = 64 * 1024
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(body) > limit {
		return entitlementResponse{}, errors.New("invalid entitlement response")
	}
	var response entitlementResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return entitlementResponse{}, errors.New("invalid entitlement response")
	}
	now := time.Now()
	if response.UserID != who.UserID || response.ClientID != ClientID || response.TitleID != EntitlementTitle ||
		response.ServiceLabel == nil || *response.ServiceLabel != EntitlementServiceLabel || !response.Expiration.After(now) || response.Expiration.After(who.Expiry) ||
		len(response.Entitlements) > 512 {
		return entitlementResponse{}, errors.New("entitlement scope does not match verified OAuth grant")
	}
	return response, nil
}
