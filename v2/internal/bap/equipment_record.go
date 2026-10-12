package bap

import (
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// equipmentRecord is native 8080183c, shared by selector preview and gameplay.
// Callers choose ownership policy, default vehicle previews and dye clearing.
type equipmentRecord struct {
	key                        uint64
	kind, pattern, arrangement int
	dyes                       []db.ItemDye
}

func equipmentRecordForItem(item db.Item, items []db.Item, class string) (equipmentRecord, error) {
	key, err := parseHexUint64(item.RuntimeKeyHex)
	if err != nil || key == 0 || item.RawBAPKind < 0x8000 || item.RawBAPKind > 0xffff {
		return equipmentRecord{}, fmt.Errorf("invalid equipment %q", item.RuntimeKeyHex)
	}
	record := equipmentRecord{key: key, kind: item.RawBAPKind, pattern: -1, arrangement: -1, dyes: resolvedEquipmentDyes(item, items)}
	if definition, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind)); ok && definition.Visual != nil {
		record.pattern = definition.Visual.WeaponPattern
		record.arrangement = definition.Visual.ArrangementForClass(class)
		if pattern, installed := investment.InstalledGhostWeaponPattern(uint16(item.RawBAPKind), definition.Hash); installed {
			if item.PublicHash != 0 && item.PublicHash != int64(definition.Hash) {
				return equipmentRecord{}, fmt.Errorf("conflicting installed Ghost identity %04x/%x", item.RawBAPKind, item.PublicHash)
			}
			record.pattern = pattern
		}
		if definition.BucketHash == investment.BucketHashes["ghost"] && record.pattern >= investment.InstalledGhostPatternCount {
			return equipmentRecord{}, fmt.Errorf("unsupported installed Ghost pattern %04x/%d", item.RawBAPKind, record.pattern)
		}
	}
	if record.pattern < -1 || record.pattern > 32767 || record.arrangement < -1 || record.arrangement > 32767 {
		return equipmentRecord{}, fmt.Errorf("invalid equipment visual indices %04x", item.RawBAPKind)
	}
	return record, nil
}
func (record equipmentRecord) write(w *SchemaBitWriter) {
	w.WriteBit(true)
	w.WriteUint(record.key, 64)
	for _, value := range []int{record.kind, 0x8000 + record.pattern, 0x8000 + record.arrangement} {
		w.WriteBit(true)
		w.WriteUint(uint64(value), 16)
	}
	// 80801069 metadata: empty definition hash and biased zero. Their native
	// purpose remains unknown; these fields initialize both preview and gameplay.
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(EmptyDefinitionHash, 32)
	w.WriteBit(true)
	w.WriteUint(0x80000000, 32)
	writeEquipmentDyes(w, record.dyes)
}
