package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func grantKnownBAPQuest(t *testing.T, store *db.Store, account db.Account, character db.Character, kind uint16, key string) {
	t.Helper()
	definition, ok := investment.QuestByRawKind(kind)
	if !ok {
		t.Fatal("quest definition unavailable", kind)
	}
	if _, err := store.GrantItem(t.Context(), db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: key,
		RawBAPKind: int(kind), PublicHash: int64(definition.PublicHash),
		Bucket: "quest", Container: "inventory", StackCount: 1,
	}); err != nil {
		t.Fatal(err)
	}
	var objectives []db.QuestObjectiveChange
	for _, objective := range definition.Objectives {
		objectives = append(objectives, db.QuestObjectiveChange{Hash: objective.Hash, Value: 0})
	}
	if _, _, err := store.ApplyQuestProgress(t.Context(), db.QuestProgressMutation{
		CharacterID: character.ID, RuntimeKeyHex: key, EventID: "explicit-fixture-acquisition/" + key,
		Mode: "set", Objectives: objectives,
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ReconcileQuestTransitions(t.Context(), account.ID, character.ID); err != nil {
		t.Fatal(err)
	}
}

func TestNativeCinematicResultWaitsForWholeWriteAndRetriesOriginalQuestDecision(t *testing.T) {
	t.Parallel()
	s, join := heroReturnTrial(t)
	admitHeroReturn(t, s, join)
	main := s.associatedMain()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const key = "60000019f99998e7" // Fruit of the Garden: A Hero's Return.
	grantKnownBAPQuest(t, main.server.Store, account, character, 39143, key)
	state := s.activity.cinematic
	request := cinematicRequest(t, join, IncidentCinematicRetired, 31, state.owner, state.key)
	ctx, cancel := context.WithTimeout(s.lifetime, 10*time.Second)
	defer cancel()
	s.conn, s.cryptoReady, s.crypto = &storyPartialWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}) }()
	var failed outboundBatch
	var resultBody []byte
	for resultBody == nil {
		select {
		case batch := <-s.outbound:
			for _, row := range feedbackBatchRows(t, batch) {
				if row.RowKind != SAIncident {
					continue
				}
				incident, err := DecodeStoryIncident(row.Body)
				if err != nil || len(incident.Events) != 4 || incident.Events[0] != incidentActivityResult {
					continue
				}
				result, err := DecodeActivityResultIncident(incident.Payload)
				if err != nil || result.ActivityHash != heroReturnSelection.ActivityHash ||
					result.Player.CharacterKey != state.owner || result.Header.Subject.Key != s.selectedCore.MissionSeed ||
					result.ScenarioHash != authoredNameHash("cinematic_trv") || result.Unknown68 != -1 || result.Unknown6C != -1 {
					t.Fatal("result lost its actual admitted cinematic identity", result, err)
				}
				resultBody = bytes.Clone(row.Body)
				failed = batch
			}
			if resultBody == nil {
				if err := s.writeMessages(batch.messages); err != nil {
					t.Fatal(err)
				}
				if batch.done != nil {
					batch.done <- nil
				}
			}
		case err := <-done:
			t.Fatal("retirement returned before its result", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	claims, err := main.server.Store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 0 || state.completed {
		t.Fatal("prepared result granted before whole write", claims, err)
	}
	failed.done <- io.ErrClosedPipe
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed result write was not retained", err)
	}
	ordinary := NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0)
	retried, err := runCinematicStoryRequest(t, s, ordinary, false)
	if err != nil || len(retried) == 0 {
		t.Fatal("ordinary input did not retry native result", err)
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried[0].messages[index].payload) || message.context != retried[0].messages[index].context {
			t.Fatal("retry changed the frozen native result")
		}
	}
	advanceLaterMovieRequest(t, s, ordinary)
	claims, err = main.server.Store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(claims) != 1 || claims[0].RuntimeKeyHex != key || !state.completed {
		t.Fatal("whole result did not advance the original owned step once", claims, err)
	}
	advanceLaterMovieRequest(t, s, request)
	after, err := main.server.Store.ListQuestRewardClaims(ctx, character.ID)
	if err != nil || len(after) != len(claims) {
		t.Fatal("duplicate retirement changed quest receipts", after, err)
	}
}

func TestNativeCinematicResultReplacementReframesOnlyTransport(t *testing.T) {
	t.Parallel()
	s, join := heroReturnTrial(t)
	admitHeroReturn(t, s, join)
	core := s.selectedCore
	payload, err := core.activityResultEvent(heroReturnSelection)
	if err != nil {
		t.Fatal(err)
	}
	event, _, err := core.ActivityEvents.freeze("native-activity-result/end", core.MissionSeed, payload, incidentActivityResult, 2305, 1620, 509)
	if err != nil {
		t.Fatal(err)
	}
	body, err := event.marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []string{"same world", "other character", "other world", "missing occurrence"} {
		t.Run(mutation, func(t *testing.T) {
			replacementCore := *core
			replacementCore.ActivityEvents = core.ActivityEvents.clone()
			replacementCore.Join.Identity.ConnectionIdentity++
			if mutation == "other character" {
				replacementCore.Join.Identity.CharacterKey++
			}
			if mutation == "other world" {
				replacementCore.MissionSeed++
			}
			if mutation == "missing occurrence" {
				delete(replacementCore.ActivityEvents.pending, event.id)
			}
			replacement := &Session{selectedCore: &replacementCore, resourceJoinGeneration: 2, serviceToken: [8]byte{1, 2, 3, 4}}
			owner := &storyDeliveryOwner{target: replacement, core: &replacementCore, generation: 2}
			batch := &storyDeliveryBatch{
				rows:    []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, SAIncident, body)},
				receipt: &missionPublicationReceipt{core: core, generation: 1, events: []activityEventPublication{event}},
			}
			err := s.activity.rebaseStoryBatch(owner, batch)
			if mutation != "same world" {
				if err == nil {
					t.Fatal("foreign or missing occurrence was reframed", mutation)
				}
				return
			}
			if err != nil || len(batch.rows) != 1 || !bytes.Equal(batch.rows[0].Body, body) || batch.receipt.core != &replacementCore ||
				batch.receipt.generation != 2 || len(batch.receipt.events) != 1 || batch.receipt.events[0].serial != event.serial {
				t.Fatal("replacement lost or regenerated the frozen native result", err)
			}
			row, err := ParseSelectedAccountResponse(batch.rows[0].Marshal())
			if err != nil || row.ServiceToken != replacement.serviceToken {
				t.Fatal("replacement retained its old transport wrapper", row, err)
			}
		})
	}
}
