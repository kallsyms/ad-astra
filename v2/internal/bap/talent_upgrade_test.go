package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestTalentNodeUpgradeNativeRequestAndBounds(t *testing.T) {
	t.Parallel()
	// June16 frame54811: the actual Striker item and Super node20.
	payload, err := hex.DecodeString("032160000019d42416a99400")
	if err != nil {
		t.Fatal(err)
	}
	request, valid := ParseTalentNodeUpgradeRequest(payload)
	if !valid || request.ItemKey != 0x60000019d42416a9 || request.NodeIndex != 20 {
		t.Fatal("native talent request changed", request, valid)
	}
	for length := 0; length < len(payload); length++ {
		if _, valid := ParseTalentNodeUpgradeRequest(payload[:length]); valid {
			t.Fatal("accepted truncated talent request", length)
		}
	}
	for _, mutate := range []func([]byte){
		func(p []byte) { p[1]++ },
		func(p []byte) { p[2] = 0x20 },
		func(p []byte) { p[10] = 127 },
		func(p []byte) { p[11] = 1 },
	} {
		bad := append([]byte(nil), payload...)
		mutate(bad)
		if _, valid := ParseTalentNodeUpgradeRequest(bad); valid {
			t.Fatal("accepted unsupported talent request", bad)
		}
	}
	if _, valid := ParseTalentNodeUpgradeRequest(append(payload, 0)); valid {
		t.Fatal("accepted extended talent request")
	}
}

func TestNativeTalentUpgradeUsesOwnedItemXPAndRetriesCurrentBuild(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var subclass db.Item
	for _, item := range items {
		if item.RawBAPKind == 0x82c6 {
			subclass = item
		}
	}
	if subclass.ID == "" {
		t.Fatal("normal new Titan lacks its owned Striker item")
	}
	state, err := store.ItemTalents(ctx, subclass.ID)
	if err != nil || state.Nodes[15] != 0 || state.Nodes[0] != 0 || state.Nodes[20] != 0 || state.XP[0] != 0 {
		t.Fatal("fresh subclass granted a grenade, Lift or Super without a request", state, err)
	}
	key, err := parseHexUint64(subclass.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	requestForNode := func(node int) []byte {
		request := make([]byte, 12)
		binary.BigEndian.PutUint16(request[:2], GeneratedTokenTalentNodeUpgrade)
		binary.BigEndian.PutUint64(request[2:10], key)
		request[10] = byte(128 + node)
		return request
	}
	setFixtureState := func(want investment.TalentState) {
		t.Helper()
		encoded, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.DB().ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), subclass.ID); err != nil {
			t.Fatal(err)
		}
	}
	assertCurrentState := func(want investment.TalentState) {
		t.Helper()
		current, err := store.ItemTalents(ctx, subclass.ID)
		if err != nil || current != want {
			t.Fatal("native node action changed unrelated talent state", current, want, err)
		}
	}
	main := &Session{id: "native-talent-upgrade", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	deny := func(contextID uint32, node int, want investment.TalentState) {
		t.Helper()
		batch := runGeneratedMutationRequest(t, ctx, main, contextID, requestForNode(node), nil)
		if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
			t.Fatal("unearned or out-of-order node was accepted", contextID, node)
		}
		assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenTalentNodeUpgrade)
		assertCurrentState(want)
	}
	publish := func(contextID uint32, node int, want investment.TalentState) {
		t.Helper()
		batch := runGeneratedMutationRequest(t, ctx, main, contextID, requestForNode(node), nil)
		assertNativeTalentUpgradePublication(t, batch, key, want)
		select {
		case completion := <-main.outbound:
			if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || completion.messages[0].context != contextID ||
				len(completion.messages[0].payload) != 9 || binary.BigEndian.Uint16(completion.messages[0].payload[2:4]) != GeneratedTokenTalentNodeUpgrade {
				t.Fatal("talent upgrade lost its ordinary generated completion")
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		assertCurrentState(want)
	}

	deny(900, 20, state)
	state.XP[0] = 10000 // Explicit fixture of earned item XP; no acquired nodes.
	setFixtureState(state)
	deny(900, 20, state) // The original zero-XP denial remains immutable.
	deny(901, 20, state) // Rank4 cannot replace the required acquired Lift set.
	deny(902, 0, state)  // Lift itself requires an acquired grenade-set member.

	// Actual native Striker group membership is grenade[1,15,16] -> Lift0 ->
	// Super20. Flashbang15 is the source rank2 first choice. Its ordinary0321
	// request must commit independently before the next node can be acquired.
	writeFailure := errors.New("talent resource whole write failed")
	batch := runGeneratedMutationRequest(t, ctx, main, 903, requestForNode(15), writeFailure)
	state.Nodes[15] = 1
	state.Abilities[0] = [3]int8{15, 0, 0}
	assertNativeTalentUpgradePublication(t, batch, key, state)
	assertCurrentState(state)
	state.XP[0] = 10500 // A later earned XP value must survive delivery retry.
	setFixtureState(state)
	publish(903, 15, state)

	state.Nodes[0] = 1
	state.Abilities[3] = [3]int8{0, 0, 0}
	publish(904, 0, state)
	deny(901, 20, state) // The formerly ineligible tuple cannot become a new claim.

	state.Nodes[20] = 1
	state.Abilities[1] = [3]int8{20, 0, 0}
	publish(905, 20, state)
	publish(905, 20, state) // Same actual request reprojects the current build.
	publish(906, 20, state) // A fresh already-acquired request cannot increment it.
	var receipts int
	if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM item_talent_upgrades WHERE account_id=?`, account.ID).Scan(&receipts); err != nil || receipts != 7 {
		t.Fatal("native talent requests lost their original once decisions", receipts, err)
	}
}

func assertNativeTalentUpgradePublication(t *testing.T, batch outboundBatch, key uint64, want investment.TalentState) {
	t.Helper()
	if batch.done == nil {
		t.Fatal("talent resource update did not retain whole-write ownership")
	}
	for _, message := range batch.messages {
		if message.msgID != MsgResourceList {
			continue
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if parent.Type != ResourceParentInvestment || child.Token != runtimeItemChildToken || child.Key != key {
					continue
				}
				current, err := DecodeRuntimeItemState(child.Body)
				if err != nil || current.Talents != want {
					t.Fatal("native update omitted the current item XP, nodes or abilities", current, want, err)
				}
				return
			}
		}
	}
	t.Fatal("talent resource update omitted the current owned subclass")
}

func TestNativeRelicSwapCorrectsTheSelectedCodePosition(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	definition, _ := investment.APIItemByRawKind(37361)
	const key = "60000021f00091f1"
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key,
		PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "native-relic-switch", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	// Actual native UI requests from the October15 trial: initially select the
	// third bottom input, then use Swap to replace it with the third top input.
	for index, encoded := range []string{"032160000021f00091f18000", "032260000021f00091f18800", "032260000021f00091f18800"} {
		payload, _ := hex.DecodeString(encoded)
		batch := runGeneratedMutationRequest(t, ctx, main, uint32(100+index), payload, nil)
		state, err := store.ItemTalents(ctx, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		bottom, top := byte(1), byte(0)
		if index > 0 {
			bottom, top = 0, 1
		}
		if state.Nodes[0] != bottom || state.Nodes[8] != top {
			t.Fatal("native Swap did not exclusively select the replacement", state.Nodes)
		}
		assertNativeTalentUpgradePublication(t, batch, 0x60000021f00091f1, state)
		select {
		case completion := <-main.outbound:
			if len(completion.messages) != 1 || len(completion.messages[0].payload) != 9 || binary.BigEndian.Uint16(completion.messages[0].payload[2:4]) != binary.BigEndian.Uint16(payload[:2]) {
				t.Fatal("switch response did not acknowledge its request token")
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
