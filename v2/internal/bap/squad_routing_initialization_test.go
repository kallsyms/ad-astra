package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func squadRoutingDefinition() SensorInitialDefinition {
	auth, sense := "8080071e", "80800357"
	return SensorInitialDefinition{Name: "routing-test", AuthSchema: &auth, SenseSchema: &sense}
}

func TestSquadRoutingMatchesNativeWarmind(t *testing.T) {
	t.Parallel()
	// Exact 35-bit authority records extracted from June16 conn13 S05.
	// Source: captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl.
	// Native schema8080071e root011d5b1c: optional field12 width6/bias1,
	// field13 width5/bias1. Only reset and field0 differ in our initializer.
	for _, tc := range []struct {
		frame, squad     int
		field12, field13 int32
		hex              string
	}{
		{58490, 11, 2, 2, "40021c6480"},
		{58490, 12, 2, 2, "40021c6480"},
		{58652, 16, 1, 5, "400214c480"},
		{59104, 20, 1, 1, "4002144480"},
	} {
		native, err := hex.DecodeString(tc.hex)
		if err != nil {
			t.Fatal(err)
		}
		state := SensorInitialState{Squad: &SquadInitialState{
			AIObjective: StorySensorKey{0x85639451, 3, 1}, Unknown68: &tc.field12, ObjectiveAttachment: &tc.field13,
		}}
		data, bits, err := encodeSensorInitial(squadRoutingDefinition(), state)
		if err != nil {
			t.Fatal(err)
		}
		if bits != 90 {
			t.Fatal("routing binding width", bits)
		}
		r := newBubbleReader(data)
		if r.u(3) != 0b111 || r.u(32) != 0x85639451 || r.u(7) != 4 || r.u(16) != 0x8001 {
			t.Fatal("initializer prefix changed")
		}
		// Remove only the explicit AI ref, and use the native delta reset bit.
		// Every remaining bit (presence flags, routing, mandatory enums and
		// absent sensed half) must equal the independent captured record.
		var projected SchemaBitWriter
		projected.WriteBit(false)
		projected.WriteBit(true)
		projected.WriteBit(false)
		for r.Position < bits {
			projected.WriteBit(r.bit())
		}
		if r.err != nil || projected.BitLen() != 35 || !bytes.Equal(projected.Bytes(), native) {
			t.Fatalf("native %d squad%d: got%x want%x (%v)", tc.frame, tc.squad, projected.Bytes(), native, r.err)
		}
	}
}

func TestSquadRoutingOptionalBoundsAndJSON(t *testing.T) {
	t.Parallel()
	minusOne, zero, max12, max13 := int32(-1), int32(0), int32(62), int32(30)
	for _, tc := range []struct {
		name             string
		field12, field13 *int32
		bits             int
	}{
		{"omitted", nil, nil, 79},
		{"explicit-zero", &zero, &zero, 90},
		{"detached", &minusOne, &minusOne, 90},
		{"maximum", &max12, &max13, 90},
		{"selector-only", &zero, nil, 85},
		{"attachment-only", nil, &minusOne, 84},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := SensorInitialState{Squad: &SquadInitialState{AIObjective: StorySensorKey{1, 3, 0}, Unknown68: tc.field12, ObjectiveAttachment: tc.field13}}
			encoded, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var restored SensorInitialState
			if err := json.Unmarshal(encoded, &restored); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(restored, state) {
				t.Fatal("optional values changed", string(encoded))
			}
			data, bits, err := encodeSensorInitial(squadRoutingDefinition(), restored)
			if err != nil || bits != tc.bits {
				t.Fatal(bits, err)
			}
			r := newBubbleReader(data)
			r.Position = 63 // reset/auth + field0 ref + absent fields1..5
			if r.u(6) != 0 {
				t.Fatal("fields6..11 changed")
			}
			for i, want := range []*int32{tc.field12, tc.field13} {
				if r.bit() != (want != nil) {
					t.Fatal("presence", i)
				}
				if want != nil && int32(r.u(6-i))-1 != *want {
					t.Fatal("biased value", i)
				}
			}
			if r.bit() || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != bits {
				t.Fatal("tail", r.Position, bits, r.err)
			}
		})
	}
	for _, pair := range [][2]int32{{-2, 0}, {63, 0}, {0, -2}, {0, 31}} {
		state := SensorInitialState{Squad: &SquadInitialState{AIObjective: StorySensorKey{1, 3, 0}, Unknown68: &pair[0], ObjectiveAttachment: &pair[1]}}
		if _, _, err := encodeSensorInitial(squadRoutingDefinition(), state); err == nil {
			t.Fatal("out-of-range routing accepted", pair)
		}
	}
}

func TestSepiksBossRoutingPackageJoin(t *testing.T) {
	t.Parallel()
	// Reviewed normalized package metadata, not a retail Sepiks authority.
	path, err := resolveRepoRelativePath("progress_logs/2026-09-20-sepiks-ai-routing.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		Configs []struct {
			Tag  string `json:"tag"`
			Rows []struct {
				Index    int `json:"index"`
				Selector int `json:"selector"`
				Sets     []struct {
					Reference string `json:"reference"`
					Area      struct {
						Name string `json:"name"`
						Slot int    `json:"slot"`
					} `json:"area"`
				} `json:"firing_area_sets"`
			} `json:"policy_rows"`
		} `json:"ai_configs"`
		Pair []int `json:"candidate_boss_pair"`
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(receipt.Pair, []int{3, 6}) {
		t.Fatal("candidate pair changed")
	}
	for _, config := range receipt.Configs {
		if config.Tag != "80cb93a5" {
			continue
		}
		for _, row := range config.Rows {
			if row.Index != 6 {
				continue
			}
			if row.Selector != 3 || len(row.Sets) != 1 || row.Sets[0].Reference != "fe8501fa:42:102" || row.Sets[0].Area.Name != "fa_bossbattle_boss01" || row.Sets[0].Area.Slot != 59 {
				t.Fatal("authored boss-area join changed", row)
			}
			return
		}
	}
	t.Fatal("authored Sepiks policy row6 missing")
}
