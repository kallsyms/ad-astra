package bap

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROIRaidFoundryObjectMonitorMatchesIndependentNativeNetworkDescriptor(t *testing.T) {
	raw, err := os.ReadFile("../../../progress_logs/ps4-port/roi-raid-monitor-consumer.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Network struct {
			SHA256  string                         `json:"source_sha256"`
			Schemas map[string]roiRaidNativeSchema `json:"schemas"`
		} `json:"network"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Network.SHA256 != "50c1bc63f03c627e555c54d88559fe3e5bf644f5ad0eabe7b62949ee3c53372d" || len(source.Network.Schemas) != 3 {
		t.Fatal("native monitor network closure changed")
	}
	for _, filter := range []SensorReference{nullSensorReference(), {roiRaidFoundryRegistry, 33, 92}} {
		record, err := (roiRaidObjectMonitorState{Filter: filter, Identifier: 7}).record(false)
		if err != nil {
			t.Fatal(err)
		}
		reader := newBubbleReader(record.Data)
		if reader.bit() || !reader.bit() {
			t.Fatal("monitor authority wrapper changed")
		}
		roiRaidReadNativeAuthority(t, reader, source.Network.Schemas, 0x80800671, -1)
		if reader.bit() || reader.err != nil || reader.Position != record.Bits {
			t.Fatal("monitor authority disagrees with native wire fields or fabricates a sense")
		}
	}
	if schema := source.Network.Schemas["8080077e"]; schema.Capacity != 2 || len(schema.Fields) != 1 ||
		schema.Fields[0].Width != 32 || schema.Fields[0].Parameter != 0x80000000 {
		t.Fatal("native count/echo signed pair changed")
	}
}

func roiRaidObjectMonitorBody(count, identifier int32, sequence uint32, epoch byte) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(uint64(epoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(roiRaidFoundryRegistry), 32)
	writer.WriteUint(28, 7)
	writer.WriteUint(89+32768, 16)
	writer.WriteBit(true)
	writer.WriteUint(uint64(uint32(count)^0x80000000), 32)
	writer.WriteUint(uint64(uint32(identifier)^0x80000000), 32)
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestROIRaidFoundryActualMonitorRequiresCurrentEchoAndExactEaterFilter(t *testing.T) {
	for _, trial := range []struct {
		name        string
		count, echo int32
		mutate      func(*activityInstance, *Session)
		allow       bool
	}{
		{"source-filtered-empty", 0, 1, func(*activityInstance, *Session) {}, true},
		{"source-filtered-one-eater", 1, 1, func(*activityInstance, *Session) {}, true},
		{"stale-echo", 1, 2, func(*activityInstance, *Session) {}, false},
		{"negative-count", -1, 1, func(*activityInstance, *Session) {}, false},
		{"more-than-three-source-eaters", 4, 1, func(*activityInstance, *Session) {}, false},
		{"missing-filter", 1, 1, func(_ *activityInstance, s *Session) {
			delete(s.selectedCore.MissionAuthority, StorySensorKey{roiRaidFoundryRegistry, 33, 92})
		}, false},
		{"player-filter", 1, 1, func(_ *activityInstance, s *Session) {
			s.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92}] = ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}
		}, false},
		{"uncommitted", 1, 1, func(_ *activityInstance, s *Session) {
			delete(s.selectedCore.Senses, StorySensorKey{roiRaidFoundryRegistry, 27, 89})
		}, false},
		{"same-sequence-different-body", 1, 1, func(_ *activityInstance, s *Session) {
			r := s.selectedCore.Senses[StorySensorKey{roiRaidFoundryRegistry, 27, 89}]
			r.NativeFields = map[int]uint64{0: 0x80000000, 1: 0x80000001}
			s.selectedCore.Senses[r.Sensor] = r
		}, false},
		{"old-native-load", 1, 1, func(_ *activityInstance, s *Session) { s.selectedCore.Load.Epoch++ }, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "foundry")
			roiRaidAdmitPlayerFixture(activity, session)
			body := roiRaidObjectMonitorBody(trial.count, trial.echo, 5, 3)
			update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
			if err != nil || len(update.Records) != 1 {
				t.Fatal("native F27 framing", err)
			}
			record := update.Records[0]
			session.selectedCore.Senses[record.Sensor] = record
			session.selectedCore.MissionAuthority[record.Sensor] = roiRaidObjectMonitorState{Filter: SensorReference{roiRaidFoundryRegistry, 33, 92}, Identifier: 1}
			session.selectedCore.MissionAuthority[StorySensorKey{roiRaidFoundryRegistry, 33, 92}] = roiRaidFoundryEaterFilter(false)
			trial.mutate(activity, session)
			roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
			_, observed := foundry["nativeEaters"]
			if observed != trial.allow {
				t.Fatalf("actual source count observed=%v, want %v", observed, trial.allow)
			}
		})
	}
}
