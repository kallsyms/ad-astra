package bap

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

func TestGuardianGlobalSliceMatchesHardwareCinematicLoad(t *testing.T) {
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var before, after []byte
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.ID != int(MsgSelectedAccountResp) || row.FrameOrder != 3340 && row.FrameOrder != 3355 {
			continue
		}
		r, err := ParseSelectedAccountResponse(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if r.RowKind != SAGlobalActivityState {
			continue
		}
		if row.FrameOrder == 3340 {
			before = r.Body
		} else {
			after = r.Body
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if len(before) != 383 || len(after) != 383 {
		t.Fatal("missing native globals")
	}
	original := append([]byte(nil), before...)
	got := guardianGlobalBubble(before, bubbleReference{Index: 105, Hash: EmptyDefinitionHash})
	if !bytes.Equal(got, after) || !bytes.Equal(before, original) {
		t.Fatal("global scene differs from hardware or mutated template")
	}
}

func TestGuardianLateSceneKeepsOnlyLiveEncounter(t *testing.T) {
	rows, err := loadGuardianRows()
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int32{96, 104} {
		key, _, resource, _ := guardianBubbleScene(index)
		body, err := guardianBubbleSnapshot(rows[key].Body, resource)
		if err != nil {
			t.Fatalf("bubble %d: %v", index, err)
		}
		seen := false
		_, _, err = filterSensorRecords(body, func(k StorySensorKey) bool {
			if k.Key == resource {
				seen = true
			}
			if k.Key == 0xfc0e45a3 || k.Key == 0x4786c0e0 && (k.Variant == 12 || k.Variant == 15 || k.Variant == 17) {
				t.Errorf("captured player/previous encounter state: %+v", k)
			}
			return true
		})
		if err != nil {
			t.Fatal(err)
		}
		if !seen {
			t.Fatalf("bubble %d has no encounter", index)
		}
	}
}

// The Divide release spans three client messages. Returning only C20's mask
// strands entities listed in the subsequent C19 chunks during the handoff.
func TestGuardianDivideReleaseIncludesAllClientChunks(t *testing.T) {
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &Session{restorationSent: map[string]bool{"guardian-late-bubbles": true}}
	s.towerBubble.current = &bubbleReference{Index: 24}
	// Hold the batching window open so this fixture test has no wall-clock race.
	s.towerBubble.pending = &bubbleRelease{timer: time.NewTimer(time.Hour)}
	defer s.towerBubble.pending.timer.Stop()
	var pending *bubbleRelease
	var expected []byte
	count := 0
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		switch row.FrameOrder {
		case 2204, 2206, 2208:
			if row.ID != int(MsgSelectedAccountReq) {
				continue
			}
			req, err := ParseSelectedAccountRequest(row.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if req.Kind != 0x20 && req.Kind != 0x19 {
				continue
			}
			handled, err := s.handleGuardianBubble(ctx, req, row.Payload[21:])
			if err != nil || !handled {
				t.Fatalf("chunk %d: %v %v", row.FrameOrder, handled, err)
			}
			pending = s.towerBubble.pending
			if pending == nil {
				t.Fatal("release was not staged")
			}
			pending.timer.Stop()
			count++
		case 2212:
			if row.Context != 380 {
				continue
			}
			resp, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				t.Fatal(err)
			}
			expected = resp.Body[1 : 1+entityMaskBytes]
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 3 || pending == nil || !bytes.Equal(pending.masks[:], expected) {
		t.Fatalf("release differs from hardware: chunks=%d expected bytes=%d", count, len(expected))
	}
}

// Ship departure retires source groups12 and13 independently, with a shared
// response epoch. OR-ing the groups together loses that distinction.
func TestGuardianShipReleasePreservesSourceGroups(t *testing.T) {
	path, err := resolveRepoRelativePath(guardianSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var pending bubbleRelease
	var expected [][]byte
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 4<<20)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		switch row.FrameOrder {
		case 3300, 3302, 3304:
			if row.ID == int(MsgSelectedAccountReq) {
				req, err := ParseSelectedAccountRequest(row.Payload)
				if err != nil {
					t.Fatal(err)
				}
				if req.Kind == 0x20 || req.Kind == 0x19 {
					pending.addGuardianMask(row.Payload[21:])
				}
			}
		case 3307, 3309:
			if row.ID != int(MsgSelectedAccountResp) {
				continue
			}
			resp, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if resp.RowKind == 0x17 {
				expected = append(expected, resp.Body)
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	actual := pending.guardianReleaseBodies(9)
	if len(actual) != 2 || len(expected) != 2 {
		t.Fatalf("release groups: actual=%d expected=%d", len(actual), len(expected))
	}
	for i := range expected {
		if !bytes.Equal(actual[i], expected[i]) {
			t.Fatalf("release group%d differs from hardware", i)
		}
	}
}
