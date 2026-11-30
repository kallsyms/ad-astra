package bap

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func newQuestMutationTestStore(t *testing.T, ctx context.Context) (*db.Store, db.Account, db.Character) {
	t.Helper()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "quests.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, err := store.ResolveRPCNAccount(ctx, "quest-tests", "player", "Player")
	if err != nil {
		t.Fatal(err)
	}
	store, err = store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	return store, account, created.Character
}

func TestQuestProjectionRefusesLiveOrNonItemRetirement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "projection.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store, err = store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil || len(items) == 0 {
		t.Fatal("missing owned inventory fixture", err)
	}
	for _, key := range []string{items[0].RuntimeKeyHex, account.ParentKeyHex, "not-an-item"} {
		if payload, err := BuildQuestInventoryUpdate(ctx, store, character.ID, 7, []string{key}, false); err == nil || payload != nil {
			t.Fatal("unsafe item deletion was projected", key, err)
		}
	}
	if _, err := store.ItemByRuntimeKey(ctx, items[0].RuntimeKeyHex); err != nil {
		t.Fatal("read-only guard changed owned inventory", err)
	}
}

func TestQuestProjectionUsesCurrentQualifiedNativeAndAccountState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "native-state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store, err = store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"native_values": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildQuestInventoryUpdate(ctx, store, character.ID, 8, nil, true); err == nil {
		t.Fatal("quest delta inferred an absent native-values baseline")
	}
	values := investment.DemoNativeValues(false)
	values[32], values[999] = -1, 1234567
	if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"native_values": values}); err != nil {
		t.Fatal(err)
	}
	accountHistory, err := store.UpdateAccountHistory(ctx, map[int]uint8{860: 3})
	if err != nil {
		t.Fatal(err)
	}
	offers, err := store.UpdateAccountOffers(ctx, map[int]uint8{144: 3, 255: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, publish := range []bool{false, true} {
		payload, err := BuildQuestInventoryUpdate(ctx, store, character.ID, 9, nil, publish)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		nativeFound, accountFound, offersFound := false, false, false
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				switch child.Token {
				case selectedCharacterSummaryChildToken:
					spans, err := selectedFieldSpans(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					if !spans[12].Present {
						continue
					}
					nativeFound = true
					reader := newBubbleReader(child.Body)
					reader.Position = spans[12].Start
					if !reader.bit() {
						t.Fatal("native array missing")
					}
					for slot, expected := range values {
						if value := int32(uint32(reader.u(32)) ^ 0x80000000); value != expected {
							t.Fatalf("native slot%d restored stale value%d, want%d", slot, value, expected)
						}
					}
					if reader.err != nil {
						t.Fatal(reader.err)
					}
				case accountSummaryChildToken:
					spans, err := schemaFieldSpans(child.Body, SchemaAccountInvestment)
					if err != nil {
						t.Fatal(err)
					}
					if spans[14].Present {
						offersFound = true
						for field, span := range spans {
							if field != 14 && span.Present {
								t.Fatalf("account offer delta replayed field%d", field)
							}
						}
						reader := newBubbleReader(child.Body)
						reader.Position = spans[14].Start
						if !reader.bit() || reader.bit() {
							t.Fatal("offer delta omitted current state or invented a refresh timestamp")
						}
						for slot, expected := range offers {
							if !reader.bit() || uint8(reader.u(2)) != expected {
								t.Fatalf("account offer slot%d differs from stored truth", slot)
							}
						}
						if reader.err != nil {
							t.Fatal(reader.err)
						}
					}
					if !spans[10].Present {
						continue
					}
					accountFound = true
					for field, span := range spans {
						if field != 10 && span.Present {
							t.Fatalf("account history delta replayed field%d", field)
						}
					}
					reader := newBubbleReader(child.Body)
					reader.Position = spans[10].Start
					if !reader.bit() {
						t.Fatal("account history missing")
					}
					for slot, expected := range accountHistory {
						if !reader.bit() || uint8(reader.u(2)) != expected {
							t.Fatalf("account history slot%d differs from stored truth", slot)
						}
					}
					if reader.err != nil {
						t.Fatal(reader.err)
					}
				}
			}
		}
		if nativeFound != publish || !accountFound || !offersFound {
			t.Fatal("qualified state publication mismatch", nativeFound, accountFound, offersFound, publish)
		}
	}
}
