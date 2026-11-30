package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestObjectCaptureArgumentMatchesIndependentNativeDescriptor(t *testing.T) {
	t.Parallel()
	var fixture struct {
		CaptureArgument struct {
			Vector struct {
				Bits int    `json:"bits"`
				Hex  string `json:"hex"`
			} `json:"constructed_vector"`
		} `json:"capture_argument"`
	}
	blob, err := os.ReadFile("../../testdata/research/ps3/analysis/20261015-warsat-progress/native-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	expected, err := hex.DecodeString(fixture.CaptureArgument.Vector.Hex)
	if err != nil {
		t.Fatal(err)
	}
	state := ObjectInitialState{Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{
		Revision: -7, ResetRevision: 9, HoldReset: true, Unknown0C: 13, Filter: &StorySensorKey{0x25211add, 33, 17},
	}}}}
	var w SchemaBitWriter
	if err := writeObjectInitialArguments(&w, &state); err != nil {
		t.Fatal(err)
	}
	// Source reference, two-bit argument count, dynamic selector and schema.
	const prefix = 55 + 2 + 1 + 32
	if w.BitLen() != prefix+fixture.CaptureArgument.Vector.Bits {
		t.Fatal("capture argument shifted its native extent", w.BitLen())
	}
	for bit := 0; bit < fixture.CaptureArgument.Vector.Bits; bit++ {
		if bitAt(w.Bytes(), prefix+bit) != bitAt(expected, bit) {
			t.Fatalf("capture argument differs from native descriptor vector at bit %d", bit)
		}
	}
}

func TestObjectTimerExcludesActivityControllerExtension(t *testing.T) {
	t.Parallel()
	// Native808027e9 embeds only80800ab3, not80800725. Reusing a timer
	// from an activity controller must not leak that controller's suffix into
	// the object's dynamic argument and shift the following wire fields.
	timer := ActivityTimerState{Running: true, MaxElapsedTicks: 100,
		RemainingTicks: 100, SampleTick: 37, Rate: 1}
	encode := func(timer ActivityTimerState) SchemaBitWriter {
		t.Helper()
		var w SchemaBitWriter
		state := ObjectInitialState{Arguments: []ObjectInitialArgument{
			{Timer: &ObjectTimerArgument{Enabled: true, Timer: timer}},
		}}
		if err := writeObjectInitialArguments(&w, &state); err != nil {
			t.Fatal(err)
		}
		return w
	}
	core := encode(timer)
	timer.Unknown1C, timer.Unknown20 = true, 12345
	extended := encode(timer)
	if core.BitLen() != extended.BitLen() || !bytes.Equal(core.Bytes(), extended.Bytes()) {
		t.Fatal("activity controller extension leaked into object timer")
	}
}

func TestTypedObjectArgumentsMatchNativeAuthority(t *testing.T) {
	t.Parallel()
	schema, sense := "808007d9", "80800387"
	def := SensorInitialDefinition{Name: "native object", AuthSchema: &schema, SenseSchema: &sense}
	fixture, ok, err := LoadSelectedAccountBurstFixture("warmind-terrestrial-primary-scene")
	if err != nil || !ok {
		t.Fatal("native private initialization missing", err)
	}
	var terminalBody []byte
	for _, row := range fixture.Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > len(terminalBody) {
			terminalBody = row.Body
		}
	}
	for _, tc := range []struct {
		name          string
		body          []byte
		key           StorySensorKey
		state         ObjectInitialState
		bits          int
		includesSense bool
	}{
		{"Warmind terminal initial", terminalBody, StorySensorKey{0x85639451, 4, 47}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Filter: &ObjectFilterArgument{Field0: 1, Reference: &StorySensorKey{0x85639451, 33, 54}}},
				{Fields: &ObjectArgumentFields{Channel0Target: 1}},
			},
		}, 537, true},
		{"Warmind array initial", terminalBody, StorySensorKey{0x85639451, 4, 48}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1}},
				{Fields14E4: &ObjectArgument14E4{Field0: 0, Field1: 1}},
			},
		}, 485, true},
		{"Warmind array prepared", nativeInitialFrameForReplacement(t, 58434, 0), StorySensorKey{0x85639451, 4, 48}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0ImmediateRevision: 1, Channel0Target: 1, Channel1Revision: 1, Channel1ImmediateRevision: 1, Channel2Revision: 2, Channel2ImmediateRevision: 1}},
				{Fields14E4: &ObjectArgument14E4{Field0: 0, Field1: 1}},
			},
		}, 485, false},
		{"Warmind array activation", nativeInitialFrameForReplacement(t, 60654, 114), StorySensorKey{0x85639451, 4, 48}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0ImmediateRevision: 1, Channel0Target: 1, Channel1Revision: 1, Channel1ImmediateRevision: 1, Channel2Revision: 3, Channel2ImmediateRevision: 1, Channel2Target: 1}},
				{Fields14E4: &ObjectArgument14E4{Field0: 0, Field1: 1}},
			},
		}, 485, false},
		{"Warmind pipe door opens", nativeInitialFrameForReplacement(t, 58520, 85), StorySensorKey{0x85639451, 4, 0}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1, Channel2Target: 1}},
			},
		}, 414, false},
		{"Restoration network closure", nativeInitialFrameForReplacement(t, 3403, 107), StorySensorKey{0xd7f68da0, 4, 53}, ObjectInitialState{
			Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{
				{Filter: &ObjectFilterArgument{Field0: 1, Reference: &StorySensorKey{0xd7f68da0, 33, 72}}},
				{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 3}},
			},
		}, 537, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records, err := readInitialSensorRecords(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			native, ok := records[tc.key]
			if !ok {
				t.Fatal("native object absent", tc.key)
			}
			data, bits, err := encodeSensorInitial(def, SensorInitialState{Object: &tc.state})
			if err != nil || bits != tc.bits {
				t.Fatal("typed argument encoding", bits, err)
			}
			for bit := 0; bit < bits-1; bit++ {
				if bitAt(data, bit) != bitAt(native.Data, bit) {
					t.Fatalf("authority differs at bit %d", bit)
				}
			}
			if bitAt(data, bits-1) != 0 {
				t.Fatal("generated state must not replay client observations")
			}
			if tc.includesSense {
				if native.Bits <= bits || bitAt(native.Data, bits-1) != 1 {
					t.Fatal("native sensed-state separation not exercised")
				}
			} else if native.Bits != bits || bitAt(native.Data, bits-1) != 0 {
				t.Fatal("unexpected native update tail", native.Bits)
			}
		})
	}
}

func TestObjectInitialArgumentsRejectInvalidAnnotations(t *testing.T) {
	t.Parallel()
	schema := "808007d9"
	def := SensorInitialDefinition{Name: "invalid object", AuthSchema: &schema}
	for _, state := range []ObjectInitialState{
		{Arguments: make([]ObjectInitialArgument, 4)},
		{Arguments: []ObjectInitialArgument{{}}},
		{Arguments: []ObjectInitialArgument{{ReportBoundEntity: true, Filter: &ObjectFilterArgument{}}}},
		{Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{}, Fields: &ObjectArgumentFields{}}}},
		{Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{}, Filter: &ObjectFilterArgument{}}}},
		{Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Filter: &StorySensorKey{1, 127, 0}}}}},
		{Arguments: []ObjectInitialArgument{{Fields14E4: &ObjectArgument14E4{Field0: -4}}}},
		{Arguments: []ObjectInitialArgument{{Fields14E4: &ObjectArgument14E4{Field0: 61}}}},
		{Arguments: []ObjectInitialArgument{{Fields14E4: &ObjectArgument14E4{}, Fields: &ObjectArgumentFields{}}}},
		{Arguments: []ObjectInitialArgument{{Fields14E4: &ObjectArgument14E4{}, Filter: &ObjectFilterArgument{}}}},
		{Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Field0: -2}}}},
		{Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Field0: 3}}}},
		{Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Reference: &StorySensorKey{1, 127, 0}}}}},
		{Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Target: float32(math.NaN())}}}},
		{Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel1Target: float32(math.Inf(1))}}}},
		{Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel2Target: float32(math.Inf(-1))}}}},
		{Source: &StorySensorKey{EmptyDefinitionHash, 0, 0}},
		{Source: &StorySensorKey{1, -1, 0}},
		{Source: &StorySensorKey{1, 0, -1}},
		{Source: &StorySensorKey{1, 0, 32768}},
	} {
		if _, _, err := encodeSensorInitial(def, SensorInitialState{Object: &state}); err == nil {
			t.Fatal("invalid annotation accepted", state)
		}
	}
}
