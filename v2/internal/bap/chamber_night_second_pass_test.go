package bap

import (
	"encoding/hex"
	"testing"
	"testing/synctest"
)

func chamberNightSecondPassProgress(t *testing.T, trial *chamberNightAVTrial, count int32, phase int8) {
	t.Helper()
	session := trial.sessions[1]
	key := StorySensorKey{chamberNightMission, 32, 17}
	published, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(PlayerObjectiveState)
	if !ok {
		t.Fatal("Witch objective has no committed authority")
	}
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := session.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key != key {
				continue
			}
			found = true
			// Independent 80802a1b counter prefix; retain the complete encoded
			// record below rather than introducing another objective codec.
			r := newBubbleReader(record.Data)
			r.bit()
			hasAuthority := r.bit()
			hasPhase := r.bit()
			if !hasAuthority || !hasPhase {
				t.Fatal("refresh omitted explicit objective authority/phase")
			}
			state := PlayerObjectiveState{Phase: int8(r.u(3)) - 1}
			for _, width := range []int{55, 32, 193, 1} {
				if r.bit() {
					for range width {
						r.bit()
					}
				}
			}
			if !r.bit() {
				t.Fatal("Witch refresh omitted completed progress")
			}
			state.Completed = resourcePointer(int32(uint32(r.u(32)) ^ 0x80000000))
			if !r.bit() {
				t.Fatal("Witch refresh omitted required progress")
			}
			state.Required = resourcePointer(int32(uint32(r.u(32)) ^ 0x80000000))
			if r.err != nil {
				t.Fatal(r.err)
			}
			t.Logf("D1_CHAMBER_PROGRESS phase=%d completed=%d required=%d bits=%d record_hex=%s", state.Phase, *state.Completed, *state.Required, record.Bits, hex.EncodeToString(record.Data))
			if state.Completed == nil || state.Required == nil || published.Completed == nil || published.Required == nil ||
				state.Phase != phase || *state.Completed != count || *state.Required != 3 ||
				state.Phase != published.Phase || *state.Completed != *published.Completed || *state.Required != *published.Required {
				t.Fatal("successful Witch objective writer differs from earned progress", count, phase, state, published)
			}
		}
	}
	if !found {
		t.Fatal("selected refresh omitted Witch objective")
	}
}

func TestChamberNightSecondPassEarnedWitchProgress(t *testing.T) {
	for _, retired := range []bool{false, true} {
		name := "active"
		if retired {
			name = "already-retired"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := chamberNightAVGrave(t, 0x2000000011f35ec8)
				primary := trial.sessions[1]
				sense := func(key StorySensorKey, generation, sequence uint32, vitality uint64, retired bool) {
					t.Helper()
					trial.native(t, NewSelectedAccountRequest(primary.serviceToken, SAKind06, aKellRisingActorSense(t, key, generation, sequence, vitality, retired), 0))
				}
				// A disabled future actor cannot prepay its later counter.
				trial.native(t, chamberNightAVTerminal(t, trial, 0x5c8cc608, chamberNightWitches[0].Member, 3000))
				sense(StorySensorKey{chamberNightRitual, 2, 33}, 1, 1, 0, true)
				owner := primary.selectedCore.Join.Identity.CharacterKey
				chamberNightAVTrigger(t, trial, 1, StorySensorKey{chamberNightMission, 29, 31}, 3001, owner)
				chamberNightSecondPassProgress(t, trial, 0, 3)
				firstKey := StorySensorKey{chamberNightRitual, 2, 33}
				firstAllocation := primary.selectedCore.MissionAuthority[firstKey].(ActorSensorState)
				if firstAllocation.Generation == nil {
					t.Fatal("first Witch has no current allocation")
				}
				firstGeneration := *firstAllocation.Generation
				sense(firstKey, firstGeneration, 10, 14, false)
				// A foreign combatant/member cannot turn a retired Witch getter
				// into progress, even with an otherwise admitted owned report.
				trial.native(t, chamberNightAVTerminal(t, trial, 0x91f04fce, 0x5cfe4c22, 3002))
				sense(firstKey, firstGeneration, 11, 0, true)
				chamberNightSecondPassProgress(t, trial, 0, 3)
				phase := int8(3)
				for i, witch := range chamberNightWitches {
					key := StorySensorKey{chamberNightRitual, 2, 33 + i}
					allocation := primary.selectedCore.MissionAuthority[key].(ActorSensorState)
					if allocation.Generation == nil {
						t.Fatal("Witch has no current allocation", witch.ID)
					}
					generation := *allocation.Generation
					sense(key, generation, 20, 14, false)
					terminal := chamberNightAVTerminal(t, trial, 0x5c8cc608, witch.Member, uint32(3100+i))
					trial.native(t, terminal)
					sense(key, generation+1, 21, 0, true)
					chamberNightSecondPassProgress(t, trial, int32(i), phase)
					sense(key, generation, 22, 0, true)
					if i == 2 {
						phase = 0 // The third earned death switches to defense.
					}
					chamberNightSecondPassProgress(t, trial, int32(i+1), phase)
					trial.native(t, terminal)
					sense(key, generation, 23, 0, true)
					chamberNightSecondPassProgress(t, trial, int32(i+1), phase)
					if i == 0 && retired {
						// A sparse counter delta cannot activate an objective
						// explicitly retired by another presentation owner.
						trial.activity.mu.Lock()
						err := trial.activity.projectStoryCommands(trial.ctx, "test-retired-witch-objective", []storySensorCommand{{Role: 1, Registry: chamberNightMission, Family: 32,
							Name: "phase_4_strength.pf_gen_obj_jammer._player_objective", State: PlayerObjectiveState{Phase: 0}}})
						trial.activity.mu.Unlock()
						if err != nil {
							t.Fatal(err)
						}
						phase = 0
					}
					if i == 1 && !retired {
						chamberNightAVResume(t, trial, "grave", 88)
						chamberNightSecondPassProgress(t, trial, 2, 3)
					}
				}
				state := trial.activity.game.Snapshot().State
				if state["phase"] != "destroy-hive" || state["wave"] != float64(1) || state["completed"] == true {
					t.Fatal("counter changed the earned defense gate", state)
				}
				trial.sequence(t, 1, 0, 2, nil)
			})
		})
	}
}
