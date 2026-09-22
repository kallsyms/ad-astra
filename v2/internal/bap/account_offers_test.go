package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func decodedAccountOffers(t *testing.T, body []byte, timestamp bool) []uint8 {
	t.Helper()
	spans, err := schemaFieldSpans(body, SchemaAccountInvestment)
	if err != nil || !spans[14].Present {
		t.Fatal("missing account offers", err)
	}
	r := newBubbleReader(body)
	r.Position = spans[14].Start + 1
	if present := r.bit(); present != timestamp {
		t.Fatal("unexpected offer timestamp presence", present)
	} else if present {
		r.u(64)
	}
	offers := make([]uint8, investment.AccountOfferEntryCount)
	for i := range offers {
		if !r.bit() {
			t.Fatalf("offer%d missing", i)
		}
		offers[i] = uint8(r.u(2))
	}
	if r.err != nil || r.Position != spans[14].End {
		t.Fatal("offer framing", r.err)
	}
	return offers
}

func TestAccountOfferSeedMatchesNativeAndProjectionUsesStoredValues(t *testing.T) {
	ctx := context.Background()
	s, err := db.Open(ctx, filepath.Join(t.TempDir(), "state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	view, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	want, err := view.UpdateAccountOffers(ctx, map[int]uint8{14: 0, 221: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		fixture string
		intro   bool
	}{{BootstrapResourceFixtureName, false}, {"guardian-bootstrap", true}} {
		fixture, ok, err := LoadNamedResourceFixture(tc.fixture)
		if err != nil || !ok {
			t.Fatal(tc.fixture, err)
		}
		list, err := ParseResourceListPayload(fixture.Payload)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range list.Parents {
			for _, c := range p.Children {
				if c.Token != accountSummaryChildToken {
					continue
				}
				found = true
				if !bytes.Equal(decodedAccountOffers(t, c.Body, true), investment.DemoAccountOffers(tc.intro)) {
					t.Fatal("native seed mismatch")
				}
			}
		}
		if !found {
			t.Fatal("missing native account")
		}
		got, err := projectStoredAccountInventory(ctx, view, fixture.Payload)
		if err != nil {
			t.Fatal(err)
		}
		list, err = ParseResourceListPayload(got)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list.Parents {
			for _, c := range p.Children {
				if c.Token == accountSummaryChildToken && !bytes.Equal(decodedAccountOffers(t, c.Body, false), want) {
					t.Fatal("stored offers overwritten by capture")
				}
			}
		}
		again, err := projectStoredAccountInventory(ctx, view, got)
		if err != nil || !bytes.Equal(got, again) {
			t.Fatal("offers not idempotent", err)
		}
	}
	// An incoming captured sparse offer refresh still cannot install values
	// other than the current account's trusted stored state.
	var w SchemaBitWriter
	for range 14 {
		w.WriteBit(false)
	}
	if err := writeStoredAccountOffers(&w, investment.DemoAccountOffers(false)); err != nil {
		t.Fatal(err)
	}
	for range 11 {
		w.WriteBit(false)
	}
	input, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: defaultAccountParentKey, Children: []ResourceChild{{Token: accountSummaryChildToken, Key: defaultAccountParentKey, Body: w.Bytes()}}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	got, err := projectStoredAccountInventory(ctx, view, input)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(got)
	if err != nil || !bytes.Equal(decodedAccountOffers(t, list.Parents[0].Children[0].Body, false), want) {
		t.Fatal("sparse offer replacement", err)
	}
}

func TestAbsentStoredOffersAreOmittedFromFullAndSparseAccountProjection(t *testing.T) {
	fixture, ok, err := LoadNamedResourceFixture(BootstrapResourceFixtureName)
	if err != nil || !ok {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(fixture.Payload)
	if err != nil {
		t.Fatal(err)
	}
	var full []byte
	for _, p := range list.Parents {
		for _, c := range p.Children {
			if c.Token == accountSummaryChildToken {
				full = c.Body
			}
		}
	}
	if full == nil {
		t.Fatal("missing native account")
	}
	var w SchemaBitWriter
	for range 14 {
		w.WriteBit(false)
	}
	if err := writeStoredAccountOffers(&w, investment.DemoAccountOffers(false)); err != nil {
		t.Fatal(err)
	}
	for range 11 {
		w.WriteBit(false)
	}
	for _, body := range [][]byte{full, w.Bytes()} {
		got, err := projectAccountPreferences(body, nil, make([]uint8, investment.AccountHistoryEntryCount), nil)
		if err != nil {
			t.Fatal(err)
		}
		spans, err := schemaFieldSpans(got, SchemaAccountInvestment)
		if err != nil || spans[14].Present {
			t.Fatal("absent trusted offers became a wire baseline", err)
		}
		again, err := projectAccountPreferences(got, nil, make([]uint8, investment.AccountHistoryEntryCount), nil)
		if err != nil || !bytes.Equal(again, got) {
			t.Fatal("absent offer projection not idempotent", err)
		}
	}
}
