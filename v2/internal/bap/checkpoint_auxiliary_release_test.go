package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type queenSourceReleasePacket struct {
	Frame      int
	Connection int
	Kind       uint32
	BodyHex    string `json:"body_hex"`
	BodySHA256 string `json:"body_sha256"`
}

func queenSourceReleasePackets(t *testing.T) map[int]queenSourceReleasePacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/queen-checkpoint-source-release.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string `json:"source_sha256"`
		Records []queenSourceReleasePacket
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "1e7e3a0aea3e39997ebe1f329137ee362e2aca8b76c7eaa585d2b3dff541a90f" || len(fixture.Records) != 4 {
		t.Fatal("Queen10 source-release provenance changed")
	}
	packets := make(map[int]queenSourceReleasePacket)
	for _, packet := range fixture.Records {
		packets[packet.Frame] = packet
	}
	return packets
}

func (p queenSourceReleasePacket) request(t *testing.T, source *Session) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(p.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != p.BodySHA256 || p.Connection != 3 {
		t.Fatal("Queen10 source-release body changed", p.Frame, err)
	}
	return NewSelectedAccountRequest(source.serviceToken, SelectedAccountKind(p.Kind), body, 0)
}

// Constructor admission remains real. Only the native peer owner tokens are
// rebound to its fresh authenticated C03 identities; private peer profiles are
// omitted. Current32 belongs to source3, Requested224 belongs to source2.
func queenSourceReleaseTrial(t *testing.T, begin bool) (playerLifecycleTrial, *Session) {
	t.Helper()
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	trial := queenPlayerLifecycleTrial(t)
	contextSource, _ := admitTriggerReporter(t, trial.main, t.Name()+"-context", 903)
	runQueenAuxiliaryAccountRequest(t, contextSource, NewSelectedAccountRequest(contextSource.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := bubbleReference{Ordinal: 32, Index: 32, Hash: 0xee9a1f90, Kind: 1}
	public := bubbleReference{Ordinal: 224, Index: 224, Hash: EmptyDefinitionHash, Kind: 1}
	queenAuxiliaryCurrent(t, contextSource, &worldReference{bubbleReference: public})
	for _, source := range []*Session{trial.primary, trial.world, contextSource} {
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{
			Current:   &worldReference{bubbleReference: current, Peer: &worldPeer{Role: 2, Owner: trial.world.selectedCore.Join.ServiceToken}},
			Requested: &worldReference{bubbleReference: public, Peer: &worldPeer{Role: 2, Owner: contextSource.selectedCore.Join.ServiceToken}},
		})
		runQueenAuxiliaryAccountRequest(t, source, NewSelectedAccountRequest(source.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	}
	if reference, committed := trial.world.selectedCore.auxiliarySceneReference(nil); !committed || reference == nil || reference.bubbleReference != current {
		t.Fatal("same-source manager lost its actual owned Current")
	}
	if reference, committed := contextSource.selectedCore.auxiliarySceneReference(nil); committed || reference == nil || reference.bubbleReference != public {
		t.Fatal("context manager borrowed foreign Current32 authority")
	}
	if begin {
		trial.sense(t, "2506")
		trial.death(t, trial.world)
		trial.stopCountdown(t)
		runPostResetCheckpointAction(t, trial.primary, func() error {
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			return trial.activity.checkpoint.beginNow(t.Context(), trial.activity, trial.primary)
		})
		if trial.activity.checkpoint.state == nil || trial.activity.checkpoint.state.step != 1 {
			t.Fatal("owned actual death did not begin the checkpoint")
		}
	}
	return trial, contextSource
}

func TestCheckpointQueenSourceReleaseFullNativePrefix(t *testing.T) {
	trial, contextSource := queenSourceReleaseTrial(t, true)
	packets := queenSourceReleasePackets(t)
	before := trial.activity.game.Snapshot()
	oldCore := trial.world.selectedCore
	for _, frame := range []int{1830, 1836} {
		runQueenAuxiliaryAccountRequest(t, trial.world, packets[frame].request(t, trial.world))
	}
	release := oldCore.checkpointAuxiliaryRelease
	lineage := trial.world.towerBubble.entityReleases[4]
	if release == nil || lineage == nil || !lineage.membershipWithdrawn || lineage.pendingClaim == nil || trial.world.towerBubble.purgeReceived || trial.world.towerBubble.current.Ordinal != -1 {
		t.Fatal("full prefix did not retain exactly the committed release without inventing purge")
	}
	// The other native manager owns224. Its identical source4 mask cannot
	// turn its foreign32 context into a same-source checkpoint permission.
	runQueenAuxiliaryAccountRequest(t, contextSource, packets[1830].request(t, contextSource))
	if contextSource.selectedCore.checkpointAuxiliaryRelease != nil {
		t.Fatal("foreign context retained the other manager's source release")
	}
	for _, frame := range []int{1841, 1842} {
		runQueenAuxiliaryAccountRequest(t, trial.world, packets[frame].request(t, trial.world))
	}
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.core == nil || proof.core == oldCore || proof.requested == nil || proof.requested.applied || trial.world.activity != nil || trial.world.restorationSocket != 0 {
		t.Fatal("ordinary C0e lost same-source lease or admitted one-shot before acquisition")
	}
	queenAuxiliaryPrimaryAcquisition(t, trial)
	pending := trial.activity.checkpoint.auxiliaryReloads[trial.world].requested
	if pending == nil || pending.prepared == nil || !pending.prepared.written || !pending.applied || !trial.world.selectedCore.PeerWithdrawn || trial.world.selectedCore.ClientSceneInitialized {
		t.Fatal("one-shot did not continue after primary whole acquisition or fabricated new Current")
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || len(trial.events(t, "strike.checkpoint.retry")) != 0 || trial.activity.checkpoint.state.step != 3 {
		t.Fatal("auxiliary release bypassed actual Current/State5/fresh-player convergence")
	}
}

func TestCheckpointQueenSourceReleaseIndependentOrdering(t *testing.T) {
	for _, order := range []string{"empty_abdication_then_entities", "entities_then_abdication", "primary_acquires_between_release_fragments"} {
		t.Run(order, func(t *testing.T) {
			trial, _ := queenSourceReleaseTrial(t, true)
			packets := queenSourceReleasePackets(t)
			empty := make([]byte, entityMaskBytes+1)
			empty[0] = 4
			if order == "entities_then_abdication" {
				runQueenAuxiliaryAccountRequest(t, trial.world, packets[1836].request(t, trial.world))
				if trial.world.selectedCore.checkpointAuxiliaryRelease != nil {
					t.Fatal("entity claim alone manufactured a committed source withdrawal")
				}
			}
			runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, 0x20, empty, 0))
			if trial.world.selectedCore.checkpointAuxiliaryRelease == nil {
				t.Fatal("empty own abdication lost the admitted release lineage")
			}
			if order == "primary_acquires_between_release_fragments" {
				queenAuxiliaryPrimaryAcquisition(t, trial)
			}
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[1836].request(t, trial.world))
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[1841].request(t, trial.world))
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[1842].request(t, trial.world))
			proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
			if proof.activity == nil || proof.requested == nil {
				t.Fatal("independent release/acquisition order lost admitted source intent")
			}
			if order != "primary_acquires_between_release_fragments" {
				queenAuxiliaryPrimaryAcquisition(t, trial)
			}
			if !proof.requested.applied || proof.requested.prepared == nil || !proof.requested.prepared.written {
				t.Fatal("native one-shot required an auxiliary resend")
			}
		})
	}
}

func TestCheckpointQueenSourceReleaseFailedWholeWriteCannotPin(t *testing.T) {
	trial, _ := queenSourceReleaseTrial(t, true)
	packets := queenSourceReleasePackets(t)
	core, before := trial.world.selectedCore, trial.world.towerBubble.current
	fault := &checkpointAuxiliaryFaultConn{}
	fault.fail.Store(true)
	trial.world.conn = fault
	err := trial.world.handleSelectedAccount(trial.world.lifetime, Plaintext{Payload: packets[1830].request(t, trial.world).Marshal()})
	if err == nil || fault.failures.Load() == 0 || core.checkpointAuxiliaryRelease != nil || trial.world.towerBubble.current != before || trial.world.towerBubble.entityReleases[4] != nil {
		t.Fatal("partial release write acquired committed release permission", err)
	}
}

func TestCheckpointQueenSourceReleaseRejectsSupersededScope(t *testing.T) {
	for _, change := range []string{"cancel", "source_core", "primary_core", "source_lease", "source_epoch", "sensor_generation", "source_occurrence"} {
		t.Run(change, func(t *testing.T) {
			trial, _ := queenSourceReleaseTrial(t, true)
			packets := queenSourceReleasePackets(t)
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[1830].request(t, trial.world))
			if trial.world.selectedCore.checkpointAuxiliaryRelease == nil {
				t.Fatal("fixture did not capture the committed release")
			}
			switch change {
			case "cancel":
				trial.activity.mu.Lock()
				trial.activity.checkpoint.cancel()
				trial.activity.mu.Unlock()
			case "source_core":
				trial.world.mu.Lock()
				copy := *trial.world.selectedCore
				trial.world.selectedCore = &copy
				trial.world.mu.Unlock()
			case "primary_core":
				trial.primary.mu.Lock()
				copy := *trial.primary.selectedCore
				trial.primary.selectedCore = &copy
				trial.primary.mu.Unlock()
			case "source_lease":
				trial.main.mu.Lock()
				lease := trial.main.activityServiceLeases[trial.world.id]
				lease.Generation++
				trial.main.activityServiceLeases[trial.world.id] = lease
				trial.main.mu.Unlock()
			case "source_epoch":
				trial.world.mu.Lock()
				trial.world.towerBubble.sensorEpoch++
				trial.world.mu.Unlock()
			case "sensor_generation":
				trial.world.mu.Lock()
				trial.world.towerBubble.sensorOwners[4].generation++
				trial.world.mu.Unlock()
			case "source_occurrence":
				trial.world.mu.Lock()
				trial.world.selectedCore.PhaseScenes.occurrence++
				trial.world.mu.Unlock()
			}
			if proof := trial.world.prepareCheckpointAuxiliaryReload(t.Context(), trial.world.selectedCore); proof != nil {
				t.Fatal("superseded release retained checkpoint authorization")
			}
		})
	}
}

func TestCheckpointQueenSourceReleaseOrdinaryDepartureAndActualCurrent(t *testing.T) {
	t.Run("ordinary_departure", func(t *testing.T) {
		trial, _ := queenSourceReleaseTrial(t, false)
		packets := queenSourceReleasePackets(t)
		for _, frame := range []int{1830, 1836, 1841} {
			runQueenAuxiliaryAccountRequest(t, trial.world, packets[frame].request(t, trial.world))
		}
		if trial.world.selectedCore != nil || trial.world.resourceJoin != nil {
			t.Fatal("ordinary non-checkpoint release retained authentication")
		}
	})
	t.Run("accepted_full_reference_change_and_return", func(t *testing.T) {
		trial, _ := queenSourceReleaseTrial(t, true)
		packets := queenSourceReleasePackets(t)
		runQueenAuxiliaryAccountRequest(t, trial.world, packets[1830].request(t, trial.world))
		original := trial.world.selectedCore.checkpointAuxiliaryRelease
		if original == nil {
			t.Fatal("missing original release proof")
		}
		current := original.proof.current
		// Kind changes do not increment PhaseScenes' Index+Hash occurrence.
		// An accepted native C15 must invalidate the proof independently.
		current.Kind++
		queenAuxiliaryCurrent(t, trial.world, &worldReference{bubbleReference: current})
		if trial.world.selectedCore.checkpointAuxiliaryRelease != nil {
			t.Fatal("accepted full-reference change retained old release lineage")
		}
		queenAuxiliaryCurrent(t, trial.world, &worldReference{bubbleReference: original.proof.current})
		if trial.world.selectedCore.checkpointAuxiliaryRelease != nil {
			t.Fatal("same-tuple return resurrected a prior source release")
		}
	})
}

func TestCheckpointQueenSourceReleasePreservesNativeEnvelopeMask(t *testing.T) {
	trial, _ := queenSourceReleaseTrial(t, true)
	packets := queenSourceReleasePackets(t)
	for _, frame := range []int{1830, 1836, 1841, 1842} {
		request := packets[frame].request(t, trial.world)
		request.UnknownHeader = 2
		runQueenAuxiliaryAccountRequest(t, trial.world, request)
	}
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.core == nil || proof.requested == nil {
		t.Fatal("native sender mask discarded exact committed source release")
	}
	queenAuxiliaryPrimaryAcquisition(t, trial)
	if proof.requested.prepared == nil || !proof.requested.prepared.written || !proof.requested.applied {
		t.Fatal("native sender mask lost the exact one-shot continuation")
	}
}
