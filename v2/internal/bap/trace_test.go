package bap

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFrameTracerWritesBAPCompatibleJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decrypted_bap.jsonl")
	tracer, err := NewFrameTracer(path)
	if err != nil {
		t.Fatal(err)
	}
	conn := tracer.RecordConnection("client", "server")
	tracer.RecordFrame(conn, "client_to_server", FrameKindClear, MsgRetailPrefaceReq, 0, []byte{1})
	tracer.RecordEvent("debug_event", "raw_bap", "main-1", conn, map[string]any{"id": "0x007b"})
	if err := tracer.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var kinds []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var row struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		kinds = append(kinds, row.Kind)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"bap_connection", "bap_frame", "debug_event"}
	if len(kinds) != len(want) {
		t.Fatalf("trace row count = %d, want %d", len(kinds), len(want))
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("trace row %d kind = %q, want %q", i, kinds[i], want[i])
		}
	}

	perConnPath := filepath.Join(filepath.Dir(path), "connection-000.bap.jsonl")
	if _, err := os.Stat(perConnPath); err != nil {
		t.Fatalf("missing per-connection trace %s: %v", perConnPath, err)
	}
}

func TestSelectedAccountResolutionTraceEvent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decrypted_bap.jsonl")
	tracer, err := NewFrameTracer(path)
	if err != nil {
		t.Fatal(err)
	}
	conn := tracer.RecordConnection("client", "server")

	var token [8]byte
	copy(token[:], []byte{0x31, 0x98, 0x62, 0x86, 0xc0, 0xa0, 0x00, 0xe1})
	req := NewSelectedAccountRequest(token, SAKind06, []byte{0x00, 0x00, 0x00, 0x01}, [4]byte{0x00, 0x00, 0x00, 0x0c})
	resp := NewSelectedAccountResponse(token, SAIncident, []byte{0x01, 0x02, 0x03})
	resp.Context = 0x1234
	session := &Session{
		id:        "activity-1",
		role:      "activity",
		server:    &Server{Tracer: tracer},
		connIndex: conn,
	}
	session.traceSelectedAccountResolution(req, 7, 0x9876, "fixture_burst", []string{"fixture-a"}, []SelectedAccountResponse{resp})
	if err := tracer.Close(); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var event struct {
		Kind      string         `json:"kind"`
		Event     string         `json:"event"`
		SessionID string         `json:"session_id"`
		Attrs     map[string]any `json:"attrs"`
	}
	for scanner.Scan() {
		var row struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Kind == "state_event" {
			if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if event.Kind != "state_event" || event.Event != "selected_account_resolution" || event.SessionID != "activity-1" {
		t.Fatalf("unexpected trace event: kind=%q event=%q session=%q", event.Kind, event.Event, event.SessionID)
	}
	if event.Attrs["decision"] != "fixture_burst" {
		t.Fatalf("decision attr = %v, want fixture_burst", event.Attrs["decision"])
	}
	if event.Attrs["request_kind"] != "0x06" {
		t.Fatalf("request_kind attr = %v, want 0x06", event.Attrs["request_kind"])
	}
	if event.Attrs["trailer"] != "0000000c" {
		t.Fatalf("trailer attr = %v, want 0000000c", event.Attrs["trailer"])
	}
	if event.Attrs["ordinal"] != float64(7) {
		t.Fatalf("ordinal attr = %v, want 7", event.Attrs["ordinal"])
	}
	if event.Attrs["body_len"] != float64(4) {
		t.Fatalf("body_len attr = %v, want 4", event.Attrs["body_len"])
	}
	fixtures, ok := event.Attrs["fixtures"].([]any)
	if !ok || len(fixtures) != 1 || fixtures[0] != "fixture-a" {
		t.Fatalf("fixtures attr = %#v, want fixture-a", event.Attrs["fixtures"])
	}
	responseKinds, ok := event.Attrs["response_kinds"].([]any)
	if !ok || len(responseKinds) != 1 || responseKinds[0] != "0x12" {
		t.Fatalf("response_kinds attr = %#v, want 0x12", event.Attrs["response_kinds"])
	}
	responseLens, ok := event.Attrs["response_body_lens"].([]any)
	if !ok || len(responseLens) != 1 || responseLens[0] != float64(3) {
		t.Fatalf("response_body_lens attr = %#v, want 3", event.Attrs["response_body_lens"])
	}
	responseContexts, ok := event.Attrs["response_contexts"].([]any)
	if !ok || len(responseContexts) != 1 || responseContexts[0] != float64(0x1234) {
		t.Fatalf("response_contexts attr = %#v, want 0x1234", event.Attrs["response_contexts"])
	}
}
