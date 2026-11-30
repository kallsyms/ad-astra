package bap

import (
	"fmt"
	"testing"
)

// The peer group relocates the same independently captured Darkblade wire
// layouts to encoded keys104..107. These are bounded selector test stimuli,
// not evidence of native Firewall allocation or individual victim identity.
func newActorCohortPeerTrial(t *testing.T) (*actorCohortTrial, []StorySensorKey) {
	t.Helper()
	trial := newActorCohortTrial(t)
	original := trial.scene.actorCohorts[0]
	var originalIDs, peerIDs []string
	var peerKeys []StorySensorKey
	for index, binding := range original.Actors {
		originalIDs = append(originalIDs, binding.ID)
		peer := binding
		peer.ID = fmt.Sprintf("later-member-%d", index)
		peer.key = StorySensorKey{sunlessCrypts, 2, 104 + index}
		trial.scene.bindings[peer.key] = peer
		peerIDs = append(peerIDs, peer.ID)
		peerKeys = append(peerKeys, peer.key)
		trial.primary.selectedCore.MissionAuthority[peer.key] = ActorSensorState{
			Enabled: false, Generation: resourcePointer(uint32(1)),
		}
	}
	// Resolve the opt-in declarations rather than manually injecting their
	// disabled-peer lists. The inactive later group deliberately comes first.
	trial.scene.actorCohorts = nil
	trial.scenes[24] = trial.scene
	spec := authoredStrikeSpec{Catalog: original.Catalog, ActorCohorts: []authoredStrikeActorCohort{
		{ID: "later-source-keys", Scene: trial.scene.ID, Actors: peerIDs, RequireDisabledPeers: true},
		{ID: original.ID, Scene: trial.scene.ID, Actors: originalIDs, RequireDisabledPeers: true},
	}}
	if err := resolveAuthoredStrikeActorCohorts(spec, trial.scenes); err != nil {
		t.Fatal("bounded same-wire peers were not resolved", err)
	}
	trial.scene = trial.scenes[24]
	if len(trial.scene.actorCohorts) != 2 || trial.scene.actorCohorts[0].ID != "later-source-keys" {
		t.Fatal("inactive-first selector fixture changed", trial.scene.actorCohorts)
	}
	for _, cohort := range trial.scene.actorCohorts {
		if len(cohort.Actors) != 4 || len(cohort.DisabledPeers) != 4 {
			t.Fatal("resolver omitted an indistinguishable source peer", cohort)
		}
	}
	return trial, peerKeys
}

func assertActorCohortPeerSerials(t *testing.T, trial *actorCohortTrial, original, later int) {
	t.Helper()
	for id, want := range map[string]int{"four-source-keys": original, "later-source-keys": later} {
		collected := trial.activity.actorCohorts[id]
		if collected == nil || len(collected.serials) != want {
			t.Fatalf("cohort %s retained wrong terminal receipts: got %+v, want %d", id, collected, want)
		}
	}
}

func TestAuthoredActorCohortPeersSelectEligibleGroupAfterInactiveGroup(t *testing.T) {
	t.Parallel()
	trial, _ := newActorCohortPeerTrial(t)
	trial.live(t)
	for index, key := range trial.keys {
		trial.kill(t, uint32(index))
		trial.sense(t, 6, 12, key)
	}
	trial.assert(t, 1, 4)
	assertActorCohortPeerSerials(t, trial, 4, 0)
	for index := range 4 {
		trial.kill(t, uint32(index))
	}
	trial.assert(t, 1, 4)
	assertActorCohortPeerSerials(t, trial, 4, 0)
}

func TestAuthoredActorCohortPeersRejectUnqualifiedAuthorityWithoutUpgradingSerial(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*actorCohortTrial, []StorySensorKey)
	}{
		{"one active peer", func(trial *actorCohortTrial, peers []StorySensorKey) {
			trial.primary.selectedCore.MissionAuthority[peers[0]] = ActorSensorState{
				Enabled: true, Generation: resourcePointer(uint32(1)),
			}
		}},
		{"both groups active", func(trial *actorCohortTrial, peers []StorySensorKey) {
			for _, key := range peers {
				trial.primary.selectedCore.MissionAuthority[key] = ActorSensorState{
					Enabled: true, Generation: resourcePointer(uint32(1)),
				}
			}
		}},
		{"absent peer", func(trial *actorCohortTrial, peers []StorySensorKey) {
			delete(trial.primary.selectedCore.MissionAuthority, peers[0])
		}},
		{"wrong peer state type", func(trial *actorCohortTrial, peers []StorySensorKey) {
			trial.primary.selectedCore.MissionAuthority[peers[0]] = SquadSensorState{}
		}},
		{"disabled peer without generation", func(trial *actorCohortTrial, peers []StorySensorKey) {
			trial.primary.selectedCore.MissionAuthority[peers[0]] = ActorSensorState{Enabled: false}
		}},
		{"disabled peer at generation zero", func(trial *actorCohortTrial, peers []StorySensorKey) {
			trial.primary.selectedCore.MissionAuthority[peers[0]] = ActorSensorState{
				Enabled: false, Generation: resourcePointer(uint32(0)),
			}
		}},
		{"disabled peer beyond supported generation", func(trial *actorCohortTrial, peers []StorySensorKey) {
			trial.primary.selectedCore.MissionAuthority[peers[0]] = ActorSensorState{
				Enabled: false, Generation: resourcePointer(uint32(0x80000000)),
			}
		}},
		{"active getters belong to an older generation", func(trial *actorCohortTrial, _ []StorySensorKey) {
			for _, key := range trial.keys {
				trial.primary.selectedCore.MissionAuthority[key] = ActorSensorState{
					Enabled: true, Generation: resourcePointer(uint32(2)),
				}
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial, peers := newActorCohortPeerTrial(t)
			trial.live(t)
			test.change(trial, peers)
			trial.kill(t, 0)
			trial.assert(t, 0, 1)
			assertActorCohortPeerSerials(t, trial, 0, 0)

			for _, key := range peers {
				trial.primary.selectedCore.MissionAuthority[key] = ActorSensorState{
					Enabled: false, Generation: resourcePointer(uint32(1)),
				}
			}
			for _, key := range trial.keys {
				trial.primary.selectedCore.MissionAuthority[key] = ActorSensorState{
					Enabled: true, Generation: resourcePointer(uint32(1)),
				}
			}
			trial.kill(t, 0)
			trial.assert(t, 0, 1)
			assertActorCohortPeerSerials(t, trial, 0, 0)

			// Fresh producer occurrences can complete the restored group; the
			// previously rejected occurrence cannot provide its fourth terminal.
			for index, key := range trial.keys {
				trial.kill(t, uint32(index+1))
				trial.sense(t, 6, 12, key)
				if index < 3 {
					trial.assert(t, 0, float64(index+2))
				}
			}
			trial.assert(t, 1, 5)
			assertActorCohortPeerSerials(t, trial, 4, 0)
		})
	}
}
