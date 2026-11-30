package bap

import (
	"fmt"
	"testing"
)

// Keep an actual failed countdown publication, then send unrelated entity
// traffic through the outer mission handler. It must reach ordinary group
// crossing without retrying or consuming the retained checkpoint owner.
func TestArmedCheckpointForeignReleaseKeepsOrdinaryGroupCrossing(t *testing.T) {
	t.Parallel()
	for _, kind := range []SelectedAccountKind{0x19, 0x20, 0x1a} {
		t.Run(fmt.Sprintf("kind%x", kind), func(t *testing.T) {
			trial := localTargetSurvivorTrial(t)
			participantRestrictionEvent(t, trial, "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
			lifecycle := fallbackLifecycleTrial(t, trial)
			lifecycle.player(t, 3, true)
			writer := &lifecycleCountdownFailureConn{missionMembershipCaptureConn: trial.conn, failCountdown: true}
			trial.session.mu.Lock()
			trial.session.conn = writer
			trial.session.mu.Unlock()
			if err := trial.session.handleGeneratedStory(t.Context(), fallbackDeathRequest(t, trial, 0x9c1)); err == nil {
				t.Fatal("countdown did not fail")
			}
			pending := trial.activity.checkpoint.pending
			if pending == nil || trial.activity.checkpoint.state == nil {
				t.Fatal("no retained checkpoint publication")
			}
			trial.conn.mu.Lock()
			first := len(trial.conn.responses)
			trial.conn.mu.Unlock()
			body := authorityTestBody(7, 1, kind == 0x19) // Own Current64 uses source8.
			if kind == 0x1a {
				body = authorityTestPurge(1)
			}
			if err := trial.session.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(trial.session.serviceToken, kind, body, 0)); err != nil {
				t.Fatal("ordinary foreign-source traffic was claimed by failed checkpoint", err)
			}
			if trial.activity.checkpoint.pending != pending || trial.activity.checkpoint.countdownPublished {
				t.Fatal("unrelated packet advanced checkpoint publication")
			}
			trial.conn.mu.Lock()
			responses := append([]SelectedAccountResponse(nil), trial.conn.responses[first:]...)
			trial.conn.mu.Unlock()
			ordinary := false
			for _, response := range responses {
				if response.RowKind == 0x17 && kind != 0x1a || response.RowKind == 0x18 && kind == 0x1a {
					ordinary = true
				}
				if response.RowKind != SASensorAuthUpdate {
					continue
				}
				parsed, err := parseSensorInitializationRecords(response.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range parsed.Records {
					if record.Key.Variant != 34 {
						continue
					}
					wipe, err := readHardWipeRecord(record.initialSensorRecord)
					if err == nil && wipe.Timer.Running {
						t.Fatal("foreign traffic retried owned countdown")
					}
				}
			}
			if !ordinary {
				t.Fatal("outer route did not publish ordinary group claim/purge")
			}
			if kind != 0x1a {
				trial.session.mu.Lock()
				release := trial.session.restorationWire().entityReleases[7]
				valid := release != nil && release.claimed[0] == 1
				trial.session.mu.Unlock()
				if !valid {
					t.Fatal("ordinary foreign source claim was lost")
				}
			}
		})
	}
}
