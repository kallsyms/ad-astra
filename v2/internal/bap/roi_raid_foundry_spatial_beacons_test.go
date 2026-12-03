package bap

import (
	"errors"
	"io"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func spatialFoundryBeaconFixture() (map[string]any, map[string]any) {
	indices := []any{float64(5), float64(12), float64(17), float64(18), float64(26), float64(29), float64(34), float64(35), float64(38)}
	foundry := map[string]any{
		"stage": "voltage", "beaconOfferEpoch": float64(1), "beaconOpening": indices,
	}
	return map[string]any{"phase": "foundry", "sceneEpoch": float64(1), "foundry": foundry}, foundry
}

func TestROIRaidFoundrySpatialOpeningUsesItsFrozenOffer(t *testing.T) {
	state, foundry := spatialFoundryBeaconFixture()
	foundry["beaconOffers"] = map[string]any{"3": true} // Later offers are independent of opening.
	commands, err := roiRaidFoundryBeaconCommands(true, state)
	if err != nil || len(commands) != 40 {
		t.Fatalf("expected full spatial opening, got %d updates, error %v", len(commands), err)
	}
	scene, err := destinationPackageScene(roiRaidCatalog, 21<<3)
	if err != nil {
		t.Fatal(err)
	}
	var enabled []any
	for _, command := range commands {
		source, err := scene.sensorNamed("9248431d", command.Name, 4)
		if err != nil {
			t.Fatal(err)
		}
		if authority := command.State.(ObjectInitialState); authority.Enabled {
			enabled = append(enabled, float64(source.Index))
		}
	}
	if !reflect.DeepEqual(enabled, foundry["beaconOpening"]) {
		t.Fatalf("enabled %v, want original offer %v", enabled, foundry["beaconOpening"])
	}
	foundry["beaconOpening"].([]any)[0] = float64(12)
	if _, err := roiRaidFoundryBeaconCommands(true, state); err == nil {
		t.Fatal("duplicate initial offer was accepted")
	}
}

func spatialFoundryRearmFixture(foundry map[string]any) game.Command {
	const deadline = 1_796_220_015_010
	foundry["beaconOffers"] = map[string]any{"5": map[string]any{"epoch": float64(1), "rev": float64(1)},
		"21": map[string]any{"epoch": float64(1), "rev": float64(2), "origin": float64(34), "deadline": float64(deadline)}}
	foundry["nativeBeacons"] = map[string]any{"9248431d:4:34": map[string]any{
		"epoch": float64(1), "generation": float64(1), "retiredSequence": float64(2),
	}}
	return game.Command{ID: "spatial-beacon", Type: "encounter.activate", Objective: "foundry-beacon-next-1-8", DeadlineUnixMilli: deadline}
}

func TestROIRaidFoundrySpatialRearmRequiresItsExactNativeRetirement(t *testing.T) {
	state, foundry := spatialFoundryBeaconFixture()
	command := spatialFoundryRearmFixture(foundry)
	updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state)
	if !handled || err != nil || len(updates) != 2 ||
		updates[0].Name != "station_three_beacon[1]" || updates[0].State.(ObjectInitialState).Enabled ||
		updates[1].Name != "station_one_beacon[8]" || !updates[1].State.(ObjectInitialState).Enabled {
		t.Fatalf("expected to retire exact original 34 and enable exact 21, got %v %v", updates, err)
	}
	deadline := command.DeadlineUnixMilli
	for _, obsolete := range []int64{0, deadline - 1, deadline + 1} {
		command.DeadlineUnixMilli = obsolete
		if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err != nil || len(updates) != 0 {
			t.Fatalf("obsolete command with deadline %d produced %v, %v", obsolete, updates, err)
		}
	}
	command.DeadlineUnixMilli = deadline
	foundry["stage"] = "charges"
	if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err != nil || len(updates) != 2 {
		t.Fatal("the same-epoch reoffer was discarded on entry to the charge stage", updates, err)
	}
	foundry["stage"] = "voltage"
	state["sceneEpoch"] = float64(2)
	if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err != nil || len(updates) != 0 {
		t.Fatal("an old scene reoffer became applicable to a new attempt", updates, err)
	}
	state["sceneEpoch"] = float64(1)
	offers := foundry["beaconOffers"].(map[string]any)
	offers["34"] = map[string]any{"epoch": float64(1)}
	if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err == nil || len(updates) != 0 {
		t.Fatal("an offer disabled an original that could still be live", updates, err)
	}
	delete(offers, "34")
	delete(foundry, "nativeBeacons")
	if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err == nil || len(updates) != 0 {
		t.Fatal("a reoffer without the bound native retirement was accepted", updates, err)
	}
}

func TestROIRaidFoundrySpatialActualRetryPreservesOtherLiveOffers(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state, foundry := spatialFoundryBeaconFixture()
	opening := game.Command{ID: "spatial-open", Type: "encounter.activate", Objective: "foundry-opening"}
	if err := activity.projectROIRaid(t.Context(), opening, state); err != nil {
		t.Fatal(err)
	}
	<-written
	published := func(index int) ObjectInitialState {
		key := StorySensorKey{roiRaidFoundryRegistry, 4, index}
		return activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ObjectInitialState)
	}
	before := make(map[int]ObjectInitialState)
	for index := roiRaidFoundryFirstBeacon; index <= roiRaidFoundryLastBeacon; index++ {
		before[index] = published(index)
	}
	command := spatialFoundryRearmFixture(foundry)
	foundry["stage"] = "charges" // The earned gate entered the outbox after the valid offer.
	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected actual writer failure", err)
	}
	firstWrite := <-written
	if !published(34).Enabled || published(21).Enabled {
		t.Fatal("failed packet changed successfully published offer authority")
	}
	connection.fail = false
	foundry["beaconOffers"] = map[string]any{} // Later state cannot retarget a frozen packet.
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil {
		t.Fatal(err)
	}
	if next := <-written; !reflect.DeepEqual(firstWrite, next) {
		t.Fatal("whole-write retry did not replay the original native plan")
	}
	for index, previous := range before {
		actual := published(index)
		if index == 34 {
			if actual.Enabled {
				t.Fatal("retired original stayed enabled")
			}
		} else if index == 21 {
			if !actual.Enabled || actual.Generation <= previous.Generation {
				t.Fatal("fresh replacement did not allocate a new native generation")
			}
		} else if !reflect.DeepEqual(actual, previous) {
			t.Fatalf("unrelated beacon %s changed from %+v to %+v", strconv.Itoa(index), previous, actual)
		}
	}
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate returned the original offer twice", err)
	}
	replacement := published(21)
	gate := game.Command{ID: "earned-charge-gate", Type: "encounter.activate", Objective: "foundry-charge-gate"}
	if err := activity.projectROIRaid(t.Context(), gate, state); err != nil {
		t.Fatal("the reoffer blocked the later earned charge gate", err)
	}
	<-written
	if !reflect.DeepEqual(published(21), replacement) {
		t.Fatal("the independent charge-gate projection replaced a live beacon")
	}
}
