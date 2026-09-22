package bapwire

import (
	"bytes"
	"testing"
)

func TestAppearancePreservesSelectorChannels(t *testing.T) {
	original := Appearance{
		Face: -32768, HairIndex: 127, FeatureIndex: -1, DecalIndex: -128,
		SkinColor: -1, LipColor: 12, EyeColor: 32767,
		HairColor: [3]int16{4, -1, -123}, FeatureColor: [3]int16{-1, 54, -32768},
		DecalColor: 3, Personality: 0x81234567, HelmetMode: 3,
	}
	wire := original.Encode()
	if len(wire) != AppearanceBytes || wire[len(wire)-1]&0x3f != 0 {
		t.Fatalf("invalid encoded length or padding: %x", wire)
	}
	decoded, err := DecodeAppearance(wire)
	if err != nil || decoded != original {
		t.Fatalf("decoded = %+v, %v; want %+v", decoded, err, original)
	}
}

func TestAppearanceExtractionAndHelmetIsolation(t *testing.T) {
	value := Appearance{Face: -1, HairColor: [3]int16{3, -1, -1}, HelmetMode: 1}
	wire := value.Encode()
	body := bytes.Repeat([]byte{0xff}, 40)
	if err := WriteAppearance(body, 27, wire); err != nil {
		t.Fatal(err)
	}
	extracted, err := ExtractAppearance(body, 27)
	if err != nil || !bytes.Equal(extracted, wire) {
		t.Fatalf("extracted = %x, %v; want %x", extracted, err, wire)
	}
	value.HelmetMode = 2
	updated := value.Encode()
	if !bytes.Equal(wire[:29], updated[:29]) || wire[29]^updated[29] != 0xc0 {
		t.Fatalf("helmet changed unrelated appearance bits: %x -> %x", wire, updated)
	}
	if err := WriteAppearance(body, len(body)*8-AppearanceBits+1, updated); err == nil {
		t.Fatal("accepted truncated destination")
	}
	if _, err := ExtractAppearance(body, len(body)*8-AppearanceBits+1); err == nil {
		t.Fatal("accepted truncated source")
	}
	invalid := append([]byte(nil), wire...)
	invalid[29] |= 1
	if _, err := DecodeAppearance(invalid); err == nil {
		t.Fatal("accepted nonzero padding")
	}
}
