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

func TestDreadnaughtFixedTerminalIdentityMatchesNativeInitializers(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/fixed-actor-identity-initializers.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Controllers []struct {
			Catalog  string
			Registry string
			Squad    string `json:"squad_name"`
			Members  []struct {
				NameHash   string `json:"member_name_hash"`
				Placements []struct {
					Tier   int
					Schema string   `json:"initializer_schema"`
					Hashes []string `json:"hashes_c_10_14_18_1c"`
				}
			}
		} `json:"controller_sources"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, target := range []struct {
		catalog string
		current int32
		actor   string
		squad   string
		specs   []authoredStrikeSpec
	}{
		{"sunless-cell", 24, "darkblade", "sq_boss", []authoredStrikeSpec{sunlessCellSpec(), sunlessCellVariantSpec(true)}},
		{"shield-brothers", 96, "tank", "sq_tank", []authoredStrikeSpec{shieldBrothersSpec(), shieldBrothersVariantSpec(true)}},
		{"shield-brothers", 80, "melee", "sq_boss_melee", []authoredStrikeSpec{shieldBrothersSpec(), shieldBrothersVariantSpec(true)}},
		{"shield-brothers", 80, "mortar", "sq_boss_mortar", []authoredStrikeSpec{shieldBrothersSpec(), shieldBrothersVariantSpec(true)}},
	} {
		t.Run(target.actor, func(t *testing.T) {
			for _, spec := range target.specs {
				scenes, err := spec.resolve()
				if err != nil {
					t.Fatal(err)
				}
				scene := scenes[target.current]
				var binding resolvedStrikeBinding
				for _, candidate := range scene.bindings {
					if candidate.ID == target.actor {
						binding = candidate
					}
				}
				if binding.ID == "" {
					t.Fatal("missing actual fixed actor binding")
				}
				matched := 0
				for _, controller := range fixture.Controllers {
					if controller.Catalog != target.catalog || controller.Squad != target.squad {
						continue
					}
					matched++
					registry, err := strconv.ParseUint(controller.Registry, 16, 32)
					if err != nil || uint32(registry) != binding.Registry || len(controller.Members) != 1 {
						t.Fatal("independent controller fixture has a different registry/member")
					}
					placements := controller.Members[0].Placements
					memberName, err := strconv.ParseUint(controller.Members[0].NameHash, 16, 32)
					if err != nil || memberName == 0 || uint32(memberName) != binding.MemberNameHash {
						t.Fatal("fixed actor member identity differs from the independent roster")
					}
					if len(placements) != 3 {
						t.Fatal("all three authored tiers must be retained")
					}
					seenTiers := map[int]bool{}
					for _, placement := range placements {
						if placement.Schema != "80801333" || len(placement.Hashes) != 5 ||
							placement.Tier < 0 || placement.Tier > 2 || seenTiers[placement.Tier] {
							t.Fatal("invalid independent initializer/tier fixture")
						}
						seenTiers[placement.Tier] = true
						// 0021f284 resolves initializer+10; 00464aec/0021a154
						// copy it into the actor, then 00e58c40 emits C12+04.
						identity, err := strconv.ParseUint(placement.Hashes[1], 16, 32)
						if err != nil || uint32(identity) != binding.CombatantHash || identity == uint64(EmptyDefinitionHash) {
							t.Fatalf("tier%d binding=%08x, native initializer+10=%s", placement.Tier, binding.CombatantHash, placement.Hashes[1])
						}
						otherRole, err := strconv.ParseUint(placement.Hashes[2], 16, 32)
						if err != nil || otherRole == identity {
							t.Fatal("fixture must distinguish the former initializer+14 role")
						}
						generation := uint32(4)
						authority := map[StorySensorKey]missionSensorState{
							binding.key: ActorSensorState{Enabled: true, Generation: &generation},
						}
						identityHash, memberHash := uint32(identity), uint32(memberName)
						victim := CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &identityHash}, Unknown10: &memberHash}
						admitted, gotGeneration, found := authoredStrikeReportedActor(scene, authority, victim)
						if !found || admitted.ID != target.actor || gotGeneration != generation || !admitted.RequireDeathWitness {
							t.Fatal("native terminal identity did not resolve the live bound actor")
						}
						wrongIdentity := uint32(otherRole)
						victim.Identity.CombatantNameHash = &wrongIdentity
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("distinct initializer+14 role admitted as a terminal identity")
						}
						victim.Identity.CombatantNameHash = &identityHash
						victim.Unknown10 = nil
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("missing member identity admitted a terminal")
						}
						wrongMember := memberHash ^ 1
						victim.Unknown10 = &wrongMember
						if _, _, found := authoredStrikeReportedActor(scene, authority, victim); found {
							t.Fatal("different member identity admitted a terminal")
						}
					}
				}
				if matched != 1 {
					t.Fatalf("expected exactly one independent controller, got%d", matched)
				}
			}
		})
	}
}

func TestSunlessWardenQuestIdentitiesMatchRawNativeInitializers(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/quest-combatant-identity-initializers.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Controllers []struct {
			Controller struct {
				Registry string
				Family   int
				Index    int
			}
			Source struct {
				Spans []struct {
					Offset string
					Hex    string
				}
			}
			Placements []struct {
				Tier              int
				InitializerOffset string   `json:"initializer_offset"`
				Schema            string   `json:"initializer_schema"`
				Hashes            []string `json:"hashes_c_10_14_18_1c"`
			}
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	scenes, err := sunlessCellVariantSpec(true).resolve()
	if err != nil {
		t.Fatal(err)
	}
	crypts := scenes[24]
	matched := map[int]bool{}
	for _, controller := range fixture.Controllers {
		registry, err := strconv.ParseUint(controller.Controller.Registry, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		if uint32(registry) != sunlessCrypts {
			continue
		}
		index := controller.Controller.Index
		if controller.Controller.Family != 1 || index < 47 || index > 49 || matched[index] {
			t.Fatal("independent fixture has an unexpected or duplicate Warden controller")
		}
		matched[index] = true
		key := StorySensorKey{sunlessCrypts, 1, index}
		binding, ok := crypts.bindings[key]
		if !ok || binding.ID != fmt.Sprintf("sq_blademaster%d", index-47) || binding.RequireDeathWitness {
			t.Fatal("quest variant lost its ordinary squad Warden binding")
		}
		spans := map[string]string{}
		for _, span := range controller.Source.Spans {
			spans[span.Offset] = span.Hex
		}
		seenTiers := map[int]bool{}
		for _, placement := range controller.Placements {
			if placement.Tier < 0 || placement.Tier > 2 || seenTiers[placement.Tier] || placement.Schema != "80801333" || len(placement.Hashes) != 5 {
				t.Fatal("invalid Warden tier or native initializer fixture")
			}
			seenTiers[placement.Tier] = true
			offset, err := strconv.ParseUint(placement.InitializerOffset, 16, 32)
			if err != nil || offset < 4 || spans[fmt.Sprintf("%x", offset-4)] != "80801333" {
				t.Fatal("initializer schema is not present in independent raw bytes")
			}
			raw, err := hex.DecodeString(spans[placement.InitializerOffset])
			if err != nil || len(raw) != 32 {
				t.Fatal("missing exact native initializer bytes")
			}
			for field, encoded := range placement.Hashes {
				value, err := strconv.ParseUint(encoded, 16, 32)
				if err != nil || binary.BigEndian.Uint32(raw[12+field*4:]) != uint32(value) {
					t.Fatal("decoded identity fields disagree with their retained raw bytes")
				}
			}
			identity, otherRole := binary.BigEndian.Uint32(raw[16:]), binary.BigEndian.Uint32(raw[20:])
			if binding.QuestCombatantHash != identity || identity == otherRole {
				t.Fatalf("Warden%d tier%d does not bind native initializer+10", index, placement.Tier)
			}
			generation := uint32(4)
			demand := []int16{1}
			authority := map[StorySensorKey]missionSensorState{key: SquadSensorState{Generation: &generation, DesiredMemberCounts: &demand}}
			admitted, gotGeneration, found := authoredStrikeQuestCombatant(crypts, authority, nil, identity)
			if !found || admitted.ID != binding.ID || gotGeneration != generation {
				t.Fatal("native Warden terminal did not resolve the admitted current squad")
			}
			if _, _, found := authoredStrikeQuestCombatant(crypts, authority, nil, otherRole); found {
				t.Fatal("distinct initializer+14 role admitted as a Warden terminal")
			}
			demand[0] = 0
			if _, _, found := authoredStrikeQuestCombatant(crypts, authority, nil, identity); found {
				t.Fatal("retired Warden admitted a new terminal")
			}
		}
		if len(seenTiers) != 3 {
			t.Fatal("fixture omitted an authored Warden tier")
		}
	}
	if len(matched) != 3 {
		t.Fatal("fixture omitted a Warden controller")
	}
}
