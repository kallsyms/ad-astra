package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Caller owns the activity lock. The primary's actual admitted current scene
// scopes the native death-nonce ring; a persisted instance alone is insufficient
// after a client restart or a different bubble load.
func (a *activityInstance) currentQuestLootLifetime(character uint64) (string, bool) {
	primary := a.sockets[0]
	if a.retired || primary == nil {
		return "", false
	}
	primary.mu.Lock()
	defer primary.mu.Unlock()
	core, wire := primary.selectedCore, primary.restorationWire()
	if core == nil || !primary.selectedCoreOwned || primary.closed.Load() || primary.activity != a ||
		primary.restorationSocket != 1 || core.Role != SelectedAccountPrimaryStream || core.Selection != a.selection ||
		!core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn ||
		core.combatAdmissionIdentity == ([32]byte{}) || core.MissionSeed == 0 || core.Join.Identity.CharacterKey != character ||
		core.PendingMissionSceneLoad != nil || core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		core.Story == nil || !core.Story.Started || wire.current == nil || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived {
		return "", false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.Sequence == 0 || player.PlayerState == nil || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() ||
		player.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 {
		return "", false
	}
	return questLootLifetimeID(core, player.PlayerState.Core.ContentOrdinal), true
}

// A combat-only physical allocation changes no inventory item or objective.
// Publish its current field10 without replaying unrelated historical quest
// retirements. Actual pickups and combined acquisition/quest changes still use
// the ordinary quest inventory publication, including their required changes.
func (s *Session) publishCombatQuestMutation(ctx context.Context, accountID, characterID string, changes db.QuestVendorActionResult) error {
	allocationOnly := changes.LootUpdated && len(changes.RetiredKeys) == 0 && len(changes.GrantedKeys) == 0 &&
		!changes.NativeValuesUpdated && changes.Claim == nil && changes.AcquiredKey == "" &&
		len(changes.Claims) == 0 && len(changes.Acquisitions) == 0
	if !allocationOnly {
		return s.publishCurrentQuestMutation(ctx, accountID, characterID, changes)
	}
	selected, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if selected != characterID || changes.CharacterID != "" && changes.CharacterID != characterID {
		return fmt.Errorf("loot publication character mismatch")
	}
	s.questSyncMu.Lock()
	defer s.questSyncMu.Unlock()
	parentKey, _, err := ownedInvestmentKeys(ctx, s.server.Store, characterID)
	if err != nil {
		return err
	}
	sequence, err := s.nextResourceSeq(ctx)
	if err != nil {
		return err
	}
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey, Sequence: sequence}}}).MarshalPayload()
	if err != nil {
		return err
	}
	payload, err = appendCurrentQuestLoot(ctx, s.server.Store, accountID, characterID, s.missionInstance(), payload)
	if err != nil {
		return err
	}
	return s.enqueueBatchAndWait(ctx, []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)})
}

// Caller retains the activity lock through the source transaction and its
// projection. Read the current active/disabled slots; never replay a consumed
// reward item or a previous native world's allocation state.
func appendCurrentQuestLoot(ctx context.Context, store *db.Store, accountID, characterID string, activity *activityInstance, payload []byte) ([]byte, error) {
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return nil, err
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || activity == nil || activity.owner != accountID+"/"+characterID {
		return nil, fmt.Errorf("loot projection lacks its current owned activity")
	}
	lifetime, valid := activity.currentQuestLootLifetime(key)
	if !valid {
		return nil, errStoryStreamPending
	}
	current, err := store.ListQuestLootState(ctx, accountID, characterID, activity.id, lifetime)
	if err != nil {
		return nil, err
	}
	state := lootAllocationDelta{Counter: &current.Counter}
	build := activity.sockets[0].activityBuild()
	for _, allocation := range current.Slots {
		rawKind := allocation.RawKind
		if build == bapwire.ClientBuildOrbis56578 && rawKind != -1 {
			definition, known := investment.APIItemByRawKind(uint16(rawKind))
			index, installed := investment.OrbisItemIndex(definition.Hash)
			if !known || !installed {
				return nil, fmt.Errorf("loot kind %04x has no native item definition", rawKind)
			}
			rawKind = int(uint16(index) ^ 0x8000)
		}
		state.Slots = append(state.Slots, lootAllocation{Slot: allocation.Slot, RawKind: rawKind,
			Quantity: allocation.Quantity, Category: allocation.Category, SourceSerial: allocation.SourceSerial,
			SourceCharacter: allocation.SourceCharacter, AllocationID: allocation.AllocationID})
	}
	body, err := buildLootAllocationDelta(state)
	if err != nil {
		return nil, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil || len(list.Parents) != 1 || list.Parents[0].Type != ResourceParentInvestment {
		return nil, fmt.Errorf("loot projection requires its investment parent")
	}
	token := uint32(selectedCharacterSummaryChildToken)
	if build == bapwire.ClientBuildOrbis56578 {
		token = orbisProfileChecksum
	}
	list.Parents[0].Children = append(list.Parents[0].Children, ResourceChild{Token: token, Key: key, Body: body})
	return list.MarshalPayload()
}

func (s *Session) handleQuestLootPickup(ctx context.Context, plain Plaintext) error {
	reject := func() error {
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildLootPickupResult(lootPickupRejected, 0))
	}
	request, valid := ParseLootPickupRequest(plain.Payload)
	if !valid || s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject()
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil || character.ID == "" || character.RuntimeKeyHex != fmt.Sprintf("%016x", request.SourceCharacter) {
		return reject()
	}
	activity := s.missionInstance()
	if activity == nil {
		return reject()
	}
	activity.mu.Lock()
	defer activity.mu.Unlock()
	lifetime, valid := activity.currentQuestLootLifetime(request.SourceCharacter)
	if !valid || activity.owner != account.ID+"/"+character.ID {
		return reject()
	}
	changes, _, err := s.server.Store.PickupQuestLoot(ctx, db.QuestLootPickupRequest{
		AccountID: account.ID, CharacterID: character.ID, RequestID: fmt.Sprintf("%s/%d", s.id, plain.Context),
		InstanceID: activity.id, LifetimeID: lifetime, Category: request.Category, SourceSerial: request.SourceSerial,
		SourceCharacter: request.SourceCharacter, AllocationID: request.AllocationID,
	})
	if err != nil {
		return reject()
	}
	if err := s.publishCurrentQuestMutation(ctx, account.ID, character.ID, changes); err != nil {
		return err
	}
	return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildLootPickupCompletion(s.nextGeneratedSequence()))
}
