package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type departedSnapshotPacket struct {
	Frame, Connection int
	Kind              SelectedAccountKind
	Header            uint32 `json:"unknown_header"`
	BodyHex           string `json:"body_hex"`
	BodySHA           string `json:"body_sha256"`
	CurrentOwner      int    `json:"current_peer_owner_role"`
}

func departedSnapshotPackets(t *testing.T) []departedSnapshotPacket {
	t.Helper()
	raw, err := os.ReadFile("testdata/departed-world-descriptive-snapshot.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string                   `json:"source_prefix_sha256"`
		Records []departedSnapshotPacket `json:"records"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Source != "c9a10a189384835e5bc8ebf5b3d86b43551b45c2f70efb5aab33fa7c16115c02" || len(fixture.Records) != 20 {
		t.Fatal("actual Queen18 outer-prefix provenance changed")
	}
	return fixture.Records
}

func (p departedSnapshotPacket) request(t *testing.T, sources map[int]*Session) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(p.BodyHex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != p.BodySHA {
		t.Fatal("snapshot fixture body changed", p.Frame, err)
	}
	if p.CurrentOwner != 0 {
		d, ok := decodeWorldAuthority(body)
		if !ok || d.Current == nil || d.Current.Peer == nil || d.Current.Peer.Owner != 0 {
			t.Fatal("normalized peer owner changed")
		}
		d.Current.Peer.Owner = binary.BigEndian.Uint64(sources[p.CurrentOwner].serviceToken[:])
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, d)
		body = w.Bytes()
	}
	return NewSelectedAccountRequest(sources[p.Connection].serviceToken, p.Kind, body, p.Header)
}

// The native siblings have identical C03 identities (ConnectionIdentity0),
// distinct service leases and distinct correlation IDs. Construct that relation
// before ordinary C03 admission; no admitted identity or role is rewritten.
func admitDepartedSnapshotWorld(t *testing.T, main *Session, name string, correlation uint32) *Session {
	t.Helper()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{id: name, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID,
		lifetime: t.Context(), outbound: make(chan outboundBatch, 8)}
	startTriggerAdmissionWriter(t, s)
	main.server.Registry.register(s)
	if err := s.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	join := SelectedAccountJoin{CorrelationID: correlation, ServiceToken: binary.BigEndian.Uint64(s.serviceToken[:]),
		Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(s.serviceToken, SAJoinRequest, body, 0)
	if err := s.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runQueenAuxiliaryAccountRequest(t, s, request)
	if s.selectedCore == nil || !s.selectedCoreOwned || s.selectedCore.Role != SelectedAccountCurrentWorldStream || s.activity != nil || s.restorationSocket != 0 {
		t.Fatal("ordinary leased C03 did not admit the unbound current-world role")
	}
	runQueenAuxiliaryAccountRequest(t, s, NewSelectedAccountRequest(s.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	return s
}

func snapshotAuthorityRequest(s *Session, d worldAuthority) SelectedAccountRequest {
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	return NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)
}

// Reconstruct the factual pre-leave history: source2 owned224, then both
// managers described Current32 owned by source3 and Requested224 owned by2.
// The source2 resident remains224 and is not initialized for foreign32.
func departedSnapshotTrial(t *testing.T, begin bool, tracer ...*FrameTracer) (playerLifecycleTrial, *Session) {
	t.Helper()
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if len(tracer) != 0 {
		main.server.Tracer = tracer[0]
	}
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?", "2000000011f35ec8", character.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{ID: main.id, AccountID: account.ID, CharacterID: character.ID, Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	if _, err := main.resourceActivity.selectActivity(queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	primary, _ := admitTriggerReporter(t, main, t.Name()+"-primary", 901)
	runQueenAuxiliaryAccountRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	missionSequenceCurrent(t, primary, 224)
	trial := playerLifecycleTrial{main: main, primary: primary, activity: main.missionInstance(), fixture: capturedPlayerLifecycle(t)}
	trial.sense(t, "711")
	trial.sense(t, "1236")
	missionSequenceCurrent(t, primary, 32)
	contextSource := admitDepartedSnapshotWorld(t, main, t.Name()+"-context", 2)
	public := bubbleReference{Ordinal: 224, Index: 224, Hash: EmptyDefinitionHash, Kind: 1}
	current := bubbleReference{Ordinal: 32, Index: 32, Hash: 0xee9a1f90, Kind: 1}
	runQueenAuxiliaryAccountRequest(t, contextSource, snapshotAuthorityRequest(contextSource, worldAuthority{
		Current: &worldReference{bubbleReference: public, Peer: &worldPeer{Role: 2, Owner: contextSource.selectedCore.Join.ServiceToken}}}))
	world := admitDepartedSnapshotWorld(t, main, t.Name()+"-world", 3)
	trial.world = world
	runQueenAuxiliaryAccountRequest(t, world, snapshotAuthorityRequest(world, worldAuthority{
		Current:   &worldReference{bubbleReference: public, Peer: &worldPeer{Role: 2, Owner: contextSource.selectedCore.Join.ServiceToken}},
		Requested: &worldReference{bubbleReference: current, Peer: &worldPeer{Role: 1}}, Flags: resourcePointer(byte(5)), State: resourcePointer(int8(3))}))
	for _, source := range []*Session{primary, contextSource, world} {
		runQueenAuxiliaryAccountRequest(t, source, snapshotAuthorityRequest(source, worldAuthority{
			Current:   &worldReference{bubbleReference: current, Peer: &worldPeer{Role: 2, Owner: world.selectedCore.Join.ServiceToken}},
			Requested: &worldReference{bubbleReference: public, Peer: &worldPeer{Role: 2, Owner: contextSource.selectedCore.Join.ServiceToken}}, State: resourcePointer(int8(3))}))
	}
	if contextSource.selectedCore.Join.Identity != world.selectedCore.Join.Identity || contextSource.serviceToken == world.serviceToken || contextSource.selectedCore.Join.CorrelationID == world.selectedCore.Join.CorrelationID {
		t.Fatal("fixture does not retain native same-identity sibling topology")
	}
	if ref, committed := contextSource.selectedCore.auxiliarySceneReference(nil); committed || ref == nil || ref.bubbleReference != public || contextSource.selectedCore.ClientSceneInitialized || contextSource.towerBubble.active {
		t.Fatal("foreign Current32 became source2 resident authority")
	}
	if ref, committed := world.selectedCore.auxiliarySceneReference(nil); !committed || ref == nil || ref.bubbleReference != current {
		t.Fatal("source3 lacks actual owned32")
	}
	if begin {
		trial.sense(t, "2506")
		trial.death(t, world)
		trial.stopCountdown(t)
		runPostResetCheckpointAction(t, primary, func() error {
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			return trial.activity.checkpoint.beginNow(t.Context(), trial.activity, primary)
		})
	}
	t.Cleanup(func() { trial.activity.mu.Lock(); defer trial.activity.mu.Unlock(); trial.activity.checkpoint.cancel() })
	return trial, contextSource
}

// This models the serving read-loop's error retirement instead of accepting an
// expected handler error and keeping the synthetic transport alive. EOF is a
// separate event: a valid descriptive tail never keeps a native socket open.
func retireSnapshotTransport(s *Session) {
	expiry := s.captureCheckpointAuxiliaryExpiry(s.lifetime, io.EOF)
	s.closed.Store(true)
	s.mu.Lock()
	s.stopSensorIdle()
	if s.selectedCore != nil {
		s.selectedCore.Publication.stopScheduling()
	}
	s.mu.Unlock()
	if expiry != nil {
		s.retireSelectedAccountCoreIfOwned(nil, 0)
	}
	s.closeMissionCheckpoint(expiry)
	s.closeFireteamTarget()
	s.server.Registry.matchmaker.remove(s)
	s.closeTowerGeneration()
	s.server.Registry.unregister(s.id)
}

func TestDepartedWorldDescriptiveSnapshotFullOuterPrefix(t *testing.T) {
	trial, contextSource := departedSnapshotTrial(t, true)
	sources := map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}
	before := trial.activity.game.Snapshot()
	for _, packet := range departedSnapshotPackets(t) {
		s := sources[packet.Connection]
		if err := s.handleSelectedAccount(s.lifetime, Plaintext{Payload: packet.request(t, sources).Marshal()}); err != nil {
			retireSnapshotTransport(s)
			t.Fatalf("actual outer prefix rejected frame%d and retired its transport: %v", packet.Frame, err)
		}
		if packet.Frame == 1420 {
			claim := trial.activity.checkpoint.auxiliaryReloads[trial.world].claim
			if claim == nil || len(claim.contributions) != 2 {
				t.Fatal("actual claims missing before context tail")
			}
			for _, contribution := range claim.contributions {
				assertQueenContributionAcknowledgement(t, contribution)
			}
		}
		if packet.Frame == 1422 && (contextSource.selectedCore != nil || contextSource.resourceJoin != nil || contextSource.closed.Load()) {
			t.Fatal("descriptive tail re-admitted or closed context source")
		}
	}
	proof := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if proof.requested == nil || proof.requested.prepared == nil || !proof.requested.prepared.written {
		t.Fatal("valid open source3 did not receive whole preload after actual acquisition")
	}
	if !reflect.DeepEqual(before, trial.activity.game.Snapshot()) || proof.core.ClientSceneInitialized || proof.core.PhaseScenes.observed || len(trial.events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("descriptive prefix invented Current/readiness/retry or changed earned state")
	}
	// Actual native EOF is independent of accepting the snapshot. Retire it
	// explicitly; this fixture does not claim native100ms expiry was prevented.
	retireSnapshotTransport(contextSource)
	retireSnapshotTransport(trial.world)
}

func departedSnapshotContext(t *testing.T) (playerLifecycleTrial, *Session, SelectedAccountRequest) {
	t.Helper()
	trial, source := departedSnapshotTrial(t, false)
	sources := map[int]*Session{1: trial.primary, 2: source, 3: trial.world}
	var tail SelectedAccountRequest
	for _, packet := range departedSnapshotPackets(t) {
		if packet.Frame == 1398 {
			runQueenAuxiliaryAccountRequest(t, source, packet.request(t, sources))
		}
		if packet.Frame == 1422 {
			tail = packet.request(t, sources)
		}
	}
	if source.selectedCore != nil || source.resourceJoin != nil || source.selectedDeparture == nil || source.selectedDeparture.owner != trial.main {
		t.Fatal("ordinary completed leave did not preserve its exact inert receipt")
	}
	return trial, source, tail
}

func TestDepartedWorldDescriptiveSnapshotOrdinaryLeaveIsSilent(t *testing.T) {
	trial, source, tail := departedSnapshotContext(t)
	before := trial.activity.game.Snapshot()
	receipt, primaryCore, worldCore := source.selectedDeparture, trial.primary.selectedCore, trial.world.selectedCore
	allocation, authority := receipt.core.Allocated, len(receipt.core.MissionAuthority)
	for range 3 {
		if handled, err := source.handleDepartedSelectedAccountTail(tail); !handled || err != nil {
			t.Fatal("general cached snapshot rejected after ordinary leave", handled, err)
		}
	}
	if len(source.outbound) != 0 || source.selectedDeparture != receipt || source.selectedCore != nil || source.resourceJoin != nil ||
		source.activity != nil || source.restorationSocket != 0 || source.closed.Load() || receipt.core.Allocated != allocation ||
		len(receipt.core.MissionAuthority) != authority || trial.primary.selectedCore != primaryCore || trial.world.selectedCore != worldCore ||
		len(trial.activity.checkpoint.auxiliaryReloads) != 0 || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
		t.Fatal("inert duplicate created output, admission, authority, checkpoint demand or durable mutation")
	}
}

func TestDepartedWorldDescriptiveSnapshotRejectsForeignLifetime(t *testing.T) {
	for _, change := range []string{"token", "missing_lease", "sibling_lease", "lease_token", "lease_role", "lease_generation", "source_generation", "main_generation", "selection", "unleased", "closed_source", "closed_main", "replacement_core", "join_present", "sibling_receipt", "core_token", "core_selection"} {
		t.Run(change, func(t *testing.T) {
			trial, source, tail := departedSnapshotContext(t)
			receipt := source.selectedDeparture
			if change == "sibling_receipt" {
				runQueenAuxiliaryAccountRequest(t, trial.world, NewSelectedAccountRequest(trial.world.serviceToken, SAPeerLeaveRequest, make([]byte, 20), 0))
			}
			trial.main.mu.LockOrdered(sessionLockOrderKey(trial.main))
			source.mu.LockOrdered(sessionLockOrderKey(source))
			switch change {
			case "token":
				tail.ServiceToken[0] ^= 1
			case "missing_lease":
				delete(trial.main.activityServiceLeases, source.id)
			case "sibling_lease":
				lease := trial.main.activityServiceLeases[source.id]
				lease.Session = trial.world
				trial.main.activityServiceLeases[source.id] = lease
			case "lease_token":
				lease := trial.main.activityServiceLeases[source.id]
				lease.Token[0] ^= 1
				trial.main.activityServiceLeases[source.id] = lease
			case "lease_role":
				lease := trial.main.activityServiceLeases[source.id]
				lease.Role = SelectedAccountPrimaryStream
				trial.main.activityServiceLeases[source.id] = lease
			case "lease_generation":
				lease := trial.main.activityServiceLeases[source.id]
				lease.Generation++
				trial.main.activityServiceLeases[source.id] = lease
			case "source_generation":
				source.resourceJoinGeneration++
			case "main_generation":
				trial.main.resourceActivity.Generation++
			case "selection":
				trial.main.resourceActivity.Selection = towerActivity
			case "unleased":
				source.resourceServiceOwned = false
			case "closed_source":
				source.closed.Store(true)
			case "closed_main":
				trial.main.closed.Store(true)
			case "replacement_core":
				source.selectedCore = &selectedAccountCore{}
			case "join_present":
				source.resourceJoin = resourcePointer(receipt.core.Join)
			case "sibling_receipt":
				// The Join identity is identical, but its service/core receipt is not.
				source.selectedDeparture = trial.world.selectedDeparture
			case "core_token":
				receipt.core.Join.ServiceToken ^= 1
			case "core_selection":
				receipt.core.Selection = towerActivity
			}
			source.mu.Unlock()
			trial.main.mu.Unlock()
			before := trial.activity.game.Snapshot()
			core := source.selectedCore
			if err := source.handleSelectedAccount(source.lifetime, Plaintext{Payload: tail.Marshal()}); err == nil {
				t.Fatal("foreign lifetime acquired descriptive-tail applicability")
			}
			if source.selectedCore != core || len(source.outbound) != 0 || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
				t.Fatal("rejected foreign lifetime changed authority, output or mission")
			}
		})
	}
}

func TestDepartedWorldDescriptiveSnapshotRejectsAuthorityShape(t *testing.T) {
	trial, source, tail := departedSnapshotContext(t)
	before := trial.activity.game.Snapshot()
	for _, change := range []string{"current", "missing_requested", "index", "ordinal", "hash", "kind", "mode", "extra", "peer_owner", "peer_role", "peer_flags", "peer_record", "missing_peer", "missing_flags", "state0", "state2", "state5", "other_flags", "identity_binding", "identity_array", "reset", "goal", "truncated"} {
		t.Run(change, func(t *testing.T) {
			d, ok := decodeWorldAuthority(tail.Body)
			if !ok {
				t.Fatal("actual descriptive body changed")
			}
			switch change {
			case "current":
				d.Current = cloneWorldReference(d.Requested)
			case "missing_requested":
				d.Requested = nil
			case "index":
				d.Requested.Index++
			case "ordinal":
				d.Requested.Ordinal++
			case "hash":
				d.Requested.Hash++
			case "kind":
				d.Requested.Kind = 0
			case "mode":
				d.Requested.Mode = 1
			case "extra":
				d.Requested.Extra = resourcePointer(byte(0))
			case "peer_owner":
				d.Requested.Peer.Owner = source.selectedDeparture.core.Join.ServiceToken
			case "peer_role":
				d.Requested.Peer.Role = 1
			case "peer_flags":
				d.Requested.Peer.Flags = 1
			case "peer_record":
				d.Requested.Peer.Record = []byte{1}
			case "missing_peer":
				d.Requested.Peer = nil
			case "missing_flags":
				d.Flags = nil
			case "state0":
				d.State = resourcePointer(int8(0))
			case "state2":
				d.State = resourcePointer(int8(2))
			case "state5":
				d.State = resourcePointer(int8(5))
			case "other_flags":
				d.OtherFlags = resourcePointer(byte(0))
			case "identity_binding":
				d.Identity[3] = 1
			case "identity_array":
				d.IdentityArrays[8] = make([]byte, 8)
			case "reset":
				d.ResetState = make([]byte, 6)
			case "goal":
				d.SliceTransitionState = make([]byte, 11)
			}
			request := snapshotAuthorityRequest(source, d)
			if change == "truncated" {
				request.Body = request.Body[:len(request.Body)-1]
			}
			if handled, err := source.handleDepartedSelectedAccountTail(request); !handled || err == nil {
				t.Fatal("authority-bearing shape acquired inert applicability")
			}
			if source.selectedCore != nil || source.resourceJoin != nil || len(source.outbound) != 0 || !reflect.DeepEqual(before, trial.activity.game.Snapshot()) {
				t.Fatal("rejected shape changed retired state")
			}
		})
	}
}

func TestDepartedWorldDescriptiveSnapshotRequiresResidentHistory(t *testing.T) {
	for _, change := range []string{"own_current", "no_foreign_owner", "foreign_resident", "no_resident", "no_auxiliary_scene", "different_auxiliary_scene", "same_index", "unpublished", "unvisited"} {
		t.Run(change, func(t *testing.T) {
			_, source, tail := departedSnapshotContext(t)
			source.mu.Lock()
			core := source.selectedDeparture.core
			index, found := core.localMembershipGroup()
			if !found {
				t.Fatal("missing factual resident group")
			}
			d := core.Membership.Slots[index].Authority
			switch change {
			case "own_current":
				d.Current.Peer.Owner = core.Join.ServiceToken
			case "no_foreign_owner":
				d.Current.Peer.Owner = 0
			case "foreign_resident":
				d.Requested.Peer.Owner ^= 1
			case "no_resident":
				d.Requested = nil
			case "no_auxiliary_scene":
				core.AuxiliaryScene = nil
			case "different_auxiliary_scene":
				core.AuxiliaryScene.Hash++
			case "same_index":
				d.Requested.Index = d.Current.Index
			case "unpublished":
				core.Published = false
			case "unvisited":
				delete(core.VisitedScenes, d.Requested.Index)
			}
			source.mu.Unlock()
			if handled, err := source.handleDepartedSelectedAccountTail(tail); !handled || err == nil {
				t.Fatal("missing owned resident history acquired descriptive applicability")
			}
		})
	}
}

func TestDepartedWorldDescriptiveSnapshotRequiresWholeLeave(t *testing.T) {
	trial, source := departedSnapshotTrial(t, false)
	sources := map[int]*Session{1: trial.primary, 2: source, 3: trial.world}
	var leave, tail SelectedAccountRequest
	for _, p := range departedSnapshotPackets(t) {
		if p.Frame == 1398 {
			leave = p.request(t, sources)
		}
		if p.Frame == 1422 {
			tail = p.request(t, sources)
		}
	}
	if handled, err := source.handleDepartedSelectedAccountTail(tail); handled || err != nil {
		t.Fatal("live manager was intercepted as departed")
	}
	core := source.selectedCore
	source.mu.Lock()
	source.stopSensorIdle()
	if core.Publication.timer != nil {
		core.Publication.timer.Stop()
		core.Publication.timer = nil
	}
	core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(source.serviceToken, 2, []byte{1})}
	fault := &checkpointAuxiliaryFaultConn{}
	fault.fail.Store(true)
	source.conn = fault
	source.mu.Unlock()
	if err := source.handleSelectedAccount(source.lifetime, Plaintext{Payload: leave.Marshal()}); err == nil || fault.failures.Load() == 0 || source.selectedCore != core || source.selectedDeparture != nil {
		t.Fatal("partial leave acquired completed departure receipt", err)
	}
	source.retireSelectedAccountCore()
	if handled, _ := source.handleDepartedSelectedAccountTail(tail); handled {
		t.Fatal("failed leave plus transport retirement created no-op applicability")
	}
}

func TestDepartedWorldDescriptiveSnapshotDoesNotPreventNativeExpiry(t *testing.T) {
	trial, contextSource := departedSnapshotTrial(t, true)
	sources := map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}
	var pending *checkpointAuxiliaryRequested
	for _, p := range departedSnapshotPackets(t) {
		if err := sources[p.Connection].handleSelectedAccount(sources[p.Connection].lifetime, Plaintext{Payload: p.request(t, sources).Marshal()}); err != nil {
			t.Fatal("actual outer prefix rejected", p.Frame, err)
		}
		if p.Frame == 1423 {
			pending = trial.activity.checkpoint.auxiliaryReloads[trial.world].requested
			if pending == nil || pending.prepared != nil {
				t.Fatal("expiry fixture lost unacquired one-shot")
			}
			retireSnapshotTransport(contextSource)
			retireSnapshotTransport(trial.world)
		}
	}
	_, retained := trial.activity.checkpoint.auxiliaryReloads[trial.world]
	if !contextSource.closed.Load() || !trial.world.closed.Load() || retained || !pending.retired.Load() || pending.prepared != nil || trial.world.selectedCore.Publication.continuation != nil || trial.activity.checkpoint.state.step != 3 || trial.activity.checkpoint.pending != nil {
		t.Fatal("expired native transport was kept authoritative or received a later preload")
	}
}
