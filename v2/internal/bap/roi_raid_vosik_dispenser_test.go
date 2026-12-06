package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func vosikDispenserCommand(batch int) (game.Command, map[string]any) {
	epoch, layout := float64(8), (batch-1)%3
	deadline := time.Now().Add(time.Minute).UnixMilli()
	command := game.Command{ID: fmt.Sprintf("earned-batch/%d", batch), Type: "encounter.activate",
		Objective: "vosik-charges", DeadlineUnixMilli: deadline}
	return command, map[string]any{"started": true, "phase": "nest-boss", "sceneEpoch": epoch,
		"vosik": map[string]any{"stage": "charges", "batch": float64(batch), "impacts": float64(0),
			"chargePlan": map[string]any{"epoch": epoch, "batch": batch, "layout": layout, "deadline": deadline}}}
}

func TestROIRaidVosikDispenserUsesActualSourceEndpoint(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-vosik-dispenser-activation.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Index    int    `json:"index"`
			Name     string `json:"name"`
			Identity string `json:"identity"`
		} `json:"controllers"`
		Channel  int       `json:"motion_channel"`
		Inactive float32   `json:"inactive_target"`
		Active   float32   `json:"active_target"`
		Range    []float64 `json:"range"`
		Repeat   int       `json:"repeat"`
		Spawn    struct {
			Entity string `json:"unnamed_operand_20"`
		} `json:"spawn"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if source.Channel != 0 || source.Inactive != 0 || source.Active != 1 ||
		!reflect.DeepEqual(source.Range, []float64{1, math.MaxFloat32}) || source.Repeat != 1 ||
		source.Spawn.Entity != "817ebbfa" || len(source.Controllers) != 9 {
		t.Fatal("installed activation contract changed")
	}
	identities := make(map[string]bool)
	for _, controller := range source.Controllers {
		if controller.Identity == "" || identities[controller.Identity] {
			t.Fatalf("duplicated or missing controller instance: %+v", controller)
		}
		identities[controller.Identity] = true
	}
	for batch := 1; batch <= 4; batch++ {
		command, state := vosikDispenserCommand(batch)
		commands, handled, err := roiRaidVosikDispenserCommands(command, state)
		if err != nil || !handled || len(commands) != 9 {
			t.Fatal("durable device plan did not project its cohort", err)
		}
		for position, sensor := range commands {
			controller := source.Controllers[position]
			key, err := sensor.sensorKey(roiRaidCatalog)
			want := source.Inactive
			if (controller.Index-37)%3 == (batch-1)%3 {
				want = source.Active
			}
			if err != nil || key != (StorySensorKey{roiRaidVosikRegistry, 22, controller.Index}) || sensor.Name != controller.Name ||
				sensor.Role != 1 || sensor.Restart || sensor.State != nil || len(sensor.DeviceTargets) != 1 ||
				sensor.DeviceTargets[0] != (DeviceChannelTarget{Channel: source.Channel, Target: want}) {
				t.Fatalf("device command lost source identity or polarity: %+v", sensor)
			}
		}
	}
}

func TestROIRaidVosikSoloDispenserKeepsCenterLaneLayout(t *testing.T) {
	command, state := vosikDispenserCommand(2)
	state["players"] = map[string]any{
		"solo": map[string]any{"connected": true},
	}
	state["vosik"].(map[string]any)["chargePlan"].(map[string]any)["layout"] = 0
	commands, handled, err := roiRaidVosikDispenserCommands(command, state)
	if err != nil || !handled || len(commands) != 9 {
		t.Fatal("solo dispenser plan did not project", err)
	}
	for offset, sensor := range commands {
		want := float32(0)
		if offset%3 == 0 {
			want = 1
		}
		if len(sensor.DeviceTargets) != 1 || sensor.DeviceTargets[0].Target != want {
			t.Fatalf("solo layout rotated away from location zero at %d: %+v", offset, sensor)
		}
	}
}

func TestROIRaidVosikDispenserRejectsStalePolicyPlans(t *testing.T) {
	for _, reason := range []string{"scene", "stage", "epoch", "newer-batch", "layout", "missing-first-layout", "deadline", "expired", "interrupted", "cleared", "legacy"} {
		t.Run(reason, func(t *testing.T) {
			command, state := vosikDispenserCommand(2)
			vosik := state["vosik"].(map[string]any)
			plan := vosik["chargePlan"].(map[string]any)
			switch reason {
			case "scene":
				state["phase"] = "nest-exit"
			case "stage":
				vosik["stage"] = "damage"
			case "epoch":
				state["sceneEpoch"] = float64(9)
			case "newer-batch":
				vosik["batch"] = float64(3)
			case "layout":
				plan["layout"] = 2
			case "missing-first-layout":
				vosik["batch"], plan["batch"] = float64(1), 1
				delete(plan, "layout")
			case "deadline":
				plan["deadline"] = command.DeadlineUnixMilli + 1
			case "expired":
				command.DeadlineUnixMilli = time.Now().Add(-time.Second).UnixMilli()
				plan["deadline"] = command.DeadlineUnixMilli
			case "interrupted":
				state["interrupted"] = true
			case "cleared":
				state["phaseCleared"] = true
			case "legacy":
				command.DeadlineUnixMilli = 0
			}
			commands, handled, err := roiRaidVosikDispenserCommands(command, state)
			if err != nil || len(commands) != 0 || handled != (reason != "legacy") {
				t.Fatalf("unqualified device activation escaped: %v %v %v", commands, handled, err)
			}
		})
	}
}

func vosikDispenserWriter(t *testing.T) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage) {
	t.Helper()
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	core := session.selectedCore
	core.Catalog, core.Selection = roiRaidCatalog, roiRaidNormalSelection
	core.Published, core.ClientSceneInitialized = true, true
	core.Join.ServiceToken, session.serviceToken[7] = 7, 7
	core.combatAdmissionIdentity = [32]byte{1}
	core.Load.Epoch, session.towerBubble.sensorEpoch = 2, 2
	session.towerBubble.active = true
	session.towerBubble.current = &bubbleReference{Index: roiRaidVosikDispenserScene}
	return activity, session, connection, written
}

func readVosikDispenserMotion(t *testing.T, messages []outboundMessage, key StorySensorKey) DeviceControllerChannel {
	t.Helper()
	record := resumeAllocationRecord(t, messages, key)
	bits := newBubbleReader(record.Data)
	bits.bit() // Sensor authority replacement bit.
	if !bits.bit() {
		t.Fatal("native F22 row omitted typed authority")
	}
	motion := DeviceControllerChannel{Target: math.Float32frombits(uint32(bits.u(32))),
		Revision: int16(uint16(bits.u(16)) ^ 0x8000), Immediate: bits.bit()}
	for range 2 {
		bits.u(32)
		bits.u(16)
		bits.bit()
	}
	if bits.bit() || bits.err != nil || bits.Position != record.Bits {
		t.Fatal("native F22 output wrote a fake sensed value or incomplete authority")
	}
	return motion
}

func TestROIRaidVosikDispenserFrozenNativeWriteAndReset(t *testing.T) {
	activity, session, connection, written := vosikDispenserWriter(t)
	key := StorySensorKey{roiRaidVosikRegistry, 22, 37}
	command, state := vosikDispenserCommand(1)
	deadline := time.Now().Add(500 * time.Millisecond)
	command.DeadlineUnixMilli = deadline.UnixMilli()
	state["vosik"].(map[string]any)["chargePlan"].(map[string]any)["deadline"] = command.DeadlineUnixMilli
	connection.fail = true
	if handled, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); !handled || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("callback bypassed failed native write", err)
	}
	failed := <-written
	for offset := range 9 {
		row := StorySensorKey{roiRaidVosikRegistry, 22, 37 + offset}
		want := DeviceControllerChannel{Revision: 1}
		if offset%3 == 0 {
			want.Target = 1
		}
		if motion := readVosikDispenserMotion(t, failed, row); motion != want {
			t.Fatal("wrong native activation endpoint or revision", row, motion)
		}
	}
	connection.fail = false
	<-time.After(time.Until(deadline.Add(time.Millisecond)))
	if _, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil {
		t.Fatal(err)
	}
	if retried := <-written; !reflect.DeepEqual(failed, retried) {
		t.Fatal("retry after the preparation deadline rebuilt the frozen device authority")
	}
	if _, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate durable command moved or rearmed the dispenser", err)
	}
	command, state = vosikDispenserCommand(2)
	if _, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil {
		t.Fatal(err)
	}
	batch := <-written
	if motion := readVosikDispenserMotion(t, batch, key); motion != (DeviceControllerChannel{Target: 0, Revision: 2}) {
		t.Fatal("earlier layout was not returned to its inactive endpoint", motion)
	}
	next := StorySensorKey{roiRaidVosikRegistry, 22, 38}
	if motion := readVosikDispenserMotion(t, batch, next); motion != (DeviceControllerChannel{Target: 1, Revision: 2}) {
		t.Fatal("next layout did not receive its independently revised activation", motion)
	}
	if session.selectedCore.MissionAuthority[key].(DeviceControllerState).Channels[0].Target != 0 ||
		state["vosik"].(map[string]any)["impacts"] != float64(0) || state["pickups"] != nil {
		t.Fatal("dispenser authority granted a pickup or hit")
	}
}

func TestROIRaidVosikDispenserRetiresFrozenPacketAfterNativeOccurrence(t *testing.T) {
	activity, session, connection, written := vosikDispenserWriter(t)
	command, state := vosikDispenserCommand(1)
	connection.fail = true
	if _, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("callback bypassed failed writer", err)
	}
	<-written
	connection.fail = false
	session.selectedCore.PhaseScenes.occurrence++ // Same map, different native lifetime.
	if handled, err := activity.projectROIRaidVosikDispenser(t.Context(), command, state); !handled || err != nil || len(written) != 0 {
		t.Fatal("stale native plan did not retire without sending", err)
	}
	key := StorySensorKey{roiRaidVosikRegistry, 22, 37}
	if session.selectedCore.MissionAuthority[key] != nil || len(activity.storyPending) != 0 {
		t.Fatal("retired plan retained unpublished dispenser authority")
	}
}

func vosikDispenserParty(t *testing.T, first, second *activityInstance) (*[65]bubbleSensorOwner, int) {
	t.Helper()
	var owners [65]bubbleSensorOwner
	slot, ok := sensorSlotForBubble(roiRaidVosikDispenserScene)
	if !ok {
		t.Fatal("nest-boss has no map simulation slot")
	}
	group := &missionGroup{participants: []*activityInstance{first, second},
		admitted: map[*activityInstance]bool{first: true, second: true},
		rooms:    map[string]*missionReplicationRoom{"primary": {host: first.sockets[0], sensorOwnership: &owners}}}
	for index, member := range group.participants {
		member.group = group
		core := member.sockets[0].selectedCore
		core.MissionGroup, core.MissionRoomKey = group, "primary"
		core.Join.Identity.HardwareID[7] = byte(index + 1)
	}
	owners[slot] = bubbleSensorOwner{enabled: true, owner: 2}
	return &owners, slot
}

func TestROIRaidVosikDispenserFanoutUsesOnlyCurrentSimulator(t *testing.T) {
	first, firstSession, _, firstWrites := vosikDispenserWriter(t)
	second, secondSession, connection, secondWrites := vosikDispenserWriter(t)
	owners, slot := vosikDispenserParty(t, first, second)
	command, state := vosikDispenserCommand(1)
	key := StorySensorKey{roiRaidVosikRegistry, 22, 37}
	owners[slot].owner = 3
	if handled, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); !handled || !errors.Is(err, errStoryStreamPending) {
		t.Fatal("missing map simulator allowed native projection", err)
	}
	owners[slot].owner = 2
	firstSession.selectedCore.Join.Identity.HardwareID[7] = 2
	if handled, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); !handled || !errors.Is(err, errStoryStreamPending) {
		t.Fatal("ambiguous simulator selection allowed native projection", err)
	}
	if len(firstWrites) != 0 || len(secondWrites) != 0 || len(first.storyPending) != 0 || len(second.storyPending) != 0 {
		t.Fatal("an unresolved simulator left pending or written authority")
	}
	firstSession.selectedCore.Join.Identity.HardwareID[7] = 1
	connection.fail = true
	if _, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("first non-simulator facade did not reach the actual simulator's writer", err)
	}
	failed := <-secondWrites
	connection.fail = false
	if _, err := second.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil {
		t.Fatal("actual simulator could not resume the frozen write", err)
	}
	if retry := <-secondWrites; !reflect.DeepEqual(failed, retry) {
		t.Fatal("fanout changed the frozen simulator's wire bytes")
	}
	owners[slot].owner = 1
	if _, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil || len(firstWrites) != 0 || len(secondWrites) != 0 {
		t.Fatal("ownership handoff replayed an already delivered command", err)
	}
	if firstSession.selectedCore.MissionAuthority[key] != nil || secondSession.selectedCore.MissionAuthority[key] == nil {
		t.Fatal("the passive facade received a copy of simulator authority")
	}
	command, state = vosikDispenserCommand(2)
	if _, err := second.projectROIRaidVosikDispenser(t.Context(), command, state); err != nil {
		t.Fatal("a distinct plan did not route to the new simulator", err)
	}
	rows := <-firstWrites
	for offset := range 9 {
		row := StorySensorKey{roiRaidVosikRegistry, 22, 37 + offset}
		want := DeviceControllerChannel{Revision: 1}
		if offset%3 == 1 {
			want.Target = 1
		}
		if motion := readVosikDispenserMotion(t, rows, row); motion != want {
			t.Fatal("new simulator omitted a low or active target", row, motion)
		}
	}
}

func TestROIRaidVosikDispenserRetiresOriginalPublisherOnHandoff(t *testing.T) {
	for _, departure := range []bool{false, true} {
		name := "map ownership changed"
		if departure {
			name = "admission retired"
		}
		t.Run(name, func(t *testing.T) {
			first, _, _, firstWrites := vosikDispenserWriter(t)
			second, secondSession, connection, secondWrites := vosikDispenserWriter(t)
			owners, slot := vosikDispenserParty(t, first, second)
			command, state := vosikDispenserCommand(1)
			connection.fail = true
			if _, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("actual simulator did not retain a failed write", err)
			}
			<-secondWrites
			connection.fail = false
			if departure {
				delete(first.group.admitted, second)
			} else {
				owners[slot].owner = 1
			}
			if handled, err := first.projectROIRaidVosikDispenser(t.Context(), command, state); !handled || err != nil {
				t.Fatal("surviving facade did not retire original publisher's command", err)
			}
			key := StorySensorKey{roiRaidVosikRegistry, 22, 37}
			if len(firstWrites) != 0 || len(secondWrites) != 0 || len(first.storyPending) != 0 || len(second.storyPending) != 0 ||
				secondSession.selectedCore.MissionAuthority[key] != nil {
				t.Fatal("former simulator's uncertain write escaped into a new ownership lifetime")
			}
		})
	}
}
