package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type shadowCheckpointNativeFrame struct {
	Frame      int                 `json:"frame"`
	UTC        string              `json:"utc"`
	Kind       SelectedAccountKind `json:"kind"`
	KindName   string              `json:"kind_name"`
	BodyHex    string              `json:"body_hex"`
	BodySize   int                 `json:"body_size"`
	BodySHA256 string              `json:"body_sha256"`
}

func (frame shadowCheckpointNativeFrame) body(t *testing.T) []byte {
	t.Helper()
	body, err := hex.DecodeString(frame.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if len(body) != frame.BodySize || hex.EncodeToString(digest[:]) != frame.BodySHA256 {
		t.Fatalf("native frame%d body provenance mismatch", frame.Frame)
	}
	return body
}

// This is the actual first reload input sequence from the failed 2026-10-15
// Shadow trial. It independently exercises the transport adapter, player
// observation and scene planner; no checkpoint readiness or phase is seeded.
func TestShadowCallCheckpointCapturedFirstReload(t *testing.T) {
	for _, competingDeath := range []bool{false, true} {
		name := "reload_inputs"
		if competingDeath {
			name = "owned_death_during_reload"
		}
		t.Run(name, func(t *testing.T) {
			testShadowCallCheckpointCapturedFirstReload(t, competingDeath)
		})
	}
}

func testShadowCallCheckpointCapturedFirstReload(t *testing.T, competingDeath bool) {
	t.Helper()
	const fixturePath = "../../testdata/research/rpcs3/analysis/20261015-sleeper-shadow-checkpoint/native-first-reload.json"
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ConnectionIndex int `json:"connection_index"`
		Window          struct {
			TimeoutUTC       string `json:"timeout_utc"`
			FirstExtra4Frame int    `json:"first_extra4_frame"`
		} `json:"window"`
		Current shadowCheckpointNativeFrame   `json:"latest_pre_timeout_current"`
		Player  shadowCheckpointNativeFrame   `json:"latest_pre_timeout_player_sense"`
		Frames  []shadowCheckpointNativeFrame `json:"frames"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.ConnectionIndex != 1 || fixture.Window.FirstExtra4Frame != 776 || len(fixture.Frames) != 19 {
		t.Fatal("unexpected native reload fixture scope")
	}
	timeoutAt, err := time.Parse(time.RFC3339Nano, fixture.Window.TimeoutUTC)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := checkpointPlayerTestStore(t, ctx)
	owner := account.ID + "/" + character.ID
	runtime, err := game.OpenDefinition(ctx, t.Name(), owner, game.ShadowCallDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(kind string, extra map[string]any) {
		t.Helper()
		state := runtime.Snapshot().State
		values := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
		for key, value := range extra {
			values[key] = value
		}
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprintf("native-setup/%s", kind), Type: kind, Data: values}); err != nil {
			t.Fatal(err)
		}
	}
	startAt := timeoutAt.Add(-game.ShadowCallDuration).UnixMilli()
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": startAt})
	send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": startAt + 60000})
	send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "one-earned-native-wizard", "authorityGeneration": 1, "atUnixMilli": startAt + 90000})
	if state := runtime.Snapshot().State; state["phase"] != "wizards" || state["wizardKills"] != float64(1) {
		t.Fatal("real Shadow script did not earn the chest and one Wizard", state)
	}
	send("strike.shadow.elapsed", map[string]any{"deadline": float64(timeoutAt.UnixMilli()), "atUnixMilli": timeoutAt.UnixMilli()})
	if state := runtime.Snapshot().State; state["phase"] != "failed" || state["interrupted"] != true || state["checkpointRequired"] != true {
		t.Fatal("real Shadow timeout did not require checkpoint recovery", state)
	}
	// These commands predate the checkpoint. Consume them before installing
	// the transport trial, whose scene initialization supplies current state.
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	definition := shadowCallDefinition()
	scene, err := destinationPackageScene(definition.Catalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	namedPlayer, err := scene.sensorNamed(fmt.Sprintf("%08x", layout.Registry), "players[0]", 12)
	if err != nil {
		t.Fatal(err)
	}
	playerKey, err := namedPlayer.sensorKey()
	if err != nil || playerKey != (StorySensorKey{0x4786c0e0, 12, 5}) || layout.FirstPlayer != playerKey.Index {
		t.Fatalf("named source admission key=%+v layout=%+v: %v", playerKey, layout, err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{id: t.Name(), kind: definition.Kind, selection: shadowCallSelection, policy: &definition, game: runtime, owner: owner}
	server := &Server{Store: store, Registry: NewRegistry(), RequireAuthentication: true}
	main := &Session{id: t.Name() + "/main", role: "main", server: server, authenticatedAccountID: account.ID, activity: activity}
	server.Registry.register(main)
	t.Cleanup(func() { server.Registry.unregister(main.id) })
	session := &Session{id: t.Name() + "/primary", role: "activity", server: server, authenticatedAccountID: account.ID,
		activity: activity, restorationSocket: 1, outbound: make(chan outboundBatch, 8), selectedCoreOwned: true}
	activity.sockets[0] = session
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: 1}}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: shadowCallSelection, Definition: definition.Global,
		Admission: &layout, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: characterKey, Published: true,
		ClientSceneInitialized: true, Story: &storyMissionState{Kind: definition.Kind, Ready: true, Started: true},
		Join: join, Membership: initialSelectedAccountMembership(join),
		MissionAuthority: map[StorySensorKey]missionSensorState{}, VisitedSensors: map[StorySensorKey]bool{}, VisitedScenes: map[int32]bool{}}
	// Use the serving constructor, including managed cold-admission B0-off.
	// Calling only the mission initializer would retain its historical B0-on
	// baseline and conceal a timeout countdown that accidentally re-enables it.
	if _, err := core.buildDestinationSensorSnapshot(8, true, true); err != nil {
		t.Fatal(err)
	}
	session.selectedCore = core
	if !activity.checkpointSolo(session) {
		t.Fatal("admitted source membership did not establish solo ownership")
	}
	current, ok := decodeWorldAuthority(fixture.Current.body(t))
	if !ok || current.Current == nil || current.Current.Index != 8 || current.Current.Hash != shadowCallGantrySpawn {
		t.Fatal("missing actual pre-timeout Current authority")
	}
	wire := session.restorationWire()
	wire.current = &current.Current.bubbleReference
	wire.members = make([]bubbleMember, 40)
	for index := range wire.members {
		wire.members[index].Index = -1
	}
	wire.members[1] = bubbleMember{Index: current.Current.Index, Kind: 0, Owner: 1, Group: 0, Ready: true, Unknown20: 1}
	wire.revision = 5
	wire.sensorOwner = characterKey
	wire.sensorOwners[1] = bubbleSensorOwner{owner: characterKey, enabled: true, generation: 1}
	wire.sensorSequence = 2775
	// Acknowledged outbound writes exercise the same frozen delivery receipts
	// used by the live adapter. The test does not mutate native admission state.
	written := make(chan []outboundMessage, 64)
	go func() {
		for {
			select {
			case batch := <-session.outbound:
				written <- batch.messages
				if batch.done != nil {
					batch.done <- nil
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	checkpoint := &activity.checkpoint
	t.Cleanup(func() {
		activity.mu.Lock()
		defer activity.mu.Unlock()
		checkpoint.cancel()
		activity.cancelMissionDeadline()
	})
	activity.mu.Lock()
	timeoutID := fmt.Sprintf("shadow-timeout/%v", runtime.Snapshot().State["deadline"])
	err = activity.armMissionCheckpoint(ctx, session, timeoutID)
	if err == nil && checkpoint.timer != nil {
		// Retain the stopped timer as the real countdown guard until the
		// observed server begin boundary; never wait four wall-clock seconds.
		checkpoint.timer.Stop()
	}
	activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	countdowns := shadowCheckpointWrittenWipes(t, written)
	if len(countdowns) != 1 || countdowns[0].RespawnRestricted || !countdowns[0].Timer.Running || countdowns[0].Timer.RemainingTicks <= 0 {
		t.Fatalf("forced timeout did not publish its unrestricted running countdown: %+v", countdowns)
	}
	countdown := countdowns[0]
	activity.mu.Lock()
	err = activity.reconcileRespawnRestriction(ctx, runtime.Snapshot().State, true)
	retained, hasWipe := core.MissionAuthority[checkpoint.definition.Wipe].(HardWipeState)
	activity.mu.Unlock()
	if err != nil || !hasWipe || retained != countdown {
		t.Fatal("managed timeout reconciliation changed the delivered countdown", retained, countdown, err)
	}
	if changes := shadowCheckpointWrittenWipes(t, written); len(changes) != 0 {
		t.Fatal("managed timeout reconciliation rewrote the running countdown", changes)
	}
	// This is an independently failed encounter, rather than a reversible
	// all-dead vote. A personal respawn cannot enter party-revive cancellation.
	activity.mu.Lock()
	before, serial := checkpoint.state, checkpoint.serial
	handled, respawnErr := activity.checkpointRespawnInput(ctx, session, game.Event{
		ID: "native-timeout/personal-respawn", Type: "player.respawned",
		Data: map[string]any{"scene": "spire", "epoch": runtime.Snapshot().State["sceneEpoch"]},
	})
	if !handled || respawnErr != nil || checkpoint.state != before || checkpoint.serial != serial || checkpoint.respawnEvent != nil {
		activity.mu.Unlock()
		t.Fatal("personal respawn cancelled the forced timeout", handled, respawnErr)
	}
	activity.mu.Unlock()
	if checkpoint.definition.Admission.FirstPlayer != 5 {
		t.Fatal("checkpoint replaced the named admission layout")
	}
	prePlayer, err := DecodeStorySense(fixture.Player.body(t))
	if err != nil || len(prePlayer.Records) != 1 || prePlayer.Records[0].Sensor != playerKey || prePlayer.Records[0].Sequence != 44 {
		t.Fatal("missing last pre-timeout native sequence44", err)
	}
	t.Logf("context frame%d last native player sequence44; arm clears checkpoint player state", fixture.Player.Frame)
	began := false
	for _, frame := range fixture.Frames {
		if frame.Frame > fixture.Window.FirstExtra4Frame {
			break // The fixture also preserves the next operation's Goal1.
		}
		if !began && frame.Frame >= 722 {
			activity.mu.Lock()
			checkpoint.timer = nil
			err = checkpoint.beginNow(ctx, activity, session)
			activity.mu.Unlock()
			if err != nil {
				t.Fatal("native countdown expiry", err)
			}
			began = true
		}
		body := frame.body(t)
		if frame.Kind == SAIncident {
			if !competingDeath {
				continue
			}
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			report, err := DecodeCombatIncident(incident)
			kind, serial, _ := classifyMissionCombat(incident)
			if err != nil || kind != "death" || serial != "7d80d4e5" || !report.Victim.ownedBy(report.Context.Header.Subject) {
				t.Fatal("captured C12 is not an independently classified owned death", err, kind, serial)
			}
			activity.mu.Lock()
			before, beforeSerial, beforeEpoch := checkpoint.state, checkpoint.serial, checkpoint.state.epoch
			// The typed captured incident supplies the real combat event. Its
			// original character identity is kept intact; transport account
			// validation is outside this focused scheduler/arm regression.
			event := game.Event{ID: "combat/native/death/" + serial, Type: "combat.report", Data: map[string]any{"kind": kind, "solo": true}}
			if err := runtime.Dispatch(ctx, event); err != nil {
				activity.mu.Unlock()
				t.Fatal(err)
			}
			if err := activity.drain(ctx); err != nil {
				activity.mu.Unlock()
				t.Fatal("native death script dispatch/drain", err)
			}
			if err := activity.armMissionCheckpoint(ctx, session, event.ID); err != nil {
				activity.mu.Unlock()
				t.Fatal("distinct owned-death arm", err)
			}
			activity.scheduleShadowCall(ctx)
			if checkpoint.state != before || checkpoint.serial != beforeSerial || checkpoint.state.epoch != beforeEpoch {
				t.Errorf("native frame722 replaced active timeout checkpoint: step%d->%d serial%d->%d epoch%d->%d identity%q->%q",
					before.step, checkpoint.state.step, beforeSerial, checkpoint.serial, beforeEpoch, checkpoint.state.epoch, before.deathID, checkpoint.state.deathID)
			}
			t.Logf("frame722 C12 competing death: step=%d serial=%d epoch=%d timer=%t identity=%q",
				checkpoint.state.step, checkpoint.serial, checkpoint.state.epoch, checkpoint.timer != nil, checkpoint.state.deathID)
			if checkpoint.timer != nil {
				checkpoint.timer.Stop()
			}
			activity.mu.Unlock()
			continue
		}
		envelope := append(make([]byte, 4), body...)
		var trailer [4]byte
		copy(trailer[:], envelope[len(envelope)-4:])
		request := requestFromHistoricalCaptureParts(session.serviceToken, frame.Kind, envelope[:len(envelope)-4], trailer)
		handled, err := session.handleGeneratedCheckpointControl(ctx, request)
		if err != nil {
			t.Errorf("native frame%d %s %s: %v", frame.Frame, frame.UTC, frame.KindName, err)
		}
		activity.mu.Lock()
		if checkpoint.state == nil {
			activity.mu.Unlock()
			t.Fatalf("native frame%d cancelled the checkpoint", frame.Frame)
		}
		ordinal := int32(-1)
		if checkpoint.player.ordinal != nil {
			ordinal = *checkpoint.player.ordinal
		}
		t.Logf("frame%d %s handled=%t step=%d ordinal=%d sequence=%d core=%x ready=%t readyAck=%t timer=%t",
			frame.Frame, frame.KindName, handled, checkpoint.state.step, ordinal, checkpoint.player.sequence, checkpoint.player.core,
			checkpoint.player.ready(), checkpoint.state.playerReadyAck, checkpoint.timer != nil)
		if frame.Frame == 763 && (!checkpoint.player.ready() || checkpoint.player.sequence != 1 || ordinal != 1) {
			t.Errorf("actual native ready core was lost at frame763: %+v", checkpoint.player)
		}
		activity.mu.Unlock()
	}
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if checkpoint.state.step != 6 || !checkpoint.player.ready() || checkpoint.player.sequence != 1 {
		t.Fatalf("first Extra4 did not reach Load4 with fresh player: step=%d player=%+v ready=%t", checkpoint.state.step, checkpoint.player, checkpoint.player.ready())
	}
	state := runtime.Snapshot().State
	if state["phase"] != "waiting" || state["sceneEpoch"] != float64(2) || state["interrupted"] != false || state["checkpointRequired"] != false || state["deadline"] != float64(0) {
		t.Fatal("native handshake failed the real script retry boundary", state)
	}
}

// Decode the actual acknowledged S05 payloads, rather than deriving the
// expected B0 from the policy callback or inspecting a countdown builder alone.
func shadowCheckpointWrittenWipes(t *testing.T, written <-chan []outboundMessage) []HardWipeState {
	t.Helper()
	var states []HardWipeState
	for {
		select {
		case messages := <-written:
			for _, message := range messages {
				if message.msgID != MsgSelectedAccountResp {
					continue
				}
				row, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind != SASensorAuthUpdate {
					continue
				}
				stream, err := parseSensorInitializationRecords(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range stream.Records {
					if record.Key.Variant != 34 {
						continue
					}
					state, err := readHardWipeRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					states = append(states, state)
				}
			}
		default:
			return states
		}
	}
}
