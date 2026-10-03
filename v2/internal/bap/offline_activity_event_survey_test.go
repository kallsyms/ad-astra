//go:build offlineaudit

package bap

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// Observational precursor inventory, not a causal trigger assertion.
func TestOfflineActivityPlayerEventPrecursors(t *testing.T) {
	for _, source := range []string{
		guardianSource, cityArrivalSource,
		"captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
		"captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl",
		"captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl",
		"captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl",
	} {
		path, err := resolveRepoRelativePath(source)
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		type precursor struct {
			authority      worldAuthority
			authorityFrame int
			requests       []string
			membership     towerMembership
		}
		prior := map[int]*precursor{}
		connection, events := -1, 0
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountReq && frame.ID != MsgSelectedAccountResp {
				continue
			}
			conn := connection
			if frame.Connection != nil {
				conn = *frame.Connection
			}
			if prior[conn] == nil {
				prior[conn] = &precursor{}
			}
			state := prior[conn]
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == MsgSelectedAccountReq {
				request, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				state.requests = append(state.requests, fmt.Sprintf("%d:C%02x", frame.Order, request.Kind))
				if len(state.requests) > 8 {
					state.requests = state.requests[1:]
				}
				if request.Kind == SAClientAuthoritativeDataUpdate {
					authority, ok := decodeWorldAuthority(request.Body)
					if !ok {
						t.Fatal("authority", frame.Order)
					}
					state.authority, state.authorityFrame = authority, frame.Order
				}
				continue
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind == SAReplicateMembership {
				delta, ok := decodeTowerMembership(row.Body)
				if !ok {
					t.Fatal("membership", frame.Order)
				}
				mergeTowerMembership(&state.membership, delta)
			}
			if row.RowKind != SAIncident {
				continue
			}
			incident, err := DecodeStoryIncident(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			if len(incident.Events) != 1 || incident.Events[0] != incidentActivityPlayer {
				continue
			}
			event, err := DecodeActivityPlayerIncident(incident.Payload)
			if err != nil {
				t.Fatal(err)
			}
			var playerState any
			if state.authority.State != nil {
				playerState = *state.authority.State
			}
			t.Logf("source%s conn%d setup%d activity%08x player%016x identity%016x priorAuthority%d state%v identity%v members%d requests%v", source, conn, frame.Order, event.ActivityHash, event.Player.CharacterKey, event.Player.Unknown18, state.authorityFrame, playerState, state.authority.Identity, len(state.membership.Members), state.requests)
			events++
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		if events == 0 {
			t.Fatal("missing setup-event windows", source)
		}
	}
}
