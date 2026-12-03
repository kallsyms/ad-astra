package bap

import (
	"context"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const roiStrikeHoardTarget uint32 = 0x527cbe00

var roiStrikeHoardPosition = [3]float32{17.622976, 419.59323, -60.86405}

func roiStrikeAdapter(spec authoredStrikeSpec) *activityAdapter {
	adapter := spec.adapter()
	ordinaryInput, ordinaryProject := adapter.Input, adapter.Project
	adapter.Input = func(ctx context.Context, activity *activityInstance, session *Session, request SelectedAccountRequest) error {
		nodes := activity.captureROIStrikeNodes(session, request)
		handled, err := activity.roiStrikeHoardInput(ctx, session, request)
		if handled || err != nil {
			return err
		}
		ordinaryErr := ordinaryInput(ctx, activity, session, request)
		if err := activity.observeROIStrikeNodes(ctx, nodes); err != nil {
			return err
		}
		if ordinaryErr != nil {
			return ordinaryErr
		}
		return activity.drain(ctx)
	}
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		if command.Type == "encounter.activate" && command.Objective == "hoard-publish" {
			return activity.publishROIStrikeHoard(ctx)
		}
		return ordinaryProject(ctx, activity, command, state)
	}
	return adapter
}

func (activity *activityInstance) roiStrikeHoardInput(ctx context.Context, session *Session, request SelectedAccountRequest) (bool, error) {
	if request.Kind != SAIncident || activity.game == nil {
		return false, nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return false, nil
	}
	report, err := DecodeCollectibleIncident(incident)
	if err != nil || report.Target != roiStrikeHoardTarget {
		return false, nil
	}
	if session == nil || session.server == nil || session.server.Store == nil || activity.sockets[0] != session ||
		session.restorationSocket != 1 || session.closed.Load() || !session.selectedCoreOwned ||
		activity.selection != roiWretchedEyeSelection || activity.kind != "wretched-eye" {
		return true, nil
	}
	snapshot := activity.game.Snapshot()
	if snapshot.State["completed"] != true || snapshot.State["phase"] != "mission_complete" || snapshot.State["scene"] != "silos" {
		return true, nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	valid := core != nil && core.Selection == activity.selection && core.Catalog == roiStrikeCatalog &&
		missionInteractionPlayerReady(core, wire) && core.Load.Epoch == wire.sensorEpoch &&
		wire.current.Index == 128 && report.MapBubble == 16 && report.ownedBy(core.Join.Identity.CharacterKey) &&
		collectiblePositionMatches(roiStrikeHoardPosition, report.Position)
	if valid {
		authority, present := activity.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiStrikeChest, 4, 0}).(ObjectInitialState)
		valid = present && authority.Enabled && authority.Generation > 0
	}
	characterKey := uint64(0)
	if core != nil {
		characterKey = core.Join.Identity.CharacterKey
	}
	session.mu.Unlock()
	if !valid {
		return true, nil
	}
	account, character, known := activity.ownerIdentity()
	if !known {
		return true, nil
	}
	guardian, err := session.server.Store.Character(ctx, character)
	if err != nil || guardian.AccountID != account || guardian.RuntimeKeyHex != fmt.Sprintf("%016x", characterKey) {
		return true, err
	}
	_, _, err = session.server.Store.ClaimWretchedEyeHoard(ctx, account, character, activity.id)
	if errors.Is(err, db.ErrStrikeHoardKeyUnavailable) {
		return true, nil
	}
	if err != nil {
		return true, err
	}
	if err := activity.game.Dispatch(ctx, game.Event{ID: "wretched-eye-hoard-receipt", Type: "strike.hoard.collected", Data: map[string]any{
		"scene": snapshot.State["scene"], "epoch": snapshot.State["sceneEpoch"],
		"observationEpoch": snapshot.State["observationEpoch"], "receiptCommitted": true,
	}}); err != nil {
		return true, err
	}
	return true, activity.drain(ctx)
}

func (activity *activityInstance) publishROIStrikeHoard(ctx context.Context) error {
	primary := activity.sockets[0]
	account, character, known := activity.ownerIdentity()
	if !known || primary == nil || primary.server == nil || primary.server.Store == nil {
		return errStoryStreamPending
	}
	main := primary.associatedMain()
	if main == nil {
		return errStoryStreamPending
	}
	receipt, found, err := primary.server.Store.WretchedEyeHoardReceipt(ctx, activity.id, character)
	if err != nil {
		return err
	}
	if !found || receipt.AccountID != account || len(receipt.GrantedKeys) != 1 {
		return fmt.Errorf("strike Hoard publication lacks its committed receipt")
	}
	return main.pushPersistedQuestMutation(ctx, character, db.QuestVendorActionResult{
		CharacterID: character, RetiredKeys: receipt.RetiredKeys, GrantedKeys: receipt.GrantedKeys,
	})
}
