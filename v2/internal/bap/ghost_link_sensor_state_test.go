package bap

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestGhostLinkMandatorySchemasAndAuthority(t *testing.T) {
	t.Parallel()
	// These native descriptors predate this implementation and independently
	// establish field order, signed bias and the absence of optional fields.
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/dreadnaught/ghost-link-schemas.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Schemas []struct {
			Schema string
			Fields []struct {
				Index     int
				Type      int    `json:"type_id"`
				Presence  bool   `json:"has_presence"`
				Bias      uint32 `json:"aux0"`
				Offset    int    `json:"object_offset"`
				BitWidth  int    `json:"bit_width"`
				RealWidth int    `json:"aux1"`
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Schemas) != 2 || fixture.Schemas[0].Schema != "8080315e" || fixture.Schemas[1].Schema != "808030cc" {
		t.Fatal("independent Ghost-link descriptors differ", fixture)
	}
	sense, authority := fixture.Schemas[0].Fields, fixture.Schemas[1].Fields
	if len(sense) != 3 || len(authority) != 2 || sense[0].Type != 2 || sense[0].Offset != 0 ||
		sense[1].Type != 11 || sense[1].Offset != 4 || sense[1].RealWidth != 32 ||
		sense[2].Type != 5 || sense[2].Offset != 8 || sense[2].Bias != 0x80000000 || sense[2].BitWidth != 32 ||
		authority[0].Type != 5 || authority[0].Offset != 0 || authority[0].Bias != 0x80000000 || authority[0].BitWidth != 32 ||
		authority[1].Type != 2 || authority[1].Offset != 4 {
		t.Fatal("Ghost-link schema order or scalar representation changed", fixture)
	}
	for _, schema := range fixture.Schemas {
		for _, field := range schema.Fields {
			if field.Presence {
				t.Fatal("Ghost-link field became optional", schema.Schema, field.Index)
			}
		}
	}
	for _, enabled := range []bool{false, true} {
		state := GhostLinkState{RestartRevision: 17, Enabled: enabled}
		record, err := missionCommandRecord(state, false)
		if err != nil || record.Bits != 36 {
			t.Fatal("full Ghost-link authority extent", record, err)
		}
		reader := newBubbleReader(record.Data)
		reset, authorityPresent := reader.bit(), reader.bit()
		if !reset || !authorityPresent {
			t.Fatal("mandatory authority did not request full schema initialization")
		}
		fields, err := scanSelectedSchemaState(reader, 0x808030cc, -1, 0, true)
		if err != nil || len(fields) != 2 || fields[0].Value != uint64(uint32(17)^authority[0].Bias) ||
			fields[1].Value != ghostLinkTestBool(enabled) || reader.bit() || reader.Position != record.Bits {
			t.Fatal("typed authority differs from independent native descriptor", fields, reader.Position, err)
		}
	}
}

func TestGhostLinkSenseRequiresEnabledMatchingRevisionAndFiniteProgress(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xcb4a0b0c, 63, 9}
	record := func(scanning bool, progress float32, revision int32) StorySenseRecord {
		return StorySenseRecord{Sensor: key, Sequence: 7, NativeFields: map[int]uint64{
			0: ghostLinkTestBool(scanning), 1: uint64(math.Float32bits(progress)),
			2: uint64(uint32(revision) ^ 0x80000000),
		}}
	}
	demand := GhostLinkState{RestartRevision: 3, Enabled: true}
	for _, scanning := range []bool{false, true} {
		for _, progress := range []float32{0, 0.75, 1, 1.05} {
			kind, data, accepted := authoredStrikeSenseData(record(scanning, progress, 3), demand)
			if !accepted || kind != "ghost-link" || data["scanning"] != scanning || data["normalizedProgress"] != progress ||
				data["restartRevision"] != int32(3) || data["authorityRevision"] != int32(3) {
				t.Fatal("native scan tuple was not retained exactly", kind, data, accepted)
			}
		}
	}
	for _, test := range []struct {
		name   string
		record StorySenseRecord
		demand GhostLinkState
	}{
		{"disabled", record(false, 1, 3), GhostLinkState{RestartRevision: 3}},
		{"old-revision", record(false, 1, 2), demand},
		{"future-revision", record(false, 1, 4), demand},
		{"unarmed-revision", record(false, 1, 0), GhostLinkState{Enabled: true}},
		{"nan", record(false, float32(math.NaN()), 3), demand},
		{"infinity", record(false, float32(math.Inf(1)), 3), demand},
		{"negative-progress", record(false, -0.1, 3), demand},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, _, accepted := authoredStrikeSenseData(test.record, test.demand); accepted {
				t.Fatal("invalid or unowned scan admitted")
			}
		})
	}
	for _, field := range []int{0, 1, 2} {
		partial := record(false, 1, 3)
		delete(partial.NativeFields, field)
		if _, _, accepted := authoredStrikeSenseData(partial, demand); accepted {
			t.Fatal("mandatory Ghost-link field missing", field)
		}
	}
	for _, bad := range []uint64{2, math.MaxUint32 + 1} {
		invalid := record(false, 1, 3)
		invalid.NativeFields[0] = bad
		if _, _, accepted := authoredStrikeSenseData(invalid, demand); accepted {
			t.Fatal("invalid boolean scalar admitted", bad)
		}
	}
	wrongFamily := record(false, 1, 3)
	wrongFamily.Sensor.Variant = 4
	if _, _, accepted := authoredStrikeSenseData(wrongFamily, demand); accepted {
		t.Fatal("another family admitted as Ghost link")
	}
	zeroSequence := record(false, 1, 3)
	zeroSequence.Sequence = 0
	if _, _, accepted := authoredStrikeSenseData(zeroSequence, demand); accepted {
		t.Fatal("unsequenced scan admitted")
	}
}

func ghostLinkTestBool(value bool) uint64 {
	if value {
		return 1
	}
	return 0
}
