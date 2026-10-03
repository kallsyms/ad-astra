package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// CharacterActivityGlobals retains the twelve common script inputs. The last
// four are exports of selected-character history, joined through active package
// table 80a60da7 and the investment unlock registry. The first eight have
// source-kind zero and do not belong to selected-character history.
// nil means no owned assignment; explicit false is distinct from omission.
type CharacterActivityGlobals struct {
	Unknown13BDE3AE, Unknown13BDE3AF, Unknown13BDE3AC                  *bool
	Unknown78C87FDD, UnknownCAD58DE0, UnknownCAD58DE3                  *bool
	Unknown4BF49688, UnknownD97716A8                                   *bool
	Unknown42CF25B4, Unknown039C3505, Unknown8D2661A5, Unknown3F6557C9 *bool
}

func (s CharacterActivityGlobals) Variables() []ActivityVariable {
	fields := []struct {
		key   uint32
		value *bool
	}{
		{0x13bde3ae, s.Unknown13BDE3AE}, {0x13bde3af, s.Unknown13BDE3AF}, {0x13bde3ac, s.Unknown13BDE3AC},
		{0x78c87fdd, s.Unknown78C87FDD}, {0xcad58de0, s.UnknownCAD58DE0}, {0xcad58de3, s.UnknownCAD58DE3},
		{0x4bf49688, s.Unknown4BF49688}, {0xd97716a8, s.UnknownD97716A8},
		{0x42cf25b4, s.Unknown42CF25B4}, {0x039c3505, s.Unknown039C3505}, {0x8d2661a5, s.Unknown8D2661A5}, {0x3f6557c9, s.Unknown3F6557C9},
	}
	var out []ActivityVariable
	for _, field := range fields {
		if field.value != nil {
			out = append(out, ActivityVariable{Key: field.key, Value: &ActivityVariableValue{Schema: activityVariableBoolean, Boolean: *field.value}})
		}
	}
	return out
}

// CharacterActivityGlobalInputs projects the four character-history exports.
// Separate activity_global_* edits cannot override these persisted flags. The
// other eight still require explicit input until their source is understood.
// Sample at activity admission: June 16 Warmind and July 30 Mars retain their
// prior exports after history changes, then refresh on the next activity. Same
// activity recovery retains core.Globals; shared guests consume the host map.
// The complete native global snapshot replaces the prior map (001da7b0), so
// omitted inputs cannot retain another activity's old authoritative entries.
func CharacterActivityGlobalInputs(ctx context.Context, store *db.Store, characterID string) (CharacterActivityGlobals, error) {
	var out CharacterActivityGlobals
	character, err := store.Character(ctx, characterID)
	if err != nil {
		return out, err
	}
	var progression map[string]any
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		return out, err
	}
	fields := []struct {
		key string
		dst **bool
	}{
		{"activity_global_13bde3ae", &out.Unknown13BDE3AE}, {"activity_global_13bde3af", &out.Unknown13BDE3AF}, {"activity_global_13bde3ac", &out.Unknown13BDE3AC},
		{"activity_global_78c87fdd", &out.Unknown78C87FDD}, {"activity_global_cad58de0", &out.UnknownCAD58DE0}, {"activity_global_cad58de3", &out.UnknownCAD58DE3},
		{"activity_global_4bf49688", &out.Unknown4BF49688}, {"activity_global_d97716a8", &out.UnknownD97716A8},
	}
	for _, field := range fields {
		raw, present := progression[field.key]
		if !present {
			continue
		}
		value, ok := raw.(bool)
		if !ok {
			return out, fmt.Errorf("character global %s must be boolean", field.key)
		}
		*field.dst = &value
	}
	history, err := loadCharacterHistory(ctx, store, character)
	if err != nil {
		return out, err
	}
	// 80a60da7 entries 80801739 pair script keys with runtime IDs 09cb..09ce.
	// Resolve their public unlock hashes through the same active source registry
	// as investment resources instead of duplicating selected-history indices.
	exports := []struct {
		unlock uint32
		dst    **bool
	}{
		{0x3241576f, &out.Unknown42CF25B4},
		{0xfaea536a, &out.Unknown039C3505},
		{0xe935c14e, &out.Unknown8D2661A5},
		{0x26d484f0, &out.Unknown3F6557C9},
	}
	for _, export := range exports {
		definition, ok := investment.DefinitionByPublicHash(export.unlock)
		if !ok {
			return out, fmt.Errorf("activity global unlock %08x missing from investment registry", export.unlock)
		}
		// c5be38/c5be74 require native enum 2, encoded as the biased wire value 3.
		// Unknown/false and the other representable enum are all false.
		value := history[definition.SourceSlot] == investment.HistoryTrue
		*export.dst = &value
	}
	return out, nil
}
