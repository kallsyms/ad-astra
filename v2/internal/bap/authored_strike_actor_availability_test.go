package bap

import (
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Encode real native F2 records, including its mandatory retirement bit. The
// omitted body in the second record must merge only within this published life.
func passiveAvailabilityBatch(t *testing.T, trial *dustMusicTrial, fields ...bapwire.SchemaFields) SelectedAccountRequest {
	t.Helper()
	session := trial.sessions[1]
	key := StorySensorKey{dustPalaceCortex, 2, 25}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	firstSequence := session.selectedCore.Senses[key].Sequence + 1
	for index, data := range fields {
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(uint64(key.Variant+1), 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		if err := (bapwire.SchemaRecord{Schema: 0x808005d9, Fields: data}).WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(firstSequence+uint32(index)), 32)
	}
	writer.WriteBit(false)
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
	decoded, err := DecodeStorySense(request.Body)
	if err != nil || len(decoded.Records) != len(fields) {
		t.Fatal("independent native batch framing", err, decoded)
	}
	for _, record := range decoded.Records {
		if _, mandatory := record.NativeFields[10]; !mandatory {
			t.Fatal("native F2 retirement bit unexpectedly omitted")
		}
	}
	return request
}

func passiveAvailabilityHold(t *testing.T, trial *dustMusicTrial) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "cortex", "phase": "flayers", "index": 40, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("fixture did not hold gameplay for a modern checkpoint")
	}
}

func passiveAvailabilityCancelAndResume(t *testing.T, trial *dustMusicTrial, label string) {
	t.Helper()
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, label); err != nil {
		t.Fatal(err)
	}
	trial.scene(t, 40, "cortex")
}

func TestAuthoredStrikePassiveActorAvailabilitySamePacketSparseAndSecondLife(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := dustSecondFlayerTrial(t)
		dustSecondActor(t, trial, 1, 13, false)
		key := StorySensorKey{dustPalaceCortex, 2, 25}
		core := trial.sessions[1].selectedCore
		before := core.MissionAuthority[key].(ActorSensorState)
		passiveAvailabilityHold(t, trial)
		request := passiveAvailabilityBatch(t, trial,
			bapwire.SchemaFields{8: {Scalar: 0}, 10: {Scalar: 0}},
			bapwire.SchemaFields{10: {Scalar: 1}})
		dustSecondInput(t, trial, request)
		state := trial.activity.game.Snapshot().State
		proof := state["actorAvailability"].(map[string]any)["solar-flayer"].(map[string]any)
		active := state["actors"].(map[string]any)["solar-flayer"].(map[string]any)
		if proof["bodyVitality"] != float64(0) || proof["retired"] != true || active["bodyVitality"] != float64(13) ||
			state["phase"] != "flayers" || state["deadFlayers"].(map[string]any)["solar-flayer"] == true {
			t.Fatal("sparse passive merge lost body or changed held gameplay", proof, active, state)
		}
		passiveAvailabilityCancelAndResume(t, trial, "sparse-body-then-retire")
		renewed := core.MissionAuthority[key].(ActorSensorState)
		if *renewed.Generation != *before.Generation+1 {
			t.Fatal("same-packet sparse retirement was stranded", before, renewed)
		}
		// The previous request remains issued until the active actor observes
		// its new life. A first new-life retirement during a second hold must
		// supersede that old request, using successfully written G2 proof.
		passiveAvailabilityHold(t, trial)
		dustSecondActor(t, trial, 1, 0, true)
		pending := trial.activity.game.Snapshot().State["flayerRecoveries"].(map[string]any)["solar-flayer"].(map[string]any)
		if pending["generation"] != float64(*before.Generation) || pending["issued"] != true {
			t.Fatal("fixture unexpectedly acknowledged new life through held active actor", pending)
		}
		passiveAvailabilityCancelAndResume(t, trial, "second-published-life-retired-during-hold")
		after := core.MissionAuthority[key].(ActorSensorState)
		if *after.Generation != *renewed.Generation+1 {
			t.Fatal("older issued request blocked newer unavailable life", before, renewed, after)
		}
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "repeat-second-life"); err != nil {
			t.Fatal(err)
		}
		trial.scene(t, 40, "cortex")
		if current := core.MissionAuthority[key].(ActorSensorState); *current.Generation != *after.Generation {
			t.Fatal("repeat reset renewed newer life twice")
		}
	})
}

func TestAuthoredStrikePassiveActorAvailabilityRejectsStagedAndForeignJoin(t *testing.T) {
	t.Parallel()
	for _, invalid := range []string{"staged allocation", "foreign join"} {
		t.Run(invalid, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				dustSecondActor(t, trial, 1, 13, false)
				activity, session := trial.activity, trial.sessions[1]
				core := session.selectedCore
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				before := core.MissionAuthority[key].(ActorSensorState)
				passiveAvailabilityHold(t, trial)
				join := *session.resourceJoin
				var commands []storySensorCommand
				if invalid == "staged allocation" {
					commands = []storySensorCommand{{Role: 1, Registry: dustPalaceCortex, Name: dustPalaceFlayers[1].Actor,
						Family: 2, State: ActorSensorState{Enabled: true}, Restart: true}}
					trial.connections[1].fail.Store(true)
					if err := activity.projectStoryCommands(trial.ctx, "passive-staged-control", commands); err == nil {
						t.Fatal("staged control did not fail a real selected write")
					}
				} else {
					session.resourceJoin.Identity.ConnectionIdentity++
				}
				request := dustSecondActorRequest(t, trial, 1, 0, true)
				if err := dustSecondTryInput(t, trial, request); err != nil {
					t.Fatal("passive input", err)
				}
				if invalid == "staged allocation" {
					published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
					if *published.Generation != *before.Generation || activity.storyPending["passive-staged-control"] == nil {
						t.Fatal("staged feedback gained delivery", published)
					}
				}
				proof := activity.game.Snapshot().State["actorAvailability"].(map[string]any)["solar-flayer"].(map[string]any)
				if proof["retired"] == true || proof["generation"] != float64(*before.Generation) {
					t.Fatal("staged or foreign feedback replaced published living proof", invalid, proof)
				}
				*session.resourceJoin = join
				trial.connections[1].fail.Store(false)
				if invalid == "staged allocation" {
					if err := activity.projectStoryCommands(trial.ctx, "passive-staged-control", commands); err != nil {
						t.Fatal(err)
					}
				}
				passiveAvailabilityCancelAndResume(t, trial, "reject-"+invalid)
				after := core.MissionAuthority[key].(ActorSensorState)
				want := *before.Generation
				if invalid == "staged allocation" {
					want++ // Only the deliberately held command was delivered.
				}
				if *after.Generation != want {
					t.Fatal("unqualified feedback issued another recovery", invalid, before, after)
				}
			})
		})
	}
}

func TestAuthoredStrikePassiveActorAvailabilitySurvivesUnrelatedPendingWrite(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := dustSecondFlayerTrial(t)
		dustSecondActor(t, trial, 1, 13, false)
		passiveAvailabilityHold(t, trial)
		commands := []storySensorCommand{primarySequenceCommand(dustPalaceMusicRegistry, "cue_intro", 0)}
		trial.connections[1].fail.Store(true)
		if err := trial.activity.projectStoryCommands(trial.ctx, "passive-unrelated-control", commands); err == nil {
			t.Fatal("unrelated control did not fail selected output")
		}
		if err := dustSecondTryInput(t, trial, dustSecondActorRequest(t, trial, 1, 0, true)); err != nil {
			t.Fatal("passive input during unrelated pending output", err)
		}
		if trial.activity.storyPending["passive-unrelated-control"] == nil {
			t.Fatal("unrelated failed output lost its frozen retry")
		}
		proof := trial.activity.game.Snapshot().State["actorAvailability"].(map[string]any)["solar-flayer"].(map[string]any)
		if proof["retired"] != true || proof["bodyVitality"] != float64(0) {
			t.Fatal("unrelated pending output discarded committed passive input", proof)
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.projectStoryCommands(trial.ctx, "passive-unrelated-control", commands); err != nil {
			t.Fatal(err)
		}
		passiveAvailabilityCancelAndResume(t, trial, "unrelated-write-recovered")
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("passive retirement granted completion")
		}
	})
}
