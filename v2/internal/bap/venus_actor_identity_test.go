package bap

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestVenusTerminalActorsMatchNativeC12Initializer(t *testing.T) {
	t.Parallel()
	// Independent manifest-gated package extraction, joined to the native
	// constructor and C12 producer in cyclops-combatant-identity.json.
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/fixed-actor-identity-initializers.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ControllerSources []struct {
			Catalog string `json:"catalog"`
			Members []struct {
				Placements []struct {
					Tier              int      `json:"tier"`
					InitializerSchema string   `json:"initializer_schema"`
					Hashes            []string `json:"hashes_c_10_14_18_1c"`
				} `json:"placements"`
			} `json:"members"`
		} `json:"controller_sources"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, spec := range []authoredStrikeSpec{
		nexusSpec(), wintersRunSpec(), wintersRunTakenSpec(), echoChamberSpec(),
	} {
		t.Run(spec.Catalog, func(t *testing.T) {
			scenes, err := spec.resolve()
			if err != nil {
				t.Fatal(err)
			}
			var scene resolvedStrikeScene
			var actor resolvedStrikeBinding
			actors := 0
			for _, candidateScene := range scenes {
				for _, candidate := range candidateScene.bindings {
					if candidate.Family == 2 && candidate.CombatantHash != 0 {
						scene, actor = candidateScene, candidate
						actors++
					}
				}
			}
			if actors != 1 || !actor.RequireDeathWitness {
				t.Fatalf("expected one fixed terminal actor with a death witness, got %d", actors)
			}
			parseHash := func(text string) uint32 {
				t.Helper()
				value, err := strconv.ParseUint(text, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				return uint32(value)
			}
			authority := map[StorySensorKey]missionSensorState{
				actor.key: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(4))},
			}
			tiers := make(map[int]bool)
			controllers := 0
			for _, controller := range fixture.ControllerSources {
				if controller.Catalog != spec.Catalog {
					continue
				}
				controllers++
				for _, member := range controller.Members {
					for _, placement := range member.Placements {
						if placement.InitializerSchema != "80801333" || len(placement.Hashes) != 5 || tiers[placement.Tier] {
							t.Fatal("invalid or duplicate native initializer tier")
						}
						tiers[placement.Tier] = true
						// +10 reaches actor runtime+38 and C12 actor+04. The
						// adjacent +14 is a different authored identity.
						terminalHash := parseHash(placement.Hashes[1])
						adjacentHash := parseHash(placement.Hashes[2])
						if actor.CombatantHash != terminalHash {
							t.Errorf("tier %d binding %08x, native C12 %08x", placement.Tier, actor.CombatantHash, terminalHash)
						}
						victim := CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &terminalHash}, Unknown10: &actor.MemberNameHash}
						matched, generation, found := authoredStrikeReportedActor(scene, authority, victim)
						if !found || matched.ID != actor.ID || generation != 4 || !matched.RequireDeathWitness {
							t.Fatal("native C12 identity did not resolve to the current terminal actor")
						}
						if adjacentHash == terminalHash {
							t.Fatal("fixture does not distinguish the adjacent identity")
						}
						victim.Identity.CombatantNameHash = &adjacentHash
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("adjacent initializer +14 was accepted as a terminal incident")
						}
						victim.Identity.CombatantNameHash = &terminalHash
						victim.Unknown10 = nil
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("terminal report without its fixed actor member was accepted")
						}
						wrongMember := actor.MemberNameHash ^ 1
						victim.Unknown10 = &wrongMember
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("terminal report for another fixed actor member was accepted")
						}
					}
				}
			}
			if controllers != 1 || len(tiers) != 3 || !tiers[0] || !tiers[1] || !tiers[2] {
				t.Fatal("native fixture must cover all three authored tiers")
			}
		})
	}
}
