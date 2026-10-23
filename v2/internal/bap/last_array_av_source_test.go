package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
)

func TestLastArrayAVPositiveDemandAndRoutingMatchIndependentOriginalWords(t *testing.T) {
	data, err := os.ReadFile("testdata/last-array-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Capture string `json:"source_capture_sha256"`
		Groups  []struct {
			Index         int
			Name          string
			Desired       []int16
			SelectorRaw   int32 `json:"selector_raw"`
			AttachmentRaw int32 `json:"attachment_raw"`
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if source.Capture != "b765d8e7d40af5b03039808da617b5117d952712ee64072533152b86b7727b4b" || len(source.Groups) != 22 {
		t.Fatal("independent complete positive private demand scope changed")
	}
	groups := map[string]missionEncounterGroup{}
	for _, collection := range []map[string]missionEncounter{lastArrayEncounters, lastArrayRouteEncounters} {
		for _, encounter := range collection {
			for _, group := range encounter.Groups {
				groups[group.Name] = group
			}
		}
	}
	for _, group := range lastArrayPressureEncounter.Groups {
		groups[group.Name] = group
	}
	for _, expected := range source.Groups {
		group, found := groups[expected.Name]
		if !found || !slices.Equal(group.Counts, expected.Desired) || group.Selector != expected.SelectorRaw-1 || group.Attachment != expected.AttachmentRaw-1 {
			t.Fatal("capture-positive demand or typed routing differs", expected, group)
		}
		key, err := (storySensorCommand{Registry: lastArrayRoom, Family: 1, Name: group.Name}).sensorKey("last-array")
		if err != nil || key.Index != expected.Index {
			t.Fatal("source-qualified identity changed", key, err)
		}
	}
}

func TestLastArrayAVFixedActorsMatchIndependentPlacementAndOriginalEnable(t *testing.T) {
	data, err := os.ReadFile("testdata/last-array-av-fixed-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Capture string `json:"capture_sha256"`
		Actors  []struct {
			Index, Root int
			Config      string
			Parent      int    `json:"parent_index"`
			Squad       string `json:"squad_definition"`
			Tiers       []struct {
				Entity, Component, Interface, Combatant string
				ComponentRow                            int `json:"entity_component_row"`
				InterfaceOffset                         int `json:"interface_field_offset"`
				Initializer                             int `json:"initializer_offset"`
			}
		} `json:"ground_actors"`
		Enables []struct {
			Actor           int
			Raw             string `json:"raw_hex"`
			Bits            int
			ParentAuthority struct {
				Selector   int32 `json:"selector_raw"`
				Attachment int32 `json:"attachment_raw"`
			} `json:"parent_authority"`
		} `json:"first_enables"`
		Positive []int `json:"positive_actors"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	// Read source blobs separately so raw-source field names stay explicit.
	var rawSource struct {
		Resources []struct {
			Tag, SHA256 string
			Raw         string `json:"raw_hex"`
		}
	}
	if err := json.Unmarshal(data, &rawSource); err != nil {
		t.Fatal(err)
	}
	resources := map[string][]byte{}
	for _, resource := range rawSource.Resources {
		blob, err := hex.DecodeString(resource.Raw)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != resource.SHA256 {
			t.Fatal("fixed source hash changed", resource.Tag, err)
		}
		resources[resource.Tag] = blob
	}
	word := func(value string) uint32 {
		n, err := strconv.ParseUint(value, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		return uint32(n)
	}
	if source.Capture != "b765d8e7d40af5b03039808da617b5117d952712ee64072533152b86b7727b4b" || len(source.Actors) != 4 || !slices.Equal(source.Positive, []int{14, 33, 35, 37, 60, 62, 64, 66}) {
		t.Fatal("complete private fixed-actor scope changed")
	}
	for _, expected := range source.Actors {
		var actor *lastArrayFixedActor
		for index := range lastArrayFixedActors {
			if lastArrayFixedActors[index].Index == expected.Index {
				actor = &lastArrayFixedActors[index]
			}
		}
		if actor == nil || actor.ParentIndex != expected.Parent || len(expected.Tiers) != 3 {
			t.Fatal("unjoined fixed actor", expected.Index)
		}
		blob := resources[expected.Config]
		if lastArrayRawWord(t, blob, expected.Root+0x34) != actor.Member || lastArrayRawWord(t, blob, expected.Root+0x44) != lastArrayRoom || lastArrayRawWord(t, blob, expected.Root+0x48) != uint32(1<<24|actor.ParentIndex) {
			t.Fatal("fixed member/parent source differs", actor.Index)
		}
		for _, tier := range expected.Tiers {
			if lastArrayRawWord(t, resources[tier.Entity], tier.ComponentRow) != word(tier.Component) || lastArrayRawWord(t, resources[tier.Component], tier.InterfaceOffset) != word(tier.Interface) {
				t.Fatal("AI component/interface join differs", actor.Index)
			}
			combatant := lastArrayRawWord(t, resources[expected.Squad], tier.Initializer+0x10)
			if combatant == 0x811c9dc5 {
				combatant = lastArrayRawWord(t, resources[tier.Interface], 4)
			}
			if combatant != actor.Combatant || combatant != word(tier.Combatant) {
				t.Fatal("member label substituted for combatant", actor.Index)
			}
		}
		found := false
		for _, enable := range source.Enables {
			if enable.Actor == actor.Index {
				if enable.ParentAuthority.Selector-1 != actor.Selector || enable.ParentAuthority.Attachment-1 != actor.Attachment {
					t.Fatal("first captured routing changed", actor.Index)
				}
				blob, err := hex.DecodeString(enable.Raw)
				if err != nil {
					t.Fatal(err)
				}
				generation := lastArrayAVAssertActorRecord(t, initialSensorRecord{Data: blob, Bits: enable.Bits}, *actor)
				if generation != 1 {
					t.Fatal("original first allocation changed", generation)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("missing independent original enable", actor.Index)
		}
	}
}

func TestLastArrayAVMonitorsRetainExactIndependentVolumeBindings(t *testing.T) {
	data, err := os.ReadFile("testdata/last-array-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Monitors []struct {
			Key               string
			Index             int
			Name, Tag, SHA256 string
			Raw               string `json:"raw_hex"`
			VolumeOffset      int    `json:"volume_reference_offset"`
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Monitors) != len(lastArrayMonitors) {
		t.Fatal("source monitor scope changed")
	}
	for _, binding := range lastArrayMonitors {
		found := false
		for _, expected := range source.Monitors {
			if expected.Key != fmt.Sprintf("%08x", binding.Registry) || expected.Index != binding.Index {
				continue
			}
			blob, err := hex.DecodeString(expected.Raw)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != expected.SHA256 {
				t.Fatal("independent raw monitor changed", expected.Tag, err)
			}
			root := int(lastArrayRawWord(t, blob, 12)) + 12
			if expected.Name != binding.Name || lastArrayRawWord(t, blob, root-4) != 0x808005b9 ||
				lastArrayRawWord(t, blob, root+0x24) != binding.Registry || lastArrayRawWord(t, blob, root+0x28) != uint32(28<<24|binding.Index) ||
				expected.VolumeOffset != root+0x44 || lastArrayRawWord(t, blob, expected.VolumeOffset) != binding.Registry || lastArrayRawWord(t, blob, expected.VolumeOffset+4)>>24 != 58 {
				t.Fatal("monitor producer no longer names exact installed local F58", binding)
			}
			found = true
		}
		if !found {
			t.Fatal("unqualified monitor producer", binding)
		}
	}
}

func TestLastArrayAVOriginalStartupLifetimeRetainsInsertionUncertainty(t *testing.T) {
	source := loadRetailPresentationSegment(t, "last-array-av-runtime.json", "last-array-av-full-flow")
	checked := 0
	for _, output := range source.OriginalOutputs {
		if output.FrameOrder != 11677 && output.FrameOrder != 11949 {
			continue
		}
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
				continue
			}
			state, err := readActivityLifetimeRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			if state.PhaseIndex != 0 || state.PhaseHash != authoredNameHash("cosmo_m4_phase00_array") {
				t.Fatal("original startup became another mission checkpoint phase", state)
			}
			t.Logf("LAST_ARRAY_ORIGINAL_STARTUP frame=%d phase=%d map=%d spawnSlice=%d spawn=%08x", output.FrameOrder, state.Phase, state.MapBubble, state.SpawnOverrideSlice, state.SpawnPointName)
			checked++
		}
	}
	if checked != 2 {
		t.Fatal("bounded original initial/Playing lifetimes omitted", checked)
	}
}
