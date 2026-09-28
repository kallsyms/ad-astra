//go:build offlineaudit

package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// This opt-in diagnostic invokes current scene generation after a real owned
// admission. It does not replay client traffic or install retail authority.
func TestOfflineMissionSceneAudit(t *testing.T) {
	path := os.Getenv("D1_AUDIT_OUTPUT")
	if path == "" {
		t.Skip("set D1_AUDIT_OUTPUT")
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	output := json.NewEncoder(file)
	write := func(name, stage string, body []byte) {
		t.Helper()
		if err := output.Encode(map[string]any{"name": name, "stage": stage, "body_hex": hex.EncodeToString(body)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name      string
		selection DirectorSelection
		index     int32
		public    bool
	}{
		{"restoration-dock", restorationActivity, 104, false},
		{"dark-lunar", darkWithinActivity, 64, false},
		{"warmind-terrestrial", warmindActivity, 72, false},
		{"public-steppes", cosmodromePatrolActivity, 56, true},
		{"public-mothyards", cosmodromePatrolActivity, 48, true},
		{"public-shore", cosmodromePatrolActivity, 88, true},
		{"public-venus", venusIshtarActivity, 80, true},
		{"lair-refinery", devilsLairActivity, 152, false},
		{"lair-blast", devilsLairActivity, 16, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, test.name)
			_, _ = main.resourceActivity.selectActivity(test.selection)
			session, _ := admitGeneratedMissionForTest(t, main, "primary", test.selection)
			if test.public {
				session, _ = admitGeneratedMissionForTest(t, main, "ambient", test.selection)
			}
			core := session.selectedCore
			// A declared deterministic input, not a captured spawn seed.
			core.MissionSeed = 0x8123456789abcdef
			if test.public {
				core.PublicWorld.Seed = core.MissionSeed
				if err := session.claimPublicScene(core, test.index); err != nil {
					t.Fatal(err)
				}
			}
			for _, stage := range []string{"initial", "refresh", "reentry"} {
				body, err := core.buildDestinationSensorSnapshot(test.index, stage != "refresh", stage != "refresh")
				if err != nil {
					t.Fatal(err)
				}
				write(test.name, stage, body)
				core.Published = true
			}
		})
	}
	for _, scene := range []string{"refinery", "blast", "lair"} {
		body, err := devilsCheckpointCompleteScene(scene)
		if err != nil {
			t.Fatal(err)
		}
		write("lair-"+scene, "checkpoint-template", body)
	}
}

// Bounded projector traces exercise current state composition and publication.
// Named effects are explicit stimuli; this does not validate their sensor gates.
func TestOfflineMissionEffectsAudit(t *testing.T) {
	path := os.Getenv("D1_AUDIT_OUTPUT")
	if path == "" {
		t.Skip("set D1_AUDIT_OUTPUT")
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	output := json.NewEncoder(file)
	reference, err := devilsLairProjectionCache()
	if err != nil {
		t.Fatal(err)
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, "offline-lair-effects")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	mission := &activityInstance{kind: "devils-lair", id: "offline-lair-effects"}
	main.activity = mission
	session, _ := admitGeneratedMissionForTest(t, main, "primary", devilsLairActivity)
	if err := session.attachGeneratedMission("devils-lair"); err != nil {
		t.Fatal(err)
	}
	core := session.selectedCore
	core.MissionSeed = 0x8123456789abcdef
	initial, err := core.buildDestinationSensorSnapshot(152, true, true)
	if err != nil {
		t.Fatal(err)
	}
	session.outbound = make(chan outboundBatch, 1)
	index := int32(152)
	for _, effect := range []string{
		"objective.activate/devils_lair_reach_refinery",
		"encounter.activate/devils_lair_refinery_trash",
		"encounter.activate/devils_lair_refinery_playfight",
		"objective.activate/devils_lair_barrier",
		"objective.activate/devils_lair_defend_barrier",
		"encounter.activate/devils_lair_refinery_1a",
		"objective.complete/devils_lair_refinery_wave_1",
		"encounter.activate/devils_lair_refinery_2a",
		"objective.complete/devils_lair_refinery_wave_2",
		"encounter.activate/devils_lair_refinery_3a",
		"objective.complete/devils_lair_refinery_wave_3",
		"objective.activate/devils_lair_reach_blast",
		"objective.activate/devils_lair_walker",
		"encounter.activate/devils_lair_walker",
		"encounter.activate/devils_lair_walker_route_0",
		"encounter.activate/devils_lair_walker_route_1",
		"encounter.activate/devils_lair_walker_release",
		"encounter.activate/devils_lair_walker_depart",
	} {
		if effect == "objective.activate/devils_lair_walker" {
			index = 16
			initial, err = core.buildDestinationSensorSnapshot(16, true, true)
			if err != nil {
				t.Fatal(err)
			}
		}
		commands, err := devilsLairEffectCommands(effect)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		completed := make(chan error, 1)
		go func() { completed <- mission.projectStoryCommands(ctx, effect, commands) }()
		var generated []string
		select {
		case batch := <-session.outbound:
			for _, message := range batch.messages {
				response, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				generated = append(generated, hex.EncodeToString(response.Body))
			}
			batch.done <- nil
		case <-ctx.Done():
			t.Fatal("projector did not publish", effect)
		}
		if err := <-completed; err != nil {
			t.Fatal(err)
		}
		cancel()
		var expected []string
		for _, row := range devilsLairProjectionRows[effect] {
			expected = append(expected, hex.EncodeToString(reference.rows[row].Body))
		}
		refresh, err := core.buildDestinationSensorSnapshot(index, false, false)
		if err != nil {
			t.Fatal(err)
		}
		reentry, err := core.buildDestinationSensorSnapshot(index, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := output.Encode(map[string]any{"effect": effect, "generated": generated, "reference": expected, "initial": hex.EncodeToString(initial),
			"refresh": hex.EncodeToString(refresh), "reentry": hex.EncodeToString(reentry)}); err != nil {
			t.Fatal(err)
		}
		initial = nil
	}
}
