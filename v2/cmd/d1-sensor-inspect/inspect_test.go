package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

const nativeDestroyedArray = "0030ac728a21600c300000002800000000000000100000000000000010"

func allFilters() filters {
	return filters{Connection: -1, Variant: -1, Index: -32769, NativeField: -1}
}
func requestHex(body []byte) string {
	p := make([]byte, 21+len(body))
	binary.BigEndian.PutUint32(p[9:13], 6)
	binary.BigEndian.PutUint32(p[13:17], uint32(len(body)))
	copy(p[21:], body)
	return hex.EncodeToString(p)
}
func row(conn, order int, stamp float64, payload string) string {
	m := map[string]any{"kind": "bap_frame", "id": 8, "frame_order": order, "frame_ts": stamp, "payload_hex": payload}
	if conn >= 0 {
		m["conn_index"] = conn
	}
	b, _ := json.Marshal(m)
	return string(b) + "\n"
}
func scalarBits(b []byte, start, width int, value uint64) {
	for n := 0; n < width; n++ {
		bit := start + n
		mask := byte(1 << uint(7-bit%8))
		b[bit/8] &= ^mask
		if value&(1<<uint(width-1-n)) != 0 {
			b[bit/8] |= mask
		}
	}
}
func nativeArray(t *testing.T) []byte {
	t.Helper()
	b, e := hex.DecodeString(nativeDestroyedArray)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func initialFixture(t *testing.T) []byte {
	t.Helper()
	b, e := os.ReadFile("../../../progress_logs/mission-player-state-20260917-evidence/warmind-array-sensed-values.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Cases []struct {
			Frame int    `json:"frame"`
			Body  string `json:"body_hex"`
		} `json:"cases"`
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	for _, c := range f.Cases {
		if c.Frame == 58431 {
			out, e := hex.DecodeString(c.Body)
			if e != nil {
				t.Fatal(e)
			}
			return out
		}
	}
	t.Fatal("missing native58431")
	return nil
}

func TestNativeBatchFiltersAndConnectionHeaders(t *testing.T) {
	b := initialFixture(t)
	k := uint32(0x85639451)
	f := allFilters()
	f.Key = &k
	f.Variant = 1
	f.Index = 16
	f.History = true
	f.NativeField = 7
	input := "{\"kind\":\"bap_connection\"}\n" + row(-1, 58431, 1781654385.869121, requestHex(b)) + "{\"kind\":\"bap_connection\"}\n" + row(-1, 58432, 1781654386, requestHex(b))
	r, e := inspect(strings.NewReader(input), f)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Failures) != 0 || r.DecodedBatches != 2 || len(r.Latest) != 2 || len(r.Changes) != 2 {
		t.Fatalf("report %+v", r)
	}
	for n, x := range r.Latest {
		if x.Connection != n || x.Key != "85639451" || x.Record.Sensor.Index != 16 || x.Record.NativeFields[7] != 1 || x.Record.Sequence != 1 {
			t.Fatal(x)
		}
	}
	f.Connection = 1
	r, e = inspect(strings.NewReader(input), f)
	if e != nil || len(r.Latest) != 1 || r.Latest[0].Connection != 1 || r.DecodedBatches != 1 {
		t.Fatalf("connection filter: %+v %v", r, e)
	}
	f.Key = new(uint32)
	r, e = inspect(strings.NewReader(input), f)
	if e != nil || len(r.Latest) != 0 {
		t.Fatal("key filter failed")
	}
	f.Key = &k
	f.Variant = 4
	r, e = inspect(strings.NewReader(input), f)
	if e != nil || len(r.Latest) != 0 {
		t.Fatal("variant filter failed")
	}
}

func TestOrderingHistoryAndSequenceReset(t *testing.T) {
	one := nativeArray(t)
	two := bytes.Clone(one)
	scalarBits(two, 198, 32, 100)
	changed := bytes.Clone(one)
	scalarBits(changed, 99, 1, 1)
	scalarBits(changed, 198, 32, 1)
	// File order differs from frame order; highest sequence is not latest.
	input := row(1, 11, 11.25, requestHex(changed)) + row(1, 9, 9.25, requestHex(one)) + row(1, 10, 10.25, requestHex(two))
	f := allFilters()
	f.History = true
	r, e := inspect(strings.NewReader(input), f)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Failures) != 0 || len(r.Latest) != 1 || len(r.Changes) != 2 || r.MatchingRecords != 3 {
		t.Fatalf("report %+v", r)
	}
	x := r.Latest[0]
	if *x.FrameOrder != 11 || *x.FrameTS != 11.25 || x.Record.Sequence != 1 || !x.Record.Enabled {
		t.Fatal(x)
	}
	if *r.Changes[0].FrameOrder != 9 || *r.Changes[1].FrameOrder != 11 {
		t.Fatal("history is not ordered or ignored sequence-only changes")
	}
	// Explicit live conn_index works without any connection header; valid final
	// JSON without a newline is complete and must not be silently dropped.
	r, e = inspect(strings.NewReader(strings.TrimSuffix(row(7, 1, 1.5, requestHex(one)), "\n")), allFilters())
	if e != nil || len(r.Latest) != 1 || r.Latest[0].Connection != 7 || r.PartialTrailingLine != 0 {
		t.Fatalf("final complete row: %+v %v", r, e)
	}
}

func TestFailuresAndPartialTrailingWrite(t *testing.T) {
	good := nativeArray(t)
	truncated := good[:len(good)-1]
	unknown := initialFixture(t)
	scalarBits(unknown, 7145-32, 32, 0xdeadbeef)
	input := row(1, 1, 1, requestHex(good)) + "not-json\n" + row(1, 3, 3, "zz") + row(1, 4, 4, "00") + row(1, 5, 5, requestHex(truncated)) + row(1, 6, 6, requestHex(unknown)) + `{"kind":"bap_frame","id":8`
	f := allFilters()
	f.Variant = 1
	f.Index = 16 // Do not hide unknown batches with record filters.
	r, e := inspect(strings.NewReader(input), f)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Latest) != 0 || len(r.Failures) != 6 || r.PartialTrailingLine != 7 {
		t.Fatalf("report %+v", r)
	}
	stages := []string{"json", "hex", "envelope", "sense", "sense", "partial_json"}
	for n, want := range stages {
		if r.Failures[n].Stage != want {
			t.Fatalf("failure%d=%+v", n, r.Failures[n])
		}
	}
	if *r.Failures[4].FrameOrder != 6 || *r.Failures[4].FrameTS != 6 || !strings.Contains(r.Failures[4].Error, "deadbeef") {
		t.Fatal(r.Failures[4])
	}
	// Although37 records decode before the unsupported last record, none can
	// become latest or history from the rejected batch.
	if r.MatchingRecords != 0 {
		t.Fatal("partial failed batch was accepted")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("source unavailable") }
func TestReadLimitsAndMissingConnection(t *testing.T) {
	for _, r := range []io.Reader{failingReader{}, strings.NewReader(strings.Repeat("x", 4<<20))} {
		if _, e := inspect(r, allFilters()); e == nil {
			t.Fatal("read failure accepted")
		}
	}
	r, e := inspect(strings.NewReader(row(-1, 1, 1, requestHex(nativeArray(t)))), allFilters())
	if e != nil || len(r.Failures) != 1 || r.Failures[0].Stage != "connection" {
		t.Fatalf("missing connection: %+v %v", r, e)
	}
}

func TestCLIReadOnlyStdinAndFlags(t *testing.T) {
	var out, stderr bytes.Buffer
	input := row(2, 60744, 1781654791, requestHex(nativeArray(t)))
	if e := run([]string{"-input", "-", "-conn", "2", "-key", "0x85639451", "-variant", "4", "-index", "48", "-history"}, strings.NewReader(input), &out, &stderr); e != nil {
		t.Fatal(e)
	}
	var r report
	if e := json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if r.Source != "-" || len(r.Latest) != 1 || len(r.Changes) != 1 {
		t.Fatal(r)
	}
	for _, args := range [][]string{{}, {"-input", "-", "-key", "xyz"}, {"-input", "-", "-conn", "-2"}, {"-input", "-", "extra"}, {"-input", "-", "-native-field", "-2"}} {
		if e := run(args, strings.NewReader(input), io.Discard, io.Discard); e == nil {
			t.Fatalf("accepted flags%v", args)
		}
	}
}

// Field0 is optional in squad schema80800357; field7 is mandatory. Use a
// synthetic sparse pair to prove the filter preserves the older field source.
func TestNativeFieldPresencePreservesProvenance(t *testing.T) {
	squad := func(present bool, seq uint32) []byte {
		b := make([]byte, 32)
		at := 0
		put := func(width int, value uint64) { scalarBits(b, at, width, value); at += width }
		put(10, 0)
		put(1, 1)
		put(32, 0x85639451)
		put(7, 2)
		put(16, 32784)
		put(1, 1)
		if present {
			put(1, 1)
			put(31, 9)
		} else {
			put(1, 0)
		}
		for i := 1; i < 6; i++ {
			put(1, 0)
		}
		put(2, 0)
		put(3, 4)
		put(1, 0)
		put(1, 0)
		put(1, 0)
		put(1, 0)
		put(32, uint64(seq))
		put(1, 0)
		return b[:(at+7)/8]
	}
	input := row(1, 10, 10.5, requestHex(squad(true, 100))) + row(1, 11, 11.5, requestHex(squad(false, 101)))
	f := allFilters()
	unfiltered, err := inspect(strings.NewReader(input), f)
	if err != nil || len(unfiltered.Failures) != 0 || len(unfiltered.Latest) != 1 || *unfiltered.Latest[0].FrameOrder != 11 {
		t.Fatalf("%+v %v", unfiltered, err)
	}
	if _, ok := unfiltered.Latest[0].Record.NativeFields[0]; ok {
		t.Fatal("sparse state was merged")
	}
	f.NativeField = 0
	filtered, err := inspect(strings.NewReader(input), f)
	if err != nil || len(filtered.Failures) != 0 || len(filtered.Latest) != 1 {
		t.Fatalf("%+v %v", filtered, err)
	}
	x := filtered.Latest[0]
	if *x.FrameOrder != 10 || *x.FrameTS != 10.5 || x.Record.Sequence != 100 || x.Record.NativeFields[0] != 9 {
		t.Fatal(x)
	}
	var out bytes.Buffer
	if err := run([]string{"-input", "-", "-native-field", "0"}, strings.NewReader(input), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var actual report
	if err := json.Unmarshal(out.Bytes(), &actual); err != nil || len(actual.Latest) != 1 || *actual.Latest[0].FrameOrder != 10 {
		t.Fatalf("%+v %v", actual, err)
	}
}

func TestExplicitDirectionFilterAndLegacyAbsence(t *testing.T) {
	legacy := row(1, 1, 1, requestHex(nativeArray(t)))
	withDirection := func(direction string, order int) string {
		var m map[string]any
		if err := json.Unmarshal([]byte(legacy), &m); err != nil {
			t.Fatal(err)
		}
		m["direction"] = direction
		m["frame_order"] = order
		if direction != "client_to_server" {
			m["payload_hex"] = "invalid"
		}
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return string(b) + "\n"
	}
	input := legacy + withDirection("server_to_client", 2) + withDirection("client_to_server", 3) + withDirection("", 4) + withDirection("unknown", 5)
	result, err := inspect(strings.NewReader(input), allFilters())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failures) != 0 || result.SelectedFrames != 2 || result.DecodedBatches != 2 || result.MatchingRecords != 2 || len(result.Latest) != 1 || *result.Latest[0].FrameOrder != 3 {
		t.Fatalf("explicit directions/legacy absence: %+v", result)
	}
}
