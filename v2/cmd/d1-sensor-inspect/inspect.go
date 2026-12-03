package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

type filters struct {
	Connection, Variant, Index int
	NativeField                int
	Key                        *uint32
	History                    bool
	Build                      bapwire.ClientBuild
}
type location struct {
	Line       int      `json:"line"`
	Connection int      `json:"connection"`
	FrameOrder *int     `json:"frame_order"`
	FrameTS    *float64 `json:"frame_ts"`
}
type observation struct {
	location
	RecordIndex int                  `json:"record_index"`
	Prefix      uint16               `json:"prefix"`
	Key         string               `json:"key"`
	Record      bap.StorySenseRecord `json:"record"`
}
type failure struct {
	location
	Stage string `json:"stage"`
	Error string `json:"error"`
}
type report struct {
	Source              string        `json:"source"`
	ClientBuild         string        `json:"client_build"`
	Ordering            string        `json:"ordering"`
	Lines               int           `json:"lines"`
	SelectedFrames      int           `json:"selected_client_frames"`
	SenseBatches        int           `json:"sense_batches"`
	DecodedBatches      int           `json:"decoded_batches"`
	MatchingRecords     int           `json:"matching_records"`
	Latest              []observation `json:"latest"`
	Changes             []observation `json:"changes,omitempty"`
	Failures            []failure     `json:"failures"`
	PartialTrailingLine int           `json:"partial_trailing_line,omitempty"`
}
type frame struct {
	Kind       string   `json:"kind"`
	Direction  *string  `json:"direction"`
	Connection *int     `json:"conn_index"`
	ID         int      `json:"id"`
	FrameOrder *int     `json:"frame_order"`
	FrameTS    *float64 `json:"frame_ts"`
	PayloadHex string   `json:"payload_hex"`
}

// Keep the newline so a partial trailing write can be distinguished from a
// malformed complete row. Scanner bounds any single row to 4MiB.
func traceLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i+1], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// Numbered frames sort after unnumbered rows. Timestamp then source position
// break ties. Sequence is not a lifetime identifier and is never maximized.
func earlier(a, b observation) bool {
	if (a.FrameOrder == nil) != (b.FrameOrder == nil) {
		return a.FrameOrder == nil
	}
	if a.FrameOrder != nil && *a.FrameOrder != *b.FrameOrder {
		return *a.FrameOrder < *b.FrameOrder
	}
	if (a.FrameTS == nil) != (b.FrameTS == nil) {
		return a.FrameTS == nil
	}
	if a.FrameTS != nil && *a.FrameTS != *b.FrameTS {
		return *a.FrameTS < *b.FrameTS
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.RecordIndex < b.RecordIndex
}

type sensorIdentity struct {
	Connection int
	Key        bap.StorySensorKey
}

func inspect(in io.Reader, f filters) (report, error) {
	out := report{Ordering: "frame_order, frame_ts, source line, record index; missing values first; no sequence or lifetime inference", Latest: []observation{}, Failures: []failure{}}
	out.ClientBuild = "ps3"
	if f.Build != bapwire.ClientBuildPS3 {
		out.ClientBuild = string(f.Build)
	}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), 4<<20)
	sc.Split(traceLines)
	connection := -1
	var observations []observation
	fail := func(at location, stage string, err error) {
		out.Failures = append(out.Failures, failure{at, stage, err.Error()})
	}
	for sc.Scan() {
		out.Lines++
		raw := sc.Bytes()
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		var x frame
		if err := json.Unmarshal(raw, &x); err != nil {
			stage := "json"
			if raw[len(raw)-1] != '\n' && strings.Contains(err.Error(), "unexpected end of JSON input") {
				stage = "partial_json"
				out.PartialTrailingLine = out.Lines
			}
			fail(location{Line: out.Lines, Connection: connection}, stage, err)
			continue
		}
		if x.Kind == "bap_connection" {
			connection++
			if x.Connection != nil {
				connection = *x.Connection
			}
			continue
		}
		if x.Kind != "bap_frame" || x.ID != 8 || x.Direction != nil && *x.Direction != "client_to_server" {
			continue
		}
		conn := connection
		if x.Connection != nil {
			conn = *x.Connection
		}
		if f.Connection >= 0 && f.Connection != conn {
			continue
		}
		at := location{out.Lines, conn, x.FrameOrder, x.FrameTS}
		out.SelectedFrames++
		payload, err := hex.DecodeString(x.PayloadHex)
		if err != nil {
			fail(at, "hex", err)
			continue
		}
		req, err := bap.ParseSelectedAccountRequest(payload)
		if err != nil {
			fail(at, "envelope", err)
			continue
		}
		if req.Kind != bap.SAKind06 {
			continue
		}
		out.SenseBatches++
		if conn < 0 {
			fail(at, "connection", fmt.Errorf("missing conn_index and preceding bap_connection"))
			continue
		}
		decoded, err := bap.DecodeStorySenseForBuild(payload[21:], f.Build)
		if err != nil {
			fail(at, "sense", err)
			continue
		}
		out.DecodedBatches++
		// Reject the entire failed batch, including any partially decoded records.
		for n, r := range decoded.Records {
			if f.Key != nil && r.Sensor.Key != *f.Key || f.Variant >= 0 && r.Sensor.Variant != f.Variant || f.Index != -32769 && r.Sensor.Index != f.Index {
				continue
			}
			if f.NativeField >= 0 {
				if _, present := r.NativeFields[f.NativeField]; !present {
					continue
				}
			}
			observations = append(observations, observation{at, n, decoded.Prefix, fmt.Sprintf("%08x", r.Sensor.Key), r})
		}
	}
	if err := sc.Err(); err != nil {
		return out, fmt.Errorf("read trace after line %d: %w", out.Lines, err)
	}
	sort.SliceStable(observations, func(i, j int) bool { return earlier(observations[i], observations[j]) })
	latest := map[sensorIdentity]observation{}
	for _, r := range observations {
		id := sensorIdentity{r.Connection, r.Record.Sensor}
		old, exists := latest[id]
		if f.History {
			a, b := r.Record, old.Record
			a.Sequence = 0
			b.Sequence = 0
			if !exists || r.Prefix != old.Prefix || !reflect.DeepEqual(a, b) {
				out.Changes = append(out.Changes, r)
			}
		}
		latest[id] = r
	}
	out.MatchingRecords = len(observations)
	for _, r := range latest {
		out.Latest = append(out.Latest, r)
	}
	sort.Slice(out.Latest, func(i, j int) bool {
		a, b := out.Latest[i], out.Latest[j]
		if a.Connection != b.Connection {
			return a.Connection < b.Connection
		}
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Record.Sensor.Variant != b.Record.Sensor.Variant {
			return a.Record.Sensor.Variant < b.Record.Sensor.Variant
		}
		return a.Record.Sensor.Index < b.Record.Sensor.Index
	})
	return out, nil
}
