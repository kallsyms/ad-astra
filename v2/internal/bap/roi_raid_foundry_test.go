package bap

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidOpeningActualPublicationFreezesFailedWholeWrite(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	command := game.Command{ID: "earned-native-start", Type: "encounter.activate", Objective: "foundry-opening"}
	state := map[string]any{"phase": "foundry", "sceneEpoch": float64(1)}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connection.fail = true
	if err := activity.projectROIRaid(ctx, command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("opening did not fail through the actual transport", err)
	}
	failed := <-written
	connection.fail = false
	if err := activity.projectROIRaid(ctx, command, state); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("whole-write retry changed the frozen opening allocation")
	}
	for _, index := range []int{50, 56, 58, 66} {
		key := StorySensorKey{roiRaidFoundryRegistry, 2, index}
		actor, present := session.selectedCore.MissionAuthority[key].(ActorSensorState)
		if !present || actor.Enabled != (index != 50) || actor.Generation == nil || *actor.Generation == 0 {
			t.Fatal("published native opening lost its fixed actor lifetime", key, actor)
		}
	}
	selectedBeacons := 0
	for index := 3; index < 43; index++ {
		key := StorySensorKey{roiRaidFoundryRegistry, 4, index}
		beacon, present := session.selectedCore.MissionAuthority[key].(ObjectInitialState)
		if !present || beacon.Generation <= 0 {
			t.Fatal("whole-write opening did not publish a fenced beacon lifetime", key)
		}
		if beacon.Enabled {
			selectedBeacons++
		}
	}
	if selectedBeacons != 4 {
		t.Fatal("actual opening did not select four source beacons", selectedBeacons)
	}
	if err := activity.projectROIRaid(ctx, command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate opening replaced the admitted cohort", err)
	}
}

func TestROIRaidFoundryPopulationUsesIndependentNativeRoutesAndCandidates(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-encounter-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Controllers []struct {
			Key   string `json:"key"`
			Name  string `json:"name"`
			Class string `json:"component_class"`
			AI    struct {
				Policies []struct{ Row, Selector int } `json:"policies"`
			} `json:"ai"`
		} `json:"controllers"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range []string{"foundry-opening", "foundry-retreat", "raid-wipe"} {
		commands, handled, err := roiRaidFoundryCommands(game.Command{Type: "encounter.activate", Objective: effect}, map[string]any{"phase": "foundry", "sceneEpoch": float64(1)})
		if err != nil || !handled || len(commands) == 0 {
			t.Fatalf("%s: handled=%v, error=%v", effect, handled, err)
		}
		actors, objects := 0, 0
		for _, command := range commands {
			definition, err := scene.sensorNamed("9248431d", command.Name, command.Family)
			if err != nil || !sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
				t.Fatalf("%s/%s: native binding missing: %v", effect, command.Name, err)
			}
			if command.DeviceTargets != nil {
				// These deltas materialize against the retained device revision
				// in the real projector; they are not standalone initial states.
				if command.Family != 22 || len(command.DeviceTargets) != 1 || command.DeviceTargets[0].Channel != 0 ||
					command.DeviceTargets[0].Target != 0 {
					t.Fatal("opening/wipe station reset changed another native channel", command)
				}
			} else if command.State == nil {
				t.Fatal("native opening has no state or typed device delta", command)
			} else if _, err := command.State.record(false); err != nil {
				t.Fatalf("%s/%s: %v", effect, command.Name, err)
			}
			switch state := command.State.(type) {
			case SquadSensorState:
				if state.AIObjective == nil || state.Unknown68 == nil || state.ObjectiveAttachment == nil {
					t.Fatalf("unrouted squad %s", command.Name)
				}
				objective := ""
				for _, sensor := range scene.Sensors {
					if sensor.Key == "9248431d" && sensor.Variant == 3 && sensor.Index == int(state.AIObjective.Index) {
						objective = sensor.Name
					}
				}
				matched := false
				for _, controller := range source.Controllers {
					if controller.Key == "9248431d" && controller.Name == objective && controller.Class == "80800560" {
						for _, policy := range controller.AI.Policies {
							matched = matched || int32(policy.Row) == *state.ObjectiveAttachment && int32(policy.Selector) == *state.Unknown68
						}
					}
				}
				if !matched {
					t.Fatalf("%s uses an absent native objective policy", command.Name)
				}
			case ActorSensorState:
				actors++
				if effect == "foundry-retreat" && command.Restart {
					t.Fatal("retreat replaces the living boss")
				}
			case ObjectInitialState:
				objects++
				if effect == "foundry-opening" && strings.HasPrefix(command.Name, "station[") && len(state.Arguments) != 0 {
					t.Fatal("opening invents station argument semantics")
				}
			}
		}
		if effect == "foundry-opening" && (actors != 4 || objects != 43) {
			t.Fatalf("opening has actors=%d, stations=%d", actors, objects)
		}
	}
}
