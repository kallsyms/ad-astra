package bap

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestAccountUnknown60PreservesLegacyJSON(t *testing.T) {
	var state AccountInvestmentState
	if err := json.Unmarshal([]byte(`{"CharacterCapacity":3}`), &state); err != nil {
		t.Fatal(err)
	}
	if state.Unknown60 != 3 {
		t.Fatalf("legacy field decoded as %d", state.Unknown60)
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["CharacterCapacity"]) != "3" || fields["Unknown60"] != nil {
		t.Fatalf("legacy JSON spelling changed: %s", data)
	}
}

func TestOwnedResourceSnapshotsWithoutCaptures(t *testing.T) {
	ctx := context.Background()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "resources.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "snapshot-test", "1234", "New Guardian")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil || accountKey == defaultAccountParentKey {
		t.Fatal("account identity", err)
	}
	t.Chdir(t.TempDir())
	payload, err := fixtureAccountInvestmentResources(ctx, store, account, 0, 9)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Parents) != 1 || list.Parents[0].Key != accountKey || len(list.Parents[0].Children) != 1 {
		t.Fatal("fresh account unexpectedly has resources")
	}
	spans, err := scanSelectedSchemaState(newBubbleReader(list.Parents[0].Children[0].Body), SchemaAccountInvestment, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if !spans[2].Present || spans[2].Value != 3 {
		t.Fatal("native account field2 default changed")
	}
	if spans[0].Value != accountKey || spans[1].Children[0].Value != 0 || spans[3].Value != 0 || spans[5].Present {
		t.Fatal("fresh account inherited membership, selection or settings")
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter", Race: "awoken", Gender: "feminine", AppearanceJSON: `{"source":"test"}`})
	if err != nil {
		t.Fatal(err)
	}
	c := created.Character
	characterKey, _ := parseHexUint64(c.RuntimeKeyHex)
	// Empty ownership must clear every reference, rather than restoring starter
	// or demo possessions on a later snapshot.
	for _, item := range created.Items {
		if _, err := store.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	for _, destination := range []string{"earth", "moon", "mars", "venus", "reef"} {
		if _, err = store.UpdateCharacterProgression(ctx, c.ID, map[string]any{"last_destination": destination}); err != nil {
			t.Fatal(err)
		}
		payload, err = ProjectCharacterInventory(ctx, store, c.ID, 17)
		if err != nil {
			t.Fatal(destination, err)
		}
		list, err = ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		p := list.Parents[0]
		if p.Type != ResourceParentInvestment || p.Key != accountKey || p.Sequence != 17 || len(p.Children) != 2 {
			t.Fatalf("%s: stale instances %+v", destination, p)
		}
		selected := p.Children[1]
		if selected.Key != characterKey || selected.Token != BAP7BTokenSelectedActivity {
			t.Fatal("foreign selected character")
		}
		fields, err := selectedFieldSpans(selected.Body)
		if err != nil {
			t.Fatal("invalid selected schema", err)
		}
		if !fields[11].Present || fields[6].Present {
			t.Fatal("history missing or stale activity preparation installed")
		}
		_, refs, present, err := decodeSelectedReferencePrefix(selected.Body)
		if err != nil || !present {
			t.Fatal("membership", err)
		}
		for _, ref := range refs {
			if ref.Key != nil && *ref.Key != 0 {
				t.Fatal("deleted item resurrected")
			}
		}
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: c.ID, RuntimeKeyHex: "6000000012345678", RawBAPKind: 0x8825, Bucket: "heavy", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	delta, err := BuildAPIInventoryUpdate(ctx, store, c.ID, 23)
	if err != nil {
		t.Fatal(err)
	}
	list, err = ParseResourceListPayload(delta)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range list.Parents {
		if p.Key != accountKey {
			t.Fatal("API delta has foreign parent")
		}
		for _, child := range p.Children {
			if child.Token == runtimeItemChildToken && child.Key == 0x6000000012345678 {
				found = true
			}
			if child.Token == selectedCharacterSummaryChildToken {
				if child.Key != characterKey {
					t.Fatal("API membership lost current character")
				}
				fields, e := selectedFieldSpans(child.Body)
				if e != nil {
					t.Fatal(e)
				}
				if fields[6].Present || fields[7].Present {
					t.Fatal("inventory mutation reset activity")
				}
			}
		}
	}
	if !found {
		t.Fatal("new owned item omitted")
	}
	world, err := worldCharacterForBuild(ctx, store, c.ID, bapwire.ClientBuildPS3)
	if err != nil {
		t.Fatal(err)
	}
	if world.Key != characterKey || world.Token != BAP7BTokenCharacterState {
		t.Fatal("world identity")
	}
	if _, err := schemaFieldSpans(world.Body, SchemaWorldCharacter); err != nil {
		t.Fatal("world schema", err)
	}
}

func TestRetiredInventoryCaptureDiagnosticsRejected(t *testing.T) {
	for _, mode := range []string{"reef_tower_add_refs_selected_byte_3834", "moon_worldsgrave_revert_other", "reef_tower_selected_all_entries_7"} {
		if _, err := NormalizeDestinationProjectionMode(mode); err == nil {
			t.Fatalf("obsolete capture bisection accepted: %s", mode)
		}
	}
}

func fixtureAccountInvestmentResources(ctx context.Context, store *db.Store, account db.Account, selected uint64, sequence uint32) ([]byte, error) {
	return accountInvestmentForBuild(ctx, store, account, selected, sequence, bapwire.ClientBuildPS3)
}
