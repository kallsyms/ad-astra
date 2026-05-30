package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestResourceListMarshalSimpleShapes(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		payload := resourceListPayload(ResourceList{})
		if got := hex.EncodeToString(payload); got != "00000000" {
			t.Fatalf("empty resource list = %s, want count-only payload", got)
		}
	})

	t.Run("one parent no children", func(t *testing.T) {
		payload := resourceListPayload(ResourceList{Parents: []ResourceParent{{
			Type:  1,
			Key:   1,
			Flags: 1,
		}}})
		if got := hex.EncodeToString(payload); got != "00000001000000010000000000000001000000000100000000" {
			t.Fatalf("one-parent resource list = %s", got)
		}

		parsed, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.ParentCount() != 1 || parsed.ChildCount() != 0 {
			t.Fatalf("parsed counts = parents %d children %d, want 1/0", parsed.ParentCount(), parsed.ChildCount())
		}
		parent := parsed.Parents[0]
		if parent.Type != 1 || parent.Key != 1 || parent.Sequence != 0 || parent.Flags != 1 {
			t.Fatalf("parsed parent = %+v, want type/key 1, seq 0, flags 1", parent)
		}
	})

	t.Run("parent with child", func(t *testing.T) {
		list := ResourceList{Parents: []ResourceParent{{
			Type:     4,
			Key:      0x4000000007bad13f,
			Sequence: 0x12,
			Flags:    1,
			Children: []ResourceChild{{
				Token: 0xb5df2907,
				Key:   0x4000000007bad13f,
				Body:  []byte{0xaa, 0xbb},
			}},
		}}}
		payload := resourceListPayload(list)
		parsed, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.ParentCount() != 1 || parsed.ChildCount() != 1 {
			t.Fatalf("parsed counts = parents %d children %d, want 1/1", parsed.ParentCount(), parsed.ChildCount())
		}
		child := parsed.Parents[0].Children[0]
		if child.Token != 0xb5df2907 || child.Key != 0x4000000007bad13f || !bytes.Equal(child.Body, []byte{0xaa, 0xbb}) {
			t.Fatalf("parsed child = %+v", child)
		}
		roundTrip, err := parsed.MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(roundTrip, payload) {
			t.Fatalf("round trip changed payload: got %x want %x", roundTrip, payload)
		}
	})
}

func TestParseResourceListRejectsTruncatedChild(t *testing.T) {
	payload := resourceListPayload(ResourceList{Parents: []ResourceParent{{
		Type: 4,
		Key:  0x4000000007bad13f,
		Children: []ResourceChild{{
			Token: 0xb5df2907,
			Key:   0x4000000007bad13f,
			Body:  []byte{0xaa, 0xbb},
		}},
	}}})

	if _, err := ParseResourceListPayload(payload[:len(payload)-1]); err == nil {
		t.Fatal("ParseResourceListPayload accepted a truncated child body")
	}
}

func TestParseResourceListRejectsImplausibleCountsBeforeAllocation(t *testing.T) {
	if _, err := ParseResourceListPayload([]byte{0xff, 0xff, 0xff, 0xff}); err == nil {
		t.Fatal("ParseResourceListPayload accepted an impossible parent count")
	}

	payload := resourceListPayload(ResourceList{Parents: []ResourceParent{{Type: 4}}})
	binary.BigEndian.PutUint32(payload[21:25], ^uint32(0))
	if _, err := ParseResourceListPayload(payload); err == nil {
		t.Fatal("ParseResourceListPayload accepted an impossible child count")
	}
}

func TestCaptureReplayParsesResourceFramesAsStructuredPayloads(t *testing.T) {
	replay, err := loadCaptureReplay(repoPath(t,
		"captures", "ps3", "traffic", "20260527-002932",
		"decrypted-retail-preface-timed", "decrypted_bap.jsonl",
	))
	if err != nil {
		t.Fatal(err)
	}

	var first *capturedBAPFrame
	frameCount := 0
	childCount := 0
	for i := range replay.connections {
		for j := range replay.connections[i].serverFrames {
			frame := &replay.connections[i].serverFrames[j]
			if frame.id != 0x7b {
				continue
			}
			frameCount++
			if frame.resource == nil {
				t.Fatalf("0x7b frame %d has no parsed resource model", frameCount)
			}
			childCount += frame.resource.ChildCount()
			wire, err := frame.wirePayload()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(wire, frame.payload) {
				t.Fatalf("0x7b frame %d structured marshal changed payload", frameCount)
			}
			if first == nil {
				first = frame
			}
		}
	}

	if frameCount != 21 {
		t.Fatalf("0x7b frame count = %d, want 21", frameCount)
	}
	if childCount != 37 {
		t.Fatalf("0x7b child count = %d, want 37", childCount)
	}
	if first == nil || first.resource.ParentCount() != 1 {
		t.Fatalf("first 0x7b frame parent count unavailable")
	}
	parent := first.resource.Parents[0]
	if parent.Type != 4 || parent.Key != 0x4000000007bad13f || parent.Sequence != 0x12 || parent.Flags != 1 {
		t.Fatalf("first 0x7b parent = %+v", parent)
	}
	if len(parent.Children) != 1 {
		t.Fatalf("first 0x7b child count = %d, want 1", len(parent.Children))
	}
	child := parent.Children[0]
	if child.Token != 0xb5df2907 || child.Key != 0x4000000007bad13f || len(child.Body) != 17222 {
		t.Fatalf("first 0x7b child = token %#x key %#x body len %d", child.Token, child.Key, len(child.Body))
	}
}

func TestTitanLight8CaptureReplayAliasParsesResourceFrames(t *testing.T) {
	replay, err := loadCaptureReplay("titan-light8")
	if err != nil {
		t.Fatal(err)
	}
	loginFrame, ok := replay.newSession().clearResponse(0x19)
	if !ok {
		t.Fatal("missing clear 0x1a login response")
	}
	if _, cryptoOK, err := sessionCryptoFromLoginPayload(loginFrame.payload, retailBAPTokenKey, retailBAPTokenMACKey); err != nil || !cryptoOK {
		t.Fatalf("titan-light8 login response is not usable with local retail SignOn keys: cryptoOK=%v err=%v", cryptoOK, err)
	}

	frameCount := 0
	childCount := 0
	hasInventoryRichSelectPush := false
	for i := range replay.connections {
		for j := range replay.connections[i].serverFrames {
			frame := &replay.connections[i].serverFrames[j]
			if frame.id == 0x0b && len(frame.payload) == 4177 && len(frame.payload) >= 4 && binary.BigEndian.Uint16(frame.payload[2:4]) == 0x00ce {
				hasInventoryRichSelectPush = true
			}
			if frame.id != 0x7b {
				continue
			}
			frameCount++
			if frame.resource == nil {
				t.Fatalf("0x7b frame %d has no parsed resource model", frameCount)
			}
			childCount += frame.resource.ChildCount()
		}
	}

	if frameCount != 17 {
		t.Fatalf("0x7b frame count = %d, want 17", frameCount)
	}
	if childCount != 40 {
		t.Fatalf("0x7b child count = %d, want 40", childCount)
	}
	if !hasInventoryRichSelectPush {
		t.Fatal("missing May 29 0x00ce roster response")
	}
}

func repoPath(t *testing.T, elems ...string) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			parts := append([]string{dir}, elems...)
			return filepath.Join(parts...)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not find repo root from %s", dir)
		}
		dir = parent
	}
}
