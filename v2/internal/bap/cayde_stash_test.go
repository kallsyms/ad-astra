package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func caydeStashFixture(t *testing.T) comingWarSourceFixture {
	t.Helper()
	blob, err := os.ReadFile("testdata/cayde-stash-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestCaydeStashIndependentSourceIdentityAndConstructorScope(t *testing.T) {
	fixture := caydeStashFixture(t)
	for _, source := range []struct{ path, hash string }{
		{"content/cayde-stash_sensor_catalog.json", fixture.CatalogSHA},
		{"content/cayde-stash_mission_candidates.json", fixture.CandidatesSHA},
	} {
		blob, err := readDiskContentJSON(source.path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(blob)
		if hex.EncodeToString(hash[:]) != source.hash {
			t.Fatal("runtime catalog differs from manifest-gated source", source.path)
		}
	}
	definition := caydeStashDefinition()
	header := fixture.span(t, "80cb8104", 0)
	if definition.Global.ActivityIndex != 238 || definition.Global.ActivityIdentifier != "mission_elevator" ||
		caydeStashSelection.ActivityHash != 0xf3a68342 || caydeStashSelection.ActivityType != directorActivityTypeStory ||
		definition.Global.PrimaryChecksum != binary.BigEndian.Uint32(header[8:12]) ||
		definition.Global.WorldChecksum != binary.BigEndian.Uint32(header[12:16]) {
		t.Fatal("ordinary mission identity was substituted")
	}
	variables := definition.Global.InitialVariables
	if len(variables) != 4 || variables[2].Key != 0x2d5bb36e || variables[2].Value.Integer != 0 ||
		variables[3].Key != 0x0dfed454 || variables[3].Value.Real != -4 {
		t.Fatal("ordered installed variable chain changed")
	}
	for i, tag := range []string{"80a5ea2d", "80a5ea2b"} {
		raw := fixture.span(t, tag, 0)
		if variables[i+2].Key != binary.BigEndian.Uint32(raw[40:44]) {
			t.Fatal("initializer key differs from raw source")
		}
	}
	if !definition.PrimaryHostsPrivateAreas || !definition.PrimaryHostsPrivateGlobals || definition.WorldCatalog != "patrol_world" {
		t.Fatal("private mission constructors lost their ownership scope")
	}
	resolved, err := caydeStashSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != int(definition.Global.BubbleCount) || resolved[16].ID != "blast" ||
		resolved[168].ID != "lair" || resolved[8].ID != "spire" {
		t.Fatal("source route or global music departure observations differ")
	}
	for _, scene := range resolved {
		if scene.Index != 8 && scene.Index != 16 && scene.Index != 168 && len(scene.bindings) != 1 {
			t.Fatal("an unrelated resident gained gameplay producers", scene.ID)
		}
		for _, binding := range scene.bindings {
			if binding.sourceRole() != 1 {
				t.Fatal("private controller was attached to a public service")
			}
		}
	}
	core := &selectedAccountCore{Catalog: "cayde-stash", Definition: definition.Global}
	startup, err := newConfiguredDestinationStartup(core, *definition.Adapter.Startup)
	if err != nil || startup.CinematicKey != nil || startup.Complete || startup.Playable.Index != 16 {
		t.Fatal("no-movie startup bypasses ordinary admission", err)
	}
}

func TestCaydeStashCacheOwnsPrimaryTokenOnlyAfterEarnedBoss(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		commands := caydeStashCache(enabled)
		if len(commands) != 3 {
			t.Fatal("incomplete filter/object/player authorization")
		}
		object := commands[1].State.(ObjectInitialState)
		if object.Enabled != enabled || commands[0].Role != 1 || commands[1].Role != 1 || commands[2].Role != 1 ||
			commands[2].PlayerTokens == nil || len(*commands[2].PlayerTokens) != map[bool]int{false: 0, true: 1}[enabled] {
			t.Fatal("cache authorization escaped the private phase")
		}
		if enabled && (*commands[2].PlayerTokens)[0] != 0xff5d1914 {
			t.Fatal("wrong primary cache token")
		}
		for _, command := range commands {
			if _, err := command.sensorKey("cayde-stash"); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, state := range []map[string]any{
		{"scene": "spire", "phase": "boss", "bossDead": false},
		{"scene": "blast", "phase": "cache", "bossDead": true},
	} {
		if _, err := caydeStashPopulation("cache", state); err == nil {
			t.Fatal("cache projected before admitted earned terminal")
		}
	}
	fixture := caydeStashFixture(t)
	config := fixture.span(t, "80cc0ebd", 0)
	// The complete independent descriptor contains the exact token. Its known
	// object definition root is820; token is the inherited definition+34.
	if binary.BigEndian.Uint32(config[872:876]) != caydeStashCacheToken {
		t.Fatal("cache token differs from installed descriptor")
	}
}

func TestCaydeStashPhysicalScanAndMotionStayPhaseDerived(t *testing.T) {
	fixture := caydeStashFixture(t)
	ghost := fixture.span(t, "80cc0e5f", 0)
	placed := fixture.span(t, "80cda314", 416)
	if string(ghost[496:504]) != string(placed[112:120]) || binary.BigEndian.Uint32(placed[:4]) != 0x80cda33a {
		t.Fatal("Ghost controller GUID lacks its exact physical placement")
	}
	panels := fixture.span(t, "80cc0e75", 0)
	placed = fixture.span(t, "80cda30e", 416)
	if string(panels[520:528]) != string(placed[112:120]) || binary.BigEndian.Uint32(placed[:4]) != 0x80cda328 {
		t.Fatal("panel GUID lacks its exact physical placement")
	}
	if _, err := caydeStashPopulation("bridge", map[string]any{"scene": "spire", "scanRevision": float64(1)}); err == nil {
		t.Fatal("bridge moved without a completed physical scan")
	}
	commands, err := caydeStashPopulation("bridge", map[string]any{"scene": "spire", "bridgePowered": true, "scanRevision": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	channels := map[int]int{}
	for _, command := range commands {
		if _, err := command.sensorKey("cayde-stash"); err != nil {
			t.Fatal(err)
		}
		if command.Family == 63 && command.State != (GhostLinkState{RestartRevision: 2}) {
			t.Fatal("earned scan restarted or remained armed")
		}
		for _, target := range command.DeviceTargets {
			channels[command.Family]++
			if command.Family == 4 && target.Channel != objectDeviceMotionChannel || command.Family == 22 && target.Channel != deviceControllerMotionChannel {
				t.Fatal("physical family selected a foreign motion channel")
			}
		}
	}
	if channels[4] != 2 || channels[22] != 1 {
		t.Fatal("missing exact motion dependencies", channels)
	}
	commands, err = caydeStashPopulation("boss", map[string]any{"scene": "spire", "phase": "boss", "bridgePowered": true})
	if err != nil {
		t.Fatal(err)
	}
	actor := fixture.span(t, "80cc0e74", 2660)
	if binary.BigEndian.Uint32(actor[36:40]) != caydeStashBall || binary.BigEndian.Uint32(actor[52:56]) != 0x5cfe4c22 {
		t.Fatal("fixed Echo binding differs from independent actor definition")
	}
	for _, command := range commands {
		if command.Name == "boss_squad" {
			state := command.State.(SquadSensorState)
			if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 {
				t.Fatal("fixed Echo acquired duplicate dynamic demand")
			}
		}
	}
}
