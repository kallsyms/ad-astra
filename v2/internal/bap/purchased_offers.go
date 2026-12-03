package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const maxPurchasedOffersCredential = 8192

// PurchasedOffersAuthority verifies the opaque platform credential against the
// already authenticated game account and returns only independently authorized,
// reported offer keys. Provider implementations must not log the credential.
// A nil authority never grants or records platform ownership.
type PurchasedOffersAuthority interface {
	AuthorizePurchasedOffers(context.Context, string, []byte, []uint32) ([]uint32, error)
}

type purchasedOffersRequest struct {
	keys       []uint32
	credential []byte
}

// Build56578 sends one packed uint32 field2 and an opaque credential in field3.
// Bounds/duplicate rejection are server validation policy. The opaque credential
// is retained only for the authority callback, never durable state or logs.
func parsePurchasedOffersRequest(body []byte) (purchasedOffersRequest, error) {
	invalid := func() (purchasedOffersRequest, error) {
		return purchasedOffersRequest{}, fmt.Errorf("invalid purchased offers request")
	}
	if len(body) > maxPurchasedOffersCredential+investment.OrbisPlatformOfferLimit*5+32 {
		return invalid()
	}
	fields, err := wire.Parse(body)
	if err != nil {
		return invalid()
	}
	request := purchasedOffersRequest{keys: []uint32{}}
	seenFields := map[int]bool{}
	seenKeys := map[uint32]bool{}
	for _, field := range fields {
		if seenFields[field.Number] || field.Type != wire.TypeBytes {
			return invalid()
		}
		seenFields[field.Number] = true
		switch field.Number {
		case 2:
			packed := field.Bytes
			for len(packed) != 0 {
				value, width := binary.Uvarint(packed)
				if width <= 0 || width > 5 || value > 0xffffffff || len(request.keys) >= investment.OrbisPlatformOfferLimit {
					return invalid()
				}
				key := uint32(value)
				if _, known := investment.OrbisPlatformOffer(key); !known || seenKeys[key] {
					return invalid()
				}
				seenKeys[key] = true
				request.keys = append(request.keys, key)
				packed = packed[width:]
			}
		case 3:
			if len(field.Bytes) == 0 || len(field.Bytes) > maxPurchasedOffersCredential {
				return invalid()
			}
			request.credential = field.Bytes
		default:
			return invalid()
		}
	}
	if !seenFields[3] {
		return invalid()
	}
	return request, nil
}

func (s *Session) handlePurchasedOffers(ctx context.Context, plain Plaintext) error {
	// Legacy clients retain their existing opaque acknowledgement path.
	if s.server == nil || s.server.clientBuild != bapwire.ClientBuildOrbis56578 {
		return s.sendEncryptedStatus(ctx, MsgPurchasedOffersResponse, plain.Context, StatusOK)
	}
	if s.role != "main" || s.authenticatedAccountID == "" || s.server.Store == nil {
		return fmt.Errorf("purchased offers require an authenticated primary account")
	}
	request, err := parsePurchasedOffersRequest(plain.Payload)
	if err != nil {
		return err
	}
	store, err := s.server.Store.WithAccount(ctx, s.authenticatedAccountID)
	if err != nil {
		return err
	}
	account, err := store.CurrentAccount(ctx)
	if err != nil || account.ID != s.authenticatedAccountID {
		return fmt.Errorf("purchased offer account unavailable")
	}
	if s.server.PurchasedOffersAuthority == nil {
		return s.sendEncryptedStatus(ctx, MsgPurchasedOffersResponse, plain.Context, StatusOK)
	}
	approved, authorizationErr := s.server.PurchasedOffersAuthority.AuthorizePurchasedOffers(ctx, account.ID,
		bytes.Clone(request.credential), slices.Clone(request.keys))
	// The ordinary response acknowledges the completed refresh operation. It
	// does not itself grant ownership. Errors from provider code are private:
	// do not log or propagate a URL/token-bearing error to generic logging.
	if authorizationErr != nil {
		approved = nil
	}
	if len(approved) > len(request.keys) {
		return s.sendEncryptedStatus(ctx, MsgPurchasedOffersResponse, plain.Context, StatusOK)
	}
	seen := map[uint32]bool{}
	commercial := make([]uint32, 0, len(approved))
	for _, key := range approved {
		if _, known := investment.OrbisPlatformOffer(key); !known || seen[key] || !slices.Contains(request.keys, key) {
			return s.sendEncryptedStatus(ctx, MsgPurchasedOffersResponse, plain.Context, StatusOK)
		}
		seen[key] = true
		if !investment.OrbisSessionFeatureOffer(key) {
			commercial = append(commercial, key)
		}
	}
	_, featureAuthority := s.server.PurchasedOffersAuthority.(PrivateMultiplayerAuthority)
	s.mu.Lock()
	featureKnown := s.privateMultiplayer.known
	s.mu.Unlock()
	if len(commercial) == 0 && !featureAuthority && !featureKnown {
		return s.sendEncryptedStatus(ctx, MsgPurchasedOffersResponse, plain.Context, StatusOK)
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	s.resourcePublishMu.Lock()
	defer s.resourcePublishMu.Unlock()
	var feature *bool
	var featureGeneration uint64
	if featureAuthority || featureKnown {
		allowed, generation := s.preparePrivateMultiplayer(ctx, account.ID, request.credential, request.keys)
		feature, featureGeneration = &allowed, generation
	}
	keys, _, err := store.RecordPlatformOffers(ctx, bapwire.ClientBuildOrbis56578, commercial)
	if err != nil {
		return err
	}
	legacy, err := store.AccountOffers(ctx)
	if err != nil {
		return err
	}
	body, err := buildOrbisPurchasedOffersDelta(legacy, keys, feature)
	if err != nil {
		return err
	}
	sequence := s.nextResourceSeqForParent(ctx, ResourceParentInvestment, key, 1)
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: key, Sequence: sequence,
		Children: []ResourceChild{{Token: orbisAccountChecksum, Key: key, Body: body}}}}}).MarshalPayload()
	if err != nil {
		return err
	}
	// A replay republishes current state after a failed/disconnected write.
	// One ordered batch keeps the ordinary empty success behind its update.
	if err := s.enqueueBatchAndWait(ctx, []outboundMessage{
		outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload),
		outboundEncryptedMessage(MsgPurchasedOffersResponse, plain.Context, []byte{0, StatusOK}),
	}); err != nil {
		return err
	}
	if feature != nil {
		s.privateMultiplayerWritten(featureGeneration)
	}
	return nil
}

func buildOrbisPurchasedOffersDelta(legacy []uint8, keys []uint32, feature ...*bool) ([]byte, error) {
	var writer SchemaBitWriter
	for field := range orbisAccountFields {
		if field == 14 {
			if err := writeOrbisAccountOffers(&writer, legacy, keys, feature...); err != nil {
				return nil, err
			}
		} else {
			writer.WriteBit(false)
		}
	}
	return writer.Bytes(), nil
}

// Preserve only independently recognized public offer numbers in diagnostic
// traces. A malformed envelope is omitted entirely; field3 is never copied.
func purchasedOffersTracePayload(body []byte) []byte {
	request, err := parsePurchasedOffersRequest(body)
	if err != nil {
		return nil
	}
	var packed []byte
	for _, key := range request.keys {
		packed = binary.AppendUvarint(packed, uint64(key))
	}
	out := wire.NewEncoder()
	out.Bytes(2, packed)
	return out.BytesValue()
}
