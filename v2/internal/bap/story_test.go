package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"path/filepath"
	"testing"
	"time"
)

const ghostSenseHex = "003afed1b401600d300000003800000000000000100000000b0100404380000000c040153a40000000400000001fc000004000000040000000000000004000000040000000000000000000000100"

// A newly observed collectible, not the Restoration mission scan. This tests
// the general incident envelope against a live input absent from our original
// hardware fixtures. No semantics are assigned to the event-specific payload.
func TestDeadGhostCollectionIncident(t *testing.T) {
	b, err := hex.DecodeString("12f037889470b89d0c8800000003bcd7b212804000811c9dc5811c9dc5811c9dc5200000000ef35ec80c0003c4dda8b71ca135d50defc3fa1b7b7242edf8383d963ad883d0c1c8260bee30000000e0")
	if err != nil {
		t.Fatal(err)
	}
	x, err := DecodeStoryIncident(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Events) != 2 || x.Events[0] != 1504 || x.Events[1] != 1777 || len(x.Arguments) != 0 || len(x.Payload) != 74 {
		t.Fatalf("unexpected collectible incident: %+v", x)
	}
	for n := 0; n < len(b); n++ {
		if _, err := DecodeStoryIncident(b[:n]); err == nil {
			t.Fatalf("accepted collectible incident truncation %d", n)
		}
	}
}

func TestStoryCaptureDecoders(t *testing.T) {
	b, _ := hex.DecodeString(ghostSenseHex)
	x, err := DecodeStorySense(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Records) != 1 || !restorationGhostSense(x.Records[0]) || x.Records[0].Sequence != 2 {
		t.Fatalf("%+v", x)
	}
	for n := 0; n < len(b); n++ {
		if _, err := DecodeStorySense(b[:n]); err == nil {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	bad := append([]byte(nil), b...)
	bad[len(bad)-1] |= 1
	if _, err := DecodeStorySense(bad); err == nil {
		t.Fatal("accepted nonzero padding")
	}
	bad = append([]byte(nil), b...)
	writeMSBUintBits(bad, 199, 32, 0x8080ffff)
	if _, err := DecodeStorySense(bad); err == nil {
		t.Fatal("accepted unknown dynamic schema")
	}
	for _, tc := range []struct {
		hex string
		id  uint16
		n   int
	}{
		{"0dbb01a47f1fbce8800000003bcd7b2000", 2934, 13},
		{"0d7a87447f1fbd08800000003bcd7b20800000003bcd7b2030000f1346a35595be113266cd1e4b3be25981f4feb0a998c1f108b1415041e065daa840f6c0", 2805, 58},
	} {
		b, _ := hex.DecodeString(tc.hex)
		x, err := DecodeStoryIncident(b)
		if err != nil {
			t.Fatal(err)
		}
		if len(x.Events) != 1 || x.Events[0] != tc.id || len(x.Payload) != tc.n {
			t.Fatalf("%+v", x)
		}
		for n := 0; n < len(b); n++ {
			if _, err := DecodeStoryIncident(b[:n]); err == nil {
				t.Fatalf("accepted incident truncation %d", n)
			}
		}
	}
}
func TestStoryCoalescedSense(t *testing.T) {
	b, _ := hex.DecodeString(ghostSenseHex)
	const recordBits = 607
	joined := make([]byte, 154)
	for n := 0; n < 2; n++ {
		for bit := 0; bit < recordBits; bit++ {
			writeMSBUintBits(joined, 10+n*recordBits+bit, 1, readMSBUintBits(b, 10+bit, 1))
		}
	}
	x, err := DecodeStorySense(joined)
	if err != nil || len(x.Records) != 2 {
		t.Fatalf("batch: %+v %v", x, err)
	}
	// A recognized first record must not make a mixed unsupported batch valid.
	writeMSBUintBits(joined, 10+recordBits+1+32, 7, 13)
	if _, err := DecodeStorySense(joined); err == nil {
		t.Fatal("accepted unsupported second record")
	}
}

func TestStoryProjectionCaptureAvailable(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	wanted := 0
	for _, list := range storyObjectiveRows {
		wanted += len(list)
	}
	if len(rows) != wanted {
		t.Fatalf("rows=%d", len(rows))
	}
	for key, row := range rows {
		if row.Body[1]&0x80 != 0 {
			t.Fatalf("unexpected authority map %+v", key)
		}
	}
}

// Real request decoding through the adapter, with two independent writers.
func TestStorySharedSocketsTransitionAndIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	registry := NewRegistry()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "story.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := &Server{Registry: registry, Store: store}
	main := &Session{id: "main-test", role: "main", server: server}
	registry.register(main)
	if err := main.selectStoryInstance(ctx, true, 10); err != nil {
		t.Fatal(err)
	}
	a := main.missionInstance()
	for n := 0; n < 2; n++ {
		s := &Session{id: fmt.Sprintf("activity-%d", n), role: "activity", server: server, restorationSelected: true, outbound: make(chan outboundBatch, 16)}
		registry.register(s)
		if err := s.bindRestorationProfile(); err != nil {
			t.Fatal(err)
		}
		if s.missionInstance() != a || s.restorationSocket != n+1 {
			t.Fatal("role did not share launch")
		}
		fixtureName := "restoration-setup"
		if n == 1 {
			fixtureName = "restoration-secondary-setup"
		}
		fixture, _, err := LoadSelectedAccountBurstFixture(fixtureName)
		if err != nil {
			t.Fatal(err)
		}
		req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		req.ServiceToken = [8]byte{9, 8, 7, 6, 5, 4, 3, byte(n + 1)}
		s.serviceToken = req.ServiceToken
		s.noteSelectedAccountSetup(fixture.CapturedRequestPayload, req.Marshal())
		s.restorationWire().sensorSequence = 9000
		s.restorationWire().responseContext = 10000
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case batch := <-s.outbound:
					batch.done <- nil
				}
			}
		}()
	}
	if err := a.ready(ctx); err != nil {
		t.Fatal(err)
	}
	// NewSelectedAccountRequest.Body is normalized by packet kind. Use a parse
	// roundtrip so schema bytes at offset 21 match retail transport exactly.
	sense, _ := hex.DecodeString(ghostSenseHex)
	feedSchema := func(s *Session, kind SelectedAccountKind, b []byte) {
		t.Helper()
		p := make([]byte, 21+len(b))
		p[0] = 1
		copy(p[1:9], s.serviceToken[:])
		binary.BigEndian.PutUint32(p[9:13], uint32(kind))
		binary.BigEndian.PutUint32(p[13:17], uint32(len(b)))
		copy(p[21:], b)
		req, err := ParseSelectedAccountRequest(p)
		if err != nil {
			t.Fatal(err)
		}
		if err = a.input(ctx, s, req); err != nil {
			t.Fatal(err)
		}
	}
	feedSchema(a.sockets[0], SAKind06, sense)
	if a.game.Snapshot().State["ghost"] != nil {
		t.Fatal("wrong role gained authority")
	}
	feedSchema(a.sockets[1], SAKind06, sense)
	for _, h := range []string{"0dbb01a47f1fbce8800000003bcd7b2000", "0d7a87447f1fbd08800000003bcd7b20800000003bcd7b2030000f1346a35595be113266cd1e4b3be25981f4feb0a998c1f108b1415041e065daa840f6c0"} {
		b, _ := hex.DecodeString(h)
		feedSchema(a.sockets[1], SAIncident, b)
	}
	if got := a.game.Snapshot(); got.State["phase"] != "access_cosmodrome_network" || len(got.Pending) != 0 {
		t.Fatalf("%+v", got)
	}
	seq := a.streams[0].sensorSequence
	feedSchema(a.sockets[1], SAKind06, sense)
	if a.streams[0].sensorSequence != seq || seq <= 9000 {
		t.Fatal("duplicate emission or stale sequence")
	}
	if err := main.selectStoryInstance(ctx, true, 10); err != nil || main.missionInstance() != a {
		t.Fatal("duplicate launch recreated instance")
	}
	if err := main.selectStoryInstance(ctx, true, 11); err != nil {
		t.Fatal(err)
	}
	if main.missionInstance() == a || !a.retired || main.missionInstance().game.Snapshot().State["phase"] != "loading" || a.sockets[0].missionInstance() != a {
		t.Fatal("launch isolation failed")
	}
}
