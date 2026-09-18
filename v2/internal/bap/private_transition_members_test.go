package bap

import (
	"bytes"
	"testing"
)

func privateReadyMembersForTest(t *testing.T, kind string) (privateTransitionSpec, lunarTransition, []byte) {
	t.Helper()
	s := &Session{activity: &activityInstance{kind: kind}}
	spec := s.privateTransitionSpec()
	source := map[string]int32{"restoration": 56, "dark-within": 48, "warmind": 88}[kind]
	h := lunarTransition{mothyardsHandoff: mothyardsHandoff{
		requested: &worldReference{bubbleReference: bubbleReference{Ordinal: int32(spec.Index), Index: int32(spec.Index), Hash: spec.Hash, Kind: 0}},
		current:   &worldReference{bubbleReference: bubbleReference{Ordinal: source, Index: source, Kind: 1}},
	}}
	f := loadSelectedAccountBurstFixtureForTest(t, spec.Prefix+"primary-ready")
	for _, row := range f.Responses {
		if row.RowKind == SAReplicateMembership {
			m, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("native ready membership did not decode")
			}
			if len(m.Members) > 0 {
				return spec, h, row.Body
			}
		}
	}
	t.Fatal("native primary-ready member table absent")
	return spec, h, nil
}

func TestPrivateReadyMembersUseLiveGeneration(t *testing.T) {
	for _, kind := range []string{"restoration", "dark-within", "warmind"} {
		t.Run(kind, func(t *testing.T) {
			spec, h, body := privateReadyMembersForTest(t, kind)
			original := append([]byte(nil), body...)
			native, ok := decodeTowerMembership(body)
			if !ok || native.Slots[0].Authority == nil || native.Slots[0].Authority.Flags != nil {
				t.Fatal("expected state-only native ready authority")
			}
			for _, generation := range []byte{0, 3, 5, 37, 255} {
				h.flags = &generation
				out := rewritePrivateTransitionMembers(body, spec, h)
				want, ok := decodeTowerMembership(body)
				if !ok {
					t.Fatal("native decode")
				}
				destinations, sources := 0, 0
				for i := range want.Members {
					v := &want.Members[i]
					switch {
					case v.Group == 0 && v.Index == int32(spec.Index) && v.Kind == 0:
						destinations++
						v.GroupStates[0] = generation
					case v.Group == 0 && v.Index == h.current.Index && v.Kind == 1:
						sources++
						v.GroupStates[0] = generation
					}
				}
				if destinations != 1 || sources != 1 {
					t.Fatalf("native roster destination=%d source=%d", destinations, sources)
				}
				if !bytes.Equal(out, want.marshal()) {
					t.Fatalf("generation%d changed unrelated native fields", generation)
				}
				if !bytes.Equal(body, original) {
					t.Fatal("mutated fixture")
				}
				if !bytes.Equal(out, rewritePrivateTransitionMembers(out, spec, h)) {
					t.Fatal("not idempotent")
				}
			}
		})
	}
}

func TestPrivateReadyMembersPreserveUnrelatedGroups(t *testing.T) {
	spec, h, body := privateReadyMembersForTest(t, "warmind")
	generation := byte(37)
	h.flags = &generation
	m, _ := decodeTowerMembership(body)
	// Another group can have an entry for the same destination. Neither that
	// entry nor any other group's generation within our entry belongs to us.
	m.Members[2] = m.Members[0]
	m.Members[2].Group = 1
	m.Members[3] = m.Members[1]
	m.Members[3].Index = 48
	m.Members[0].GroupStates[1] = 91
	m.Members[1].GroupStates[1] = 92
	in := m.marshal()
	out := rewritePrivateTransitionMembers(in, spec, h)
	m.Members[0].GroupStates[0] = generation
	m.Members[1].GroupStates[0] = generation
	if !bytes.Equal(out, m.marshal()) {
		t.Fatal("rewrote unrelated member or group")
	}
}

func TestPrivateReadyMembersRequireOwnedTransitionAndTable(t *testing.T) {
	spec, h, body := privateReadyMembersForTest(t, "warmind")
	generation := byte(37)
	h.flags = &generation
	for _, name := range []string{"no-flags", "no-request", "wrong-request", "crossed", "no-spec", "no-members", "no-destination", "other-group", "multiple-groups", "truncated", "nonzero-padding"} {
		t.Run(name, func(t *testing.T) {
			local, transition, in := spec, h, append([]byte(nil), body...)
			m, _ := decodeTowerMembership(in)
			switch name {
			case "no-flags":
				transition.flags = nil
			case "no-request":
				transition.requested = nil
			case "wrong-request":
				r := *h.requested
				r.Hash++
				transition.requested = &r
			case "crossed":
				transition.crossed = true
			case "no-spec":
				local = privateTransitionSpec{}
			case "no-members":
				m.Members = nil
				in = m.marshal()
			case "no-destination":
				m.Members[0].Index = 64
				in = m.marshal()
			case "other-group":
				m.Members[0].Group = 1
				in = m.marshal()
			case "multiple-groups":
				m.Groups = 2
				in = m.marshal()
			case "truncated":
				in = in[:len(in)-1]
			case "nonzero-padding":
				in = append(in, 1)
			}
			if !bytes.Equal(in, rewritePrivateTransitionMembers(in, local, transition)) {
				t.Fatal("changed ineligible membership")
			}
		})
	}
	// An absent retained source must not cause a guessed public member rewrite.
	h.current = nil
	m, _ := decodeTowerMembership(body)
	m.Members[0].GroupStates[0] = generation
	if !bytes.Equal(rewritePrivateTransitionMembers(body, spec, h), m.marshal()) {
		t.Fatal("inferred missing source")
	}
}

func TestPrivateReadyMembersPreserveSparseSourceFixtures(t *testing.T) {
	for _, kind := range []string{"restoration", "dark-within", "warmind"} {
		spec, h, _ := privateReadyMembersForTest(t, kind)
		generation := byte(37)
		h.flags = &generation
		for _, role := range []string{"source-ready"} {
			f := loadSelectedAccountBurstFixtureForTest(t, spec.Prefix+role)
			checked := 0
			for _, row := range f.Responses {
				if row.RowKind != SAReplicateMembership {
					continue
				}
				checked++
				if !bytes.Equal(row.Body, rewritePrivateTransitionMembers(row.Body, spec, h)) {
					t.Fatalf("rewrote sparse %s%s", spec.Prefix, role)
				}
			}
			if checked == 0 {
				t.Fatal("no membership fixture checked")
			}
		}
	}
}
