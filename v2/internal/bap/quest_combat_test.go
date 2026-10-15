package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func capturedHiveAcquisitionKill(t *testing.T) StoryIncident {
	t.Helper()
	encoded, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261014-story-quest-progression-base-dark-howl/against-hive-acquisition-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(encoded)) != "4adc3a7a76000b3080a3a03f62d2666adf7da9583a6d5f87bef06ee201304269" {
		t.Fatal("independent ordinary Hive kill contract changed")
	}
	var source struct {
		Retail struct {
			Kill struct {
				Frame   int      `json:"frame_order"`
				Events  []uint16 `json:"events"`
				Payload string   `json:"eventPayloadHex"`
			} `json:"ordinaryKill"`
		} `json:"actualRetail"`
	}
	if err := json.Unmarshal(encoded, &source); err != nil || source.Retail.Kill.Frame != 46567 {
		t.Fatal("missing native acquisition trigger", err)
	}
	payload, err := hex.DecodeString(source.Retail.Kill.Payload)
	if err != nil {
		t.Fatal(err)
	}
	return StoryIncident{Events: source.Retail.Kill.Events, Payload: payload}
}

func TestQuestHiveKillRequiresOwnedCurrentStartedScene(t *testing.T) {
	incident := capturedHiveAcquisitionKill(t)
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Header.Subject.Key != 0x200000000ef35ec8 ||
		report.Victim.Identity.CombatantNameHash == nil || *report.Victim.Identity.CombatantNameHash != 0x7f0881b5 {
		t.Fatal("native kill lost its source-qualified personal Hive identity", err)
	}
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"current", "unrelated publication", "wrong owner", "wrong destination", "wrong activity", "public stream", "retired", "not published", "not initialized", "not started", "ready only", "other content", "pending load", "pending scene", "handoff", "withdrawn"} {
		t.Run(name, func(t *testing.T) {
			policy := activityDefinitions[darkWithinActivity]
			activity := &activityInstance{kind: policy.Kind, selection: darkWithinActivity, policy: &policy}
			core := &selectedAccountCore{Selection: darkWithinActivity, Role: SelectedAccountPrimaryStream,
				Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}, MissionSeed: 1,
				Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: report.Context.Header.Subject.Key}}}
			core.combatAdmissionIdentity = missionCombatAdmissionIdentity(core.Join)
			player := initialPlayerSensorState(report.Context.Header.Subject.Key)
			player.Core = PlayerCore{ContentOrdinal: 7, Unknown08: true, Unknown09: true}
			key := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
			session := &Session{activity: activity, selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
			session.towerBubble.current = &bubbleReference{Index: 56}
			session.towerBubble.active = true
			activity.sockets[0] = session
			switch name {
			case "unrelated publication":
				core.MissionPublishing = true
			case "wrong owner":
				core.Join.Identity.CharacterKey++
			case "wrong destination":
				policy.Destination = "venus"
			case "wrong activity":
				activity.kind, policy.Kind = "ishtar-collective", "ishtar-collective"
			case "public stream":
				session.restorationSocket = 2
			case "retired":
				activity.retired = true
			case "not published":
				core.Published = false
			case "not initialized":
				core.ClientSceneInitialized = false
			case "not started":
				core.Story.Started = false
			case "ready only":
				player.Core.Unknown09 = false
			case "other content":
				player.Core.ContentOrdinal++
			case "pending load":
				core.PendingMissionSceneLoad = &WorldLoadReference{Index: 64}
			case "pending scene":
				session.towerBubble.pendingScene = []byte{1}
			case "handoff":
				session.towerBubble.handoff = true
			case "withdrawn":
				core.PeerWithdrawn = true
			}
			proof := activity.questCombatEvidence(session, SelectedAccountRequest{Kind: SAIncident, Body: body}, incident)
			want := name == "current" || name == "unrelated publication"
			if (proof != nil) != want {
				t.Fatalf("personal Hive evidence admitted=%v, want %v", proof != nil, want)
			}
			if proof != nil && (proof.CombatantHash != 0x7f0881b5 || proof.Destination != "cosmodrome" || proof.PayloadSHA256 != fmt.Sprintf("%x", sha256.Sum256(body))) {
				t.Fatal("fact changed the actual source payload or classification", proof)
			}
		})
	}
}
