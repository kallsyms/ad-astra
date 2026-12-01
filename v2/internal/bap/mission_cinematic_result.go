package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Caller holds the replacement session lock after the ordinary same-instance
// resume guards. Keep the original occurrence payload; only its new transport
// wrapper receives the replacement service token and response context.
func (a *activityInstance) rebaseNativeActivityResult(owner *storyDeliveryOwner, batch *storyDeliveryBatch) error {
	s := owner.target
	if len(batch.receipt.events) != 1 || len(batch.rows) != 1 || batch.rows[0].RowKind != SAIncident {
		return fmt.Errorf("invalid frozen native activity result batch")
	}
	event := batch.receipt.events[0]
	payload, ok := event.payload.(ActivityResultIncident)
	if !ok || payload.ActivityHash != a.selection.ActivityHash || payload.Player.CharacterKey != owner.core.Join.Identity.CharacterKey ||
		payload.Header.Subject.Key != owner.core.MissionSeed || event.id == "" {
		return fmt.Errorf("replacement changed native result world ownership")
	}
	body, err := event.marshal()
	if err != nil || !bytes.Equal(body, batch.rows[0].Body) {
		return fmt.Errorf("frozen native result payload changed")
	}
	pending, exists := owner.core.ActivityEvents.pending[event.id]
	if !exists || pending.serial != event.serial {
		return fmt.Errorf("replacement lost its pending native result occurrence")
	}
	retained, err := pending.marshal()
	if err != nil || !bytes.Equal(retained, body) {
		return fmt.Errorf("replacement changed its retained native result payload")
	}
	receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation, events: []activityEventPublication{event}}
	row := s.restorationWire().generatedResponse(s.serviceToken, SAIncident, body)
	row.missionPublication = receipt
	batch.rows, batch.receipt, batch.pending, batch.prepared = []SelectedAccountResponse{row}, receipt, nil, false
	return nil
}

// This is a real typed activity result, distinct from a gameplay completion
// command or an XP award. The DB freezes the original owned objectives before
// transport and applies that decision only after this exact whole write.
// Caller holds activity.mu; the ordinary story delivery plan owns retries and
// same-instance transport replacement.
func (a *activityInstance) publishMissionCinematicResult(ctx context.Context, s *Session, movie *missionCinematicState) error {
	if movie == nil || s == nil || !a.missionCinematicSceneReady(s, movie, movie.definition.Scene) {
		return errStoryStreamPending
	}
	switch movie.definition.Result {
	case missionCinematicResultBeforePlayback:
		if movie.playing || movie.feedback.Lifecycle != cinematicIdle {
			return fmt.Errorf("cinematic entry result requires its unstarted movie")
		}
	case missionCinematicResultAfterRetirement:
		if !movie.playing || movie.feedback.Lifecycle != cinematicRetired || movie.delivered == nil {
			return fmt.Errorf("cinematic final result requires its delivered retirement")
		}
	default:
		return fmt.Errorf("cinematic has no native result policy")
	}
	id := "native-activity-result/" + movie.definition.Name
	if a.storyApplied[id] {
		return nil
	}
	if plan := a.storyPending[id]; plan != nil {
		return a.deliverStoryPlan(ctx, id, plan)
	}
	if len(a.storyPending) != 0 {
		return errStoryStreamPending
	}
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown || s == nil || s.server == nil || s.server.Store == nil || a.sockets[0] != s {
		return fmt.Errorf("native cinematic result requires the owned primary")
	}
	s.mu.Lock()
	core := s.selectedCore
	valid := core != nil && core == movie.core && !s.closed.Load() && !core.PeerWithdrawn &&
		core.Published && core.ClientSceneInitialized && !core.MissionPublishing &&
		core.Role == SelectedAccountPrimaryStream && core.Selection == a.selection &&
		core.Story != nil && core.Story.Started && core.Join.Identity.CharacterKey == movie.owner
	if !valid {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	payload, err := core.activityResultEvent(a.selection)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	event, due, err := core.ActivityEvents.freeze(id, core.MissionSeed, payload, incidentActivityResult, 2305, 1620, 509)
	if err != nil || !due {
		s.mu.Unlock()
		if err == nil {
			err = fmt.Errorf("native result has no retained delivery plan")
		}
		return err
	}
	body, err := event.marshal()
	generation := s.resourceJoinGeneration
	s.mu.Unlock()
	if err != nil {
		return err
	}
	request := db.NativeActivityResultRequest{
		AccountID: ownerAccount, CharacterID: ownerCharacter, InstanceID: a.id, EventID: id,
		ActivityHash: a.selection.ActivityHash, PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256(body)),
	}
	if err := s.server.Store.PrepareNativeActivityResult(ctx, request); err != nil {
		return err
	}
	s.mu.Lock()
	if s.selectedCore != core || s.resourceJoinGeneration != generation || s.closed.Load() || core.PeerWithdrawn || core.MissionPublishing {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	receipt := &missionPublicationReceipt{core: core, generation: generation, events: []activityEventPublication{event}}
	row := s.restorationWire().generatedResponse(s.serviceToken, SAIncident, body)
	row.missionPublication = receipt
	core.MissionPublishing = true
	plan := &storyDeliveryPlan{
		owners: map[int]*storyDeliveryOwner{1: {
			target: s, core: core, generation: generation,
			baseline: map[StorySensorKey]missionSensorState{}, initial: maps.Clone(core.SensorAuthority),
		}},
		batches: []*storyDeliveryBatch{{role: 1, rows: []SelectedAccountResponse{row}, receipt: receipt, after: map[StorySensorKey]missionSensorState{}}},
	}
	s.mu.Unlock()
	plan.finish = func(ctx context.Context, plan *storyDeliveryPlan) error {
		changes, _, err := s.server.Store.CommitNativeActivityResult(ctx, request)
		if err != nil {
			return err
		}
		primary := plan.owners[1].target
		main := primary.associatedMain()
		if main == nil || main.missionInstance() != a {
			return errStoryStreamPending
		}
		return main.publishCurrentQuestMutation(ctx, ownerAccount, ownerCharacter, changes)
	}
	if a.storyPending == nil {
		a.storyPending = make(map[string]*storyDeliveryPlan)
	}
	a.storyPending[id] = plan
	return a.deliverStoryPlan(ctx, id, plan)
}

func (s *Session) publishCurrentQuestMutation(ctx context.Context, accountID, characterID string, changes db.QuestVendorActionResult) error {
	selected, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if selected != characterID {
		return fmt.Errorf("quest publication character mismatch")
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	current, changed, err := s.reconcileCurrentQuestState(ctx, accountID, characterID)
	if err != nil {
		return err
	}
	changes, err = mergeQuestMutationResults(changes, current)
	if err != nil {
		return err
	}
	changes, retained, err := s.currentQuestPublication(ctx, characterID, changes)
	if err != nil || !changed && !retained && len(changes.RetiredKeys) == 0 && len(changes.GrantedKeys) == 0 && !changes.NativeValuesUpdated && !changes.LootUpdated {
		return err
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	payload, err := BuildQuestInventoryUpdateForBuild(ctx, s.server.Store, characterID, sequence, changes.RetiredKeys, changes.NativeValuesUpdated, s.activityBuild())
	if err != nil {
		return err
	}
	if changes.LootUpdated {
		payload, err = appendCurrentQuestLoot(ctx, s.server.Store, accountID, characterID, s.missionInstance(), payload)
		if err != nil {
			return err
		}
	}
	return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)})
}
