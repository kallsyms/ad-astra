package bap

import (
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func orbisInvestmentSpans(t *testing.T, body []byte, schema uint32) []selectedFieldSpan {
	t.Helper()
	r := newBubbleReader(body)
	r.build = bapwire.ClientBuildOrbis56578
	spans, err := scanSelectedSchemaState(r, schema, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := storyPadding(r, len(body)); err != nil {
		t.Fatal(err)
	}
	return spans
}

func TestOrbisQuestItemUsesNativeObjectiveFieldsAndDefinitionIndex(t *testing.T) {
	steps := investment.ROICampaignQuestSteps()
	for _, index := range []int{0, 7, 12} {
		step := steps[index]
		item := db.Item{PublicHash: int64(step.Item.Hash), RawBAPKind: int(step.Item.RawKind)}
		state := RuntimeItemState{Key: 0x6000000012345678, MetadataState: 1}
		state.Objectives[0] = step.Objective.Target
		raw := uint16(step.NativeIndex) ^ 0x8000
		body, err := orbisRuntimeItemBody(item, state, raw)
		if err != nil {
			t.Fatal(err)
		}
		spans := orbisInvestmentSpans(t, body, 0x80801732)
		if len(spans) != 8 || !spans[3].Present || spans[3].Value != uint64(raw) || spans[4].Present || spans[5].Present || !spans[6].Present || !spans[7].Present {
			t.Fatalf("native runtime item fields for %d: %+v", step.Item.Hash, spans)
		}
		r := newBubbleReader(body)
		r.Position = spans[6].Start + 1
		for slot := range 8 {
			want := int16(-1)
			if slot == 0 {
				want = step.Objective.Selector
			}
			if got := int16(uint16(r.u(16)) ^ 0x8000); got != want {
				t.Fatalf("native item %d selector %d = %d, want %d", step.Item.Hash, slot, got, want)
			}
		}
		r.Position = spans[7].Start + 1
		for _, want := range state.Objectives {
			if got := int32(uint32(r.u(32)) ^ 0x80000000); got != want {
				t.Fatalf("native item %d objective = %d, want %d", step.Item.Hash, got, want)
			}
		}
	}
	// A shared public item without a reconstructed native quest definition must
	// not inherit a legacy selector vector from its persisted canonical kind.
	body, err := orbisRuntimeItemBody(db.Item{PublicHash: 1}, RuntimeItemState{Key: 1}, 0x8000)
	if err != nil {
		t.Fatal(err)
	}
	spans := orbisInvestmentSpans(t, body, 0x80801732)
	if spans[6].Present || spans[7].Present {
		t.Fatal("unknown native quest acquired legacy objective fields")
	}
}

func TestOrbisQuestInventoryUsesOwnedNativeResourcesAndRetirementGuard(t *testing.T) {
	store, account, character := newQuestMutationTestStore(t, t.Context())
	payload, err := BuildQuestInventoryUpdateForBuild(t.Context(), store, character.ID, 18, []string{"6000000012345678", "6000000012345678"}, false, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil || len(list.Parents) != 1 || list.Parents[0].Sequence != 18 {
		t.Fatal("invalid native mutation envelope", err)
	}
	parent := list.Parents[0]
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	if parent.Key != accountKey || parent.Type != ResourceParentInvestment {
		t.Fatal("native mutation has a different owner")
	}
	if len(parent.Children) < 2 || parent.Children[0].Token != orbisItemChecksum || parent.Children[0].Key != 0x6000000012345678 || len(parent.Children[0].Body) != 0 {
		t.Fatal("native retirement was omitted, duplicated or used a legacy resource")
	}
	profileCount := 0
	for _, child := range parent.Children[1:] {
		switch child.Token {
		case orbisProfileChecksum:
			profileCount++
			spans := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)
			if spans[6].Present || spans[7].Present || spans[12].Present {
				t.Fatal("inventory mutation changed participation or invented native scalar state")
			}
		case orbisItemChecksum:
			orbisInvestmentSpans(t, child.Body, 0x80801732)
		default:
			t.Fatalf("native mutation contains unsupported resource %08x", child.Token)
		}
	}
	if profileCount != 1 {
		t.Fatal("native mutation must contain its owned selected profile")
	}
	items, err := store.ItemsForCharacter(t.Context(), character.ID)
	if err != nil || len(items) == 0 {
		t.Fatal("missing owned item fixture", err)
	}
	for _, key := range []string{items[0].RuntimeKeyHex, account.ParentKeyHex, "invalid"} {
		if _, err := BuildQuestInventoryUpdateForBuild(t.Context(), store, character.ID, 19, []string{key}, false, bapwire.ClientBuildOrbis56578); err == nil {
			t.Fatalf("native mutation retired live or invalid item %s", key)
		}
	}
}

func TestOrbisQuestScalarPublicationRequiresOwnBaseline(t *testing.T) {
	store, _, character := newQuestMutationTestStore(t, t.Context())
	legacy := make([]int32, 1024)
	legacy[159] = 1400
	if _, err := store.UpdateCharacterProgression(t.Context(), character.ID, map[string]any{"native_values": legacy}); err != nil {
		t.Fatal(err)
	}
	payload, err := BuildQuestInventoryUpdateForBuild(t.Context(), store, character.ID, 20, []string{"6000000012345678"}, true, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal("legacy scalar receipt suppressed committed native inventory delivery", err)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	if list.Parents[0].Children[0].Token != orbisItemChecksum || len(list.Parents[0].Children[0].Body) != 0 {
		t.Fatal("legacy scalar receipt suppressed native item retirement")
	}
	for _, child := range list.Parents[0].Children {
		if child.Token == orbisProfileChecksum && orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)[12].Present {
			t.Fatal("Orbis scalar mutation published a PS3 baseline")
		}
	}
	values := make([]int32, 1024)
	values[32], values[159], values[999] = -7, 100, 1234567
	if _, err := store.UpdateCharacterProgression(t.Context(), character.ID, map[string]any{"orbis_native_values": values}); err != nil {
		t.Fatal(err)
	}
	payload, err = BuildQuestInventoryUpdateForBuild(t.Context(), store, character.ID, 21, nil, true, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	list, err = ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, child := range list.Parents[0].Children {
		if child.Token != orbisProfileChecksum {
			continue
		}
		spans := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)
		if !spans[12].Present {
			t.Fatal("qualified native scalar vector omitted")
		}
		r := newBubbleReader(child.Body)
		r.Position = spans[12].Start + 1
		for slot, want := range values {
			if got := int32(uint32(r.u(32)) ^ 0x80000000); got != want {
				t.Fatalf("native scalar slot %d = %d, want %d", slot, got, want)
			}
		}
	}
	stored, err := store.Character(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stored.ProgressionJSON), &profile); err != nil || profile["native_values"] == nil {
		t.Fatal("native publication changed canonical PS3 progression", err)
	}
}

func TestOrbisBaseGameOfferUsesVerifiedSparseNativeSlot(t *testing.T) {
	for _, value := range []uint8{0, 1, 2, 3} {
		legacy := make([]uint8, investment.AccountOfferEntryCount)
		// Paid expansion caches are deliberately set here as a negative control:
		// this projector only knows the independently verified base-game mapping.
		legacy[16], legacy[222], legacy[223], legacy[248] = value, 3, 3, 3
		payload, err := orbisAccountSubscription(t.Context(), nil, AccountInvestmentState{Key: 1, Offers: legacy}, 7)
		if err != nil {
			t.Fatal(err)
		}
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		root := orbisInvestmentSpans(t, list.Parents[0].Children[0].Body, SchemaAccountInvestment)
		if len(root) != 25 || !root[14].Present || root[14].Children[0].Present {
			t.Fatal("native offer cache has wrong account shape or an invented timestamp")
		}
		cache := root[14].Children[1].Children
		if len(cache) != 512 {
			t.Fatal("native offer cache used legacy capacity")
		}
		for slot, field := range cache {
			if field.Present != (slot == 13) || slot == 13 && field.Value != uint64(value) {
				t.Fatalf("native offer slot %d changed unqualified data: %+v", slot, field)
			}
		}
	}
	var writer SchemaBitWriter
	if err := writeOrbisBaseGameOffer(&writer, nil); err != nil || writer.BitLen() != 1 || writer.Bytes()[0] != 0 {
		t.Fatal("absent offer baseline was synthesized", err)
	}
}

func TestPS3InventoryRefusesOrbisOnlyDefinitions(t *testing.T) {
	step := investment.ROICampaignQuestSteps()[0]
	for _, item := range []db.Item{
		{PublicHash: int64(step.Item.Hash), RawBAPKind: int(step.Item.RawKind)},
		{RawBAPKind: int(step.Item.RawKind)},
		{PublicHash: 1, RawBAPKind: 0x8e0e},
	} {
		if err := validatePS3InventoryItems([]db.Item{item}); err == nil {
			t.Fatalf("unverified item entered PS3 inventory: %+v", item)
		}
	}
}

func TestOrbisInventoryWorldBaselineUsesNativeReceipt(t *testing.T) {
	store, account, character := newQuestMutationTestStore(t, t.Context())
	session := &Session{role: "main", server: &Server{clientBuild: bapwire.ClientBuildOrbis56578, Store: store}}
	child, err := session.inventoryWorldUpdate(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.Token != orbisWorldCharacterChecksum {
		t.Fatal("native inventory refresh emitted legacy gameplay resource")
	}
	orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)
	parentKey, _ := parseHexUint64(account.ParentKeyHex)
	key := missionWorldLevelKey{parentKey, child.Key}
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Children: []ResourceChild{child}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	session.observePublishedMissionLevels(payload)
	if level, known := session.publishedMissionLevel(key); !known || level != character.Level {
		t.Fatal("native receipt did not establish the owned mission level", level, known)
	}
	legacy := &Session{role: "main"}
	legacy.observePublishedMissionLevels(payload)
	if _, known := legacy.publishedMissionLevel(key); known {
		t.Fatal("PS3 observer accepted a native gameplay resource")
	}
}

func TestOrbisBaseSubclassPublishesQualifiedOwnedTalents(t *testing.T) {
	for _, test := range []struct {
		hash        uint32
		grid        int
		progression int
	}{
		{2962927168, 130, 106}, {1716862031, 131, 107},
		{2455559914, 132, 109}, {2007186000, 133, 111},
		{3658182170, 134, 113}, {3828867689, 135, 114},
	} {
		definition, known := investment.APIItemByHash(test.hash)
		if !known {
			t.Fatal("missing independent legacy subclass definition")
		}
		native, known := investment.OrbisItemIndex(test.hash)
		if !known {
			t.Fatal("missing installed native subclass definition")
		}
		item := db.Item{PublicHash: int64(test.hash), RawBAPKind: int(definition.RawKind)}
		state := RuntimeItemState{Key: 1, Talents: investment.InitialTalentState(definition.RawKind)}
		state.Talents.XP[0], state.Talents.Nodes[4], state.Talents.Rolls[0] = 12345, 2, 5
		state.Talents.Abilities[0][1] = 3
		body, err := orbisRuntimeItemBody(item, state, uint16(native)^0x8000)
		if err != nil {
			t.Fatal(err)
		}
		fields := orbisInvestmentSpans(t, body, 0x80801732)
		if fields[4].Present || !fields[5].Present || fields[6].Present || fields[7].Present {
			t.Fatal("qualified subclass changed unrelated native item fields")
		}
		talents := fields[5].Children
		xp := talents[0].Children
		if int32(uint32(xp[0].Value)^0x80000000) != 12345 ||
			int(int16(uint16(xp[3].Value)^0x8000)) != test.progression ||
			int(int16(uint16(talents[2].Value)^0x8000)) != test.grid ||
			talents[3].Children[4].Value != 2 || talents[4].Children[0].Value != 5 {
			t.Fatal("native subclass did not preserve owned XP, nodes, rolls or mapped ordinals")
		}
		state.Talents.Grid = -1
		body, err = orbisRuntimeItemBody(item, state, uint16(native)^0x8000)
		if err != nil {
			t.Fatal(err)
		}
		if orbisInvestmentSpans(t, body, 0x80801732)[5].Present {
			t.Fatal("mismatched stored talent identity inherited native qualification")
		}
	}
	if _, _, known := investment.OrbisTalentIndices(1); known {
		t.Fatal("unknown gear grid acquired a native index")
	}
}
