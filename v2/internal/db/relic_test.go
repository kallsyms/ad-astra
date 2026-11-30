package db

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func grantRelicFixture(t *testing.T, store *Store, account, character string, kind uint16) string {
	t.Helper()
	definition, known := investment.APIItemByRawKind(kind)
	if !known {
		t.Fatal("missing relic fixture definition")
	}
	key := fmt.Sprintf("60000019fa00%04x", kind)
	_, err := store.GrantItem(t.Context(), GrantItemInput{
		OwnerAccountID: account, CharacterID: character, RuntimeKeyHex: key,
		PublicHash: int64(definition.Hash), RawBAPKind: int(kind), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func readRelicHistory(t *testing.T, store *Store, cid string, runtime uint16) uint8 {
	t.Helper()
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	flag, err := relicHistoryFlag(runtime)
	if err != nil {
		t.Fatal(err)
	}
	return history[flag.SourceSlot]
}

func relicCompletionFixture(t *testing.T, store *Store, account, character, instance, kind string, hash uint32) ActivityAward {
	t.Helper()
	snapshot := game.Snapshot{ID: instance, Owner: account + "/" + character,
		Activity: kind, ActivityHash: hash, State: map[string]any{"completed": true}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	return ActivityAward{InstanceID: instance, EventID: "mission-complete", AccountID: account, CharacterID: character,
		ActivityHash: hash, CompletionCommandID: "mission-complete", Glimmer: 1}
}

func TestDvalinPersonalDropsRespectOriginalOwnershipAndReturnOrder(t *testing.T) {
	store, account, cid, _, source, _ := questLootFixture(t, false)
	request := source
	var first string
	var winning QuestCombatFactRequest
	for serial := int32(1); serial <= 1000; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("dvalin/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) == 0 {
			continue
		}
		if len(result.GrantedKeys) != 1 {
			t.Fatal("one kill granted multiple relics", result)
		}
		first = result.GrantedKeys[0]
		winning = request
		break
	}
	if first == "" {
		t.Fatal("bounded source set had no relic drop")
	}
	item, err := store.ItemByRuntimeKey(t.Context(), first)
	if err != nil || item.RawBAPKind != 37353 {
		t.Fatal("first drop was not FR002", item, err)
	}
	winning.EventID = "other-service-alias"
	result, _, err := store.RecordQuestPersonalKill(t.Context(), winning)
	if err != nil || len(result.GrantedKeys) != 0 {
		t.Fatal("native kill alias duplicated item", result, err)
	}
	for serial := int32(1001); serial <= 1200; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("held/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil || len(result.GrantedKeys) != 0 {
			t.Fatal("second relic while first held", result, err)
		}
	}
	_, _, err = store.ApplyQuestVendorActionRequest(t.Context(), QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "return-first", Vendor: 25, Event: 16, Sale: 240})
	if err != nil {
		t.Fatal(err)
	}
	winning.EventID = "old-kill-after-return"
	result, _, err = store.RecordQuestPersonalKill(t.Context(), winning)
	if err != nil || len(result.GrantedKeys) != 0 {
		t.Fatal("old kill awarded next relic", result, err)
	}
	for serial := int32(1201); serial <= 2200; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("next/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) == 0 {
			continue
		}
		item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
		if err != nil || item.RawBAPKind != 37355 {
			t.Fatal("second drop was not FR001", item, err)
		}
		return
	}
	t.Fatal("bounded source set had no second drop")
}

func TestDvalinTurnInsConsumeOwnedRelicsOnceAndUnlockOnlyAfterAllFour(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	before := weeklyProgressionValues(t, store, cid, 27)
	for i, row := range []struct {
		kind        uint16
		event, sale int
	}{{37353, 16, 240}, {37355, 1, 241}, {37357, 2, 242}, {37359, 3, 243}} {
		request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, Vendor: 25, Event: row.event, Sale: row.sale, RequestID: fmt.Sprint("missing/", i)}
		if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
			t.Fatal("unowned turn-in accepted")
		}
		key := grantRelicFixture(t, store, account, cid, row.kind)
		if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), request); err == nil {
			t.Fatal("rejected request gained later ownership")
		}
		request.RequestID = fmt.Sprint("owned/", i)
		receipt, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || !applied || !reflect.DeepEqual(receipt.RetiredKeys, []string{key}) || len(receipt.GrantedKeys) != 0 {
			t.Fatal("wrong hand-in", receipt, applied, err)
		}
		request.RequestID = fmt.Sprint("retry-alias/", i)
		replay, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
		if err != nil || applied || !reflect.DeepEqual(receipt, replay) {
			t.Fatal("turn-in repeated rep or item mutation", replay, applied, err)
		}
		if (readRelicHistory(t, store, cid, 4803) == 3) != (i == 3) {
			t.Fatal("Firewall availability does not match four hand-ins")
		}
	}
	after := weeklyProgressionValues(t, store, cid, 27)
	if after[0]-before[0] != 800 {
		t.Fatal("four relics did not give 800 Gunsmith reputation", before, after)
	}
}

func TestReassembledCoreWaitsUntilNextResetAndReconcilesIdempotently(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37372)
	request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, Vendor: 25, Event: 4, Sale: 245, RequestID: "core"}
	at := time.Date(2026, 10, 15, 9, 0, 0, 0, time.UTC)
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	character, err := lockQuestCharacterTx(t.Context(), tx, account, cid)
	if err != nil {
		t.Fatal(err)
	}
	policy, _ := investment.RelicTurnInFor(25, 4, 0, 245)
	decision, applied, err := applyRelicTurnInTx(t.Context(), tx, request, character, policy, at)
	if err != nil || !applied || decision.Rejection != "" {
		t.Fatal(decision, applied, err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if readRelicHistory(t, store, cid, 5080) == 3 {
		t.Fatal("core immediately unlocked final quest")
	}
	for _, trial := range []struct {
		at      time.Time
		changed bool
	}{{at.Add(24*time.Hour - time.Millisecond), false}, {at.Add(24 * time.Hour), true}, {at.Add(25 * time.Hour), false}} {
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = lockQuestCharacterTx(t.Context(), tx, account, cid); err != nil {
			t.Fatal(err)
		}
		changed, err := reconcileRelicUnlocksTx(t.Context(), tx, account, cid, trial.at)
		if err != nil || changed != trial.changed {
			t.Fatal("wrong reset boundary", changed, err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if readRelicHistory(t, store, cid, 5080) != 3 {
		t.Fatal("reset did not expose Banshee's quest")
	}
}

func TestTransceiverCodesAndCoreRepair(t *testing.T) {
	t.Run("transceiver codes replace only owned stage and replay safely", func(t *testing.T) {
		store, account, character, _ := freshQuestCharacterStore(t)
		key := grantRelicFixture(t, store, account, character, 37361)
		codes := [][]int{
			{11, 7, 8, 13, 2, 6, 1, 17, 16},
			{11, 7, 8, 13, 2, 6, 9, 16},
			{11, 7, 0, 5, 10, 6, 1, 12, 19, 18},
			{11, 7, 8, 5, 10, 6, 9, 16},
		}
		for stage, code := range codes {
			request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: character,
				ItemKey: key, NodeIndex: 4, RequestID: fmt.Sprintf("stage-%d/early-submit", stage)}
			if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
				t.Fatal("incomplete code accepted")
			}
			for position, node := range code {
				input := request
				input.NodeIndex, input.RequestID = node, fmt.Sprintf("stage-%d/input-%d", stage, position)
				if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
					t.Fatal(err)
				}
			}
			input := request
			input.SwitchOnly = true
			input.NodeIndex, input.RequestID = 3, fmt.Sprintf("stage-%d/wrong-first", stage)
			if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
				t.Fatal(err)
			}
			wrong := request
			wrong.RequestID = fmt.Sprintf("stage-%d/wrong-submit", stage)
			if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
				t.Fatal("incorrect first code position accepted")
			}
			input.NodeIndex, input.RequestID = 11, fmt.Sprintf("stage-%d/correct-first", stage)
			if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
				t.Fatal("replaying a rejected submission gained new eligibility")
			}
			request.RequestID = fmt.Sprintf("stage-%d/submit", stage)
			switchSubmission := request
			switchSubmission.SwitchOnly = true
			switchSubmission.RequestID += "/switch"
			if _, _, err := store.UpgradeItemTalent(t.Context(), switchSubmission); err == nil {
				t.Fatal("switch operation transformed a relic")
			}
			result, changed, err := store.UpgradeItemTalent(t.Context(), request)
			if err != nil || !changed || len(result.RetiredKeys) != 1 || result.RetiredKeys[0] != key || len(result.GrantedKeys) != 1 {
				t.Fatal("code submission", result, changed, err)
			}
			if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err != nil || changed {
				t.Fatal("replayed transformation", changed, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), key); err == nil {
				t.Fatal("old transceiver survived transformation")
			}
			key = result.GrantedKeys[0]
			item, err := store.ItemByRuntimeKey(t.Context(), key)
			if err != nil || item.RawBAPKind != 37362+stage {
				t.Fatal("wrong successor", item, err)
			}
		}
	})

	t.Run("core repair requires earned component history", func(t *testing.T) {
		store, account, character, _ := freshQuestCharacterStore(t)
		key := grantRelicFixture(t, store, account, character, 37366)
		request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: character,
			ItemKey: key, NodeIndex: 0, RequestID: "unearned-earth-module"}
		if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
			t.Fatal("unearned Earth module repaired")
		}
		for _, component := range []struct {
			node int
			flag uint16
		}{{0, 5096}, {1, 5094}, {3, 5098}, {4, 5095}, {5, 5097}} {
			definition, _ := investment.QuestNativeFlagDefinitionByRuntimeID(component.flag)
			tx, err := store.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			err = applyQuestNativeFlagsTx(t.Context(), tx, account, character, []investment.QuestNativeFlag{{
				RuntimeID: component.flag, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3,
			}})
			if err != nil {
				tx.Rollback()
				t.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			request.NodeIndex, request.RequestID = component.node, fmt.Sprintf("repair-%d", component.node)
			if _, _, err := store.UpgradeItemTalent(t.Context(), request); err != nil {
				t.Fatal(err)
			}
		}
		request.NodeIndex, request.RequestID = 2, "reactivate-core"
		result, changed, err := store.UpgradeItemTalent(t.Context(), request)
		if err != nil || !changed || len(result.GrantedKeys) != 1 {
			t.Fatal("reactivation", result, changed, err)
		}
		item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
		if err != nil || item.RawBAPKind != 37372 {
			t.Fatal("wrong reassembled core", item, err)
		}
	})
}

func TestCoreComponentsUseOneTemporarySlotAndRetainAllEarnedHistory(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37366)
	var previous string
	for index, component := range []uint16{37369, 37370, 37371, 37367, 37368} {
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lockQuestCharacterTx(t.Context(), tx, account, cid); err != nil {
			t.Fatal(err)
		}
		result := QuestVendorActionResult{CharacterID: cid}
		if err := applyRelicComponentRewardTx(t.Context(), tx, account, cid, component, &result); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) != 1 || len(result.RetiredKeys) != boolCount(previous != "") {
			t.Fatal("temporary component did not replace precisely one notice", result)
		}
		if previous != "" && result.RetiredKeys[0] != previous {
			t.Fatal("temporary replacement retired another identity", result)
		}
		previous = result.GrantedKeys[0]
		item, err := store.ItemByRuntimeKey(t.Context(), previous)
		if err != nil || item.Bucket != "temporary" || item.RawBAPKind != int(component) {
			t.Fatal("wrong temporary component identity", item, err)
		}
		var slot, count int
		if err := store.db.QueryRowContext(t.Context(), `SELECT slot FROM selected_item_references WHERE character_id=? AND runtime_key_hex=?`, cid, previous).Scan(&slot); err != nil || slot != 209 {
			t.Fatal("component omitted from installed temporary slot 209", slot, err)
		}
		if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=? AND bucket='temporary'`, cid).Scan(&count); err != nil || count != 1 {
			t.Fatal("temporary component notices accumulated", count, err)
		}
		for _, earned := range []uint16{5096, 5097, 5098, 5094, 5095}[:index+1] {
			if readRelicHistory(t, store, cid, earned) != 3 {
				t.Fatal("temporary replacement erased earned history", earned)
			}
		}
	}
	core, err := store.ItemByRuntimeKey(t.Context(), fmt.Sprintf("60000019fa00%04x", 37366))
	if err != nil {
		t.Fatal(err)
	}
	policy, _ := investment.RelicTalentPolicyByKind(37366)
	for _, node := range policy.Nodes {
		if len(node.HistoryFlags) == 0 {
			continue
		}
		if _, _, err := store.UpgradeItemTalent(t.Context(), TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, ItemKey: core.RuntimeKeyHex, RequestID: fmt.Sprint("earned-repair/", node.Index), NodeIndex: node.Index}); err != nil {
			t.Fatal("earned component could not repair original core", node.Index, err)
		}
	}
}

func TestRelicMissionAndFirewallRewards(t *testing.T) {
	for _, mission := range []struct {
		kind          string
		hash          uint32
		owned, reward uint16
		consume       bool
	}{{"shadow-call", 0xdd6fb356, 37365, 37366, true}, {"the-archive", 0xcaa57e4c, 37366, 37367, false}} {
		t.Run(mission.kind, func(t *testing.T) {
			store, account, character, _ := freshQuestCharacterStore(t)
			old := relicCompletionFixture(t, store, account, character, "before-relic", mission.kind, mission.hash)
			before, changed, err := store.ApplyActivityAward(t.Context(), old)
			if err != nil || !changed || before.QuestChanges == nil || len(before.QuestChanges.GrantedKeys) != 0 {
				t.Fatal("unowned relic received mission reward", before, changed, err)
			}
			key := grantRelicFixture(t, store, account, character, mission.owned)
			if replay, changed, err := store.ApplyActivityAward(t.Context(), old); err != nil || changed || !reflect.DeepEqual(before, replay) {
				t.Fatal("old completion gained new ownership", replay, changed, err)
			}
			award := relicCompletionFixture(t, store, account, character, "owned-relic", mission.kind, mission.hash)
			receipt, changed, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil || !changed || receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 1 {
				t.Fatal("qualified completion omitted reward", receipt, changed, err)
			}
			material, err := store.ItemByRuntimeKey(t.Context(), receipt.QuestChanges.GrantedKeys[0])
			if err != nil || material.RawBAPKind != int(mission.reward) || material.StackCount != 1 {
				t.Fatal("incorrect quest material", material, err)
			}
			_, sourceErr := store.ItemByRuntimeKey(t.Context(), key)
			if (sourceErr != nil) != mission.consume || len(receipt.QuestChanges.RetiredKeys) != boolCount(mission.consume) {
				t.Fatal("wrong source consumption", sourceErr, receipt.QuestChanges)
			}
			if mission.kind == "the-archive" {
				if _, _, err := store.UpgradeItemTalent(t.Context(), TalentNodeUpgradeRequest{
					AccountID: account, CharacterID: character, RequestID: "repair-archive", ItemKey: key, NodeIndex: 1,
				}); err != nil {
					t.Fatal("Archive reward did not enable core repair", err)
				}
			}
			second := relicCompletionFixture(t, store, account, character, "second-completion", mission.kind, mission.hash)
			repeat, _, err := store.ApplyActivityAward(t.Context(), second)
			if err != nil || repeat.QuestChanges == nil || len(repeat.QuestChanges.GrantedKeys) != 0 {
				t.Fatal("repeated mission duplicated relic or component", repeat, err)
			}
		})
	}

	t.Run("shadow-call ignores unrelated activities", func(t *testing.T) {
		store, account, character, _ := freshQuestCharacterStore(t)
		key := grantRelicFixture(t, store, account, character, 37365)
		for index, activity := range []struct {
			kind string
			hash uint32
		}{
			{"cayde-stash", 0xf3a68342}, {"shadow-call", 0xf3a68342}, {"cayde-stash", 0xdd6fb356},
		} {
			award := relicCompletionFixture(t, store, account, character, fmt.Sprint(index), activity.kind, activity.hash)
			receipt, _, err := store.ApplyActivityAward(t.Context(), award)
			if err == nil && (receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 0 || len(receipt.QuestChanges.RetiredKeys) != 0) {
				t.Fatal("unrelated or contradictory mission identity awarded core", receipt, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
				t.Fatal("unrelated completion consumed broadcasting relic", err)
			}
		}
	})

	t.Run("firewall cannot restart chain after core hand-in", func(t *testing.T) {
		store, account, character, _ := freshQuestCharacterStore(t)
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, runtime := range []uint16{4803, 338} {
			definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(runtime)
			if !known {
				t.Fatal("missing installed history", runtime)
			}
			flag := investment.QuestNativeFlag{RuntimeID: runtime, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3}
			if err := applyQuestNativeFlagsTx(t.Context(), tx, account, character, []investment.QuestNativeFlag{flag}); err != nil {
				t.Fatal(err)
			}
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if readRelicHistory(t, store, character, 5080) == 3 {
			t.Fatal("fixture already unlocked the next-reset quest")
		}
		award := relicCompletionFixture(t, store, account, character, "returned-core-firewall", "first-firewall", 0x3bf1dac0)
		receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
		if err != nil || !applied || receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 0 {
			t.Fatal("Firewall restarted relic chain after core hand-in", receipt, applied, err)
		}
	})
}

func TestRelicWarsatCompletions(t *testing.T) {
	for _, trial := range []struct {
		planet, activity string
		kind, history    uint16
	}{{"earth", "cosmodrome-patrol", 37369, 5096}, {"moon", "moon-patrol", 37370, 5097}, {"mars", "mars-patrol", 37371, 5098}} {
		t.Run("requires original core/"+trial.planet, func(t *testing.T) {
			store, account, cid, _ := freshQuestCharacterStore(t)
			instance := "warsat-patrol-" + trial.planet
			snapshot := game.Snapshot{ID: instance, Owner: account + "/" + cid, Activity: trial.activity, State: map[string]any{}}
			raw, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			request := RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "controller/map/occurrence-1", Planet: trial.planet, CompletedAtUnixMilli: time.Now().UnixMilli()}
			empty, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
			if err != nil || !applied || len(empty.GrantedKeys) != 0 {
				t.Fatal("unowned core received component", empty, applied, err)
			}
			core := grantRelicFixture(t, store, account, cid, 37366)
			if replay, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || applied || !reflect.DeepEqual(empty, replay) {
				t.Fatal("old Warsat gained later core ownership", replay, applied, err)
			}
			request.EventID = "controller/map/occurrence-2"
			request.CompletedAtUnixMilli = time.Now().UnixMilli()
			receipt, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
			if err != nil || !applied || len(receipt.GrantedKeys) != 1 || len(receipt.RetiredKeys) != 0 {
				t.Fatal("qualified Warsat omitted component", receipt, applied, err)
			}
			item, err := store.ItemByRuntimeKey(t.Context(), receipt.GrantedKeys[0])
			if err != nil || item.RawBAPKind != int(trial.kind) || readRelicHistory(t, store, cid, trial.history) != 3 {
				t.Fatal("wrong planet component or history", item, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), core); err != nil {
				t.Fatal("Warsat consumed original core", err)
			}
			if replay, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || applied || !reflect.DeepEqual(receipt, replay) {
				t.Fatal("delivery retry changed component", replay, applied, err)
			}
			request.EventID = "controller/map/occurrence-3"
			if repeat, _, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err != nil || len(repeat.GrantedKeys) != 0 {
				t.Fatal("another Warsat duplicated component", repeat, err)
			}
		})
	}

	t.Run("rejects strike and contradictory planet", func(t *testing.T) {
		store, account, cid, _ := freshQuestCharacterStore(t)
		grantRelicFixture(t, store, account, cid, 37366)
		for _, trial := range []struct {
			activity, planet string
		}{{"fallen-saber", "earth"}, {"moon-patrol", "earth"}, {"venus-patrol", "venus"}} {
			instance := trial.activity + "-" + trial.planet
			snapshot := game.Snapshot{ID: instance, Owner: account + "/" + cid, Activity: trial.activity, State: map[string]any{}}
			raw, _ := json.Marshal(snapshot)
			if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			if _, _, err := store.ApplyRelicWarsatCompletion(t.Context(), RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: instance, EventID: "warsat", Planet: trial.planet, CompletedAtUnixMilli: time.Now().UnixMilli()}); err == nil {
				t.Fatal("unqualified patrol identity accepted", trial)
			}
		}
		for _, flag := range []uint16{5096, 5097, 5098} {
			if readRelicHistory(t, store, cid, flag) == 3 {
				t.Fatal("unqualified completion changed component history", flag)
			}
		}
	})

	t.Run("delayed first decision does not observe later core", func(t *testing.T) {
		store, account, cid, _ := freshQuestCharacterStore(t)
		snapshot := game.Snapshot{ID: "delayed-warsat", Owner: account + "/" + cid, Activity: "moon-patrol", State: map[string]any{}}
		raw, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.CommitGameState(t.Context(), snapshot.ID, 0, raw, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		terminal := time.Now().Add(-time.Hour).UnixMilli()
		grantRelicFixture(t, store, account, cid, 37366)
		request := RelicWarsatCompletionRequest{AccountID: account, CharacterID: cid, InstanceID: snapshot.ID, EventID: "frozen-success", Planet: "moon", CompletedAtUnixMilli: terminal}
		receipt, applied, err := store.ApplyRelicWarsatCompletion(t.Context(), request)
		if err != nil || !applied || len(receipt.GrantedKeys) != 0 || readRelicHistory(t, store, cid, 5097) == 3 {
			t.Fatal("delayed source gained later core ownership", receipt, applied, err)
		}
		request.CompletedAtUnixMilli = time.Now().UnixMilli()
		if _, _, err := store.ApplyRelicWarsatCompletion(t.Context(), request); err == nil {
			t.Fatal("same physical event changed its terminal clock")
		}
	})
}
