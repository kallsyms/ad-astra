package bap

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

type privateFeatureTestAuthority struct {
	decision func(string) PrivateMultiplayerDecision
}

func (a privateFeatureTestAuthority) AuthorizePurchasedOffers(context.Context, string, []byte, []uint32) ([]uint32, error) {
	return []uint32{0xe010002e}, nil
}

func (a privateFeatureTestAuthority) AuthorizePrivateMultiplayer(_ context.Context, account string, _ []byte) (PrivateMultiplayerDecision, error) {
	return a.decision(account), nil
}

func allowPrivateFeature(account string) PrivateMultiplayerDecision {
	return PrivateMultiplayerDecision{AccountID: account, TitleID: "CUSA00219", ServiceLabel: 0,
		Policy: "authenticated-private-network", Allowed: true, ExpiresAt: time.Now().Add(time.Hour)}
}

func privateFeatureCache(t *testing.T, batch outboundBatch) []selectedFieldSpan {
	t.Helper()
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil || len(list.Parents) != 1 || len(list.Parents[0].Children) != 1 {
		t.Fatal("invalid ordinary feature resource", err)
	}
	fields := orbisInvestmentSpans(t, list.Parents[0].Children[0].Body, SchemaAccountInvestment)
	for index, field := range fields {
		if field.Present != (index == 14) {
			t.Fatal("private feature changed another account field", index)
		}
	}
	return fields[14].Children[1].Children
}

func TestPrivateMultiplayerUsesCurrentProviderAndNativeReportWithoutCommercialGrant(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.server.PurchasedOffersAuthority = privateFeatureTestAuthority{decision: allowPrivateFeature}
	session.outbound = make(chan outboundBatch, 4)
	body := purchasedOffersBody([]uint32{0xe0000002, 0xe010002e}, []byte(syntheticOfferCredential))
	batch, err := runPurchasedOffersRequest(t, session, body, 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	cache := privateFeatureCache(t, batch)
	for slot, entry := range cache {
		present := slot == 12 || slot == 254
		if entry.Present != present || present && entry.Value != 3 {
			t.Fatal("private multiplayer widened its source projection", slot, entry)
		}
	}
	keys, err := session.server.Store.PlatformOffers(t.Context(), bapwire.ClientBuildOrbis56578)
	if err != nil || !reflect.DeepEqual(keys, []uint32{0xe010002e}) {
		t.Fatal("expiring feature became a commercial grant", keys, err)
	}
	if baseline, err := session.server.Store.AccountOffers(t.Context()); err != nil || baseline != nil {
		t.Fatal("private feature fabricated a legacy baseline", err)
	}
	other := newPeerPublicationSession(t, NewRegistry(), nil, t.Name()+"other")
	if other.privateMultiplayerValue(time.Now()) != nil {
		t.Fatal("another session inherited a feature lease")
	}
	// A new affirmative provider response is insufficient without the actual
	// paid-tier key, and explicitly retires the previous native true value.
	batch, err = runPurchasedOffersRequest(t, session,
		purchasedOffersBody([]uint32{0xe010002e}, []byte(syntheticOfferCredential)), 9, nil)
	if err != nil || privateFeatureCache(t, batch)[12].Value != 2 {
		t.Fatal("missing native report retained a feature", err)
	}
}

func TestPrivateMultiplayerSurvivesNormalFullCharacterPublication(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.server.PurchasedOffersAuthority = privateFeatureTestAuthority{decision: allowPrivateFeature}
	session.outbound = make(chan outboundBatch, 4)
	if _, err := runPurchasedOffersRequest(t, session,
		purchasedOffersBody([]uint32{0xe0000002, 0xe010002e}, []byte(syntheticOfferCredential)), 8, nil); err != nil {
		t.Fatal(err)
	}
	for _, expire := range []bool{false, true} {
		if expire {
			session.mu.Lock()
			session.privateMultiplayer.expires = time.Now().Add(-time.Second)
			session.mu.Unlock()
		}
		if err := session.pushInitialCharacterInventory(t.Context()); err != nil {
			t.Fatal(err)
		}
		batch := <-session.outbound
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != orbisAccountChecksum {
					continue
				}
				found = true
				fields := orbisInvestmentSpans(t, child.Body, SchemaAccountInvestment)
				entry := fields[14].Children[1].Children[12]
				want := uint64(3)
				if expire {
					want = 2
				}
				if !entry.Present || entry.Value != want {
					t.Fatal("normal full character selection lost its current feature", entry, expire)
				}
			}
		}
		if !found {
			t.Fatal("normal inventory publisher omitted the native account")
		}
	}
}

func TestPrivateMultiplayerRejectsWrongScopeExpiredAndDeniedDecisions(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*PrivateMultiplayerDecision)
	}{
		{"account", func(d *PrivateMultiplayerDecision) { d.AccountID = "other" }},
		{"title", func(d *PrivateMultiplayerDecision) { d.TitleID = "CUSA05042" }},
		{"service", func(d *PrivateMultiplayerDecision) { d.ServiceLabel = 1 }},
		{"policy", func(d *PrivateMultiplayerDecision) { d.Policy = "retail-subscription" }},
		{"expired", func(d *PrivateMultiplayerDecision) { d.ExpiresAt = time.Now().Add(-time.Second) }},
		{"denied", func(d *PrivateMultiplayerDecision) { d.Allowed = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			session.server.clientBuild = bapwire.ClientBuildOrbis56578
			session.server.PurchasedOffersAuthority = privateFeatureTestAuthority{decision: func(account string) PrivateMultiplayerDecision {
				d := allowPrivateFeature(account)
				test.change(&d)
				return d
			}}
			session.outbound = make(chan outboundBatch, 1)
			batch, err := runPurchasedOffersRequest(t, session,
				purchasedOffersBody([]uint32{0xe0000002, 0xe010002e}, []byte(syntheticOfferCredential)), 8, nil)
			if err != nil || privateFeatureCache(t, batch)[12].Value != 2 {
				t.Fatal("unqualified feature acquired native paid tier", err)
			}
		})
	}
}

func TestPrivateMultiplayerExpiryRevocationAndFailedWriteRetry(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	allowed := true
	session.server.PurchasedOffersAuthority = privateFeatureTestAuthority{decision: func(account string) PrivateMultiplayerDecision {
		d := allowPrivateFeature(account)
		d.Allowed = allowed
		return d
	}}
	session.outbound = make(chan outboundBatch, 4)
	body := purchasedOffersBody([]uint32{0xe0000002, 0xe010002e}, []byte(syntheticOfferCredential))
	for _, value := range []bool{true, false, true} {
		allowed = value
		batch, err := runPurchasedOffersRequest(t, session, body, 8, nil)
		want := uint64(2)
		if value {
			want = 3
		}
		if err != nil || privateFeatureCache(t, batch)[12].Value != want {
			t.Fatal("normal provider refresh lost permission/revocation", value, err)
		}
	}
	session.mu.Lock()
	session.privateMultiplayer.expires = time.Now().Add(-time.Second)
	session.mu.Unlock()
	for attempt := 0; attempt < 2; attempt++ {
		done := make(chan error, 1)
		go func() { done <- session.publishPrivateMultiplayerExpiry(t.Context()) }()
		batch := <-session.outbound
		if len(batch.messages) != 1 || privateFeatureCache(t, batch)[12].Value != 2 {
			t.Fatal("expiry did not write explicit native false")
		}
		var failure error
		if attempt == 0 {
			failure = io.ErrClosedPipe
		}
		batch.done <- failure
		if err := <-done; !errors.Is(err, failure) {
			t.Fatal("feature write result was not retained", err)
		}
	}
	if err := session.publishPrivateMultiplayerExpiry(t.Context()); err != nil || len(session.outbound) != 0 {
		t.Fatal("completed feature expiry wrote another change", err)
	}
	if value := session.privateMultiplayerValue(time.Now()); value == nil || *value {
		t.Fatal("expired feature remained available to full account projection")
	}
}
