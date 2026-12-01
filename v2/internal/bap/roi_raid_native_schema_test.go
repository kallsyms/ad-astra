package bap

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type roiRaidNativeField struct {
	Kind      uint32 `json:"kind"`
	Child     uint32 `json:"child_tag"`
	Width     int    `json:"raw_bits_or_count_offset"`
	Parameter uint32 `json:"raw_parameter0"`
	FloatBits int    `json:"raw_parameter2"`
}

type roiRaidNativeSchema struct {
	Capacity int                  `json:"array_capacity"`
	Fields   []roiRaidNativeField `json:"fields"`
}

// Independent descriptor walk, using the installed executable's retained field
// rows rather than the candidate serializer or a copy of its hand-coded order.
// Supported native scalar rules are the existing offline_schema_record.py rules.
func roiRaidReadNativeAuthority(t *testing.T, reader *bubbleReader, schemas map[string]roiRaidNativeSchema, tag uint32, count int) {
	t.Helper()
	schema, exists := schemas[fmt.Sprintf("%08x", tag)]
	if !exists {
		t.Fatalf("missing independent native descriptor %08x", tag)
	}
	repetitions := 1
	if schema.Capacity > 0 {
		repetitions = schema.Capacity
		if count >= 0 {
			if count > repetitions {
				t.Fatal("native array count exceeds capacity")
			}
			repetitions = count
		}
	}
	for range repetitions {
		previous := -1
		for _, field := range schema.Fields {
			if field.Kind&0x100 != 0 && !reader.bit() {
				continue
			}
			kind := field.Kind & 255
			if kind == 1 {
				nestedCount := -1
				if field.Parameter == 1 {
					nestedCount = previous
				}
				roiRaidReadNativeAuthority(t, reader, schemas, field.Child, nestedCount)
				previous = -1
				continue
			}
			width := field.Width
			switch kind {
			case 2:
				width = 1
			case 11:
				width = 32
				if field.FloatBits > 0 && field.FloatBits < 32 {
					width = field.FloatBits
				}
			case 13:
				if width != 0 || field.Parameter != 0x80 {
					t.Fatal("unsupported native vector encoding")
				}
				reader.u(32)
				reader.u(32)
				reader.u(32)
				previous = -1
				continue
			case 35:
				if width == 0 {
					width = 64
				}
			}
			if width < 1 || width > 64 {
				t.Fatalf("unsupported independent native field kind=%d width=%d in %08x", kind, width, tag)
			}
			previous = int(reader.u(width))
		}
	}
}

func TestROIRaidProjectedAuthoritiesMatchInstalledNativeDescriptors(t *testing.T) {
	file, err := os.Open("testdata/roi-raid-native-authority.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	var native struct {
		Build   string                         `json:"build"`
		Schemas map[string]roiRaidNativeSchema `json:"schemas"`
	}
	if err := json.NewDecoder(compressed).Decode(&native); err != nil {
		t.Fatal(err)
	}
	if native.Build != "56578.17.04.12.1251.evil" || len(native.Schemas) != 19 {
		t.Fatal("independent build-specific authority closure changed")
	}
	for _, trial := range []struct {
		name  string
		tag   uint32
		state missionSensorState
		sense bool
	}{
		{"player-objective", 0x80802a1b, PlayerObjectiveState{Phase: 3, Waypoints: objectiveWaypoints()}, false},
		{"lifetime", 0x808008a3, initialActivityLifetimeState(ActivityLifetimePlaying), false},
		{"trigger", 0x80800463, TriggerInitialState{Enabled: true, ActivationTick: 151}, false},
		{"player-monitor", 0x808006eb, PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 3}, true},
		{"device-controller", 0x80803217, DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: 1, Revision: 2}}}, true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			record, err := trial.state.record(false)
			if err != nil {
				t.Fatal(err)
			}
			reader := newBubbleReader(record.Data)
			if reader.bit() || !reader.bit() {
				t.Fatal("authority wrapper changed")
			}
			roiRaidReadNativeAuthority(t, reader, native.Schemas, trial.tag, -1)
			if trial.sense && reader.bit() {
				t.Fatal("server fabricated a native observation")
			}
			if reader.err != nil || reader.Position != record.Bits {
				t.Fatalf("native descriptor consumed %d bits, actual record has %d: %v", reader.Position, record.Bits, reader.err)
			}
		})
	}
}
