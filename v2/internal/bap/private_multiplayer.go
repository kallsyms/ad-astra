package bap

import (
	"bytes"
	"context"
	"slices"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const privateMultiplayerTitle = "CUSA00219"
const privateMultiplayerPolicy = "authenticated-private-network"

// PrivateMultiplayerDecision is an expiring provider feature decision, not a
// retail subscription or commercial purchase. The authority verifies the opaque
// credential against this same game account and the exact title/service.
type PrivateMultiplayerDecision struct {
	AccountID    string
	TitleID      string
	ServiceLabel int
	Policy       string
	Allowed      bool
	ExpiresAt    time.Time
}

type PrivateMultiplayerAuthority interface {
	AuthorizePrivateMultiplayer(context.Context, string, []byte) (PrivateMultiplayerDecision, error)
}

type privateMultiplayerState struct {
	account    string
	allowed    bool
	expires    time.Time
	known      bool
	dirty      bool
	generation uint64
}

func (s *Session) privateMultiplayerValue(now time.Time) *bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.privateMultiplayer
	if !state.known || state.account != s.authenticatedAccountID {
		return nil
	}
	allowed := state.allowed && state.expires.After(now)
	return &allowed
}

// Called under resourcePublishMu. Missing/denied/expired authority explicitly
// clears a previous feature. A native report is necessary, never sufficient.
func (s *Session) preparePrivateMultiplayer(ctx context.Context, account string, credential []byte, keys []uint32) (bool, uint64) {
	decision := PrivateMultiplayerDecision{}
	if authority, supported := s.server.PurchasedOffersAuthority.(PrivateMultiplayerAuthority); supported &&
		slices.Contains(keys, investment.OrbisPrivateMultiplayerOffer) {
		if verified, err := authority.AuthorizePrivateMultiplayer(ctx, account, bytes.Clone(credential)); err == nil {
			decision = verified
		}
	}
	allowed := decision.Allowed && decision.AccountID == account && account == s.authenticatedAccountID &&
		decision.TitleID == privateMultiplayerTitle && decision.ServiceLabel == 0 &&
		decision.Policy == privateMultiplayerPolicy && decision.ExpiresAt.After(time.Now())
	s.mu.Lock()
	defer s.mu.Unlock()
	s.privateMultiplayer.generation++
	s.privateMultiplayer.account = account
	s.privateMultiplayer.allowed = allowed
	s.privateMultiplayer.expires = decision.ExpiresAt
	s.privateMultiplayer.known = true
	s.privateMultiplayer.dirty = true
	return allowed, s.privateMultiplayer.generation
}

func (s *Session) privateMultiplayerWritten(generation uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.privateMultiplayer.generation == generation {
		s.privateMultiplayer.dirty = false
	}
}

// Normal resource clocks retire expired commercial grants and private features.
// A failed write leaves the prior publication state in place for retry.
func (s *Session) publishOfferChanges(ctx context.Context) error {
	if s.role != "main" || s.server == nil || s.server.Store == nil || s.server.clientBuild != bapwire.ClientBuildOrbis56578 {
		return nil
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	s.mu.Lock()
	state := &s.privateMultiplayer
	if state.known && state.allowed && !state.expires.After(time.Now()) {
		state.allowed = false
		state.generation++
		state.dirty = true
	}
	current := *state
	s.mu.Unlock()
	featureDirty := current.known && current.dirty && current.account == s.authenticatedAccountID
	if s.authenticatedAccountID == "" || !featureDirty && time.Now().Before(s.commercialOfferClock.nextCheck) {
		return nil
	}
	store, err := s.server.Store.WithAccount(ctx, s.authenticatedAccountID)
	if err != nil {
		return err
	}
	commercial, expiry, err := store.PlatformOfferCache(ctx)
	if err != nil {
		return err
	}
	if !featureDirty && slices.Equal(commercial, s.commercialOfferClock.keys) && (commercial == nil) == (s.commercialOfferClock.keys == nil) {
		s.commercialOfferClock.published(commercial, expiry)
		return nil
	}
	account, err := store.CurrentAccount(ctx)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	body, err := buildOrbisPurchasedOffersDelta(commercial, s.privateMultiplayerValue(time.Now()))
	if err != nil {
		return err
	}
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: key,
		Sequence: s.nextResourceSeqForParent(ctx, ResourceParentInvestment, key, 1),
		Children: []ResourceChild{{Token: orbisAccountChecksum, Key: key, Body: body}}}}}).MarshalPayload()
	if err != nil {
		return err
	}
	if err := s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)}); err != nil {
		return err
	}
	s.commercialOfferClock.published(commercial, expiry)
	if featureDirty {
		s.privateMultiplayerWritten(current.generation)
	}
	return nil
}
