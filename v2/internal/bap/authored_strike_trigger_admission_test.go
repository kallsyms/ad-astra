package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

type triggerAdmissionReference struct {
	Ordinal int32
	Index   int32
	Hash    uint32
	Kind    int8
	Mode    int8
	Peer    *struct {
		Flags         byte
		Role          int8
		OwnerPresent  bool `json:"owner_present"`
		RecordPresent bool `json:"record_present"`
	}
}

type triggerAdmissionPacket struct {
	Frame      int
	Time       float64
	Connection int
	Kind       SelectedAccountKind
	Body       string `json:"schema_body_hex"`
	SHA256     string `json:"schema_sha256"`
	Authority  struct {
		Current, Requested *triggerAdmissionReference
		Flags              *byte
		State              *int8
	} `json:"authority_fields"`
}

func triggerAdmissionFixture(t *testing.T) []triggerAdmissionPacket {
	t.Helper()
	data, err := os.ReadFile("testdata/authored-trigger-world-admission.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Actions []triggerAdmissionPacket }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Actions) != 15 || fixture.Actions[7].Frame != 1931 || fixture.Actions[14].Frame != 2174 {
		t.Fatal("captured connection/admission order changed")
	}
	return fixture.Actions
}

// C03 uses the ordinary authenticated-account and service-lease constructors.
// No selected core, story socket, readiness, lifetime or publication is seeded.
func admitTriggerReporter(t *testing.T, main *Session, name string, connection uint64) (*Session, SelectedAccountRequest) {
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
	session := &Session{id: name, role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, lifetime: t.Context(), outbound: make(chan outboundBatch, 8)}
	startTriggerAdmissionWriter(t, session)
	main.server.Registry.register(session)
	if err := session.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: connection,
	}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := session.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, session, request)
	if session.selectedCore == nil || !session.selectedCoreOwned {
		t.Fatal("normal C03 did not construct an owned selected core")
	}
	return session, request
}

// Keep each admitted transport writing while another socket handles an event.
// Ordinary idle batches have no receipt channel; mission batches commit only
// after the same complete write used by the server's outbound loop.
func startTriggerAdmissionWriter(t *testing.T, session *Session) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	session.lifetime = ctx
	session.conn = &storyPartialWriteConn{}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		session.retireSelectedAccountCore()
	})
}

func runTriggerAdmissionRequest(t *testing.T, session *Session, request SelectedAccountRequest) {
	t.Helper()
	wait, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- session.handleGeneratedStory(session.lifetime, request) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-wait.Done():
		t.Fatal("normal admission handler did not finish", wait.Err())
	}
}

func triggerAdmissionRequest(t *testing.T, packet triggerAdmissionPacket, session, peerOwner *Session) SelectedAccountRequest {
	t.Helper()
	var body []byte
	if packet.Kind == SAClientAuthoritativeDataUpdate {
		reference := func(value *triggerAdmissionReference) *worldReference {
			if value == nil {
				return nil
			}
			result := &worldReference{bubbleReference: bubbleReference{Ordinal: value.Ordinal, Index: value.Index,
				Hash: value.Hash, Kind: value.Kind, Mode: value.Mode}}
			if value.Peer != nil {
				result.Peer = &worldPeer{Flags: value.Peer.Flags, Role: value.Peer.Role}
				if value.Peer.RecordPresent {
					result.Peer.Record = (worldwire.JoinDescriptor{Peer: liveTestPeer(7)}).Marshal()
				}
				if value.Peer.OwnerPresent {
					result.Peer.Owner = peerOwner.selectedCore.Join.ServiceToken
				}
			}
			return result
		}
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{Current: reference(packet.Authority.Current), Requested: reference(packet.Authority.Requested),
			Flags: packet.Authority.Flags, State: packet.Authority.State})
		body = writer.Bytes()
	} else {
		var err error
		body, err = hex.DecodeString(packet.Body)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(body)
		if hex.EncodeToString(digest[:]) != packet.SHA256 {
			t.Fatal("complete captured C06/C12 body changed", packet.Frame)
		}
		if packet.Kind == SAIncident {
			incident, err := DecodeStoryIncident(body)
			if err != nil {
				t.Fatal(err)
			}
			trigger, err := DecodeTriggerIncident(incident)
			if err != nil || !trigger.ownedBy(0x2000000011f35ec8) || trigger.Header.Serial != 943237696 {
				t.Fatal("captured owned trigger changed", trigger, err)
			}
			character := session.selectedCore.Join.Identity.CharacterKey
			trigger.Header.Subject.Key, trigger.Player.CharacterKey = character, character
			var payload SchemaBitWriter
			if err := trigger.Header.write(&payload); err != nil {
				t.Fatal(err)
			}
			if err := trigger.Player.write(&payload); err != nil {
				t.Fatal(err)
			}
			if err := trigger.Sensor.write(&payload); err != nil {
				t.Fatal(err)
			}
			payload.WriteUint(uint64(trigger.Unknown48), 32)
			incident.Payload = payload.Bytes()
			body, err = incident.Marshal()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	return NewSelectedAccountRequest(session.serviceToken, packet.Kind, body, 0)
}

func TestAuthoredStrikeReporterBindsThroughAuthenticatedAdmission(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(lastArraySelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, lastArraySelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, _ := admitTriggerReporter(t, main, "trigger-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	// Earlier private Current references name an auxiliary lease. Reconstruct
	// that owner through normal C03; its unrelated world updates are omitted.
	// The captured fresh Skywatch manager below is admitted independently.
	peerOwner, _ := admitTriggerReporter(t, main, "trigger-earlier-world-owner", 122)
	var world *Session
	var capturedTrigger SelectedAccountRequest
	for _, packet := range triggerAdmissionFixture(t) {
		t.Logf("captured frame%d connection%d kind%d", packet.Frame, packet.Connection, packet.Kind)
		if packet.Kind == SAJoinRequest {
			world, _ = admitTriggerReporter(t, main, "trigger-current-world", 124)
			peerOwner = world
			if world.selectedCore.Role != SelectedAccountCurrentWorldStream {
				t.Fatal("normal auxiliary C03 did not establish current-world role")
			}
			continue
		}
		session := primary
		if packet.Connection == 4 {
			session = world
		}
		request := triggerAdmissionRequest(t, packet, session, peerOwner)
		if packet.Kind == SAIncident {
			capturedTrigger = request
			if world.activity != activity || world.restorationSocket != 2 || activity.sockets[1] != world {
				t.Fatal("captured public reporter never acquired its authenticated mission socket")
			}
			if primary.selectedCore.MissionAuthority[StorySensorKey{lastArrayMission, 29, 21}].(TriggerInitialState).Enabled != true {
				t.Fatal("primary trigger is not enabled before the actual report")
			}
		}
		runTriggerAdmissionRequest(t, session, request)
	}
	snapshot := activity.game.Snapshot()
	if snapshot.State["phase"] != "recover_ghosts" || snapshot.State["scene"] != "skywatch" || len(snapshot.Pending) != 0 {
		t.Fatalf("normal admitted reporter did not enable real pickup phase: phase=%v scene=%v pending=%d",
			snapshot.State["phase"], snapshot.State["scene"], len(snapshot.Pending))
	}
	key := StorySensorKey{lastArrayMission, 29, 21}
	if _, exists := world.selectedCore.MissionAuthority[key]; exists {
		t.Fatal("world reporter acquired primary trigger authority")
	}
	lootKey := StorySensorKey{lastArrayMission, 35, 6}
	loot, enabled := primary.selectedCore.MissionAuthority[lootKey].(LootSensorState)
	if !enabled || !loot.Enabled || snapshot.State["recoveredGhosts"] != float64(0) {
		t.Fatal("arrival did not enable only the typed loot controller", loot, snapshot.State["recoveredGhosts"])
	}
	before := snapshot.Revision
	runTriggerAdmissionRequest(t, world, capturedTrigger)
	if activity.game.Snapshot().Revision != before {
		t.Fatal("duplicate captured trigger changed durable progress")
	}
}

func TestAuthoredStrikeReporterWorldRoleKeepsExactScope(t *testing.T) {
	adapter := lastArrayDefinition().Adapter
	for _, trial := range []struct {
		name      string
		selection DirectorSelection
		catalog   string
		role      SelectedAccountStreamRole
		index     int32
		want      int
	}{
		{"declared reporter", lastArraySelection, "patrol_world", SelectedAccountCurrentWorldStream, 0, 2},
		{"primary is not reporter", lastArraySelection, "last-array", SelectedAccountPrimaryStream, 0, 0},
		{"foreign catalog", lastArraySelection, "venus_world", SelectedAccountCurrentWorldStream, 0, 0},
		{"foreign selection", restorationActivity, "patrol_world", SelectedAccountCurrentWorldStream, 0, 0},
		{"private scene", lastArraySelection, "patrol_world", SelectedAccountCurrentWorldStream, 64, 0},
		{"unopted finish", lastArraySelection, "patrol_world", SelectedAccountCurrentWorldStream, 72, 0},
		{"target world", lastArraySelection, "patrol_world", SelectedAccountTargetWorldStream, 0, 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			core := &selectedAccountCore{Selection: trial.selection, Catalog: trial.catalog, Role: trial.role}
			if got := adapter.WorldSceneRole(core, trial.index); got != trial.want {
				t.Fatalf("reporter scope %d, want %d", got, trial.want)
			}
		})
	}
}
