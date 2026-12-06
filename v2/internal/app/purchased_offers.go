package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
)

// These two label joins are independently qualified by the audited title-local
// provider fixtures, normal AppContent producer and installed purchase table.
// RoI never implies TTK. New grants also require a separate native report.
var qualifiedPlatformLabels = map[string]struct {
	key    uint32
	symbol string
}{
	"DESTINYRISEIRON1": {investment.OrbisRiseOfIronOffer, "purchase.entitlement_rise_of_iron"},
	"DESTINYTAKENKING": {investment.OrbisTakenKingOffer, "purchase.entitlement_r1_s4"},
}

type shadnetPurchasedOffersAuthority struct {
	client *shadnet.Client
	store  *db.Store
}

func (a *shadnetPurchasedOffersAuthority) AuthorizePrivateMultiplayer(ctx context.Context, accountID string, opaque []byte) (bap.PrivateMultiplayerDecision, error) {
	if a == nil || a.client == nil || a.store == nil || accountID == "" {
		return bap.PrivateMultiplayerDecision{}, errors.New("private feature authority unavailable")
	}
	var tokens shadnet.Tokens
	if len(opaque) == 0 || len(opaque) > 8192 || json.Unmarshal(opaque, &tokens) != nil || !strings.EqualFold(tokens.Type, "bearer") {
		return bap.PrivateMultiplayerDecision{}, errors.New("invalid platform credential")
	}
	who, err := a.client.Verify(ctx, tokens.Access)
	if err != nil {
		return bap.PrivateMultiplayerDecision{}, errors.New("private feature verification failed")
	}
	account, err := a.store.FindShadNetAccount(ctx, a.client.Issuer(), who.UserID)
	if err != nil || account.ID != accountID {
		return bap.PrivateMultiplayerDecision{}, errors.New("private feature subject does not own game account")
	}
	feature, err := a.client.PrivateFeaturesForVerifiedIdentity(ctx, tokens.Access, who)
	if err != nil {
		return bap.PrivateMultiplayerDecision{}, errors.New("private feature verification failed")
	}
	return bap.PrivateMultiplayerDecision{AccountID: accountID, TitleID: shadnet.EntitlementTitle,
		ServiceLabel: shadnet.EntitlementServiceLabel, Policy: feature.Policy,
		Allowed: feature.MultiplayerAllowed, ExpiresAt: feature.ExpiresAt}, nil
}

func (a *shadnetPurchasedOffersAuthority) AuthorizePurchasedOffers(ctx context.Context, accountID string, opaque []byte) (db.PlatformOfferGrants, error) {
	if a == nil || a.client == nil || a.store == nil || accountID == "" {
		return nil, errors.New("platform ownership authority unavailable")
	}
	var tokens shadnet.Tokens
	if len(opaque) == 0 || len(opaque) > 8192 || json.Unmarshal(opaque, &tokens) != nil || !strings.EqualFold(tokens.Type, "bearer") {
		return nil, errors.New("invalid platform credential")
	}
	who, err := a.client.Verify(ctx, tokens.Access)
	if err != nil {
		return nil, errors.New("platform ownership verification failed")
	}
	account, err := a.store.FindShadNetAccount(ctx, a.client.Issuer(), who.UserID)
	if err != nil || account.ID != accountID {
		return nil, errors.New("platform credential subject does not own game account")
	}
	entitlements, err := a.client.EntitlementsForVerifiedIdentity(ctx, tokens.Access, who)
	if err != nil {
		return nil, errors.New("platform ownership verification failed")
	}
	authorized := db.PlatformOfferGrants{}
	for _, row := range entitlements {
		join, known := qualifiedPlatformLabels[row.ID]
		if !known {
			continue
		}
		definition, qualified := investment.OrbisPlatformOffer(join.key)
		if !qualified || definition.Symbol != join.symbol {
			return nil, errors.New("platform purchase source is not qualified")
		}
		authorized[join.key] = row.ExpiresAt
	}
	return authorized, nil
}
