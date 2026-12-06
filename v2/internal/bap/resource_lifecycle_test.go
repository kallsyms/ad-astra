package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestSessionMemberSlotsPreserveLegacyJSON(t *testing.T) {
	checkKey := func(t *testing.T, value any, expected string) {
		t.Helper()
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			t.Fatal(err)
		}
		if string(fields["FriendSlots"]) != expected || fields["SessionMemberSlots"] != nil {
			t.Fatalf("historical capacity key changed: %s", body)
		}
	}
	t.Run("JoinPolicy", func(t *testing.T) {
		var policy bapwire.JoinPolicy
		if err := json.Unmarshal([]byte(`{"PublicSlots":5,"FriendSlots":3,"Privacy":0,"BlockingFlags":1}`), &policy); err != nil {
			t.Fatal(err)
		}
		if policy != (bapwire.JoinPolicy{PublicSlots: 5, SessionMemberSlots: 3, Privacy: 0, BlockingFlags: 1}) {
			t.Fatalf("historical policy JSON lost a value: %+v", policy)
		}
		checkKey(t, policy, "3")
	})
	t.Run("ActivityParticipationReport", func(t *testing.T) {
		var report ActivityParticipationReport
		if err := json.Unmarshal([]byte(`{"FriendSlots":5,"BlockingFlags":1,"Ready":true}`), &report); err != nil {
			t.Fatal(err)
		}
		if report != (ActivityParticipationReport{SessionMemberSlots: 5, BlockingFlags: 1, Unknown3D9: true}) {
			t.Fatalf("historical participation JSON lost a value: %+v", report)
		}
		checkKey(t, report, "5")
	})
}

func TestSessionResourcesUseOwnedCharacterAndLiveJoinability(t *testing.T) {
	ctx := context.Background()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "session.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "session-resources", "42", "Session Test")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "warlock", Race: "exo", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(created.Character.RuntimeKeyHex)
	t.Chdir(t.TempDir())
	for _, policy := range []bapwire.JoinPolicy{{PublicSlots: 5, SessionMemberSlots: 5, Privacy: 1}, {PublicSlots: -1, SessionMemberSlots: 0, Privacy: 2, BlockingFlags: bapwire.JoinBlockedMatchmaking}} {
		list, err := BuildCharacterSessionResources(ctx, store, created.Character.ID, CharacterSessionState{ActivityIndex: 193, Join: bapwire.PublicJoinState{Policy: &policy}})
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			if parent.Key != accountKey || parent.Flags != 1 {
				t.Fatal("unowned or incomplete page", parent.Type)
			}
			link := parent.Children[0]
			schema := uint32(0x80801921)
			if parent.Type == ResourceParentCompactActivity {
				schema = 0x808018b7
			}
			fields, err := scanSelectedSchemaState(newBubbleReader(link.Body), schema, -1, 0, true)
			if err != nil {
				t.Fatal(err)
			}
			if fields[0].Value != accountKey || fields[1].Value != characterKey {
				t.Fatal("stale account/character link")
			}
			for _, f := range fields[2:] {
				for _, entry := range f.Children {
					if entry.Value != 0x8000 {
						t.Fatal("captured clan inherited")
					}
				}
			}
			child := parent.Children[1]
			if child.Key != characterKey {
				t.Fatal("foreign character")
			}
			if parent.Type == ResourceParentCompactActivity {
				f, err := scanSelectedSchemaState(newBubbleReader(child.Body), 0x80801810, -1, 0, true)
				if err != nil {
					t.Fatal(err)
				}
				if f[0].Value != characterKey || f[1].Value != uint64(193+32768) || f[2].Value != 130 {
					t.Fatal("compact activity/class differs from current selection")
				}
				if f[3].Children[0].Value != uint64(created.Character.Level)+0x80000000 {
					t.Fatal("historical level restored")
				}
				r := newBubbleReader(child.Body)
				r.Position = f[4].Start + 1
				var w SchemaBitWriter
				copySchemaBits(&w, child.Body, r.Position, f[4].End)
				join, err := bapwire.ParsePublicJoinState(w.Bytes())
				if err != nil || join.Policy == nil || *join.Policy != policy {
					t.Fatal("live admission policy lost", err)
				}
			}
		}
	}
}

func TestActivityResourcesPrepareCurrentSelectionAndRejectRetiredCallbacks(t *testing.T) {
	var state activityResourceState
	if changed, err := state.selectActivity(marsExclusionZoneActivity); err != nil || !changed {
		t.Fatal(changed, err)
	}
	mars := state.Generation
	if !state.prepare(mars, 0x5678) || state.prepare(mars, 0x5678) {
		t.Fatal("duplicate preparation changed admission")
	}
	if state.Activity.ActivityIndex != 193 || state.Activity.MissionLevel != 15 || state.Activity.Activated {
		t.Fatal("preparation installed a completion edge", state.Activity)
	}
	if changed, err := state.selectActivity(restorationActivity); err != nil || !changed {
		t.Fatal(changed, err)
	}
	if state.prepare(mars, 99) {
		t.Fatal("retired preparation affected current selection")
	}
	if state.Activity.ActivityIndex != 163 || state.Activity.ServiceToken != 0 || state.Activity.Activated {
		t.Fatal("retired activity leaked into Restoration")
	}
	if !state.prepare(state.Generation, 123) {
		t.Fatal("current preparation rejected")
	}
	if _, err := state.selectActivity(DirectorSelection{}); err != nil {
		t.Fatal(err)
	}
	if state.Activity.ActivityIndex != -1 || state.Activity.Activated || state.prepare(state.Generation, 123) {
		t.Fatal("late preparation resurrected retired activity")
	}
}

func TestParticipationNamesKeepUTF16PairsAndNULTermination(t *testing.T) {
	name := participationDisplayName("abcdefghijklmno😀")
	if name[15] != 0 || name[16] != 0 {
		t.Fatal("split surrogate pair at name boundary")
	}
	name = participationDisplayName("abcdefghijklmn😀")
	if name[14] != 0xd83d || name[15] != 0xde00 || name[16] != 0 {
		t.Fatal("lost complete surrogate pair")
	}
	name = participationDisplayName("one\x00two")
	if name[3] != 0 || name[4] != 0 {
		t.Fatal("embedded terminator did not stop name")
	}
}

func TestNativeJoinUsesHeaderBoundaryAndValidatesLiveIdentities(t *testing.T) {
	join := SelectedAccountJoin{CorrelationID: 0x10203040, ServiceToken: 0x1020304050607080,
		Identity: SelectedAccountJoinIdentity{AccountKey: 0x4000000000000101, CharacterKey: 0x2000000000000102, ConnectionIdentity: 0x123456789abcdef0},
		Profile:  SelectedAccountJoinProfile{Unknown98: resourcePointer(uint64(83)), UnknownAC: resourcePointer(int32(-7))}, UnknownF4: 3074}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := SelectedAccountEnvelope{ServiceToken: [8]byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60, 0x70, 0x80}, Variant: 1, Kind: SAJoinRequest, UnknownHeader: 0x91929394, Body: body}
	envelope, decoded, err := ParseSelectedAccountJoinRequest(request.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	if envelope.UnknownHeader != request.UnknownHeader || decoded.CorrelationID != join.CorrelationID || decoded.Identity != join.Identity || decoded.Profile.ConnectionIdentity != nil || *decoded.Profile.UnknownAC != -7 {
		t.Fatal("header or sparse profile changed identity")
	}
	bad := request.Marshal()
	bad = bad[:len(bad)-1]
	if _, _, err := ParseSelectedAccountJoinRequest(bad); err == nil {
		t.Fatal("truncated envelope accepted")
	}
	request.Body = body[:len(body)-1]
	if _, _, err := ParseSelectedAccountJoinRequest(request.Marshal()); err == nil {
		t.Fatal("truncated schema accepted")
	}
	request.Body = body
	request.ServiceToken[0] ^= 1
	if _, _, err := ParseSelectedAccountJoinRequest(request.Marshal()); err == nil {
		t.Fatal("foreign service token accepted")
	}
	join.Profile.ConnectionIdentity = resourcePointer(join.Identity.ConnectionIdentity)
	valid, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// A native required identity is the fifth field of80800c2d: fixed header
	// correlation32/service64, then hardware64/unknown64/account64/character64.
	valid[44] ^= 1
	if _, err := ParseSelectedAccountJoin(valid); err == nil {
		t.Fatal("conflicting repeated connection identity accepted")
	}
}

// Exercise the same envelope and ownership validation as a fresh live client.
func ownedJoinRequestForTest(t *testing.T, store *db.Store, token, connection uint64) []byte {
	t.Helper()
	account, character, err := store.SelectedAccount(context.Background())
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
	join := SelectedAccountJoin{ServiceToken: token, Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: connection},
		Profile: SelectedAccountJoinProfile{Unknown00: resourcePointer(uint8(0)), ClientTag: new([128]byte), Unknown88: resourcePointer(uint64(0)), Unknown90: resourcePointer(uint64(0)), Unknown98: resourcePointer(uint64(0)), ConnectionIdentity: &connection, UnknownA8: resourcePointer(int32(0)), UnknownAC: resourcePointer(int32(0)), HardwareID: new([8]byte)}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	envelope := SelectedAccountEnvelope{Variant: DefaultSelectedAccountVariant, Kind: SAJoinRequest, Body: body}
	binary.BigEndian.PutUint64(envelope.ServiceToken[:], token)
	return envelope.Marshal()
}

func TestActivityPreparationRetriesAndBindsLatestOwnedConnection(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "admission.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Registry: NewRegistry()}
	main := &Session{id: "main", role: "main", server: server}
	activity := &Session{id: "activity", role: "activity", server: server}
	server.Registry.register(main)
	server.Registry.register(activity)
	if _, err := main.resourceActivity.selectActivity(marsExclusionZoneActivity); err != nil {
		t.Fatal(err)
	}
	if err := activity.publishActivityPreparation(ctx); err == nil {
		t.Fatal("missing join prepared a service")
	}
	request := ownedJoinRequestForTest(t, store, 0x1020304050607080, 0x9001)
	if err := activity.observeResourceJoin(ctx, request); err != nil {
		t.Fatal(err)
	}
	// A failed write remains retryable; no captured state is used to fill the gap.
	failed, cancel := context.WithCancel(ctx)
	cancel()
	if err := activity.publishActivityPreparation(failed); err == nil {
		t.Fatal("cancelled publication succeeded")
	}
	if main.resourceActivity.Prepared {
		t.Fatal("failed preparation consumed admission")
	}
	main.outbound = make(chan outboundBatch, 1)
	publish := func() outboundBatch {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- activity.publishActivityPreparation(ctx) }()
		var batch outboundBatch
		select {
		case batch = <-main.outbound:
		case err := <-done:
			t.Fatalf("preparation ended before publication: %v", err)
		case <-time.After(3 * time.Second):
			t.Fatal("preparation blocked")
		}
		batch.done <- nil
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		return batch
	}
	first := publish()
	if len(first.messages) != 3 || !main.resourceActivity.Prepared {
		t.Fatal("missing compact/selection/service pages")
	}
	main.participationRoster.Unknown3D9 = resourcePointer(int8(1))
	if err := activity.observeResourceJoin(ctx, request); err != nil {
		t.Fatal(err)
	}
	if main.participationRoster.Unknown3D9 == nil {
		t.Fatal("duplicate join cleared the final byte")
	}
	if err := activity.publishActivityPreparation(ctx); err != nil || len(main.outbound) != 0 {
		t.Fatal("duplicate admission published", err)
	}
	old := *activity.resourceJoin
	request = ownedJoinRequestForTest(t, store, old.ServiceToken, 0x9002)
	if err := activity.observeResourceJoin(ctx, request); err != nil {
		t.Fatal(err)
	}
	if main.participationRoster.Unknown3D9 != nil {
		t.Fatal("old connection final byte survived")
	}
	if err := main.publishResourcePreparation(ctx, old, main.resourceActivity.Generation, false); err != nil || len(main.outbound) != 0 {
		t.Fatal("retired connection published", err)
	}
	latest := publish()
	list, err := ParseResourceListPayload(latest.messages[2].payload)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := scanSelectedSchemaState(newBubbleReader(list.Parents[0].Children[0].Body), 0x808018c7, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	// The binding array's connection entry must name this socket, even when the
	// activity service token is unchanged after reconnecting.
	if len(fields[23].Children) != 32 || fields[23].Children[0].Children[1].Value != 0x9002 {
		t.Fatalf("stale connection binding: %+v", fields[23])
	}
}

func TestAuxiliaryActivityJoinsCannotReplacePrimaryBindings(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "roles.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Store: store, Registry: NewRegistry()}
	main := &Session{id: "main", role: "main", server: server, outbound: make(chan outboundBatch, 1)}
	primary := &Session{id: "primary", role: "activity", server: server}
	server.Registry.register(main)
	server.Registry.register(primary)
	if _, err := main.resourceActivity.selectActivity(venusIshtarActivity); err != nil {
		t.Fatal(err)
	}
	if err := primary.observeResourceJoin(ctx, ownedJoinRequestForTest(t, store, 123, 456)); err != nil {
		t.Fatal(err)
	}
	main.participationRoster.Unknown3D9 = resourcePointer(int8(1))
	for i, connection := range []uint64{0, 999} {
		auxiliary := &Session{id: fmt.Sprintf("auxiliary-%d", i), role: "activity", server: server, resourceJoinRole: SelectedAccountCurrentWorldStream}
		server.Registry.register(auxiliary)
		if err := auxiliary.observeResourceJoin(ctx, ownedJoinRequestForTest(t, store, uint64(700+i), connection)); err != nil {
			t.Fatal(err)
		}
		if auxiliary.resourceJoin.Identity.ConnectionIdentity != connection || auxiliary.resourceJoinRole != SelectedAccountCurrentWorldStream {
			t.Fatal("auxiliary identity was rejected or changed")
		}
		if err := auxiliary.publishActivityPreparation(ctx); err != nil {
			t.Fatal(err)
		}
		if main.resourceActivity.AdmissionToken != 123 || main.resourceActivity.AdmissionConnection != 456 || main.participationRoster.Unknown3D9 == nil || len(main.outbound) != 0 {
			t.Fatal("auxiliary join retired the primary binding or cleared the final byte")
		}
	}
}
