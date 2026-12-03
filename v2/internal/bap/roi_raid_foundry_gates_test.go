package bap

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryGatesJoinActualHolderDamageAndPreserveBossLife(t *testing.T) {
	raw, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-foundry-operands.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Damage struct {
			Profiles map[string]struct {
				Vitality float64 `json:"base_vitality"`
				Sections []struct {
					Kind  int
					Scale float64 `json:"default_scale"`
					Rules []struct {
						Categories []int `json:"include_categories"`
						Flags      []int `json:"ignore_flags"`
						Scale      float64
					}
				}
				Shields []struct {
					Priority     int
					SectionIndex int `json:"section_index"`
				} `json:"shield_sections"`
			} `json:"profiles"`
		} `json:"holder_damage"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	shield, invulnerability := source.Damage.Profiles["8179eed9"], source.Damage.Profiles["80aaa3a4"]
	if shield.Vitality != 15600 || len(shield.Sections) != 1 || shield.Sections[0].Kind != 1 || shield.Sections[0].Scale != 0 ||
		len(shield.Sections[0].Rules) != 1 || len(shield.Sections[0].Rules[0].Categories) != 1 || shield.Sections[0].Rules[0].Categories[0] != 4 ||
		shield.Sections[0].Rules[0].Scale != 1 || len(shield.Shields) != 1 || shield.Shields[0].Priority != 0 {
		t.Fatal("source selective shield profile changed")
	}
	if invulnerability.Vitality != 9999 || len(invulnerability.Sections) != 1 || invulnerability.Sections[0].Scale != 0 ||
		len(invulnerability.Sections[0].Rules) != 0 || len(invulnerability.Shields) != 1 || invulnerability.Shields[0].Priority != 99 {
		t.Fatal("source invulnerability shield is no longer the earlier all-immune layer")
	}
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-encounter-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var encounter struct {
		Controllers []struct {
			Key, Name string
			Entity    string `json:"attached_entity"`
		}
		Entities map[string]struct{ Components []string }
	}
	if err := json.NewDecoder(reader).Decode(&encounter); err != nil {
		t.Fatal(err)
	}
	for name, component := range map[string]string{"ho_fallen_shield": "8179eed9", "ho_invincibility": "80aaa3a4"} {
		found := false
		for _, controller := range encounter.Controllers {
			if controller.Key == "9248431d" && controller.Name == name {
				for _, sourceComponent := range encounter.Entities[controller.Entity].Components {
					found = found || sourceComponent == component
				}
			}
		}
		if !found {
			t.Fatal("projected holder is not independently linked to its damage profile", name)
		}
	}
	commands, handled, err := roiRaidFoundryCommands(game.Command{Type: "encounter.activate", Objective: "foundry-charge-gate"}, map[string]any{"phase": "foundry"})
	if err != nil || !handled || len(commands) != 3 {
		t.Fatal("earned charge gate did not publish its exact filter/holders", err)
	}
	for _, command := range commands {
		if command.Family != 24 && command.Family != 33 || command.Restart || command.ActorArguments != nil {
			t.Fatal("charge gate replaced a boss lifetime or introduced another controller", command)
		}
		if holder, ok := command.State.(HolderSensorState); ok {
			want := nullSensorReference()
			if command.Name == "ho_fallen_shield" {
				want = SensorReference{roiRaidFoundryRegistry, 33, 86}
			}
			if holder.Filter != want {
				t.Fatal("earned charge gate removed its selective shield or retained invulnerability", command.Name)
			}
		}
	}
}
