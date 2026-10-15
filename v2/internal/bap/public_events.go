package bap

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// These are bounded preservation policies, not recovered retail scheduling or
// download rates. Guides establish a one-minute Ghost window and four-minute
// defense limit. Three minutes of actual ring occupancy leaves time to fight
// outside the ring. Sites rotate within the admitted scene every ten minutes.
const (
	publicEventFirstDelay     = 30 * time.Second
	publicEventCadence        = 10 * time.Minute
	warsatDeployWindow        = time.Minute
	warsatDefenseLimit        = 4 * time.Minute
	warsatDownloadDuration    = 3 * time.Minute
	publicEventResultDisplay  = 8 * time.Second
	publicEventMaximumTickGap = 3 * time.Second
)

type publicEventController struct {
	Registry string `json:"registry"`
	Family   int    `json:"family"`
	Index    int    `json:"index"`
	Name     string `json:"name"`
}

func (c publicEventController) key() StorySensorKey {
	registry, _ := strconv.ParseUint(c.Registry, 16, 32)
	return StorySensorKey{uint32(registry), c.Family, c.Index}
}

type publicEventWave struct {
	Controller   publicEventController `json:"controller"`
	Tier         int                   `json:"tier"`
	MemberCounts []int16               `json:"member_counts"`
}
type publicEventSite struct {
	Catalog      string                           `json:"catalog"`
	Planet       string                           `json:"planet"`
	MapBubble    int32                            `json:"map_bubble"`
	StateHash    string                           `json:"state_hash"`
	Prefix       string                           `json:"prefix"`
	Objective    publicEventController            `json:"objective"`
	Spawner      publicEventController            `json:"spawner"`
	Beacon       publicEventController            `json:"beacon"`
	Ghost        publicEventController            `json:"ghost"`
	Filter       publicEventController            `json:"filter"`
	Monitor      publicEventController            `json:"monitor"`
	AIObjective  publicEventController            `json:"ai_objective"`
	AIPolicyRows []int                            `json:"ai_policy_rows"`
	Position     [3]float32                       `json:"position"`
	Covers       []publicEventController          `json:"covers"`
	Waves        []publicEventWave                `json:"waves"`
	Sequences    map[string]publicEventController `json:"sequences"`
}

func (site publicEventSite) id() string {
	return fmt.Sprintf("%s/%d/%s/%s", site.Catalog, site.MapBubble, site.Objective.Registry, site.Prefix)
}

//go:embed content/public_events.json
var publicEventCatalogJSON []byte

var publicEventSites = sync.OnceValues(func() ([]publicEventSite, error) {
	data := publicEventCatalogJSON
	var source struct {
		FormatVersion int               `json:"format_version"`
		Sites         []publicEventSite `json:"sites"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		return nil, err
	}
	if source.FormatVersion != 1 {
		return nil, fmt.Errorf("unsupported public event catalog")
	}
	seen := map[string]bool{}
	for _, site := range source.Sites {
		if seen[site.id()] || len(site.Waves) == 0 || len(site.AIPolicyRows) == 0 {
			return nil, fmt.Errorf("invalid public event site")
		}
		seen[site.id()] = true
		scene, err := destinationPackageScene(site.Catalog, site.MapBubble*8)
		if err != nil || scene.StateHash != site.StateHash {
			return nil, fmt.Errorf("public event scene differs from source")
		}
		controllers := []publicEventController{site.Objective, site.Spawner, site.Beacon, site.Ghost, site.Filter, site.Monitor, site.AIObjective}
		controllers = append(controllers, site.Covers...)
		for _, wave := range site.Waves {
			controllers = append(controllers, wave.Controller)
		}
		for _, sequence := range site.Sequences {
			controllers = append(controllers, sequence)
		}
		for _, controller := range controllers {
			definition, err := scene.sensorNamed(controller.Registry, controller.Name, controller.Family)
			if err != nil || definition.Index != controller.Index || !sensorResourceScopeAllows(definition, SelectedAccountCurrentWorldStream) {
				return nil, fmt.Errorf("public event controller outside source scope: %s", controller.Name)
			}
		}
	}
	return source.Sites, nil
})

type publicEventPhase string

const (
	publicEventScheduled publicEventPhase = "scheduled"
	publicEventDeploy    publicEventPhase = "deploy"
	publicEventDefend    publicEventPhase = "defend"
	publicEventSuccess   publicEventPhase = "success"
	publicEventFailure   publicEventPhase = "failure"
)

// The launch owns event policy, while its actual public-world scene owns native
// controllers. No client can choose the occurrence ID or another participant.
// Transient occupancy is never restored from storage or another admission.
type patrolPublicEvent struct {
	SiteID              string           `json:"site"`
	Occurrence          uint32           `json:"occurrence"`
	Phase               publicEventPhase `json:"phase"`
	NextAt              int64            `json:"next_at"`
	Deadline            int64            `json:"deadline"`
	ProgressMillis      int64            `json:"progress_millis"`
	CompletedAt         int64            `json:"completed_at"`
	Participated        bool             `json:"participated"`
	Rewarded            bool             `json:"rewarded"`
	Pending             bool             `json:"pending"`
	Percent             int32            `json:"percent"`
	Wave                int              `json:"wave"`
	owner               *selectedAccountCore
	occupied            bool
	ringPresent         bool
	objectInactive      bool
	lastObjectSequence  uint32
	lastMonitorSequence uint32
	lastTick            time.Time
	published           *selectedAccountCore
	publishedPhase      publicEventPhase
	publishedWave       int
	publishedPlayers    ObjectivePlayerMask
	retainedPhase       publicEventPhase
	retainedWave        int
	publication         *publicEventPublication
}

type publicEventPublication struct {
	source  *Session
	core    *selectedAccountCore
	rows    []SelectedAccountResponse
	players ObjectivePlayerMask
}

type patrolPublicEvents struct {
	Revision uint64
	Events   map[int32]*patrolPublicEvent
	dirty    bool
}

func (a *activityInstance) loadPublicEvents(ctx context.Context, s *Session) error {
	if a.publicEvents != nil {
		return nil
	}
	owner := strings.SplitN(a.owner, "/", 2)
	if len(owner) != 2 || s.server == nil || s.server.Store == nil {
		return fmt.Errorf("public events lack owned persistence")
	}
	saved, err := s.server.Store.LoadPublicEventCheckpoint(ctx, owner[0], owner[1], a.id)
	if err != nil {
		return err
	}
	state := &patrolPublicEvents{Revision: saved.Revision, Events: map[int32]*patrolPublicEvent{}}
	if len(saved.State) > 0 {
		if err := json.Unmarshal(saved.State, &state.Events); err != nil {
			return err
		}
		if state.Events == nil {
			return fmt.Errorf("invalid public event checkpoint state")
		}
	}
	a.publicEvents = state
	return nil
}
func (a *activityInstance) persistPublicEvents(ctx context.Context, s *Session) error {
	state := a.publicEvents
	if state == nil || !state.dirty {
		return nil
	}
	owner := strings.SplitN(a.owner, "/", 2)
	data, err := json.Marshal(state.Events)
	if err != nil {
		return err
	}
	if err := s.server.Store.SavePublicEventCheckpoint(ctx, db.PublicEventCheckpointRequest{
		AccountID: owner[0], CharacterID: owner[1], InstanceID: a.id, PreviousRevision: state.Revision, State: data,
	}); err != nil {
		return err
	}
	state.Revision++
	state.dirty = false
	return nil
}

// Called under the launch mutex, after normal C03 and C06 admission checks.
// Cosmodrome uses authored auxiliary sockets; other patrols use ambient managers
// without an a.sockets entry. Both require their real validated Current/scene
// claim; an ambient manager is never given a fabricated mission socket.
func (a *activityInstance) publicEventInput(ctx context.Context, main, source *Session, request SelectedAccountRequest) error {
	if a.retired || a.game != nil || !publicEventPatrolActivity(a.kind) || main == nil || source == nil || source.associatedMain() != main || main.missionInstance() != a {
		return nil
	}
	sites, err := publicEventSites()
	if err != nil {
		return err
	}
	if err := a.loadPublicEvents(ctx, source); err != nil {
		return err
	}
	if err := a.persistPublicEvents(ctx, source); err != nil {
		return err
	}
	now := time.Now()
	source.mu.Lock()
	core := source.selectedCore
	var index int32
	var current bool
	if core != nil && core.Role == SelectedAccountCurrentWorldStream && core.Published && core.ClientSceneInitialized && !core.PeerWithdrawn && core.PublicWorld != nil {
		reference, committed := core.auxiliarySceneReference(nil)
		if committed && reference != nil {
			index = reference.Index
			core.PublicWorld.mu.Lock()
			current = core.PublicWorld.Owners[index].matches(source, core) && !source.closed.Load()
			core.PublicWorld.mu.Unlock()
		}
	}
	if !current {
		for _, event := range a.publicEvents.Events {
			if core != nil && event.owner == core {
				event.detachOwner()
			}
		}
		source.mu.Unlock()
		return nil
	}
	for eventIndex, event := range a.publicEvents.Events {
		if eventIndex != index && event.owner == core {
			event.detachOwner()
		}
	}
	var candidates []publicEventSite
	for _, site := range sites {
		if site.Catalog == core.Catalog && site.MapBubble*8 == index {
			candidates = append(candidates, site)
		}
	}
	if len(candidates) == 0 {
		source.mu.Unlock()
		return nil
	}
	event := a.publicEvents.Events[index]
	if event == nil {
		event = &patrolPublicEvent{SiteID: candidates[0].id(), Phase: publicEventScheduled, NextAt: now.Add(publicEventFirstDelay).UnixMilli(), Wave: -1}
		a.publicEvents.Events[index] = event
		a.publicEvents.dirty = true
	}
	site, ok := publicEventSiteByID(candidates, event.SiteID)
	if !ok {
		source.mu.Unlock()
		return fmt.Errorf("saved public event site outside admitted scene")
	}
	if event.owner != core {
		event.detachOwner()
		event.owner = core
		event.lastTick = now
	}
	if event.publication != nil {
		source.mu.Unlock()
		return a.publishPublicEvent(ctx, source, request, core, index, event, site, now)
	}
	if request.Kind == SAKind06 {
		update, decodeErr := decodeSelectedSense(request)
		if decodeErr != nil {
			source.mu.Unlock()
			return decodeErr
		}
		event.observe(core, site, update.Records, now)
	}
	changed := event.advance(now)
	if event.Phase == publicEventDefend {
		tiers := 0
		for _, wave := range site.Waves {
			tiers = max(tiers, wave.Tier+1)
		}
		wave := min(tiers-1, int(event.Percent)*tiers/100)
		if event.Wave != wave {
			event.Wave = wave
			event.Pending = true
			changed = true
		}
	}
	if changed {
		a.publicEvents.dirty = true
	}
	if event.Phase == publicEventScheduled && now.UnixMilli() >= event.NextAt {
		if event.Occurrence >= math.MaxInt32-1 {
			source.mu.Unlock()
			return fmt.Errorf("public event occurrence exhausted")
		}
		event.Occurrence++
		site = candidates[(int(event.Occurrence)-1)%len(candidates)]
		event.SiteID = site.id()
		event.Phase, event.Deadline = publicEventDeploy, now.Add(warsatDeployWindow).UnixMilli()
		event.ProgressMillis, event.CompletedAt = 0, 0
		event.Participated, event.Rewarded = false, false
		event.occupied, event.ringPresent, event.objectInactive = false, false, false
		event.lastObjectSequence, event.lastMonitorSequence = 0, 0
		event.Percent, event.Wave = 0, -1
		event.Pending = true
		event.published = nil
		a.publicEvents.dirty = true
		slog.Info("public event deploy", "instance", a.id, "site", event.SiteID, "occurrence", event.Occurrence)
	}
	if (event.Phase == publicEventSuccess || event.Phase == publicEventFailure) && event.Rewarded && now.UnixMilli() >= event.CompletedAt+publicEventResultDisplay.Milliseconds() {
		event.Phase = publicEventScheduled
		event.NextAt = event.CompletedAt + publicEventCadence.Milliseconds()
		event.Pending = true
		a.publicEvents.dirty = true
	}
	source.mu.Unlock()
	// Freeze terminal time and the real participation decision before any grant
	// or delayed write. Inventory independently checks original core age.
	if err := a.persistPublicEvents(ctx, source); err != nil {
		return err
	}
	if event.Phase == publicEventSuccess && !event.Rewarded {
		if event.Participated {
			owner := strings.SplitN(a.owner, "/", 2)
			result, _, err := source.server.Store.ApplyRelicWarsatCompletion(ctx, db.RelicWarsatCompletionRequest{
				AccountID: owner[0], CharacterID: owner[1], InstanceID: a.id,
				EventID: fmt.Sprintf("warsat/%s/%d", event.SiteID, event.Occurrence), Planet: site.Planet, CompletedAtUnixMilli: event.CompletedAt,
			})
			if err != nil {
				return err
			}
			if len(result.GrantedKeys) > 0 {
				if err := main.publishCurrentQuestMutation(ctx, owner[0], owner[1], result); err != nil {
					return err
				}
			}
		}
		event.Rewarded = true
		a.publicEvents.dirty = true
	} else if event.Phase == publicEventFailure && !event.Rewarded {
		event.Rewarded = true
		a.publicEvents.dirty = true
	}
	if err := a.persistPublicEvents(ctx, source); err != nil {
		return err
	}
	return a.publishPublicEvent(ctx, source, request, core, index, event, site, now)
}
func publicEventPatrolActivity(kind string) bool {
	return kind == "cosmodrome-patrol" || kind == "moon-patrol" || kind == "mars-patrol"
}
func publicEventSiteByID(sites []publicEventSite, id string) (publicEventSite, bool) {
	for _, site := range sites {
		if site.id() == id {
			return site, true
		}
	}
	return publicEventSite{}, false
}

// A retained scene can be readmitted on the same socket. Its native occupancy
// and acknowledgement must not survive a departure or replacement admission.
func (event *patrolPublicEvent) detachOwner() {
	event.owner = nil
	event.publication = nil
	event.occupied, event.ringPresent, event.objectInactive = false, false, false
	event.lastObjectSequence, event.lastMonitorSequence = 0, 0
	event.lastTick = time.Time{}
}

func (event *patrolPublicEvent) observe(core *selectedAccountCore, site publicEventSite, records []StorySenseRecord, now time.Time) {
	// Expire pre-start presence too, before a newly received Ghost report can
	// reset the clock. No deployment time is earned when defense begins.
	event.advance(now)
	for _, record := range records {
		retained, ok := core.Senses[record.Sensor]
		if !ok || retained.Sequence != record.Sequence {
			continue
		}
		if record.Sensor == site.Spawner.key() && event.Phase == publicEventDeploy && record.Sequence > event.lastObjectSequence {
			event.lastObjectSequence = record.Sequence
			object, ok := record.ObjectState()
			demand, active := core.MissionAuthority[record.Sensor].(ObjectInitialState)
			interaction, hasInteraction := object.Interaction()
			if !ok || !active || !hasInteraction || !demand.Enabled || object.Generation != demand.Generation || !object.HasLiveEntity || interaction.Revision != int32(event.Occurrence) {
				continue
			}
			if !interaction.Active {
				event.objectInactive = true
				continue
			}
			if !event.objectInactive || now.UnixMilli() >= event.Deadline {
				continue
			}
			event.Phase, event.Deadline = publicEventDefend, now.Add(warsatDefenseLimit).UnixMilli()
			// Native monitors report changes, so someone already in the ring
			// need not produce another report when Ghost starts the defense.
			event.occupied = event.ringPresent
			event.Participated = true
			event.Pending = true
			event.lastTick = now
			event.Wave = 0
		}
		if record.Sensor == site.Monitor.key() && record.Sequence > event.lastMonitorSequence {
			event.lastMonitorSequence = record.Sequence
			sense, ok := playerMonitorSense(record)
			if !ok || sense.Unknown08 != int32(event.Occurrence) || sense.MatchedCount < 0 || sense.AnyMatched != (sense.MatchedCount > 0) {
				continue
			}
			// The previous occupancy owns time before this newly received report.
			event.advance(now)
			event.ringPresent = sense.AnyMatched
			event.occupied = event.Phase == publicEventDefend && sense.AnyMatched
			event.Participated = event.Participated || event.occupied
			event.lastTick = now
		}
	}
}

// Only authenticated, currently owned traffic advances occupancy time. A gap
// longer than the liveness bound earns no time and clears presence until a new
// native report. AllMatched is deliberately not a presence predicate.
func (event *patrolPublicEvent) advance(now time.Time) bool {
	beforePhase, beforePercent := event.Phase, event.Percent
	delta := now.Sub(event.lastTick)
	if !event.lastTick.IsZero() && delta > publicEventMaximumTickGap {
		event.occupied, event.ringPresent = false, false
	}
	if event.Phase == publicEventDefend {
		if !event.lastTick.IsZero() && delta > 0 && delta <= publicEventMaximumTickGap && event.occupied {
			end := min(now.UnixMilli(), event.Deadline)
			start := event.lastTick.UnixMilli()
			earned := max(int64(0), end-start)
			needed := warsatDownloadDuration.Milliseconds() - event.ProgressMillis
			if earned >= needed {
				event.CompletedAt = start + needed
			}
			event.ProgressMillis = min(event.ProgressMillis+earned, warsatDownloadDuration.Milliseconds())
		}
		event.Percent = int32(event.ProgressMillis * 100 / warsatDownloadDuration.Milliseconds())
		if event.Percent >= 100 {
			event.Phase = publicEventSuccess
			event.occupied = false
			event.Pending = true
		}
	}
	if (event.Phase == publicEventDeploy || event.Phase == publicEventDefend) && now.UnixMilli() >= event.Deadline {
		event.Phase, event.CompletedAt = publicEventFailure, event.Deadline
		event.occupied = false
		event.Pending = true
	}
	event.lastTick = now
	if event.Phase != beforePhase || event.Percent != beforePercent {
		event.Pending = true
	}
	return event.Pending
}

func (a *activityInstance) publishPublicEvent(ctx context.Context, source *Session, request SelectedAccountRequest, core *selectedAccountCore, index int32, event *patrolPublicEvent, site publicEventSite, now time.Time) error {
	unlock, err := source.lockDestinationAdmission(request)
	if err != nil {
		return err
	}
	if source.selectedCore != core || core.PublicWorld == nil {
		unlock()
		return nil
	}
	reference, committed := core.auxiliarySceneReference(nil)
	if !committed || reference == nil || reference.Index != index || !core.ClientSceneInitialized || core.PeerWithdrawn {
		unlock()
		return nil
	}
	world := core.PublicWorld
	world.mu.Lock()
	owned := world.Owners[index].matches(source, core) && world.Scenes[index] != nil
	world.mu.Unlock()
	if !owned {
		unlock()
		return nil
	}
	if publication := event.publication; publication != nil && publication.source == source && publication.core == core {
		rows := publication.rows
		unlock()
		return event.deliverPublicEvent(ctx, source, core, rows, publication.players)
	}
	players := ObjectivePlayerMask(0)
	if event.Phase == publicEventDeploy || event.Phase == publicEventDefend {
		players = core.localObjectivePlayerMask()
	}
	if !event.Pending && event.published == core && event.publishedPlayers == players {
		unlock()
		return nil
	}
	source.towerBubble.advanceSensorClock(now)
	clock := source.towerBubble.sensorSequence
	commands := site.commands(event, core, clock, now, event.published != core || event.publishedPhase != event.Phase || event.publishedWave != event.Wave, event.retainedPhase != event.Phase || event.retainedWave != event.Wave)
	preparation := core.prepareMissionCommands()
	changed := map[StorySensorKey]int32{}
	for _, command := range commands {
		key := command.controller.key()
		if _, err := preparation.apply(key, command.state, command.restart, clock); err != nil {
			unlock()
			return err
		}
		changed[key] = index
	}
	// Validate all typed records before changing the replacement baseline.
	for _, state := range preparation.changed {
		if _, err := missionCommandRecord(state, false); err != nil {
			unlock()
			return err
		}
	}
	preparation.commit(core)
	world.mu.Lock()
	for key, state := range preparation.changed {
		world.Scenes[index].Authority[key] = state
		if squad, ok := state.(SquadSensorState); ok && squad.Generation != nil && squad.DesiredMemberCounts != nil {
			positive := false
			for _, count := range *squad.DesiredMemberCounts {
				positive = positive || count > 0
			}
			if positive {
				world.Scenes[index].Squads[key] = &publicSquadState{AmbientGeneration: *squad.Generation}
			}
		}
	}
	world.mu.Unlock()
	rows, err := source.destinationFeedbackRowsLocked(request.ServiceToken, changed, false)
	if err == nil {
		event.retainedPhase, event.retainedWave = event.Phase, event.Wave
		event.publication = &publicEventPublication{source: source, core: core, rows: rows, players: players}
	}
	unlock()
	if err != nil {
		return err
	}
	return event.deliverPublicEvent(ctx, source, core, rows, players)
}

func (event *patrolPublicEvent) deliverPublicEvent(ctx context.Context, source *Session, core *selectedAccountCore, rows []SelectedAccountResponse, players ObjectivePlayerMask) error {
	if err := source.sendSelectedAccountResponsesAndWait(ctx, rows); err != nil {
		return err
	}
	event.Pending = false
	event.publication = nil
	event.published, event.publishedPhase, event.publishedWave = core, event.Phase, event.Wave
	event.publishedPlayers = players
	return nil
}

type publicEventCommand struct {
	controller publicEventController
	state      missionSensorState
	restart    bool
}

func (site publicEventSite) commands(event *patrolPublicEvent, core *selectedAccountCore, clock uint32, now time.Time, phaseChanged, cohortChanged bool) []publicEventCommand {
	deploy, defend := event.Phase == publicEventDeploy, event.Phase == publicEventDefend
	active := deploy || defend
	objective := initialPlayerObjectiveState()
	if active {
		objective.Phase = 3
		objective.ShowTimer = resourcePointer(true)
		objective.PlayerMask = resourcePointer(core.localObjectivePlayerMask())
		objective.Completed, objective.Required = resourcePointer(event.Percent), resourcePointer(int32(100))
		objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: site.MapBubble,
			Position: site.Position, Target: SensorReference{site.Spawner.key().Key, 4, int16(site.Spawner.Index)}})
		remaining := max(int64(0), event.Deadline-now.UnixMilli()) / sensorClockTick.Milliseconds()
		objective.Timer = resourcePointer(missionCountdownState(int32(remaining), int32(clock)))
	} else if event.Phase == publicEventSuccess {
		objective.Phase = 4
		objective.Completed = resourcePointer(int32(100))
	}
	commands := []publicEventCommand{{site.Objective, objective, false}}
	if !phaseChanged {
		return commands
	}
	filter := ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{Operation: ObjectFilterInclude}}}
	filterKey := site.Filter.key()
	spawner := ObjectInitialState{Enabled: active, Arguments: []ObjectInitialArgument{
		{Filter: &ObjectFilterArgument{Field0: ObjectFilterRequireExternal, Reference: &filterKey, Field2: int32(event.Occurrence), Field3: defend}},
	}}
	commands = append(commands, publicEventCommand{site.Filter, filter, false}, publicEventCommand{site.Spawner, spawner, !active && event.Phase != publicEventScheduled},
		publicEventCommand{site.Beacon, ObjectInitialState{Enabled: deploy}, !deploy && event.Phase != publicEventScheduled},
		publicEventCommand{site.Ghost, ObjectInitialState{Enabled: defend}, !defend && event.Phase != publicEventScheduled},
		publicEventCommand{site.Monitor, PlayerMonitorState{Filter: SensorReference{filterKey.Key, 33, int16(filterKey.Index)}, Unknown08: int32(event.Occurrence)}, false})
	for _, cover := range site.Covers {
		commands = append(commands, publicEventCommand{cover, ObjectInitialState{Enabled: active}, !active && event.Phase != publicEventScheduled})
	}
	ai := zeroAIObjectiveInitialState()
	ai.TriggerRevision = event.Occurrence
	for _, row := range site.AIPolicyRows {
		ai.PolicyRevisions[row] = resourcePointer(uint8(event.Occurrence % 127))
	}
	commands = append(commands, publicEventCommand{site.AIObjective, *ai, false})
	for _, wave := range site.Waves {
		if !cohortChanged {
			continue
		}
		counts := make([]int16, len(wave.MemberCounts))
		if defend && wave.Tier == event.Wave {
			copy(counts, wave.MemberCounts)
		}
		objectiveKey := site.AIObjective.key()
		state := SquadSensorState{AIObjective: resourcePointer(SensorReference{objectiveKey.Key, 3, int16(objectiveKey.Index)}),
			DesiredMemberCounts: &counts, Unknown68: resourcePointer(int32(-1)), ObjectiveAttachment: resourcePointer(int32(site.AIPolicyRows[0]))}
		commands = append(commands, publicEventCommand{wave.Controller, state, defend && wave.Tier == event.Wave})
	}
	sequenceName := ""
	switch event.Phase {
	case publicEventDeploy:
		sequenceName = "seq_warsat_announce_generic"
	case publicEventDefend:
		sequenceName = "seq_warsat_engage_generic"
	case publicEventSuccess:
		sequenceName = "seq_warsat_complete_gold_generic"
	case publicEventFailure:
		sequenceName = "seq_warsat_complete_failure_generic"
	}
	if sequence, ok := site.Sequences[sequenceName]; ok {
		commands = append(commands, publicEventCommand{sequence, SequenceSensorState{Marker: 0, Source: nullSensorReference()}, false})
	}
	return commands
}
