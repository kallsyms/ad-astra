//go:build offlineaudit

package bap

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"testing"
)

// auditSensorStream retains the optional map fields before decoding the records.
// readInitialSensorRecords deliberately accepts only map-free scene updates.
func auditSensorStream(body []byte) map[string]any {
	r := newBubbleReader(body)
	out := map[string]any{"epoch": r.u(8)}
	if r.bit() {
		enabled := make([]bool, 65)
		for i := range enabled {
			enabled[i] = r.bit()
		}
		out["enabled"] = enabled
		if r.bit() {
			if r.bit() {
				out["count"] = int32(uint32(r.u(32)) ^ 0x80000000)
			}
			owners := make([]map[string]any, 65)
			for i := range owners {
				owner := map[string]any{}
				if r.bit() {
					owner["owner"] = r.u(64)
				}
				if r.bit() {
					owner["generation"] = r.u(16)
				}
				owner["ready"] = r.bit()
				owners[i] = owner
			}
			out["owners"] = owners
		}
	}
	out["sequence"] = r.u(32)
	out["stream_start"] = r.bit()
	records := []map[string]any{}
	for r.bit() && r.err == nil {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := int(r.u(32))
		if n < 1 || n > len(body)*8-r.Position {
			out["error"] = "invalid record extent"
			return out
		}
		record := initialSensorRecord{readOpaqueBits(r, n), n}
		value := map[string]any{"key": key, "bits": n, "data": record.Data}
		if key.Variant == 15 {
			board, reset, err := parseActivityScoreboard(record)
			value["scoreboard"], value["reset"] = board, reset
			if err != nil {
				value["error"] = err.Error()
			}
		}
		records = append(records, value)
	}
	out["records"] = records
	if r.err != nil || !r.padding() {
		out["error"] = "invalid stream extent or padding"
	}
	return out
}

// This bounded diagnostic compares admission directly, while the companion
// dispatch audit exercises the entire captured input sequence and owned lease.
func TestOfflineAdmissionCaptureAudit(t *testing.T) {
	output := os.Getenv("D1_ADMISSION_AUDIT_OUTPUT")
	if output == "" {
		t.Fatal("D1_ADMISSION_AUDIT_OUTPUT is required")
	}
	var evidence []map[string]any
	for _, test := range []struct {
		name, source string
		selection    DirectorSelection
	}{
		{"may28", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", guardianActivity},
		{"opening-a", "captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl", guardianActivity},
		{"opening-b", "captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl", guardianActivity},
		{"july30", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", guardianActivity},
		{"tower-june16", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", towerActivity},
	} {
		path, err := resolveRepoRelativePath(test.source)
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 4<<20)
		entry := map[string]any{"name": test.name, "source": test.source}
		streams := []map[string]any{}
		joined := false
		connection := -1
		for scanner.Scan() {
			var source auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &source); err != nil {
				t.Fatal(err)
			}
			if source.Kind == "bap_connection" {
				connection++
			}
			rowConnection := connection
			if source.Connection != nil {
				rowConnection = *source.Connection
			}
			if source.Kind != "bap_frame" || rowConnection != 1 {
				continue
			}
			frame, err := parseFixtureFrame(scanner.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == int(MsgSelectedAccountReq) && !joined {
				req, err := ParseSelectedAccountRequest(frame.Payload)
				if err != nil {
					t.Fatal(err)
				}
				if req.Kind != SAJoinRequest {
					continue
				}
				s := &Session{role: "activity"}
				rows, err := s.admitSelectedAccountCore(context.Background(), req, test.selection)
				if err != nil {
					t.Fatal(err)
				}
				entry["generated_initial"] = auditSensorStream(rows[1].Body)
				published, err := s.publishSelectedAccountCore(req)
				if err != nil {
					t.Fatal(err)
				}
				entry["generated_acquisition"] = auditSensorStream(published[2].Body)
				entry["join"] = s.selectedCore.Join
				joined = true
			}
			if frame.ID != int(MsgSelectedAccountResp) || !joined {
				continue
			}
			response, err := ParseSelectedAccountResponse(frame.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if response.RowKind != SASensorAuthUpdate {
				continue
			}
			streams = append(streams, map[string]any{"frame": source.Order, "stream": auditSensorStream(response.Body)})
			if len(streams) == 3 {
				break
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
		if !joined || len(streams) != 3 {
			t.Fatalf("%s: incomplete admission neighborhood (joined=%t, streams=%d)", test.name, joined, len(streams))
		}
		entry["reference_streams"] = streams
		evidence = append(evidence, entry)
	}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, append(data, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
