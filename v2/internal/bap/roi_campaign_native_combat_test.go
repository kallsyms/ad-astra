package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Complete native terminal payloads are anonymized capture facts. This test uses
// ordinary Orbis outer ingress, selected player admission, projection and the
// persistent campaign reducer; it supplies no encounter or quest completion.
func TestROICampaignNativeCombatIngressCountsOwnedReportsOnce(t *testing.T) {
	chapter := roiKingChapter()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 8}, MainWriter: true,
		OwnerCharacterKey: 0x0102030405060708,
	})
	activity, primary := trial.activity, trial.sessions[1]
	defer activity.cancelMissionDeadline()
	ready := roiCampaignNativePlayerFeedback(t, primary, 14, 1, true)
	if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: ready.Marshal()}); err != nil {
		t.Fatal(err)
	}
	roiCampaignPublishNativeWorld(t, trial)
	raw, err := os.ReadFile("testdata/roi-native-combat-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Incidents []struct {
			Events  []uint16 `json:"native_events"`
			Payload string   `json:"payload_hex"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Incidents) != 2 {
		t.Fatal("missing native terminal fixture", err)
	}
	readStats := func() missionStats {
		t.Helper()
		encoded, err := json.Marshal(activity.game.Snapshot().State["stats"])
		if err != nil {
			t.Fatal(err)
		}
		var value missionStats
		if err := json.Unmarshal(encoded, &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	input := func(events []uint16, payload []byte) {
		t.Helper()
		body, err := (StoryIncident{Events: events, Payload: payload}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		request := NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal(err)
		}
	}
	initial := readStats()
	for _, row := range fixture.Incidents {
		payload, err := hex.DecodeString(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		foreign := append([]byte(nil), payload...)
		writeMSBUintBits(foreign, 35, 64, 0x1112131415161718)
		input(row.Events, foreign)
	}
	if readStats() != initial {
		t.Fatal("foreign player changed selected statistics")
	}
	for _, row := range fixture.Incidents {
		payload, err := hex.DecodeString(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		input(row.Events, payload)
		input(row.Events, payload)
	}
	got := readStats()
	if got.Kills != initial.Kills+2 || got.Deaths != initial.Deaths {
		t.Fatal("ordinary native terminal ingress lost or duplicated owned kills", got)
	}
	state := activity.game.Snapshot().State
	if state["completed"] == true || state["stageIndex"] != float64(0) {
		t.Fatal("personal combat reports invented objective completion")
	}
}

func TestROICampaignKingStealthSourceMatchesNativeTerminalIdentity(t *testing.T) {
	contract, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-stealth-combatant.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Entities []struct {
			Name string `json:"interface_name_hash"`
		}
	}
	if err := json.Unmarshal(contract, &source); err != nil || len(source.Entities) != 1 || source.Entities[0].Name != "3152fa45" {
		t.Fatal("missing independently joined AI interface identity", err)
	}
	raw, err := os.ReadFile("testdata/roi-native-combat-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Incidents []struct {
			Events  []uint16 `json:"native_events"`
			Payload string   `json:"payload_hex"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Incidents) != 2 {
		t.Fatal(err)
	}
	scenes, err := roiKingChapter().spec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[8]
	if len(scene.actorCohorts) != 1 || len(scene.actorCohorts[0].Actors) != 6 {
		t.Fatal("missing source finite stealth cohort")
	}
	for _, row := range fixture.Incidents {
		payload, err := hex.DecodeString(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		body, err := (StoryIncident{Events: row.Events, Payload: payload}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		body, err = fromOrbisIncident.translate(body)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil {
			t.Fatal("native terminal actor identity absent", err)
		}
		for _, actor := range scene.actorCohorts[0].Actors {
			if actor.CombatantHash != *report.Victim.Identity.CombatantNameHash ||
				actor.MemberNameHash != *report.Victim.Unknown10 {
				t.Fatal("fixed source binding used a placement name instead of the native combatant", actor.ID)
			}
		}
	}
}

func TestROICampaignFixedActorsUseResolvedSourceCombatants(t *testing.T) {
	for _, row := range []struct {
		chapter  roiCampaignChapter
		contract string
	}{
		{roiKingChapter(), "roi-king-fixed-combatants.json"},
		{roiPlaguelandsChapter(), "roi-plaguelands-fixed-combatants.json"},
		{roiTombChapter(), "roi-tomb-fixed-combatants.json"},
	} {
		t.Run(row.chapter.Kind, func(t *testing.T) {
			raw, err := os.ReadFile("../../../progress_logs/ps4-port/" + row.contract)
			if err != nil {
				t.Fatal(err)
			}
			var source struct {
				Squads []struct {
					Key     string `json:"key"`
					Name    string `json:"name"`
					Members []struct {
						Name  string `json:"name_hash"`
						Tiers [][]struct {
							Choice    string `json:"name_hash"`
							Combatant string `json:"resolved_combatant_hash"`
						} `json:"tiers"`
					} `json:"members"`
				} `json:"squads"`
			}
			if err := json.Unmarshal(raw, &source); err != nil || len(source.Squads) == 0 {
				t.Fatal("missing resolved source candidates", err)
			}
			scenes, err := row.chapter.spec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			parseHash := func(value string) uint32 {
				t.Helper()
				number, err := strconv.ParseUint(value, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				return uint32(number)
			}
			for _, squad := range source.Squads {
				registry := parseHash(strings.Split(squad.Key, ":")[0])
				members := make(map[uint32]uint32)
				for _, member := range squad.Members {
					var combatant uint32
					for _, tier := range member.Tiers {
						if len(tier) == 0 {
							t.Fatal("missing authored tier")
						}
						for _, candidate := range tier {
							resolved := parseHash(candidate.Combatant)
							if resolved == parseHash(candidate.Choice) {
								t.Fatal("source regression no longer distinguishes placement choice and report identity")
							}
							if combatant != 0 && combatant != resolved {
								t.Fatal("candidate tiers disagree")
							}
							combatant = resolved
						}
					}
					members[parseHash(member.Name)] = combatant
				}
				matched := false
				for _, scene := range scenes {
					for _, actor := range scene.bindings {
						if actor.Family != 2 || actor.Registry != registry || !strings.HasPrefix(actor.Name, squad.Name+"__") {
							continue
						}
						matched = true
						if !actor.RequireDeathWitness || members[actor.MemberNameHash] != actor.CombatantHash || actor.CombatantHash == 0 {
							t.Fatal("fixed actor does not use its resolved initializer/interface and member identity", actor.ID)
						}
					}
				}
				if !matched {
					t.Fatal("resolved source squad has no authored fixed actor", squad.Name)
				}
			}
		})
	}
}
