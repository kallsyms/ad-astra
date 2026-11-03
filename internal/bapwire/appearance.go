package bapwire

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// AppearanceBits is the fixed schema 8080181a payload length. The final six
// bits of the last byte are transport padding, not appearance fields.
const AppearanceBits = 234
const AppearanceBytes = (AppearanceBits + 7) / 8

// Appearance holds native PS3 selector values. -1 is the unset selector used
// for channels absent from Bungie's public customization export.
type Appearance struct {
	Face int16
	// HairIndex selects hair or an Exo head attachment.
	HairIndex int8
	// FeatureIndex 0 selects category-17 eyebrow geometry for Human/Masculine
	// Face 584. The installed creator has no legal alternate; this is not a
	// universal part or alternate-index claim.
	FeatureIndex int8
	DecalIndex   int8
	SkinColor    int16
	LipColor     int16
	EyeColor     int16
	// HairColor[0] colors hair or Exo head attachments; other channels remain unverified.
	HairColor [3]int16
	// FeatureColor[0] maps public featureColor. Channel 2 changes eyebrow color
	// in the native roster for Human Face=584/FeatureIndex=0; the visual roles
	// of channels 0/1 remain unverified.
	FeatureColor [3]int16
	DecalColor   int16
	// Personality preserves the public API's opaque value at native +0x1c.
	// Default preview projections omit it; no pose or animation meaning is established.
	Personality uint32
	HelmetMode  uint8
}

func DecodeAppearance(body []byte) (Appearance, error) {
	var appearance Appearance
	if len(body) != AppearanceBytes || body[AppearanceBytes-1]&0x3f != 0 {
		return appearance, fmt.Errorf("invalid 8080181a appearance")
	}
	r := bitstream.NewSchemaBitReader(body)
	appearance = ReadAppearance(func(width int) uint64 {
		value, _ := r.ReadUint(width) // fixed length was checked above
		return value
	})
	return appearance, nil
}

func (a Appearance) Encode() []byte {
	var w bitstream.SchemaBitWriter
	writeSelector := func(value int16) { w.WriteUint(uint64(uint16(int(value)+32768)), 16) }
	writeIndex := func(value int8) { w.WriteUint(uint64(uint8(int(value)+128)), 8) }
	writeSelector(a.Face)
	writeIndex(a.HairIndex)
	writeIndex(a.FeatureIndex)
	writeIndex(a.DecalIndex)
	writeSelector(a.SkinColor)
	writeSelector(a.LipColor)
	writeSelector(a.EyeColor)
	for _, value := range a.HairColor {
		writeSelector(value)
	}
	for _, value := range a.FeatureColor {
		writeSelector(value)
	}
	writeSelector(a.DecalColor)
	w.WriteUint(uint64(a.Personality), 32)
	w.WriteUint(uint64(a.HelmetMode&3), 2)
	return w.Bytes()
}

// ReadAppearance consumes fields in schema order. The caller retains reader
// error handling, which also lets enclosing schema walkers skip this value.
func ReadAppearance(read func(width int) uint64) Appearance {
	var appearance Appearance
	readSelector := func() int16 { return int16(int(read(16)) - 32768) }
	readIndex := func() int8 { return int8(int(read(8)) - 128) }
	appearance.Face = readSelector()
	appearance.HairIndex = readIndex()
	appearance.FeatureIndex = readIndex()
	appearance.DecalIndex = readIndex()
	appearance.SkinColor = readSelector()
	appearance.LipColor = readSelector()
	appearance.EyeColor = readSelector()
	for i := range appearance.HairColor {
		appearance.HairColor[i] = readSelector()
	}
	for i := range appearance.FeatureColor {
		appearance.FeatureColor[i] = readSelector()
	}
	appearance.DecalColor = readSelector()
	appearance.Personality = uint32(read(32))
	appearance.HelmetMode = uint8(read(2))
	return appearance
}

// ExtractAppearance copies schema bits from an enclosing MSB-first body.
func ExtractAppearance(body []byte, startBit int) ([]byte, error) {
	if startBit < 0 || len(body)*8-startBit < AppearanceBits {
		return nil, fmt.Errorf("truncated create appearance")
	}
	out := make([]byte, AppearanceBytes)
	for i := range AppearanceBits {
		bitstream.SetBit(out, i, bitstream.BitAt(body, startBit+i))
	}
	return out, nil
}

// WriteAppearance copies only the 234 schema bits, preserving adjacent fields.
func WriteAppearance(body []byte, startBit int, appearance []byte) error {
	if _, err := DecodeAppearance(appearance); err != nil {
		return err
	}
	if startBit < 0 || len(body)*8-startBit < AppearanceBits {
		return fmt.Errorf("truncated appearance destination")
	}
	bitstream.WriteBits(body, startBit, appearance, AppearanceBits)
	return nil
}
