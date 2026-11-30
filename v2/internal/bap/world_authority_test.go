package bap

import (
	"bufio"
	"bytes"
	"os"
	"testing"
)

func TestWorldAuthorityHardwareReferences(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	wanted := map[int]int{45012: 13, 45263: 100, 45453: 208, 45454: 216}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 8<<20)
	for scanner.Scan() {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		size, want := wanted[row.FrameOrder]
		if !want || row.ID != int(MsgSelectedAccountReq) {
			continue
		}
		req, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil || req.Kind != SAClientAuthoritativeDataUpdate || len(req.Body) != size {
			continue
		}
		data := req.Body
		d, ok := decodeWorldAuthority(data)
		if !ok {
			t.Fatalf("frame %d did not decode", row.FrameOrder)
		}
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, d)
		if !bytes.Equal(w.Bytes(), data) {
			t.Fatalf("frame %d world-authority round trip differs", row.FrameOrder)
		}
		if size < 200 {
			if d.Requested == nil || d.Requested.Index != 48 || d.Requested.Hash != 0xa9276ae3 {
				t.Fatal("wrong requested reference")
			}
			if size == 100 && (d.Requested.Peer == nil || d.Requested.Peer.Role != 1 || len(d.Requested.Peer.Record) != 78) {
				t.Fatalf("wrong peer: %+v", d.Requested.Peer)
			}
		} else if d.Current == nil || d.Current.Index != 48 || d.Current.Peer == nil || d.Current.Peer.Owner != 265207422474838 || d.Requested == nil || d.Requested.Index != 56 || d.State == nil || *d.State != 3 || len(d.Identity) != (size-200)/8 {
			t.Fatalf("wrong handoff at %d: %+v", row.FrameOrder, d)
		}
		if _, ok := decodeWorldAuthority(data[:len(data)-1]); ok {
			t.Fatal("truncated authority accepted")
		}
		if _, ok := decodeWorldAuthority(append(append([]byte(nil), data...), 1)); ok {
			t.Fatal("unknown authority tail accepted")
		}
		delete(wanted, row.FrameOrder)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(wanted) != 0 {
		t.Fatalf("missing anchors: %v", wanted)
	}
}
