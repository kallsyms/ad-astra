package bap

import (
	"math"
	"testing"
)

func TestActivityResultUnknownFloatPreservesBits(t *testing.T) {
	t.Parallel()
	for _, bits := range []uint32{0x7f800000, 0xff800000, 0x7fc01234, 0x80000000} {
		body, err := (ActivityResultIncident{Unknown5C: math.Float32frombits(bits)}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeActivityResultIncident(body)
		if err != nil || math.Float32bits(decoded.Unknown5C) != bits {
			t.Fatalf("unknown native float lost bit pattern%08x: %v", bits, err)
		}
	}
}

func TestIncidentOptionalArguments(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]uint32{nil, {}, make([]uint32, 25)} {
		body, err := (StoryIncident{Arguments: arguments}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeStoryIncident(body)
		if err != nil || (decoded.Arguments == nil) != (arguments == nil) || len(decoded.Arguments) != len(arguments) {
			t.Fatalf("argument presence/capacity lost: %+v, %v", decoded, err)
		}
	}
	if _, err := (StoryIncident{Arguments: make([]uint32, 26)}).Marshal(); err == nil {
		t.Fatal("accepted arguments beyond native capacity")
	}
}
