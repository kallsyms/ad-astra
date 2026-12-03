package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryActualBeaconRetirementRetainsGlobalWitnessOnly(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-native-foundry-beacon.json")
	if err != nil {
		t.Fatal(err)
	}
	var capture struct {
		Contact struct {
			Index  int `json:"index"`
			Before struct {
				Sequence uint32 `json:"sequence"`
				Live     bool   `json:"has_live_object"`
				Bound    bool   `json:"requested_bound_entity_response"`
			} `json:"sensor_before"`
			After struct {
				Sequence uint32 `json:"sequence"`
				Live     bool   `json:"has_live_object"`
				Values   bool   `json:"values_present"`
			} `json:"sensor_after"`
		} `json:"beacon_contact"`
	}
	if err := json.Unmarshal(data, &capture); err != nil {
		t.Fatal(err)
	}
	if capture.Contact.Index != 33 || !capture.Contact.Before.Live || !capture.Contact.Before.Bound ||
		capture.Contact.After.Live || capture.Contact.After.Values {
		t.Fatal("independent native collection lifecycle changed")
	}
	for _, trial := range []string{"actual-contact", "cold-zero", "missing-bound-live", "unpublished-opening",
		"wrong-generation", "unrequested", "disabled", "wrong-load", "forged-retained-record", "replacement-join"} {
		t.Run(trial, func(t *testing.T) {
			// This actual immutable instance seed selects the captured F4:33
			// among its nine normal offers, without changing the retained wire.
			activity, session := roiRaidInputFixtureWithID(t, "foundry", "native-foundry-beacon-capture-7")
			roiRaidAdmitPlayerFixture(activity, session)
			// Startup publication has its own actual Director/whole-write tests.
			// This disclosed fixture isolates its already-published beacon demand.
			if trial != "unpublished-opening" {
				if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			key := StorySensorKey{roiRaidFoundryRegistry, 4, capture.Contact.Index}
			session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 1,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			input := func(sequence uint32, live, bound bool, mutate bool) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, State: 1, Sequence: sequence, Enabled: live, Words: [2]uint32{1, 0}}
				if bound {
					// The unrelated native motion value is not used for retirement;
					// the independently captured requested bound response is retained.
					record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
				}
				if mutate && trial == "wrong-generation" {
					record.State++
				}
				epoch := uint64(3)
				if mutate && trial == "wrong-load" {
					epoch++
				}
				body := carryRecoverySenseBatch(record)
				writeMSBUintBits(body, 0, 10, epoch<<1)
				decoded, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
				if err != nil {
					t.Fatal(err)
				}
				session.selectedCore.Senses[key] = decoded.Records[0]
				if mutate {
					demand := session.selectedCore.MissionAuthority[key].(ObjectInitialState)
					switch trial {
					case "unrequested":
						demand.Arguments = nil
					case "disabled":
						demand.Enabled = false
					case "forged-retained-record":
						committed := session.selectedCore.Senses[key]
						committed.Enabled = true
						session.selectedCore.Senses[key] = committed
					case "replacement-join":
						session.resourceJoinGeneration++
					}
					session.selectedCore.MissionAuthority[key] = demand
				}
				roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			}
			if trial != "cold-zero" {
				input(capture.Contact.Before.Sequence, true, trial != "missing-bound-live", false)
			}
			input(capture.Contact.After.Sequence, false, false, true)
			state := activity.game.Snapshot().State
			foundry := state["foundry"].(map[string]any)
			beacons, _ := foundry["nativeBeacons"].(map[string]any)
			witness, _ := beacons["9248431d:4:33"].(map[string]any)
			retired := witness["retiredSequence"] == float64(capture.Contact.After.Sequence)
			if retired != (trial == "actual-contact") {
				t.Fatal("current native lifecycle differs from qualified global retirement", witness)
			}
			replacements := 0
			for _, command := range activity.game.Snapshot().Pending {
				if command.Type == "encounter.activate" && command.Objective == "foundry-beacon-next-3-1" {
					replacements++
				}
			}
			if replacements != 0 {
				t.Fatal("retirement bypassed the source-offer cooldown", replacements, witness)
			}
			if retired {
				at := witness["retiredAt"]
				cooling := foundry["beaconRetired"].(map[string]any)["33"].(map[string]any)
				if cooling["dueAt"] != at.(float64)+15000 {
					t.Fatal("actual retirement did not retain its bounded refill clock", cooling)
				}
				due := cooling["dueAt"].(float64)
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "refill-clock", Type: "roi.elapsed", Data: map[string]any{
					"epoch": state["sceneEpoch"], "source": "raid-clock", "generation": float64(1),
					"sequence": due, "atUnixMilli": due,
				}}); err != nil {
					t.Fatal(err)
				}
				replacements = 0
				for _, command := range activity.game.Snapshot().Pending {
					if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "foundry-beacon-next-") {
						replacements++
					}
				}
				if replacements != 1 {
					t.Fatal("qualified retirement did not replenish one physical offer", replacements)
				}
				input(capture.Contact.After.Sequence+1, false, false, false)
				beacons = activity.game.Snapshot().State["foundry"].(map[string]any)["nativeBeacons"].(map[string]any)
				witness = beacons["9248431d:4:33"].(map[string]any)
				if witness["retiredAt"] != at || witness["retiredSequence"] != float64(capture.Contact.After.Sequence) {
					t.Fatal("a later zero renewed the original retirement witness")
				}
			}
			players, _ := state["players"].(map[string]any)
			for _, raw := range players {
				if raw.(map[string]any)["voltage"] != nil {
					t.Fatal("global beacon retirement assigned personal voltage")
				}
			}
			for _, charge := range foundry["stations"].([]any) {
				if charge != float64(0) {
					t.Fatal("global retirement charged a spinner")
				}
			}
			if state["phaseCleared"] == true || state["completed"] == true {
				t.Fatal("observing a beacon completed an encounter")
			}
		})
	}
}

func TestROIRaidFoundryPendingReofferRejectsOnlyItsUnpublishedTarget(t *testing.T) {
	activity, session := roiRaidInputFixtureWithID(t, "foundry", "native-foundry-beacon-capture-7")
	roiRaidAdmitPlayerFixture(activity, session)
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	publishFixture := func(index int, generation int32) StorySensorKey {
		key := StorySensorKey{roiRaidFoundryRegistry, 4, index}
		// Disclosed prior-publication scaffold; actual whole-write/retry is
		// covered separately by the spatial projector's transport tests.
		session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: generation,
			Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
		return key
	}
	input := func(key StorySensorKey, generation int32, sequence uint32, live bool) {
		t.Helper()
		record := StorySenseRecord{Sensor: key, State: generation, Sequence: sequence,
			Enabled: live, Words: [2]uint32{uint32(generation), 0}}
		if live {
			record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
		}
		body := carryRecoverySenseBatch(record)
		writeMSBUintBits(body, 0, 10, uint64(session.selectedCore.Load.Epoch)<<1)
		decoded, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
		if err != nil {
			t.Fatal(err)
		}
		session.selectedCore.Senses[key] = decoded.Records[0]
		roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
	}
	origin := publishFixture(33, 1)
	input(origin, 1, 1, true)
	input(origin, 1, 2, false)
	foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
	due := foundry["beaconRetired"].(map[string]any)["33"].(map[string]any)["dueAt"].(float64)
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "refill-clock", Type: "roi.elapsed", Data: map[string]any{
		"epoch": float64(1), "source": "raid-clock", "generation": float64(1), "sequence": due, "atUnixMilli": due,
	}}); err != nil {
		t.Fatal(err)
	}
	foundry = activity.game.Snapshot().State["foundry"].(map[string]any)
	target := -1
	for id, raw := range foundry["beaconOffers"].(map[string]any) {
		if raw.(map[string]any)["origin"] == float64(33) {
			var err error
			target, err = strconv.Atoi(id)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if target != 33 {
		t.Fatal("normal rearm moved the repeatable authored site", foundry)
	}
	key := origin
	input(key, 1, 3, true)
	input(key, 1, 4, false)
	source := fmt.Sprintf("9248431d:4:%d", target)
	beacons := activity.game.Snapshot().State["foundry"].(map[string]any)["nativeBeacons"].(map[string]any)
	if witness, _ := beacons[source].(map[string]any); witness["generation"] != float64(1) || witness["retiredSequence"] != float64(2) {
		t.Fatal("an unpublished offer replaced its actual prior retirement", witness)
	}
	opening := foundry["beaconOpening"].([]any)
	var sibling StorySensorKey
	for _, raw := range opening {
		if index := int(raw.(float64)); index != 33 {
			sibling = publishFixture(index, 1)
			break
		}
	}
	input(sibling, 1, 1, true)
	beacons = activity.game.Snapshot().State["foundry"].(map[string]any)["nativeBeacons"].(map[string]any)
	if witness, _ := beacons[fmt.Sprintf("9248431d:4:%d", sibling.Index)].(map[string]any); witness["hadBoundLive"] != true {
		t.Fatal("unrelated pending output blocked a current published sibling", witness)
	}
	session.conn.(*storyPartialWriteConn).fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	current, published := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ObjectInitialState)
	if !published || !current.Enabled || current.Generation <= 1 {
		t.Fatal("real receiver did not publish the replacement's fresh lifetime", current)
	}
	input(key, 1, 5, true)
	input(key, current.Generation, 1, true)
	input(key, current.Generation, 2, false)
	beacons = activity.game.Snapshot().State["foundry"].(map[string]any)["nativeBeacons"].(map[string]any)
	witness, _ := beacons[source].(map[string]any)
	if witness["generation"] != float64(current.Generation) || witness["retiredSequence"] != float64(2) {
		t.Fatal("newly published current lifetime could not retire independently", witness)
	}
}
