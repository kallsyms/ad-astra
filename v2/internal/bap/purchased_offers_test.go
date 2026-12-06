package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const syntheticOfferCredential = `{"access_token":"SYNTHETIC-PRIVATE-CREDENTIAL","id_token":"SYNTHETIC-ID"}`

func purchasedOffersBody(keys []uint32, credential []byte) []byte {
	var packed []byte
	for _, key := range keys {
		packed = binary.AppendUvarint(packed, uint64(key))
	}
	body := wire.NewEncoder()
	body.Bytes(2, packed)
	body.Bytes(3, credential)
	return body.BytesValue()
}

func runPurchasedOffersRequest(t *testing.T, session *Session, body []byte, requestContext uint32, writeError error) (outboundBatch, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- session.handleEncrypted(ctx, Plaintext{ID: MsgPurchasedOffersRequest, Context: requestContext, Payload: body})
	}()
	var batch outboundBatch
	select {
	case batch = <-session.outbound:
	case err := <-result:
		t.Fatal("valid purchased offers returned before publication", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if batch.done == nil {
		t.Fatal("native purchased offers did not wait for ordered update/ack write")
	}
	batch.done <- writeError
	select {
	case err := <-result:
		return batch, err
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	return outboundBatch{}, nil
}

func assertPurchasedOffersPublication(t *testing.T, batch outboundBatch, accountKey uint64, context uint32) (ResourceParent, []selectedFieldSpan) {
	t.Helper()
	if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList || batch.messages[1].msgID != MsgPurchasedOffersResponse ||
		batch.messages[1].context != context || !bytes.Equal(batch.messages[1].payload, []byte{0, 200}) {
		t.Fatal("purchased offers did not order one account delta before empty ordinary acknowledgement")
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil || len(list.Parents) != 1 {
		t.Fatal("invalid native offer resource", err)
	}
	parent := list.Parents[0]
	if parent.Type != ResourceParentInvestment || parent.Key != accountKey || parent.Flags != 0 || len(parent.Children) != 1 ||
		parent.Children[0].Token != orbisAccountChecksum || parent.Children[0].Key != accountKey {
		t.Fatal("offer refresh replaced or crossed an unrelated resource", parent)
	}
	fields := orbisInvestmentSpans(t, parent.Children[0].Body, SchemaAccountInvestment)
	for field, value := range fields {
		if value.Present != (field == 14) {
			t.Fatal("offer refresh modified another account field", field)
		}
	}
	if fields[14].Children[0].Present {
		t.Fatal("offer refresh invented a cache timestamp")
	}
	return parent, fields[14].Children[1].Children
}

func TestPurchasedOffersNativeRequestPublishesCurrentOwnedCacheAndRetries(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.server.PurchasedOffersAuthority = purchasedOffersAuthorityFunc(func(_ context.Context, account string, credential []byte) (db.PlatformOfferGrants, error) {
		if account != session.authenticatedAccountID || !bytes.Equal(credential, []byte(syntheticOfferCredential)) {
			t.Error("authority did not receive opaque credential and authenticated subject")
			return nil, errors.New("rejected")
		}
		return testOfferGrants(0xe010002e), nil
	})
	session.outbound = make(chan outboundBatch, 4)
	account, _, err := session.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	tracePath := filepath.Join(t.TempDir(), "offers.jsonl")
	tracer, err := NewFrameTracer(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	defer tracer.Close()
	session.server.Tracer, session.connIndex = tracer, 0
	keys := []uint32{0xe010002e, 0xe0000002, 0xe0000001}
	body := purchasedOffersBody(keys, []byte(syntheticOfferCredential))
	first, err := runPurchasedOffersRequest(t, session, body, 8, io.ErrClosedPipe)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed account publication was not reported", err)
	}
	parent, cache := assertPurchasedOffersPublication(t, first, accountKey, 8)
	for slot, value := range cache {
		owned := slot == 254
		denied := slot == 219 || slot == 220 || slot == 249
		if value.Present != (owned || denied) || owned && value.Value != 3 || denied && value.Value != 2 {
			t.Fatal("native cache crossed the source slot or bias contract", slot, value)
		}
	}
	// The failed write does not lose the positive report. An identical replay
	// publishes current state and a newer resource version, without more grants.
	second, err := runPurchasedOffersRequest(t, session, body, 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	retryParent, _ := assertPurchasedOffersPublication(t, second, accountKey, 9)
	if retryParent.Sequence <= parent.Sequence || !bytes.Equal(parent.Children[0].Body, retryParent.Children[0].Body) {
		t.Fatal("publication retry changed earned state or reused its resource version")
	}
	stored, err := session.server.Store.PlatformOffers(t.Context())
	if err != nil || !reflect.DeepEqual(stored, []uint32{0xe010002e}) {
		t.Fatal("live-shape offer report was not durably scoped", stored, err)
	}
	// Absence is not qualified as revocation. Keep the prior positive cache.
	if _, err := runPurchasedOffersRequest(t, session, purchasedOffersBody(nil, []byte(syntheticOfferCredential)), 10, nil); err != nil {
		t.Fatal(err)
	}
	if retained, err := session.server.Store.PlatformOffers(t.Context()); err != nil || !reflect.DeepEqual(retained, stored) {
		t.Fatal("empty report revoked a previously authorized purchase", err)
	}
	// A later full account publication must retain these current native facts.
	state, err := loadAccountInvestmentState(t.Context(), session.server.Store, account, 0)
	if err != nil {
		t.Fatal(err)
	}
	full, err := orbisAccountSubscription(t.Context(), session.server.Store, state, retryParent.Sequence+1)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(full)
	if err != nil {
		t.Fatal(err)
	}
	fields := orbisInvestmentSpans(t, list.Parents[0].Children[0].Body, SchemaAccountInvestment)
	if fields[14].Children[1].Children[254].Value != 3 {
		t.Fatal("login/current account refresh dropped platform ownership")
	}
	trace, err := os.ReadFile(tracePath)
	if err != nil || bytes.Contains(trace, []byte(syntheticOfferCredential)) || bytes.Contains(trace, []byte(hex.EncodeToString([]byte(syntheticOfferCredential)))) {
		t.Fatal("opaque purchased-offers credential reached a trace", err)
	}
	for _, line := range bytes.Split(bytes.TrimSpace(trace), []byte("\n")) {
		var frame traceFrame
		if err := json.Unmarshal(line, &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Direction == "client_to_server" && frame.ID == int(MsgPurchasedOffersRequest) {
			public, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := wire.Parse(public)
			if err != nil || len(parsed) != 1 || parsed[0].Number != 2 {
				t.Fatal("trace retained fields beyond public offer numbers", parsed, err)
			}
		}
	}
}

func TestPurchasedOffersRejectsMalformedUnknownAndForeignAuthority(t *testing.T) {
	known := purchasedOffersBody([]uint32{0xe010002e}, []byte(syntheticOfferCredential))
	duplicateField := append([]byte(nil), known...)
	extra := wire.NewEncoder()
	extra.Bytes(3, []byte(syntheticOfferCredential))
	duplicateField = append(duplicateField, extra.BytesValue()...)
	truncated := wire.NewEncoder()
	truncated.Bytes(2, []byte{0x80})
	truncated.Bytes(3, []byte(syntheticOfferCredential))
	overflow := wire.NewEncoder()
	overflow.Bytes(2, binary.AppendUvarint(nil, 0x100000000))
	overflow.Bytes(3, []byte(syntheticOfferCredential))
	oversized := make([]uint32, investment.OrbisPlatformOfferLimit+1)
	for index := range oversized {
		oversized[index] = 0xe010002e
	}
	for _, test := range []struct {
		name string
		body []byte
	}{
		{"duplicate key", purchasedOffersBody([]uint32{0xe010002e, 0xe010002e}, []byte(syntheticOfferCredential))},
		{"upsell is not purchase", purchasedOffersBody([]uint32{0xe0100032}, []byte(syntheticOfferCredential))},
		{"unknown offer", purchasedOffersBody([]uint32{0xffffffff}, []byte(syntheticOfferCredential))},
		{"oversized local list", purchasedOffersBody(oversized, []byte(syntheticOfferCredential))},
		{"duplicate credential", duplicateField}, {"truncated varint", truncated.BytesValue()}, {"u32 overflow", overflow.BytesValue()},
		{"empty credential", purchasedOffersBody([]uint32{0xe010002e}, nil)},
		{"oversized credential", purchasedOffersBody([]uint32{0xe010002e}, bytes.Repeat([]byte{'s'}, maxPurchasedOffersCredential+1))},
	} {
		t.Run(test.name, func(t *testing.T) {
			session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			session.server.clientBuild = bapwire.ClientBuildOrbis56578
			session.outbound = make(chan outboundBatch, 1)
			err := session.handleEncrypted(t.Context(), Plaintext{ID: MsgPurchasedOffersRequest, Context: 8, Payload: test.body})
			if err == nil || bytes.Contains([]byte(err.Error()), []byte("SYNTHETIC")) || len(session.outbound) != 0 {
				t.Fatal("invalid report was accepted, published or leaked", err)
			}
			if stored, err := session.server.Store.PlatformOffers(t.Context()); err != nil || stored != nil {
				t.Fatal("invalid input persisted native ownership", stored, err)
			}
			if len(purchasedOffersTracePayload(test.body)) != 0 {
				t.Fatal("invalid input was copied into a diagnostic trace")
			}
		})
	}
	for _, authority := range []string{"anonymous", "activity"} {
		t.Run(authority, func(t *testing.T) {
			session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			session.server.clientBuild = bapwire.ClientBuildOrbis56578
			if authority == "anonymous" {
				session.authenticatedAccountID = ""
			} else {
				session.role = "activity"
			}
			if err := session.handlePurchasedOffers(t.Context(), Plaintext{ID: MsgPurchasedOffersRequest, Payload: known}); err == nil {
				t.Fatal("foreign/anonymous authority accepted")
			}
		})
	}
}

type purchasedOffersAuthorityFunc func(context.Context, string, []byte) (db.PlatformOfferGrants, error)

func (verify purchasedOffersAuthorityFunc) AuthorizePurchasedOffers(ctx context.Context, account string, credential []byte) (db.PlatformOfferGrants, error) {
	return verify(ctx, account, credential)
}

func testOfferGrants(keys ...uint32) db.PlatformOfferGrants {
	grants := db.PlatformOfferGrants{}
	for _, key := range keys {
		grants[key] = time.Now().Add(time.Hour)
	}
	return grants
}

func TestPurchasedOffersAcknowledgementDoesNotImplyAuthorization(t *testing.T) {
	for _, test := range []struct {
		name      string
		authority PurchasedOffersAuthority
	}{
		{name: "no verifier"},
		{name: "missing provider list", authority: purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
			return nil, nil
		})},
		{name: "unqualified provider grant", authority: purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
			return testOfferGrants(0xffffffff), nil
		})},
		{name: "rejected credential", authority: purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
			return nil, errors.New(syntheticOfferCredential)
		})},
	} {
		t.Run(test.name, func(t *testing.T) {
			session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			session.server.clientBuild = bapwire.ClientBuildOrbis56578
			session.server.PurchasedOffersAuthority = test.authority
			session.outbound = make(chan outboundBatch, 1)
			body := purchasedOffersBody([]uint32{0xe010002e}, []byte(syntheticOfferCredential))
			if err := session.handleEncrypted(t.Context(), Plaintext{ID: MsgPurchasedOffersRequest, Context: 8, Payload: body}); err != nil {
				t.Fatal("provider result escaped ordinary protocol acknowledgement", err)
			}
			batch := <-session.outbound
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgPurchasedOffersResponse || !bytes.Equal(batch.messages[0].payload, []byte{0, 200}) {
				t.Fatal("unverified ownership published an account update")
			}
			if keys, err := session.server.Store.PlatformOffers(t.Context()); err != nil || keys != nil {
				t.Fatal("unverified ownership reached durable state", keys, err)
			}
		})
	}
}

func TestPurchasedOffersPublishesOnlyVerifiedReportedIntersection(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.server.PurchasedOffersAuthority = purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
		return testOfferGrants(0xe010002e), nil
	})
	session.outbound = make(chan outboundBatch, 1)
	body := purchasedOffersBody([]uint32{0xe0000001, 0xe0000002, 0xe010002e}, []byte(syntheticOfferCredential))
	batch, err := runPurchasedOffersRequest(t, session, body, 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	account, _, err := session.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	_, cache := assertPurchasedOffersPublication(t, batch, key, 8)
	for slot, value := range cache {
		denied := slot == 219 || slot == 220 || slot == 249
		if value.Present != (slot == 254 || denied) || slot == 254 && value.Value != 3 || denied && value.Value != 2 {
			t.Fatal("reported but unauthorized offer acquired ownership", slot, value)
		}
	}
}

func TestPurchasedOffersSeparatelyAuthorizedTTKProjectsAllSourceOperands(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.server.PurchasedOffersAuthority = purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
		return testOfferGrants(0xe010000c), nil
	})
	session.outbound = make(chan outboundBatch, 1)
	batch, err := runPurchasedOffersRequest(t, session, purchasedOffersBody([]uint32{0xe010000c}, []byte(syntheticOfferCredential)), 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	account, _, err := session.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	_, cache := assertPurchasedOffersPublication(t, batch, key, 8)
	for slot, field := range cache {
		owned := slot == 219 || slot == 220 || slot == 249
		if field.Present != (owned || slot == 254) || owned && field.Value != 3 || slot == 254 && field.Value != 2 {
			t.Fatal("separate TTK report lost or widened its three source flags", slot, field)
		}
	}
}

func TestPurchasedOffersRevocationAndProviderFailure(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.outbound = make(chan outboundBatch, 1)
	const roi = investment.OrbisRiseOfIronOffer
	report := purchasedOffersBody([]uint32{roi}, []byte(syntheticOfferCredential))
	grants := testOfferGrants(roi)
	var providerErr error
	session.server.PurchasedOffersAuthority = purchasedOffersAuthorityFunc(func(context.Context, string, []byte) (db.PlatformOfferGrants, error) {
		return grants, providerErr
	})
	refresh := func(want uint64) {
		t.Helper()
		batch, err := runPurchasedOffersRequest(t, session, report, 88, nil)
		if err != nil {
			t.Fatal(err)
		}
		entry := privateFeatureCache(t, batch)[254]
		if !entry.Present || entry.Value != want {
			t.Fatalf("Rise of Iron cache entry = %+v, want wire %d", entry, want)
		}
	}
	refresh(3)
	grants = nil
	providerErr = errors.New("provider unavailable")
	refresh(3)
	providerErr = nil
	grants = db.PlatformOfferGrants{}
	refresh(2)
	providerErr = errors.New("provider unavailable")
	refresh(2)
}

func TestPurchasedOffersClockRetiresExpiredGrant(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	session.server.clientBuild = bapwire.ClientBuildOrbis56578
	session.outbound = make(chan outboundBatch, 1)
	const roi = investment.OrbisRiseOfIronOffer
	expiredAt := time.Now().Add(-time.Second)
	if err := session.server.Store.ReconcilePlatformOffers(t.Context(), expiredAt.Add(-time.Hour), []uint32{roi}, db.PlatformOfferGrants{roi: expiredAt}); err != nil {
		t.Fatal(err)
	}
	session.commercialOfferClock.published([]uint32{roi}, expiredAt)
	done := make(chan error, 1)
	go func() { done <- session.publishOfferChanges(t.Context()) }()
	select {
	case batch := <-session.outbound:
		batch.done <- nil
		entry := privateFeatureCache(t, batch)[254]
		if !entry.Present || entry.Value != 2 {
			t.Fatal("idle client retained expired commercial grant", entry)
		}
	case err := <-done:
		t.Fatal("resource clock skipped expired grant", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for offer expiry")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := session.publishOfferChanges(t.Context()); err != nil || len(session.outbound) != 0 {
		t.Fatal("already-published expiry was replayed", err)
	}
}
