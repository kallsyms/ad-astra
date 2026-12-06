package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func fireteamParticipation(blob []byte, stamp uint64) []byte {
	var w SchemaBitWriter
	w.WriteBit(false)
	w.WriteBit(true) // transform absent, network present
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(true) // activity/membership absent; peer present
	w.WriteBit(true)
	w.WriteUint(uint64(len(blob)), 8)
	for _, b := range blob {
		w.WriteUint(uint64(b), 8)
	}
	w.WriteBit(true)
	w.WriteUint(stamp, 64)
	w.WriteBit(false)
	w.WriteBit(false)
	return w.Bytes()
}
func TestFireteamParticipation(t *testing.T) {
	t.Parallel()
	blob := make([]byte, 78)
	for i := range blob {
		blob[i] = byte(i + 1)
	}
	got, err := decodeFireteamTarget(fireteamParticipation(blob, 123), fireteamTarget{})
	if err != nil || !(got.Descriptor != nil && bytes.Equal(got.Descriptor.Marshal(), blob)) || got.Stamp != 123 {
		t.Fatalf("decode: %v", err)
	}
	sparse, err := decodeFireteamTarget([]byte{0}, got)
	if err != nil || !(sparse.Descriptor != nil && bytes.Equal(sparse.Descriptor.Marshal(), blob)) {
		t.Fatal("sparse report erased target", err)
	}
	if _, err = decodeFireteamTarget(fireteamParticipation(make([]byte, 129), 0), got); err == nil {
		t.Fatal("accepted oversized blob")
	}
	if _, err = decodeFireteamTarget(fireteamParticipation(make([]byte, 77), 0), got); err == nil {
		t.Fatal("accepted wrong native size")
	}
	reset, err := decodeFireteamTarget(fireteamParticipation(nil, 124), got)
	if err != nil || reset.Descriptor != nil {
		t.Fatal("target was not cleared", err)
	}
	p := got.resource(100)
	if len(p.Children) != 2 || p.Key != 100 || p.Children[0].Key != 100 || p.Children[1].Key != 100 {
		t.Fatal("wrong target linkage")
	}
	r := newBubbleReader(p.Children[1].Body)
	if !r.bit() || r.u(64) != 100 || !r.bit() || !r.bit() || r.u(8) != 78 {
		t.Fatal("wrong target schema header")
	}
	for _, b := range blob {
		if r.u(8) != uint64(b) {
			t.Fatal("connection byte changed")
		}
	}
	if !r.bit() || r.u(64) != 123 || r.err != nil {
		t.Fatal("stamp changed")
	}
	if len(reset.resource(100).Children) != 1 {
		t.Fatal("offline target retained descriptor")
	}
}

func TestFireteamSubscriptionUsesPeerAndRevokesOnClose(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "fireteam.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "rpcn", "guest", "Guest")
	if err != nil {
		t.Fatal(err)
	}
	guestStore, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	hostAccount, err := root.Account(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(hostAccount.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	hostStore, err := root.WithAccount(ctx, hostAccount.ID)
	if err != nil {
		t.Fatal(err)
	}
	host := &Session{id: "host", role: "main", server: &Server{Store: hostStore, Registry: registry}}
	guest := &Session{id: "guest", role: "main", server: &Server{Store: guestStore, Registry: registry}, outbound: make(chan outboundBatch, 8)}
	registry.register(host)
	registry.register(guest)
	blob := bytes.Repeat([]byte{0x37}, 78)
	if err := host.observeFireteamTarget(ctx, fireteamParticipation(blob, 3)); err != nil {
		t.Fatal(err)
	}
	request := make([]byte, 9)
	request[0] = 7
	binary.BigEndian.PutUint64(request[1:], key)
	handled, err := guest.subscribeFireteamTarget(ctx, request)
	if !handled || err != nil {
		t.Fatal(handled, err)
	}
	read := func() ResourceParent {
		t.Helper()
		select {
		case batch := <-guest.outbound:
			if len(batch.messages) != 1 || !batch.messages[0].publicPeerResource {
				t.Fatal("peer data entered self projection")
			}
			list, err := ParseResourceListPayload(batch.messages[0].payload)
			if err != nil || len(list.Parents) != 1 {
				t.Fatal("bad target packet", err)
			}
			if list.Parents[0].Key != key {
				t.Fatal("rewrote target account")
			}
			return list.Parents[0]
		default:
			t.Fatal("missing resource update")
			return ResourceParent{}
		}
	}
	first := read()
	if len(first.Children) != 2 {
		t.Fatal("missing live peer")
	}
	if err := host.observeFireteamTarget(ctx, fireteamParticipation(blob, 4)); err != nil {
		t.Fatal(err)
	}
	second := read()
	if second.Sequence != first.Sequence+1 {
		t.Fatal("noncontiguous target revisions")
	}
	host.closeFireteamTarget()
	revoked := read()
	if len(revoked.Children) != 1 || revoked.Sequence != second.Sequence+1 {
		t.Fatal("disconnect did not revoke target")
	}
	r := newBubbleReader(revoked.Children[0].Body)
	r.bit()
	r.u(64)
	if r.u(64) != 0 {
		t.Fatal("offline account still joinable")
	}
	guest.unsubscribeFireteamTarget(request)
	if err := host.observeFireteamTarget(ctx, fireteamParticipation(blob, 5)); err != nil {
		t.Fatal(err)
	}
	if len(guest.outbound) != 0 {
		t.Fatal("unsubscribed peer received target")
	}
}

func TestTowerFireteamAdmissionRequiresLiveReservationAndOwnCharacter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "tower.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"admitted", "unreserved", "other-character", "retired", "occupied", "full"} {
		t.Run(name, func(t *testing.T) {
			registry := NewRegistry()
			server := &Server{Store: store, Registry: registry, SharedTower: true, authenticated: true}
			host := &Session{id: "host", role: "main", authenticatedAccountID: "host", server: server}
			main := &Session{id: "guest-main", role: "main", authenticatedAccountID: "guest", server: server}
			world := &Session{id: "world", role: "activity", authenticatedAccountID: "host", server: server}
			guest := &Session{id: "guest", role: "activity", authenticatedAccountID: "guest", server: server}
			registry.register(host)
			registry.register(main)
			mask := uint32(3)
			room := &towerInstance{host: host, world: world, members: map[*Session]bool{host: true}, streams: map[*Session]int{world: 0}}
			room.state.Counters[1] = &mask
			id := bytes.Repeat([]byte{7}, 40)
			binary.BigEndian.PutUint64(id[24:32], characterKey)
			room.state.Slots[1].Identity = append([]byte(nil), id...)
			registry.towers = []*towerInstance{room}
			switch name {
			case "unreserved":
				mask = 1
			case "other-character":
				id[31] ^= 1
			case "retired":
				room.retired = true
			case "occupied":
				room.streams[&Session{}] = 1
			case "full":
				for i := 1; i < worldPlayerLimit("tower"); i++ {
					room.members[&Session{}] = true
				}
			}
			data := make([]byte, 52)
			copy(data[12:], id)
			data[51]++
			err := guest.bindTowerFireteamGuest(ctx, fireteamSchemaRequest(SAJoinRequest, data))
			if name == "admitted" {
				if err != nil || guest.sharedTower != room || main.sharedTower != room || !room.members[main] {
					t.Fatal("reserved follower was not admitted", err)
				}
			} else if guest.sharedTower != nil || room.members[main] {
				t.Fatal("unadmitted follower changed world membership")
			}
		})
	}
}

func TestPublicJoinStateMirrorsLiveFlagsAndMergesSparseReports(t *testing.T) {
	t.Parallel()
	// A loaded Tower reports five free slots, Friends Only and no blocking flags.
	var state SchemaBitWriter
	state.WriteBit(true)
	state.WriteUint(133, 8)
	state.WriteUint(133, 8)
	state.WriteUint(2, 3)
	state.WriteUint(0, 5)
	state.WriteBit(false)
	state.WriteBit(false)
	report := func(update []byte) []byte {
		spans, err := schemaFieldSpans(update, SchemaPublicJoinState)
		if err != nil {
			t.Fatal(err)
		}
		var w SchemaBitWriter
		w.WriteBit(false)
		w.WriteBit(true)
		w.WriteBit(true)
		copySchemaBits(&w, update, 0, spans[len(spans)-1].End)
		w.WriteUint(0, 4)
		return w.Bytes()
	}
	got, err := decodePublicJoinState(report(state.Bytes()), nil)
	if err != nil || !bytes.Equal(got, state.Bytes()) {
		t.Fatal("live flags changed", err)
	}
	var sparse SchemaBitWriter
	sparse.WriteBit(false)
	sparse.WriteBit(true)
	sparse.WriteUint(0x80000001, 32)
	sparse.WriteBit(false)
	got, err = decodePublicJoinState(report(sparse.Bytes()), got)
	if err != nil {
		t.Fatal(err)
	}
	spans, err := schemaFieldSpans(got, SchemaPublicJoinState)
	if err != nil || !spans[0].Present || !spans[1].Present {
		t.Fatal("sparse report erased flags", err)
	}
	child, err := publicCompactChild(bapwire.ClientBuildPS3, 42, resourcePointer(int16(1)), got)
	if err != nil || child.Key != 42 || child.Token != BAP7BTokenCompactActivity {
		t.Fatal("wrong public row", err)
	}
	r := newBubbleReader(child.Body)
	if r.bit() || !r.bit() || r.u(16) != 0x8001 || r.u(2) != 0 || !r.bit() || !r.bit() || r.u(8) != 133 || r.u(8) != 133 || r.u(3) != 2 || r.u(5) != 0 {
		t.Fatal("loaded friend retained matchmaking flag")
	}
	unchanged, err := decodePublicJoinState([]byte{0}, got)
	if err != nil || !bytes.Equal(unchanged, got) {
		t.Fatal("absent state erased snapshot", err)
	}
}

func fireteamSchemaRequest(kind SelectedAccountKind, data []byte) SelectedAccountRequest {
	b := append(make([]byte, 4), data...)
	var trailer [4]byte
	copy(trailer[:], b[len(b)-4:])
	return requestFromHistoricalCaptureParts([8]byte{1, 2, 3}, kind, b[:len(b)-4], trailer)
}

func decodeFireteamTarget(body []byte, previous fireteamTarget) (fireteamTarget, error) {
	report, err := parseParticipationReport(body, bapwire.ClientBuildPS3)
	if err != nil {
		return previous, err
	}
	return report.target(previous)
}

func decodePublicJoinState(body, previous []byte) ([]byte, error) {
	report, err := parseParticipationReport(body, bapwire.ClientBuildPS3)
	if err != nil {
		return previous, err
	}
	return report.publicState(previous)
}
