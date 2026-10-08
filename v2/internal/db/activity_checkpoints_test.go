package db

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCheckpointAdmissionsAndRetiredOutboxes(t *testing.T) {
	s, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "checkpoints.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, character, err := s.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(-time.Minute)
	serial := 0
	instance := func(id, kind string) {
		t.Helper()
		state, _ := json.Marshal(map[string]string{"owner": account.ID + "/" + character.ID, "activity": kind})
		if err := s.CommitGameState(t.Context(), id, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	apply := func(id string, op CheckpointOperation, ordinal int, at time.Time) (ActivityAward, error) {
		serial++
		receipt, _, err := s.ApplyActivityAward(t.Context(), ActivityAward{InstanceID: id, EventID: fmt.Sprint(serial), AccountID: account.ID, CharacterID: character.ID, CompletedAtUnixMilli: at.UnixMilli(), Checkpoint: &CheckpointMutation{Operation: op, Ordinal: ordinal, LaunchStartedAtUnixNano: now.Add(time.Duration(serial) * time.Nanosecond).UnixNano()}})
		return receipt, err
	}
	must := func(id string, op CheckpointOperation, ordinal int, at time.Time) ActivityAward {
		t.Helper()
		r, err := apply(id, op, ordinal, at)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	saved := func(kind string) activityCheckpoint {
		t.Helper()
		v, err := readActivityCheckpoint(t.Context(), s.db, character.ID, kind)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	instance("normal-a", "crotas-end")
	instance("normal-b", "crotas-end")
	instance("normal-c", "crotas-end")
	instance("hard-a", "crotas-end-hard")
	if _, err := apply("normal-a", CheckpointAdmit, 5, now); err == nil {
		t.Fatal("forged Resume accepted")
	}
	admission := must("normal-a", CheckpointAdmit, -1, now)
	must("normal-a", CheckpointAdvance, 4, now)
	must("normal-a", CheckpointAdvance, 2, now)
	if saved("crotas-end").Ordinal != 4 {
		t.Fatal("checkpoint downgraded")
	}
	if _, _, err := s.ApplyActivityAward(t.Context(), admission); err != nil {
		t.Fatal(err)
	}
	if saved("crotas-end").Ordinal != 4 {
		t.Fatal("retried admission reset progress")
	}
	if _, err := apply("hard-a", CheckpointAdmit, 4, now); err == nil {
		t.Fatal("normal checkpoint authorized Hard")
	}
	must("hard-a", CheckpointAdmit, -1, now)
	must("hard-a", CheckpointAdvance, 1, now)
	must("normal-b", CheckpointAdmit, 4, now)
	stale := admission
	stale.EventID = "late-old-admission"
	if _, _, err := s.ApplyActivityAward(t.Context(), stale); err == nil {
		t.Fatal("late old launch stole checkpoint epoch")
	}
	if r := must("normal-a", CheckpointAdvance, 5, now); r.Checkpoint.Applied {
		t.Fatal("retired mission advanced checkpoint")
	}
	must("normal-c", CheckpointAdmit, -1, now)
	if r := must("normal-b", CheckpointAdvance, 5, now); r.Checkpoint.Applied {
		t.Fatal("delayed completion undid Restart")
	}
	must("normal-c", CheckpointAdvance, 5, now)
	must("normal-c", CheckpointComplete, -1, now)
	if r := must("normal-c", CheckpointAdvance, 5, now); r.Checkpoint.Applied {
		t.Fatal("completed mission resurrected save")
	}
	if saved("crotas-end").Ordinal != -1 || saved("crotas-end-hard").Ordinal != 1 {
		t.Fatal("completion affected other difficulty")
	}
	copied, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "copied-checkpoints.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if _, err := s.CopyTo(t.Context(), copied); err != nil {
		t.Fatal(err)
	}
	copiedState, err := readActivityCheckpoint(t.Context(), copied.db, character.ID, "crotas-end-hard")
	if err != nil || copiedState != saved("crotas-end-hard") {
		t.Fatal("database copy lost checkpoint epoch", copiedState, err)
	}

	if _, err := apply("normal-a", CheckpointAdmit, -1, time.Now().Add(time.Hour)); err == nil {
		t.Fatal("future timestamp extended checkpoint expiry")
	}

}

func TestCheckpointWeeklyExpiryAndHistoryProjection(t *testing.T) {
	s, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "weekly.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, character, err := s.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	boundary := DestinyWeeklyReset(time.Now()).AddDate(0, 0, -7)
	for _, id := range []string{"old", "new"} {
		state, _ := json.Marshal(map[string]string{"owner": account.ID + "/" + character.ID, "activity": "crotas-end"})
		if err := s.CommitGameState(t.Context(), id, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	apply := func(id, event string, op CheckpointOperation, ordinal int, at time.Time) error {
		_, _, err := s.ApplyActivityAward(t.Context(), ActivityAward{InstanceID: id, EventID: event, AccountID: account.ID, CharacterID: character.ID, CompletedAtUnixMilli: at.UnixMilli(), Checkpoint: &CheckpointMutation{Operation: op, Ordinal: ordinal, LaunchStartedAtUnixNano: at.UnixNano()}})
		return err
	}
	for _, err := range []error{apply("old", "admit", CheckpointAdmit, -1, boundary.Add(-time.Second)), apply("old", "advance", CheckpointAdvance, 5, boundary.Add(-time.Second))} {
		if err != nil {
			t.Fatal(err)
		}
	}
	raw, err := s.readCharacter(t.Context(), s.db, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	before := raw
	if err := s.projectActivityCheckpoints(t.Context(), &before, boundary.Add(-time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	history, _ := investment.StoredCharacterHistory(before.ProgressionJSON)
	if history[482] != investment.HistoryTrue {
		t.Fatal("checkpoint expired early")
	}
	// A legacy override can be true while native history is false/missing.
	var profile map[string]any
	if err := json.Unmarshal([]byte(raw.ProgressionJSON), &profile); err != nil {
		t.Fatal(err)
	}
	profile["native_history"] = []uint8{}
	profile["unlock_flags"] = map[string]uint8{"482": investment.LegacyHistoryTrue}
	altered, _ := json.Marshal(profile)
	raw.ProgressionJSON = string(altered)
	after := raw
	if err := s.projectActivityCheckpoints(t.Context(), &after, boundary); err != nil {
		t.Fatal(err)
	}
	history, _ = investment.StoredCharacterHistory(after.ProgressionJSON)
	for _, slot := range []int{477, 478, 479, 480, 481, 482} {
		if history[slot] == investment.HistoryTrue {
			t.Fatal("expired Director checkpoint still advertised")
		}
	}
	if err := apply("new", "forged-resume", CheckpointAdmit, 5, boundary); err == nil {
		t.Fatal("expired checkpoint resumed")
	}
	if err := apply("new", "admit", CheckpointAdmit, -1, boundary); err != nil {
		t.Fatal(err)
	}
	if err := apply("old", "delayed", CheckpointAdvance, 5, boundary.Add(-time.Second)); err != nil {
		t.Fatal("old outbox blocked instead of retiring", err)
	}
	state, err := readActivityCheckpoint(t.Context(), s.db, character.ID, "crotas-end")
	if err != nil || state.Ordinal != -1 || state.Instance != "new" {
		t.Fatal("old week restored checkpoint", state, err)
	}
}
