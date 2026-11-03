package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type skywatchNativePacket struct {
	Frame int
	Kind  SelectedAccountKind
	Body  string `json:"body_hex"`
	Hash  string `json:"body_sha256"`
}

func skywatchNativeWindows(t *testing.T) [][]skywatchNativePacket {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-skywatch-public-target/native-window.json")
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != "f85f3bbba5972e1111500d729dd9cea9a9e8f12707b017118a54e9f60b8dc948" {
		t.Fatal("independent native window changed")
	}
	var fixture struct {
		Windows []struct{ Packets []skywatchNativePacket }
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	var windows [][]skywatchNativePacket
	for _, window := range fixture.Windows {
		windows = append(windows, window.Packets)
	}
	if len(windows) != 2 {
		t.Fatal("missing repeated native admission")
	}
	return windows
}

func (packet skywatchNativePacket) raw(t *testing.T) []byte {
	t.Helper()
	body, err := hex.DecodeString(packet.Body)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if hex.EncodeToString(digest[:]) != packet.Hash {
		t.Fatal("native schema body changed", packet.Frame)
	}
	return body
}

func skywatchNativeAuthority(t *testing.T, packet skywatchNativePacket, token uint64) worldAuthority {
	t.Helper()
	authority, ok := decodeWorldAuthority(packet.raw(t))
	if !ok {
		t.Fatal("native C15 did not decode", packet.Frame)
	}
	// Each captured nonzero Requested owner is this auxiliary's issued lease.
	// Only its opaque owner is remapped to the disposable authenticated service.
	if authority.Requested != nil && authority.Requested.Peer != nil && authority.Requested.Peer.Owner != 0 {
		authority.Requested.Peer.Owner = token
	}
	return authority
}

func skywatchUniqueSceneKeys(t *testing.T, index int32) map[StorySensorKey]bool {
	t.Helper()
	scene, err := destinationPackageScene("patrol_world", index)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[StorySensorKey]bool{}
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if key.Variant == 32 || key.Variant == 39 {
			keys[key] = true
		}
	}
	if len(keys) == 0 {
		t.Fatal("missing independently authored scene controllers")
	}
	return keys
}

func skywatchEncodedPreloadReady(t *testing.T, rows []SelectedAccountResponse, token uint64) bool {
	t.Helper()
	public, private := skywatchUniqueSceneKeys(t, 0), skywatchUniqueSceneKeys(t, 72)
	publicFound, targetMembership := false, false
	for _, row := range rows {
		switch row.RowKind {
		case SASensorAuthUpdate:
			stream, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if private[record.Key] && !public[record.Key] {
					t.Fatal("encoded publication contains private-context controllers")
				}
				publicFound = publicFound || public[record.Key] && !private[record.Key]
			}
		case SAReplicateMembership:
			membership, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("encoded membership did not decode")
			}
			for _, slot := range membership.Slots {
				if slot.Authority == nil || slot.Authority.Requested == nil || slot.Authority.Requested.Index != 0 {
					continue
				}
				current := slot.Authority.Current
				peer := slot.Authority.Requested.Peer
				if current == nil || current.Index != 72 || peer == nil || peer.Owner != 0 && peer.Owner != token {
					t.Fatal("encoded target membership lost exact private context or local owner")
				}
				targetMembership = true
			}
		}
	}
	return publicFound && targetMembership
}

func TestSkywatchNativePublicationLacksRequestedPublicControllers(t *testing.T) {
	public, private := skywatchUniqueSceneKeys(t, 0), skywatchUniqueSceneKeys(t, 72)
	for _, packets := range skywatchNativeWindows(t) {
		records := 0
		for _, packet := range packets {
			if packet.Kind != SASensorAuthUpdate {
				continue
			}
			stream, err := parseSensorInitializationRecords(packet.raw(t))
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				records++
				if public[record.Key] && !private[record.Key] {
					t.Fatal("original native window unexpectedly published target controllers")
				}
			}
		}
		if records == 0 {
			t.Fatal("native window has no decoded sensor publication")
		}
	}
}

func TestSkywatchNativePrivateContextPreloadsUnboundPublicTarget(t *testing.T) {
	for _, packets := range skywatchNativeWindows(t) {
		t.Run("native-first-frame-"+strconv.Itoa(packets[0].Frame), func(t *testing.T) {
			a, main, _, _ := postResetPreloadTrial(t, false)
			fresh := admitFreshPreloadService(t, main)
			core := fresh.selectedCore
			first := skywatchNativeAuthority(t, packets[0], core.Join.ServiceToken)
			if first.Current == nil || first.Current.Index != 72 || first.Current.Hash != 0xb60fcbec || first.Current.Peer != nil ||
				first.Requested == nil || first.Requested.Index != 0 || first.Requested.Hash != 0xea3edd0c ||
				first.Requested.Peer == nil || first.Requested.Peer.Role != 1 || first.Requested.Peer.Owner != 0 ||
				first.State == nil || *first.State != 3 {
				t.Fatal("native first admission lost private context/public target")
			}
			private, err := destinationPackageScene("will-of-crota", 72)
			if err != nil {
				t.Fatal(err)
			}
			public, err := destinationPackageScene("will-of-crota", 0)
			if err != nil {
				t.Fatal(err)
			}
			if private.Public == nil || *private.Public || public.Public == nil || !*public.Public ||
				a.missionAdapter().WorldSceneRole(core, 0) != 0 {
				t.Fatal("authored policy no longer describes an unbound public target")
			}
			ledger := core.Allocated
			// The original full C15 uses owner zero and can pass through the
			// authenticated production handler without changing any schema byte.
			rows := runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken,
				SAClientAuthoritativeDataUpdate, packets[0].raw(t), 0))
			t.Logf("first publication: retained scene=%v target=%v visited=%v responses=%d", core.AuxiliaryScene,
				core.AuxiliaryTarget, core.VisitedScenes, len(rows))
			if core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 0 || core.AuxiliaryScene == nil || core.AuxiliaryScene.Index != 0 {
				t.Fatal("unbound public admission lost Skywatch target and published private context")
			}
			// The initial controller snapshot and ordinary target membership
			// can belong to separate scheduled publications. Keep the writer
			// active until both have actually reached the wire.
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			for !skywatchEncodedPreloadReady(t, rows, core.Join.ServiceToken) {
				batch := nextStoryBatch(t, ctx, fresh)
				rows = append(rows, feedbackBatchRows(t, batch)...)
				if err := finishStoryBatch(fresh, batch); err != nil {
					t.Fatal(err)
				}
			}
			for _, packet := range packets[1:] {
				if packet.Kind != SAClientAuthoritativeDataUpdate {
					continue
				}
				update := skywatchNativeAuthority(t, packet, core.Join.ServiceToken)
				runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, update))
			}
			if fresh.activity != nil || fresh.restorationSocket != 0 || a.sockets[0] == fresh || a.sockets[1] == fresh ||
				core.ClientSceneInitialized || core.VisitedScenes[72] || !reflect.DeepEqual(ledger, core.Allocated) {
				t.Fatal("preload claimed a story role/private Current or allocated committed scene")
			}
			if reference, committed := core.sceneReference(&fresh.towerBubble); reference == nil || reference.Index != 0 || committed {
				t.Fatal("context Current or readiness became public Current authority")
			}
			if core.Story.RequestState != 3 {
				t.Fatal("sparse state2 regressed native stage3")
			}
			core.PublicWorld.mu.Lock()
			publicOwner, privateOwner := core.PublicWorld.Owners[0], core.PublicWorld.Owners[72]
			core.PublicWorld.mu.Unlock()
			if !publicOwner.matches(fresh, core) || privateOwner.matches(fresh, core) {
				t.Fatal("preload resource owner is not scoped to Skywatch")
			}
			// This is an explicit test-only current commit, absent from the
			// retained native window. Readiness alone above never made it so.
			current := cloneWorldReference(first.Requested)
			current.Peer.Owner = core.Join.ServiceToken
			runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, worldAuthority{Current: current, State: resourcePointer(int8(5))}))
			if reference, committed := core.sceneReference(&fresh.towerBubble); reference == nil || reference.Index != 0 || !committed ||
				!core.ClientSceneInitialized || core.Globals.ReferenceIndex != 0 || fresh.activity != nil {
				t.Fatal("actual owned Current could not initialize the unbound public scene")
			}
		})
	}
}

func TestSkywatchPublicTargetStaysWithFirstAdmission(t *testing.T) {
	_, main, _, _ := postResetPreloadTrial(t, false)
	fresh := admitFreshPreloadService(t, main)
	core := fresh.selectedCore
	first := skywatchNativeAuthority(t, skywatchNativeWindows(t)[0][0], core.Join.ServiceToken)
	runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, first))
	target := *core.AuxiliaryTarget
	// A repeated first C03 is an ACK, not a new admission/target decision.
	body, err := core.Join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, SAJoinRequest, body, 0))
	switchTarget := first
	switchTarget.Requested = cloneWorldReference(capturedPostResetPreload(t, core.Join.ServiceToken)[0].Requested)
	runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, switchTarget))
	if fresh.selectedCore != core || *core.AuxiliaryTarget != target || fresh.activity != nil || core.VisitedScenes[88] || core.VisitedScenes[72] {
		t.Fatal("same admission/late target intent changed the public scene lifetime")
	}
	// A foreign lease cannot reinterpret a retained local preload.
	foreign := cloneWorldReference(first.Requested)
	foreign.Peer.Owner = core.Join.ServiceToken + 1
	if err := fresh.bindStoryWorld(worldAuthority{Requested: foreign}); err != nil {
		t.Fatal(err)
	}
	fresh.mu.Lock()
	err = fresh.validatePublicWorldReferences(core, worldAuthority{Requested: foreign})
	fresh.mu.Unlock()
	if err == nil || *core.AuxiliaryTarget != target {
		t.Fatal("late foreign owner acquired the target")
	}
	leave := NewSelectedAccountRequest(fresh.serviceToken, SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0)
	lease := main.activityServiceLeases[fresh.id]
	runCheckpointExpiryRequest(t, fresh, leave)
	if fresh.selectedCore != nil || main.activityServiceLeases[fresh.id] != lease {
		t.Fatal("unbound leave lost reusable public service lease")
	}
	if err := fresh.observeResourceJoin(t.Context(), NewSelectedAccountRequest(fresh.serviceToken, SAJoinRequest, body, 0).Marshal()); err != nil {
		t.Fatal(err)
	}
	runCheckpointExpiryRequest(t, fresh, NewSelectedAccountRequest(fresh.serviceToken, SAJoinRequest, body, 0))
	if fresh.selectedCore == core || fresh.selectedCore.AuxiliaryTarget != nil {
		t.Fatal("new admission inherited departed target")
	}
	runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, switchTarget))
	if fresh.selectedCore.AuxiliaryTarget == nil || fresh.selectedCore.AuxiliaryTarget.Index != 88 || fresh.restorationSocket != 4 {
		t.Fatal("genuine readmission could not select another authored public target")
	}
}

func TestSkywatchTargetRejectsUnvalidatedIntent(t *testing.T) {
	for _, name := range []string{"foreign owner", "malformed peer record", "malformed authority", "private target", "public current", "missing peer", "wrong peer role"} {
		t.Run(name, func(t *testing.T) {
			_, main, _, _ := postResetPreloadTrial(t, false)
			fresh := admitFreshPreloadService(t, main)
			core := fresh.selectedCore
			first := skywatchNativeAuthority(t, skywatchNativeWindows(t)[0][0], core.Join.ServiceToken)
			if name == "malformed authority" {
				if err := fresh.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(fresh.serviceToken, SAClientAuthoritativeDataUpdate, []byte{0xff}, 0)); err == nil || core.AuxiliaryTarget != nil {
					t.Fatal("malformed authority installed a target")
				}
				return
			}
			switch name {
			case "foreign owner":
				first.Requested.Peer.Owner = core.Join.ServiceToken + 1
			case "malformed peer record":
				first.Requested.Peer.Record = []byte{1}
			case "private target":
				first.Requested.bubbleReference = first.Current.bubbleReference
			case "public current":
				first.Current = cloneWorldReference(first.Requested)
			case "missing peer":
				first.Requested.Peer = nil
			case "wrong peer role":
				first.Requested.Peer.Role = 0
			}
			err := fresh.bindStoryWorld(first)
			if name == "malformed peer record" && err == nil {
				t.Fatal("malformed descriptor accepted target")
			}
			if core.AuxiliaryTarget != nil {
				t.Fatal("unvalidated intent installed a target")
			}
			if name == "public current" {
				runCheckpointExpiryRequest(t, fresh, postResetPreloadRequest(fresh, first))
				if core.AuxiliaryScene == nil || core.AuxiliaryScene.Index != 0 || core.Globals.ReferenceIndex != 0 || fresh.activity != nil {
					t.Fatal("ordinary unbound public source-first admission changed")
				}
			}
		})
	}
}

func TestSkywatchFailedInitialPublicationRetainsTargetAndSchemaRetry(t *testing.T) {
	_, main, _, _ := postResetPreloadTrial(t, false)
	fresh := admitFreshPreloadService(t, main)
	core := fresh.selectedCore
	first := skywatchNativeWindows(t)[0][0]
	request := NewSelectedAccountRequest(fresh.serviceToken, SAClientAuthoritativeDataUpdate, first.raw(t), 0)
	wait, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	fresh.conn = &storyPartialWriteConn{fail: true}
	done := make(chan error, 1)
	go func() { done <- fresh.handleGeneratedStory(t.Context(), request) }()
	failed := nextStoryBatch(t, wait, fresh)
	if err := finishStoryBatch(fresh, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	case <-wait.Done():
		t.Fatal(wait.Err())
	}
	if core.AuxiliaryTarget == nil || core.AuxiliaryTarget.Index != 0 || core.VisitedScenes[72] || core.ClientSceneInitialized || fresh.activity != nil {
		t.Fatal("failed publication lost target or admitted private context")
	}
	fresh.conn = &storyPartialWriteConn{}
	go func() { done <- fresh.handleGeneratedStory(t.Context(), request) }()
	retry := nextStoryBatch(t, wait, fresh)
	beforeRows, afterRows := feedbackBatchRows(t, failed), feedbackBatchRows(t, retry)
	if len(beforeRows) != len(afterRows) {
		t.Fatal("failed initial publication changed frozen row count")
	}
	// The generic initial baseline reserves new transport contexts on retry.
	// Its schema rows, admitted target and authority allocation must survive.
	for index, before := range beforeRows {
		after := afterRows[index]
		if before.RowKind != after.RowKind || before.ServiceToken != after.ServiceToken || !reflect.DeepEqual(before.Body, after.Body) {
			t.Fatalf("failed initial publication changed schema row %d", index)
		}
	}
	if err := finishStoryBatch(fresh, retry); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case batch := <-fresh.outbound:
			if err := finishStoryBatch(fresh, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			if core.AuxiliaryTarget.Index != 0 || !core.VisitedScenes[0] || core.VisitedScenes[72] || core.ClientSceneInitialized {
				t.Fatal("successful retry changed preload/Current boundary")
			}
			return
		case <-wait.Done():
			t.Fatal(wait.Err())
		}
	}
}
