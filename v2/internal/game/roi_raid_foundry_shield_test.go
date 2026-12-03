package game_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// These policy fixtures stand in for the independently tested committed
// native F2 getter and whole-written selective/invulnerability holder pair.
func foundryShieldSample(h *roiRaidHarness, boss map[string]any, code int, extra map[string]any) {
	h.t.Helper()
	data := maps.Clone(boss)
	data["source"] = boss["actor"]
	data["nativeShield"], data["retired"] = true, false
	data["shieldCode"], data["depleted"] = code, code == 0
	data["sourceAdmission"], data["sourceJoin"] = strings.Repeat("a", 64), "0000000000000001"
	data["loadEpoch"], data["selectiveOnlyPublished"] = 0, true
	maps.Copy(data, extra)
	h.send("foundry.shield", data)
}

func foundryShieldFixture(t *testing.T) (*roiRaidHarness, map[string]any) {
	t.Helper()
	h := openROIRaid(t, "foundry")
	boss := h.actor("9248431d:2:50", "vosik", "")
	for station := range 3 {
		for delivery := range 4 {
			for contact := range 4 {
				h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 1,
					"source": fmt.Sprintf("beacon/%d/%d/%d", station, delivery, contact)})
			}
			h.send("foundry.deposit", map[string]any{"player": "0", "playerLife": 1, "station": station})
		}
	}
	h.drain()
	return h, boss
}

func TestROIRaidFoundryNativeShieldOpensDamageWithoutInventedCarryCredit(t *testing.T) {
	h, boss := foundryShieldFixture(t)
	foundryShieldSample(h, boss, 9, nil)
	h.reopen()
	foundryShieldSample(h, boss, 0, nil)
	if h.mechanic("foundry")["stage"] != "damage" || h.commandCount("encounter.activate", "foundry-damage") != 1 {
		t.Fatal("current bound shield depletion did not open native damage")
	}
	if h.mechanic("foundry")["impacts"] != float64(0) || len(h.snapshot().State["pickups"].(map[string]any)) != 0 {
		t.Fatal("native shield observation fabricated charge identity or impacts")
	}
	foundryShieldSample(h, boss, 0, nil)
	if h.commandCount("encounter.activate", "foundry-damage") != 1 || h.snapshot().State["phaseCleared"] == true {
		t.Fatal("duplicate zero re-opened or completed Foundry")
	}
}

func TestROIRaidFoundryShieldRejectsUnboundOrDifferentLifetime(t *testing.T) {
	for _, tc := range []struct {
		name     string
		positive int
		before   map[string]any
		zero     map[string]any
	}{
		{"first-zero", 0, nil, nil},
		{"full-fallback", 15, nil, nil},
		{"unpublished-selective-pair", 8, map[string]any{"selectiveOnlyPublished": false}, nil},
		{"retired-positive", 8, map[string]any{"retired": true}, nil},
		{"retired-zero", 8, nil, map[string]any{"retired": true}},
		{"foreign-admission", 8, nil, map[string]any{"sourceAdmission": strings.Repeat("b", 64)}},
		{"new-join", 8, nil, map[string]any{"sourceJoin": "0000000000000002"}},
		{"new-load", 8, nil, map[string]any{"loadEpoch": 1}},
		{"new-generation", 8, nil, map[string]any{"generation": 2, "actorGeneration": 2}},
		{"unpublished-zero-pair", 8, nil, map[string]any{"selectiveOnlyPublished": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, boss := foundryShieldFixture(t)
			foundryShieldSample(h, boss, tc.positive, tc.before)
			foundryShieldSample(h, boss, 0, tc.zero)
			if h.mechanic("foundry")["stage"] != "charges" || h.commandCount("encounter.activate", "foundry-damage") != 0 {
				t.Fatal("unqualified shield transition opened damage")
			}
		})
	}
}

func TestROIRaidFoundryShieldReturnNeedsCurrentBoundGetter(t *testing.T) {
	h, boss := foundryShieldFixture(t)
	foundryShieldSample(h, boss, 7, nil)
	foundryShieldSample(h, boss, 0, nil)
	foundryShieldSample(h, boss, 15, nil)
	if h.mechanic("foundry")["stage"] != "damage" {
		t.Fatal("enabled-but-unbound full fallback closed damage")
	}
	foundryShieldSample(h, boss, 3, nil)
	if h.mechanic("foundry")["stage"] != "voltage" {
		t.Fatal("same bound shield returning did not begin the next voltage cycle")
	}
}

func TestROIRaidFoundryRetirementInvalidatesOnlyItsExactShieldWitness(t *testing.T) {
	for _, foreign := range []bool{false, true} {
		t.Run(fmt.Sprint("foreign=", foreign), func(t *testing.T) {
			h, boss := foundryShieldFixture(t)
			foundryShieldSample(h, boss, 7, nil)
			retired := maps.Clone(boss)
			retired["source"], retired["nativeRetirement"], retired["retired"] = boss["actor"], true, true
			retired["sourceAdmission"], retired["sourceJoin"], retired["loadEpoch"] = strings.Repeat("a", 64), "0000000000000001", 0
			if foreign {
				retired["sourceJoin"] = "0000000000000002"
			}
			h.send("foundry.shield.retired", retired)
			foundryShieldSample(h, boss, 0, nil)
			want := "charges"
			if foreign {
				want = "damage"
			}
			if h.mechanic("foundry")["stage"] != want {
				t.Fatal("retirement did not preserve exact shield scope", h.mechanic("foundry"))
			}
		})
	}
}

func TestROIRaidFoundryNewJoinCanEstablishItsOwnLowerSequenceWitness(t *testing.T) {
	h, boss := foundryShieldFixture(t)
	foundryShieldSample(h, boss, 8, map[string]any{"sequence": 1000})
	foundryShieldSample(h, boss, 0, map[string]any{"sourceJoin": "0000000000000002", "sequence": 1})
	if h.mechanic("foundry")["stage"] != "charges" {
		t.Fatal("a new join reused the prior join's positive")
	}
	foundryShieldSample(h, boss, 8, map[string]any{"sourceJoin": "0000000000000002", "sequence": 2})
	foundryShieldSample(h, boss, 0, map[string]any{"sourceJoin": "0000000000000002", "sequence": 3})
	if h.mechanic("foundry")["stage"] != "damage" {
		t.Fatal("old scope's high sequence blocked a fresh native pair")
	}
}
