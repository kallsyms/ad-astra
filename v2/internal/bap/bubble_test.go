package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const towerCrossingSource = "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"

type crossingKey struct {
	order, id int
	kind      SelectedAccountKind
	length    int
}

var crossingCache struct {
	once sync.Once
	rows map[crossingKey][]byte
	err  error
}

func crossingPacket(t *testing.T, order, id int, kind SelectedAccountKind, bodyLen ...int) []byte {
	t.Helper()
	crossingCache.once.Do(func() {
		crossingCache.rows = make(map[crossingKey][]byte)
		f, err := os.Open(filepath.Join("../../..", towerCrossingSource))
		if err != nil {
			crossingCache.err = err
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 4096), 4<<20)
		for scanner.Scan() {
			var row struct {
				Order int    `json:"frame_order"`
				ID    int    `json:"id"`
				Hex   string `json:"payload_hex"`
			}
			if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
				crossingCache.err = err
				return
			}
			if row.Order < 800 || row.Order > 1800 || (row.ID != 8 && row.ID != 9) {
				continue
			}
			raw, err := hex.DecodeString(row.Hex)
			if err != nil {
				crossingCache.err = err
				return
			}
			if len(raw) < 17 {
				continue
			}
			k := crossingKey{row.Order, row.ID, SelectedAccountKind(readMSBUintBits(raw, 72, 32)), int(readMSBUintBits(raw, 104, 32))}
			crossingCache.rows[k] = raw
		}
		crossingCache.err = scanner.Err()
	})
	if crossingCache.err != nil {
		t.Fatal(crossingCache.err)
	}
	for key, raw := range crossingCache.rows {
		if key.order == order && key.id == id && key.kind == kind && (len(bodyLen) == 0 || key.length == bodyLen[0]) {
			return append([]byte(nil), raw...)
		}
	}
	t.Fatalf("capture packet %d/%x/%x missing", order, id, kind)
	return nil
}

func crossingResponse(t *testing.T, order int, kind SelectedAccountKind) SelectedAccountResponse {
	t.Helper()
	r, err := ParseSelectedAccountResponse(crossingPacket(t, order, 9, kind))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func crossingDelta(t *testing.T, order int, bodyLen ...int) bubbleDelta {
	t.Helper()
	r, err := ParseSelectedAccountRequest(crossingPacket(t, order, 8, SAClientAuthoritativeDataUpdate, bodyLen...))
	if err != nil {
		t.Fatal(err)
	}
	selector, data, ok := selectedAccountSchemaBody(r)
	if !ok || selector != 0 {
		t.Fatal("schema envelope")
	}
	d, ok := parseBubbleDelta(data)
	if !ok {
		t.Fatalf("decode delta %d: %x", order, data)
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeBubbleDelta(&w, d)
	if !bytes.Equal(w.Bytes(), data) {
		t.Fatalf("delta round trip %d", order)
	}
	return d
}

func TestTowerBubbleMembershipCapture(t *testing.T) {
	// Both directions, plus menu-state changes on either side. Revisions are
	// taken from the previous live state, not hard-coded request ordinals.
	for _, tc := range []struct {
		request, response int
		refsOnly          bool
	}{{916, 931, false}, {1102, 1123, true}, {1242, 1247, false}, {1338, 1342, false}, {1405, 1418, true}} {
		var d bubbleDelta
		if !tc.refsOnly {
			d = crossingDelta(t, tc.request)
		}
		// Frame 1102/1405 also contains a preceding short state update.
		if tc.refsOnly {
			d = crossingDelta(t, tc.request, 22)
			d.State = nil
		}
		want := crossingResponse(t, tc.response, SAReplicateMembership)
		b := towerBubbleState{revision: uint32(readMSBUintBits(want.Body, 1, 32)) - 1}
		got := b.membership(d, false)
		if !bytes.Equal(got, want.Body) {
			t.Errorf("request %d membership\ngot  %x\nwant %x", tc.request, got, want.Body)
		}
	}
}

func TestTowerBubbleMemberReconciliationCapture(t *testing.T) {
	for _, tc := range []struct {
		before, after int
		current       int32
	}{{1054, 1132, 16}, {1375, 1460, 24}} {
		b := towerBubbleState{}
		b.observe(crossingResponse(t, tc.before, SAReplicateMembership))
		if len(b.members) != 40 {
			t.Fatalf("decoded %d members", len(b.members))
		}
		b.current = &bubbleReference{Index: tc.current}
		b.requested = &bubbleReference{Index: 40 - tc.current}
		b.reconcileMembers(2)
		want := crossingResponse(t, tc.after, SAReplicateMembership)
		b.revision = uint32(readMSBUintBits(want.Body, 1, 32)) - 1
		state := int8(2)
		got := b.membership(bubbleDelta{State: &state}, true)
		if !bytes.Equal(got, want.Body) {
			for i := range got {
				if i >= len(want.Body) || got[i] != want.Body[i] {
					t.Errorf("frame %d differs at %#x: got %02x want %02x (length %d/%d)", tc.after, i, got[i], want.Body[i], len(got), len(want.Body))
					break
				}
			}
		}
	}
}

func TestTowerBubbleReferenceRejectsUnsupportedData(t *testing.T) {
	for _, data := range [][]byte{nil, {0xa1}, {0xa1, 0x81}, {0xa1, 0x80, 0}, {0xff, 0xff}} {
		if _, ok := parseBubbleDelta(data); ok {
			t.Errorf("accepted %x", data)
		}
	}
}

// Exercise the handler and its output queue, not just the individual codecs.
func TestTowerBubbleRoundTripAndRepeat(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 8)}
	for _, v := range []SelectedAccountResponse{crossingResponse(t, 836, SASensorAuthUpdate), crossingResponse(t, 896, SAReplicateMembership), crossingResponse(t, 1058, SAGlobalActivityState), crossingResponse(t, 1058, 2)} {
		s.towerBubble.observe(v)
	}

	receive := func() []SelectedAccountResponse {
		t.Helper()
		select {
		case batch := <-s.outbound:
			var out []SelectedAccountResponse
			for _, msg := range batch.messages {
				r, err := ParseSelectedAccountResponse(msg.payload)
				if err != nil {
					t.Fatal(err)
				}
				r.Context = msg.context
				out = append(out, r)
			}
			batch.done <- nil
			return out
		case <-ctx.Done():
			t.Fatal("no bubble response")
			return nil
		}
	}
	send := func(order int, kind SelectedAccountKind, responds bool, bodyLen ...int) []SelectedAccountResponse {
		t.Helper()
		req, err := ParseSelectedAccountRequest(crossingPacket(t, order, 8, kind, bodyLen...))
		if err != nil {
			t.Fatal(err)
		}
		// Deliberately drift the service token and request context from retail.
		req.ServiceToken = [8]byte{9, 8, 7, 6, 5, 4, 3, 2}
		s.serviceToken = req.ServiceToken
		done := make(chan error, 1)
		go func() {
			ok, err := s.handleTowerBubble(ctx, req, 1000, uint32(order+5000))
			if !ok && err == nil {
				err = fmt.Errorf("unhandled kind %x", kind)
			}
			done <- err
		}()
		var out []SelectedAccountResponse
		if responds {
			out = receive()
			for _, r := range out {
				if r.ServiceToken != req.ServiceToken {
					t.Fatal("captured token leaked")
				}
			}
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return out
	}
	assertBody := func(out []SelectedAccountResponse, order int, kind SelectedAccountKind, exactRevision bool) {
		t.Helper()
		got, ok := selectedAccountResponseOfKind(out, kind)
		if kind == SASensorAuthUpdate {
			for _, candidate := range out {
				if candidate.RowKind == kind && len(candidate.Body) > 1000 && candidate.Body[1]&0x80 == 0 {
					got, ok = candidate, true
				}
			}
		}
		if !ok {
			t.Fatalf("missing response %x", kind)
		}
		want := crossingResponse(t, order, kind).Body
		if kind == SASensorAuthUpdate && len(want) > 1000 {
			// Scene values are now generated, not byte-for-byte replayed.
			// Retail still supplies an independent expected identity roster.
			actual, err := readInitialSensorRecords(got.Body)
			if err != nil {
				t.Fatal(err)
			}
			expected, err := readInitialSensorRecords(want)
			if err != nil {
				t.Fatal(err)
			}
			if s.towerBubble.crossed {
				// Crossing must preserve live admission rather than reset the
				// common player/cinematic state back to its bootstrap values.
				for key := range expected {
					if key.Key == 0x40aebf90 || key.Key == 0xf2d88bd0 {
						delete(expected, key)
					}
				}
			}
			if len(actual) != len(expected) {
				t.Fatalf("scene roster count %d/%d", len(actual), len(expected))
			}
			for key := range expected {
				if _, ok := actual[key]; !ok {
					t.Fatalf("missing native scene sensor %v", key)
				}
			}
			return
		}
		if !exactRevision {
			want = append([]byte(nil), want...)
			if kind == SAReplicateMembership {
				writeMSBUintBits(want, 1, 32, readMSBUintBits(got.Body, 1, 32))
			} else if kind == 0x17 {
				want[0] = got.Body[0]
			} else if kind == 0x18 {
				writeMSBUintBits(want, 3, 8, readMSBUintBits(got.Body, 3, 8))
			} else if kind == SASensorAuthUpdate {
				writeMSBUintBits(want, 9, 32, readMSBUintBits(got.Body, 9, 32))
			}
		}
		if !bytes.Equal(got.Body, want) {
			t.Fatalf("frame %d kind %x generated body differs (length %d/%d)", order, kind, len(got.Body), len(want))
		}
	}
	// Take over after the initial join, then acknowledge each requested
	// bubble before attempting the first boundary handoff.
	initial := send(916, SAClientAuthoritativeDataUpdate, true)
	assertBody(initial, 931, SAReplicateMembership, true)
	assertBody(initial, 917, SASensorAuthUpdate, false)
	assertBody(send(975, SAClientAuthoritativeDataUpdate, true), 977, SAReplicateMembership, true)
	assertBody(send(994, SAClientAuthoritativeDataUpdate, true), 995, SAReplicateMembership, true)
	assertBody(send(1053, SAClientAuthoritativeDataUpdate, true), 1054, SAReplicateMembership, true)
	for lap := 0; lap < 2; lap++ {
		for _, trip := range []struct{ release, abandon, claim, purge, purged, refs, member, ready, full int }{{1094, 1096, 1099, 1103, 1107, 1102, 1123, 1131, 1132}, {1399, 0, 1402, 1406, 1419, 1405, 1418, 1459, 1460}} {
			if (lap > 0 || trip.release == 1399) && !(lap == 1 && trip.release == 1399) {
				preparation := send(1373, SAClientAuthoritativeDataUpdate, true)
				if lap == 0 && trip.release == 1399 {
					assertBody(preparation, 1375, SAReplicateMembership, false)
				}
			}
			send(trip.release, 0x20, false)
			if trip.abandon != 0 {
				send(trip.abandon, 0x19, false)
			}
			claim := receive()
			if claim[0].RowKind != SASensorAuthUpdate || claim[0].Body[1]&0x80 == 0 {
				t.Fatal("sensor owner must be withdrawn before entity claim")
			}
			assertBody(claim, trip.claim, SAReplicateMembership, lap == 0 && trip.release == 1094)
			assertBody(claim, trip.claim, 0x17, lap == 0)
			if lap == 0 {
				assertBody(send(trip.purge, 0x1a, true), trip.purged, 0x18, true)
			}
			send(trip.refs, SAClientAuthoritativeDataUpdate, false, 2)
			refs := send(trip.refs, SAClientAuthoritativeDataUpdate, true, 22)
			if lap == 1 && trip.release == 1399 {
				member, ok := selectedAccountResponseOfKind(refs, SAReplicateMembership)
				if !ok || len(member.Body) < 1000 || !s.towerBubble.referencedMembersReady() {
					t.Fatal("coalesced crossing readiness was not published")
				}
			} else {
				assertBody(refs, trip.member, SAReplicateMembership, false)
			}
			source := refs
			if lap != 0 {
				if _, ok := selectedAccountResponseOfKind(refs, SASensorAuthUpdate); ok {
					t.Fatal("destination scene sent before client purge")
				}
				source = send(trip.purge, 0x1a, true)
				assertBody(source, trip.purged, 0x18, false)
			}
			var scene []SelectedAccountResponse
			for _, response := range source {
				if response.RowKind == SASensorAuthUpdate {
					scene = append(scene, response)
				}
			}
			if len(scene) != 2 || scene[0].Body[1]&0x80 == 0 || len(scene[1].Body) < 1000 {
				t.Fatal("sensor owner must be reacquired before the destination scene")
			}
			snapshot := 1110
			if trip.release == 1399 {
				snapshot = 917
			}
			assertBody(scene, snapshot, SASensorAuthUpdate, false)
			assertBody(send(trip.ready, SAClientAuthoritativeDataUpdate, true), trip.full, SAReplicateMembership, false)
			previousSequence := s.towerBubble.sensorSequence
			keepalive := send(907, SAActivityClientKeepaliveRequest, true)
			if len(keepalive) != 1 || keepalive[0].RowKind != SASensorAuthUpdate || len(keepalive[0].Body) != 6 ||
				readMSBUintBits(keepalive[0].Body, 9, 32) != uint64(previousSequence+1) {
				t.Fatal("idle crossing did not receive a fresh empty sensor update")
			}
		}
	}
	if s.towerBubble.epoch != 8 {
		t.Fatalf("authority epoch=%d, want 8", s.towerBubble.epoch)
	}
}

func TestTowerBubbleScopeAndLeave(t *testing.T) {
	req, err := ParseSelectedAccountRequest(crossingPacket(t, 1094, 8, 0x20))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                   string
		tower, active, mission bool
	}{{"not Tower", false, true, false}, {"bootstrap", true, false, false}, {"mission", true, true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Session{towerBubble: towerBubbleState{tower: tc.tower, active: tc.active}, worldMissionSelected: tc.mission}
			if handled, err := s.handleTowerBubble(context.Background(), req, 1, 1); handled || err != nil {
				t.Fatalf("intercepted unrelated flow: %v %v", handled, err)
			}
		})
	}
	p := &bubbleRelease{timer: time.NewTimer(time.Hour)}
	defer p.timer.Stop()
	s := &Session{towerBubble: towerBubbleState{tower: true, active: true, pending: p, current: &bubbleReference{}, responseContext: 42}}
	req.Kind = SAPeerLeaveRequest
	if handled, err := s.handleTowerBubble(context.Background(), req, 1, 1); handled || err != nil {
		t.Fatalf("leave must continue to existing handler: %v %v", handled, err)
	}
	if s.towerBubble.active || s.towerBubble.pending != nil || s.towerBubble.current != nil || s.towerBubble.responseContext != 42 {
		t.Fatal("leave did not clear bubble state")
	}
	// A callback already scheduled before Leave cannot send a stale claim.
	if err := s.flushTowerBubbleRelease(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func selectedAccountResponseOfKind(responses []SelectedAccountResponse, kind SelectedAccountKind) (SelectedAccountResponse, bool) {
	for _, response := range responses {
		if response.RowKind == kind {
			return response, true
		}
	}
	return SelectedAccountResponse{}, false
}

// An empty C20 is not a complete empty batch: C19 can add entities before
// Current advances. The delayed flush must still withdraw the original source.
func TestTowerEmptyReleaseCoalescesBeforeCurrent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &Session{outbound: make(chan outboundBatch, 8)}
	b := &s.towerBubble
	*b = towerBubbleState{tower: true, active: true, current: &bubbleReference{Index: 24, Ordinal: 24}, sensorOwner: 1, snapshotSent: true}
	published := make(chan []SelectedAccountResponse, 8)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-s.outbound:
				var rows []SelectedAccountResponse
				for _, message := range batch.messages {
					row, err := ParseSelectedAccountResponse(message.payload)
					if err != nil {
						batch.done <- err
						return
					}
					rows = append(rows, row)
				}
				published <- rows
				batch.done <- nil
			}
		}
	}()
	send := func(kind SelectedAccountKind, body []byte, header uint32, want bool) {
		t.Helper()
		handled, err := s.handleTowerBubble(ctx, NewSelectedAccountRequest([8]byte{}, kind, body, header), 0, 0)
		if handled != want || err != nil {
			t.Fatalf("kind %x handled=%v: %v", kind, handled, err)
		}
	}
	empty := make([]byte, 1+entityMaskBytes)
	empty[0] = 1
	send(0x20, empty, 1, false) // Unknown outer schemas remain rejected.
	send(0x20, empty[:len(empty)-1], 0, false)
	send(0x20, empty, 0, true)
	s.mu.Lock()
	pending := b.pending
	pending.timer.Stop() // Deterministically keep the aggregation window open.
	s.mu.Unlock()
	abandon := append(append([]byte(nil), empty...), 0x20)
	abandon[9] = 4
	malformed := append([]byte(nil), abandon...)
	malformed[len(malformed)-1] |= 1
	send(0x19, malformed, 0, false)
	send(0x19, abandon, 0, true)
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 16, Ordinal: 16}}})
	send(SAClientAuthoritativeDataUpdate, w.Bytes(), 0, true)
	rows := <-published
	claim, ok := selectedAccountResponseOfKind(rows, 0x17)
	if !ok {
		t.Fatal("coalesced nonempty release lost its entity claim")
	}
	mask, err := parseEntityAuthorityMask(claim.Body, true)
	if err != nil || mask.Entities[8] != 4 {
		t.Fatal("claim lost C19 entities", err)
	}
	if b.current.Index != 16 || b.sensorReleased != 4 || b.purgeReceived || len(b.pendingScene) == 0 {
		t.Fatal("advanced Current changed the source or bypassed destination purge gating")
	}
	if err := s.flushTowerBubbleRelease(ctx, pending); err != nil {
		t.Fatal(err)
	}
	select {
	case <-published:
		t.Fatal("stale release callback republished a claim")
	default:
	}
}
