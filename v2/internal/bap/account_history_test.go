package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture"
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
	t.Parallel()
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
					if !bytes.Equal(decodedAccountHistory(t, c.Body), testfixture.AccountHistory(tc.intro)) {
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
