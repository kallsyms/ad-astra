//go:build offlineaudit

package bap

// This opt-in diagnostic drives production handlers with captured client input.
// It writes observations, not golden assertions, and is never linked into a server.
import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type auditInputFrame struct {
	Kind       string  `json:"kind"`
	Connection *int    `json:"conn_index"`
	Direction  string  `json:"direction"`
	ID         uint16  `json:"id"`
	Context    uint32  `json:"context"`
	Order      int     `json:"frame_order"`
	Index      int     `json:"frame_index"`
	Timestamp  float64 `json:"frame_ts"`
	PayloadHex string  `json:"payload_hex"`
}

func auditSelectedOutput(payload []byte) map[string]any {
	row, err := ParseSelectedAccountResponse(payload)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	result := map[string]any{"selected_kind": row.RowKind, "variant": row.Variant, "service_token": hex.EncodeToString(row.ServiceToken[:])}
	var state any
	switch row.RowKind {
	case 4:
		state, err = ParseSelectedAccountJoinResult(row.Body)
	case 1:
		state, err = ParseGlobalActivityState(row.Body)
	case 2:
		state, err = ParseWorldGlobalsState(row.Body)
	case 5:
		// Admission may combine ownership and records in the same S05.
		if stream, parseErr := parseSensorInitializationRecords(row.Body); parseErr == nil {
			boards := make(map[string]any)
			for _, record := range stream.Records {
				if record.Key.Variant != 15 {
					continue
				}
				board, reset, boardErr := parseActivityScoreboard(record.initialSensorRecord)
				decoded := map[string]any{"state": board, "reset": reset}
				if boardErr != nil {
					decoded["error"] = boardErr.Error()
				}
				boards[fmt.Sprintf("%08x:%d:%d", record.Key.Key, record.Key.Variant, record.Key.Index)] = decoded
			}
			if len(boards) > 0 {
				result["scoreboards"] = boards
			}
		}
		// Focused first-drop field inspection. The outer stream retains its
		// original record ordering/raw bytes in the Python report.
		if records, readErr := readInitialSensorRecords(row.Body); readErr == nil {
			fields := make(map[string]any)
			for key, record := range records {
				if key != (StorySensorKey{0x9243dffb, 2, 5}) && key != (StorySensorKey{0x9243dffb, 1, 14}) && key != (StorySensorKey{0x9243dffb, 37, 33}) {
					continue
				}
				schema := map[int]uint32{1: 0x8080071e, 2: 0x80800868, 37: 0x80802213}[key.Variant]
				if schema == 0 {
					continue
				}
				r := newBubbleReader(record.Data)
				decoded := map[string]any{"authority_reset": r.bit(), "authority_present": r.bit(), "schema": fmt.Sprintf("%08x", schema)}
				if key.Variant == 2 && decoded["authority_present"] == true {
					decoded["record_bits"] = record.Bits
					decoded["decoder"] = "tools/offline_actor_record.py retains the complete native authority and sensed record"
					fields[fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)] = decoded
					continue
				}
				valid := true
				if decoded["authority_present"] == true {
					spans, scanErr := scanSelectedSchemaState(r, schema, -1, 0, true)
					if scanErr != nil {
						decoded["error"] = scanErr.Error()
						valid = false
					} else {
						decoded["fields"] = senseSchemaFields(spans)
					}
				}
				decoded["authority_end_bit"] = r.Position
				decoded["record_bits"] = record.Bits
				if valid {
					decoded["sensed_reset"] = r.bit()
					decoded["remaining_bits"] = record.Bits - r.Position
				}
				fields[fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)] = decoded
			}
			if len(fields) > 0 {
				state = fields
			}
		}
	}
	if err != nil {
		result["decode_error"] = err.Error()
	} else if state != nil {
		result["state"] = state
	}
	return result
}

func TestOfflineGuardianDispatchAudit(t *testing.T) {
	runOfflineSelectedAccountDispatchAudit(t)
}

func TestOfflineSelectedAccountDispatchAudit(t *testing.T) {
	runOfflineSelectedAccountDispatchAudit(t)
}

func runOfflineSelectedAccountDispatchAudit(t *testing.T) {
	activityIndex := int16(161)
	if value := os.Getenv("D1_AUDIT_ACTIVITY_INDEX"); value != "" {
		index, err := strconv.ParseInt(value, 10, 16)
		if err != nil {
			t.Fatal(err)
		}
		activityIndex = int16(index)
	}
	selection, supported := auditSelectionForIndex(activityIndex)
	if !supported {
		t.Fatalf("unsupported audit activity %d", activityIndex)
	}
	path, output := os.Getenv("D1_AUDIT_CAPTURE"), os.Getenv("D1_AUDIT_OUTPUT")
	if path == "" || output == "" {
		t.Fatal("D1_AUDIT_CAPTURE and D1_AUDIT_OUTPUT are required")
	}
	connection := 1
	if value := os.Getenv("D1_AUDIT_CONNECTION"); value != "" {
		var err error
		connection, err = strconv.Atoi(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	limit := 20
	if value := os.Getenv("D1_AUDIT_LIMIT"); value != "" {
		var err error
		limit, err = strconv.Atoi(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var inputs []auditInputFrame
	var references []auditInputFrame
	var director *auditInputFrame
	var characterSelection *auditInputFrame
	var joined bool
	connectionIndex := -1
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	for scanner.Scan() {
		var row auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind == "bap_connection" {
			connectionIndex++
		}
		if row.Kind != "bap_frame" {
			continue
		}
		rowConnection := connectionIndex
		if row.Connection != nil {
			rowConnection = *row.Connection
		}
		if rowConnection == connection && row.Direction == "server_to_client" && row.ID == MsgSelectedAccountResp {
			references = append(references, row)
		}
		if row.Direction != "client_to_server" {
			continue
		}
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		if !joined && row.ID == MsgGeneratedRequest {
			if _, ok := ParseSelectCharacterRequest(payload); ok {
				copy := row
				characterSelection = &copy
			}
		}
		if !joined && row.ID == MsgDirectorActivityReq {
			req, err := ParseDirectorActivityRequest(payload)
			if err == nil && req.Subtype == DirectorActivitySubtypeDirectorSelection && directorSelectionMatches(req.SelectionRaw, selection) {
				copy := row
				director = &copy
			}
		}
		if rowConnection != connection || row.ID != MsgSelectedAccountReq {
			continue
		}
		req, err := ParseSelectedAccountRequest(payload)
		if err != nil {
			t.Fatal(err)
		}
		if !joined && req.Kind != SAJoinRequest {
			continue
		}
		joined = true
		inputs = append(inputs, row)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 || director == nil {
		t.Fatal("missing C03 or preceding matching Director selection")
	}
	first, _ := hex.DecodeString(inputs[0].PayloadHex)
	_, join, err := ParseSelectedAccountJoinRequest(first)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "offline-guardian-audit")
	main.resourceActivity = activityResourceState{}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Only persistent identity is taken from the independent client C03. No
	// server authority, sensors, clocks or expected output initialize the model.
	if _, err := main.server.Store.DB().ExecContext(ctx, "UPDATE accounts SET parent_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.AccountKey), account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.DB().ExecContext(ctx, "UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.CharacterKey), character.ID); err != nil {
		t.Fatal(err)
	}
	activity := &Session{id: "offline-activity", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
	main.server.Registry.register(activity)
	for _, session := range []*Session{main, activity} {
		if _, err := main.server.Store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: session.id, AccountID: account.ID, CharacterID: character.ID, Kind: session.role}); err != nil {
			t.Fatal(err)
		}
		// Exercise successful transport publication, including its world-card
		// baseline observer. Crypto is diagnostic-only; plaintext is the oracle.
		session.conn = &missionLevelWriteConn{}
		session.connIndex = -1
		session.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
		session.cryptoReady = true
	}
	out, err := os.Create(output)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	encoder := json.NewEncoder(out)
	var mu sync.Mutex
	write := func(value any) {
		mu.Lock()
		defer mu.Unlock()
		if err := encoder.Encode(value); err != nil {
			t.Error(err)
		}
	}
	for _, row := range references {
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		write(map[string]any{"kind": "reference_output", "frame_order": row.Order, "frame_index": row.Index, "timestamp": row.Timestamp, "context": row.Context, "payload_hex": row.PayloadHex, "decoded": auditSelectedOutput(payload)})
	}
	synctest.Test(t, func(t *testing.T) {
		// Cancellation must belong to the fake-time bubble: an external Done
		// channel prevents the outbound writers from becoming durably blocked.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		// World publication cancellation must also run inside its owner bubble.
		defer main.server.Registry.retirePeerPublication(main.authenticatedAccountID)
		start := time.Now()
		inputIndex := -1
		var inputMu sync.Mutex
		for _, session := range []*Session{main, activity} {
			session.outbound = make(chan outboundBatch, 256)
			go func(s *Session) {
				batchIndex := 0
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-s.outbound:
						writeErr := s.writeMessages(batch.messages)
						inputMu.Lock()
						cause := inputIndex
						inputMu.Unlock()
						messages := make([]map[string]any, 0, len(batch.messages))
						for _, m := range batch.messages {
							message := map[string]any{"id": m.msgID, "context": m.context, "frame_kind": m.frameKind, "payload_hex": hex.EncodeToString(m.payload)}
							if m.msgID == MsgSelectedAccountResp {
								message["decoded"] = auditSelectedOutput(m.payload)
							}
							messages = append(messages, message)
						}
						write(map[string]any{"kind": "output_batch", "stream": s.role, "batch": batchIndex, "input": cause, "elapsed_ns": time.Since(start).Nanoseconds(), "messages": messages})
						batchIndex++
						if batch.done != nil {
							batch.done <- writeErr
						}
						if writeErr != nil {
							t.Error(writeErr)
							return
						}
					}
				}
			}(session)
		}
		defer cancel()
		if characterSelection != nil {
			payload, _ := hex.DecodeString(characterSelection.PayloadHex)
			if err := main.handleGenerated(ctx, Plaintext{ID: characterSelection.ID, Context: characterSelection.Context, Payload: payload}); err != nil {
				t.Fatal("captured character selection", err)
			}
			synctest.Wait()
		}
		payload, _ := hex.DecodeString(director.PayloadHex)
		if err := main.handleDirector(ctx, Plaintext{ID: director.ID, Context: director.Context, Payload: payload}); err != nil {
			t.Fatal("director", err)
		}
		synctest.Wait()
		if err := activity.issueActivityServiceLease(nil); err != nil {
			t.Fatal(err)
		}
		token := activity.currentServiceToken()
		write(map[string]any{"kind": "setup", "capture": path, "connection": connection, "director_frame": director.Order, "captured_service_token": fmt.Sprintf("%016x", join.ServiceToken), "issued_service_token": hex.EncodeToString(token[:]), "fake_epoch": start, "capture_epoch": inputs[0].Timestamp, "account_key": fmt.Sprintf("%016x", join.Identity.AccountKey), "character_key": fmt.Sprintf("%016x", join.Identity.CharacterKey), "limits": "Created Titan starter profile; login/appearance/history and world transport not reconstructed. Only client C03 identities and captured Director selection imported."})
		previous := inputs[0].Timestamp
		var previousState []byte
		observeState := func(index int, phase string) {
			activity.mu.Lock()
			core := activity.selectedCore
			if core == nil {
				activity.mu.Unlock()
				return
			}
			states := make(map[string]any)
			for _, key := range []StorySensorKey{{0x9243dffb, 2, 5}, {0x9243dffb, 1, 14}, {0x9243dffb, 37, 33}} {
				if value, ok := core.MissionAuthority[key]; ok {
					states[fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index)] = value
				}
			}
			encoded, err := json.Marshal(states)
			activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded, previousState) {
				write(map[string]any{"kind": "projector_state", "input": index, "phase": phase, "states": json.RawMessage(encoded)})
				previousState = encoded
			}
		}
		for i, row := range inputs {
			if limit > 0 && i >= limit {
				break
			}
			if row.Timestamp < previous {
				t.Fatalf("input time reversal at %d", row.Order)
			}
			time.Sleep(time.Duration((row.Timestamp - previous) * float64(time.Second)))
			synctest.Wait()
			previous = row.Timestamp
			inputMu.Lock()
			inputIndex = i
			inputMu.Unlock()
			payload, _ := hex.DecodeString(row.PayloadHex)
			req, err := ParseSelectedAccountRequest(payload)
			if err != nil {
				t.Fatal(err)
			}
			req.ServiceToken = token
			if req.Kind == SAJoinRequest {
				body, err := ParseSelectedAccountJoin(req.Body)
				if err != nil {
					t.Fatal(err)
				}
				body.ServiceToken = binary.BigEndian.Uint64(token[:])
				req.Body, err = body.Marshal()
				if err != nil {
					t.Fatal(err)
				}
			}
			write(map[string]any{"kind": "input", "input": i, "frame_order": row.Order, "frame_index": row.Index, "timestamp": row.Timestamp, "selected_kind": req.Kind, "original_payload_hex": row.PayloadHex, "mapped_payload_hex": hex.EncodeToString(req.Marshal())})
			observeState(i, "before_dispatch")
			err = activity.handleSelectedAccount(ctx, Plaintext{ID: row.ID, Context: row.Context, Payload: req.Marshal()})
			synctest.Wait()
			observeState(i, "after_dispatch")
			if err != nil {
				write(map[string]any{"kind": "dispatch_error", "input": i, "error": err.Error()})
				t.Fatalf("input %d frame %d: %v", i, row.Order, err)
			}
		}
	})
}

// Emit an actual scene re-entry snapshot for independent native-layout
// inspection. This diagnostic has no captured server state or golden payload.
func TestOfflineActorCommandRefreshAudit(t *testing.T) {
	output := os.Getenv("D1_ACTOR_REFRESH_OUTPUT")
	if output == "" {
		t.Fatal("D1_ACTOR_REFRESH_OUTPUT is required")
	}
	core := guardianUnloadedCoreForTest(t)
	body, err := core.buildDestinationSensorSnapshot(96, true, true)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(map[string]any{"body_hex": hex.EncodeToString(body)})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, append(encoded, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
