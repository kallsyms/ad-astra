package bap

import (
	"encoding/binary"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestEarnedDirectorCheckpointControlsInitialAdmission(t *testing.T) {
	t.Parallel()
	for ordinal := int8(-1); ordinal < 6; ordinal++ {
		t.Run(fmt.Sprint(ordinal), func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, "checkpoint-launch")
			account, character, err := main.accountProjectionState(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			_, _ = main.resourceActivity.selectActivity(crotasEndActivity)
			if err := main.selectStoryInstance(t.Context(), true, 1, "crotas-end"); err != nil {
				t.Fatal(err)
			}
			previous := main.missionInstance()
			store := main.server.Store
			if ordinal >= 0 {
				for i, mutation := range []db.CheckpointMutation{{Operation: db.CheckpointAdmit, Ordinal: -1, LaunchStartedAtUnixNano: previous.startedAt.UnixNano()}, {Operation: db.CheckpointAdvance, Ordinal: int(ordinal)}} {
					if _, _, err := store.ApplyActivityAward(t.Context(), db.ActivityAward{InstanceID: previous.id, EventID: fmt.Sprint(i), AccountID: account.ID, CharacterID: character.ID, CompletedAtUnixMilli: time.Now().UnixMilli(), Checkpoint: &mutation}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := main.selectStoryInstance(t.Context(), true, 2, "crotas-end"); err != nil {
				t.Fatal(err)
			}
			activity := main.missionInstance()
			primary := &Session{id: "checkpoint-primary", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
			main.server.Registry.register(primary)
			request, err := ParseServiceSelectRequest(capturedServiceSelectForTest(t, 3, ordinal))
			if err != nil {
				t.Fatal(err)
			}
			if err := primary.issueActivityServiceLease(&request); err != nil {
				t.Fatal(err)
			}
			accountKey, _ := parseHexUint64(account.ParentKeyHex)
			characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
			token := primary.currentServiceToken()
			join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: 5678}}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
			if err := primary.observeResourceJoin(t.Context(), req.Marshal()); err != nil {
				t.Fatal(err)
			}
			if _, err := primary.admitSelectedAccountCore(t.Context(), req, crotasEndActivity); err != nil {
				t.Fatal(err)
			}
			if err := primary.attachGeneratedMission("crotas-end"); err != nil {
				t.Fatal(err)
			}
			phaseIndex := max(int(ordinal), 0)
			phase := crotasEndPhases[phaseIndex]
			core := primary.selectedCore
			if core.Globals.ReferenceIndex != phase.MapBubble<<3 || core.Definition.InitialInsertion != phase.MapBubble<<3 || core.Globals.Descriptor.CheckpointOrdinal != ordinal {
				t.Fatal("checkpoint admission selected wrong native load", core.Globals)
			}
			if got := activity.game.Snapshot().State["phase"]; got != phase.ID {
				t.Fatal("runtime started a different encounter", got)
			}
			if ordinal >= 0 {
				life, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
				if !ok || life.PhaseIndex != int32(phaseIndex) || life.Phase != ActivityLifetimeInitial {
					t.Fatal("initial native phase not retained", life)
				}
				if phase.SpawnGroupName != 0 && life.SpawnGroupName != phase.SpawnGroupName {
					t.Fatal("checkpoint lost authored spawn group")
				}
			}
			// Advance startup without projecting packets: prepare must use normal
			// encounter initialization, never award preceding encounters.
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
				t.Fatal(err)
			}
			snapshot := activity.game.Snapshot()
			for _, command := range snapshot.Pending {
				if command.Type == "objective.complete" {
					t.Fatal("Resume fabricated previous encounter completion", command)
				}
			}
			if ordinal == 4 && snapshot.State["council"] == nil || ordinal == 5 && snapshot.State["crota"] == nil {
				t.Fatal("saved encounter was not initialized")
			}
			if _, err := primary.admitSelectedAccountCore(t.Context(), req, crotasEndActivity); err != nil {
				t.Fatal(err)
			}
			if activity.game.Snapshot().Revision != snapshot.Revision {
				t.Fatal("repeated join reset the attempt")
			}
			// A transport replacement retains the running world and its original
			// launch choice; it must not replay the fresh-start checkpoint mutation.
			if _, _, err := store.ApplyActivityAward(t.Context(), db.ActivityAward{InstanceID: activity.id, EventID: "later-progress", AccountID: account.ID, CharacterID: character.ID, CompletedAtUnixMilli: time.Now().UnixMilli(), Checkpoint: &db.CheckpointMutation{Operation: db.CheckpointAdvance, Ordinal: 5}}); err != nil {
				t.Fatal(err)
			}
			primary.closed.Store(true)
			replacement := &Session{id: "checkpoint-replacement", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
			main.server.Registry.register(replacement)
			if err := replacement.observeResourceJoin(t.Context(), req.Marshal()); err != nil {
				t.Fatal(err)
			}
			if _, err := replacement.admitSelectedAccountCore(t.Context(), req, crotasEndActivity); err != nil {
				t.Fatal(err)
			}
			if !replacement.selectedCore.ResumedMission || activity.game.Snapshot().State["phase"] != phase.ID || activity.game.Snapshot().State["started"] != true {
				t.Fatal("transport replacement restarted encounter")
			}
			character, err = store.Character(t.Context(), character.ID)
			if err != nil {
				t.Fatal(err)
			}
			history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
			if err != nil || history[482] != investment.HistoryTrue {
				t.Fatal("replacement erased earned checkpoint", err)
			}

		})
	}
}
