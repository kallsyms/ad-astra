package bap

import (
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func testROIStrikeHoardAfterCompletion(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	activity, primary := trial.activity, trial.sessions[1]
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	request := roiStrikeHoardRequest(t, primary)
	assertUnclaimed := func() {
		t.Helper()
		_, found, err := primary.server.Store.WretchedEyeHoardReceipt(t.Context(), activity.id, character.ID)
		if err != nil || found || activity.game.Snapshot().State["hoardCollected"] == true {
			t.Fatal("unqualified collectible report claimed Hoard", found, err)
		}
	}
	for _, variant := range []string{"foreign owner", "wrong map", "wrong position", "wrong target", "Ready only", "dead player", "unallocated chest"} {
		incident, err := DecodeStoryIncident(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		playerKey := primary.selectedCore.primaryPlayerSensorKey()
		player := primary.selectedCore.Senses[playerKey]
		chestKey := StorySensorKey{roiStrikeChest, 4, 0}
		chest := primary.selectedCore.MissionAuthority[chestKey]
		switch variant {
		case "foreign owner":
			writeMSBUintBits(incident.Payload, 35, 64, primary.selectedCore.Join.Identity.CharacterKey+1)
		case "wrong map":
			writeMSBUintBits(incident.Payload, 556, 32, 15^0x80000000)
		case "wrong position":
			writeMSBUintBits(incident.Payload, 460, 32, uint64(math.Float32bits(roiStrikeHoardPosition[0]+10)))
		case "wrong target":
			writeMSBUintBits(incident.Payload, 428, 32, uint64(roiStrikeHoardTarget+1))
		case "Ready only":
			primary.selectedCore.Story.Started = false
		case "dead player":
			player.PlayerState.Core.Unknown0A = true
		case "unallocated chest":
			primary.selectedCore.MissionAuthority[chestKey] = ObjectInitialState{Enabled: true}
		}
		body, err := incident.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if err := primary.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)); err != nil {
			t.Fatal(variant, err)
		}
		primary.selectedCore.Story.Started = true
		player.PlayerState.Core.Unknown0A = false
		primary.selectedCore.MissionAuthority[chestKey] = chest
		assertUnclaimed()
	}
	// A valid report still cannot mint the required key. The carried key below
	// is a disclosed inventory fixture, not evidence of retail key acquisition.
	if err := primary.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("keyless report", err)
	}
	assertUnclaimed()
	keyDefinition, _ := investment.APIItemByHash(investment.ROISkeletonKeyHash)
	key, err := primary.server.Store.GrantItem(t.Context(), db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, PublicHash: int64(keyDefinition.Hash),
		RawBAPKind: int(keyDefinition.RawKind), Bucket: "consumable", Container: "backpack", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	trial.connections[0].fail.Store(true)
	err = primary.handleGeneratedStory(t.Context(), request)
	if err == nil {
		t.Fatal("partial inventory publication unexpectedly succeeded")
	}
	receipt, found, err := primary.server.Store.WretchedEyeHoardReceipt(t.Context(), activity.id, character.ID)
	if err != nil || !found || len(receipt.GrantedKeys) != 1 || len(receipt.RetiredKeys) != 1 ||
		receipt.RetiredKeys[0] != key.RuntimeKeyHex || activity.game.Snapshot().State["hoardCollected"] != true ||
		len(activity.game.Snapshot().Pending) == 0 {
		t.Fatal("failed write lost the committed Hoard mutation", receipt, found, err)
	}
	trial.connections[0].fail.Store(false)
	if err := primary.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("Hoard inventory retry", err)
	}
	chest := primary.selectedCore.MissionAuthority[StorySensorKey{roiStrikeChest, 4, 0}].(ObjectInitialState)
	if chest.Enabled || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("successful retry left Hoard active or commands pending", chest)
	}
	if err := primary.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("duplicate collected Hoard", err)
	}
	latest, found, err := primary.server.Store.WretchedEyeHoardReceipt(t.Context(), activity.id, character.ID)
	if err != nil || !found || !reflect.DeepEqual(receipt, latest) {
		t.Fatal("replayed Hoard changed the reward", latest, err)
	}
	items, err := primary.server.Store.ItemsForCharacter(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	granted := 0
	for _, item := range items {
		if item.RuntimeKeyHex == key.RuntimeKeyHex {
			t.Fatal("consumed Skeleton Key remains owned")
		}
		if item.RuntimeKeyHex == receipt.GrantedKeys[0] {
			granted++
		}
	}
	if granted != 1 {
		t.Fatal("native exclusive item missing", granted)
	}
}

// Retain the independent hardware collectible's full class and opaque actor
// fields, replacing only the declared owner, target, position and map fields.
func roiStrikeHoardRequest(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	blob, err := os.ReadFile("../../../captures/ps3/analysis/20260911-spinmetal/pickup-position.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Observations []struct {
			Events  []uint16 `json:"events"`
			Payload string   `json:"payload_hex"`
		} `json:"observations"`
	}
	if err := json.Unmarshal(blob, &source); err != nil || len(source.Observations) != 1 {
		t.Fatal("independent collectible source", err)
	}
	payload, err := hex.DecodeString(source.Observations[0].Payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, bit := range []int{35, 225} {
		writeMSBUintBits(payload, bit, 64, primary.selectedCore.Join.Identity.CharacterKey)
	}
	writeMSBUintBits(payload, 428, 32, uint64(roiStrikeHoardTarget))
	for index, value := range roiStrikeHoardPosition {
		writeMSBUintBits(payload, 460+index*32, 32, uint64(math.Float32bits(value)))
	}
	writeMSBUintBits(payload, 556, 32, 16^0x80000000)
	incident := StoryIncident{Events: source.Observations[0].Events, Payload: payload}
	report, err := DecodeCollectibleIncident(incident)
	if err != nil || !report.ownedBy(primary.selectedCore.Join.Identity.CharacterKey) ||
		report.Target != roiStrikeHoardTarget || report.Position != roiStrikeHoardPosition || report.MapBubble != 16 {
		t.Fatal("retargeted source collectible did not decode", report, err)
	}
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}
