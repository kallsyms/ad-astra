package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The package fixture was extracted independently of the serving policy. The
// names establish the chosen reconstruction pairs, not a retail script writer.
func echoAuthoredArenaRemovalPairs(t *testing.T) map[StorySensorKey]SensorReference {
	t.Helper()
	path, err := resolveRepoRelativePath("testdata/research/ps3/analysis/20261009-echo-environment-primitives/authored-volume-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(data)
	if hex.EncodeToString(hash[:]) != "b9c210a0240a0803944beae2fcd4c47d5a05b3cfdfe7f04d15f5a808a4fa5cf9" {
		t.Fatal("independent authored-volume fixture changed")
	}
	var fixture struct {
		Controllers []struct{ Name, Key string }
		Volumes     []struct {
			Name, Key      string
			MapBubble      int32  `json:"map_bubble"`
			EntityTemplate string `json:"entity_template"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	volumes := map[string]SensorReference{}
	for _, volume := range fixture.Volumes {
		if volume.MapBubble != 25 || volume.EntityTemplate != "80aabbf9" {
			continue
		}
		var key uint32
		var family, index int
		if _, err := fmt.Sscanf(volume.Key, "%x:%d:%d", &key, &family, &index); err != nil || key != echoTracker || family != 58 {
			t.Fatal("invalid independent volume identity", volume, err)
		}
		if _, exists := volumes[volume.Name]; exists {
			t.Fatal("ambiguous authored volume name", volume.Name)
		}
		volumes[volume.Name] = SensorReference{key, int8(family), int16(index)}
	}
	if len(volumes) != 31 || volumes["killvolume_pit"].Index != 284 || volumes["killvolume_transition"].Index != 285 {
		t.Fatal("independent kill-volume scope or preserved volumes changed", volumes)
	}
	pairs := map[StorySensorKey]SensorReference{}
	for _, controller := range fixture.Controllers {
		var key uint32
		var family, index int
		if _, err := fmt.Sscanf(controller.Key, "%x:%d:%d", &key, &family, &index); err != nil {
			t.Fatal("invalid independent controller key", controller, err)
		}
		if family != 30 {
			continue
		}
		source, found := volumes[strings.TrimPrefix(controller.Name, "t_")]
		if key != echoTracker || !found || source.Index == 284 || source.Index == 285 {
			t.Fatal("controller lacks a distinct named arena volume", controller)
		}
		pairs[StorySensorKey{key, family, index}] = source
	}
	if len(pairs) != 29 {
		t.Fatal("independent arena scope changed", len(pairs))
	}
	return pairs
}

func assertEchoArenaSafeAuthority(t *testing.T, core *selectedAccountCore, pairs map[StorySensorKey]SensorReference) {
	t.Helper()
	for key, source := range pairs {
		state, ok := core.MissionAuthority[key].(TriggerGroupState)
		if !ok || state.Source != source || state.Unknown08 != 0 {
			t.Fatal("arena constructor or continuation lost its exact removal", key, state, ok)
		}
	}
	for key := range core.MissionAuthority {
		if key.Key == echoTracker && key.Variant == 58 {
			t.Fatal("policy directly changed an authored volume", key)
		}
	}
}

// Actual admission and the serving snapshot must publish exactly 29 typed
// removals. The independent fall/transition primitives receive no command.
func TestEchoInitialSafeArenaPublishesExactControllerSources(t *testing.T) {
	pairs := echoAuthoredArenaRemovalPairs(t)
	selection := installedStrikeActivities[294].Selection
	main := newPeerPublicationSession(t, NewRegistry(), nil, "echo-initial-safe")
	_, _ = main.resourceActivity.selectActivity(selection)
	session, _ := admitGeneratedMissionForTest(t, main, "primary", selection)
	defer session.retireSelectedAccountCore()
	core := session.selectedCore
	for _, current := range []int32{224, 168, 104, 200} {
		body, err := core.buildDestinationSensorSnapshot(current, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for key, record := range records {
			if key.Variant != 30 {
				continue
			}
			r := newBubbleReader(record.Data)
			r.bit() // The reset bit belongs to this scene publication.
			if !r.bit() {
				if record.Bits != 2 || r.err != nil {
					t.Fatal("unrelated controller received a payload", current, key)
				}
				continue
			}
			count++
			// Independent native8080040e: 32/7/16-bit scoped source followed
			// by a signed two-bit operation biased by one.
			source := SensorReference{uint32(r.u(32)), int8(r.u(7)) - 1, int16(uint16(r.u(16)) ^ 0x8000)}
			operation := int(r.u(2)) - 1
			if current != 200 || pairs[key] != source || operation != 0 || record.Bits != 59 || r.err != nil {
				t.Fatal("serving publication changed another source or operation", current, key, source, operation)
			}
			if key.Index == 126 && hex.EncodeToString(record.Data) != "e6a41f85ddc09320" {
				t.Fatal("kv80 differs from its independently decoded native golden")
			}
		}
		want := 0
		if current == 200 {
			want = len(pairs)
		}
		if count != want {
			t.Fatal("serving snapshot omitted or added a controller", current, count, want)
		}
	}
	assertEchoArenaSafeAuthority(t, core, pairs)
}

func TestEchoInitialSafeArenaSurvivesAdmissionReentryAndCheckpoint(t *testing.T) {
	pairs := echoAuthoredArenaRemovalPairs(t)
	// Safety commands precede positive population demand after readiness; the
	// constructor alone could have run before the default map entities existed.
	commands, err := echoChamberPopulation("arena_initial", nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[StorySensorKey]bool{}
	populationStarted := false
	for _, command := range commands {
		if command.Family != 30 {
			populationStarted = true
			continue
		}
		key, err := command.sensorKey("echo-chamber")
		state, ok := command.State.(TriggerGroupState)
		if err != nil || populationStarted || !ok || pairs[key] != state.Source || state.Unknown08 != 0 || seen[key] {
			t.Fatal("opening population precedes, duplicates or changes safety", command, err)
		}
		seen[key] = true
	}
	if len(seen) != len(pairs) || !populationStarted {
		t.Fatal("opening did not retain both safety and actual enemies")
	}
	trial, activity, project := newEchoBossProjectionTrial(t)
	core := activity.sockets[0].selectedCore
	assertEchoArenaSafeAuthority(t, core, pairs)
	echoCheckpointDeposit(trial, "initial_deposit")
	project()
	assertEchoArenaSafeAuthority(t, core, pairs)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	project()
	assertEchoArenaSafeAuthority(t, core, pairs)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	project()
	assertEchoArenaSafeAuthority(t, core, pairs)
	state := trial.runtime.Snapshot().State
	if state["southernGate"] != float64(3) || state["northernGate"] != true || state["bossCycle"] != float64(1) || state["bossWindowOpen"] != false {
		t.Fatal("safe reentry changed earned progress or borrowed a window", state)
	}
	pending := len(trial.runtime.Snapshot().Pending)
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	if len(trial.runtime.Snapshot().Pending) != pending {
		t.Fatal("duplicate readiness reissued admission")
	}
	trial.death()
	restored, _ := trial.resetRetry(200)
	assertEchoArenaSafeAuthority(t, restored, pairs)
	if next := trial.runtime.Snapshot().State; next["phase"] != "arena" || next["bossAdmitted"] != false || next["southernGate"] != float64(3) || next["northernGate"] != true {
		t.Fatal("safe checkpoint changed the established attempt boundary", next)
	}
}
