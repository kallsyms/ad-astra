package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// nativeDevilsLairCheckpointGlobals reads the hardware checkpoint stream
// (July 27 frame 9799) independently of the server's generators.
func nativeDevilsLairCheckpointGlobals(t *testing.T) map[StorySensorKey]initialSensorRecord {
	t.Helper()
	path, err := resolveRepoRelativePath("captures/ps3/analysis/20260918-devils-lair/checkpoint-globals.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var capture struct {
		Records []struct {
			Key            string
			Variant, Index int
			Bits           int
			Hex            string
		}
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	records := map[StorySensorKey]initialSensorRecord{}
	for _, record := range capture.Records {
		key, err := (SensorInitialDefinition{Key: record.Key, Variant: record.Variant, Index: record.Index}).sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(record.Hex)
		if err != nil {
			t.Fatal(err)
		}
		records[key] = initialSensorRecord{Data: data, Bits: record.Bits}
	}
	return records
}

func TestDevilsLairSepiksNeutralGlobalsMatchNativeCheckpoint(t *testing.T) {
	t.Parallel()
	zero, err := devilsLairSepiksGlobalInitial()
	if err != nil {
		t.Fatal(err)
	}
	got, err := readInitialSensorRecords(zero)
	if err != nil {
		t.Fatal(err)
	}
	native := nativeDevilsLairCheckpointGlobals(t)
	if len(got) != 9 {
		t.Fatal("global roster", len(got))
	}
	for index := 22; index <= 29; index++ {
		key := StorySensorKey{0xfe8501fa, 5, index}
		r := got[key]
		want := native[key]
		if r.Bits != 99 || want.Bits != r.Bits || !bytes.Equal(r.Data, want.Data) {
			t.Fatal("native neutral sequence mismatch", key, r, want)
		}
		b := newBubbleReader(r.Data)
		if b.u(2) != 0b11 || b.u(32) != 0x7fffffff || b.u(8) != 255 || b.u(2) != 0 || b.u(32) != 0x811c9dc5 || b.u(7) != 0 || b.u(16) != 0x7fff || b.err != nil || b.Position != r.Bits {
			t.Fatal("neutral sequence schema", key)
		}

	}
	filter := got[StorySensorKey{0xfe8501fa, 33, 38}]
	if filter.Bits != 2 || !bytes.Equal(filter.Data, []byte{0x80}) {
		t.Fatal("filter constructor changed", filter)
	}
}

func TestDevilsLairSepiksInitialCoversWLoadedResources(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("progress_logs/devils-lair-20260918-evidence/lair-w-initial-pending.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Loaded []struct {
			Key            string
			Variant, Index int
			Activity       uint32
			Pending        bool `json:"initial_pending"`
		} `json:"loaded_lair_records"`
		Emitted []struct {
			Key            string
			Variant, Index int
		} `json:"initial_records"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Loaded) != 44 || len(fixture.Emitted) != 36 {
		t.Fatal("W fixture extent")
	}
	body, err := devilsSepiksScene()
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 44 {
		t.Fatal("Lair initialization incomplete", len(records))
	}
	old := map[StorySensorKey]bool{}
	for _, r := range fixture.Emitted {
		key, err := (SensorInitialDefinition{Key: r.Key, Variant: r.Variant, Index: r.Index}).sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		old[key] = true
	}
	missing := 0
	for _, r := range fixture.Loaded {
		key, err := (SensorInitialDefinition{Key: r.Key, Variant: r.Variant, Index: r.Index}).sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if !r.Pending {
			t.Fatal("fixture does not preserve pending observation", key)
		}
		if _, ok := records[key]; !ok {
			t.Fatal("missing loaded resource", key)
		}
		if !old[key] {
			if key.Key != 0xfe8501fa || key.Variant != 5 || key.Index < 22 || key.Index > 29 || r.Activity != 0xffffffff {
				t.Fatal("unexpected omitted resource", key)
			}
			missing++
		}
	}
	if missing != 8 {
		t.Fatal("wrong W missing set", missing)
	}
	local, err := generatedDevilsLairSepiksInitial(nil)
	if err != nil {
		t.Fatal(err)
	}
	locals, err := readInitialSensorRecords(local)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range locals {
		got := records[key]
		if got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
			t.Fatal("local initialization changed", key)
		}
	}
	// Full checkpoints already contained the eight native neutral globals.
	// First-entry supplementation must match them without duplicating keys.
	checkpoint, err := devilsCheckpointCompleteScene("lair")
	if err != nil {
		t.Fatal(err)
	}
	reset, err := readInitialSensorRecords(checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	if len(reset) != 123 {
		t.Fatal("checkpoint roster changed", len(reset))
	}
	for key, want := range records {
		if key.Key != 0xfe8501fa || key.Variant != 5 {
			continue
		}
		got := reset[key]
		if got.Bits != want.Bits || !bytes.Equal(got.Data, want.Data) {
			t.Fatal("checkpoint sequence differs", key)
		}
	}
}

func TestDevilsLairSepiksGlobalSequenceRejectsWrongSchema(t *testing.T) {
	t.Parallel()
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		t.Fatal(err)
	}
	def, err := scene.sensorNamed(devilsLairSepiksRegistry, "seq_soulfx_a", 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*SensorInitialDefinition){
		func(d *SensorInitialDefinition) { d.Global = false },
		func(d *SensorInitialDefinition) { d.Variant = 4 },
		func(d *SensorInitialDefinition) { d.AuthSchema = nil },
		func(d *SensorInitialDefinition) { s := "808007d9"; d.AuthSchema = &s },
		func(d *SensorInitialDefinition) { s := "80800387"; d.SenseSchema = &s },
	} {
		copy := def
		mutate(&copy)
		if _, err := devilsLairSepiksNeutralSequence(copy); err == nil {
			t.Fatal("unsupported definition accepted", copy)
		}
	}
}
