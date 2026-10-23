package bap

import (
	"encoding/hex"
	"testing"
)

func swordCrotaSecondPassProgress(t *testing.T, trial *swordCrotaAVTrial, wantCount int32, wantPhase int8) {
	t.Helper()
	session := trial.sessions[1]
	key := StorySensorKey{swordCrotaMission, 32, 21}
	published, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(PlayerObjectiveState)
	if !ok || published.Completed == nil || published.Required == nil {
		t.Fatal("Prince objective lacks committed counter authority", published)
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
			// Independent 80802a1b prefix: phase, reference, scalar, timer,
			// show-timer, completed and required. The remaining resource is
			// retained whole below; this is not a parallel objective codec.
			r := newBubbleReader(record.Data)
			r.bit()
			hasAuthority := r.bit()
			hasPhase := r.bit()
			if !hasAuthority || !hasPhase {
				t.Fatal("refresh omitted explicit objective authority/phase")
			}
			phase := int8(r.u(3)) - 1
			for _, width := range []int{55, 32, 193, 1} {
				if r.bit() {
					for range width {
						r.bit()
					}
				}
			}
			if !r.bit() {
				t.Fatal("refresh omitted completed counter")
			}
			completed := int32(uint32(r.u(32)) ^ 0x80000000)
			if !r.bit() {
				t.Fatal("refresh omitted required counter")
			}
			required := int32(uint32(r.u(32)) ^ 0x80000000)
			t.Logf("D1_SWORD_PROGRESS phase=%d completed=%d required=%d bits=%d record_hex=%s", phase, completed, required, record.Bits, hex.EncodeToString(record.Data))
			if r.err != nil || phase != published.Phase || completed != *published.Completed || required != *published.Required {
				t.Fatal("successful selected writer differs from committed objective", published, phase, completed, required, r.err)
			}
		}
	}
	if !found || published.Phase != wantPhase || *published.Completed != wantCount || *published.Required != 3 {
		t.Fatal("earned Prince deaths did not reach retained objective progress", wantCount, wantPhase, published)
	}
}

func TestSwordCrotaSecondPassFinalCounterPreservesObjectiveAndCompletion(t *testing.T) {
	for _, retire := range []bool{false, true} {
		t.Run(map[bool]string{false: "active", true: "already-retired"}[retire], func(t *testing.T) {
			trial := swordCrotaAVIntro(t)
			trial.claim(t)
			swordCrotaSecondPassProgress(t, trial, 0, 3)
			trial.destroy(t, "prince-3") // A future report supplies no progress.
			swordCrotaSecondPassProgress(t, trial, 0, 3)
			trial.clearPublished(t, "sq_chainroom_wave0_melee3")
			trial.clearPublished(t, "sq_chainroom_wave0_support2")
			trial.destroyCurrent(t, "prince-1")
			swordCrotaSecondPassProgress(t, trial, 1, 3)
			trial.destroyCurrent(t, "prince-2")
			swordCrotaSecondPassProgress(t, trial, 2, 3)
			phase := int8(3)
			if retire {
				// Explicit negative: a progress-only update must not reactivate
				// an objective retired by another admitted presentation owner.
				phase = 0
				trial.activity.mu.Lock()
				err := trial.activity.projectStoryCommands(trial.ctx, "test-retired-prince-objective", []storySensorCommand{{Role: 1, Registry: swordCrotaMission, Family: 32,
					Name: "phase_m4_uppercitadel_darkness.pf_objective_uppercitadel_kill._player_objective", State: PlayerObjectiveState{Phase: 0}}})
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
			}
			trial.destroyCurrent(t, "prince-3")
			swordCrotaSecondPassProgress(t, trial, 3, phase)
			if trial.activity.game.Snapshot().State["completed"] != true || len(trial.activity.game.Snapshot().Pending) != 0 {
				t.Fatal("counter update interfered with completion/reward drain")
			}
			core := trial.sessions[1].selectedCore
			life := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
			if life.Phase != ActivityLifetimeCountdown {
				t.Fatal("counter update changed completion phase ordering", life)
			}
			trial.send(t, "mission.countdown.elapsed", nil)
			if core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeResults {
				t.Fatal("counter update changed Results")
			}
			swordCrotaSecondPassProgress(t, trial, 3, phase)
			if trial.activity.game.Snapshot().State["phase"] != "postgame" {
				t.Fatal("Results lost the registered completion state")
			}
		})
	}
}
