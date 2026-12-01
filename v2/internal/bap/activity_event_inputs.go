package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Descriptor-backed +48 hashes have lexical FNV-1 preimages "portal" and
// "daily", but the native field intent is unresolved. The bounded authored,
// manifest and native lookup is recorded in activity-entry-category-evidence.json.
// The registered PS3 activity descriptor80a60d9f has the same +5c value for
// all21 Strike-category nodes. Each supported selection still declares that
// authored input in its definition; an unknown strike is not admitted by type.
const (
	strikeEntryUnknown48 uint32 = 0xb9d966e7
	patrolEntryUnknown48 uint32 = 0x71aec1dc
)

// Core-owned primary activities retain an explicit player-entry occurrence.
// Shared Tower's room adapter has a separate ownership lifecycle; the tag
// itself is never a world-wide deduplication key.
type activityPlayerEntry struct {
	occurrence uint64
	payload    ActivityPlayerIncident
	eligible   bool
	published  bool
}

// These fields are the successfully published player/service binding, distinct
// from the latest observed member. Each membership freezes its own next value.
type activityEntryBinding struct {
	authorityKind uint64
	serviceToken  uint64
}

// A receipt applies only the fields in its frozen outgoing member. Applying
// these in writer order also handles two immediate sends queued before either
// receipt: the second can use the first successful write, never newer input.
type activityEntryBindingUpdate struct {
	authorityKind *uint64
	serviceToken  *uint64
}

func (core *selectedAccountCore) noteActivityEntryMembership(prepared *selectedAccountPreparedPublication) {
	if update := prepared.entryBinding; update != nil {
		if update.authorityKind != nil {
			core.entryBinding.authorityKind = *update.authorityKind
		}
		if update.serviceToken != nil {
			core.entryBinding.serviceToken = *update.serviceToken
		}
	}
	if core.entryBinding.authorityKind == 3 && core.entryBinding.serviceToken == core.Join.ServiceToken {
		core.noteActivityPlayerEntry(prepared.playerEntry)
	}
}

func (core *selectedAccountCore) admittedEntrySelection() (DirectorSelection, bool) {
	if core.City != nil {
		return cityArrivalActivity, true
	}
	if definition, registered := activityDefinitions[core.Selection]; registered && definition.Build == bapwire.ClientBuildOrbis56578 {
		if core.Globals.Descriptor.Build != bapwire.ClientBuildOrbis56578 || validateOrbisActivityDefinition(core.Selection, definition) != nil {
			return DirectorSelection{}, false
		}
		switch core.Selection.ActivityType {
		case directorActivityTypeStory, directorActivityTypeSocial, directorActivityTypeCinematic:
			return core.Selection, true
		case directorActivityTypeStrike:
			return core.Selection, definition.EntryUnknown48 != 0
		default:
			return DirectorSelection{}, false
		}
	}
	if isStrikeActivityType(core.Selection.ActivityType) {
		definition, registered := activityDefinitions[core.Selection]
		return core.Selection, registered && definition.EntryUnknown48 != 0
	}
	switch core.Selection {
	case guardianActivity, restorationActivity, darkWithinActivity, warmindActivity, venusIshtarActivity, cosmodromePatrolActivity, moonPatrolActivity, venusPatrolActivity, marsPatrolActivity, towerActivity, reefActivity:
		return core.Selection, true
	default:
		return DirectorSelection{}, false
	}
}

func (entry activityPlayerEntry) id() string {
	return fmt.Sprintf("player-entry/%016x/%d", entry.payload.Player.CharacterKey, entry.occurrence)
}

func (core *selectedAccountCore) prepareActivityPlayerEntry(prepared *selectedAccountPreparedPublication) error {
	selection, supported := core.admittedEntrySelection()
	if !supported || core.Role != SelectedAccountPrimaryStream || prepared.data.membership == nil {
		return nil
	}
	group, ok := core.localMembershipGroup()
	if !ok {
		return fmt.Errorf("activity entry has no admitted membership")
	}
	delta := prepared.data.membership.Slots[group].Authority
	if delta == nil {
		return nil
	}
	var update activityEntryBindingUpdate
	if kind, present := delta.Identity[0]; present {
		update.authorityKind = resourcePointer(kind)
	}
	if token, present := delta.Identity[3]; present {
		update.serviceToken = resourcePointer(token)
	}
	if update.authorityKind == nil && update.serviceToken == nil {
		return nil
	}
	prepared.entryBinding = &update
	if update.authorityKind != nil && *update.authorityKind != 3 || update.serviceToken != nil && *update.serviceToken != core.Join.ServiceToken {
		return nil
	}
	if core.PlayerEntry == nil {
		payload, err := core.activityPlayerEvent(selection)
		if err != nil {
			return err
		}
		core.PlayerEntry = &activityPlayerEntry{occurrence: 1, payload: payload}
	}
	if !core.PlayerEntry.published {
		prepared.playerEntry = resourcePointer(*core.PlayerEntry)
	}
	return nil
}

func (core *selectedAccountCore) noteActivityPlayerEntry(entry *activityPlayerEntry) {
	if entry == nil || core.PlayerEntry == nil {
		return
	}
	current := core.PlayerEntry
	if current.occurrence != entry.occurrence || current.payload != entry.payload || current.published {
		return
	}
	current.eligible = true
	if core.City != nil {
		core.Publication.startup = true
	} else {
		core.Publication.entry = true
	}
}

// Only the actual membership frozen in this replacement admission can release
// an entry whose former membership write failed. A load baseline by itself is
// insufficient; if the new profile is incomplete, a fresh C15 must bind it.
func (core *selectedAccountCore) prepareActivityBaselineEntry(baseline *selectedAccountPreparedPublication) error {
	prepared := selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: resourcePointer(cloneMembershipDelta(core.Membership))}}
	if err := core.prepareActivityPlayerEntry(&prepared); err != nil {
		return err
	}
	baseline.playerEntry = prepared.playerEntry
	baseline.entryBinding = prepared.entryBinding
	return nil
}

// Non-cinematic adapters use the existing selected-publication owner for the
// singleton entry stage. City supplies the same immutable event to its existing
// cinematic stage drain, which also retains its independent load obligation.
func (core *selectedAccountCore) prepareActivityEntryEvent(token [8]byte) (*selectedAccountPreparedPublication, error) {
	entry := core.PlayerEntry
	if core.City != nil || entry == nil || !entry.eligible || entry.published {
		return nil, nil
	}
	state := core.ActivityEvents.clone()
	event, due, err := state.freeze(entry.id(), core.MissionSeed, entry.payload, incidentActivityPlayer)
	if err != nil || !due {
		return nil, err
	}
	body, err := event.marshal()
	if err != nil {
		return nil, err
	}
	core.ActivityEvents = state
	return &selectedAccountPreparedPublication{
		rows:   []SelectedAccountResponse{NewSelectedAccountResponse(token, SAIncident, body)},
		events: []activityEventPublication{event}, eventsPrepared: true,
	}, nil
}

func (core *selectedAccountCore) acknowledgeActivityEntryEvents(events []activityEventPublication) {
	if core.PlayerEntry == nil {
		return
	}
	entry := core.PlayerEntry
	for _, event := range events {
		if event.id == entry.id() && core.ActivityEvents.written[event.id] {
			entry.published = true
			core.Publication.entry = false
			if core.City == nil {
				continue
			}
			// Any movie input received while entry publication was blocked
			// still belongs to the next ordinary owned stage.
			if len(core.City.observed) != 0 || core.City.continuation != cityNoContinuation || core.City.entryLoadPending {
				if demand := core.pendingMissionSnapshot(); demand != nil {
					demand.city = true
					demand.cityLoad = demand.cityLoad || core.City.entryLoadPending
					core.City.entryLoadPending = false
				}
			}
		}
	}
}

// activityPlayerEvent derives identity from the admitted, retained roster. The
// current membership identity includes validated C16 nonce updates; a frozen
// event retains the identity of its occurrence through transport replacement.
func (core *selectedAccountCore) activityPlayerEvent(selection DirectorSelection) (ActivityPlayerIncident, error) {
	var event ActivityPlayerIncident
	group, ok := core.localMembershipGroup()
	if !ok {
		return event, fmt.Errorf("activity event has no unique admitted group")
	}
	identity, err := ParseSelectedAccountJoinIdentity(core.Membership.Slots[group].Identity)
	if err != nil {
		return event, err
	}
	admitted := identity
	admitted.ConnectionIdentity = core.Join.Identity.ConnectionIdentity
	if admitted != core.Join.Identity {
		return event, fmt.Errorf("activity event identity no longer belongs to admission")
	}
	baseline, err := core.activityEntryAuthorities(selection)
	if err != nil {
		return event, err
	}
	count := 0
	for _, state := range baseline {
		player, ok := state.(missionPlayerState)
		if ok && player.CharacterKey == identity.CharacterKey {
			count++
			event.Player.Team = player.Team
		}
	}
	if count != 1 {
		return event, fmt.Errorf("activity event has %d retained players for admitted character", count)
	}
	var scene packageSceneDefinition
	if adapter := selectionActivityAdapter(selection); adapter != nil && adapter.Social != nil && adapter.Social.PackageScene != nil {
		scene, err = adapter.Social.PackageScene(core.Definition.InitialInsertion)
	} else {
		scene, err = destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
	}
	if err != nil {
		return event, err
	}
	scenarioName := scene.PackageName
	if core.Globals.Descriptor.Build == bapwire.ClientBuildOrbis56578 {
		definition, err := activityDefinitionForBuild(selection, bapwire.ClientBuildOrbis56578)
		if err != nil {
			return event, err
		}
		// The native scenario root names its destination (observatory_iron,
		// for example). Activity events identify the installed scenario symbol.
		if _, err := orbisScenarioForActivity(definition); err != nil {
			return event, err
		}
		scenarioName = definition.Scenario
		if scenarioName == "" {
			scenarioName = definition.Global.ActivityIdentifier
		}
	}
	if scenarioName == "" {
		return event, fmt.Errorf("activity event lacks authored scenario name")
	}
	event.Player.CharacterKey = identity.CharacterKey
	event.Player.Unknown10 = core.MissionSeed
	event.Player.Unknown18 = identity.ConnectionIdentity
	event.ActivityHash = selection.ActivityHash
	event.ScenarioHash = authoredNameHash(scenarioName)
	// These two hash positions agree across story, social and cinematic
	// captures. Patrol is a counterexample and requires its own authored inputs.
	switch selection.ActivityType {
	case directorActivityTypeStory, directorActivityTypeSocial, directorActivityTypeCinematic:
		event.Unknown44 = directorActivityTypeStory
		event.Unknown48 = selection.ActivityType
	case directorActivityTypeStrike, directorActivityTypeStrikePlaylist, directorActivityTypeNightfall:
		definition, supported := activityDefinitions[selection]
		if !supported || definition.EntryUnknown48 == 0 {
			return event, fmt.Errorf("activity event strike category inputs unresolved for %08x", selection.ActivityHash)
		}
		// Keep the descriptor input separate from the selected Strike category.
		// Its lexical preimage does not establish the incident field's intent.
		event.Unknown44 = selection.ActivityType
		event.Unknown48 = definition.EntryUnknown48
	default:
		if selection.ActivityType != directorActivityTypePatrol || activityDefinitions[selection].PatrolController == nil {
			return event, fmt.Errorf("activity event category inputs unresolved for %08x", selection.ActivityType)
		}
		event.Unknown44 = selection.ActivityType
		event.Unknown48 = patrolEntryUnknown48
	}
	event.Unknown4C = EmptyDefinitionHash
	return event, nil
}

func (core *selectedAccountCore) activityEntryAuthorities(selection DirectorSelection) (map[StorySensorKey]missionSensorState, error) {
	if adapter := selectionActivityAdapter(selection); adapter != nil && adapter.Social != nil && adapter.Social.EntryAuthorities != nil {
		return adapter.Social.EntryAuthorities(core)
	}
	return core.storyBaselineAuthorities()
}

func (core *selectedAccountCore) activityResultEvent(selection DirectorSelection) (ActivityResultIncident, error) {
	player, err := core.activityPlayerEvent(selection)
	if err != nil {
		return ActivityResultIncident{}, err
	}
	player.Player.Unknown21 = 1
	result := ActivityResultIncident{
		Player: player.Player, ActivityHash: player.ActivityHash,
		Unknown48: player.Unknown44, Unknown4C: player.Unknown48,
		Unknown50: player.Unknown4C, ScenarioHash: player.ScenarioHash,
		Unknown68: 1, Unknown6C: 1,
	}
	if selection.ActivityType == directorActivityTypeCinematic {
		result.Unknown68, result.Unknown6C = -1, -1
	}
	return result, nil
}

// City completes the first phase's investment operation when its second scene
// load becomes idle. Hardware3683 places this event after globals and before
// the applied membership row; history41 follows that complete operation.
func (core *selectedAccountCore) prepareCityResultEvent(prepared *selectedAccountPreparedPublication, token [8]byte) error {
	if prepared.eventsPrepared || core.City == nil || core.City.Phase != 1 ||
		prepared.data.load == nil || !prepared.loadPrepared ||
		core.Load != prepared.data.load.after || core.Load.GoalPhase != 0 || core.Load.Goal.Index != 26 {
		return nil
	}
	payload, err := core.activityResultEvent(cityArrivalActivity)
	if err != nil {
		return err
	}
	state := core.ActivityEvents.clone()
	event, due, err := state.freeze("city/arrival-result", core.MissionSeed, payload, incidentActivityResult, 2305, 1620, 509)
	if err != nil {
		return err
	}
	if due {
		body, err := event.marshal()
		if err != nil {
			return err
		}
		last := len(prepared.rows) - 1
		if last < 0 || prepared.rows[last].RowKind != SAReplicateMembership {
			return fmt.Errorf("city result lacks its applied membership stage")
		}
		rows := clonePublicationRows(prepared.rows[:last])
		rows = append(rows, NewSelectedAccountResponse(token, SAIncident, body), prepared.rows[last])
		prepared.rows, prepared.events = rows, []activityEventPublication{event}
	}
	core.ActivityEvents = state
	prepared.eventsPrepared = true
	return nil
}
