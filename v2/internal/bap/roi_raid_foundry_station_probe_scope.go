package bap

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const ROIRaidNativeChargeHeldCallback uint16 = 717

// The held SIVA child supplies this attachment. Its companion 4d0ea064
// also appears on the cannon release child.
const roiRaidFoundryHeldChargeEffect uint32 = 0x244e6500
const roiRaidFoundryStationWindowMillis = 1200

// The station query window starts at receipt time. Native 107 authorizes
// deposit attribution, and the held-associated 717 schedules an observation.
type roiRaidFoundryStationUse struct {
	ID, Player, Admission, Participant, NativeSource string
	SourceAdmission, SourceJoin                      string
	Epoch, Life                                      float64
	At, Deadline                                     int64
	HeldStage                                        string
	Serial                                           uint32
}

type roiRaidFoundryStationProbe struct {
	Use             roiRaidFoundryStationUse
	Binding         roiRaidPlayerProbeBinding
	Guard           roiRaidFoundryStationGuard
	Challenge       int32
	OriginalFilters [3]ObjectFilterState
	OriginalMonitor [3]roiRaidObjectMonitorState
	Filter          ObjectFilterState
	ColdPlayerState map[StorySensorKey]missionSensorState
	Armed           bool
	Floor, Sequence [3]uint32
	Received        uint8
	Inside          [3]bool
	Station         int
	SampledAt       int64
	Reason          string
	Restoring       bool
	RestoreID       string
	RestoreCommands []storySensorCommand
	RestoreRevision int
	Settled         bool
	NextAt          time.Time
}

type roiRaidFoundryStationSampler struct {
	Challenge int32
	Source    *activityInstance
	Current   *roiRaidFoundryStationProbe
}

// All three global F33 filters and map21 F27 monitors must belong to one actual
// simulator. A recipient of those bytes is not necessarily that simulator.
type roiRaidFoundryStationGuard struct {
	Binding     roiRaidPlayerProbeBinding
	Effect      *roiRaidAksisEffectProbe
	Group       *missionGroup
	Definitions [6]SensorInitialDefinition
	SourceOnly  bool
	Before      [6]missionSensorState
	After       [6]missionSensorState
}

func (guard roiRaidFoundryStationGuard) storyPublicationGroup() *missionGroup { return guard.Group }

// The group captured with the probe must still own the source when validated.
func (guard roiRaidFoundryStationGuard) lockSource(source *Session) func() {
	if guard.Group != nil {
		guard.Group.mu.Lock()
	}
	source.mu.Lock()
	return func() {
		source.mu.Unlock()
		if guard.Group != nil {
			guard.Group.mu.Unlock()
		}
	}
}

func (guard roiRaidFoundryStationGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	if guard.Group != nil {
		guard.Group.mu.Lock()
		defer guard.Group.mu.Unlock()
	}
	return guard.validateStoryPublicationGroupLocked(source, core)
}

func (guard roiRaidFoundryStationGuard) validateStoryPublicationGroupLocked(source *Session, core *selectedAccountCore) error {
	if guard.SourceOnly {
		binding := guard.Binding
		if source == nil || core == nil || core != binding.sourceCore || source.closed.Load() ||
			!source.selectedCoreOwned || source.selectedCore != core || source.serviceToken != binding.SourceToken ||
			source.resourceJoinGeneration != binding.SourceJoin || core.combatAdmissionIdentity != binding.SourceAdmission ||
			core.Load.Epoch != binding.SourceEpoch || source.restorationWire().sensorEpoch != binding.SourceEpoch ||
			core.Selection != roiRaidNormalSelection || core.Catalog != roiRaidCatalog ||
			core.Role != SelectedAccountPrimaryStream || source.towerBubble.current == nil ||
			source.towerBubble.current.Index != 21<<3 || len(source.towerBubble.pendingScene) != 0 {
			return errStoryPublicationScope
		}
	} else if err := guard.Binding.publicationGuard().validateStoryPublication(source, core); err != nil {
		return err
	}
	if !guard.SourceOnly && guard.Effect != nil {
		if err := guard.Effect.publicationGuard().validateStoryPublication(source, core); err != nil {
			return err
		}
	}
	if core.MissionGroup != guard.Group {
		return errStoryPublicationScope
	}
	var ownership missionGroupSensorOwnership
	if group := guard.Group; group != nil && len(group.participants) >= 2 {
		ownership.shared = true
		if room := group.rooms[core.MissionRoomKey]; room != nil {
			ownership.roomFound, ownership.isHost = true, room.host == source
			if room.sensorOwnership != nil {
				ownership.hasOwners, ownership.owners = true, *room.sensorOwnership
			}
		}
	}
	for _, definition := range guard.Definitions {
		if !source.ownsMissionGroupSensorFeedbackSnapshot(core, ownership, 21<<3, definition) {
			return errStoryPublicationScope
		}
	}
	for _, authority := range core.MissionAuthority {
		if holder, ok := authority.(HolderSensorState); ok && holder.Filter.Registry == roiRaidFoundryRegistry &&
			holder.Filter.Family == 33 && holder.Filter.Index >= 92 && holder.Filter.Index <= 94 {
			return fmt.Errorf("foundry station query filter has a gameplay holder")
		}
	}
	for index, definition := range guard.Definitions {
		if guard.Before[index] == nil && guard.After[index] == nil {
			continue
		}
		key, err := definition.sensorKey()
		if err != nil || !reflect.DeepEqual(core.MissionAuthority[key], guard.Before[index]) &&
			!reflect.DeepEqual(core.MissionAuthority[key], guard.After[index]) {
			return errStoryPublicationScope
		}
	}
	return nil
}

func roiRaidFoundryStationDefinitions() ([6]SensorInitialDefinition, error) {
	var definitions [6]SensorInitialDefinition
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		return definitions, err
	}
	for station := range 3 {
		for field, key := range []StorySensorKey{{roiRaidFoundryRegistry, 33, 92 + station}, {roiRaidFoundryRegistry, 27, 89 + station}} {
			matches := 0
			for _, candidate := range scene.Sensors {
				if current, err := candidate.sensorKey(); err == nil && current == key {
					definitions[station*2+field], matches = candidate, matches+1
				}
			}
			if matches != 1 {
				return definitions, fmt.Errorf("foundry station query lacks a unique native controller")
			}
		}
	}
	return definitions, nil
}

func (activity *activityInstance) roiRaidFoundryStationSampler(create bool) *roiRaidFoundryStationSampler {
	participants := activity.missionParticipants()
	var sampler *roiRaidFoundryStationSampler
	for _, member := range participants {
		if current := getActivityExtension[roiRaidFoundryStationSampler](&member.extensions); current != nil {
			sampler = current
			break
		}
	}
	if sampler == nil && create {
		sampler = &roiRaidFoundryStationSampler{Challenge: 0x40000000}
	}
	if sampler != nil {
		for _, member := range participants {
			setActivityExtension(&member.extensions, sampler)
		}
	}
	return sampler
}

func roiRaidFoundryStationPending(state map[string]any) []roiRaidFoundryStationUse {
	foundry, _ := state["foundry"].(map[string]any)
	if state["phase"] != "foundry" || state["started"] != true || state["interrupted"] == true ||
		state["completed"] == true || foundry["stage"] != "voltage" {
		return nil
	}
	return roiRaidFoundryReadPending(state, foundry["nativeStationUses"], "")
}

func roiRaidFoundryHeldStage(state map[string]any) string {
	foundry, _ := state["foundry"].(map[string]any)
	stage, _ := foundry["stage"].(string)
	if state["phase"] != "foundry" || state["started"] != true || state["interrupted"] == true ||
		state["completed"] == true || stage != "voltage" && stage != "charges" {
		return ""
	}
	return stage
}

func roiRaidFoundryQueryPending(state map[string]any) []roiRaidFoundryStationUse {
	pending := roiRaidFoundryStationPending(state)
	if stage := roiRaidFoundryHeldStage(state); stage != "" {
		foundry := state["foundry"].(map[string]any)
		pending = append(pending, roiRaidFoundryReadPending(state, foundry["nativeSivaReceipts"], stage)...)
	}
	return pending
}

func roiRaidFoundryReadPending(state map[string]any, input any, heldStage string) []roiRaidFoundryStationUse {
	epoch, valid := state["sceneEpoch"].(float64)
	if !valid || epoch <= 0 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) {
		return nil
	}
	uses, _ := input.(map[string]any)
	var pending []roiRaidFoundryStationUse
	for key, raw := range uses {
		value, _ := raw.(map[string]any)
		use := roiRaidFoundryStationUse{}
		use.ID, _ = value["use"].(string)
		use.Player, _ = value["player"].(string)
		use.Admission, _ = value["admission"].(string)
		use.Participant, _ = value["participant"].(string)
		use.NativeSource, _ = value["nativeSource"].(string)
		use.SourceAdmission, _ = value["sourceAdmission"].(string)
		use.SourceJoin, _ = value["sourceJoin"].(string)
		use.Epoch, _ = value["epoch"].(float64)
		use.Life, _ = value["life"].(float64)
		at, atOK := value["atUnixMilli"].(float64)
		deadline, deadlineOK := value["deadline"].(float64)
		if value["status"] != "pending" || key != "id:"+use.ID || len(use.ID) != 90 || use.Epoch != epoch ||
			len(use.Player) != 16 || use.Life < 1 || use.Admission == "" || use.Participant == "" || use.NativeSource == "" ||
			len(use.SourceAdmission) != 64 || len(use.SourceJoin) != 16 || !atOK || !deadlineOK ||
			at <= 0 || at > 1<<53-1 || at != float64(int64(at)) || deadline != at+roiRaidFoundryStationWindowMillis {
			continue
		}
		if heldStage != "" {
			serial, valid := value["serial"].(float64)
			if value["stage"] != heldStage || !valid || serial < 0 || serial > 0xffffffff || serial != float64(uint32(serial)) ||
				use.ID != fmt.Sprintf("%s/%s/%08x", use.SourceAdmission, use.SourceJoin, uint32(serial)) {
				continue
			}
			use.HeldStage, use.Serial = heldStage, uint32(serial)
		}
		use.At, use.Deadline = int64(at), int64(deadline)
		pending = append(pending, use)
	}
	slices.SortFunc(pending, func(a, b roiRaidFoundryStationUse) int {
		if a.At < b.At {
			return -1
		}
		if a.At > b.At {
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return pending
}

// The installed held-pattern callback emits a header and player. The
// authenticated emitter selects an exact living target for a later query.
func (activity *activityInstance) roiRaidFoundrySivaReceiptInput(ctx context.Context, source *Session, incident StoryIncident, state map[string]any, phase roiRaidPhaseContract) error {
	stage := roiRaidFoundryHeldStage(state)
	if phase.Name != "foundry" || stage == "" {
		return nil
	}
	report, err := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeChargeHeldCallback)
	if err != nil || !report.ownedBy(report.Player.CharacterKey) {
		return nil
	}
	player, life, ready := activity.roiRaidPlayerForCharacter(source, report.Player.CharacterKey, state)
	if !ready {
		return nil
	}
	players, _ := state["players"].(map[string]any)
	person, _ := players["id:"+player].(map[string]any)
	source.mu.Lock()
	core := source.selectedCore
	if core == nil || core.combatAdmissionIdentity == ([32]byte{}) || source.resourceJoinGeneration == 0 {
		source.mu.Unlock()
		return nil
	}
	admission, join := fmt.Sprintf("%x", core.combatAdmissionIdentity), fmt.Sprintf("%016x", source.resourceJoinGeneration)
	source.mu.Unlock()
	use := fmt.Sprintf("%s/%s/%08x", admission, join, report.Header.Serial)
	return activity.game.Dispatch(ctx, game.Event{ID: "roi/foundry/siva-report/" + use, Type: "roi.foundry.siva.reported",
		Data: map[string]any{"epoch": state["sceneEpoch"], "source": "f-sh/" + admission + "/" + join,
			"generation": state["sceneEpoch"], "sequence": uint64(report.Header.Serial) + 1, "serial": report.Header.Serial,
			"atUnixMilli": time.Now().UnixMilli(), "use": use, "player": player, "playerLife": life, "admission": person["admission"],
			"participant": person["participant"], "nativeSource": person["nativeSource"], "sourceAdmission": admission,
			"sourceJoin": join, "stage": stage, "nativeHeldCallback": true}})
}

func (activity *activityInstance) roiRaidFoundryStationTarget(source *Session, use roiRaidFoundryStationUse, state map[string]any) bool {
	if source == nil {
		return false
	}
	character, err := strconv.ParseUint(use.Player, 16, 64)
	if err != nil || character == 0 {
		return false
	}
	player, life, ready := activity.roiRaidPlayerForCharacter(source, character, state)
	players, _ := state["players"].(map[string]any)
	person, _ := players["id:"+use.Player].(map[string]any)
	return ready && player == use.Player && life == use.Life && person["admission"] == use.Admission &&
		person["participant"] == use.Participant && person["nativeSource"] == use.NativeSource
}

func roiRaidFoundryStationKey(key StorySensorKey) bool {
	return key.Key == roiRaidFoundryRegistry && (key.Variant == 33 && key.Index >= 92 && key.Index <= 94 ||
		key.Variant == 27 && key.Index >= 89 && key.Index <= 91)
}

func roiRaidFoundryStationCommands(probe *roiRaidFoundryStationProbe, players []storySensorCommand) []storySensorCommand {
	commands := slices.Clone(players)
	for station, name := range roiRaidFoundryStations {
		filter := probe.Filter
		monitor := roiRaidObjectMonitorState{Filter: SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}, Identifier: probe.Challenge}
		commands = append(commands,
			primarySensorCommand(roiRaidFoundryRegistry, "of_station_"+name, 33, filter),
			primarySensorCommand(roiRaidFoundryRegistry, "om_station_"+name, 27, monitor))
	}
	for index := range commands {
		commands[index].PublicationGuard = probe.Guard
	}
	return commands
}

func (activity *activityInstance) roiRaidFoundryStationLeaseCurrent(source *Session, probe *roiRaidFoundryStationProbe) bool {
	if source == nil {
		return false
	}
	unlock := probe.Guard.lockSource(source)
	defer unlock()
	core := source.selectedCore
	guard := probe.Guard
	guard.SourceOnly = true
	if guard.validateStoryPublicationGroupLocked(source, core) != nil {
		return false
	}
	for station := range 3 {
		filter := activity.publishedStrikeCaptureAuthority(source, core, StorySensorKey{roiRaidFoundryRegistry, 33, 92 + station})
		monitor := activity.publishedStrikeCaptureAuthority(source, core, StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station})
		if !reflect.DeepEqual(filter, probe.Filter) || monitor != (roiRaidObjectMonitorState{
			Filter: SensorReference{roiRaidFoundryRegistry, 33, int16(92 + station)}, Identifier: probe.Challenge}) {
			return false
		}
	}
	return true
}
