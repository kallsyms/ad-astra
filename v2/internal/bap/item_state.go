package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// RuntimeItemState is the complete 80801732 value. Metadata's semantics are not
// yet established; retain it explicitly rather than borrowing another item row.
type RuntimeItemState struct {
	Key           uint64 `json:"key"`
	Metadata      uint64 `json:"metadata"`
	MetadataState uint8  `json:"metadataState"`
	// RawKind is this child's compact installed kind; selected references carry
	// a separate copy. The qualified control is native tooltip presentation.
	RawKind                 uint16                 `json:"rawKind"`
	Talents                 investment.TalentState `json:"talents"`
	UpgradeMaterialSetIndex byte                   `json:"materialVariant"` // Selects an installed talent-upgrade material-requirement set.
	// ValueSelectors copies the installed value-selector/default table into root5.
	// The received-vector consumer is unknown; these are not objective-definition IDs.
	ValueSelectors [8]int16 `json:"objectiveSelectors"`
	Objectives     [8]int32 `json:"objectives"`
}

func DecodeRuntimeItemState(body []byte) (RuntimeItemState, error) {
	r := newBubbleReader(body)
	s, err := readRuntimeItemState(r)
	if err != nil {
		return s, err
	}
	return s, storyPadding(r, len(body))
}

func readRuntimeItemState(r *bubbleReader) (RuntimeItemState, error) {
	var s RuntimeItemState
	present := func() {
		if !r.bit() && r.err == nil {
			r.err = fmt.Errorf("runtime item is a sparse delta")
		}
	}
	optional := func(n int) uint64 { present(); return r.u(n) }
	s.Key = optional(64)
	present()
	s.Metadata = r.u(64)
	s.MetadataState = uint8(r.u(2))
	present()
	s.Talents.ItemLevel = int(int32(uint32(optional(32)) ^ 0x80000000))
	s.Talents.RequiredLevel = int(int32(uint32(optional(32)) ^ 0x80000000))
	s.Talents.QualityLevel = int(int16(uint16(optional(16)) ^ 0x8000))
	s.RawKind = uint16(optional(16))
	present()
	present()
	for i := range s.Talents.XP {
		s.Talents.XP[i] = int32(uint32(optional(32)) ^ 0x80000000)
	}
	s.Talents.Progression = int(int16(uint16(optional(16)) ^ 0x8000))
	present()
	for i := range s.Talents.Abilities {
		for j := range s.Talents.Abilities[i] {
			s.Talents.Abilities[i][j] = int8(uint8(r.u(8)) ^ 0x80)
		}
	}
	s.Talents.Grid = int(int16(uint16(optional(16)) ^ 0x8000))
	present()
	for i := range s.Talents.Nodes {
		s.Talents.Nodes[i] = byte(r.u(8))
	}
	present()
	for i := range s.Talents.Rolls {
		s.Talents.Rolls[i] = byte(r.u(8))
	}
	s.UpgradeMaterialSetIndex = byte(optional(8))
	present()
	for i := range s.ValueSelectors {
		s.ValueSelectors[i] = int16(uint16(r.u(16)) ^ 0x8000)
	}
	present()
	for i := range s.Objectives {
		s.Objectives[i] = int32(uint32(r.u(32)) ^ 0x80000000)
	}
	return s, r.err
}

func BuildRuntimeItemState(s RuntimeItemState) []byte {
	var w SchemaBitWriter
	s.write(&w)
	return w.Bytes()
}

func (s RuntimeItemState) write(w *SchemaBitWriter) {
	optional := func(v uint64, n int) { w.WriteBit(true); w.WriteUint(v, n) }
	optional(s.Key, 64)
	w.WriteBit(true)
	w.WriteUint(s.Metadata, 64)
	w.WriteUint(uint64(s.MetadataState), 2)
	w.WriteBit(true)
	optional(uint64(uint32(s.Talents.ItemLevel)^0x80000000), 32)
	optional(uint64(uint32(s.Talents.RequiredLevel)^0x80000000), 32)
	optional(uint64(uint16(s.Talents.QualityLevel)^0x8000), 16)
	optional(uint64(s.RawKind), 16)
	s.writeTalents(w)
	w.WriteBit(true)
	for _, v := range s.ValueSelectors {
		w.WriteUint(uint64(uint16(v)^0x8000), 16)
	}
	w.WriteBit(true)
	for _, v := range s.Objectives {
		w.WriteUint(uint64(uint32(v)^0x80000000), 32)
	}
}

func (s RuntimeItemState) writeTalents(w *SchemaBitWriter) {
	optional := func(v uint64, n int) { w.WriteBit(true); w.WriteUint(v, n) }
	w.WriteBit(true)
	w.WriteBit(true)
	for _, v := range s.Talents.XP {
		optional(uint64(uint32(v)^0x80000000), 32)
	}
	optional(uint64(uint16(s.Talents.Progression)^0x8000), 16)
	w.WriteBit(true)
	for _, a := range s.Talents.Abilities {
		for _, v := range a {
			w.WriteUint(uint64(uint8(v)^0x80), 8)
		}
	}
	optional(uint64(uint16(s.Talents.Grid)^0x8000), 16)
	w.WriteBit(true)
	for _, v := range s.Talents.Nodes {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteBit(true)
	for _, v := range s.Talents.Rolls {
		w.WriteUint(uint64(v), 8)
	}
	optional(uint64(s.UpgradeMaterialSetIndex), 8)
}
