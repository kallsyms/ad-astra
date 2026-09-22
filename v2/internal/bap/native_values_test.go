package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func selectedNativeValues(t *testing.T, payload []byte) []int32 {
	t.Helper()
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list.Parents {
		for _, c := range p.Children {
			if c.Token != BAP7BTokenSelectedActivity {
				continue
			}
			spans, err := selectedFieldSpans(c.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !spans[12].Present {
				return nil
			}
			r := newBubbleReader(c.Body)
			r.Position = spans[12].Start + 1
			values := make([]int32, investment.NativeValueEntryCount)
			for i := range values {
				values[i] = int32(uint32(r.u(32)) ^ 0x80000000)
			}
			if r.err != nil || r.Position != spans[12].End {
				t.Fatal("scalar framing", r.err)
			}
			return values
		}
	}
	t.Fatal("missing selected resource")
	return nil
}

func TestNativeValuesMatchCaptureAndProjectOwnedFullAndSparseState(t *testing.T) {
	ctx := context.Background()
	s, err := db.Open(ctx, filepath.Join(t.TempDir(), "values.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	view, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	want := investment.DemoNativeValues(false)
	want[32], want[83], want[1000] = -1, 200, -2147483648
	if _, err := view.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{"native_values": want}); err != nil {
		t.Fatal(err)
	}
	var payloads [][]byte
	for _, tc := range []struct {
		name  string
		intro bool
	}{{DefaultCharacterInventoryFixtureName, false}, {"guardian-inventory", true}} {
		f, ok, err := LoadNamedResourceFixture(tc.name)
		if err != nil || !ok {
			t.Fatal(err)
		}
		if !slices.Equal(selectedNativeValues(t, f.Payload), investment.DemoNativeValues(tc.intro)) {
			t.Fatal("native scalar seed mismatch", tc.name)
		}
		payloads = append(payloads, f.Payload)
	}
	// A synthesized full snapshot may have no incoming scalar field. The
	// owned baseline must still initialize it, unlike a membership-only delta.
	full, err := ParseResourceListPayload(payloads[0])
	if err != nil {
		t.Fatal(err)
	}
	for pi := range full.Parents {
		for ci := range full.Parents[pi].Children {
			child := &full.Parents[pi].Children[ci]
			if child.Token != selectedCharacterSummaryChildToken {
				continue
			}
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			var w SchemaBitWriter
			for field, span := range spans {
				if field == 12 {
					w.WriteBit(false)
				} else {
					copySchemaBits(&w, child.Body, span.Start, span.End)
				}
			}
			child.Body = w.Bytes()
		}
	}
	withoutValues, err := full.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	payloads = append(payloads, withoutValues)
	_, list, err := BuildQuestProgressionBundle(QuestProgressionZavalaRestoration, 1)
	if err != nil {
		t.Fatal(err)
	}
	sparse, err := list.MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	payloads = append(payloads, sparse)
	for _, payload := range payloads {
		got, err := ProjectStoredProgression(ctx, view, "titan-light8", payload)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(selectedNativeValues(t, got), want) {
			t.Fatal("capture overwrote owned scalar state")
		}
		again, err := ProjectStoredProgression(ctx, view, "titan-light8", got)
		if err != nil || !bytes.Equal(got, again) {
			t.Fatal("scalar projection not idempotent", err)
		}
	}
	// Membership deltas are sparse even though they also contain field3.
	// Publishing inventory changes must not add the complete scalar array.
	inventory, err := BuildAPIInventoryUpdate(ctx, view, "titan-light8", 1)
	if err != nil {
		t.Fatal(err)
	}
	projected, err := ProjectStoredProgression(ctx, view, "titan-light8", inventory)
	if err != nil {
		t.Fatal(err)
	}
	if selectedNativeValues(t, projected) != nil {
		t.Fatal("membership-only update gained scalar values")
	}
	if _, err := view.UpdateCharacterProgression(ctx, "titan-light8", map[string]any{"native_values": nil}); err != nil {
		t.Fatal(err)
	}
	for _, payload := range payloads {
		got, err := ProjectStoredProgression(ctx, view, "titan-light8", payload)
		if err != nil {
			t.Fatal(err)
		}
		if selectedNativeValues(t, got) != nil {
			t.Fatal("absent scalar baseline inherited capture")
		}
	}
}
