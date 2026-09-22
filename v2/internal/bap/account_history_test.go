package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func decodedAccountHistory(t *testing.T, body []byte) []uint8 {
	t.Helper()
	spans, err := schemaFieldSpans(body, SchemaAccountInvestment)
	if err != nil || !spans[10].Present {
		t.Fatal("missing account history", err)
	}
	r := newBubbleReader(body)
	r.Position = spans[10].Start + 1
	history := make([]uint8, investment.AccountHistoryEntryCount)
	for i := range history {
		if !r.bit() {
			t.Fatalf("history%d missing", i)
		}
		history[i] = uint8(r.u(2))
	}
	if r.err != nil || r.Position != spans[10].End {
		t.Fatal("history framing", r.err)
	}
	return history
}

func TestAccountHistorySeedMatchesCompleteNativeBootstrap(t *testing.T) {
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
				if c.Token == accountSummaryChildToken {
					found = true
					if !bytes.Equal(decodedAccountHistory(t, c.Body), investment.DemoAccountHistory(tc.intro)) {
						t.Fatal("seed differs from full native account history", tc.fixture)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing native account")
		}
	}
}

func TestAccountHistoryProjectionUsesStoredScopeAndSurvivesSanitizer(t *testing.T) {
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
	want, err := view.UpdateAccountHistory(ctx, map[int]uint8{1: 0, 378: 3, 1981: 2})
	if err != nil {
		t.Fatal(err)
	}
	fixture, _, err := LoadNamedResourceFixture(BootstrapResourceFixtureName)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range [][]byte{fixture.Payload, mustAmandaBundle(t)} {
		got, err := projectStoredAccountInventory(ctx, view, input)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(got)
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
				if !bytes.Equal(decodedAccountHistory(t, c.Body), want) {
					t.Fatal("captured history leaked or stored history stripped")
				}
			}
		}
		if !found {
			t.Fatal("no account history projected")
		}
		again, err := projectStoredAccountInventory(ctx, view, got)
		if err != nil || !bytes.Equal(got, again) {
			t.Fatal("history projection not idempotent", err)
		}
	}
}

func mustAmandaBundle(t *testing.T) []byte {
	t.Helper()
	p, _, err := BuildQuestProgressionBundle(QuestProgressionInitial975BTo98B4, 1)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
