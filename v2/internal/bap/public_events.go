package bap

import (
	"context"
	_ "embed"
	"encoding/binary"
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

// Scheduling remains reconstructed policy. The installed Warsat capture
// component 0x80aa856a supplies 180 seconds and solo rate 1.0; its capture receiver
// must be held in reset until Ghost starts defense. See the source/native
// contract in captures/ps3/analysis/20261015-warsat-progress/.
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

//go:embed content/public_events.json.gz
var publicEventCatalogJSON []byte

var publicEventSites = sync.OnceValues(func() ([]publicEventSite, error) {
	data, err := gunzipContentBytes(publicEventCatalogJSON)
	if err != nil {
		return nil, err
	}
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
	publicEventScheduled          publicEventPhase = "scheduled"
	publicEventDeploy             publicEventPhase = "deploy"
	publicEventDefend             publicEventPhase = "defend"
	publicEventSuccess            publicEventPhase = "success"
	publicEventFailure            publicEventPhase = "failure"
	publicEventRewardUnattributed                  = "unattributed-group-participation"
)

// The launch owns event policy, while its actual public-world scene owns native
// controllers. No client can choose the occurrence ID or another participant.
// Transient occupancy is never restored from storage or another admission.
type patrolPublicEvent struct {
	SiteID     string           `json:"site"`
	Occurrence uint32           `json:"occurrence"`
	Phase      publicEventPhase `json:"phase"`
	NextAt     int64            `json:"next_at"`
	Deadline   int64            `json:"deadline"`
	// ProgressMillis retains the historical high-water estimate, including old
	// checkpoints. NativeCapture is the current quantized display observation;
	// neither value independently authorizes completion.
	ProgressMillis int64                       `json:"progress_millis"`
	NativeCapture  *publicEventCaptureProgress `json:"native_capture,omitempty"`
	CompletedAt    int64                       `json:"completed_at"`
	Participated   bool                        `json:"participated"`
	Rewarded       bool                        `json:"rewarded"`
	// Aggregate monitor/capture feedback cannot attribute a group member's
	// participation. This occurrence retains that limit after departure/reload;
	// the next occurrence starts a fresh eligibility decision.
	UnattributedParticipation bool   `json:"unattributed_participation,omitempty"`
	ParticipationEpoch        uint64 `json:"participation_epoch,omitempty"`
	RewardDisposition         string `json:"reward_disposition,omitempty"`
	Pending                   bool   `json:"pending"`
	Percent                   int32  `json:"percent"`
	Wave                      int    `json:"wave"`
	owner                     *selectedAccountCore
	occupied                  bool
	ringPresent               bool
	ringPlayers               int32
	objectInactive            bool
	lastObjectSequence        uint32
	lastCaptureSequence       uint32
	captureOwner              *selectedAccountCore
	captureGeneration         int32
	captureBaseline           bool
	queuedCapture             []*publicEventCaptureObservation
	lastMonitorSequence       uint32
	monitorOwner              *selectedAccountCore
	queuedMonitor             *publicEventMonitorObservation
	lastTick                  time.Time
	published                 *selectedAccountCore
	publishedPhase            publicEventPhase
	publishedWave             int
	publishedPlayers          ObjectivePlayerMask
	retainedPhase             publicEventPhase
	retainedWave              int
	publication               *publicEventPublication
}

type publicEventCaptureProgress struct {
	FractionCode  uint8 `json:"fraction_code"`
	OwnerTeam     int8  `json:"owner_team"`
	ResetRevision int32 `json:"reset_revision"`
	ObservedAt    int64 `json:"observed_at"`
}

type publicEventCaptureObservation struct {
	core       *selectedAccountCore
	occurrence uint32
	generation int32
	sense      ObjectCaptureSense
	receivedAt time.Time
	terminal   bool
}

type publicEventMonitorObservation struct {
	core       *selectedAccountCore
	occurrence uint32
	sense      PlayerMonitorSense
	receivedAt time.Time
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

// The original activity's scoped store remains the checkpoint authority when
// a guest adopts its instance ID or the native replication leader changes.
// Per-character reward requests retain their separate ownership checks.
type publicEventPersistence struct {
	owner     string
	instance  string
	selection DirectorSelection
	store     *db.Store
}

func (a *activityInstance) publicEventParticipationContext() (epoch uint64, grouped, foreignOwner bool) {
	if a.group == nil {
		return 0, false, false
	}
	g := a.group
	g.mu.Lock()
	defer g.mu.Unlock()
	var participants int
	for view, admitted := range g.admitted {
		if admitted && !view.retired {
			participants++
		}
	}
	return g.publicEventJoinEpoch, participants > 1, g.publicEventStore != nil && g.publicEventStore.owner != a.owner
}

// Caller holds the activity/group event serializer. A reservation alone is
// insufficient: this exact facade must have its own admitted primary and main.
func (a *activityInstance) publicEventCheckpointOwner(s *Session) (*publicEventPersistence, error) {
	if s == nil {
		return nil, fmt.Errorf("public events lack owned persistence")
	}
	if a.group == nil {
		if s == nil || s.server == nil || s.server.Store == nil {
			return nil, fmt.Errorf("public events lack owned persistence")
		}
		return &publicEventPersistence{owner: a.owner, instance: a.id, selection: a.selection, store: s.server.Store}, nil
	}
	g := a.group
	main := s.associatedMain()
	current := main != nil && main.missionInstance() == a
	g.mu.Lock()
	defer g.mu.Unlock()
	persistence := g.publicEventStore
	if a.retired || !g.admitted[a] || !current || main.closed.Load() || g.mains[a] != main ||
		persistence == nil || persistence.store == nil || persistence.instance != a.id || persistence.selection != a.selection {
		return nil, fmt.Errorf("public event checkpoint lacks exact admitted group owner")
	}
	return persistence, nil
}

func (a *activityInstance) loadPublicEvents(ctx context.Context, s *Session) error {
	persistence, err := a.publicEventCheckpointOwner(s)
	if err != nil {
		return err
	}
	ownerAccount, ownerCharacter, ownerKnown := strings.Cut(persistence.owner, "/")
	if !ownerKnown || ownerAccount == "" || ownerCharacter == "" {
		return fmt.Errorf("public events lack owned persistence")
	}
	saved, err := persistence.store.LoadPublicEventCheckpoint(ctx, ownerAccount, ownerCharacter, persistence.instance)
	if err != nil {
		return err
	}
	if a.group != nil {
		a.group.mu.Lock()
		a.group.publicEventJoinEpoch = max(a.group.publicEventJoinEpoch, saved.ParticipationEpoch)
		a.group.mu.Unlock()
		if a.group.publicEvents != nil {
			a.publicEvents = a.group.publicEvents
			return nil
		}
	}
	if a.publicEvents != nil {
		return nil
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
	if a.group != nil {
		a.group.publicEvents = state
	}
	return nil
}
func (a *activityInstance) persistPublicEvents(ctx context.Context, s *Session) error {
	persistence, err := a.publicEventCheckpointOwner(s)
	if err != nil {
		return err
	}
	state := a.publicEvents
	if state == nil || !state.dirty {
		return nil
	}
	ownerAccount, ownerCharacter, _ := strings.Cut(persistence.owner, "/")
	data, err := json.Marshal(state.Events)
	if err != nil {
		return err
	}
	if err := persistence.store.SavePublicEventCheckpoint(ctx, db.PublicEventCheckpointRequest{
		AccountID: ownerAccount, CharacterID: ownerCharacter, InstanceID: persistence.instance, PreviousRevision: state.Revision, State: data,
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
	joinEpoch, grouped, foreignOwner := a.publicEventParticipationContext()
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
	if event.Phase == publicEventDeploy || event.Phase == publicEventDefend {
		if !event.UnattributedParticipation && (grouped || foreignOwner || joinEpoch != event.ParticipationEpoch) {
			event.UnattributedParticipation = true
			a.publicEvents.dirty = true
		}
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
	var records []StorySenseRecord
	if request.Kind == SAKind06 {
		update, decodeErr := decodeSelectedSense(request)
		if decodeErr != nil {
			source.mu.Unlock()
			return decodeErr
		}
		records = update.Records
	}
	if event.publication != nil {
		event.queueMonitorObservations(core, site, records, now)
		event.queueCaptureObservations(core, site, records, now)
		source.mu.Unlock()
		return a.publishPublicEvent(ctx, source, request, core, index, event, site, now)
	}
	if core.publicEventOwnerDisconnected() {
		event.queuedMonitor = nil
		event.clearRingPresence()
		event.clearCaptureObservations()
		// Consume current accepted monitor sequences without carrying their
		// presence into a later reconnect of this same admission.
		for _, record := range records {
			event.monitorObservation(core, site, record)
		}
	} else {
		event.applyQueuedMonitor(core, now)
		event.applyQueuedCapture(core)
		if len(records) > 0 {
			event.observe(core, site, records, now)
		}
	}
	changed := event.advance(now)
	if event.Phase == publicEventDefend {
		tiers := 0
		for _, wave := range site.Waves {
			tiers = max(tiers, wave.Tier+1)
		}
		wave := event.captureWave(tiers)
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
		if event.Occurrence >= math.MaxInt32/2-1 {
			source.mu.Unlock()
			return fmt.Errorf("public event occurrence exhausted")
		}
		event.Occurrence++
		site = candidates[(int(event.Occurrence)-1)%len(candidates)]
		event.SiteID = site.id()
		event.Phase, event.Deadline = publicEventDeploy, now.Add(warsatDeployWindow).UnixMilli()
		event.ProgressMillis, event.CompletedAt = 0, 0
		event.NativeCapture = nil
		event.Participated, event.Rewarded = false, false
		event.UnattributedParticipation = grouped || foreignOwner
		event.ParticipationEpoch = joinEpoch
		event.RewardDisposition = ""
		event.clearRingPresence()
		event.objectInactive = false
		event.lastObjectSequence, event.lastMonitorSequence = 0, 0
		event.queuedMonitor = nil
		event.clearCaptureObservations()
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
		if event.UnattributedParticipation || grouped || foreignOwner || joinEpoch != event.ParticipationEpoch {
			// Do not relabel an aggregate guest/party observation as the
			// original owner's participation or retry an impossible private
			// owner request forever. Native success/result still settles.
			event.UnattributedParticipation = true
			event.RewardDisposition = publicEventRewardUnattributed
		} else if event.Participated {
			ownerAccount, ownerCharacter, _ := a.ownerIdentity()
			result, _, err := source.server.Store.ApplyRelicWarsatCompletion(ctx, db.RelicWarsatCompletionRequest{
				AccountID: ownerAccount, CharacterID: ownerCharacter, InstanceID: a.id,
				EventID: fmt.Sprintf("warsat/%s/%d", event.SiteID, event.Occurrence), Planet: site.Planet, CompletedAtUnixMilli: event.CompletedAt,
			})
			if err != nil {
				return err
			}
			if len(result.GrantedKeys) > 0 {
				if err := main.publishCurrentQuestMutation(ctx, ownerAccount, ownerCharacter, result); err != nil {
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
	event.clearRingPresence()
	event.objectInactive = false
	event.lastObjectSequence = 0
	// A same-core scene return retains its admitted sequence domain. A new
	// core resets the watermark when its first monitor report is accepted.
	event.queuedMonitor = nil
	event.clearCaptureObservations()
	event.lastTick = time.Time{}
}

func (event *patrolPublicEvent) clearCaptureObservations() {
	event.lastCaptureSequence = 0
	event.captureOwner = nil
	event.captureGeneration = 0
	event.captureBaseline = false
	event.queuedCapture = nil
}

func (event *patrolPublicEvent) clearRingPresence() {
	event.occupied, event.ringPresent = false, false
	event.ringPlayers = 0
}

// monitorObservation accepts only this admission's already committed report.
// Native reports count the actual filtered volume intersection; membership
// size and the objective's presentation mask are not occupancy evidence.
func (event *patrolPublicEvent) monitorObservation(core *selectedAccountCore, site publicEventSite, record StorySenseRecord) (PlayerMonitorSense, bool) {
	if record.Sensor != site.Monitor.key() {
		return PlayerMonitorSense{}, false
	}
	retained, accepted := core.Senses[record.Sensor]
	if !accepted || retained.Sequence != record.Sequence {
		return PlayerMonitorSense{}, false
	}
	if event.monitorOwner != core {
		event.monitorOwner = core
		event.lastMonitorSequence = 0
	}
	if record.Sequence <= event.lastMonitorSequence {
		return PlayerMonitorSense{}, false
	}
	event.lastMonitorSequence = record.Sequence
	sense, valid := playerMonitorSense(record)
	if !valid || sense.Unknown08 != int32(event.Occurrence) || sense.MatchedCount < 0 || sense.AnyMatched != (sense.MatchedCount > 0) {
		return PlayerMonitorSense{}, false
	}
	return sense, true
}

func (event *patrolPublicEvent) applyMonitorPresence(sense PlayerMonitorSense, now time.Time) {
	if event.Phase != publicEventDeploy && event.Phase != publicEventDefend {
		event.clearRingPresence()
		event.lastTick = now
		return
	}
	event.ringPresent = sense.AnyMatched
	event.ringPlayers = sense.MatchedCount
	event.occupied = event.Phase == publicEventDefend && sense.AnyMatched
	event.Participated = event.Participated || event.occupied
	event.lastTick = now
}

// Frozen output must retry literally, but a newly accepted change-only monitor
// report must not disappear during that retry. Duplicate sequences do not renew
// this receipt time, and a detached owner discards the queued observation.
func (event *patrolPublicEvent) queueMonitorObservations(core *selectedAccountCore, site publicEventSite, records []StorySenseRecord, now time.Time) {
	for _, record := range records {
		if sense, accepted := event.monitorObservation(core, site, record); accepted {
			event.queuedMonitor = &publicEventMonitorObservation{core: core, occurrence: event.Occurrence, sense: sense, receivedAt: now}
		}
	}
}

func (event *patrolPublicEvent) applyQueuedMonitor(core *selectedAccountCore, now time.Time) {
	queued := event.queuedMonitor
	if queued == nil {
		return
	}
	event.queuedMonitor = nil
	// The uncertain retry interval earns no occupancy time, including when
	// the most recent report is fresh enough to establish present occupancy.
	event.lastTick = now
	age := now.Sub(queued.receivedAt)
	if queued.core != core || queued.occurrence != event.Occurrence || age < 0 || age > publicEventMaximumTickGap {
		event.clearRingPresence()
		return
	}
	event.applyMonitorPresence(queued.sense, now)
}

// The published ambient player authority supplies the team. Sensor ordinals
// and membership GROUPs are independent, so identify the unique character
// binding rather than assuming native player slot zero or a universal team.
func publicEventPlayerTeam(core *selectedAccountCore) (int8, bool) {
	if core == nil || core.PlayerCharacterKey == 0 {
		return 0, false
	}
	var team int8
	found := false
	for key, value := range core.MissionAuthority {
		player, ok := value.(missionPlayerState)
		if !ok || key.Key != 0xeaaf16e2 || key.Variant != 12 || player.CharacterKey != core.PlayerCharacterKey {
			continue
		}
		if found || player.Team < 0 || player.Team >= 32 {
			return 0, false
		}
		team, found = player.Team, true
	}
	return team, found
}

func (event *patrolPublicEvent) captureObservation(core *selectedAccountCore, site publicEventSite, record StorySenseRecord, now time.Time) (*publicEventCaptureObservation, bool) {
	if record.Sensor != site.Spawner.key() || event.Phase != publicEventDeploy && event.Phase != publicEventDefend {
		return nil, false
	}
	retained, committed := core.Senses[record.Sensor]
	if !committed || retained.Sequence != record.Sequence {
		return nil, false
	}
	if event.captureOwner != core {
		event.clearCaptureObservations()
		event.captureOwner = core
	}
	if record.Sequence <= event.lastCaptureSequence {
		return nil, false
	}
	event.lastCaptureSequence = record.Sequence
	object, valid := record.ObjectState()
	authority, published := core.MissionAuthority[record.Sensor].(ObjectInitialState)
	if !valid || !published {
		return nil, false
	}
	sense, argument, qualified := qualifiedObjectCapture(object, authority)
	if !qualified {
		return nil, false
	}
	if argument.Revision != int32(event.Occurrence) || argument.Filter == nil || *argument.Filter != site.Filter.key() {
		return nil, false
	}
	if event.captureGeneration != object.Generation {
		event.captureGeneration = object.Generation
		event.captureBaseline = false
		event.queuedCapture = nil
	}
	return &publicEventCaptureObservation{core: core, occurrence: event.Occurrence,
		generation: object.Generation, sense: sense, receivedAt: now}, true
}

func (event *patrolPublicEvent) applyCaptureObservation(observation *publicEventCaptureObservation) {
	if observation == nil || observation.core != event.owner || observation.core != event.captureOwner ||
		observation.occurrence != event.Occurrence || observation.generation != event.captureGeneration ||
		event.Phase != publicEventDeploy && event.Phase != publicEventDefend {
		return
	}
	team, bound := publicEventPlayerTeam(observation.core)
	if !bound {
		return
	}
	sense := observation.sense
	if sense.FractionCode != nil {
		event.NativeCapture = &publicEventCaptureProgress{FractionCode: *sense.FractionCode, OwnerTeam: sense.OwnerTeam,
			ResetRevision: sense.ResetRevision, ObservedAt: observation.receivedAt.UnixMilli()}
	}
	if sense.OwnerTeam != team {
		event.captureBaseline = true
	}
	if event.Phase == publicEventDefend && !sense.HoldReset && event.captureBaseline &&
		sense.OwnerTeam == team && observation.receivedAt.UnixMilli() < event.Deadline {
		// The receiver's native timer-zero path transfers ownership to its
		// capturing team. Its fraction can already be reset to zero by that
		// callback; fraction endpoint 15 cannot substitute for ownership.
		event.Phase, event.CompletedAt = publicEventSuccess, observation.receivedAt.UnixMilli()
		event.Percent = 100
		event.ProgressMillis = warsatDownloadDuration.Milliseconds()
		event.clearRingPresence()
		event.Pending = true
		return
	}
	if sense.FractionCode == nil {
		return
	}
	fraction, valid := decodeObjectCaptureFraction(*sense.FractionCode)
	if !valid {
		return
	}
	if event.Phase == publicEventDefend && !sense.HoldReset {
		event.Percent = int32(fraction.Estimate * 100)
		// Preserve the historical estimate across a native entity restart.
		// Current presentation comes from NativeCapture, never this maximum.
		event.ProgressMillis = max(event.ProgressMillis, int64(fraction.Estimate*float64(warsatDownloadDuration.Milliseconds())))
	}
	event.Pending = true
}

func (event *patrolPublicEvent) captureWave(tiers int) int {
	if tiers <= 0 {
		return -1
	}
	if event.NativeCapture == nil {
		return 0
	}
	fraction, valid := decodeObjectCaptureFraction(event.NativeCapture.FractionCode)
	if !valid {
		return 0
	}
	// The midpoint estimate can cross a wave threshold while the actual
	// capture remains below it. Require the observed bin's lower bound.
	return min(tiers-1, int(fraction.LowerBound*float64(tiers)))
}

// A frozen write retains its original output. Keep the first nonlocal baseline
// and latest subsequent observation so a baseline and terminal arriving during
// that write remain ordered. Once a qualified terminal is queued, retain its
// original receipt time rather than renewing it on later duplicate ownership.
func (event *patrolPublicEvent) queueCaptureObservations(core *selectedAccountCore, site publicEventSite, records []StorySenseRecord, now time.Time) {
	for _, record := range records {
		observation, accepted := event.captureObservation(core, site, record, now)
		if !accepted {
			continue
		}
		queued := event.queuedCapture
		if len(queued) > 0 && queued[len(queued)-1].terminal {
			continue
		}
		team, bound := publicEventPlayerTeam(core)
		if bound && !event.captureBaseline && len(queued) > 0 && queued[0].sense.OwnerTeam == team && observation.sense.OwnerTeam != team {
			// An initial local-owner report cannot prove a transition. Replace
			// it with the first later nonlocal baseline instead of losing that
			// baseline when a subsequent local-owner report arrives.
			event.queuedCapture = []*publicEventCaptureObservation{observation}
			continue
		}
		baseline := event.captureBaseline || len(queued) > 0 && queued[0].sense.OwnerTeam != team
		observation.terminal = bound && baseline && !observation.sense.HoldReset && observation.sense.OwnerTeam == team
		if len(queued) < 2 {
			event.queuedCapture = append(queued, observation)
		} else {
			event.queuedCapture[1] = observation
		}
	}
}

func (event *patrolPublicEvent) applyQueuedCapture(core *selectedAccountCore) {
	queued := event.queuedCapture
	event.queuedCapture = nil
	for _, observation := range queued {
		if observation.core == core {
			event.applyCaptureObservation(observation)
		}
	}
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
		if observation, accepted := event.captureObservation(core, site, record, now); accepted {
			event.applyCaptureObservation(observation)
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
		if sense, accepted := event.monitorObservation(core, site, record); accepted {
			// Apply scheduling and liveness before accepting changed occupancy.
			event.advance(now)
			event.applyMonitorPresence(sense, now)
		}
	}
}

// Traffic time owns scheduling and the defense deadline. Native capture
// feedback owns fractional progress and completion, including after a gap or
// a failed publication. A liveness gap only retires transient ring presence.
func (event *patrolPublicEvent) advance(now time.Time) bool {
	beforePhase, beforePercent := event.Phase, event.Percent
	delta := now.Sub(event.lastTick)
	if !event.lastTick.IsZero() && delta > publicEventMaximumTickGap {
		event.clearRingPresence()
	}
	if (event.Phase == publicEventDeploy || event.Phase == publicEventDefend) && now.UnixMilli() >= event.Deadline {
		event.Phase, event.CompletedAt = publicEventFailure, event.Deadline
		event.clearRingPresence()
		event.Pending = true
	}
	event.lastTick = now
	if event.Phase != beforePhase || event.Percent != beforePercent {
		event.Pending = true
	}
	return event.Pending
}

func (a *activityInstance) publishPublicEvent(ctx context.Context, source *Session, request SelectedAccountRequest, core *selectedAccountCore, index int32, event *patrolPublicEvent, site publicEventSite, now time.Time) error {
	// Caller holds a.mu; never re-acquire main.resourcePublishMu here (lock hierarchy
	// orders resourcePublishMu before activityInstance.mu). Validate the service lease
	// and lock source.mu directly.
	if source.closed.Load() {
		return fmt.Errorf("destination connection is closed")
	}
	source.mu.Lock()
	owned := source.resourceServiceOwned
	join := source.resourceJoin
	source.mu.Unlock()
	if owned {
		if join == nil {
			return fmt.Errorf("destination lost its admitted owner")
		}
		if err := source.validateActivityServiceLease(*join); err != nil {
			return err
		}
	}
	source.mu.Lock()
	if c := source.selectedCore; c != nil && binary.BigEndian.Uint64(request.ServiceToken[:]) != c.Join.ServiceToken {
		source.mu.Unlock()
		return fmt.Errorf("destination request does not match admitted service")
	}
	unlock := source.mu.Unlock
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
	worldOwned := world.Owners[index].matches(source, core) && world.Scenes[index] != nil
	world.mu.Unlock()
	if !worldOwned {
		unlock()
		return nil
	}
	if core.publicEventOwnerDisconnected() {
		event.clearRingPresence()
		event.queuedMonitor = nil
		event.clearCaptureObservations()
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

// A presentation mask can be unavailable for a connected admission. Only an
// explicit connected-mask removal establishes disconnection here; the caller's
// existing Current/scene-owner checks independently authorize event input.
func (core *selectedAccountCore) publicEventOwnerDisconnected() bool {
	connected := core.Membership.Counters[0]
	if connected == nil {
		return false
	}
	// Active-group lookup deliberately omits fully removed slots. Inspect the
	// retained admission identity so clearing both masks still retires presence.
	owner := -1
	for slot, group := range core.Membership.Slots {
		identity, err := ParseSelectedAccountJoinIdentity(group.Identity)
		if err != nil {
			continue
		}
		identity.ConnectionIdentity = core.Join.Identity.ConnectionIdentity
		if identity != core.Join.Identity {
			continue
		}
		if owner >= 0 {
			return false
		}
		owner = slot
	}
	return owner >= 0 && *connected&(1<<owner) == 0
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
		objective.ProgressSource = resourcePointer(SensorReference{site.Spawner.key().Key, 4, int16(site.Spawner.Index)})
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
		{Capture: &ObjectCaptureArgument{Revision: int32(event.Occurrence), ResetRevision: int32(event.Occurrence * 2), HoldReset: !defend, Filter: &filterKey}},
	}}
	if defend {
		spawner.Arguments[1].Capture.ResetRevision++
	}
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
