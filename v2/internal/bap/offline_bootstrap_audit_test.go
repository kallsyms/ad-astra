//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// This opt-in report compares independent retail bytes with current builders.
// It does not assert that a reconstructed fresh profile equals a retail account.
// D1_BOOTSTRAP_AUDIT_CORPUS lists absolute JSONL paths, one per line.
func TestOfflineBootstrapCorpusAudit(t *testing.T) {
	list, err := os.ReadFile(os.Getenv("D1_BOOTSTRAP_AUDIT_CORPUS"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(os.Getenv("D1_BOOTSTRAP_AUDIT_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	for _, path := range strings.Fields(string(list)) {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.New()
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		pending := map[string]auditInputFrame{}
		connection := -1
		counts := map[string]int{}
		for scanner.Scan() {
			line := scanner.Bytes()
			hash.Write(line)
			hash.Write([]byte{'\n'})
			var row auditInputFrame
			if err := json.Unmarshal(line, &row); err != nil {
				t.Fatal(err)
			}
			if row.Kind == "bap_connection" {
				connection++
			}
			if row.Kind != "bap_frame" {
				continue
			}
			conn := connection
			if row.Connection != nil {
				conn = *row.Connection
			}
			payload, err := hex.DecodeString(row.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			key := fmt.Sprintf("%d:%d", conn, row.Context)
			if row.Direction == "client_to_server" {
				pending[key] = row
				continue
			}
			if row.Direction != "server_to_client" {
				continue
			}
			report := map[string]any{"source": path, "frame": row.Order, "connection": conn, "context": row.Context, "id": row.ID}
			var generated []byte
			switch row.ID {
			case MsgGeneratedResponse:
				if len(payload) < 4 {
					continue
				}
				token := binary.BigEndian.Uint16(payload[2:])
				report["token"] = fmt.Sprintf("%04x", token)
				switch token {
				case GeneratedTokenSummary:
					if len(payload) < 21 {
						continue
					}
					clock := readMSBUintBits(payload, 102, 64)
					generated, err = (bapwire.GeneratedSummaryResponse{Status: StatusOK, State: generatedSummaryState(time.Unix(int64(clock), 0))}).Marshal()
					report["substitutions"] = map[string]any{"reference_clock_for_static_codec_comparison_only": clock}
				case GeneratedTokenProfileGate:
					if len(payload) < 41 {
						continue
					}
					clock := readMSBUintBits(payload, 262, 64)
					account := readMSBUintBits(payload, 68, 64)
					sequence := int32(uint32(readMSBUintBits(payload, 36, 32)) ^ 0x80000000)
					generated, err = (bapwire.GeneratedProfileResponse{Status: StatusOK, Sequence: sequence, AccountKey: account, Unknown10: 0x98895613, Unknown14: 0x9f5b1e4d, State: generatedSummaryState(time.Unix(int64(clock), 0))}).Marshal()
					report["substitutions"] = map[string]any{"reference_clock": clock, "reference_account": fmt.Sprintf("%016x", account), "reference_sequence": sequence, "purpose": "static codec comparison only; not reconstructed DB inputs"}
				case GeneratedTokenActivityParticipation, 0x0068:
					if len(payload) < 9 {
						continue
					}
					sequence := (readMSBUintBits(payload, 36, 32) - 0x80000000) << 4
					generated = NewGeneratedStatus(token, uint32(sequence)).Marshal()
					report["substitutions"] = map[string]any{"reference_sequence_shifted": sequence}
				default:
					continue
				}
				report["comparison"] = "generated static fields with explicit reference dynamic scalars"
			case MsgDirectorActivityResp:
				request, ok := pending[key]
				if !ok || request.ID != MsgDirectorActivityReq {
					counts["director_without_request"]++
					continue
				}
				body, _ := hex.DecodeString(request.PayloadHex)
				req, parseErr := ParseDirectorActivityRequest(body)
				if parseErr != nil {
					err = parseErr
					break
				}
				if req.Subtype != DirectorActivitySubtypeDirectorSelection {
					counts["director_other_subtype"]++
					continue
				}
				selection := DirectorSelection{}
				if len(req.SelectionRaw) > 0 {
					selection, err = ParseDirectorSelection(req.SelectionRaw)
				}
				if err == nil {
					generated = BuildDirectorSelectionStatus(req, selection)
				}
				report["request_frame"], report["selection"] = request.Order, selection
				report["comparison"] = "generated from captured client selection and token"
			case MsgRetailPrefaceResp:
				state, parseErr := ParseRetailPrefaceResponse(payload)
				err = parseErr
				if err == nil {
					generated = state.Marshal()
				}
				report["comparison"] = "independent reference decode/encode only; fresh padding intentionally differs"
			case MsgActivityState:
				state, parseErr := ParseActivityStateIPv4(payload)
				err = parseErr
				if err == nil {
					generated = state.Marshal()
				}
				report["comparison"] = "independent reference decode/encode only; no current endpoint reconstruction"
			case MsgResourceList:
				state, parseErr := ParseResourceListPayload(payload)
				err = parseErr
				if err == nil {
					generated, err = state.MarshalPayload()
					report["parents"] = auditResourceParents(state)
				}
				report["comparison"] = "outer codec and child schema coverage only; not generated retail state"
			default:
				continue
			}
			if err != nil {
				report["error"] = err.Error()
				counts["errors"]++
				err = nil
			} else {
				report["bytes_equal"] = bytes.Equal(payload, generated)
				report["reference_length"], report["generated_length"] = len(payload), len(generated)
				if !bytes.Equal(payload, generated) {
					report["first_different_bit"] = auditFirstDifferentBit(payload, generated)
					report["reference_hex"], report["generated_hex"] = hex.EncodeToString(payload), hex.EncodeToString(generated)
					counts["differences"]++
				}
			}
			counts[fmt.Sprintf("id_%04x", row.ID)]++
			if err := enc.Encode(report); err != nil {
				t.Fatal(err)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		if err := enc.Encode(map[string]any{"source": path, "sha256": hex.EncodeToString(hash.Sum(nil)), "counts": counts}); err != nil {
			t.Fatal(err)
		}
	}
}

func auditFirstDifferentBit(a, b []byte) int {
	for i := 0; i < len(a)*8 && i < len(b)*8; i++ {
		if (a[i/8]>>(7-i%8))&1 != (b[i/8]>>(7-i%8))&1 {
			return i
		}
	}
	return min(len(a), len(b)) * 8
}

func auditResourceParents(list ResourceList) []map[string]any {
	parents := make([]map[string]any, 0, len(list.Parents))
	schemas := map[uint32]uint32{BAP7BTokenAccountContainer: SchemaAccountInvestment, BAP7BTokenSelectedActivity: SchemaSelectedCharacter, BAP7BTokenRuntimeItem: 0x80801732, BAP7BTokenCharacterState: SchemaWorldCharacter, BAP7BTokenCompactActivity: 0x80801810, BAP7BTokenType0Link: 0x80801921, BAP7BTokenType2Link: 0x808018b7}
	for _, parent := range list.Parents {
		children := make([]map[string]any, 0, len(parent.Children))
		for _, child := range parent.Children {
			value := map[string]any{"token": fmt.Sprintf("%08x", child.Token), "key": fmt.Sprintf("%016x", child.Key), "length": len(child.Body), "tombstone": len(child.Body) == 0}
			if schema := schemas[child.Token]; schema != 0 && len(child.Body) != 0 {
				r := newBubbleReader(child.Body)
				fields, err := scanSelectedSchemaState(r, schema, -1, 0, true)
				value["schema"], value["consumed_bits"] = fmt.Sprintf("%08x", schema), r.Position
				if err != nil {
					value["error"] = err.Error()
				} else {
					present := []int{}
					for i, field := range fields {
						if field.Present {
							present = append(present, i)
						}
					}
					value["present_fields"] = present
					value["zero_padding"] = r.padding()
				}
			}
			children = append(children, value)
		}
		parents = append(parents, map[string]any{"type": parent.Type, "key": fmt.Sprintf("%016x", parent.Key), "sequence": parent.Sequence, "flags": parent.Flags, "children": children})
	}
	return parents
}

// An isolated current account executes the actual handler for each captured
// selection. This deliberately does not synthesize historical inventory/history.
func TestOfflineDirectorHandlerAudit(t *testing.T) {
	file, err := os.Open(os.Getenv("D1_AUDIT_CAPTURE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out, err := os.Create(os.Getenv("D1_AUDIT_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	encoder := json.NewEncoder(out)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	for scanner.Scan() {
		var row auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind != "bap_frame" || row.Direction != "client_to_server" || row.ID != MsgDirectorActivityReq {
			continue
		}
		body, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		req, err := ParseDirectorActivityRequest(body)
		if err != nil || req.Subtype != DirectorActivitySubtypeDirectorSelection {
			continue
		}
		s := newPeerPublicationSession(t, NewRegistry(), nil, fmt.Sprintf("director-audit-%d", row.Order))
		s.resourceActivity = activityResourceState{}
		messages, callErr := auditMainHandler(s, row)
		err = callErr
		result := map[string]any{"request_frame": row.Order, "request_frame_index": row.Index, "request_context": row.Context, "messages": messages, "input_model": "isolated fresh Titan; captured client request only"}
		if err != nil {
			result["error"] = err.Error()
		}
		if err := encoder.Encode(result); err != nil {
			t.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func auditMainHandler(s *Session, row auditInputFrame) ([]map[string]any, error) {
	s.conn, s.crypto, s.cryptoReady = &missionLevelWriteConn{}, newSessionCryptoFromPlaintext(sessionPlaintext()), true
	s.connIndex = -1
	s.outbound = make(chan outboundBatch, 256)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan []map[string]any, 1)
	var writeFailure error
	go func() {
		messages := []map[string]any{}
		for {
			select {
			case <-ctx.Done():
				done <- messages
				return
			case batch := <-s.outbound:
				writeErr := s.writeMessages(batch.messages)
				if writeErr != nil && writeFailure == nil {
					writeFailure = writeErr
				}
				for _, m := range batch.messages {
					if m.msgID == 0xffff {
						continue
					}
					messages = append(messages, auditMainMessage(m.msgID, m.context, m.payload))
				}
				if batch.done != nil {
					batch.done <- writeErr
				}
			}
		}
	}()
	body, err := hex.DecodeString(row.PayloadHex)
	if err == nil {
		plain := Plaintext{ID: row.ID, Context: row.Context, Payload: body}
		switch row.ID {
		case MsgRetailPrefaceReq:
			err = s.handleClear(ctx, plain)
		default:
			err = s.handleEncrypted(ctx, plain)
		}
	}
	// Queue fence executes successful-write observers before reading state.
	fenceErr := s.enqueueBatchAndWait(ctx, []outboundMessage{{frameKind: FrameKindClear, msgID: 0xffff}})
	if err == nil {
		err = fenceErr
	}
	cancel()
	messages := <-done
	if err == nil {
		err = writeFailure
	}
	return messages, err
}

func auditMainMessage(id uint16, context uint32, payload []byte) map[string]any {
	value := map[string]any{"id": id, "context": context, "length": len(payload)}
	hash := sha256.Sum256(payload)
	value["sha256"] = hex.EncodeToString(hash[:])
	if id == MsgResourceList {
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			value["error"] = err.Error()
		} else {
			value["parents"] = auditResourceParents(list)
		}
	} else {
		value["payload_hex"] = hex.EncodeToString(payload)
	}
	return value
}

// Real main handlers through the first selection, with current owned state.
// Only identity keys from client C03/select are restored. A historical account's
// appearance, inventory, progress and epoch are intentionally not fabricated.
func TestOfflineBootstrapHandlerAudit(t *testing.T) {
	file, err := os.Open(os.Getenv("D1_AUDIT_CAPTURE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	var rows []auditInputFrame
	var accountKey, characterKey uint64
	connection := -1
	for scanner.Scan() {
		var row auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind == "bap_connection" {
			connection++
		}
		if row.Kind != "bap_frame" {
			continue
		}
		conn := connection
		if row.Connection != nil {
			conn = *row.Connection
		}
		payload, err := hex.DecodeString(row.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		if accountKey == 0 && row.ID == MsgSelectedAccountReq && row.Direction == "client_to_server" {
			if _, join, err := ParseSelectedAccountJoinRequest(payload); err == nil {
				accountKey, characterKey = join.Identity.AccountKey, join.Identity.CharacterKey
			}
		}
		if conn == 0 {
			rows = append(rows, row)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if accountKey == 0 || characterKey == 0 {
		t.Fatal("no independent client C03 identity")
	}
	s := newPeerPublicationSession(t, NewRegistry(), nil, "bootstrap-audit")
	s.resourceActivity = activityResourceState{}
	ctx := context.Background()
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.server.Store.DB().ExecContext(ctx, "UPDATE accounts SET parent_key_hex=? WHERE id=?", fmt.Sprintf("%016x", accountKey), account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.server.Store.DB().ExecContext(ctx, "UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", characterKey), character.ID); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(os.Getenv("D1_AUDIT_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	for i, row := range rows {
		if row.Direction != "client_to_server" {
			continue
		}
		payload, _ := hex.DecodeString(row.PayloadHex)
		include := row.ID == MsgRetailPrefaceReq || row.ID == 0x0c || row.ID == MsgDirectorActivityReq
		if row.ID == MsgGeneratedRequest {
			token, _ := GeneratedRequestToken(payload)
			switch token {
			case GeneratedTokenProfileGate, GeneratedTokenCharacterRoster, GeneratedTokenSummary, GeneratedTokenSelectCharacter, GeneratedTokenActivityParticipation, 0x0068:
				include = true
			}
		}
		if !include {
			continue
		}
		reference := []map[string]any{}
		for _, next := range rows[i+1:] {
			if next.Direction == "client_to_server" {
				break
			}
			body, _ := hex.DecodeString(next.PayloadHex)
			value := auditMainMessage(next.ID, next.Context, body)
			value["frame"] = next.Order
			reference = append(reference, value)
		}
		messages, err := auditMainHandler(s, row)
		result := map[string]any{"request_frame": row.Order, "request_frame_index": row.Index, "request_id": row.ID, "request_context": row.Context, "request_hex": row.PayloadHex, "generated": messages, "reference_until_next_client_input": reference, "account_key_from_client_C03": fmt.Sprintf("%016x", accountKey), "character_key_from_client_C03": fmt.Sprintf("%016x", characterKey)}
		if err != nil {
			result["error"] = err.Error()
		}
		if err := enc.Encode(result); err != nil {
			t.Fatal(err)
		}
		if err != nil || row.ID == MsgDirectorActivityReq {
			break
		}
	}
}
