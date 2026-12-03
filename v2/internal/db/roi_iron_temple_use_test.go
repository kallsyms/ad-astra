package db

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func roiTempleNativeUseFixture(t *testing.T) (*Store, ROITempleBrazierRequest, string) {
	t.Helper()
	store, account, cid, path := freshQuestCharacterStore(t)
	setQuestCharacterRank(t, store, cid, 40)
	// Exercise the existing DB campaign prerequisites with offline mission and
	// vendor fixtures. They establish test eligibility, not native gameplay.
	for index, step := range investment.ROICampaignQuestSteps() {
		if step.Item.Hash == roiBrazierStepHash {
			break
		}
		if step.ActivityHash != 0 {
			instance := fmt.Sprintf("temple-prerequisite/%d", index)
			roiQuestInstance(t, store, account, cid, instance, step.ActivityKind, step.ActivityHash, true)
			if _, _, err := store.ApplyQuestActivityStart(t.Context(), account, cid, instance); err != nil {
				t.Fatal(err)
			}
			if result, applied, err := store.ApplyActivityAward(t.Context(), ActivityAward{InstanceID: instance,
				EventID: "mission-complete", AccountID: account, CharacterID: cid,
				CompletionCommandID: "offline-native-terminal-fixture"}); err != nil || !applied || result.QuestChanges == nil {
				t.Fatal("offline Temple activity prerequisite failed", result, applied, err)
			}
		} else if step.Vendor != nil {
			binding := step.Vendor
			if result, applied, err := store.ApplyQuestVendorActionRequest(t.Context(), QuestVendorActionRequest{
				AccountID: account, CharacterID: cid, RequestID: fmt.Sprintf("temple-prerequisite/%d", index),
				Vendor: binding.VendorIndex, Event: binding.EventIndex, Action: binding.ActionIndex,
				Sale: binding.SaleIndex}); err != nil || !applied || len(result.Claims) != 1 {
				t.Fatal("offline Temple vendor prerequisite failed", result, applied, err)
			}
		} else {
			t.Fatal("unexpected prerequisite before Lighting Our Way", step.Item.Hash)
		}
	}
	state, err := store.ROITempleQuestState(t.Context(), account, cid)
	if err != nil || !state.Active || state.StepKey == "" || state.Lit != [3]bool{} {
		t.Fatal("owned empty brazier fixture unavailable", state, err)
	}
	roiQuestInstance(t, store, account, cid, "temple-native-use", "iron-temple", roiTempleActivityHash, false)
	request := ROITempleBrazierRequest{AccountID: account, CharacterID: cid, InstanceID: "temple-native-use",
		StepKey: state.StepKey, Slot: 9, Generation: 37, Revision: 41,
		PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("ordinary native Temple use DB fixture"))),
		NativeUse: &ROITempleBrazierNativeUse{NativeEvent: 2884, PublicHash: 0xBC3294BF, Serial: 0,
			SourceAdmission: strings.Repeat("a1", 32), SourceJoin: 7}}
	return store, request, path
}

func TestROITempleNativeUseDistinctOnceAndReconnect(t *testing.T) {
	store, request, path := roiTempleNativeUseFixture(t)
	first, applied, err := store.RecordROITempleBrazier(t.Context(), request)
	if err != nil || !applied || first.Outcome != "brazier-lit" || len(first.Claims) != 0 {
		t.Fatal("zero-serial native use did not credit its distinct brazier", first, applied, err)
	}
	var encoded string
	if err := store.db.QueryRowContext(t.Context(), `SELECT request_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		request.CharacterID, roiBrazierEvent(request.StepKey, 9)).Scan(&encoded); err != nil {
		t.Fatal(err)
	}
	var retained ROITempleBrazierRequest
	if err := json.Unmarshal([]byte(encoded), &retained); err != nil || !reflect.DeepEqual(retained, request) {
		t.Fatal("receipt changed native source or published authority", retained, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = openBackendStore(t, t.Context(), path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	state, err := store.ROITempleQuestState(t.Context(), request.AccountID, request.CharacterID)
	if err != nil || !state.Active || state.Lit != [3]bool{true, false, false} {
		t.Fatal("reconnect lost distinct native torch state", state, err)
	}
	// A fresh admission and new use serial of the same torch cannot add a
	// second distinct credit or rewrite the original retained decision.
	roiQuestInstance(t, store, request.AccountID, request.CharacterID, "temple-reconnect", "iron-temple", roiTempleActivityHash, false)
	request.InstanceID = "temple-reconnect"
	request.NativeUse.SourceAdmission = strings.Repeat("b2", 32)
	request.NativeUse.SourceJoin++
	request.NativeUse.Serial++
	request.Generation, request.Revision = 53, 59
	if retry, applied, err := store.RecordROITempleBrazier(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, first) {
		t.Fatal("reconnected repeated torch changed distinct credit", retry, applied, err)
	}
	for _, fixture := range []struct {
		slot       int
		event      uint16
		identifier uint32
	}{{10, 2882, 0xBC3294BC}, {11, 2883, 0xBC3294BD}} {
		request.Slot = fixture.slot
		request.NativeUse.NativeEvent, request.NativeUse.PublicHash = fixture.event, fixture.identifier
		request.NativeUse.Serial++
		result, applied, err := store.RecordROITempleBrazier(t.Context(), request)
		if err != nil || !applied || (fixture.slot == 11) != (len(result.Claims) == 1) {
			t.Fatal("distinct native use missed its once-only quest transition", fixture.slot, result, applied, err)
		}
		if fixture.slot == 11 {
			if result.Claims[0].RuntimeKeyHex != request.StepKey || result.Claims[0].CompletedProgress.Values[0] != 3 {
				t.Fatal("third distinct use retired a different quest or objective", result)
			}
			if retry, applied, err := store.RecordROITempleBrazier(t.Context(), request); err != nil || applied || !reflect.DeepEqual(retry, result) {
				t.Fatal("native third-use retry duplicated the quest claim", retry, applied, err)
			}
		}
	}
	state, err = store.ROITempleQuestState(t.Context(), request.AccountID, request.CharacterID)
	if err != nil || state.Active || state.Lit != [3]bool{true, true, true} {
		t.Fatal("completed native uses lost persisted distinct state", state, err)
	}
	var facts, claims int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM quest_fact_receipts WHERE character_id=? AND event_id LIKE ?`,
		request.CharacterID, "roi-brazier/"+request.StepKey+"/%").Scan(&facts); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM quest_reward_claims WHERE character_id=? AND runtime_key_hex=?`,
		request.CharacterID, request.StepKey).Scan(&claims); err != nil || facts != 3 || claims != 1 {
		t.Fatal("native distinct uses did not produce exactly three facts and one claim", facts, claims, err)
	}
}

func TestROITempleNativeUseRejectsInvalidWitnessWithoutCredit(t *testing.T) {
	store, original, _ := roiTempleNativeUseFixture(t)
	foreignStore, foreign := foreignAccountView(t, store)
	roiQuestInstance(t, store, foreign.AccountID, foreign.ID, "temple-foreign", "iron-temple", roiTempleActivityHash, false)
	roiQuestInstance(t, store, original.AccountID, original.CharacterID, "temple-wrong-hash", "iron-temple", roiTempleActivityHash+1, false)
	roiQuestInstance(t, store, original.AccountID, original.CharacterID, "temple-wrong-kind", "tower", roiTempleActivityHash, false)
	fixtures := []struct {
		name   string
		change func(*ROITempleBrazierRequest)
	}{
		{"event", func(r *ROITempleBrazierRequest) { r.NativeUse.NativeEvent = 2882 }},
		{"hash", func(r *ROITempleBrazierRequest) { r.NativeUse.PublicHash = 0xBC3294BC }},
		{"slot", func(r *ROITempleBrazierRequest) { r.Slot = 10 }},
		{"different-event-and-hash", func(r *ROITempleBrazierRequest) {
			r.NativeUse.NativeEvent, r.NativeUse.PublicHash = 2883, 0xBC3294BD
		}},
		{"firepit-slot", func(r *ROITempleBrazierRequest) { r.Slot = 8 }},
		{"missing-generation", func(r *ROITempleBrazierRequest) { r.Generation = 0 }},
		{"missing-revision", func(r *ROITempleBrazierRequest) { r.Revision = 0 }},
		{"mixed-sequence", func(r *ROITempleBrazierRequest) { r.Sequence = 1 }},
		{"missing-native-and-sequence", func(r *ROITempleBrazierRequest) { r.NativeUse = nil }},
		{"source-join", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceJoin = 0 }},
		{"source-empty", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = "" }},
		{"source-short", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = strings.Repeat("a", 63) }},
		{"source-long", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = strings.Repeat("a", 65) }},
		{"source-uppercase", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = strings.Repeat("A1", 32) }},
		{"source-nonhex", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = strings.Repeat("g1", 32) }},
		{"source-zero", func(r *ROITempleBrazierRequest) { r.NativeUse.SourceAdmission = strings.Repeat("0", 64) }},
		{"payload-short", func(r *ROITempleBrazierRequest) { r.PayloadSHA256 = "ab" }},
		{"payload-uppercase", func(r *ROITempleBrazierRequest) { r.PayloadSHA256 = strings.Repeat("AB", 32) }},
		{"foreign-account", func(r *ROITempleBrazierRequest) { r.AccountID = foreign.AccountID }},
		{"foreign-character", func(r *ROITempleBrazierRequest) { r.CharacterID = foreign.ID }},
		{"foreign-instance", func(r *ROITempleBrazierRequest) { r.InstanceID = "temple-foreign" }},
		{"wrong-activity-hash", func(r *ROITempleBrazierRequest) { r.InstanceID = "temple-wrong-hash" }},
		{"wrong-activity-kind", func(r *ROITempleBrazierRequest) { r.InstanceID = "temple-wrong-kind" }},
		{"unowned-step", func(r *ROITempleBrazierRequest) { r.StepKey = "6001ff0000000600" }},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			request := original
			use := *original.NativeUse
			request.NativeUse = &use
			fixture.change(&request)
			if result, applied, err := store.RecordROITempleBrazier(t.Context(), request); err == nil || applied || len(result.Claims) != 0 {
				t.Fatal("invalid native use gained credit", result, applied, err)
			}
		})
	}
	if _, applied, err := foreignStore.RecordROITempleBrazier(t.Context(), original); err == nil || applied {
		t.Fatal("account-scoped store accepted a foreign native use", applied, err)
	}
	state, err := store.ROITempleQuestState(t.Context(), original.AccountID, original.CharacterID)
	if err != nil || !state.Active || state.Lit != [3]bool{} {
		t.Fatal("rejected native uses changed distinct torch state", state, err)
	}
	// Positive control follows all rejected requests, including the zero
	// generation attempt. The DB must use the supplied authority unchanged.
	if result, applied, err := store.RecordROITempleBrazier(t.Context(), original); err != nil || !applied || len(result.Claims) != 0 {
		t.Fatal("valid zero-serial use failed after rejected witnesses", result, applied, err)
	}
}
