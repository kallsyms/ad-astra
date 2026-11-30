package bap

import (
	"os"
	"testing"
)

func TestObjectInteractionRequiresExplicitNativeState(t *testing.T) {
	t.Parallel()
	// Hardware PS3 June16 Restoration frame2637/context147: the completed
	// ship scan, from captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl.
	body, err := os.ReadFile("testdata/interaction-object-sense.bin")
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal("native interaction fixture", err)
	}
	record := update.Records[0]
	state, ok := record.ObjectState()
	if !ok {
		t.Fatal("native interaction is not an object")
	}
	interaction, present := state.Interaction()
	if !present || !interaction.Active || interaction.Revision != 0 {
		t.Fatal("native interaction lost active state or revision", interaction)
	}
	authority := ObjectInitialState{Enabled: true, Generation: state.Generation}
	_, event, accepted := authoredStrikeSenseData(record, authority)
	if !accepted || event["interactionActive"] != true || event["interactionRevision"] != int32(0) {
		t.Fatal("shared strike input omitted native interaction", event)
	}
	for _, values := range [][]StoryValue{
		nil,
		{{Schema: 0xffffffff}},
		{{Schema: 0x80802021, Bool: true}},
		{{Schema: 0x80802021, Integers: []int32{0, 1}}},
		{{Schema: 0x80802021, Integers: []int32{0}}, {Schema: 0x80802021, Integers: []int32{1}}},
	} {
		record.Values = values
		_, event, accepted := authoredStrikeSenseData(record, authority)
		if !accepted {
			t.Fatal("omitted interaction erased an otherwise valid object observation")
		}
		if _, present := event["interactionActive"]; present {
			t.Fatal("absent or malformed interaction became a reported false", event)
		}
	}
	record.Values = []StoryValue{{Schema: 0x80802021, Bool: false, Integers: []int32{7}}}
	_, event, accepted = authoredStrikeSenseData(record, authority)
	if !accepted || event["interactionActive"] != false || event["interactionRevision"] != int32(7) {
		t.Fatal("explicit inactive revision was confused with omission", event)
	}
	authority.Generation++
	if _, _, accepted := authoredStrikeSenseData(record, authority); accepted {
		t.Fatal("old object generation supplied an interaction to a replacement")
	}
}

func TestObjectDeathRequiresRequestedBoundEntityProof(t *testing.T) {
	t.Parallel()
	bound := StoryValue{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: 42}}
	for _, trial := range []struct {
		name      string
		values    []StoryValue
		live      bool
		requested bool
		dead      bool
	}{
		{name: "missing entity has no value", requested: true},
		{name: "live bound entity is not dead", requested: true, live: true, values: []StoryValue{bound}},
		{name: "bound dead entity", requested: true, dead: true, values: []StoryValue{bound}},
		{name: "detached bound dead entity", requested: true, dead: true, values: []StoryValue{
			{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}},
		}},
		{name: "unsolicited value is not death evidence", values: []StoryValue{bound}},
		{name: "schema without payload", requested: true, values: []StoryValue{{Schema: 0x80800478}}},
		{name: "duplicate value is ambiguous", requested: true, values: []StoryValue{bound, bound}},
		{name: "mixed value representation", requested: true, values: []StoryValue{{Schema: 0x80800478, BoundEntity: bound.BoundEntity, Integers: []int32{1}}}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			authority := ObjectInitialState{Enabled: true, Generation: 3}
			if trial.requested {
				authority.Arguments = []ObjectInitialArgument{{ReportBoundEntity: true}}
			}
			record := StorySenseRecord{Sensor: StorySensorKey{1, 4, 2}, State: 3, Enabled: trial.live, Values: trial.values, Sequence: 7}
			_, event, accepted := authoredStrikeSenseData(record, authority)
			if !accepted || (event["boundDead"] == true) != trial.dead {
				t.Fatal("incorrect destruction witness", event, accepted)
			}
			authority.Generation++
			if _, _, accepted := authoredStrikeSenseData(record, authority); accepted {
				t.Fatal("replaced object's destruction accepted")
			}
		})
	}
}
