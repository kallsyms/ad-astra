package db

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func writeTalentFixture(t *testing.T, store *Store, item Item, state investment.TalentState) {
	t.Helper()
	encoded, _ := json.Marshal(state)
	if _, err := store.db.ExecContext(t.Context(), `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), item.ID); err != nil {
		t.Fatal(err)
	}
}

func TestAvailableSuperPathAndNativeUpgradeRemainSeparate(t *testing.T) {
	for _, fixture := range []struct {
		class   string
		item    uint16
		node    int
		grenade int
		jump    int
		path    uint16
	}{
		{"titan", 0x82c6, 20, 15, 0, 38849}, {"titan", 0x82c7, 20, 16, 0, 38859},
		{"hunter", 0x82c4, 19, 1, 0, 38829}, {"hunter", 0x82c5, 20, 1, 0, 38839},
		{"warlock", 0x82c8, 20, 16, 0, 38869}, {"warlock", 0x82c9, 20, 17, 14, 38879},
	} {
		t.Run(fmt.Sprint(fixture.path), func(t *testing.T) {
			store, _, _, _ := freshQuestCharacterStore(t)
			created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: fixture.class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			account, cid := created.Character.AccountID, created.Character.ID
			items, _ := store.ItemsForCharacter(t.Context(), cid)
			var item Item
			for _, candidate := range items {
				if candidate.RawBAPKind == int(fixture.item) {
					item = candidate
				}
			}
			state, err := store.ItemTalents(t.Context(), item.ID)
			if err != nil || state.Nodes[fixture.node] != 0 {
				t.Fatal("source Super fixture unavailable", state, err)
			}
			state.XP = [3]int32{9999, 500, 200}
			writeTalentFixture(t, store, item, state)
			if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET level=40 WHERE id=?`, cid); err != nil {
				t.Fatal(err)
			}
			request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: "native-node/low-xp", ItemKey: item.RuntimeKeyHex, NodeIndex: fixture.node}
			if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
				t.Fatal("character level substituted for owned item XP")
			}
			if result, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied || len(result.Acquisitions) != 0 {
				t.Fatal("below-threshold item XP granted Path", result, applied, err)
			}
			state.XP[0] = 10000
			state.Progression++
			writeTalentFixture(t, store, item, state)
			wrongSource := request
			wrongSource.RequestID = "native-node/wrong-source"
			if _, _, err := store.UpgradeItemTalent(t.Context(), wrongSource); err == nil {
				t.Fatal("correct grid borrowed a different progression curve")
			}
			if _, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid); err != nil || applied {
				t.Fatal("wrong source progression conferred Super availability", applied, err)
			}
			state.Progression--
			writeTalentFixture(t, store, item, state)
			result, applied, err := store.ReconcileQuestConditions(t.Context(), account, cid)
			if err != nil || !applied || len(result.Acquisitions) != 1 || result.Acquisitions[0].RawKind != fixture.path {
				t.Fatal("earned availability did not grant source Path", result, applied, err)
			}
			before, _ := store.ItemTalents(t.Context(), item.ID)
			if before.Nodes[fixture.node] != 0 || before.XP != state.XP {
				t.Fatal("Path offer auto-purchased or changed its talent", before)
			}
			progress, _ := store.ListQuestProgress(t.Context(), cid)
			if findQuestProgressKind(t, progress, fixture.path).Values != [8]int32{} {
				t.Fatal("Path acquisition fabricated ability kills")
			}
			if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
				t.Fatal("old rejected native context gained new XP eligibility")
			}
			// Independent installed activation rows require the jump before
			// Super, and any acquired member of the grenade set before jump.
			// Path availability remains the separate XP reconstruction above.
			missingSuper := request
			missingSuper.RequestID = "native-node/missing-jump"
			if _, _, err := store.UpgradeItemTalent(t.Context(), missingSuper); err == nil {
				t.Fatal("earned Super XP substituted for the required jump")
			}
			missingJump := request
			missingJump.RequestID, missingJump.NodeIndex = "native-node/missing-grenade", fixture.jump
			if _, _, err := store.UpgradeItemTalent(t.Context(), missingJump); err == nil {
				t.Fatal("unrelated initial talents substituted for an acquired grenade")
			}
			unchanged, err := store.ItemTalents(t.Context(), item.ID)
			if err != nil || unchanged != before {
				t.Fatal("prerequisite denial changed acquired nodes or item XP", unchanged, err)
			}
			grenade := request
			grenade.RequestID, grenade.NodeIndex = "native-node/grenade", fixture.grenade
			if _, applied, err := store.UpgradeItemTalent(t.Context(), grenade); err != nil || !applied {
				t.Fatal("ordinary source grenade purchase failed", applied, err)
			}
			jump := missingJump
			jump.RequestID = "native-node/jump"
			if _, applied, err := store.UpgradeItemTalent(t.Context(), jump); err != nil || !applied {
				t.Fatal("acquired grenade did not satisfy the source jump set", applied, err)
			}
			for _, denied := range []TalentNodeUpgradeRequest{missingSuper, missingJump} {
				if _, _, err := store.UpgradeItemTalent(t.Context(), denied); err == nil {
					t.Fatal("old native context gained later prerequisite eligibility", denied)
				}
			}
			request.RequestID = "native-node/qualified"
			upgrade, applied, err := store.UpgradeItemTalent(t.Context(), request)
			if err != nil || !applied {
				t.Fatal("actual qualified native upgrade failed", upgrade, applied, err)
			}
			after, _ := store.ItemTalents(t.Context(), item.ID)
			expected := before
			expected.Nodes[fixture.grenade] = 1
			expected.Nodes[fixture.jump] = 1
			expected.Nodes[fixture.node] = 1
			expected.Abilities[0] = [3]int8{int8(fixture.grenade), 0, 0}
			expected.Abilities[3] = [3]int8{int8(fixture.jump), 0, 0}
			expected.Abilities[1] = [3]int8{int8(fixture.node), 0, 0}
			if fixture.item == 0x82c8 {
				// Installed80a631f4 declares three Radiance augment bindings
				// for slot0; the final selection is node20/step0/augment3.
				expected.Abilities[0] = [3]int8{20, 0, 3}
			}
			if after != expected {
				t.Fatal("free deterministic source operation changed unrelated talent state", after, expected)
			}
			retry, applied, err := store.UpgradeItemTalent(t.Context(), request)
			if err != nil || applied || !reflect.DeepEqual(upgrade, retry) {
				t.Fatal("native upgrade receipt retried effects", retry, applied, err)
			}
			request.NodeIndex++
			if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
				t.Fatal("same native request accepted a different node")
			}
		})
	}
}

func TestNativeTalentPrerequisiteSetsAcceptEverySourceGrenade(t *testing.T) {
	// Fixed node identities come from the six complete installed activation
	// rows in talent_activation_sources.json, independently of policy getters.
	for _, fixture := range []struct {
		class    string
		item     uint16
		grenades [3]int
		jump     int
		super    int
	}{
		{"titan", 0x82c6, [3]int{1, 15, 16}, 0, 20},
		{"titan", 0x82c7, [3]int{1, 16, 17}, 0, 20},
		{"hunter", 0x82c4, [3]int{1, 15, 16}, 0, 19},
		{"hunter", 0x82c5, [3]int{1, 16, 17}, 0, 20},
		{"warlock", 0x82c8, [3]int{1, 16, 17}, 0, 20},
		{"warlock", 0x82c9, [3]int{1, 16, 17}, 14, 20},
	} {
		for _, grenade := range fixture.grenades {
			t.Run(fmt.Sprintf("%x/grenade%d", fixture.item, grenade), func(t *testing.T) {
				store, _, _, _ := freshQuestCharacterStore(t)
				created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: fixture.class, Race: "human", Gender: "masculine"})
				if err != nil {
					t.Fatal(err)
				}
				account, cid := created.Character.AccountID, created.Character.ID
				items, err := store.ItemsForCharacter(t.Context(), cid)
				if err != nil {
					t.Fatal(err)
				}
				var item Item
				for _, candidate := range items {
					if candidate.RawBAPKind == int(fixture.item) {
						item = candidate
					}
				}
				before, err := store.ItemTalents(t.Context(), item.ID)
				if err != nil || before.Nodes[grenade] != 0 || before.Nodes[fixture.jump] != 0 || before.Nodes[fixture.super] != 0 {
					t.Fatal("source chain is not initially unacquired", before, err)
				}
				// The highest of these actual grenade thresholds is145000.
				// Large secondary counters cannot substitute for acquired nodes.
				before.XP = [3]int32{145000, 999999, 999999}
				writeTalentFixture(t, store, item, before)
				request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, ItemKey: item.RuntimeKeyHex, RequestID: "before-grenade", NodeIndex: fixture.jump}
				if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
					t.Fatal("high XP or unrelated acquired nodes satisfied the grenade set")
				}
				for _, node := range []int{grenade, fixture.jump, fixture.super} {
					request.RequestID, request.NodeIndex = fmt.Sprintf("ordinary-node/%d", node), node
					if _, applied, err := store.UpgradeItemTalent(t.Context(), request); err != nil || !applied {
						t.Fatal("source alternative did not permit its ordinary chain", node, applied, err)
					}
				}
				after, err := store.ItemTalents(t.Context(), item.ID)
				expected := before
				for _, node := range []int{grenade, fixture.jump, fixture.super} {
					expected.Nodes[node] = 1
				}
				expected.Abilities[0] = [3]int8{int8(grenade), 0, 0}
				expected.Abilities[3] = [3]int8{int8(fixture.jump), 0, 0}
				expected.Abilities[1] = [3]int8{int8(fixture.super), 0, 0}
				if fixture.item == 0x82c8 {
					expected.Abilities[0] = [3]int8{20, 0, 3}
				}
				if err != nil || after != expected {
					t.Fatal("chain changed unrelated XP, rolls, nodes or ability slots", after, expected, err)
				}
			})
		}
	}
}

func TestNativeTalentThresholdsAndDeniedContextsSurviveReconnect(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	items, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	var item Item
	for _, candidate := range items {
		if candidate.RawBAPKind == 0x82c6 {
			item = candidate
		}
	}
	state, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	state.XP = [3]int32{899, 999999, 999999}
	writeTalentFixture(t, store, item, state)
	request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, ItemKey: item.RuntimeKeyHex}
	var denied []TalentNodeUpgradeRequest
	for _, boundary := range []struct {
		node int
		xp   int32
	}{{15, 900}, {0, 5000}, {20, 10000}} {
		request.NodeIndex, request.RequestID = boundary.node, fmt.Sprintf("below-threshold/%d", boundary.node)
		if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
			t.Fatal("secondary XP or lower rank borrowed the next talent", boundary.node)
		}
		denied = append(denied, request)
		state, err = store.ItemTalents(t.Context(), item.ID)
		if err != nil {
			t.Fatal(err)
		}
		state.XP[0] = boundary.xp
		writeTalentFixture(t, store, item, state)
		request.RequestID = fmt.Sprintf("at-threshold/%d", boundary.node)
		if _, applied, err := store.UpgradeItemTalent(t.Context(), request); err != nil || !applied {
			t.Fatal("ordinary prerequisite chain failed at exact installed threshold", boundary.node, applied, err)
		}
	}
	beforeReconnect, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, rejected := range denied {
		if _, _, err := store.UpgradeItemTalent(t.Context(), rejected); err == nil {
			t.Fatal("reconnect reinterpreted a denied original native context", rejected)
		}
	}
	if _, applied, err := store.UpgradeItemTalent(t.Context(), request); err != nil || applied {
		t.Fatal("reconnect reapplied the accepted Super context", applied, err)
	}
	afterReconnect, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil || afterReconnect != beforeReconnect {
		t.Fatal("receipt replay changed the current earned build", afterReconnect, err)
	}
}

func TestEarnedSubclassXPChoosesCurrentItemOnceAndPreservesIndependentCounters(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	items, _ := store.ItemsForCharacter(t.Context(), cid)
	var current, alternate Item
	for _, item := range items {
		if item.RawBAPKind == 0x82c6 {
			current = item
		} else if item.RawBAPKind == 0x82c7 {
			alternate = item
		}
	}
	before, _ := store.ItemTalents(t.Context(), current.ID)
	before.XP = [3]int32{9999, 3500, 12119}
	writeTalentFixture(t, store, current, before)
	alternateBefore, _ := store.ItemTalents(t.Context(), alternate.ID)
	own, _ := store.WithAccount(t.Context(), account)
	if err := own.APIMutate(t.Context(), APIMutation{Action: "EquipItems", CharacterID: cid, ItemKeys: []string{current.RuntimeKeyHex, alternate.RuntimeKeyHex}}); err == nil {
		t.Fatal("internal alternate alias created a second subclass equipment slot")
	}
	const instance = "earned-subclass-xp"
	if err := game.CreateUnscriptedActivity(t.Context(), instance, account+"/"+cid, "cosmodrome-patrol", store); err != nil {
		t.Fatal(err)
	}
	level := investment.CharacterXPProgressions()[1]
	input := ActivityAward{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "actual-positive-base-xp", Progressions: []ActivityProgressionAward{{Slot: level.Slot, Amount: 1}, {Slot: level.Slot, Amount: 2}}}
	receipt, applied, err := store.ApplyActivityAward(t.Context(), input)
	if err != nil || !applied || receipt.SubclassXP == nil || receipt.SubclassXP.ItemKey != current.RuntimeKeyHex || receipt.SubclassXP.Amount != 3 || receipt.SubclassXP.Before != before.XP || receipt.SubclassXP.After != [3]int32{10002, 3503, 12122} {
		t.Fatal("earned base XP did not mirror the chosen equipped subclass", receipt, applied, err)
	}
	after, _ := store.ItemTalents(t.Context(), current.ID)
	expected := before
	expected.XP = [3]int32{10002, 3503, 12122}
	if after != expected || after.Nodes[20] != 0 {
		t.Fatal("XP award changed the native acquired build", after, expected)
	}
	progress, _ := store.ListQuestProgress(t.Context(), cid)
	if findQuestProgressKind(t, progress, 38849).Values != [8]int32{} {
		t.Fatal("XP availability fabricated Path combat")
	}
	unchanged, _ := store.ItemTalents(t.Context(), alternate.ID)
	if unchanged != alternateBefore {
		t.Fatal("unequipped subclass borrowed the award", unchanged, alternateBefore)
	}
	if err := own.APIMutate(t.Context(), APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: alternate.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	retry, applied, err := store.ApplyActivityAward(t.Context(), input)
	if err != nil || applied || !reflect.DeepEqual(receipt, retry) {
		t.Fatal("award reconnect reselected its equipped XP target", retry, applied, err)
	}
	unchanged, _ = store.ItemTalents(t.Context(), alternate.ID)
	if unchanged != alternateBefore {
		t.Fatal("retry after equipment change credited a different subclass")
	}
	input.EventID = "new-award-after-subclass-equip"
	newAward, applied, err := store.ApplyActivityAward(t.Context(), input)
	if err != nil || !applied || newAward.SubclassXP == nil || newAward.SubclassXP.ItemKey != alternate.RuntimeKeyHex || newAward.SubclassXP.Amount != 3 {
		t.Fatal("new award did not choose the newly active subclass", newAward, applied, err)
	}
	newTarget, _ := store.ItemTalents(t.Context(), alternate.ID)
	if newTarget.XP != [3]int32{3, 3, 3} {
		t.Fatal("active subclass did not receive only the new award", newTarget.XP)
	}
	var equipped int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM character_equipment WHERE character_id=? AND bucket IN ('subclass','class_ability')`, cid).Scan(&equipped); err != nil || equipped != 1 {
		t.Fatal("subclass alias equip left multiple active build rows", equipped, err)
	}
	// An overflow in the chosen item also rolls back the character XP award.
	overflow := newTarget
	overflow.XP[0] = math.MaxInt32
	writeTalentFixture(t, store, alternate, overflow)
	beforeOverflow, _ := store.ListRewardProgressions(t.Context(), cid)
	input.EventID = "overflow-base-xp"
	if _, _, err := store.ApplyActivityAward(t.Context(), input); err == nil {
		t.Fatal("native item XP overflow committed")
	}
	if _, found, err := store.ActivityAwardReceipt(t.Context(), instance, input.EventID, cid); err != nil || found {
		t.Fatal("failed subclass XP leaked an activity receipt", found, err)
	}
	afterOverflow, _ := store.ListRewardProgressions(t.Context(), cid)
	if !reflect.DeepEqual(beforeOverflow, afterOverflow) {
		t.Fatal("failed subclass XP leaked character XP", beforeOverflow, afterOverflow)
	}
}

func TestTalentUpgradeOwnershipAndConcurrentRequests(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	items, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	var item Item
	for _, candidate := range items {
		if candidate.RawBAPKind == 0x82c6 {
			item = candidate
		}
	}
	before, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	before.XP = [3]int32{10000, 500, 200}
	// This concurrency fixture declares the source-required Lift acquired.
	// Ordinary dependency purchases are covered independently above.
	before.Nodes[0] = 1
	before.Abilities[3] = [3]int8{0, 0, 0}
	writeTalentFixture(t, store, item, before)
	request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, RequestID: "native-source/qualified", ItemKey: item.RuntimeKeyHex, NodeIndex: 20}
	other, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	wrong := request
	wrong.CharacterID = other.Character.ID
	if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
		t.Fatal("another character borrowed the owned talent item")
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET class='hunter' WHERE id=?`, cid); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
		t.Fatal("wrong character class borrowed the source grid policy")
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE characters SET class='titan' WHERE id=?`, cid); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE items SET container='vault' WHERE id=?`, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
		t.Fatal("vault item was treated as a current character talent item")
	}
	if _, err := store.db.ExecContext(t.Context(), `UPDATE items SET container=? WHERE id=?`, item.Container, item.ID); err != nil {
		t.Fatal(err)
	}
	wrong = request
	wrong.NodeIndex = 19
	if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
		t.Fatal("unsupported node used the qualified Super purchase rule")
	}
	unchanged, err := store.ItemTalents(t.Context(), item.ID)
	if err != nil || unchanged != before {
		t.Fatal("rejected source identities changed talent state", unchanged, err)
	}
	var applied atomic.Int32
	var wait sync.WaitGroup
	errors := make(chan error, 8)
	start := make(chan struct{})
	for index := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			current := request
			current.RequestID = fmt.Sprintf("actual-native-context/%d", index)
			_, changed, err := store.UpgradeItemTalent(t.Context(), current)
			if changed {
				applied.Add(1)
			}
			errors <- err
		}()
	}
	close(start)
	wait.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal("concurrent qualified upgrade failed", err)
		}
	}
	after, err := store.ItemTalents(t.Context(), item.ID)
	expected := before
	expected.Nodes[20] = 1
	expected.Abilities[1] = [3]int8{20, 0, 0}
	if err != nil || after != expected || applied.Load() != 1 {
		t.Fatal("concurrent contexts purchased the sole native step more than once", applied.Load(), after, err)
	}
}

func TestBountyExperienceMirrorsEquippedSubclassOnce(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	for _, progression := range investment.CharacterXPProgressions() {
		if err := store.InitializeRewardProgression(t.Context(), cid, RewardProgression{EntryCount: len(investment.ProgressionDefinitions()), Slot: progression.Slot, Values: [3]int32{9000, 9000, 9000}}); err != nil {
			t.Fatal(err)
		}
	}
	items, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	var current, alternate Item
	for _, item := range items {
		switch item.RawBAPKind {
		case 0x82c6:
			current = item
		case 0x82c7:
			alternate = item
		}
	}
	before, err := store.ItemTalents(t.Context(), current.ID)
	if err != nil {
		t.Fatal(err)
	}
	before.XP = [3]int32{9999, 3500, 12119}
	writeTalentFixture(t, store, current, before)
	definition, known := investment.QuestByRawKind(0x96fe)
	if !known {
		t.Fatal("Invincible fixture definition unavailable")
	}
	bounty, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RawBAPKind: 0x96fe, PublicHash: int64(definition.PublicHash), Bucket: "bounty", Container: "inventory", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	var objectives []QuestObjectiveChange
	for _, objective := range definition.Objectives {
		objectives = append(objectives, QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
	}
	if _, _, err := store.ApplyQuestProgress(t.Context(), QuestProgressMutation{CharacterID: cid, RuntimeKeyHex: bounty.RuntimeKeyHex, EventID: "explicit-precompleted-bounty-fixture", Mode: "set", Objectives: objectives}); err != nil {
		t.Fatal(err)
	}
	claim, applied, err := store.ClaimBounty(t.Context(), account, cid, bounty.RuntimeKeyHex, 0x96fe)
	// The installed Invincible declaration grants2500 Experience via display
	// slot3, not the canonical level slot5 used by normal activity XP pairs.
	if err != nil || !applied || claim.SubclassXP == nil || claim.SubclassXP.ItemKey != current.RuntimeKeyHex || claim.SubclassXP.Amount != 2500 || claim.SubclassXP.Before != before.XP || claim.SubclassXP.After != [3]int32{12499, 6000, 14619} {
		t.Fatal("actual bounty Experience did not mirror once", claim, applied, err)
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil || character.Level != 4 {
		t.Fatal("bounty Experience did not cross the owned level boundary", character.Level, err)
	}
	progressions, err := store.ListRewardProgressions(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	for _, progression := range investment.CharacterXPProgressions() {
		var credited [3]int32
		for _, current := range progressions {
			if current.Slot == progression.Slot {
				credited = current.Values
			}
		}
		if credited != [3]int32{11500, 11500, 11500} {
			t.Fatal("semantic Experience did not credit each character XP counter once", progression.Slot, credited)
		}
	}
	after, err := store.ItemTalents(t.Context(), current.ID)
	if err != nil || after.Nodes[20] != 0 || after.XP != claim.SubclassXP.After {
		t.Fatal("bounty XP auto-purchased a talent or changed its counters", after, err)
	}
	progress, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil || findQuestProgressKind(t, progress, 38849).Values != [8]int32{} {
		t.Fatal("bounty availability did not acquire a zero-counter Path", progress, err)
	}
	owned, err := store.WithAccount(t.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	if err := owned.APIMutate(t.Context(), APIMutation{Action: "EquipItem", CharacterID: cid, ItemKey: alternate.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	retry, applied, err := store.ClaimBounty(t.Context(), account, cid, bounty.RuntimeKeyHex, 0x96fe)
	if err != nil || applied || !reflect.DeepEqual(claim, retry) {
		t.Fatal("bounty retry reselected the equipped XP target", retry, applied, err)
	}
	afterRetry, err := store.ListRewardProgressions(t.Context(), cid)
	if err != nil || !reflect.DeepEqual(progressions, afterRetry) {
		t.Fatal("bounty retry credited character XP twice", afterRetry, err)
	}
	unchanged, err := store.ItemTalents(t.Context(), alternate.ID)
	if err != nil || unchanged.XP != [3]int32{} {
		t.Fatal("old bounty credited the newly equipped subclass", unchanged, err)
	}
}
