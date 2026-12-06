package db

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func roiQuestInstance(t *testing.T, store *Store, account, cid, id, kind string, hash uint32, complete bool) {
	t.Helper()
	state, err := json.Marshal(map[string]any{"instance_id": id, "owner": account + "/" + cid,
		"activity": kind, "activity_hash": hash, "state": map[string]any{"completed": complete}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), id, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func TestROICampaignPersistsOrderedActivityAndNativeVendorTransactions(t *testing.T) {
	for _, fullHeavy := range []bool{false, true} {
		t.Run(fmt.Sprint(fullHeavy), func(t *testing.T) { runROICampaignQuestFixture(t, fullHeavy) })
	}
}

func runROICampaignQuestFixture(t *testing.T, fullHeavy bool) {
	t.Helper()
	store, account, cid, path := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	legacyValues, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	accountStore, err := store.WithAccount(t.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	offersBefore, err := accountStore.PlatformOffers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	baseline := make([]int32, investment.NativeValueEntryCount)
	baseline[17] = 777 // An unrelated native scalar must survive every transition.
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{"orbis_native_values": baseline}); err != nil {
		t.Fatal(err)
	}
	var heavyFiller []string
	if fullHeavy {
		definition, known := investment.APIItemByHash(1274330687) // Original Year1 Gjallarhorn.
		layout, registered := investment.InventoryLayout(investment.BucketHash("heavy"))
		if !known || !registered {
			t.Fatal("independent heavy capacity fixture unavailable")
		}
		for index := 0; index < layout.Capacity; index++ {
			item, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid,
				PublicHash: int64(definition.Hash), RawBAPKind: int(definition.RawKind), Name: definition.Name,
				Bucket: "heavy", Container: "backpack", StackCount: 1, PowerLevel: 300})
			if err != nil {
				t.Fatal(err)
			}
			heavyFiller = append(heavyFiller, item.RuntimeKeyHex)
		}
	}
	early := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "roi-native/early-final", Vendor: 121, Event: 2, Action: 0, Sale: -1}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), early); err == nil {
		t.Fatal("unowned final vendor objective granted a reward")
	}
	roiQuestInstance(t, store, account, cid, "roi-admit-wrong", "king-of-the-mountain", 103493305, false)
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "roi-admit-wrong"); err != nil || applied || len(result.GrantedKeys) != 0 {
		t.Fatal("same-name activity with a different public identity acquired the campaign", result, err)
	}
	roiQuestInstance(t, store, account, cid, "roi-admit", "king-of-the-mountain", 103493304, false)
	if result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "roi-admit"); err != nil || !applied || len(result.GrantedKeys) != 1 || !result.NativeValuesUpdated {
		t.Fatal("qualified campaign admission failed", result, applied, err)
	}
	roiQuestInstance(t, store, account, cid, "roi-early-peace", roiSwordCinematicKind, roiSwordCinematicHash, false)
	earlyFilm := NativeActivityResultRequest{AccountID: account, CharacterID: cid, InstanceID: "roi-early-peace", EventID: "early-peace-retired",
		ActivityHash: roiSwordCinematicHash, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("early-peace-result")))}
	if err := store.PrepareNativeActivityResult(t.Context(), earlyFilm); err != nil {
		t.Fatal(err)
	}
	steps := investment.ROICampaignQuestSteps()
	var finalRequest QuestVendorActionRequest
	var finalReceipt QuestVendorActionResult
	for order, step := range steps {
		states, err := store.ListQuestProgress(t.Context(), cid)
		if err != nil {
			t.Fatal(err)
		}
		state := findQuestProgressKind(t, states, step.Item.RawKind)
		if step.ActivityHash != 0 {
			// A prepared completed counter alone must not retire a mission step.
			if _, _, err := store.ApplyQuestProgress(t.Context(), change(cid, state.RuntimeKeyHex, fmt.Sprintf("prepared-counter/%d", order), "set", QuestObjectiveChange{Hash: step.Objective.Hash, Value: step.Objective.Target})); err != nil {
				t.Fatal(err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), state.RuntimeKeyHex); err != nil {
				t.Fatal("counter write bypassed original activity completion", err)
			}
			if step.ActivityKind == "the-iron-tomb" {
				items, err := store.ItemsForCharacter(t.Context(), cid)
				if err != nil {
					t.Fatal(err)
				}
				for _, item := range items {
					if item.PublicHash == 1623420384 {
						t.Fatal("prepared counter awarded the sword before the native ending")
					}
				}
			}
			instance := fmt.Sprintf("roi-completion-%d", order)
			roiQuestInstance(t, store, account, cid, instance, step.ActivityKind, step.ActivityHash, true)
			award := ActivityAward{InstanceID: instance, EventID: "mission-complete", AccountID: account, CharacterID: cid, CompletionCommandID: "native-current-life-and-cinematic-terminal"}
			receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil || !applied || receipt.QuestChanges == nil || len(receipt.QuestChanges.Claims) != 1 {
				t.Fatal("original completed activity did not claim its owned step", order, receipt, err)
			}
			if step.ActivityKind == "the-iron-tomb" {
				if len(receipt.QuestChanges.Claims[0].GrantedItems) != 0 {
					t.Fatal("Tomb black-screen retirement substituted for the sword ceremony")
				}
				if frozen, _, err := store.CommitNativeActivityResult(t.Context(), earlyFilm); err != nil || len(frozen.GrantedKeys) != 0 {
					t.Fatal("an early prepared film acquired later Tomb eligibility", frozen, err)
				}
				roiQuestInstance(t, store, account, cid, "roi-sword-ceremony", roiSwordCinematicKind, roiSwordCinematicHash, false)
				request := NativeActivityResultRequest{AccountID: account, CharacterID: cid, InstanceID: "roi-sword-ceremony", EventID: "actual-peace-retired",
					ActivityHash: roiSwordCinematicHash, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("source-qualified-peace-result")))}
				if _, _, err := store.CommitNativeActivityResult(t.Context(), request); err == nil {
					t.Fatal("film admission committed a reward before native publication preparation")
				}
				if err := store.PrepareNativeActivityResult(t.Context(), request); err != nil {
					t.Fatal(err)
				}
				grant, applied, err := store.CommitNativeActivityResult(t.Context(), request)
				if err != nil || !applied || len(grant.GrantedKeys) != 1 {
					t.Fatal("actual ending ceremony failed its once-only sword transaction", grant, applied, err)
				}
				if retry, applied, err := store.CommitNativeActivityResult(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, grant) {
					t.Fatal("native ceremony retry duplicated the sword", retry, applied, err)
				}
				roiQuestInstance(t, store, account, cid, "roi-sword-film-replay", roiSwordCinematicKind, roiSwordCinematicHash, false)
				request.InstanceID, request.EventID = "roi-sword-film-replay", "actual-replayed-peace-retired"
				if err := store.PrepareNativeActivityResult(t.Context(), request); err != nil {
					t.Fatal(err)
				}
				if replay, _, err := store.CommitNativeActivityResult(t.Context(), request); err != nil || len(replay.GrantedKeys) != 0 {
					t.Fatal("a new peace-film instance farmed another sword", replay, err)
				}
			}
			if retry, applied, err := store.ApplyActivityAward(t.Context(), award); err != nil || applied || !reflect.DeepEqual(retry, receipt) {
				t.Fatal("mission retry changed the immutable quest decision", order, err)
			}
		} else if step.Vendor != nil {
			binding := step.Vendor
			request := QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: fmt.Sprintf("roi-native/%d", order), Vendor: binding.VendorIndex, Event: binding.EventIndex, Action: binding.ActionIndex, Sale: binding.SaleIndex}
			wrong := request
			wrong.RequestID += "/wrong-npc"
			wrong.Vendor = 9
			if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), wrong); err == nil {
				t.Fatal("a different NPC consumed a Rise of Iron dialog objective")
			}
			result, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), request)
			if err != nil || !applied || len(result.Claims) != 1 {
				t.Fatal("installed NPC transaction failed", order, result, err)
			}
			if order == len(steps)-1 {
				finalRequest, finalReceipt = request, result
			}
		} else {
			// This fixture supplies typed native-producer evidence. Its result
			// establishes persistence, independently of live client acceptance.
			if _, _, err := store.ApplyQuestProgress(t.Context(), change(cid, state.RuntimeKeyHex, "brazier-prepared-counter", "set", QuestObjectiveChange{Hash: step.Objective.Hash, Value: 3})); err != nil {
				t.Fatal(err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), state.RuntimeKeyHex); err != nil {
				t.Fatal("a prepared counter bypassed the actual distinct brazier producer")
			}
			roiQuestInstance(t, store, account, cid, "roi-temple", "iron-temple", roiTempleActivityHash, false)
			for slot := 9; slot <= 11; slot++ {
				request := ROITempleBrazierRequest{AccountID: account, CharacterID: cid, InstanceID: "roi-temple", StepKey: state.RuntimeKeyHex,
					Slot: slot, Generation: 1, Revision: 1, Sequence: uint32(slot), PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(slot))))}
				result, applied, err := store.RecordROITempleBrazier(t.Context(), request)
				if err != nil || !applied || (slot == 11) != (len(result.Claims) == 1) {
					t.Fatal("distinct native torch did not retain its one credit", slot, result, err)
				}
				request.Sequence++
				if retry, applied, err := store.RecordROITempleBrazier(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, result) {
					t.Fatal("repeated use of one torch increased distinct credit", slot, retry, err)
				}
			}
			lit, err := store.ROITempleQuestState(t.Context(), account, cid)
			if err != nil || lit.Active || lit.Lit != [3]bool{true, true, true} {
				t.Fatal("retired torch instance lost its persisted visual state", lit, err)
			}
		}
	}
	claims, err := store.ListQuestRewardClaims(t.Context(), cid)
	if err != nil || len(claims) != 13 {
		t.Fatal("campaign did not retain exactly thirteen ordered claims", len(claims), err)
	}
	items, err := store.ItemsForCharacter(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	keys, swords := 0, 0
	var sword Item
	for _, item := range items {
		if item.PublicHash == 3815757277 {
			keys += item.StackCount
		}
		if item.PublicHash == 1623420384 {
			sword = item
			swords += item.StackCount
			talents, err := store.ItemTalents(t.Context(), item.RuntimeKeyHex)
			if err != nil || talents.ItemLevel != 52 || talents.RequiredLevel != 40 {
				t.Fatal("sword did not retain its declared normal source variant", talents, err)
			}
		}
	}
	if keys != 1 || swords != 1 {
		t.Fatal("campaign duplicated or missed its distinct sword/Cache Key awards", keys, swords)
	}
	if fullHeavy {
		if sword.Container != "postmaster" {
			t.Fatal("full carried heavy bucket blocked or lost the cinematic sword", sword)
		}
		pull := APIMutation{Action: "PullFromPostmaster", CharacterID: cid, ItemKey: sword.RuntimeKeyHex, Amount: 1}
		if err := accountStore.APIMutate(t.Context(), pull); err == nil {
			t.Fatal("full heavy bucket accepted Postmaster retrieval")
		}
		retained, err := store.ItemByRuntimeKey(t.Context(), sword.RuntimeKeyHex)
		if err != nil || retained.Container != "postmaster" {
			t.Fatal("failed retrieval lost the retained sword", retained, err)
		}
		if _, err := store.ReplaceDebugItem(t.Context(), cid, heavyFiller[0], nil); err != nil {
			t.Fatal(err)
		}
		for attempt := 0; attempt < 2; attempt++ {
			if err := accountStore.APIMutate(t.Context(), pull); err != nil {
				t.Fatal("whole-item Postmaster retrieval/retry failed", attempt, err)
			}
		}
		retained, err = store.ItemByRuntimeKey(t.Context(), sword.RuntimeKeyHex)
		if err != nil || retained.Container != "backpack" || retained.StackCount != 1 {
			t.Fatal("Postmaster retrieval replaced or duplicated the sword", retained, err)
		}
	}
	offersAfter, err := accountStore.PlatformOffers(t.Context())
	if err != nil || !reflect.DeepEqual(offersBefore, offersAfter) {
		t.Fatal("campaign progression manufactured platform offers", err)
	}
	character, err = store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	orbisValues, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON)
	if err != nil || orbisValues[17] != 777 || orbisValues[investment.ROICampaignScalarSlot] != -1 {
		t.Fatal("native scalar transaction reset another source or missed terminal", err)
	}
	currentLegacy, err := investment.CharacterNativeValues(character.ProgressionJSON)
	if err != nil || !reflect.DeepEqual(legacyValues, currentLegacy) {
		t.Fatal("Orbis campaign changed a PS3 scalar baseline", err)
	}
	if _, _, err := store.ApplyQuestVendorActionRequest(t.Context(), early); err == nil {
		t.Fatal("delayed rejected request gained final-step eligibility")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if result, applied, err := reopened.ApplyQuestVendorActionRequest(t.Context(), finalRequest); err != nil || applied || !reflect.DeepEqual(result, finalReceipt) {
		t.Fatal("restarted final dialog minted another reward", result, applied, err)
	}
}

func TestROICampaignOldCompletionDoesNotCreditLaterOwnership(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	roiQuestInstance(t, store, account, cid, "roi-old-completion", "king-of-the-mountain", 103493304, true)
	award := ActivityAward{InstanceID: "roi-old-completion", EventID: "mission-complete", AccountID: account, CharacterID: cid, CompletionCommandID: "original-native-terminal"}
	receipt, _, err := store.ApplyActivityAward(t.Context(), award)
	if err != nil || receipt.QuestChanges == nil || len(receipt.QuestChanges.Claims) != 0 {
		t.Fatal("unowned completion invented campaign credit", receipt, err)
	}
	roiQuestInstance(t, store, account, cid, "roi-later-admission", "king-of-the-mountain", 103493304, false)
	if _, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "roi-later-admission"); err != nil || !applied {
		t.Fatal(err)
	}
	result, applied, err := store.ApplyQuestFact(t.Context(), QuestFactRequest{AccountID: account, CharacterID: cid, Kind: "activity-completed", EventID: "late-delivery", InstanceID: "roi-old-completion", AwardEventID: "mission-complete"})
	if err != nil || applied || len(result.Claims) != 0 {
		t.Fatal("delayed activity retroactively credited its later-owned step", result, applied, err)
	}
}

func TestROICampaignDoesNotInventUnknownOrbisScalarBaseline(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	if _, err := store.UpdateCharacterProgression(t.Context(), cid, map[string]any{"orbis_native_values": nil}); err != nil {
		t.Fatal(err)
	}
	setQuestCharacterRank(t, store, cid, 40)
	roiQuestInstance(t, store, account, cid, "roi-no-native-baseline", "king-of-the-mountain", 103493304, false)
	result, applied, err := store.ApplyQuestActivityStart(t.Context(), account, cid, "roi-no-native-baseline")
	if err != nil || !applied || result.NativeValuesUpdated {
		t.Fatal("unknown native vector changed campaign acquisition semantics", result, applied, err)
	}
	character, err := store.Character(t.Context(), cid)
	if err != nil {
		t.Fatal(err)
	}
	if values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON); err != nil || values != nil {
		t.Fatal("unknown Orbis baseline was filled with invented defaults", err)
	}
}
