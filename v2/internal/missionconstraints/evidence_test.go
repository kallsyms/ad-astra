package missionconstraints_test

import (
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/missionconstraints"
)

func readFixture(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", path))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatal(err)
	}
}

func TestEchoConstraintComposesOriginalSparseFeedback(t *testing.T) {
	var boundaries struct {
		Echo struct {
			Bodies map[string]struct {
				Frame int    `json:"frame"`
				Side  string `json:"side"`
				Hex   string `json:"complete_inner_body_hex"`
			} `json:"complete_inner_bodies"`
		} `json:"echo"`
	}
	readFixture(t, "v2/internal/missionconstraints/testdata/reviewed-boundaries.json", &boundaries)
	byFrame := map[int][]bap.StorySenseRecord{}
	for _, capture := range boundaries.Echo.Bodies {
		body, err := hex.DecodeString(capture.Hex)
		if err != nil {
			t.Fatal("decode paired feedback bytes:", capture.Frame, err)
		}
		if capture.Side != "client" {
			continue
		}
		update, err := bap.DecodeStorySense(body)
		if err != nil {
			t.Fatal("actual serving decoder refused original feedback", capture.Frame, err)
		}
		byFrame[capture.Frame] = update.Records
	}
	// The two endpoint frames omit revision; their independently preserved
	// earlier ACKs must survive sparse merging within the same lifetime.
	acks := map[int]uint64{}
	endpoints := map[int]float32{}
	for _, frame := range []int{901, 902, 1644, 1645} {
		for _, record := range byFrame[frame] {
			if record.Sensor.Key != 0x9a907e17 || record.Sensor.Variant != 22 || (record.Sensor.Index != 45 && record.Sensor.Index != 46) {
				continue
			}
			if value, present := record.NativeFields[1]; present {
				acks[record.Sensor.Index] = value - 0x80000000
			}
			if frame >= 1644 {
				if _, present := record.NativeFields[1]; present {
					t.Fatal("sparse endpoint unexpectedly supplied a new ACK", frame)
				}
				endpoints[record.Sensor.Index] = math.Float32frombits(uint32(record.NativeFields[0]))
			}
		}
	}
	if acks[45] != 2 || acks[46] != 2 || endpoints[45] != 1 || endpoints[46] != 0 {
		t.Fatal("original pair does not independently establish joint own-revision barrier", acks, endpoints)
	}
	models, err := missionconstraints.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var model missionconstraints.Model
	for _, candidate := range models {
		if candidate.Activity == "echo-chamber" {
			model = candidate
		}
	}
	external := "v2/internal/missionconstraints/testdata/reviewed-boundaries.json"
	state := missionconstraints.State{}
	fact := func(value any) missionconstraints.Fact {
		return missionconstraints.Fact{Value: value, Tier: missionconstraints.Proven, Evidence: []string{external}}
	}
	state["scene.source-owned"] = fact(true)
	for name, index := range map[string]int{"south": 45, "north": 46} {
		prefix := "wall." + name + "."
		state[prefix+"allocated"] = fact(true)
		state[prefix+"report-generation"] = fact(1)
		state[prefix+"current-generation"] = fact(1)
		state[prefix+"applied-revision"] = fact(acks[index])
		state[prefix+"command-revision"] = fact(2)
		state[prefix+"endpoint"] = fact(endpoints[index])
	}
	if result := model.Evaluate("echo-chamber:renew-walls", state); result.Disposition != missionconstraints.Unresolved {
		t.Fatal("F22 endpoint source was promoted to unknown F4 generation binding", result)
	}
	// Qualify the recorded ACK/endpoint barrier by itself. Full renewal still
	// needs separate current F4 allocation/report-generation provenance.
	barrier := missionconstraints.Action{ID: "recorded-joint-barrier", Kind: "endpoint-barrier", Evidence: model.Actions[0].Evidence,
		Requires: []missionconstraints.Requirement{
			{Fact: "wall.south.applied-revision", Predicate: "same", Other: "wall.south.command-revision", Why: "south own revision"},
			{Fact: "wall.north.applied-revision", Predicate: "same", Other: "wall.north.command-revision", Why: "north own revision"},
			{Fact: "wall.south.endpoint", Predicate: "equals", Value: 1, Why: "south endpoint"},
			{Fact: "wall.north.endpoint", Predicate: "equals", Value: 0, Why: "north endpoint"},
		}}
	if result := missionconstraints.Evaluate(barrier, model.QualifyState(state)); result.Disposition != missionconstraints.Allowed {
		t.Fatal("joint original barrier refused", result)
	}
	delete(state, "wall.north.applied-revision")
	if result := missionconstraints.Evaluate(barrier, model.QualifyState(state)); result.Disposition != missionconstraints.Unresolved {
		t.Fatal("single-wall/omitted-ACK negative was not unresolved", result)
	}
}

func TestPickupConstraintIdentityMatchesOriginalAdapterDecode(t *testing.T) {
	var fixture struct {
		Frame struct {
			Hex string `json:"inner_hex"`
		} `json:"frame"`
	}
	readFixture(t, "v2/internal/bap/testdata/authored-loot-pickup.json", &fixture)
	body, err := hex.DecodeString(fixture.Frame.Hex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := bap.DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	pickup, err := bap.DecodeLootPickupIncident(incident)
	if err != nil || pickup.Target != 0xda728072 || pickup.Header.Serial != 0x0aefecb1 || pickup.MapBubble != 0 {
		t.Fatal("independent original pickup identity no longer matches the source contract", pickup, err)
	}
	if _, err := bap.DecodeCollectibleIncident(incident); err == nil {
		t.Fatal("source-bound drop consume became a generic inventory collectible")
	}
}
