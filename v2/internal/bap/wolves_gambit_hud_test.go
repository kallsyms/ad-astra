package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestWolvesGambitHUDUsesInstalledOracleTextAndCountMode(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Objectives []struct {
			Sensor     string `json:"sensor"`
			TextRowHex string `json:"text_row_hex"`
			Category   int    `json:"category"`
		} `json:"objectives"`
		Localized []struct {
			Hash string `json:"hash"`
			Text string `json:"text"`
		} `json:"localized_matches"`
	}
	raw, err := os.ReadFile("testdata/wolves-gambit-hud-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []struct{ phase, text string }{
		{"opening", "Eliminate the Fallen"},
		{"oracles", "Destroy the Oracles"},
	} {
		commands, err := wolvesGambitObjective(map[string]any{"scene": "vault", "phase": stage.phase})
		if err != nil {
			t.Fatal(err)
		}
		active := 0
		for _, command := range commands {
			objective, ok := command.State.(PlayerObjectiveState)
			if !ok || objective.Phase != 3 {
				continue
			}
			active++
			key, err := command.sensorKey("wolves-gambit")
			if err != nil {
				t.Fatal(err)
			}
			matched := false
			for _, authored := range fixture.Objectives {
				parts := strings.Split(authored.Sensor, ":")
				if len(parts) != 3 {
					t.Fatal("invalid source sensor", authored.Sensor)
				}
				index, err := strconv.Atoi(parts[2])
				if err != nil {
					t.Fatal(err)
				}
				if key != (StorySensorKey{wolvesMission, 32, index}) {
					continue
				}
				row, err := hex.DecodeString(authored.TextRowHex)
				if err != nil || len(row) != 20 || authored.Category != 0 {
					t.Fatal("invalid installed objective row", authored)
				}
				heading := binary.BigEndian.Uint32(row[8:12])
				for _, localized := range fixture.Localized {
					hash, err := strconv.ParseUint(localized.Hash, 16, 32)
					if err != nil {
						t.Fatal(err)
					}
					matched = matched || uint32(hash) == heading && localized.Text == stage.text
				}
				if stage.phase == "oracles" && row[18] != 1 {
					t.Fatal("installed Oracle objective did not request count mode1")
				}
			}
			if !matched || objective.Unknown0C == nil || *objective.Unknown0C != 0 {
				t.Fatal("active objective does not select its authored heading", stage.phase, key)
			}
		}
		if active != 1 {
			t.Fatal("expected one active authored objective", stage.phase, active)
		}
	}
}

func TestWolvesGambitHUDCountsOnlyKnownEarnedOraclesAndRetiresProgress(t *testing.T) {
	t.Parallel()
	for _, phase := range []string{"oracles", "oracle-approach", "finale", "mission_complete"} {
		commands, err := wolvesGambitObjective(map[string]any{"scene": "vault", "phase": phase,
			"oracleDead": map[string]any{"oracle-ti": true, "oracle-fa": true, "oracle-so": false,
				"oracle-re": float64(1), "unrelated-object": true}})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Name != "phase_raid_bridge.kill_captain_generic_objective._player_objective" {
				continue
			}
			objective := command.State.(PlayerObjectiveState)
			wantPhase, wantCompleted, wantRequired := int8(0), int32(0), int32(0)
			if phase == "oracles" {
				wantPhase, wantCompleted, wantRequired = 3, 2, 6
			}
			if objective.Phase != wantPhase || objective.Completed == nil || *objective.Completed != wantCompleted ||
				objective.Required == nil || *objective.Required != wantRequired {
				t.Fatal("Oracle count leaked unknown/unearned state or survived retirement", phase, objective)
			}
			if objective.ShowTimer == nil || *objective.ShowTimer || objective.Timer == nil || objective.Timer.Running {
				t.Fatal("reconstructed Oracle deadline became an unrequested HUD clock", phase, objective)
			}
		}
	}
}
