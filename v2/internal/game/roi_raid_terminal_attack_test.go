package game_test

import (
	"maps"
	"strings"
	"testing"
)

func TestROIRaidTerminalKeepsScopedRawAttackWithoutCannonPermission(t *testing.T) {
	for _, trial := range []string{"qualified", "invalid-compact", "missing", "source", "generation", "round", "serial", "time", "width", "dictionary", "type", "old-attacker", "unresolved-attacker", "later-attacker-life"} {
		t.Run(trial, func(t *testing.T) {
			h := openROIRaid(t, "guard")
			h.send("player.departed", map[string]any{"player": "0", "playerLife": 1})
			const attacker = "0000000012345678"
			h.send("player.observed", map[string]any{"player": attacker, "participant": "fixture/attacker",
				"admission": strings.Repeat("a", 64), "source": "player/attacker"})
			person := h.playerState(attacker)
			const source = "fixture/servitor"
			actor := map[string]any{"actor": source, "actorGeneration": 1, "kind": "servitor", "element": "arc",
				"source": source, "sequence": 1}
			h.send("actor.spawned", actor)
			maps.Copy(actor, map[string]any{"source": source, "sequence": 10, "bodyCode": 8, "shieldCode": 0, "retired": false})
			h.send("actor.vitality", actor)
			current := map[string]any{"player": attacker, "life": person["life"],
				"admission": person["admission"], "participant": person["participant"]}
			attack := map[string]any{"version": 1, "build": 56578, "dictionary": "80aacb82",
				"compactAppliedHitTags": "00000000000000", "compactValid": true, "context40": 0,
				"source": source, "serial": 11, "actorGeneration": 1, "epoch": 1,
				"sourceAdmission": strings.Repeat("b", 64), "sourceJoin": "0000000000000001",
				"atUnixMilli": h.at + 1, "containmentRound": 0,
				"attackerCharacter": attacker, "attackerCurrent": current}
			switch trial {
			case "invalid-compact":
				attack["compactValid"] = false
			case "source":
				attack["source"] = "foreign/actor"
			case "generation":
				attack["actorGeneration"] = 2
			case "round":
				attack["containmentRound"] = 1
			case "serial":
				attack["serial"] = 12
			case "time":
				attack["atUnixMilli"] = h.at
			case "width":
				attack["compactAppliedHitTags"] = strings.Repeat("0", 16)
			case "dictionary":
				attack["dictionary"] = "legacy"
			case "type":
				attack["context40"] = 7
			case "old-attacker":
				current["life"] = 99
			case "unresolved-attacker":
				delete(attack, "attackerCurrent")
			}
			report := maps.Clone(actor)
			report["sequence"], report["nativeAttack"] = 11, attack
			if trial == "missing" {
				delete(report, "nativeAttack")
			}
			h.send("actor.terminal.reported", report)
			state := h.snapshot().State["actors"].(map[string]any)["id:"+source].(map[string]any)
			witness := state["terminalWitness"].(map[string]any)
			raw, kept := witness["nativeAttack"].(map[string]any)
			want := trial == "qualified" || trial == "invalid-compact" || trial == "old-attacker" || trial == "unresolved-attacker" || trial == "later-attacker-life"
			if kept != want || witness["sequence"] != float64(10) || witness["serial"] != float64(11) {
				t.Fatal("raw metadata changed the existing terminal witness or borrowed a different scope", witness)
			}
			if kept {
				if (raw["attackerCurrent"] != nil) != (trial == "qualified" || trial == "invalid-compact" || trial == "later-attacker-life") ||
					(raw["compactValid"] == true) != (trial != "invalid-compact") {
					t.Fatal("raw attack invented a current attacker or promoted invalid classification", raw)
				}
			}
			if trial == "later-attacker-life" {
				h.send("player.observed", map[string]any{"player": attacker, "participant": "fixture/attacker",
					"admission": strings.Repeat("d", 64), "source": "player/replacement"})
			}
			retired := maps.Clone(actor)
			maps.Copy(retired, map[string]any{"sequence": 12, "bodyCode": 0, "shieldCode": 0, "retired": true})
			h.send("actor.vitality", retired)
			retired["nativeTerminal"], retired["nativeCorroboration"] = true, true
			h.send("actor.terminal", retired)
			state = h.snapshot().State["actors"].(map[string]any)["id:"+source].(map[string]any)
			if state["terminal"] != true || state["cannonTerminal"] == true {
				t.Fatal("diagnostic attack data altered terminal corroboration or granted cannon attribution", state)
			}
			if trial == "later-attacker-life" {
				frozen := state["terminalWitness"].(map[string]any)["nativeAttack"].(map[string]any)["attackerCurrent"].(map[string]any)
				if frozen["life"] != float64(1) || frozen["admission"] != strings.Repeat("a", 64) || h.playerState(attacker)["life"] != float64(2) {
					t.Fatal("later retirement reinterpreted the original attack's player life", frozen)
				}
			}
			h.send("pickup.created", map[string]any{"pickup": "unqualified-charge", "pickupGeneration": 1,
				"kind": "charge", "actor": source, "actorGeneration": 1})
			if h.snapshot().State["pickups"].(map[string]any)["id:unqualified-charge"] != nil {
				t.Fatal("raw attack classification manufactured a Servitor charge")
			}
		})
	}
}
