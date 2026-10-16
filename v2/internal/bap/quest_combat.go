package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Only a source-classified personal kill in the actual current admitted scene
// can attach this evidence to combat.report. The DB commits the acquisition or
// original EMPTY decision in the same transaction as that game event.
func (a *activityInstance) questCombatEvidence(s *Session, request SelectedAccountRequest, incident StoryIncident) *db.QuestCombatEvidence {
	return a.questCombatServiceEvidence(s, request, incident, false)
}

func (a *activityInstance) questCombatServiceEvidence(s *Session, request SelectedAccountRequest, incident StoryIncident, ambient bool) *db.QuestCombatEvidence {
	if s == nil || a.retired || a.policy == nil || a.policy.Destination == "" || a.policy.Kind != a.kind {
		return nil
	}
	definition, known := activityDefinitions[a.selection]
	if !known || definition.Kind != a.kind || definition.Destination != a.policy.Destination {
		return nil
	}
	if ambient {
		if s.restorationSocket != 0 || s.activity != nil || !s.resourceServiceOwned {
			return nil
		}
	} else if s.restorationSocket < 1 || s.restorationSocket > 2 || a.sockets[s.restorationSocket-1] != s {
		return nil
	}
	kind, _, _ := classifyMissionCombat(incident)
	report, err := DecodeCombatIncident(incident)
	if kind != "kill" || err != nil || report.Victim.Identity.CombatantNameHash == nil ||
		report.Victim.CharacterKey != nil && *report.Victim.CharacterKey != 0 {
		return nil
	}
	combatant := *report.Victim.Identity.CombatantNameHash
	matched := investment.DvalinDropDestination(a.policy.Destination)
	for _, policy := range investment.QuestAcquisitions() {
		for _, binding := range policy.CombatBindings {
			matched = matched || a.questCombatBindingMatches(binding, combatant)
		}
	}
	for _, policy := range investment.QuestLootDropPolicies() {
		for _, binding := range policy.CombatBindings {
			matched = matched || a.questCombatBindingMatches(binding, combatant)
		}
	}
	if !matched {
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	expectedRole := SelectedAccountPrimaryStream
	if ambient || s.restorationSocket == 2 {
		expectedRole = SelectedAccountCurrentWorldStream
	}
	if core == nil || !s.selectedCoreOwned || s.closed.Load() || !ambient && s.activity != a || core.Selection != a.selection ||
		core.Role != expectedRole || !core.Published || !core.ClientSceneInitialized || core.PeerWithdrawn ||
		core.combatAdmissionIdentity == ([32]byte{}) || binary.BigEndian.Uint64(request.ServiceToken[:]) != core.Join.ServiceToken ||
		core.PendingMissionSceneLoad != nil || core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		wire.current == nil || wire.current.Index < 0 || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || report.Context.Header.Subject.Key != core.Join.Identity.CharacterKey {
		s.mu.Unlock()
		return nil
	}
	selection, catalog, identity, current := core.Selection, core.Catalog, core.Join.Identity, wire.current.Index
	s.mu.Unlock()

	// Native Patrol kills arrive on the current-world service. Only the primary
	// owns the Ready/Started player handshake and the death ring used by0259.
	// Keep the reporting service's admission above, then join its exact current
	// scene/account/character to that primary rather than inventing a second
	// allocation lifetime from the auxiliary's separate C03 identity.
	lifetime, valid := a.currentQuestLootLifetime(identity.CharacterKey)
	if !valid {
		return nil
	}
	primary := a.sockets[0]
	primary.mu.Lock()
	pc, pw := primary.selectedCore, primary.restorationWire()
	joined := pc != nil && pc.Selection == selection && pc.Join.Identity.AccountKey == identity.AccountKey &&
		pc.Join.Identity.CharacterKey == identity.CharacterKey && pw.current != nil && pw.current.Index == current &&
		lifetime == questLootLifetimeID(pc, current>>3)
	if s != primary {
		joined = joined && a.policy.Catalog == pc.Catalog && a.policy.WorldCatalog != "" && a.policy.WorldCatalog == catalog
	}
	primary.mu.Unlock()
	if !joined {
		return nil
	}
	return &db.QuestCombatEvidence{Destination: a.policy.Destination, CombatantHash: combatant,
		PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256(request.Body)), SourceSerial: int32(report.Context.Header.Serial),
		SourceCharacter: report.Context.Header.Subject.Key, LifetimeID: lifetime}
}

func (a *activityInstance) questCombatBindingMatches(binding investment.QuestCombatBinding, combatant uint32) bool {
	if binding.Destination != a.policy.Destination || !slices.Contains(binding.CombatantHashes, combatant) {
		return false
	}
	for _, activity := range binding.ActivityBindings {
		if (activity.Kind == "" || activity.Kind == a.kind) && (activity.ActivityHash == 0 || activity.ActivityHash == a.selection.ActivityHash) {
			return true
		}
	}
	return false
}

// The source native admission, owned world and actual current content scope the
// client's death-nonce ring. No wall clock or synthetic request counter is used.
func questLootLifetimeID(core *selectedAccountCore, contentOrdinal int32) string {
	return fmt.Sprintf("%x/%016x/%d", core.combatAdmissionIdentity, core.MissionSeed, contentOrdinal)
}

// Delivery reads the original committed decision. It never evaluates an old
// kill against a quest acquired or a prerequisite reached afterward.
func (a *activityInstance) publishCombatQuestDecision(ctx context.Context, s *Session, accountID, characterID, eventID string, evidence db.QuestCombatEvidence) error {
	changes, _, err := s.server.Store.ApplyQuestCombatFact(ctx, db.QuestCombatFactRequest{
		AccountID: accountID, CharacterID: characterID, InstanceID: a.id, EventID: eventID,
		Destination: evidence.Destination, CombatantHash: evidence.CombatantHash, PayloadSHA256: evidence.PayloadSHA256,
		SourceSerial: evidence.SourceSerial, SourceCharacter: evidence.SourceCharacter, LifetimeID: evidence.LifetimeID,
	})
	if err != nil {
		return err
	}
	if len(changes.GrantedKeys) == 0 && len(changes.RetiredKeys) == 0 && !changes.NativeValuesUpdated && !changes.LootUpdated {
		return nil
	}
	main := s.associatedMain()
	if main == nil || main.missionInstance() != a {
		return errStoryStreamPending
	}
	return main.publishCombatQuestMutation(ctx, accountID, characterID, changes)
}

// Patrols retain a real owned unscripted snapshot, but have no JavaScript
// controller or combat.report CAS. Their first qualified personal-kill source
// therefore freezes acquisition/allocation/EMPTY in one direct DB transaction.
func (a *activityInstance) unscriptedQuestKillInput(ctx context.Context, s *Session, request SelectedAccountRequest) error {
	if request.Kind != SAIncident || s.server == nil || s.server.Store == nil {
		return nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return nil
	}
	evidence := a.questCombatEvidence(s, request, incident)
	if evidence == nil {
		return nil
	}
	kind, serial, _ := classifyMissionCombat(incident)
	identity, admitted := a.missionCombatEventIdentity(s, request, kind, serial)
	if !admitted {
		return nil
	}
	return a.commitUnscriptedQuestKill(ctx, s, evidence, identity)
}

func (a *activityInstance) commitUnscriptedQuestKill(ctx context.Context, s *Session, evidence *db.QuestCombatEvidence, identity string) error {
	ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
	if !ownerKnown {
		return fmt.Errorf("invalid personal-kill activity owner")
	}
	character, err := s.server.Store.Character(ctx, ownerCharacter)
	if err != nil {
		return err
	}
	if character.AccountID != ownerAccount || character.RuntimeKeyHex != fmt.Sprintf("%016x", evidence.SourceCharacter) {
		return nil
	}
	changes, _, err := s.server.Store.RecordQuestPersonalKill(ctx, db.QuestCombatFactRequest{
		AccountID: ownerAccount, CharacterID: ownerCharacter, InstanceID: a.id, EventID: identity,
		Destination: evidence.Destination, CombatantHash: evidence.CombatantHash, PayloadSHA256: evidence.PayloadSHA256,
		SourceSerial: evidence.SourceSerial, SourceCharacter: evidence.SourceCharacter, LifetimeID: evidence.LifetimeID,
	})
	if err != nil || len(changes.GrantedKeys) == 0 && !changes.NativeValuesUpdated && !changes.LootUpdated {
		return err
	}
	main := s.associatedMain()
	if main == nil || main.missionInstance() != a {
		return errStoryStreamPending
	}
	return main.publishCombatQuestMutation(ctx, ownerAccount, ownerCharacter, changes)
}
