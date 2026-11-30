package bap

import (
	"encoding/hex"

	"testing"
)

type lastRitesSourceContract struct {
	CatalogSHA    string `json:"catalog_sha256"`
	CandidatesSHA string `json:"candidates_sha256"`
	Sources       map[string]struct {
		SHA  string `json:"sha256"`
		Size int    `json:"size"`
		Hex  string `json:"raw_hex"`
	} `json:"sources"`
}

func (contract lastRitesSourceContract) raw(t *testing.T, tag string) []byte {
	t.Helper()
	source, ok := contract.Sources[tag]
	if !ok {
		t.Fatal("missing source", tag)
	}
	data, err := hex.DecodeString(source.Hex)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestLastRitesColdConstructorsUseDeclaredMapAndDisableFutureMechanics(t *testing.T) {
	t.Parallel()
	d := lastRitesDefinition()
	for _, index := range []int32{0, 16, 32} {
		scene, err := destinationPackageScene(d.Catalog, index)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: d.Catalog, Selection: lastRitesSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
		if err := d.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal("actual constructor", index, err)
		}
		if core.primaryPlayerSensorKey() != (StorySensorKey{storyCommonRegistry, 12, 5}) {
			t.Fatal("private primary player token substituted")
		}
		body, err := core.destinationSensorSnapshot(index, true)
		if err != nil {
			t.Fatal(err)
		}
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		lifetimes := 0
		for _, record := range stream.Records {
			if record.Key.Variant == 16 {
				lifetimes++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != index/8 {
					t.Fatal("whole cold F16 borrowed another scene or readiness", life, err)
				}
			}
		}
		if lifetimes != 1 {
			t.Fatal("missing unique cold lifetime", index, lifetimes)
		}
		for key, authority := range core.MissionAuthority {
			switch value := authority.(type) {
			case HolderSensorState:
				if value.Targets != nil || value.Filter != nullSensorReference() {
					t.Fatal("cold cloak/teleport acquired targets", key)
				}
			case GhostLinkState:
				if value.Enabled {
					t.Fatal("cold scan acquired future progress", key)
				}
			}
		}
	}
}

func TestLastRitesRestorationScopesCloakAndExtractionToEarnedLens(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, scene, phase        string
		delivered, scanned, spent bool
		cloak, teleport           bool
	}{
		{"initial Abyss", "abyss", "abyss", false, false, false, false, false},
		{"unused descent", "descent", "abyss", false, false, false, false, false},
		{"Lens Husk", "lens", "key", false, false, false, true, false},
		{"earned coffin", "lens", "funeral", true, false, false, true, false},
		{"survival", "lens", "survive", true, true, false, false, false},
		{"extraction", "lens", "extract", true, true, true, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := map[string]any{"scene": test.scene, "phase": test.phase, "lensEntered": test.scene == "lens",
				"huskDelivered": test.delivered, "coffinScanned": test.scanned, "survivalElapsed": test.spent,
				"scanRevision": float64(3), "extractionRevision": float64(4)}
			commands, err := lastRitesRestore(state, false)
			if err != nil {
				t.Fatal(err)
			}
			cloak, teleport := false, false
			for _, command := range commands {
				if holder, ok := command.State.(HolderSensorState); ok && holder.Targets != nil {
					if _, all := holder.Targets.(AllPlayerHolderTargets); !all {
						t.Fatal("holder substituted an unqualified target iterator")
					}
					cloak = cloak || command.Name == "invisibility_hop_on"
					teleport = teleport || command.Name == "teleport_hop_on"
				}
			}
			if cloak != test.cloak || teleport != test.teleport {
				t.Fatal("restoration published a foreign or future effect", cloak, teleport)
			}
		})
	}
}
