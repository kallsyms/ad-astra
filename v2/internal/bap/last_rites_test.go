package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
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

func lastRitesContract(t *testing.T) lastRitesSourceContract {
	t.Helper()
	data, err := os.ReadFile("testdata/last-rites-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract lastRitesSourceContract
	if err := json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	for tag, source := range contract.Sources {
		blob, err := hex.DecodeString(source.Hex)
		if err != nil || len(blob) != source.Size || len(blob) < 4 || int(binary.BigEndian.Uint32(blob)) != len(blob) {
			t.Fatal("retained raw source extent differs", tag, err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.SHA {
			t.Fatal("retained raw source changed", tag)
		}
	}
	return contract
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

func TestLastRitesExactNormalIdentityPhaseOrderAndChecksumLanes(t *testing.T) {
	contract := lastRitesContract(t)
	for _, row := range []struct{ path, sha string }{
		{"content/last-rites_sensor_catalog.json", contract.CatalogSHA},
		{"content/last-rites_mission_candidates.json", contract.CandidatesSHA},
	} {
		data, err := readDiskContentJSON(row.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != row.sha {
			t.Fatal("runtime content changed", row.path)
		}
	}
	scenario := contract.raw(t, "8108e00b")
	d := lastRitesDefinition()
	if lastRitesSelection.ActivityHash != 0x953d15fb || lastRitesSelection.ActivityType != directorActivityTypeStory ||
		d.Global.ActivityIndex != 265 || d.Global.ActivityIdentifier != "mission_souvenir" || d.MissionLevel != 33 ||
		d.Global.PrimaryChecksum != binary.BigEndian.Uint32(scenario[8:12]) || d.Global.WorldChecksum != binary.BigEndian.Uint32(scenario[12:16]) ||
		d.WorldCatalog != "crotas-end-world" || d.Global.InitialInsertion != 0 || d.Adapter.Startup.Playable.Index != 0 ||
		d.Adapter.Startup.CinematicName != "" || d.Global.InitialSpawnHash != EmptyDefinitionHash {
		t.Fatal("identity, checksum lane or retail Stills opening substituted", d.Global)
	}
	names := []string{"abyss_phase", "lens_bridge_phase", "lens_hallway_phase", "lens_funeral_phase", "lens_bomb_phase"}
	for index, phase := range lastRitesPhases {
		if phase != binary.BigEndian.Uint32(scenario[544+index*8:]) || lastRitesLifetime(int32(index)).PhaseHash != phase {
			t.Fatal("authored lifetime ordinal changed", index)
		}
		if index < len(names) && phase != authoredNameHash(names[index]) {
			t.Fatal("source phase preimage differs", index)
		}
	}
	initial := contract.raw(t, "80a5ea2b")
	if len(d.Global.InitialVariables) != 3 || d.Global.InitialVariables[2].Key != binary.BigEndian.Uint32(initial[40:44]) ||
		d.Global.InitialVariables[2].Value.Real != -4 {
		t.Fatal("declared scalar substituted")
	}
}

func TestLastRitesColdConstructorsUseDeclaredMapAndDisableFutureMechanics(t *testing.T) {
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

func TestLastRitesCoffinGUIDAndHolderEntitiesComeFromExactSource(t *testing.T) {
	contract := lastRitesContract(t)
	coffin := contract.raw(t, "8108ee8b")
	object := contract.raw(t, "8108ef18")
	if hex.EncodeToString(coffin[496:504]) != "0b9e644491bf9cfb" ||
		hex.EncodeToString(coffin[496:504]) != hex.EncodeToString(object[1072:1080]) ||
		binary.BigEndian.Uint32(object[960:964]) != 0x8108ef19 {
		t.Fatal("scanner targets another instantiated sarcophagus")
	}
	for tag, entity := range map[string]uint32{"8108ecd0": 0x810960a6, "8108ecf2": 0x810960a6,
		"8108eec9": 0x810960a6, "8108eec1": 0x8108ef04, "8108eec2": 0x8108ef05} {
		blob := contract.raw(t, tag)
		if binary.BigEndian.Uint32(blob[2600:2604]) != entity {
			t.Fatal("holder attached an unrelated effect", tag)
		}
	}
	monitor := contract.raw(t, "8108ee8d")
	if binary.BigEndian.Uint32(monitor[420:424]) != lastRitesMission || binary.BigEndian.Uint32(monitor[424:428]) != 0x3a000040 {
		t.Fatal("extraction monitor lost its exact F58 volume")
	}
}

func TestLastRitesRestorationScopesCloakAndExtractionToEarnedLens(t *testing.T) {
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
