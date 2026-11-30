package bap

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCharacterEffectiveRankMatchesHardware(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("v2/testdata/research/ps3/analysis/20261015-sleeper/character-effective-rank.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Samples []struct {
			Source string    `json:"source"`
			Frame  int       `json:"frame_order"`
			Bits   [4]string `json:"build_bits_hex"`
		} `json:"samples"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Samples) != 12 {
		t.Fatalf("missing independent hardware samples: %d", len(fixture.Samples))
	}
	for _, sample := range fixture.Samples {
		var bits [4]uint32
		for field, value := range sample.Bits {
			v, err := strconv.ParseUint(value, 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			bits[field] = uint32(v)
		}
		fractional := math.Float32frombits(bits[1])
		light := int(math.Float32frombits(bits[3]))
		got := characterEffectiveRank(fractional, light)
		if math.Float32bits(got) != bits[2] {
			t.Fatalf("%s frame%d: effective rank %g (%08x), want %08x", sample.Source, sample.Frame, got, math.Float32bits(got), bits[2])
		}
	}
}

func TestCharacterEffectiveRankBoundaryAndFractionalMaximum(t *testing.T) {
	t.Parallel()
	// Continuity at 200/201 is a reconstructed boundary, not a hardware sample.
	for _, tc := range []struct {
		level float32
		light int
		want  float32
	}{
		{39, 199, 39.8},
		{39, 200, 40},
		{39, 201, 40.1},
		{40.125, 201, 40.125},
		{18.75, 98, 19.6},
		{18.75, 92, 18.75},
		{40, 260, 46},
		{40, 300, 50},
	} {
		if got := characterEffectiveRank(tc.level, tc.light); got != tc.want {
			t.Fatalf("level%g Light%d: rank%g, want%g", tc.level, tc.light, got, tc.want)
		}
	}
}

func TestStoredWorldMetadataProjectsLightRank(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture("guardian-ack-2")
	if err != nil || !ok {
		t.Fatal("missing initial hardware fixture", err)
	}
	var body []byte
	for _, parent := range fixture.List.Parents {
		for _, child := range parent.Children {
			if child.Token == BAP7BTokenCharacterState {
				body = child.Body
			}
		}
	}
	out, err := projectStoredWorldMetadata(body, db.Character{Level: 40, Light: 300}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(out)
	roots, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = roots[3].Start + 1
	build, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, want := range map[int]float32{1: 40, 2: 50, 3: 300} {
		if !build[field].Present {
			t.Fatalf("missing build field%d", field)
		}
		got := math.Float32frombits(uint32(readMSBUintBits(out, build[field].Start+1, 32)))
		if got != want {
			t.Fatalf("build field%d=%g, want%g", field, got, want)
		}
	}
}

func TestMissionProgressionWorldPreservesLightRank(t *testing.T) {
	t.Parallel()
	values := make([][3]int32, 127)
	d, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	values[d.Slot][0] = 5230
	body, err := buildMissionProgressionWorldBody(db.Character{Level: 3, Light: 300}, values, false)
	if err != nil {
		t.Fatal(err)
	}
	fractional, effective, fraction := missionWorldLevels(t, body, false)
	if fractional != float32(3.046) || effective != 50 || fraction != float32(.046) {
		t.Fatalf("XP update changed Light rank: level%g rank%g fraction%g", fractional, effective, fraction)
	}
}
