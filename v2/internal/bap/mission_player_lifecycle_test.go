package bap

import (
	"bytes"

	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type playerLifecycleFixtureRow struct {
	BodyHex string `json:"body_hex"`
	SHA256  string `json:"body_sha256"`
}

func (trial playerLifecycleTrial) player(t *testing.T, sequence uint32, dead bool) {
	t.Helper()
	trial.primary.mu.Lock()
	ordinal := trial.primary.restorationWire().current.Index >> 3
	epoch := trial.primary.restorationWire().sensorEpoch
	key := trial.primary.selectedCore.primaryPlayerSensorKey()
	trial.primary.mu.Unlock()
	state := initialPlayerSensorState(0)
	state.Core = PlayerCore{ContentOrdinal: ordinal, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true, Unknown0A: dead}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(epoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := state.write(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, writer.Bytes(), 0))
}

func (trial playerLifecycleTrial) respawnRequest(t *testing.T, source *Session) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(lifecycleFixtureBody(t, trial.fixture.Hardware["56885"]))
	if err != nil {
		t.Fatal(err)
	}
	// Rebind only the captured first character to this actual Queen admission.
	// The exact original incident/F12 pairs are independently decoded below.
	writeMSBUintBits(incident.Payload, 35, 64, trial.primary.selectedCore.Join.Identity.CharacterKey)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(source.serviceToken, SAIncident, body, 0)
}

func (trial playerLifecycleTrial) stopCountdown(t *testing.T) {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if timer := trial.activity.checkpoint.timer; timer != nil {
		timer.Stop()
		trial.activity.checkpoint.timer = nil
	}
}

func (trial playerLifecycleTrial) drain(t *testing.T) error {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.drain(t.Context())
}

type playerLifecycleFixture struct {
	Queen    map[string]playerLifecycleFixtureRow `json:"queen"`
	Hardware map[string]playerLifecycleFixtureRow `json:"hardware"`
}

func capturedPlayerLifecycle(t *testing.T) playerLifecycleFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/mission-current-world-player-lifecycle.json")
	if err != nil {
		t.Fatal("independent lifecycle capture changed", err)
	}
	var fixture playerLifecycleFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func lifecycleFixtureBody(t *testing.T, row playerLifecycleFixtureRow) []byte {
	t.Helper()
	body, err := hex.DecodeString(row.BodyHex)
	if err != nil {
		t.Fatal("native lifecycle body changed", err)
	}
	return body
}

type playerLifecycleTrial struct {
	main, primary, world *Session
	activity             *activityInstance
	fixture              playerLifecycleFixture
}

func queenPlayerLifecycleTrial(t *testing.T) playerLifecycleTrial {
	t.Helper()
	// Keep one-time immutable package decoding outside the protocol request
	// deadline, as in the Queen auxiliary checkpoint fixtures.
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Match the captured incident subject through normal stored account/Join
	// identity. Native primary F12 itself legitimately senses CharacterKey0.
	if _, err := main.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?", "2000000011f35ec8", character.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{
		ID: main.id, AccountID: account.ID, CharacterID: character.ID, Kind: "main",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := main.resourceActivity.selectActivity(queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	primary, _ := admitTriggerReporter(t, main, t.Name()+"-primary", 901)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, primary, 224)
	trial := playerLifecycleTrial{main: main, primary: primary, activity: main.missionInstance(), fixture: capturedPlayerLifecycle(t)}
	trial.sense(t, "711")
	trial.sense(t, "1236")
	missionSequenceCurrent(t, primary, 32)
	if !trial.activity.effectiveRespawnRestriction(primary) {
		t.Fatal("actual Queen early Started/current admission did not publish restriction")
	}
	world, _ := admitTriggerReporter(t, main, t.Name()+"-world", 902)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, world, 32)
	trial.world = world
	if world.selectedCore.Role != SelectedAccountCurrentWorldStream || world.activity != nil || world.restorationSocket != 0 {
		t.Fatal("fixture lacks the native unbound current-world route")
	}
	t.Cleanup(func() {
		trial.activity.mu.Lock()
		defer trial.activity.mu.Unlock()
		trial.activity.checkpoint.cancel()
	})
	return trial
}

func (trial playerLifecycleTrial) sense(t *testing.T, frame string) {
	t.Helper()
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06,
		lifecycleFixtureBody(t, trial.fixture.Queen[frame]), 0))
}

func (trial playerLifecycleTrial) death(t *testing.T, source *Session) {
	t.Helper()
	runTriggerAdmissionRequest(t, source, NewSelectedAccountRequest(source.serviceToken, SAIncident,
		lifecycleFixtureBody(t, trial.fixture.Queen["2507"]), 0))
}

func (trial playerLifecycleTrial) deathSerial(t *testing.T, source *Session, serial uint32) {
	t.Helper()
	incident, err := DecodeStoryIncident(lifecycleFixtureBody(t, trial.fixture.Queen["2507"]))
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, source, NewSelectedAccountRequest(source.serviceToken, SAIncident, body, 0))
}

func (trial playerLifecycleTrial) events(t *testing.T, kind string) []game.Event {
	t.Helper()
	rows, err := trial.main.server.Store.DB().QueryContext(t.Context(), "SELECT event_json FROM game_events WHERE instance_id=? ORDER BY revision", trial.activity.id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var found []game.Event
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var event game.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		if event.Type == kind {
			found = append(found, event)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return found
}

func TestQueenNativeCurrentWorldDeathUsesOwnedPrimaryLifecycle(t *testing.T) {
	t.Parallel()
	for _, primaryFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(primaryFirst), func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			first, second := trial.world, trial.primary
			if primaryFirst {
				first, second = second, first
			}
			trial.death(t, first)
			trial.death(t, second)
			trial.death(t, first)
			events := trial.events(t, "combat.report")
			if len(events) != 1 || events[0].Data["checkpointWipe"] != true ||
				events[0].Data["solo"] != true || trial.activity.checkpoint.state == nil ||
				trial.activity.game.Snapshot().State["interrupted"] != true {
				t.Fatal("native current-world death did not qualify exactly one owned wipe", events)
			}
			if len(trial.events(t, "combat.death-statistics")) != 1 || trial.world.activity != nil || trial.world.restorationSocket != 0 {
				t.Fatal("deduplication changed statistics or granted world mission authority")
			}
		})
	}
}

func TestQueenCurrentWorldDeathWaitsForActualPrimaryWitness(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.death(t, trial.world)
	if trial.activity.playerLifecycle == nil || trial.activity.checkpointLife.dead || len(trial.events(t, "combat.report")) != 0 {
		t.Fatal("C12-first evidence invented a primary death")
	}
	// Another alive-state update can have been queued on the primary TCP
	// stream before the world incident; it is not a positive resurrection.
	trial.player(t, 4, false)
	trial.player(t, 5, false)
	trial.player(t, 6, true)
	if trial.activity.playerLifecycle != nil || trial.activity.checkpoint.state == nil || len(trial.events(t, "combat.report")) != 1 {
		t.Fatal("later committed actual primary death did not continue the one-shot world incident")
	}
}

func TestOriginalHardwareLifecycleHasBothOrderedWitnessesAndZeroCharacter(t *testing.T) {
	t.Parallel()
	fixture := capturedPlayerLifecycle(t)
	for frame, dead := range map[string]bool{"56794": false, "56829": true, "56886": false} {
		decoded, err := DecodeStorySense(lifecycleFixtureBody(t, fixture.Hardware[frame]))
		if err != nil || len(decoded.Records) == 0 || decoded.Records[0].PlayerState == nil {
			t.Fatal("original primary hardware state did not decode", frame, err)
		}
		player := decoded.Records[0].PlayerState
		if !player.Core.Ready() || !player.Core.Started() || player.Core.Unknown0A != dead || player.CharacterKey != 0 {
			t.Fatal("original incident-correlated state differs", frame, player)
		}
	}
	death, err := DecodeStoryIncident(lifecycleFixtureBody(t, fixture.Hardware["56828"]))
	if err != nil {
		t.Fatal(err)
	}
	if kind, _, _ := classifyMissionCombat(death); kind != "death" {
		t.Fatal("original preceding world death changed")
	}
	respawn, err := DecodeStoryIncident(lifecycleFixtureBody(t, fixture.Hardware["56885"]))
	if err != nil {
		t.Fatal(err)
	}
	if _, valid := classifyMissionRespawn(respawn); !valid {
		t.Fatal("original preceding world respawn changed")
	}
}

func TestQueenCurrentWorldRespawnUsesNewerLivePrimaryAndPreservesEncounter(t *testing.T) {
	t.Parallel()
	for _, liveFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(liveFirst), func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			trial.death(t, trial.world)
			trial.stopCountdown(t)
			before := trial.activity.game.Snapshot().State
			if !reflect.DeepEqual(before["checkpointTarget"], map[string]any{
				"scene": "citadel", "phase": "approach", "index": float64(32), "epoch": float64(2),
			}) {
				t.Fatal("fixture lacks the exact owned Queen checkpoint target", before["checkpointTarget"])
			}
			if liveFirst {
				trial.player(t, 5, false)
			}
			runTriggerAdmissionRequest(t, trial.world, trial.respawnRequest(t, trial.world))
			if !liveFirst {
				if !trial.activity.checkpointLife.dead || trial.activity.playerLifecycle == nil || trial.activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("world respawn invented a primary live witness")
				}
				trial.player(t, 5, false)
			}
			runTriggerAdmissionRequest(t, trial.primary, trial.respawnRequest(t, trial.primary))
			before["interrupted"] = false
			delete(before, "checkpointTarget")
			after := trial.activity.game.Snapshot().State
			_, retainedTarget := after["checkpointTarget"]
			if retainedTarget || !reflect.DeepEqual(before, after) || trial.activity.checkpointLife.dead ||
				trial.activity.checkpoint.state != nil || trial.activity.playerLifecycle != nil || len(trial.events(t, "player.respawned")) != 1 {
				t.Fatal("qualified revive did not preserve exact live encounter/deduplicate routes", before, after)
			}
		})
	}
}

type lifecycleCountdownFailureConn struct {
	*missionMembershipCaptureConn
	failCountdown bool
}

func (conn *lifecycleCountdownFailureConn) Write(data []byte) (int, error) {
	conn.mu.Lock()
	start := len(conn.responses)
	conn.mu.Unlock()
	n, err := conn.missionMembershipCaptureConn.Write(data)
	if err != nil {
		return n, err
	}
	conn.mu.Lock()
	defer conn.mu.Unlock()
	for _, response := range conn.responses[start:] {
		if !conn.failCountdown || response.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			return 0, err
		}
		for _, record := range parsed.Records {
			if record.Key.Variant != 34 {
				continue
			}
			wipe, err := readHardWipeRecord(record.initialSensorRecord)
			if err == nil && wipe.Timer.Running {
				return len(data) / 2, io.ErrClosedPipe
			}
		}
	}
	return n, nil
}

func TestQueenOneShotWorldDeathContinuesAfterStatisticsAndCountdownFailures(t *testing.T) {
	t.Parallel()
	for _, countdownOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(countdownOnly), func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			conn := &lifecycleCountdownFailureConn{missionMembershipCaptureConn: &missionMembershipCaptureConn{
				key: bytes.Clone(trial.primary.crypto.key), nonce: bytes.Clone(trial.primary.crypto.txNonce), fail: !countdownOnly,
			}, failCountdown: countdownOnly}
			trial.primary.mu.Lock()
			trial.primary.conn = conn
			trial.primary.mu.Unlock()
			request := NewSelectedAccountRequest(trial.world.serviceToken, SAIncident, lifecycleFixtureBody(t, trial.fixture.Queen["2507"]), 0)
			if err := trial.world.handleGeneratedStory(t.Context(), request); err == nil {
				t.Fatal("injected one-shot world publication failure did not happen")
			}
			for range 2 {
				if err := trial.drain(t); err == nil || trial.activity.playerLifecycle == nil {
					t.Fatal("ordinary drain lost the frozen one-shot lifecycle", err)
				}
			}
			if !countdownOnly && (trial.activity.checkpointLife.dead || len(trial.events(t, "combat.report")) != 0) {
				t.Fatal("unreceived statistics projection admitted checkpoint death")
			}
			conn.mu.Lock()
			conn.fail, conn.failCountdown = false, false
			conn.mu.Unlock()
			if err := trial.drain(t); err != nil {
				t.Fatal(err)
			}
			trial.stopCountdown(t)
			if trial.activity.playerLifecycle != nil || !trial.activity.checkpoint.countdownPublished ||
				trial.activity.checkpoint.pending != nil || len(trial.events(t, "combat.report")) != 1 || len(trial.events(t, "combat.death-statistics")) != 1 {
				t.Fatal("drain-only retry failed or duplicated the one received death")
			}
		})
	}
}

func TestQueenWorldRespawnAdoptsLiveWitnessForNextLife(t *testing.T) {
	t.Parallel()
	for _, nextPrimary := range []bool{false, true} {
		t.Run(fmt.Sprint(nextPrimary), func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			trial.death(t, trial.world)
			trial.stopCountdown(t)
			trial.player(t, 5, false)
			runTriggerAdmissionRequest(t, trial.world, trial.respawnRequest(t, trial.world))
			if !trial.activity.observeCheckpointLife() || trial.activity.checkpointLife.dead {
				t.Fatal("received world revive stranded its already committed live witness")
			}
			source := trial.world
			if nextPrimary {
				source = trial.primary
			}
			trial.deathSerial(t, source, 0x6345e119)
			if !nextPrimary && trial.activity.playerLifecycle == nil {
				t.Fatal("next C12-first life lost its incident before terminal F12")
			}
			// An already consumed historical duplicate cannot replace new B.
			trial.death(t, trial.world)
			trial.player(t, 6, true)
			trial.stopCountdown(t)
			if len(trial.events(t, "combat.report")) != 2 || !trial.activity.checkpointLife.dead || trial.activity.checkpoint.state == nil {
				t.Fatal("second life did not qualify exactly once without a repeated alive F12")
			}
		})
	}
}

func TestQueenPrimaryDeathUpgradesWorldEvidenceWithoutTerminalF12(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.death(t, trial.world)
	if trial.activity.playerLifecycle == nil || trial.activity.checkpointLife.dead {
		t.Fatal("world evidence bypassed primary terminal witness")
	}
	trial.death(t, trial.primary)
	trial.stopCountdown(t)
	if !trial.activity.checkpointLife.dead || trial.activity.checkpoint.state == nil || len(trial.events(t, "combat.report")) != 1 {
		t.Fatal("trusted primary copy lost its existing direct incident authority")
	}
	// Sparse primary traffic need not expose an intermediate raw0A=true.
	// The fresh live report still must exceed the trusted death's F12 floor.
	runTriggerAdmissionRequest(t, trial.world, trial.respawnRequest(t, trial.world))
	if !trial.activity.checkpointLife.dead {
		t.Fatal("old alive F12 resurrected a trusted primary death")
	}
	trial.player(t, 4, false)
	if trial.activity.checkpointLife.dead || trial.activity.checkpoint.state != nil || len(trial.events(t, "player.respawned")) != 1 {
		t.Fatal("newer actual live witness failed to resolve sparse primary death")
	}
}

func TestQueenPendingWorldDeathRetiresOnScopeLoss(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"primary-current", "world-current", "withdrawal", "world-core", "primary-core", "world-lease", "load-epoch"} {
		t.Run(name, func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.death(t, trial.world)
			if trial.activity.playerLifecycle == nil {
				t.Fatal("missing scoped pending incident")
			}
			switch name {
			case "primary-current":
				missionSequenceCurrent(t, trial.primary, 224)
			case "world-current":
				missionSequenceCurrent(t, trial.world, 224)
			case "withdrawal":
				missionSequenceCurrent(t, trial.primary, -1)
			case "world-core":
				trial.world.mu.Lock()
				replacement := *trial.world.selectedCore
				trial.world.selectedCore = &replacement
				trial.world.mu.Unlock()
			case "primary-core":
				trial.primary.mu.Lock()
				replacement := *trial.primary.selectedCore
				trial.primary.selectedCore = &replacement
				trial.primary.mu.Unlock()
			case "world-lease":
				trial.main.mu.Lock()
				delete(trial.main.activityServiceLeases, trial.world.id)
				trial.main.mu.Unlock()
			case "load-epoch":
				trial.primary.mu.Lock()
				trial.primary.restorationWire().sensorEpoch++
				trial.primary.mu.Unlock()
			}
			if err := trial.drain(t); err != nil {
				t.Fatal(err)
			}
			if trial.activity.playerLifecycle != nil || trial.activity.checkpointLife.dead || len(trial.events(t, "combat.report")) != 0 {
				t.Fatal("obsolete world evidence entered a new admission")
			}
		})
	}
}

func TestQueenWorldDeathRequiresCurrentActorMapEpochAndLease(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"wrong-actor", "wrong-token", "wrong-generation", "wrong-world-map", "wrong-primary-map", "old-player-epoch", "different-connection"} {
		t.Run(name, func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			request := NewSelectedAccountRequest(trial.world.serviceToken, SAIncident, lifecycleFixtureBody(t, trial.fixture.Queen["2507"]), 0)
			source := trial.world
			switch name {
			case "wrong-actor":
				incident, err := DecodeStoryIncident(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				writeMSBUintBits(incident.Payload, 35, 64, 77)
				request.Body, err = incident.Marshal()
				if err != nil {
					t.Fatal(err)
				}
			case "wrong-token":
				request.ServiceToken[0] ^= 1
			case "wrong-generation":
				trial.world.mu.Lock()
				trial.world.resourceJoinGeneration++
				trial.world.mu.Unlock()
			case "wrong-world-map":
				missionSequenceCurrent(t, trial.world, 224)
			case "wrong-primary-map":
				missionSequenceCurrent(t, trial.primary, 224)
			case "old-player-epoch":
				trial.primary.mu.Lock()
				key := trial.primary.selectedCore.primaryPlayerSensorKey()
				player := trial.primary.selectedCore.Senses[key]
				player.LoadEpoch++
				trial.primary.selectedCore.Senses[key] = player
				trial.primary.mu.Unlock()
			case "different-connection":
				source, _ = admitTriggerReporter(t, trial.main, t.Name()+"-new-unready-world", 903)
				request.ServiceToken = source.serviceToken
			}
			// Wrong service tokens may be rejected before this observer. Neither
			// rejection nor accepted statistics can create mission authority.
			_ = source.handleGeneratedStory(t.Context(), request)
			if trial.activity.checkpointLife.dead || trial.activity.checkpoint.state != nil || len(trial.events(t, "combat.report")) != 0 {
				t.Fatal("foreign/stale incident entered owned primary lifecycle", name)
			}
		})
	}
}

func TestQueenWorldDeathRechecksRestrictionAfterRetention(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.death(t, trial.world)
	// Model a policy boundary changing within this same native scene/epoch.
	// No transport change may be required to retire an ON-interval incident.
	policy := *trial.activity.policy
	policy.RespawnRestriction = unrestrictedRespawnPolicy()
	trial.activity.policy = &policy
	trial.player(t, 4, true)
	trial.deathSerial(t, trial.world, 0x6345e119)
	if trial.activity.playerLifecycle != nil || trial.activity.checkpointLife.dead ||
		len(trial.events(t, "combat.report")) != 0 || trial.activity.game.Snapshot().State["interrupted"] == true ||
		len(trial.events(t, "combat.death-statistics")) != 2 {
		t.Fatal("current unrestricted world death gained personal/mission effects")
	}
}

func TestQueenWorldRespawnRetiresUncorroboratedDeath(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.death(t, trial.world)
	runTriggerAdmissionRequest(t, trial.world, trial.respawnRequest(t, trial.world))
	trial.player(t, 4, true)
	if trial.activity.playerLifecycle != nil || trial.activity.checkpointLife.dead || len(trial.events(t, "combat.report")) != 0 {
		t.Fatal("positive actual respawn failed to retire unconsumed old death evidence")
	}
}

func TestQueenAlreadyAttachedWorldDeduplicatesPrimaryLifecycle(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	// The authored auxiliary ownership path is independently covered by its
	// adapter tests. Here an already bound socket exercises the common join;
	// the bridge must neither require unbound status nor attach anything.
	trial.activity.mu.Lock()
	trial.world.mu.Lock()
	trial.world.activity, trial.world.restorationSocket = trial.activity, 2
	trial.activity.sockets[1] = trial.world
	trial.world.mu.Unlock()
	trial.activity.mu.Unlock()
	trial.sense(t, "2506")
	trial.death(t, trial.world)
	trial.death(t, trial.primary)
	trial.stopCountdown(t)
	if len(trial.events(t, "combat.report")) != 1 || trial.activity.checkpoint.state == nil || trial.world.restorationSocket != 2 {
		t.Fatal("already attached world report was swallowed or duplicated")
	}
}

func TestQueenOneShotWorldDeathSurvivesEarlierDeferredPublisher(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.sense(t, "2506")
	conn := &missionMembershipCaptureConn{key: bytes.Clone(trial.primary.crypto.key), nonce: bytes.Clone(trial.primary.crypto.txNonce)}
	trial.primary.mu.Lock()
	trial.primary.conn = conn
	trial.primary.mu.Unlock()
	// Establish an actual received off->on control owner whose follow-up
	// snapshot fails, using the existing production delivery fixture.
	original := trial.activity.policy
	off := *original
	off.RespawnRestriction = unrestrictedRespawnPolicy()
	trial.activity.policy = &off
	if err := trial.drain(t); err != nil {
		t.Fatal(err)
	}
	trial.activity.policy = original
	_, pending := failedRestrictionSnapshotFor(t, darknessParticipantTrial{trial.activity, trial.primary, conn}, 32)
	if !trial.primary.selectedCore.MissionPublishing || !pending.batch.receipt.written.Load() {
		t.Fatal("fixture lacks received native ON behind failed deferred snapshot")
	}
	conn.mu.Lock()
	conn.fail = false
	conn.mu.Unlock()
	trial.death(t, trial.world) // Exactly once; stats drain resumes the old owner.
	trial.stopCountdown(t)
	if trial.activity.respawnRestriction != nil || trial.primary.selectedCore.MissionPublishing ||
		trial.activity.checkpoint.state == nil || len(trial.events(t, "combat.report")) != 1 {
		t.Fatal("earlier retained publisher discarded one-shot death evidence")
	}
}

func TestWorldRespawnSurvivesSharedSceneAdvanceForSameDeadNativeLife(t *testing.T) {
	t.Parallel()
	trials := darknessPairTrial(t)
	host, guest := trials[0], trials[1]
	for _, member := range trials {
		// The pair helper settles Current directly. Establish its actual
		// occurrence before recording death; the first native F12 must not
		// become a new arrival that correctly retires that older dead scope.
		reportObservedMissionCurrent(t, member, 64)
		member.reconcile(t)
	}
	main := host.session.associatedMain()
	world, _ := admitTriggerReporter(t, main, t.Name()+"-world", 904)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, world, 64)
	trial := playerLifecycleTrial{main: main, primary: host.session, world: world, activity: host.activity, fixture: capturedPlayerLifecycle(t)}
	host.activity.mu.Lock()
	solo, team, wipe := host.activity.checkpointDeathQualification(host.session, "split-native-death")
	deathParticipant := host.activity.checkpointLife.participant
	host.activity.mu.Unlock()
	if solo || team || wipe || !host.activity.checkpointLife.dead || guest.activity.checkpointLife.dead || deathParticipant.occurrence == 0 {
		t.Fatal("fixture needs one dead admitted player and a live survivor")
	}
	trial.player(t, 2, true)
	if !host.activity.checkpointLife.dead || host.activity.checkpointLife.participant != deathParticipant {
		t.Fatal("dead primary feedback changed the established native life")
	}
	runTriggerAdmissionRequest(t, world, trial.respawnRequest(t, world))
	if host.activity.playerLifecycle == nil {
		t.Fatal("C12-first world respawn did not wait for primary live proof")
	}
	// The live peer advances shared script state. Host and world keep their
	// exact old native Current, admission, sensor epoch and death sequence.
	host.activity.mu.Lock()
	err := host.activity.game.Dispatch(t.Context(), game.Event{ID: "split-live-peer-advance", Type: "strike.scene.ready",
		Data: map[string]any{"id": "route-9-0", "epoch": 1, "observationEpoch": 0}})
	if err == nil {
		err = host.activity.drain(t.Context())
	}
	host.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	before := host.activity.game.Snapshot().State
	if before["scene"] != "route-9-0" || host.activity.playerLifecycle == nil || !host.activity.checkpointLife.dead {
		t.Fatal("shared script transition lost the still-dead native life", before)
	}
	trial.player(t, 3, false)
	after := host.activity.game.Snapshot().State
	events := trial.events(t, "player.respawned")
	// This personal respawn does not constitute a new native Current arrival.
	// Keep the survivor's shared scene and all earned state exactly unchanged;
	// the retained respawn still carries its original dead-life scope.
	if host.activity.playerLifecycle != nil || host.activity.checkpointLife.dead ||
		!host.activity.checkpointLife.readyWitness || len(events) != 1 ||
		events[0].Data["scene"] != "lunar" || events[0].Data["epoch"] != float64(1) ||
		!reflect.DeepEqual(before, after) {
		t.Fatal("later owned live F12 failed personal resurrection or changed earned encounter state", events, before, after)
	}
	enterObservedMissionScene(t, host, 56, 4, true)
	returned := host.activity.game.Snapshot().State
	if returned["scene"] != "route-7-0" || returned["sceneEpoch"] != before["sceneEpoch"].(float64)+1 {
		t.Fatal("later actual Current transition could not move the shared scene", returned)
	}
}

func TestQueenTrustedPrimaryRespawnRetainsOwnedClearWithoutRepeatedPlayerState(t *testing.T) {
	t.Parallel()
	trial := queenPlayerLifecycleTrial(t)
	trial.sense(t, "2506")
	trial.death(t, trial.world)
	trial.stopCountdown(t)
	before := trial.activity.game.Snapshot().State
	if !reflect.DeepEqual(before["checkpointTarget"], map[string]any{
		"scene": "citadel", "phase": "approach", "index": float64(32), "epoch": float64(2),
	}) {
		t.Fatal("fixture lacks the exact owned Queen checkpoint target", before["checkpointTarget"])
	}
	conn := &missionMembershipCaptureConn{key: bytes.Clone(trial.primary.crypto.key), nonce: bytes.Clone(trial.primary.crypto.txNonce), fail: true}
	trial.primary.mu.Lock()
	// The exact armed owner must not require a repeated current F12 to retain
	// its trusted primary respawn, unlike an unbound world evidence source.
	delete(trial.primary.selectedCore.Senses, trial.primary.selectedCore.primaryPlayerSensorKey())
	trial.primary.conn = conn
	trial.primary.mu.Unlock()
	respawn := trial.respawnRequest(t, trial.primary)
	if err := trial.primary.handleGeneratedStory(t.Context(), respawn); err == nil {
		t.Fatal("failed clear publication was accepted")
	}
	if trial.activity.checkpoint.respawnEvent == nil || trial.activity.checkpoint.pending == nil ||
		trial.activity.playerLifecycle != nil || len(trial.events(t, "player.respawned")) != 0 {
		t.Fatal("owned primary respawn was swallowed before its clear continuation")
	}
	conn.mu.Lock()
	conn.fail = false
	conn.mu.Unlock()
	ordinary := NewSelectedAccountRequest(trial.primary.serviceToken, SARefreshInspirations, []byte{0x80, 0, 0, 0}, 0)
	runTriggerAdmissionRequest(t, trial.primary, ordinary)
	trial.player(t, 5, false)
	runTriggerAdmissionRequest(t, trial.primary, respawn)
	runTriggerAdmissionRequest(t, trial.world, trial.respawnRequest(t, trial.world))
	before["interrupted"] = false
	delete(before, "checkpointTarget")
	after := trial.activity.game.Snapshot().State
	_, retainedTarget := after["checkpointTarget"]
	if retainedTarget || trial.activity.checkpoint.state != nil || trial.activity.checkpoint.pending != nil ||
		trial.activity.checkpointLife.dead || len(trial.events(t, "player.respawned")) != 1 ||
		!reflect.DeepEqual(before, after) {
		t.Fatal("owned clear failed exact cancellation or canonical route deduplication", before, after)
	}

	// A consumed respawn A must not clear B's retained failed countdown.
	trial.player(t, 6, true)
	failed := &lifecycleCountdownFailureConn{missionMembershipCaptureConn: &missionMembershipCaptureConn{
		key: bytes.Clone(trial.primary.crypto.key), nonce: bytes.Clone(trial.primary.crypto.txNonce),
	}, failCountdown: true}
	trial.primary.mu.Lock()
	trial.primary.conn = failed
	trial.primary.mu.Unlock()
	incident, err := DecodeStoryIncident(lifecycleFixtureBody(t, trial.fixture.Queen["2507"]))
	if err != nil {
		t.Fatal(err)
	}
	writeMSBUintBits(incident.Payload, 0, 32, 0x6345e119)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.world.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.world.serviceToken, SAIncident, body, 0)); err == nil {
		t.Fatal("new death countdown failure did not happen")
	}
	pending := trial.activity.playerLifecycle
	if pending == nil {
		t.Fatal("new death lost its pending countdown evidence")
	}
	if err := trial.primary.handleGeneratedStory(t.Context(), respawn); err == nil {
		t.Fatal("old respawn suppressed retry of B's failed countdown")
	}
	if trial.activity.playerLifecycle != pending || !trial.activity.checkpointLife.dead ||
		trial.activity.checkpoint.respawnEvent != nil || len(trial.events(t, "player.respawned")) != 1 {
		t.Fatal("historical consumed respawn cancelled a newer owned death")
	}
	failed.mu.Lock()
	failed.failCountdown = false
	failed.mu.Unlock()
	if err := trial.drain(t); err != nil {
		t.Fatal(err)
	}
	trial.stopCountdown(t)
}

func TestPrimaryRespawnCannotBorrowDifferentCheckpointAdmission(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"different-core", "different-generation", "world-source"} {
		t.Run(name, func(t *testing.T) {
			trial := queenPlayerLifecycleTrial(t)
			trial.sense(t, "2506")
			trial.death(t, trial.world)
			trial.stopCountdown(t)
			source := trial.primary
			trial.primary.mu.Lock()
			delete(trial.primary.selectedCore.Senses, trial.primary.selectedCore.primaryPlayerSensorKey())
			switch name {
			case "different-core":
				replacement := *trial.primary.selectedCore
				trial.primary.selectedCore = &replacement
			case "different-generation":
				trial.primary.resourceJoinGeneration++
			case "world-source":
				source = trial.world
			}
			trial.primary.mu.Unlock()
			trial.activity.mu.Lock()
			event := game.Event{Type: "player.respawned", Data: map[string]any{"scene": "citadel", "epoch": 2}}
			_, err := trial.activity.retainMissionPlayerLifecycle(t.Context(), source, SelectedAccountRequest{ServiceToken: source.serviceToken}, event, "different-owner")
			trial.activity.mu.Unlock()
			if err != nil || trial.activity.checkpoint.respawnEvent != nil || trial.activity.playerLifecycle != nil || len(trial.events(t, "player.respawned")) != 0 {
				t.Fatal("foreign operation borrowed trusted primary checkpoint continuation", err)
			}
		})
	}
}
