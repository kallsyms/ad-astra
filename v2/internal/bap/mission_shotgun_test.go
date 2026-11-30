package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestCombatAttackTagCompressionMatchesNativeFixtures(t *testing.T) {
	t.Parallel()
	// Native 0027f630 and installed 80aac384 independently define these values.
	// The melee/primary examples are actual reports, not generated Go output.
	for _, trial := range []struct {
		name  string
		hex   string
		index uint8
	}{
		{"shotgun native category", "00044000000000", 80},
		{"Guardian melee frame3524", "10000080240000", 9},
		{"retail primary frame3163", "0000d080480404", 25},
		{"retail attack frame33890", "00034080480404", 64},
	} {
		t.Run(trial.name, func(t *testing.T) {
			data, err := hex.DecodeString(trial.hex)
			if err != nil {
				t.Fatal(err)
			}
			var compact [7]byte
			copy(compact[:], data)
			if !combatTagSetContains(compact, trial.index) {
				t.Fatal("native category missing")
			}
			if combatTagSetContains(compact, 255) {
				t.Fatal("unregistered category accepted")
			}
		})
	}
	var malformed [7]byte
	// First selector 127 exceeds the installed range's 106 entries.
	malformed[1], malformed[2] = 7, 0xf0
	if combatTagSetContains(malformed, 80) {
		t.Fatal("out-of-range selector accepted")
	}
	malformed = [7]byte{0, 4, 0x40, 0, 0, 0, 1}
	if combatTagSetContains(malformed, 80) {
		t.Fatal("nonzero compact padding accepted")
	}
}

func TestMissionShotgunRequiresOwnedTerminalAppliedHit(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/combat-actor-reports.json")
	if err != nil {
		t.Fatal(err)
	}
	var reports []struct {
		Frame   int
		Events  []uint16
		Payload string `json:"payload_hex"`
	}
	if err := json.Unmarshal(raw, &reports); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range reports {
		payload, err := hex.DecodeString(fixture.Payload)
		if err != nil {
			t.Fatal(err)
		}
		in := StoryIncident{Events: fixture.Events, Payload: payload}
		if missionShotgunWeaponKill(in) {
			t.Fatalf("captured non-shotgun report%d received shotgun credit", fixture.Frame)
		}
		if fixture.Frame != 3163 {
			continue
		}
		// Keep the independently decoded owned terminal report. Substitute only
		// its applied-hit tagset with the native shotgun category fixture above.
		// Native descriptors locate 80803024+4b at payload bit 399 in this report.
		changed := StoryIncident{Events: append([]uint16(nil), fixture.Events...), Payload: append([]byte(nil), payload...)}
		writeMSBUintBits(changed.Payload, 399, 56, 0x00044000000000)
		if !missionShotgunWeaponKill(changed) {
			t.Fatal("owned terminal hit with native shotgun category was rejected")
		}
		changed.Events = []uint16{606, 1484}
		if missionShotgunWeaponKill(changed) {
			t.Fatal("nonterminal hit earned shotgun credit")
		}
		changed.Events = fixture.Events
		writeMSBUintBits(changed.Payload, 35, 64, 0)
		if missionShotgunWeaponKill(changed) {
			t.Fatal("unowned hit earned shotgun credit")
		}
		for _, offset := range []int{343, 455} {
			changed.Payload = append([]byte(nil), payload...)
			writeMSBUintBits(changed.Payload, offset, 56, 0x00044000000000)
			if missionShotgunWeaponKill(changed) {
				t.Fatal("attacker or victim category substituted for applied hit")
			}
		}
	}
}
