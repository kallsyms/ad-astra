package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func capturedVenusVandalKill(t *testing.T) (SelectedAccountRequest, StoryIncident) {
	t.Helper()
	const path = "../../../testdata/research/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/vandal-kill-frame2381.json"
	encoded, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(encoded)) != "8390c62e70aa5839418ea9bb2aadbf1664ca7c1c6014fe3abf045005eed9b56c" {
		t.Fatal("actual native auxiliary Vandal kill fixture changed", err)
	}
	var frame struct {
		Connection int    `json:"conn_index"`
		Frame      int    `json:"frame_order"`
		Payload    string `json:"payload_hex"`
	}
	if err := json.Unmarshal(encoded, &frame); err != nil || frame.Connection != 4 || frame.Frame != 2381 {
		t.Fatal("native auxiliary kill provenance missing", err)
	}
	payload, err := hex.DecodeString(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	request, err := ParseSelectedAccountRequest(payload)
	if err != nil || request.Kind != SAIncident {
		t.Fatal("native kill envelope changed", err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != 0x2000000011f35ec8 ||
		report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0xf0b819f4 {
		t.Fatal("actual personal Vandal source identity changed", report, err)
	}
	return request, incident
}

func auxiliaryShiplinkWorld(t *testing.T, request SelectedAccountRequest) (*activityInstance, *Session, *Session) {
	t.Helper()
	policy := activityDefinitions[venusPatrolActivity]
	activity := &activityInstance{kind: policy.Kind, selection: venusPatrolActivity, policy: &policy}
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(request.ServiceToken[:]),
		Identity: SelectedAccountJoinIdentity{AccountKey: 91, CharacterKey: 0x2000000011f35ec8}}
	primaryJoin := join
	primaryJoin.ServiceToken = 0xf238bf2fee4e14e6
	primaryCore := &selectedAccountCore{Selection: venusPatrolActivity, Catalog: policy.Catalog,
		Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true,
		Join: primaryJoin, MissionSeed: 0x12345678, Story: &storyMissionState{Started: true}}
	primaryCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(primaryJoin)
	player := initialPlayerSensorState(join.Identity.CharacterKey)
	player.Core = PlayerCore{ContentOrdinal: 20, Unknown08: true, Unknown09: true}
	key := primaryCore.primaryPlayerSensorKey()
	primaryCore.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	primary := &Session{activity: activity, selectedCore: primaryCore, selectedCoreOwned: true, restorationSocket: 1}
	primary.towerBubble.current = &bubbleReference{Index: 160}
	primary.towerBubble.active = true
	worldCore := &selectedAccountCore{Selection: venusPatrolActivity, Catalog: policy.WorldCatalog,
		Role: SelectedAccountCurrentWorldStream, Published: true, ClientSceneInitialized: true, Join: join}
	worldCore.combatAdmissionIdentity = missionCombatAdmissionIdentity(join)
	// Auxiliary services do not own the primary's Ready/Started player handshake.
	world := &Session{activity: activity, selectedCore: worldCore, selectedCoreOwned: true, restorationSocket: 2}
	world.towerBubble.current = &bubbleReference{Index: 160}
	world.towerBubble.active = true
	activity.sockets[0], activity.sockets[1] = primary, world
	return activity, primary, world
}

func TestQuestAuxiliaryKillRequiresSameOwnedPrimaryWorld(t *testing.T) {
	request, incident := capturedVenusVandalKill(t)
	for _, name := range []string{"current", "wrong token", "foreign account", "foreign character", "wrong catalog", "target stream", "old stream", "closed", "withdrawn", "not initialized", "pending load", "pending scene", "other scene", "same ordinal other scene", "primary not started", "primary not ready", "primary disconnected"} {
		t.Run(name, func(t *testing.T) {
			activity, primary, world := auxiliaryShiplinkWorld(t, request)
			input := request
			switch name {
			case "wrong token":
				input.ServiceToken[0]++
			case "foreign account":
				world.selectedCore.Join.Identity.AccountKey++
			case "foreign character":
				world.selectedCore.Join.Identity.CharacterKey++
			case "wrong catalog":
				world.selectedCore.Catalog = "moon_world"
			case "target stream":
				world.selectedCore.Role = SelectedAccountTargetWorldStream
			case "old stream":
				activity.sockets[1] = &Session{}
			case "closed":
				world.closed.Store(true)
			case "withdrawn":
				world.selectedCore.PeerWithdrawn = true
			case "not initialized":
				world.selectedCore.ClientSceneInitialized = false
			case "pending load":
				world.selectedCore.PendingMissionSceneLoad = &WorldLoadReference{Index: 64}
			case "pending scene":
				world.towerBubble.pendingScene = []byte{1}
			case "other scene":
				world.towerBubble.current.Index = 64
			case "same ordinal other scene":
				world.towerBubble.current.Index = 161
			case "primary not started":
				primary.selectedCore.Story.Started = false
			case "primary not ready":
				delete(primary.selectedCore.Senses, primary.selectedCore.primaryPlayerSensorKey())
			case "primary disconnected":
				primary.closed.Store(true)
			}
			proof := activity.questCombatEvidence(world, input, incident)
			if (proof != nil) != (name == "current") {
				t.Fatal("auxiliary source crossed its owned native world boundary", proof)
			}
			if proof != nil {
				lifetime, valid := activity.currentQuestLootLifetime(proof.SourceCharacter)
				if !valid || proof.LifetimeID != lifetime || proof.LifetimeID == questLootLifetimeID(world.selectedCore, 20) {
					t.Fatal("auxiliary kill did not bind the primary pickup lifetime", proof)
				}
			}
		})
	}
}

func runShiplinkMutation(t *testing.T, ctx context.Context, main *Session, action func() error) []outboundMessage {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- action() }()
	var messages []outboundMessage
	for {
		select {
		case batch := <-main.outbound:
			messages = append(messages, batch.messages...)
			if batch.done != nil {
				batch.done <- nil
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			for {
				select {
				case batch := <-main.outbound:
					messages = append(messages, batch.messages...)
				default:
					return messages
				}
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestQuestCapturedAuxiliaryKillAllocatesAndRealPickupCreditsOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	request, _ := capturedVenusVandalKill(t)
	activity, primary, world := auxiliaryShiplinkWorld(t, request)
	store, account, character := newQuestMutationTestStore(t, ctx)
	// Preserve the captured source character identity in this explicit DB fixture.
	character.RuntimeKeyHex = "2000000011f35ec8"
	if _, err := store.DB().ExecContext(ctx, `UPDATE characters SET runtime_key_hex=? WHERE id=?`, character.RuntimeKeyHex, character.ID); err != nil {
		t.Fatal(err)
	}
	const quest = "60000019f99998ce"
	grantKnownBAPQuest(t, store, account, character, 39118, quest)
	activity.id, activity.owner = "actual-venus-auxiliary-kill", account.ID+"/"+character.ID
	if err := game.CreateUnscriptedActivityWithHash(ctx, activity.id, activity.owner, activity.kind, venusPatrolActivity.ActivityHash, store); err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	server := &Server{Store: store, Registry: registry}
	main := &Session{id: "shiplink-main", role: "main", server: server, activity: activity, outbound: make(chan outboundBatch, 4)}
	registry.mainSessions = map[string]map[string]*Session{"host:": {main.id: main}}
	primary.server, world.server = server, server
	world.resourceJoinGeneration = 1
	runShiplinkMutation(t, ctx, main, func() error { return activity.input(ctx, world, request) })
	lifetime, valid := activity.currentQuestLootLifetime(0x2000000011f35ec8)
	state, err := store.ListQuestLootState(ctx, account.ID, character.ID, activity.id, lifetime)
	if !valid || err != nil || len(state.Slots) != 1 || state.Counter != 2 {
		t.Fatal("actual auxiliary kill did not allocate in the primary world", state, err)
	}
	allocation := state.Slots[0]
	if allocation.RawKind != 0x8c35 || allocation.Quantity != 4 || allocation.SourceCharacter != 0x2000000011f35ec8 {
		t.Fatal("native source lost its physical Shiplink descriptor", allocation)
	}
	progress, _ := store.ListQuestProgress(ctx, character.ID)
	for _, current := range progress {
		if current.RuntimeKeyHex == quest && current.Values != [8]int32{} {
			t.Fatal("kill directly credited the collection objective", current)
		}
	}
	var pickup SchemaBitWriter
	pickup.WriteUint(uint64(GeneratedTokenLootPickup), 16)
	pickup.WriteUint(6, 4)
	pickup.WriteUint(uint64(uint32(allocation.SourceSerial)^0x80000000), 32)
	pickup.WriteUint(allocation.SourceCharacter, 64)
	pickup.WriteUint(uint64(uint32(allocation.AllocationID)^0x80000000), 32)
	primary.selectedCore.MissionSeed++ // A different current native world cannot borrow this drop.
	denied := runShiplinkMutation(t, ctx, main, func() error {
		return main.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 900, Payload: pickup.Bytes()})
	})
	if len(denied) != 1 || denied[0].msgID != MsgGeneratedResponse || len(denied[0].payload) != 25 ||
		newBubbleReader(denied[0].payload[4:]).u(4) != uint64(lootPickupRejected)+1 {
		t.Fatal("old physical allocation crossed a native world lifetime", denied)
	}
	primary.selectedCore.MissionSeed--
	for _, contextID := range []uint32{901, 902} {
		messages := runShiplinkMutation(t, ctx, main, func() error {
			return main.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: contextID, Payload: pickup.Bytes()})
		})
		if len(messages) != 2 || messages[0].msgID != MsgResourceList || messages[1].msgID != MsgGeneratedResponse ||
			len(messages[1].payload) != 25 || newBubbleReader(messages[1].payload[4:]).u(4) != 1 {
			t.Fatal("accepted native pickup did not publish current state and typed completion", messages)
		}
	}
	progress, err = store.ListQuestProgress(ctx, character.ID)
	credited := false
	for _, current := range progress {
		credited = credited || current.RuntimeKeyHex == quest && current.Values[0] == 4
	}
	if err != nil || !credited {
		t.Fatal("normal0259 did not credit exactly one original-bound pickup", progress, err)
	}
	runShiplinkMutation(t, ctx, main, func() error { return activity.input(ctx, world, request) })
	state, err = store.ListQuestLootState(ctx, account.ID, character.ID, activity.id, lifetime)
	if err != nil || state.Counter != 2 || len(state.Slots) != 1 || state.Slots[0].RawKind != -1 {
		t.Fatal("replayed kill/pickup resurrected consumed physical loot", state, err)
	}
	var inventory int
	if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM items WHERE character_id=? AND raw_bap_kind=35893`, character.ID).Scan(&inventory); err != nil || inventory != 0 {
		t.Fatal("quest-only pickup invented a persistent material item", inventory, err)
	}
}
