package bap

import "testing"

func TestObjectCaptureSenseRequiresCurrentPublishedRequest(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		mutate func(*ObjectSenseState, *ObjectInitialState)
	}{
		{"disabled authority", func(_ *ObjectSenseState, authority *ObjectInitialState) { authority.Enabled = false }},
		{"unallocated generation", func(state *ObjectSenseState, authority *ObjectInitialState) {
			state.Generation, authority.Generation = 0, 0
		}},
		{"old generation", func(state *ObjectSenseState, _ *ObjectInitialState) { state.Generation-- }},
		{"missing entity", func(state *ObjectSenseState, _ *ObjectInitialState) { state.HasLiveEntity = false }},
		{"missing response", func(state *ObjectSenseState, _ *ObjectInitialState) { state.Values = nil }},
		{"duplicate response", func(state *ObjectSenseState, _ *ObjectInitialState) {
			state.Values = append(state.Values, state.Values[0])
		}},
		{"missing request", func(_ *ObjectSenseState, authority *ObjectInitialState) { authority.Arguments = nil }},
		{"duplicate request", func(_ *ObjectSenseState, authority *ObjectInitialState) {
			authority.Arguments = append(authority.Arguments, authority.Arguments[0])
		}},
		{"stale reset revision", func(state *ObjectSenseState, _ *ObjectInitialState) { state.Values[0].Integers[1]-- }},
		{"stale owner reset revision", func(state *ObjectSenseState, _ *ObjectInitialState) { state.Values[0].Integers[2]-- }},
		{"different held reset", func(state *ObjectSenseState, _ *ObjectInitialState) { state.Values[0].Bool = false }},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := ObjectSenseState{Generation: 9, HasLiveEntity: true,
				Values: []StoryValue{{Schema: 0x8080244d, Bool: true, Integers: []int32{-2, 3, 5}}}}
			authority := ObjectInitialState{Generation: 9, Enabled: true,
				Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Revision: 7, ResetRevision: 3, HoldReset: true, Unknown0C: 5}}}}
			if sense, argument, accepted := qualifiedObjectCapture(state, authority); !accepted ||
				sense.OwnerTeam != -2 || !sense.HoldReset || argument.Revision != 7 {
				t.Fatal("matching current request was not accepted", sense, argument, accepted)
			}
			test.mutate(&state, &authority)
			if _, _, accepted := qualifiedObjectCapture(state, authority); accepted {
				t.Fatal("unqualified capture response was accepted")
			}
		})
	}
}
