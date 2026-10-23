package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type cerberusDependencyFixture struct {
	Dependencies []struct {
		Definition SensorInitialDefinition `json:"definition"`
		ConfigTag  string                  `json:"config_tag"`
	} `json:"dependencies"`
	Scenes []struct {
		MapBubble int32 `json:"map_bubble"`
	} `json:"scenes"`
	OriginalPublications []struct {
		BodyHex string `json:"body_hex"`
	} `json:"original_publications"`
}

func cerberusNativeDependencies(t *testing.T) cerberusDependencyFixture {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/ps3/analysis/20261010-cerberus-dependencies/declared-primary-dependencies.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != "513d41ca00588eb35247c73fbd39688ad1919911e0dd9d10420fb81a2d1323e0" {
		t.Fatal("independent package/native fixture changed")
	}
	var fixture cerberusDependencyFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Dependencies) != 23 || len(fixture.Scenes) != 29 || len(fixture.OriginalPublications) != 1 {
		t.Fatal("independent dependency scope changed")
	}
	return fixture
}

func TestCerberusNativeStartupDependenciesUseExistingPrimaryInitialization(t *testing.T) {
	fixture := cerberusNativeDependencies(t)
	oldBody, err := hex.DecodeString(fixture.OriginalPublications[0].BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	oldRecords, err := readInitialSensorRecords(oldBody)
	if err != nil || len(oldRecords) != 52 {
		t.Fatal("original native publication changed", err)
	}
	selection := installedStrikeActivities[302].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, "cerberus-dependencies")
	_, _ = main.resourceActivity.selectActivity(selection)
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", selection)
	core := primary.selectedCore
	if core.Role != SelectedAccountPrimaryStream || core.Definition.InitialInsertion != 112 {
		t.Fatal("test did not use actual ordinary primary admission")
	}
	// These controllers are named in the independent dependency fixture.
	// Reviewed speech and the source-backed music policy have exact stopped
	// constructors; the remaining dependencies stay unarmed.
	presentation := map[StorySensorKey]string{
		{0x83f52850, 5, 1}:  "cue1",
		{0x83f52850, 5, 3}:  "mss02_010_030_trigger._dialog_sequence",
		{0x83f52850, 5, 12}: "mss02_030_020_trigger._dialog_sequence",
	}
	for _, stage := range []struct {
		name              string
		reset, initialize bool
	}{{"committed-entry", true, true}, {"refresh", false, false}, {"reentry", true, true}} {
		t.Run(stage.name, func(t *testing.T) {
			body, err := core.buildDestinationSensorSnapshot(112, stage.reset, stage.initialize)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil || len(stream.Records) != 75 {
				t.Fatal("snapshot changed primary scope", len(stream.Records), err)
			}
			counts := map[StorySensorKey]int{}
			for _, record := range stream.Records {
				counts[record.Key]++
			}
			players, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			selected := 0
			for _, dependency := range fixture.Dependencies {
				key, err := dependency.Definition.sensorKey()
				if err != nil || counts[key] != 1 || oldRecords[key].Bits != 0 {
					t.Fatal("missing, duplicate, or previously published dependency", key, err)
				}
				if name, ok := presentation[key]; ok {
					if dependency.Definition.Name != name {
						t.Fatal("reviewed controller changed its independent source", key)
					}
					assertPublicSequenceAuthority(t, players[key], SequenceSensorState{
						StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference(),
					})
					// Complete F5 authority always carries its own reset envelope,
					// including a refresh (TestLifetimeCommandsResetCompleteAuthority).
					if bitAt(players[key].Data, 0) != 1 {
						t.Fatal("stopped controller lost its complete-authority reset", key)
					}
					state, ok := core.MissionAuthority[key].(SequenceSensorState)
					if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
						t.Fatal("reviewed controller acquired active authority", key, state)
					}
					selected++
					continue
				}
				for _, record := range stream.Records {
					if record.Key != key {
						continue
					}
					// Both observed schemas have authority reset/body bits and
					// no sensed schema. Initialize their constructors without
					// arming a dialog or a player trigger.
					if record.Bits != 2 || (bitAt(record.Data, 0) == 1) != stage.reset || bitAt(record.Data, 1) != 0 {
						t.Fatal("dependency acquired activation or sensed state", key)
					}
				}
				if _, exists := core.MissionAuthority[key]; exists {
					t.Fatal("dependency gained a mission command", key)
				}
			}
			if selected != len(presentation) {
				t.Fatal("independent dependency fixture omitted a reviewed controller")
			}
			player, err := parsePlayerSensorRecord(players[core.primaryPlayerSensorKey()])
			if err != nil || player.Authority == nil || player.Authority.CharacterKey != core.Join.Identity.CharacterKey {
				t.Fatal("primary player assignment changed", err)
			}
		})
	}
	for _, expected := range fixture.Scenes {
		t.Run(fmt.Sprintf("map%d", expected.MapBubble), func(t *testing.T) {
			scene, err := destinationPackageScene(core.Catalog, expected.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			worldScene, err := destinationPackageScene(activityDefinitions[selection].WorldCatalog, expected.MapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			worldKeys := map[StorySensorKey]bool{}
			for _, definition := range worldScene.Sensors {
				key, err := definition.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				worldKeys[key] = true
			}
			for _, dependency := range fixture.Dependencies {
				definition, err := scene.sensorNamed(dependency.Definition.Key, dependency.Definition.Name, dependency.Definition.Variant)
				key, keyErr := definition.sensorKey()
				if err != nil || keyErr != nil || !core.ownsSensorResource(definition) || worldKeys[key] || !definition.Global {
					t.Fatal("declared dependency lifetime or service ownership changed", definition, err)
				}
			}
		})
	}
}
