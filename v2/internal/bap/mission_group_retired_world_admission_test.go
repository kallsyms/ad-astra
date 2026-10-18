package bap

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

type retiredWorldRoomSnapshot struct {
	membership  []byte
	host        *Session
	streams     map[*Session]int
	cores       map[*Session]*selectedAccountCore
	allocated   [entityMaskBytes]byte
	reservation [20]uint32
}

func snapshotRetiredWorldRooms(g *missionGroup) map[string]retiredWorldRoomSnapshot {
	g.mu.Lock()
	defer g.mu.Unlock()
	result := make(map[string]retiredWorldRoomSnapshot)
	for key, room := range g.rooms {
		result[key] = retiredWorldRoomSnapshot{room.state.marshal(), room.host, maps.Clone(room.streams), maps.Clone(room.cores), room.allocated, room.reservationRevision}
	}
	return result
}

func settleRetiredWorldPublications(t *testing.T, sources ...*Session) {
	t.Helper()
	for _, s := range sources {
		for attempt := 0; attempt < 16; attempt++ {
			s.mu.Lock()
			core := s.selectedCore
			if core == nil {
				s.mu.Unlock()
				break
			}
			p := &core.Publication
			if p.timer != nil {
				p.timer.Stop()
				p.timer = nil
			}
			pending := p.initial || p.prepared != nil || p.pending.membership != nil || len(p.pending.globals) != 0 || p.loadPending()
			s.mu.Unlock()
			if !pending {
				break
			}
			if err := s.flushSelectedAccountPublication(s.lifetime, core); err != nil {
				t.Fatal("earlier ordinary publication did not settle", err)
			}
			if attempt == 15 {
				t.Fatal("earlier ordinary publication remained pending")
			}
		}
	}
}

func freshRetiredWorldService(t *testing.T, main *Session, join SelectedAccountJoin) (*Session, SelectedAccountRequest) {
	t.Helper()
	s := &Session{id: t.Name() + "-fresh-world", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, outbound: make(chan outboundBatch, 8)}
	startTriggerAdmissionWriter(t, s)
	main.server.Registry.register(s)
	t.Cleanup(func() { retireSnapshotTransport(s) })
	// Keep the independently captured variant3 envelope, rebasing only its
	// decoded Activity-node index to this authenticated test selection.
	service := capturedServiceSelectForTest(t, 3, -1)
	main.mu.Lock()
	index := main.resourceActivity.Activity.ActivityIndex
	main.mu.Unlock()
	const descriptorIndexBit = 4 + 32 + 2 + 3
	bitstream.WriteUintAt(service[0x205:], descriptorIndexBit, 16, uint64(uint16(index)^0x8000))
	if err := s.handleEncrypted(s.lifetime, Plaintext{ID: MsgServiceSelectRequest, Context: 1, Payload: service}); err != nil {
		t.Fatal(err)
	}
	if !s.resourceServiceOwned || s.resourceJoinRole != SelectedAccountCurrentWorldStream {
		t.Fatal("fresh service selection did not issue an auxiliary lease")
	}
	join.ServiceToken = binary.BigEndian.Uint64(s.serviceToken[:])
	join.CorrelationID++
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return s, NewSelectedAccountRequest(s.serviceToken, SAJoinRequest, body, 0)
}

func retiredWorldWrittenRows(t *testing.T, tracer *FrameTracer, path string, token [8]byte) []SelectedAccountResponse {
	t.Helper()
	tracer.mu.Lock()
	defer tracer.mu.Unlock()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 1<<20)
	var rows []SelectedAccountResponse
	for scanner.Scan() {
		var frame traceFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Direction != "server_to_client" || frame.ID != int(MsgSelectedAccountResp) {
			continue
		}
		payload, err := hex.DecodeString(frame.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		row, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.ServiceToken == token {
			rows = append(rows, row)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestMissionGroupFreshWorldAdmissionIgnoresRetiredManagers(t *testing.T) {
	for _, topology := range []string{"live-siblings", "one-departed", "closed-host", "both-departed-reset"} {
		t.Run(topology, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "admission.jsonl")
			tracer, err := NewFrameTracer(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = tracer.Close() })
			trial, contextSource := departedSnapshotTrial(t, topology == "both-departed-reset", tracer)
			join := contextSource.selectedCore.Join
			settleRetiredWorldPublications(t, trial.primary, contextSource, trial.world)
			if topology == "both-departed-reset" {
				reset := checkpointAvailabilityTrial{trial, map[int]*Session{1: trial.primary, 2: contextSource, 3: trial.world}, departedSnapshotPackets(t), path, tracer}
				reset.replay(t, 0, 1435)
				reset.status(t, 3)
			} else if topology == "one-departed" {
				for _, packet := range departedSnapshotPackets(t) {
					if packet.Frame == 1398 {
						request := packet.request(t, map[int]*Session{2: contextSource})
						if err := contextSource.handleSelectedAccount(contextSource.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
							t.Fatal(err)
						}
					}
				}
				retireSnapshotTransport(contextSource)
			} else if topology == "closed-host" {
				// Serving sets closed before retirement takes group locks.
				contextSource.closed.Store(true)
				t.Cleanup(func() { retireSnapshotTransport(contextSource) })
			}
			g := trial.activity.group
			before := snapshotRetiredWorldRooms(g)
			s, request := freshRetiredWorldService(t, trial.main, join)
			if err := s.handleSelectedAccount(s.lifetime, Plaintext{Payload: request.Marshal()}); err != nil {
				t.Fatal("fresh issued world service rejected", err)
			}
			if s.selectedCore == nil || s.selectedCore.Role != SelectedAccountCurrentWorldStream || s.activity != nil || trial.activity.sockets[0] != trial.primary {
				t.Fatal("fresh world admission changed the private primary")
			}
			if _, reused := before[s.selectedCore.MissionRoomKey]; reused {
				t.Fatal("fresh manager borrowed an old live or departed sibling room")
			}
			deadline := time.Now().Add(5 * time.Second)
			for {
				s.mu.Lock()
				complete := s.selectedCore.Published && s.selectedCore.Publication.prepared == nil && !s.selectedCore.Publication.initial
				s.mu.Unlock()
				if complete {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("fresh manager did not publish its ordinary baseline without C25")
				}
				time.Sleep(5 * time.Millisecond)
			}
			var kinds []SelectedAccountKind
			for _, row := range retiredWorldWrittenRows(t, tracer, path, s.serviceToken) {
				kinds = append(kinds, row.RowKind)
			}
			if !reflect.DeepEqual(kinds, []SelectedAccountKind{4, 5, 0, 0x0b, 1, 2, 5}) {
				t.Fatal("fresh manager omitted ordinary whole admission/initialization frames", kinds)
			}
			after := snapshotRetiredWorldRooms(g)
			delete(after, s.selectedCore.MissionRoomKey)
			if !reflect.DeepEqual(before, after) {
				t.Fatal("fresh admission changed old room authority, allocations or reservations")
			}
		})
	}
}

func TestMissionGroupFreshWorldAdmissionStillRejectsAmbiguousLiveReservations(t *testing.T) {
	leader, follower, _, _, hostJoin, guestJoin, reservation := bareWorldLeaseTrial(t)
	source := admitMissionGroupNativePrimary(t, leader, "live-source", hostJoin)
	target := admitMissionGroupNativePrimary(t, leader, "live-target", hostJoin)
	reserveBareWorldGuest(t, source, guestJoin, reservation)
	reserveBareWorldGuest(t, target, guestJoin, reservation)
	g := leader.missionInstance().group
	before := snapshotRetiredWorldRooms(g)
	s, request := freshRetiredWorldService(t, follower, guestJoin)
	err := s.handleSelectedAccount(s.lifetime, Plaintext{Payload: request.Marshal()})
	if err == nil || !strings.Contains(err.Error(), "matches multiple reserved managers") || s.selectedCore != nil ||
		!reflect.DeepEqual(before, snapshotRetiredWorldRooms(g)) {
		t.Fatal("ambiguous live reservation changed admitted authority or reservation state", err)
	}
}
