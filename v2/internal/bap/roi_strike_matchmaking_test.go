package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func roiStrikeInstalledOrdinarySelection(t *testing.T) DirectorSelection {
	t.Helper()
	path, err := resolveRepoRelativePath("progress_logs/ps4-port/roi-strike-node-inventory.json")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Nodes []struct {
			ContentIndex     int16
			ActivityHash     uint32
			ActivityTypeHash uint32
			ScenarioSymbol   string
			EntryCategory    string
		}
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	for _, node := range source.Nodes {
		if node.ContentIndex != 426 {
			continue
		}
		selection := DirectorSelection{node.ActivityHash, node.ActivityTypeHash}
		definition, err := activityDefinitionForBuild(selection, bapwire.ClientBuildOrbis56578)
		category, parseErr := strconv.ParseUint(node.EntryCategory, 16, 32)
		if err != nil || parseErr != nil || definition.Global.ActivityIndex != node.ContentIndex ||
			definition.Scenario != node.ScenarioSymbol || definition.EntryUnknown48 != uint32(category) {
			t.Fatal("ordinary registration differs from independent installed descriptor", err, parseErr)
		}
		return selection
	}
	t.Fatal("installed inventory omits ordinary node426")
	return DirectorSelection{}
}

func TestROIStrikeMatchmakingUsesInstalledBuildAndOrdinaryPolicy(t *testing.T) {
	ordinary := roiStrikeInstalledOrdinarySelection(t)
	for _, trial := range []struct {
		name      string
		selection DirectorSelection
		build     bapwire.ClientBuild
		allowed   bool
	}{
		{"native-ordinary", ordinary, bapwire.ClientBuildOrbis56578, true},
		{"native-on-ps3", ordinary, bapwire.ClientBuildPS3, false},
		{"legacy-ordinary", devilsLairActivity, bapwire.ClientBuildPS3, true},
		{"legacy-index-on-native", devilsLairActivity, bapwire.ClientBuildOrbis56578, false},
		{"native-unimplemented-harder-member", DirectorSelection{0xf47550b0, directorActivityTypeStrike}, bapwire.ClientBuildOrbis56578, false},
		{"native-unknown", DirectorSelection{1, directorActivityTypeStrike}, bapwire.ClientBuildOrbis56578, false},
		{"native-nightfall", DirectorSelection{ordinary.ActivityHash, directorActivityTypeNightfall}, bapwire.ClientBuildOrbis56578, false},
		{"legacy-nightfall", installedStrikeActivities[78].Selection, bapwire.ClientBuildPS3, false},
		{"unknown-build", ordinary, "unknown", false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			if allowed := strikeMatchmakingAllowedForBuild(trial.selection, trial.build); allowed != trial.allowed {
				t.Fatalf("matchmaking allowed=%v, want %v", allowed, trial.allowed)
			}
			policy := directorSelectionStateForBuild(trial.selection, trial.build).Policy
			if (policy.SearchTimeoutSeconds == uint32(strikeMatchmakingWait.Seconds())) != trial.allowed {
				t.Fatal("advertised search window differs from admitted queue policy")
			}
		})
	}
	if strikeMatchmakingAllowed(ordinary) {
		t.Fatal("legacy wrapper admitted a native-only descriptor")
	}
}

func TestROIStrikeOuterMatchmakingPublishesOnlySearchingOwner(t *testing.T) {
	selection := roiStrikeInstalledOrdinarySelection(t)
	registry := NewRegistry()
	main := newPeerPublicationSession(t, registry, nil, t.Name())
	main.server.clientBuild = bapwire.ClientBuildOrbis56578
	allowStrikePrivateMultiplayer(t, main)
	main.localOnlineName = "trusted-search-owner"
	main.outbound = make(chan outboundBatch, 16)
	request := func(subtype DirectorActivitySubtype, fields func(*wire.Encoder)) []byte {
		t.Helper()
		body := wire.NewEncoder()
		body.Varint(1, 2)
		body.Varint(2, uint64(subtype))
		body.Varint(3, 123)
		if fields != nil {
			fields(body)
		}
		if err := main.handleDirector(t.Context(), Plaintext{Context: 42, Payload: body.BytesValue()}); err != nil {
			t.Fatal("outer Director request", subtype, err)
		}
		for {
			select {
			case batch := <-main.outbound:
				for _, message := range batch.messages {
					if message.msgID == MsgDirectorActivityResp {
						return message.payload
					}
				}
			default:
				t.Fatal("Director request omitted its status", subtype)
				return nil
			}
		}
	}
	selectOrdinary := func(body *wire.Encoder) { body.Bytes(11, selection.Marshal()) }
	policyResponse := request(DirectorActivitySubtypeDirectorSelection, selectOrdinary)
	activity := main.missionInstance()
	if activity == nil || activity.selection != selection {
		t.Fatal("normal selection lost its exact activity adapter")
	}
	t.Cleanup(activity.cancelMissionDeadline)
	policyFields := roiStrikeDirectorNestedFields(t, policyResponse[2:], 4)
	policy := roiStrikeDirectorNestedFields(t, policyFields, 1)
	parsedPolicy, err := wire.Parse(policy)
	if err != nil {
		t.Fatal(err)
	}
	var timeout uint64
	for _, field := range parsedPolicy {
		if field.Number == 3 && field.Type == wire.TypeVarint {
			timeout = field.Value
		}
	}
	if timeout != uint64(strikeMatchmakingWait.Seconds()) {
		t.Fatal("actual outer response retained generic mission search", timeout)
	}
	registry.matchmaker.mu.Lock()
	group, owner := registry.matchmaker.findLocked(main)
	if group == nil || owner == nil {
		registry.matchmaker.mu.Unlock()
		t.Fatal("ordinary search did not queue its real owner")
	}
	deadline := group.deadline
	registry.matchmaker.mu.Unlock()
	if len(group.members) != 1 {
		t.Fatal("ordinary search did not queue exactly its real owner")
	}
	reservation := func(body *wire.Encoder) {
		// Actual56578 frames116ff use the activity branch (field4=0), public
		// activity hash in field5 and exact ordinary selection in field11.
		body.Varint(4, 0)
		body.Varint(5, uint64(selection.ActivityHash))
		body.Bytes(11, selection.Marshal())
	}
	assertOwnReservation := func(payload, wantRecord []byte, wantName string) {
		t.Helper()
		reservationBody := roiStrikeDirectorNestedFields(t, payload[2:], 3)
		fields, err := wire.Parse(reservationBody)
		if err != nil {
			t.Fatal(err)
		}
		var peers [][]byte
		for _, field := range fields {
			if field.Number == 1 && field.Type == wire.TypeBytes {
				peers = append(peers, field.Bytes)
			}
		}
		if wantRecord == nil {
			if len(peers) != 0 {
				t.Fatal("unpublished search fabricated a reservation")
			}
			return
		}
		if len(peers) != 1 {
			t.Fatal("solo reservation includes synthetic or foreign teammates", len(peers))
		}
		recordEnvelope := roiStrikeDirectorNestedFields(t, peers[0], 1)
		record := roiStrikeDirectorNestedFields(t, recordEnvelope, 1)
		name := roiStrikeDirectorNestedFields(t, peers[0], 2)
		if !bytes.Equal(record, wantRecord) || string(name) != wantName {
			t.Fatal("reservation did not preserve the searching owner's published peer")
		}
	}
	assertOwnReservation(request(DirectorActivitySubtypePeerReservation, reservation), nil, "")
	peerSetup := func(recordBody []byte) func(*wire.Encoder) {
		return func(body *wire.Encoder) {
			body.Varint(4, 0)
			body.Varint(5, uint64(selection.ActivityHash))
			record := wire.NewEncoder()
			record.Bytes(1, recordBody)
			peer := wire.NewEncoder()
			peer.Bytes(2, record.BytesValue())
			peer.Bytes(3, []byte("untrusted-client-name"))
			envelope := wire.NewEncoder()
			envelope.Bytes(2, peer.BytesValue())
			body.Bytes(8, envelope.BytesValue())
			// Actual native PeerSetup uses the empty-name selector here, while
			// field5 and the already admitted queue retain the real activity.
			body.Bytes(11, (DirectorSelection{EmptyDefinitionHash, EmptyDefinitionHash}).Marshal())
		}
	}
	peer := worldwire.JoinDescriptor{Peer: liveTestPeer(71), Unknown3C: [18]byte{17, 29, 43}}
	request(DirectorActivitySubtypePeerSetup, peerSetup(peer.Peer.Marshal()))
	assertOwnReservation(request(DirectorActivitySubtypePeerReservation, reservation), nil, "")
	peerRecord := peer.Marshal()
	request(DirectorActivitySubtypePeerSetup, peerSetup(peerRecord))
	assertOwnReservation(request(DirectorActivitySubtypePeerReservation, reservation), peerRecord, main.localOnlineName)
	request(DirectorActivitySubtypeDirectorSelection, selectOrdinary)
	registry.matchmaker.mu.Lock()
	repeated, _ := registry.matchmaker.findLocked(main)
	unchangedDeadline := repeated != nil && repeated.deadline.Equal(deadline)
	registry.matchmaker.mu.Unlock()
	if !unchangedDeadline || !time.Now().Before(deadline) {
		t.Fatal("selection refresh restarted or exhausted the bounded search window")
	}
	publicPeer := worldwire.JoinDescriptor{Peer: liveTestPeer(72), Unknown3C: [18]byte{53, 71}}
	publicPoll := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup,
		PeerRecord: publicPeer.Peer.Marshal(), PeerJoinDescriptor: &publicPeer, PeerName: "public-bubble-peer",
		Fields: []wire.Field{{Number: 4, Type: wire.TypeVarint, Value: 1}}}
	main.matchmakingDirector(publicPoll)
	assertOwnReservation(request(DirectorActivitySubtypePeerReservation, reservation), peerRecord, main.localOnlineName)
	unknownPoll := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation,
		SelectionRaw: (DirectorSelection{1, directorActivityTypeStrike}).Marshal()}
	if len(main.matchmakingDirector(unknownPoll)) != 0 {
		t.Fatal("unknown native activity reused the ordinary reservation")
	}
	main.mu.Lock()
	main.privateMultiplayer.expires = time.Now()
	main.mu.Unlock()
	assertOwnReservation(request(DirectorActivitySubtypePeerReservation, reservation), nil, "")
	if players, groups := registry.matchmaker.count(time.Now()); players != 0 || groups != 0 {
		t.Fatal("expired permission retained a queued reservation")
	}
	var handoff [8]byte
	binary.BigEndian.PutUint64(handoff[:], 77)
	if err := main.handleActivityHandoff(t.Context(), Plaintext{Payload: handoff[:]}); err != nil {
		t.Fatal(err)
	}
	reply := (<-main.outbound).messages[0]
	if reply.msgID != MsgActivityHandoffStatus || binary.BigEndian.Uint16(reply.payload) != StatusForbidden ||
		binary.BigEndian.Uint64(reply.payload[2:10]) != 77 || !bytes.Equal(reply.payload[10:], make([]byte, 8)) {
		t.Fatal("expired search received an activity endpoint")
	}
	ack := request(DirectorActivitySubtypePeerSetupRelease, nil)
	if subtype, ok := DirectorActivityStatusSubtype(ack); !ok || subtype != DirectorActivitySubtypePeerSetupRelease {
		t.Fatal("native client launch/release was not acknowledged")
	}
}

func TestWretchedEyeDeniesSelectionAndWorldJoinWithoutCurrentPermission(t *testing.T) {
	for _, state := range []string{"absent", "denied", "expired", "other account"} {
		t.Run(state, func(t *testing.T) {
			main := &Session{id: "owner", role: "main", authenticatedAccountID: "owner",
				server:   &Server{Registry: NewRegistry(), authenticated: true, clientBuild: bapwire.ClientBuildOrbis56578},
				outbound: make(chan outboundBatch, 1)}
			main.server.Registry.register(main)
			allowStrikePrivateMultiplayer(t, main)
			switch state {
			case "absent":
				main.privateMultiplayer = privateMultiplayerState{}
			case "denied":
				main.privateMultiplayer.allowed = false
			case "expired":
				main.privateMultiplayer.expires = time.Now()
			case "other account":
				main.privateMultiplayer.account = "other"
			}
			body := wire.NewEncoder()
			body.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
			body.Varint(3, 91)
			body.Bytes(11, roiWretchedEyeSelection.Marshal())
			if err := main.handleDirector(t.Context(), Plaintext{Context: 77, Payload: body.BytesValue()}); err != nil {
				t.Fatal(err)
			}
			reply := (<-main.outbound).messages[0]
			if reply.context != 77 || binary.BigEndian.Uint16(reply.payload) != StatusForbidden {
				t.Fatal("denied selection did not return a correlated permission failure")
			}
			if main.missionInstance() != nil || main.resourceActivity.Selection != (DirectorSelection{}) ||
				len(main.server.Registry.matchmaker.participants(main)) != 0 {
				t.Fatal("denied selection allocated activity or search state")
			}
			world := &Session{role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
			if _, err := world.admitSelectedAccountCore(t.Context(), SelectedAccountRequest{}, roiWretchedEyeSelection); err == nil || !strings.Contains(err.Error(), "permission") {
				t.Fatal("world admission did not check the owning main's permission", err)
			}
		})
	}
}

func TestROIStrikeOuterMatchmakingRejectsWrongBuildBeforeMutation(t *testing.T) {
	for _, trial := range []struct {
		name      string
		build     bapwire.ClientBuild
		selection DirectorSelection
	}{
		{"native-on-ps3", bapwire.ClientBuildPS3, roiWretchedEyeSelection},
		{"unimplemented-native-member", bapwire.ClientBuildOrbis56578, DirectorSelection{0xf47550b0, directorActivityTypeStrike}},
		{"unknown-native-nightfall", bapwire.ClientBuildOrbis56578, DirectorSelection{1, directorActivityTypeNightfall}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			registry := NewRegistry()
			session := &Session{role: "main", server: &Server{Registry: registry, clientBuild: trial.build},
				sharedTowerSelected: true, outbound: make(chan outboundBatch, 2)}
			request := wire.NewEncoder()
			request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
			request.Bytes(11, trial.selection.Marshal())
			if err := session.handleDirector(t.Context(), Plaintext{Payload: request.BytesValue()}); err == nil {
				t.Fatal("unsupported build/member reached normal matchmaking")
			}
			players, groups := registry.matchmaker.count(time.Now())
			if players != 0 || groups != 0 || !session.sharedTowerSelected || session.missionInstance() != nil || len(session.outbound) != 0 {
				t.Fatal("rejected native selection changed admission or published a response")
			}
		})
	}
}

func roiStrikeDirectorNestedFields(t *testing.T, body []byte, number int) []byte {
	t.Helper()
	fields, err := wire.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range fields {
		if field.Number == number && field.Type == wire.TypeBytes {
			return field.Bytes
		}
	}
	t.Fatalf("Director protobuf omits byte field%d", number)
	return nil
}

func allowStrikePrivateMultiplayer(t *testing.T, main *Session) {
	t.Helper()
	main.server.PurchasedOffersAuthority = privateFeatureTestAuthority{decision: allowPrivateFeature}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	allowed, _ := main.preparePrivateMultiplayer(t.Context(), main.authenticatedAccountID,
		[]byte(syntheticOfferCredential), []uint32{investment.OrbisPrivateMultiplayerOffer})
	if !allowed {
		t.Fatal("fixture provider did not authorize the strike owner")
	}
}
