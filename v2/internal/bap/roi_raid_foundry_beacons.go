package bap

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Each installed pool has ten placements of template8179eea1.
// The source event's device_position<=0 branch reaches contact action3 through
// triggers1/2/3. Its >=1 branch takes sustained action1 instead. The contact's
// personal recipient/report remains an independent input
// boundary. Publishing a beacon never grants voltage or consumes the beacon.
var roiRaidFoundryBeaconPools = [...]string{
	"station_zero_beacon", "station_one_beacon", "station_two_beacon", "station_three_beacon",
}

const (
	roiRaidFoundryFirstBeacon        = 3
	roiRaidFoundryLastBeacon         = 42
	roiRaidFoundryOpeningBeaconCount = 9
	roiRaidFoundryBeaconRearmPrefix  = "foundry-beacon-next-"
)

func roiRaidFoundryBeaconIndex(pool, member int) int {
	// The two final station_two controller indices reverse the names.
	if pool == 2 && member >= 8 {
		member = 17 - member
	}
	return roiRaidFoundryFirstBeacon + pool*10 + member
}

func roiRaidFoundryBeaconName(index int) string {
	offset := index - roiRaidFoundryFirstBeacon
	pool, member := offset/10, offset%10
	if pool == 2 && member >= 8 {
		member = 17 - member
	}
	return fmt.Sprintf("%s[%d]", roiRaidFoundryBeaconPools[pool], member)
}

func roiRaidFoundryBeaconNumber(raw any, low, high int64) (int64, bool) {
	value, ok := raw.(float64)
	if !ok || value < float64(low) || value > float64(high) || value != math.Trunc(value) {
		return 0, false
	}
	return int64(value), true
}

func roiRaidFoundryBeaconState(active bool) (ObjectInitialState, error) {
	state := ObjectInitialState{Enabled: active}
	if !active {
		return state, nil
	}
	state.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
	return state.withDeviceChannelTargets([]DeviceChannelTarget{{
		Channel: objectDeviceMotionChannel, Target: 0, Immediate: true,
	}})
}

func roiRaidFoundryBeaconCommand(index int, active bool) (storySensorCommand, error) {
	authority, err := roiRaidFoundryBeaconState(active)
	if err != nil {
		return storySensorCommand{}, err
	}
	return storySensorCommand{Role: 1, Registry: roiRaidFoundryRegistry,
		Name: roiRaidFoundryBeaconName(index), Family: 4, State: authority, Restart: true}, nil
}

func roiRaidFoundryBeaconCommands(active bool, state map[string]any) ([]storySensorCommand, error) {
	selected := make(map[int]bool)
	if active {
		foundry, _ := state["foundry"].(map[string]any)
		if _, present := foundry["beaconOfferEpoch"]; !present {
			// Reconstruct the opening of a retained pre-layout outbox.
			for pool := range roiRaidFoundryBeaconPools {
				selected[roiRaidFoundryBeaconIndex(pool, 0)] = true
			}
		} else {
			epoch, valid := roiRaidFoundryBeaconNumber(state["sceneEpoch"], 1, 0x7fffffff)
			opening, ok := foundry["beaconOpening"].([]any)
			if !valid || foundry["beaconOfferEpoch"] != float64(epoch) || !ok || len(opening) != roiRaidFoundryOpeningBeaconCount {
				return nil, fmt.Errorf("foundry opening lacks its seeded beacon offer")
			}
			for _, raw := range opening {
				index, valid := roiRaidFoundryBeaconNumber(raw, roiRaidFoundryFirstBeacon, roiRaidFoundryLastBeacon)
				if !valid || selected[int(index)] {
					return nil, fmt.Errorf("invalid duplicate or unplaced foundry beacon")
				}
				selected[int(index)] = true
			}
		}
	}
	commands := make([]storySensorCommand, 0, roiRaidFoundryLastBeacon-roiRaidFoundryFirstBeacon+1)
	for index := roiRaidFoundryFirstBeacon; index <= roiRaidFoundryLastBeacon; index++ {
		command, err := roiRaidFoundryBeaconCommand(index, selected[index])
		if err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	return commands, nil
}

func roiRaidFoundryBeaconRearmCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	pool, member, handled, err := roiRaidFoundryBeaconRearmTarget(command)
	if !handled || err != nil {
		return nil, handled, err
	}
	index := roiRaidFoundryBeaconIndex(pool, member)
	if state["phase"] != "foundry" || state["interrupted"] == true || state["completed"] == true {
		return nil, true, nil
	}
	foundry, _ := state["foundry"].(map[string]any)
	if command.DeadlineUnixMilli != 0 {
		return roiRaidFoundrySpatialBeaconRearm(command, state, foundry, index)
	}
	if _, spatial := foundry["beaconOfferEpoch"]; spatial {
		return nil, true, nil
	}
	// A retained legacy command has no spatial offer ledger. Reconstruct only
	// the original older plan until the next ordinary opening.
	var commands []storySensorCommand
	for other := range 10 {
		if other != member {
			retired, err := roiRaidFoundryBeaconCommand(roiRaidFoundryBeaconIndex(pool, other), false)
			if err != nil {
				return nil, true, err
			}
			commands = append(commands, retired)
		}
	}
	active, err := roiRaidFoundryBeaconCommand(index, true)
	if err != nil {
		return nil, true, err
	}
	return append(commands, active), true, nil
}

func roiRaidFoundryBeaconRearmTarget(command game.Command) (int, int, bool, error) {
	suffix, found := strings.CutPrefix(command.Objective, roiRaidFoundryBeaconRearmPrefix)
	if command.Type != "encounter.activate" || !found {
		return 0, 0, false, nil
	}
	fields := strings.Split(suffix, "-")
	if len(fields) != 2 {
		return 0, 0, true, fmt.Errorf("invalid foundry beacon successor")
	}
	pool, poolErr := strconv.Atoi(fields[0])
	member, memberErr := strconv.Atoi(fields[1])
	if poolErr != nil || memberErr != nil || pool < 0 || pool >= len(roiRaidFoundryBeaconPools) || member < 0 || member >= 10 ||
		fmt.Sprintf("%d-%d", pool, member) != suffix {
		return 0, 0, true, fmt.Errorf("invalid foundry beacon pool member")
	}
	return pool, member, true, nil
}

func roiRaidFoundrySpatialBeaconRearm(command game.Command, state, foundry map[string]any, index int) ([]storySensorCommand, bool, error) {
	epoch, valid := roiRaidFoundryBeaconNumber(state["sceneEpoch"], 1, 0x7fffffff)
	if !valid || foundry["beaconOfferEpoch"] != float64(epoch) {
		return nil, true, nil
	}
	switch foundry["stage"] {
	case "voltage", "charges", "damage":
		// The reducer produces offers during Voltage. A queued offer owns the
		// same native object lifetime through the following shield states.
	default:
		return nil, true, nil
	}
	offers, _ := foundry["beaconOffers"].(map[string]any)
	offer, _ := offers[strconv.Itoa(index)].(map[string]any)
	deadline, valid := roiRaidFoundryBeaconNumber(offer["deadline"], 1, (1<<53)-1)
	if !valid || command.DeadlineUnixMilli != deadline || offer["epoch"] != float64(epoch) {
		return nil, true, nil
	}
	origin, valid := roiRaidFoundryBeaconNumber(offer["origin"], roiRaidFoundryFirstBeacon, roiRaidFoundryLastBeacon)
	_, hasRevision := roiRaidFoundryBeaconNumber(offer["rev"], 2, (1<<53)-1)
	if !valid || !hasRevision {
		return nil, true, fmt.Errorf("foundry beacon offer lacks a retired origin")
	}
	reported, _ := foundry["nativeBeacons"].(map[string]any)
	witness, _ := reported[fmt.Sprintf("%08x:4:%d", roiRaidFoundryRegistry, origin)].(map[string]any)
	retiredSequence, hasRetirement := roiRaidFoundryBeaconNumber(witness["retiredSequence"], 1, 0x7fffffff)
	generation, hasGeneration := roiRaidFoundryBeaconNumber(witness["generation"], 1, 0x7fffffff)
	if witness["epoch"] != float64(epoch) || !hasRetirement || !hasGeneration {
		return nil, true, fmt.Errorf("foundry beacon offer lacks its current native retirement")
	}
	opened, err := roiRaidFoundryBeaconCommand(index, true)
	if err != nil {
		return nil, true, err
	}
	if int(origin) == index {
		if offer["originGeneration"] != float64(generation) || offer["originSequence"] != float64(retiredSequence) ||
			witness["hadBoundLive"] != true || witness["hasLiveEntity"] != false {
			return nil, true, fmt.Errorf("foundry beacon recharge lacks its exact retired native lifetime")
		}
		// One generation restart reuses the installed site. Emitting a
		// disable before the enable would advance the same allocation twice.
		return []storySensorCommand{opened}, true, nil
	}
	if offers[strconv.FormatInt(origin, 10)] != nil {
		return nil, true, fmt.Errorf("foundry beacon replacement origin still has an offer")
	}
	// Clear only the original that already retired on the simulator. Keeping
	// its old demand enabled could restore that offer on selected readmission.
	closed, err := roiRaidFoundryBeaconCommand(int(origin), false)
	if err != nil {
		return nil, true, err
	}
	return []storySensorCommand{closed, opened}, true, nil
}

type roiRaidFoundryBeaconRecoveryGuard struct {
	activity                  *activityInstance
	key                       StorySensorKey
	admission, join, receiver string
	loadEpoch                 byte
	generation                int32
	sequence                  uint32
}

func (guard roiRaidFoundryBeaconRecoveryGuard) cold(record StorySenseRecord) bool {
	return record.Sensor == guard.key && record.State == guard.generation && record.Sequence == guard.sequence &&
		record.LoadEpoch == guard.loadEpoch && !record.Enabled && len(record.Values) == 0
}

func (guard roiRaidFoundryBeaconRecoveryGuard) validateStoryPublication(session *Session, core *selectedAccountCore) error {
	wire := session.restorationWire()
	if session.closed.Load() || session.id != guard.receiver || session.activity != guard.activity || session.restorationSocket != 1 ||
		!session.selectedCoreOwned || core == nil || core.Selection != roiRaidNormalSelection ||
		core.Catalog != roiRaidCatalog || core.combatAdmissionIdentity == ([32]byte{}) ||
		fmt.Sprintf("%x", core.combatAdmissionIdentity) != guard.admission ||
		fmt.Sprintf("%016x", session.resourceJoinGeneration) != guard.join ||
		!missionInteractionPlayerReady(core, wire) || wire.current.Index != 21<<3 ||
		wire.sensorEpoch != guard.loadEpoch || core.Load.Epoch != guard.loadEpoch {
		return errStoryPublicationScope
	}
	record := core.Senses[guard.key]
	if guard.cold(record) {
		return nil
	}
	// An immediate native ACK can arrive between the socket write and
	// its writer receipt. Only this plan's already-prepared generation
	// may supersede its cold proof. A frozen retry carries the same bytes.
	prepared, _ := core.MissionAuthority[guard.key].(ObjectInitialState)
	if prepared.Enabled && prepared.Generation == guard.generation+1 && record.Sensor == guard.key &&
		record.State == prepared.Generation && record.Sequence != 0 && record.LoadEpoch == guard.loadEpoch {
		return nil
	}
	return errStoryPublicationScope
}

// The optional recovery has its own deadline on the same earned offer. Reuse
// the normal F4 writer, but never rebase this particular stale receiver proof.
func (activity *activityInstance) projectROIRaidFoundryBeaconRecovery(ctx context.Context, command game.Command, state map[string]any, id string) (bool, error) {
	pool, member, handled, err := roiRaidFoundryBeaconRearmTarget(command)
	if !handled || err != nil || command.DeadlineUnixMilli <= 0 {
		return handled && err != nil, err
	}
	index := roiRaidFoundryBeaconIndex(pool, member)
	key := StorySensorKey{roiRaidFoundryRegistry, 4, index}
	foundry, _ := state["foundry"].(map[string]any)
	offers, _ := foundry["beaconOffers"].(map[string]any)
	offer, _ := offers[strconv.Itoa(index)].(map[string]any)
	recovery, _ := offer["recovery"].(map[string]any)
	deadline, validDeadline := roiRaidFoundryBeaconNumber(recovery["deadline"], 1, (1<<53)-1)
	current := validDeadline && command.DeadlineUnixMilli == deadline
	if activity.storyApplied[id] || activity.retiredMissionPublications[id] {
		return true, nil
	}
	retire := func() {
		activity.retireMissionPublication(id, func(target StorySensorKey) bool { return target == key })
	}
	epoch, validEpoch := roiRaidFoundryBeaconNumber(state["sceneEpoch"], 1, 0x7fffffff)
	eligible := current && validEpoch && state["phase"] == "foundry" && state["interrupted"] != true &&
		state["completed"] != true && foundry["stage"] == "voltage" &&
		foundry["beaconOfferEpoch"] == float64(epoch) && offer["epoch"] == float64(epoch)
	if plan := activity.storyPending[id]; plan != nil {
		owner := plan.owners[1]
		if owner == nil || len(owner.guards) != 1 {
			return false, nil
		}
		if _, guarded := owner.guards[0].(roiRaidFoundryBeaconRecoveryGuard); !guarded {
			return false, nil
		}
		if !eligible || activity.sockets[0] != owner.target {
			retire()
			return true, nil
		}
		err := activity.projectStoryCommands(ctx, id, nil)
		if errors.Is(err, errStoryPublicationScope) {
			retire()
			return true, nil
		}
		return true, err
	}
	if !current {
		return false, nil
	}
	generation, validGeneration := roiRaidFoundryBeaconNumber(recovery["generation"], 2, 0x7ffffffe)
	sequence, validSequence := roiRaidFoundryBeaconNumber(recovery["sequence"], 1, 0xffffffff)
	load, validLoad := roiRaidFoundryBeaconNumber(recovery["loadEpoch"], 0, 255)
	admission, _ := recovery["admission"].(string)
	join, _ := recovery["join"].(string)
	receiver, _ := recovery["receiver"].(string)
	origin, _ := offer["originPublisher"].(map[string]any)
	_, validRetirement := roiRaidFoundryBeaconNumber(offer["originSequence"], 1, 0x7fffffff)
	if !eligible || !validGeneration || !validSequence || !validLoad || !validRetirement || receiver == "" ||
		offer["origin"] != float64(index) || offer["originGeneration"] != float64(generation-1) ||
		origin["admission"] != admission || origin["join"] != join ||
		origin["receiver"] != receiver || origin["loadEpoch"] != float64(load) {
		retire()
		return true, nil
	}
	session := activity.sockets[0]
	if session == nil {
		retire()
		return true, nil
	}
	guard := roiRaidFoundryBeaconRecoveryGuard{activity: activity, key: key, admission: admission,
		join: join, receiver: receiver, loadEpoch: byte(load), generation: int32(generation), sequence: uint32(sequence)}
	session.mu.Lock()
	core := session.selectedCore
	err = guard.validateStoryPublication(session, core)
	var demand ObjectInitialState
	if err == nil && guard.cold(core.Senses[key]) {
		demand, _ = activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
	}
	session.mu.Unlock()
	if err != nil || !demand.Enabled || demand.Generation != guard.generation || !roiRaidFoundryBeaconBoundRequested(demand) {
		retire()
		return true, nil
	}
	opened, err := roiRaidFoundryBeaconCommand(index, true)
	if err != nil {
		return true, err
	}
	opened.PublicationGuard = guard
	err = activity.projectStoryCommands(ctx, id, []storySensorCommand{opened})
	if errors.Is(err, errStoryPublicationScope) {
		retire()
		return true, nil
	}
	return true, err
}
