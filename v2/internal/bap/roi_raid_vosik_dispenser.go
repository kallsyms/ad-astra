package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const roiRaidVosikDispenserScene = 24 << 3
const roiRaidVosikDispenserPreparation = 30 * time.Second

type roiRaidVosikDispenserPlan struct {
	Epoch    int64 `json:"epoch"`
	Batch    int64 `json:"batch"`
	Layout   *int  `json:"layout"`
	Deadline int64 `json:"deadline"`
}

func roiRaidVosikDispenserDeliveryID(epoch, round, batch int64) string {
	return fmt.Sprintf("encounter.activate/vosik-charges/roi/vosik/batch/%d/%d/%d/0", epoch, round, batch)
}

// Retail rotates all three dispenser placements so a fireteam must split
// across the arena. The explicit one-player compatibility path cannot carry
// more than one charge at a time, so keep location zero active: that layout
// includes the supported center-lane charge used for the real pickup, throw,
// shield and monitor cadence. Fireteams retain the retail rotation.
func roiRaidVosikDispenserLayout(state map[string]any, batch int64) int {
	if roiRaidVosikSoloRoster(state) {
		return 0
	}
	return int(batch % 3)
}

// The restored normal Nest creates the first three drops only after the
// original opening, published guards and its actual map simulator are ready.
// Layout rotation is server policy. The device still owns each real drop.
func (activity *activityInstance) roiRaidVosikDispenserPostDelivery(ctx context.Context) error {
	if activity.projectingCommands || activity.game == nil {
		return nil
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	vosik, _ := state["vosik"].(map[string]any)
	if state["phase"] != "nest-boss" || state["started"] != true || state["interrupted"] == true ||
		state["completed"] == true || state["phaseCleared"] == true || vosik["stage"] != "charges" ||
		vosik["nativeFightStarted"] != true || vosik["chargePlan"] != nil {
		return nil
	}
	epoch, epochOK := roiRaidAksisScheduleInteger(state["sceneEpoch"], 1, 0x7fffffff)
	round, roundOK := roiRaidAksisScheduleInteger(vosik["round"], 0, 0x7fffffff)
	batch, batchOK := roiRaidAksisScheduleInteger(vosik["batch"], 0, 0x7ffffffe)
	if !epochOK || !roundOK || !batchOK {
		return nil
	}
	for _, command := range snapshot.Pending {
		if command.Type == "encounter.activate" && (command.Objective == "vosik-opening" || command.Objective == "vosik-rearm") {
			return nil
		}
	}
	scene, err := destinationPackageScene(roiRaidCatalog, roiRaidVosikDispenserScene)
	if err != nil {
		return err
	}
	var definitions []SensorInitialDefinition
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err == nil && isROIRaidVosikDispenser(key) && !definition.Global {
			definitions = append(definitions, definition)
		}
	}
	if len(definitions) != 9 {
		return fmt.Errorf("normal Vosik lacks nine local dispenser controllers")
	}
	group := activity.missionGroup()
	simulators, living := 0, false
	for _, member := range activity.missionProjectionParticipants() {
		if _, _, current := member.roiRaidCurrentPlayer(member.sockets[0], state); current {
			living = true
		}
		guard, current := member.roiRaidDispenserSource(group, definitions, roiRaidVosikDispenserScene)
		if !current {
			continue
		}
		guard.source.mu.Lock()
		boss, known := member.publishedStrikeCaptureAuthority(guard.source, guard.core,
			StorySensorKey{roiRaidVosikRegistry, 2, 10}).(ActorSensorState)
		ready := guard.source.selectedCore == guard.core && known && boss.Enabled && boss.Generation != nil && *boss.Generation != 0 &&
			member.roiRaidVosikSelectiveShieldPublished(guard.source, guard.core)
		if ready && batch >= 3 {
			// A reused configuration must have actually settled below its
			// source activation range in this simulator's current admission.
			ready = member.roiRaidVosikDispenserSettled(guard.source, guard.core,
				roiRaidVosikDispenserLayout(state, batch), 0)
		}
		guard.source.mu.Unlock()
		if ready {
			simulators++
		}
	}
	if simulators != 1 || !living {
		return nil
	}
	now := time.Now()
	layout := roiRaidVosikDispenserLayout(state, batch)
	event := game.Event{ID: fmt.Sprintf("roi/vosik/batch/%d/%d/%d", epoch, round, batch+1),
		Type: "roi.vosik.charges", Data: map[string]any{
			"epoch": epoch, "round": round, "source": "vosik-dispenser", "generation": epoch, "sequence": batch + 1,
			"atUnixMilli": now.UnixMilli(), "nativePlan": true,
			"batch": batch + 1, "layout": layout, "deadline": now.Add(roiRaidVosikDispenserPreparation).UnixMilli(),
		}}
	if err := activity.game.Dispatch(ctx, event); err != nil {
		return err
	}
	return activity.drain(ctx)
}

func isROIRaidVosikDispenserCommand(command game.Command) bool {
	return command.Type == "encounter.activate" && command.Objective == "vosik-charges" && command.DeadlineUnixMilli > 0
}

func roiRaidVosikDispenserCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if !isROIRaidVosikDispenserCommand(command) {
		return nil, false, nil
	}
	vosik, _ := state["vosik"].(map[string]any)
	epoch, _ := state["sceneEpoch"].(float64)
	batch, _ := vosik["batch"].(float64)
	var plan roiRaidVosikDispenserPlan
	encoded, err := json.Marshal(vosik["chargePlan"])
	if err == nil {
		err = json.Unmarshal(encoded, &plan)
	}
	if err != nil || state["started"] != true || state["interrupted"] == true || state["completed"] == true ||
		state["phaseCleared"] == true || state["phase"] != "nest-boss" || vosik["stage"] != "charges" ||
		plan.Epoch <= 0 || float64(plan.Epoch) != epoch || plan.Batch <= 0 || float64(plan.Batch) != batch ||
		plan.Layout == nil || *plan.Layout != roiRaidVosikDispenserLayout(state, plan.Batch-1) || plan.Deadline != command.DeadlineUnixMilli ||
		plan.Deadline <= time.Now().UnixMilli() {
		return nil, true, nil // A superseded unprojected batch has no device authority.
	}

	// One drop location per lane is normal policy. Rotating the exact installed
	// placements is reconstruction. The native template creates the charge on
	// entry into device_position >= 1 and clears that range latch below it.
	// See roi-raid-vosik-dispenser-activation.json. Nonselected devices only
	// receive the inactive target. Settled motion, allocation, owner and impact
	// each require their own observations.
	commands := make([]storySensorCommand, 0, 9)
	for _, lane := range []string{"right", "center", "left"} {
		for location := range 3 {
			commands = append(commands, deviceControllerMotion(roiRaidVosikRegistry,
				fmt.Sprintf("d_nest_grenade_%s[%d]", lane, location), location == *plan.Layout))
		}
	}
	return commands, true, nil
}

type roiRaidDispenserGuard struct {
	activity    *activityInstance
	source      *Session
	core        *selectedAccountCore
	group       *missionGroup
	join        uint64
	admission   [32]byte
	token       [8]byte
	current     bubbleReference
	occurrence  uint64
	epoch       byte
	definitions []SensorInitialDefinition
}

func (guard roiRaidDispenserGuard) storyPublicationGroup() *missionGroup { return guard.group }

func (guard roiRaidDispenserGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	if guard.group != nil {
		guard.group.mu.Lock()
		defer guard.group.mu.Unlock()
	}
	return guard.validateStoryPublicationGroupLocked(source, core)
}

func (guard roiRaidDispenserGuard) validateStoryPublicationGroupLocked(source *Session, core *selectedAccountCore) error {
	if source == nil || source != guard.source || source.closed.Load() || core == nil || core != guard.core ||
		source.activity != guard.activity || source.restorationSocket != 1 ||
		!source.selectedCoreOwned || source.selectedCore != core || core.PeerWithdrawn ||
		core.Role != SelectedAccountPrimaryStream || core.Selection != roiRaidNormalSelection || core.Catalog != roiRaidCatalog ||
		!core.Published || !core.ClientSceneInitialized || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		core.MissionGroup != guard.group || source.resourceJoinGeneration != guard.join || guard.join == 0 ||
		core.combatAdmissionIdentity != guard.admission || guard.admission == ([32]byte{}) || source.serviceToken != guard.token ||
		core.Join.ServiceToken == 0 || core.Join.ServiceToken != binary.BigEndian.Uint64(guard.token[:]) ||
		core.PhaseScenes.occurrence != guard.occurrence || core.Load.Epoch != guard.epoch {
		return errStoryPublicationScope
	}
	wire := source.restorationWire()
	if !wire.active || wire.current == nil || wire.current.Index != guard.current.Index || wire.current.Ordinal < 0 || *wire.current != guard.current ||
		wire.sensorEpoch != guard.epoch || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return errStoryPublicationScope
	}
	var ownership missionGroupSensorOwnership
	if group := guard.group; group != nil {
		if !group.admitted[guard.activity] {
			return errStoryPublicationScope
		}
		if len(group.participants) >= 2 {
			room := group.rooms[core.MissionRoomKey]
			if room == nil || room.sensorOwnership == nil {
				return errStoryPublicationScope
			}
			ownership = missionGroupSensorOwnership{shared: true, roomFound: true, hasOwners: true, owners: *room.sensorOwnership}
		}
	}
	for _, definition := range guard.definitions {
		if !source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, guard.current.Index, definition) {
			return errStoryPublicationScope
		}
	}
	return nil
}

// The shared outbox visits each account facade. Keep the publisher's identity
// alongside its original receipt so an ownership transfer never starts a new
// publication of the same plan. The outcome and authority remain on that one
// publisher. Sharing the ledger lets it survive that facade leaving the party.
type roiRaidDispenserPublications struct {
	group      *missionGroup
	publishers map[string]*activityInstance
}

func roiRaidDispenserLedger(group *missionGroup, participants []*activityInstance) *roiRaidDispenserPublications {
	var ledger *roiRaidDispenserPublications
	for _, member := range participants {
		if existing := getActivityExtension[roiRaidDispenserPublications](&member.extensions); existing != nil && existing.group == group {
			ledger = existing
			break
		}
	}
	if ledger == nil {
		ledger = &roiRaidDispenserPublications{group: group, publishers: make(map[string]*activityInstance)}
	}
	for _, member := range participants {
		setActivityExtension(&member.extensions, ledger)
	}
	return ledger
}

func (activity *activityInstance) projectROIRaidVosikDispenser(ctx context.Context, command game.Command, state map[string]any) (bool, error) {
	if !isROIRaidVosikDispenserCommand(command) {
		return false, nil
	}
	id := command.Type + "/" + command.Objective + "/" + command.ID
	group := activity.missionGroup()
	participants := activity.missionProjectionParticipants()
	ledger := roiRaidDispenserLedger(group, participants)
	if publisher := ledger.publishers[id]; publisher != nil {
		if publisher.storyPending[id] == nil {
			return true, nil
		}
		// Retry only the original prepared bytes under their native scope. An
		// elapsed preparation deadline cannot revoke a possibly written target.
		err := publisher.projectStoryCommands(ctx, id, nil)
		if errors.Is(err, errStoryPublicationScope) {
			publisher.retireMissionPublication(id, isROIRaidVosikDispenser)
			return true, nil
		}
		return true, err
	}
	commands, _, err := roiRaidVosikDispenserCommands(command, state)
	if err != nil || len(commands) == 0 {
		return true, err
	}
	scene, err := destinationPackageScene(roiRaidCatalog, roiRaidVosikDispenserScene)
	if err != nil {
		return true, err
	}
	definitions := make([]SensorInitialDefinition, 0, len(commands))
	for row, sensor := range commands {
		definition, err := scene.sensorNamed("9d51e118", sensor.Name, 22)
		if err != nil {
			return true, err
		}
		if definition.Global || definition.Index != 37+row {
			return true, fmt.Errorf("vosik dispenser %s resolved to a different controller", sensor.Name)
		}
		definitions = append(definitions, definition)
	}
	var publisher *activityInstance
	var guard roiRaidDispenserGuard
	for _, member := range participants {
		candidate, current := member.roiRaidDispenserSource(group, definitions, roiRaidVosikDispenserScene)
		if !current {
			continue
		}
		if publisher != nil {
			return true, errStoryStreamPending
		}
		publisher, guard = member, candidate
	}
	if publisher == nil {
		return true, errStoryStreamPending
	}
	// All nine rows share one Role 1 publication receipt and simulator guard.
	commands[0].PublicationGuard = guard
	err = publisher.projectStoryCommands(ctx, id, commands)
	if publisher.storyApplied[id] || publisher.storyPending[id] != nil {
		ledger.publishers[id] = publisher
	}
	if errors.Is(err, errStoryPublicationScope) {
		if publisher.storyPending[id] != nil {
			publisher.retireMissionPublication(id, isROIRaidVosikDispenser)
			return true, nil
		}
		return true, errStoryStreamPending
	}
	return true, err
}

func (activity *activityInstance) roiRaidDispenserSource(group *missionGroup, definitions []SensorInitialDefinition, sceneIndex int32) (roiRaidDispenserGuard, bool) {
	source := activity.sockets[0]
	if source == nil {
		return roiRaidDispenserGuard{}, false
	}
	if group != nil {
		group.mu.Lock()
		defer group.mu.Unlock()
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	core, wire := source.selectedCore, source.restorationWire()
	if core == nil || wire.current == nil || wire.current.Index != sceneIndex {
		return roiRaidDispenserGuard{}, false
	}
	guard := roiRaidDispenserGuard{activity: activity, source: source, core: core, group: group,
		join: source.resourceJoinGeneration, admission: core.combatAdmissionIdentity, token: source.serviceToken,
		current: *wire.current, occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch,
		definitions: definitions}
	return guard, guard.validateStoryPublicationGroupLocked(source, core) == nil
}

func isROIRaidVosikDispenser(key StorySensorKey) bool {
	return key.Key == roiRaidVosikRegistry && key.Variant == 22 && key.Index >= 37 && key.Index <= 45
}
