package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberShoreScanCorrectsExactNativeDisabledRightLink(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-saber-shore-scan/ghost-link-native-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Phase struct {
			Registry string
			Name     string
			Hash     string
			Map      int32
			Links    []struct {
				Index  int
				Config string
				UUID   string
				Name   string
			} `json:"ghost_links"`
		} `json:"authored_phase"`
		RightTarget struct {
			ExactUUID bool `json:"exact_same_uuid_as_f22_84"`
		} `json:"right_target"`
		Observed struct {
			Receipt struct {
				Header    []string
				Authority struct {
					Revision int32 `json:"restart_revision"`
					Enabled  bool
				}
				Sense struct {
					Revision int32   `json:"restart_revision"`
					Progress float32 `json:"normalized_progress"`
					Scanning bool
				}
			}
		} `json:"observed_owner_logical_state"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	phase, received := fixture.Phase, fixture.Observed.Receipt
	if phase.Map != 15 || len(phase.Links) != 2 || phase.Links[0].Index != 9 || phase.Links[1].Index != 10 ||
		phase.Links[0].UUID == phase.Links[1].UUID || !fixture.RightTarget.ExactUUID ||
		len(received.Header) < 3 || received.Header[0] != phase.Links[0].Config ||
		received.Authority.Revision != 0 || received.Authority.Enabled || received.Sense.Revision != 0 ||
		received.Sense.Progress != 0 || received.Sense.Scanning {
		t.Fatal("independent fixture no longer describes the unarmed exact shore hatch", fixture)
	}
	scene, err := destinationPackageScene("fallen-saber", phase.Map*8)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed(phase.Registry, phase.Name+"."+phase.Links[0].Name, 63)
	if err != nil || controller.Index != phase.Links[0].Index {
		t.Fatal("right-link binding differs from authored UUID fixture", controller, err)
	}
	key, err := controller.sensorKey()
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := fallenSaberInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range initial {
		commandKey, err := command.sensorKey("fallen-saber")
		if err != nil {
			t.Fatal(err)
		}
		if commandKey == key && command.State != (GhostLinkState{}) {
			t.Fatal("constructor armed an unearned shore scan", command)
		}
		if command.Name == "device_hive_shore_door" && command.State != (DeviceControllerState{}) {
			t.Fatal("constructor forced unproved hatch motion", command)
		}
	}
	commands, err := fallenSaberObjective("shore_scan", map[string]any{"shoreScanRevision": float64(3)})
	if err != nil {
		t.Fatal(err)
	}
	armed, objective, lifetime := false, false, false
	phaseHash, err := strconv.ParseUint(phase.Hash, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		commandKey, err := command.sensorKey("fallen-saber")
		if err != nil {
			t.Fatal(err)
		}
		if commandKey == key {
			armed = command.State == (GhostLinkState{RestartRevision: 3, Enabled: true})
		}
		if command.Family == 63 && commandKey != key {
			t.Fatal("different Ghost door was armed", command)
		}
		if state, ok := command.State.(ActivityLifetimeState); ok {
			lifetime = state.MapBubble == phase.Map && state.PhaseHash == uint32(phaseHash)
		}
		if state, ok := command.State.(PlayerObjectiveState); ok && command.Name == phase.Name+".interactable_objective_hive_shore._player_objective" {
			objective = state.Phase == 3
		}
	}
	if !armed || !objective || !lifetime {
		t.Fatal("native disabled hatch was not corrected through its authored scan phase", armed, objective, lifetime)
	}
	if _, err := fallenSaberObjective("shore_scan", nil); err == nil {
		t.Fatal("scan armed without a restart revision")
	}
	for _, name := range []string{"warsat", "shore_scan"} {
		commands, err := fallenSaberEffects(game.Command{Type: "objective.complete", Objective: name},
			map[string]any{"shoreScanRevision": float64(3), "shoreScanComplete": true})
		if err != nil {
			t.Fatal(err)
		}
		motion := 0
		for _, command := range commands {
			if command.Family == 22 || command.DeviceTargets != nil {
				if name != "shore_scan" || command.Registry != saberWarsat || command.Name != "device_hive_shore_door" ||
					len(command.DeviceTargets) != 1 || command.DeviceTargets[0] != (DeviceChannelTarget{Channel: 0, Target: 0}) {
					t.Fatal("motion was not scoped to the earned exact hatch", name, command)
				}
				motion++
				continue
			}
			if name == "shore_scan" && command.State != (GhostLinkState{RestartRevision: 3}) {
				t.Fatal("scan completion did not withdraw that exact revision", command)
			}
		}
		if name == "shore_scan" && motion != 1 {
			t.Fatal("earned scan did not issue exactly one hatch motion", motion)
		}
	}
	for _, earned := range []any{nil, false, "true"} {
		if _, err := fallenSaberEffects(game.Command{Type: "objective.complete", Objective: "shore_scan"},
			map[string]any{"shoreScanRevision": float64(3), "shoreScanComplete": earned}); err == nil {
			t.Fatal("motion accepted an unearned or malformed completion", earned)
		}
	}
}

func recordedSaberShoreScanBodies(t *testing.T) [][]byte {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261010-installed-ghost-pattern-build/native-shore-scan-c06-corrected.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Bodies []struct {
			HeaderBytes int    `json:"request_header_bytes"`
			Declared    int    `json:"declared_body_bytes"`
			Hex         string `json:"body_hex"`
			SHA256      string `json:"body_sha256"`
		} `json:"native_c06_body_fixtures"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Bodies) != 31 {
		t.Fatal("missing independently retained Scan sequence", err)
	}
	bodies := make([][]byte, len(fixture.Bodies))
	for index, body := range fixture.Bodies {
		data, err := hex.DecodeString(body.Hex)
		checksum := sha256.Sum256(data)
		if err != nil || body.HeaderBytes != 21 || len(data) != body.Declared || hex.EncodeToString(checksum[:]) != body.SHA256 {
			t.Fatal("native request body boundary or hash changed", index, err)
		}
		decoded, err := DecodeStorySense(data)
		if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != (StorySensorKey{saberScenario, 63, 9}) {
			t.Fatal("actual native Scan does not decode as the exact right link", index, decoded, err)
		}
		sense, accepted := ghostLinkSense(decoded.Records[0])
		if !accepted || sense.RestartRevision != 2 || (index < len(fixture.Bodies)-1) != (sense.NormalizedProgress < 1) {
			t.Fatal("retained scan revision or completion edge changed", index, sense)
		}
		bodies[index] = data
	}
	return bodies
}

func TestFallenSaberRecordedShoreScanPublishesTypedMotionOnce(t *testing.T) {
	bodies := recordedSaberShoreScanBodies(t)
	trial, activity, session, ghost := saberShorePublicationTrial(t)
	motion := earnedCheckpointSensor(t, "fallen-saber", saberWarsat, "device_hive_shore_door", 22)
	input := func(body []byte) []orderedInitialSensorRecord {
		t.Helper()
		records, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
			return activity.policy.Mission.Input(ctx, activity, session, SelectedAccountRequest{Kind: SAKind06, Body: body})
		})
		if err != nil {
			t.Fatal(err)
		}
		return records
	}
	if records := input(bodies[len(bodies)-1]); len(records) != 0 || trial.runtime.Snapshot().State["shoreScanComplete"] != false {
		t.Fatal("unarmed actual report authorized hatch motion", records)
	}
	trial.send("strike.observation.restarted", nil)
	if state := trial.runtime.Snapshot().State; state["shoreScanRevision"] != float64(2) || state["shoreScanComplete"] != false {
		t.Fatal("fresh scan lifetime did not match the recorded revision", state)
	}
	if _, err := runSaberShorePublication(t, session, func(ctx context.Context) error { return activity.drain(ctx) }); err != nil {
		t.Fatal(err)
	}
	if session.selectedCore.MissionAuthority[ghost] != (GhostLinkState{RestartRevision: 2, Enabled: true}) {
		t.Fatal("actual revision was not armed through normal projection")
	}
	var published []orderedInitialSensorRecord
	for index, body := range bodies {
		records := input(body)
		if index < len(bodies)-1 {
			if session.selectedCore.MissionAuthority[motion] != (DeviceControllerState{}) || trial.runtime.Snapshot().State["shoreScanComplete"] != false {
				t.Fatal("partial native scan advanced motion", index)
			}
		} else {
			published = records
		}
	}
	expected := DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: 0, Revision: 1}}}
	if session.selectedCore.MissionAuthority[motion] != expected || session.selectedCore.MissionAuthority[ghost] != (GhostLinkState{RestartRevision: 2}) {
		t.Fatal("earned Scan did not withdraw Ghost and advance only its hatch", session.selectedCore.MissionAuthority[motion])
	}
	count := 0
	for _, record := range published {
		if record.Key.Variant != 22 {
			continue
		}
		if record.Key != motion {
			t.Fatal("Scan advanced an unrelated device", record.Key)
		}
		encoded, err := missionCommandRecord(expected, false)
		if err != nil || record.Bits != encoded.Bits || !bytes.Equal(record.Data, encoded.Data) {
			t.Fatal("delivered hatch command differs from its normal typed encoder", record, err)
		}
		count++
	}
	golden, err := expected.record(false)
	if err != nil || golden.Bits != 150 || hex.EncodeToString(golden.Data) != "40000000200040000000100000000000080000" || count != 1 {
		t.Fatal("native target/revision/channel framing changed", golden, count, err)
	}
	if len(input(bodies[len(bodies)-1])) != 0 {
		t.Fatal("duplicate native completion reissued motion")
	}
	command := game.Command{ID: "earned-reentry", Type: "objective.complete", Objective: "shore_scan"}
	if _, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
		return activity.policy.Mission.Project(ctx, activity, command, trial.runtime.Snapshot().State)
	}); err != nil || session.selectedCore.MissionAuthority[motion] != expected {
		t.Fatal("earned restoration restarted the same target or lost its revision", err)
	}
}

func TestFallenSaberEarnedShoreMotionRetriesFrozenDelivery(t *testing.T) {
	bodies := recordedSaberShoreScanBodies(t)
	trial, activity, session, _ := saberShorePublicationTrial(t)
	trial.send("strike.observation.restarted", nil)
	if _, err := runSaberShorePublication(t, session, func(ctx context.Context) error { return activity.drain(ctx) }); err != nil {
		t.Fatal(err)
	}
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	first, err := runSaberShorePublication(t, session, func(ctx context.Context) error {
		return activity.policy.Mission.Input(ctx, activity, session,
			SelectedAccountRequest{Kind: SAKind06, Body: bodies[len(bodies)-1]})
	})
	// Music cleanup is an additional retained effect. Keep checking the exact
	// original withdrawal/motion/clock group and the entire frozen retry below.
	var shore []orderedInitialSensorRecord
	for _, record := range first {
		if record.Key == (StorySensorKey{0x43d0e587, 11, 45}) {
			continue
		}
		shore = append(shore, record)
	}
	if !errors.Is(err, io.ErrClosedPipe) || len(shore) != 3 || shore[2].Key != activityScoreboardKey || len(activity.storyPending) != 1 ||
		trial.runtime.Snapshot().State["shoreScanComplete"] != true {
		t.Fatal("failed earned-motion publication lost its frozen effect", first, err)
	}
	conn.fail = false
	retried, err := runSaberShorePublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(retried) != len(first) || len(activity.storyPending) != 0 {
		t.Fatal("earned-motion retry did not finish", retried, err)
	}
	for index := range first {
		if first[index].Key != retried[index].Key || first[index].Bits != retried[index].Bits ||
			!bytes.Equal(first[index].Data, retried[index].Data) {
			t.Fatal("retry changed the frozen scan withdrawal or motion revision", index)
		}
	}
}
