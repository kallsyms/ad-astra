package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

type moonMarsIdentityResource struct {
	Tag   string `json:"tag"`
	Spans []struct {
		Offset string `json:"offset"`
		Hex    string `json:"hex"`
	} `json:"spans"`
}

type moonMarsIdentityActor struct {
	Squad          string `json:"squad_definition"`
	Member         string `json:"member_name_hash"`
	Component      string `json:"ai_component"`
	Interface      string `json:"ai_interface"`
	InterfaceField string `json:"ai_interface_field_offset"`
	Initializers   []struct {
		Tier   int    `json:"tier"`
		Offset string `json:"initializer_offset"`
	} `json:"placed_initializers"`
}

func loadMoonMarsIdentityFixture(t *testing.T, name string, value any) {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		t.Fatal(err)
	}
}

func moonMarsFixtureWord(t *testing.T, resources []moonMarsIdentityResource, tag string, offset uint64) uint32 {
	t.Helper()
	for _, resource := range resources {
		if resource.Tag != tag {
			continue
		}
		for _, span := range resource.Spans {
			start, err := strconv.ParseUint(span.Offset, 16, 64)
			if err != nil {
				t.Fatal(err)
			}
			data, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			if offset >= start && offset+4 <= start+uint64(len(data)) {
				return binary.BigEndian.Uint32(data[offset-start : offset-start+4])
			}
		}
	}
	t.Fatalf("missing independently retained word %s+%x", tag, offset)
	return 0
}

// Native 0021f284 resolves initializer+10, then the report builder carries
// that value to C12 actor+04. All three authored tiers independently preserve
// the Cyclops, Necromancer and Goliath fallbacks and the Mind's explicit override.
func TestMoonMarsCombatantIdentityFromNativeBytes(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Cyclops     moonMarsIdentityActor      `json:"cyclops"`
		Mind        moonMarsIdentityActor      `json:"undying_mind"`
		Necromancer moonMarsIdentityActor      `json:"taken_necromancer"`
		Goliath     moonMarsIdentityActor      `json:"cerberus_goliath"`
		Resources   []moonMarsIdentityResource `json:"resources"`
	}
	loadMoonMarsIdentityFixture(t, "cyclops-combatant-identity.json", &fixture)
	for _, test := range []struct {
		id     string
		source moonMarsIdentityActor
	}{
		{"cyclops", fixture.Cyclops},
		{"undying-mind", fixture.Mind},
		{"necromancer", fixture.Necromancer},
		{"goliath", fixture.Goliath},
	} {
		t.Run(test.id, func(t *testing.T) {
			interfaceField, err := strconv.ParseUint(test.source.InterfaceField, 16, 64)
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("%08x", moonMarsFixtureWord(t, fixture.Resources, test.source.Component, interfaceField)) != test.source.Interface {
				t.Fatal("component does not select the retained AI interface")
			}
			if len(test.source.Initializers) != 3 {
				t.Fatal("fixture lost an authored tier")
			}
			for tier, initializer := range test.source.Initializers {
				if initializer.Tier != tier {
					t.Fatal("fixture tier order changed")
				}
				offset, err := strconv.ParseUint(initializer.Offset, 16, 64)
				if err != nil {
					t.Fatal(err)
				}
				name := moonMarsFixtureWord(t, fixture.Resources, test.source.Squad, offset+0x10)
				if name == EmptyDefinitionHash {
					name = moonMarsFixtureWord(t, fixture.Resources, test.source.Interface, 4)
				}
				if test.id == "goliath" {
					for _, actor := range cerberusFixedActors {
						if actor.ID == test.id && (actor.Combatant != name || fmt.Sprintf("%08x", actor.Member) != test.source.Member) {
							t.Fatal("Goliath factory differs from native AI identity/member", actor)
						}
					}
					assertMoonMarsResolvedIdentity(t, cerberusSpec(), 80, test.id, name, test.source.Member)
					continue
				}
				policies := []undyingMindPolicy{ordinaryUndyingMindPolicy(), takenUndyingMindPolicy(false)}
				if test.id == "necromancer" {
					policies = policies[1:]
				}
				for _, policy := range policies {
					found := false
					for _, actor := range policy.fixedActors() {
						if actor.ID != test.id {
							continue
						}
						found = true
						if actor.Combatant != name || fmt.Sprintf("%08x", actor.Member) != test.source.Member {
							t.Fatalf("%s tier%d binds combatant/member %08x/%08x; native bytes resolve %08x/%s",
								policy.catalog, tier, actor.Combatant, actor.Member, name, test.source.Member)
						}
					}
					if !found {
						t.Fatal("factory omitted the fixed actor")
					}
					sceneIndex := int32(200)
					if test.id == "undying-mind" {
						sceneIndex = 88
					}
					assertMoonMarsResolvedIdentity(t, policy.spec(), sceneIndex, test.id, name, test.source.Member)
				}
			}
		})
	}
}

func assertMoonMarsResolvedIdentity(t *testing.T, spec authoredStrikeSpec, sceneIndex int32, id string, combatant uint32, member string) {
	t.Helper()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, binding := range scenes[sceneIndex].bindings {
		if binding.ID != id {
			continue
		}
		if binding.Family != 2 || binding.CombatantHash != combatant || !binding.RequireDeathWitness || fmt.Sprintf("%08x", binding.MemberNameHash) != member {
			t.Fatalf("%s/%s resolved a different native terminal binding: %+v", spec.Catalog, id, binding)
		}
		return
	}
	t.Fatalf("%s/%s has no resolved actor binding", spec.Catalog, id)
}

// Exercise the actual factory's resolved controller with a captured C12 actor
// identity. This deliberately does not classify tag2279 or accept retired zero.
func TestUndyingMindCyclopsCapturedIdentityRoutesToOwnedActor(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261008-strike-trials/undying-cyclops-terminal-getters.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frames []struct {
			Kind SelectedAccountKind `json:"request_kind"`
			Body string              `json:"request_body_hex"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var report CombatIncident
	incidents := 0
	for _, frame := range fixture.Frames {
		if frame.Kind != SAIncident {
			continue
		}
		body, err := hex.DecodeString(frame.Body)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		report, err = DecodeCombatIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		incidents++
	}
	if incidents != 1 || report.Victim.Identity.CombatantNameHash == nil {
		t.Fatal("fixture does not retain the one captured final report")
	}
	if report.Victim.Unknown10 == nil || *report.Victim.Unknown10 != 0xbffbe674 {
		t.Fatal("captured native report lost the authored fixed member")
	}
	for _, policy := range []undyingMindPolicy{ordinaryUndyingMindPolicy(), takenUndyingMindPolicy(false)} {
		scenes, err := policy.spec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		scene := scenes[200]
		authority := map[StorySensorKey]missionSensorState{}
		for key, binding := range scene.bindings {
			if binding.ID == "cyclops" {
				authority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7))}
			}
		}
		binding, generation, found := authoredStrikeReportedActor(scene, authority, report.Victim)
		if !found || binding.ID != "cyclops" || generation != 7 || !binding.RequireDeathWitness || binding.MemberNameHash != *report.Victim.Unknown10 {
			t.Fatalf("%s lost native combatant admission: %+v generation=%d found=%v", policy.catalog, binding, generation, found)
		}
		for _, unrelated := range []uint32{0x19dc003e, 0xbffbe674, 0x26296136} {
			victim := report.Victim
			victim.Identity.CombatantNameHash = &unrelated
			if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
				t.Fatalf("%s admitted placement/member/secondary AI identity %08x", policy.catalog, unrelated)
			}
		}
		otherMember := *report.Victim.Unknown10 + 1
		victim := report.Victim
		victim.Unknown10 = &otherMember
		if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
			t.Fatal("another authored member admitted the captured combatant identity")
		}
		for key, state := range authority {
			actor := state.(ActorSensorState)
			actor.Enabled = false
			authority[key] = actor
		}
		if _, _, found := authoredStrikeReportedActor(scene, authority, report.Victim); found {
			t.Fatal("disabled actor admitted a terminal identity")
		}
	}
}
