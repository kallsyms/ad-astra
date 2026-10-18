package bap

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionDeathAdmission struct {
	identity   [32]byte
	generation uint64
}

// Caller holds a.mu. This observer grants no resource, objective, kill, quest,
// or checkpoint authority to an ambient current-world manager.
func (a *activityInstance) ambientMissionDeathInput(ctx context.Context, source *Session, request SelectedAccountRequest) error {
	if a.game == nil || request.Kind != SAIncident {
		return nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return nil
	}
	kind, _, _ := classifyMissionCombat(incident)
	if kind != "death" {
		if _, respawn := classifyMissionRespawn(incident); !respawn || !a.managedPlayerLifecycle() {
			return nil
		}
	}
	return a.missionCombatInput(ctx, source, request)
}

func (a *activityInstance) dispatchMissionDeathStatistics(ctx context.Context, identity string) error {
	if err := a.game.Dispatch(ctx, game.Event{ID: identity, Type: "combat.death-statistics", Data: map[string]any{"participant": a.owner, "kind": "death"}}); err != nil {
		return err
	}
	return a.drain(ctx)
}

// Join a current, authenticated service to the exact active primary scene and
// player. A preload target, old service, retired peer, or matching ordinal in a
// different scene is insufficient. Keep this separate from authored sockets:
// statistics observation does not make an ambient service a mission owner.
func (a *activityInstance) missionDeathAdmission(source *Session, request SelectedAccountRequest, character uint64) (missionDeathAdmission, bool) {
	return a.currentWorldPlayerAdmission(source, request, character, false)
}

// Lifecycle evidence may also come from an already authored current-world
// auxiliary. Its existing socket ownership remains unchanged; both forms must
// pass the same exact lease, character, current-map and primary-life join.
func (a *activityInstance) currentWorldPlayerAdmission(source *Session, request SelectedAccountRequest, character uint64, authored bool) (missionDeathAdmission, bool) {
	if a.retired || a.game == nil || source == nil || source.closed.Load() {
		return missionDeathAdmission{}, false
	}
	main := source.associatedMain()
	if main == nil || main.missionInstance() != a {
		return missionDeathAdmission{}, false
	}
	if _, current := a.currentQuestLootLifetime(character); !current {
		return missionDeathAdmission{}, false
	}
	primary := a.sockets[0]
	if primary == nil {
		return missionDeathAdmission{}, false
	}
	primary.mu.Lock()
	pc, pw := primary.selectedCore, primary.restorationWire()
	// The readiness helper above checks these too. Recheck its snapshot under
	// the same primary lock before dereferencing mutable admission/load state.
	if pc == nil || pw.current == nil || primary.closed.Load() {
		primary.mu.Unlock()
		return missionDeathAdmission{}, false
	}
	identity, scene, primaryGeneration := pc.Join.Identity, pw.current.Index, primary.resourceJoinGeneration
	primaryCatalog := pc.Catalog
	primaryToken := primary.serviceToken
	admission := missionDeathAdmission{identity: pc.combatAdmissionIdentity, generation: primaryGeneration}
	primary.mu.Unlock()

	main.mu.Lock()
	lease, exists := main.activityServiceLeases[source.id]
	primaryLease, primaryLeased := main.activityServiceLeases[primary.id]
	live := exists && lease.Session == source && lease.Generation == main.resourceActivity.Generation &&
		lease.Generation == primaryGeneration && main.resourceActivity.Selection == a.selection &&
		primaryLeased && primaryLease.Session == primary && primaryLease.Generation == primaryGeneration &&
		primaryLease.Role == SelectedAccountPrimaryStream && primaryLease.Token == primaryToken
	source.mu.Lock()
	core, wire := source.selectedCore, source.restorationWire()
	bound := source.activity == nil && source.restorationSocket == 0
	if authored && source.activity == a && source.restorationSocket > 1 && source.restorationSocket <= len(a.sockets) {
		bound = a.sockets[source.restorationSocket-1] == source
	}
	live = live && bound && source.resourceServiceOwned && source.selectedCoreOwned &&
		source.resourceJoinRole == SelectedAccountCurrentWorldStream && source.resourceJoinGeneration == lease.Generation &&
		lease.Role == SelectedAccountCurrentWorldStream && source.serviceToken == lease.Token &&
		core != nil && core.Role == SelectedAccountCurrentWorldStream && core.Selection == a.selection && core.Join.Identity.AccountKey == identity.AccountKey &&
		core.Join.Identity.CharacterKey == character && character == identity.CharacterKey &&
		core.Join.ServiceToken == binary.BigEndian.Uint64(lease.Token[:]) && request.ServiceToken == lease.Token &&
		core.combatAdmissionIdentity != ([32]byte{}) && core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn &&
		core.PendingMissionSceneLoad == nil && core.Load.GoalPhase == 0 && !core.Publication.loadPending() &&
		wire.current != nil && wire.current.Index == scene && wire.active && wire.pendingScene == nil &&
		(!wire.handoff || wire.purgeReceived)
	live = live && a.policy != nil && core != nil && primaryCatalog == a.policy.Catalog &&
		a.policy.WorldCatalog != "" && core.Catalog == a.policy.WorldCatalog
	source.mu.Unlock()
	main.mu.Unlock()
	return admission, live
}

func (a *activityInstance) missionDeathEventIdentity(source *Session, request SelectedAccountRequest, incident StoryIncident, serial string) (string, bool) {
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Kind != 1 || !report.Victim.ownedBy(report.Context.Header.Subject) {
		return "", false
	}
	admission, live := a.missionDeathAdmission(source, request, report.Context.Header.Subject.Key)
	if !live {
		return "", false
	}
	return fmt.Sprintf("combat/player/%016x/%x/death/%s", admission.generation, admission.identity, serial), true
}

// Already attached adapters retain their established combat admission guards.
// Canonicalize their receipt using the same primary producer namespace as the
// ambient observer without imposing a different readiness/scene lifecycle on
// Guardian or the older mission adapters. Legacy cores keep their old receipts.
func (a *activityInstance) missionDeathReceiptIdentity(serial string) (string, bool) {
	primary := a.sockets[0]
	if primary == nil {
		return "", false
	}
	primary.mu.Lock()
	defer primary.mu.Unlock()
	core := primary.selectedCore
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) {
		return "", false
	}
	// Exclude service/socket and scene so duplicate delivery cannot acquire a
	// new receipt after a public handoff, checkpoint, or transport replacement.
	// Serial is identity, not a freshness highwater: an unseen death delayed
	// until after respawn still belongs in the activity's historical total.
	return fmt.Sprintf("combat/player/%016x/%x/death/%s", primary.resourceJoinGeneration, core.combatAdmissionIdentity, serial), true
}
