package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"
)

func TestRegicideAVRawMusicOwnsNineteenSameDescriptorChoicesAndZeroConstructor(t *testing.T) {
	blob, err := os.ReadFile("testdata/regicide-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Raw    string `json:"raw_config_hex"`
		Config struct {
			SHA256     string `json:"config_sha256"`
			Parameters []struct {
				Choices []struct {
					Choice int `json:"choice_offset"`
					Action int `json:"action_offset"`
				}
			}
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(fixture.Raw)
	if err != nil || len(raw) != 1126 || fmt.Sprintf("%x", sha256.Sum256(raw)) != fixture.Config.SHA256 {
		t.Fatal("independent raw F11 source hash differs", err)
	}
	word := func(offset int) uint32 {
		t.Helper()
		if offset < 0 || offset+4 > len(raw) {
			t.Fatal("source field outside qualified config", offset)
		}
		return binary.BigEndian.Uint32(raw[offset:])
	}
	if word(380-4) != 0x8080307e || word(380+8) != 0x808031e2 || word(380+0x44) != 1 ||
		word(380+0x4c) != 19 || word(380+0x54) != 524287 || len(fixture.Config.Parameters) != 1 || len(fixture.Config.Parameters[0].Choices) != 19 {
		t.Fatal("raw controller arity/action/active-State layout differs")
	}
	for index, choice := range fixture.Config.Parameters[0].Choices {
		if word(choice.Choice+4) != EmptyDefinitionHash || word(choice.Choice+8) != 0xff00ffff ||
			word(choice.Action) != 0x81271d04 || word(choice.Action+4) != 0x4a467c68 {
			t.Fatal("choice is not a null-predicate row on the one retained descriptor", index)
		}
	}
	definition, err := musicControllerFor(regicideSpawn, "music")
	if err != nil || len(definition.Parameters) != 1 || definition.Parameters[0].DeclaredMask != 524287 || len(definition.Parameters[0].Choices) != 19 {
		t.Fatal("serving metadata dropped raw configured choices", definition, err)
	}
	if _, err := primaryMusicCommand(regicideSpawn, "music"); err == nil {
		t.Fatal("empty vector would leave native configured slots unresolved")
	}
	if _, err := primaryMusicCommand(regicideSpawn, "music", 524288); err == nil {
		t.Fatal("invented choice outside the source word was accepted")
	}
	for _, index := range []int32{0, 8, 104, 128, 136, 152} {
		d := regicideDefinition()
		core := selectedAccountCore{Catalog: d.Catalog, Role: SelectedAccountPrimaryStream, Definition: d.Global}
		body, err := core.buildDestinationSensorSnapshot(index, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		music, err := readMusicSensorRecord(records[regicideAVMusic])
		if err != nil || !slices.Equal(music.Arguments, []uint32{0}) {
			t.Fatal("cold actual constructor omitted complete explicit zero", index, music, err)
		}
	}
}

func TestRegicideAVLegacyEarnedTaaunDeathStillReleasesBaxx(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := loadDarkbladeTerminalFixture(t)
		terminal, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(terminal)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "regicide", Selection: regicideSelection,
			Scenes: map[int]int32{1: 136}, OwnerCharacterKey: report.Context.Header.Subject.Key,
			CutoffState: map[string]any{"ready": true, "phase": "henchmen", "asylumCleared": true,
				"henchmenDead": map[string]any{"taaun": true}, "baxxReleased": nil},
			CutoffEvidence: []string{"Migration counterfactual: old current mission earned Ta'aun death before the new reinforcement field existed; no observation reset is claimed."}})
		trial := &regicideAVTrial{t: t, serving: serving, terminal: terminal}
		prepareMissionResourcesForTest(t, serving.main, serving.sessions[1], "regicide")
		account, character, err := serving.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		publishInitialMissionLevelForTest(t, serving.main, account, character)
		serving.main.outbound = make(chan outboundBatch, 8)
		startTriggerAdmissionWriter(t, serving.main)
		trial.scene("asylum", 136)
		if trial.boss("taaun").Enabled || !trial.boss("baxx").Enabled {
			t.Fatal("legacy earned Ta'aun death left no available actor to finish the pair")
		}
		trial.music(512)
		trial.kill("baxx")
		if serving.activity.game.Snapshot().State["phase"] != "tower-portal" {
			t.Fatal("legacy partial pair could not continue through real native Baxx terminal/retirement")
		}
	})
}

func TestRegicideAVObserverRefightsOnlyIncompletePairAndCannotBorrowPriorDamage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRegicideAVTrial(t)
		trial.henchmen()
		trial.kill("taaun")
		oldTaaun, oldBaxx := trial.boss("taaun"), trial.boss("baxx")
		trial.send("strike.observation.restarted", nil)
		trial.scene("asylum", 136)
		trial.music(256)
		current := trial.boss("taaun")
		if !current.Enabled || *current.Generation <= *oldTaaun.Generation || trial.boss("baxx").Enabled {
			t.Fatal("proof-invalidating recovery retained an exhausted partial boss attempt")
		}
		trial.c06(aKellRisingActorSense(t, StorySensorKey{regicideTower, 2, 15}, *oldTaaun.Generation, 9501, 9, false))
		if trial.boss("baxx").Enabled {
			t.Fatal("prior-life damage re-earned the staged reinforcement")
		}
		trial.actor("taaun", 9, false)
		if !trial.boss("baxx").Enabled || *trial.boss("baxx").Generation <= *oldBaxx.Generation {
			t.Fatal("fresh owned damage could not reconstruct the pair")
		}
		trial.kill("baxx")
		trial.kill("taaun")
		trial.send("strike.observation.restarted", nil)
		trial.scene("asylum", 136)
		if trial.serving.activity.game.Snapshot().State["phase"] != "tower-portal" || trial.boss("taaun").Enabled || trial.boss("baxx").Enabled {
			t.Fatal("earned complete pair replayed on observer restoration")
		}
	})
}

func TestRegicideAVLegacyArrivalSnapshotCannotInventFiniteIntro(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "regicide", Selection: regicideSelection,
			Scenes: map[int]int32{1: 8}, CutoffState: map[string]any{"ready": true, "phase": "wall-approach",
				"landingPending": nil, "mausoleumCuePending": nil, "musicIntroActive": nil},
			CutoffEvidence: []string{"Migration counterfactual: accepted old Regicide wall-approach state lacks newly introduced finite-arrival flags; not a retail capture."}})
		trial := &regicideAVTrial{t: t, serving: serving}
		prepareMissionResourcesForTest(t, serving.main, serving.sessions[1], "regicide")
		account, character, err := serving.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		publishInitialMissionLevelForTest(t, serving.main, account, character)
		serving.main.outbound = make(chan outboundBatch, 8)
		startTriggerAdmissionWriter(t, serving.main)
		mark := serving.Mark()
		trial.scene("hull", 8)
		trial.music(0)
		trial.scene("mausoleum", 152)
		trial.music(0)
		serving.AssertNone(t, mark, StorySensorKey{regicideSpawn, 5, 0}, StorySensorKey{regicideSpawn, 5, 1})
	})
}
