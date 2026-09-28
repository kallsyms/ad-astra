package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// CharacterActivityGlobals retains the twelve common script inputs without
// inventing backend progression predicates. Four hashes track progression in
// hardware runs, but their exact quest/unlock conditions remain unresolved.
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

// CharacterActivityGlobalInputs reads only explicit per-character assignments.
// No destination, level or another character's captured progress implies one.
// The complete native global snapshot replaces the prior map (001da7b0), so
// omitted inputs cannot retain another activity's old authoritative entries.
func CharacterActivityGlobalInputs(ctx context.Context, store *db.Store, characterID string) (CharacterActivityGlobals, error) {
	var out CharacterActivityGlobals
	progression := characterProgressionMap(ctx, store, characterID)
	fields := []struct {
		key string
		dst **bool
	}{
		{"activity_global_13bde3ae", &out.Unknown13BDE3AE}, {"activity_global_13bde3af", &out.Unknown13BDE3AF}, {"activity_global_13bde3ac", &out.Unknown13BDE3AC},
		{"activity_global_78c87fdd", &out.Unknown78C87FDD}, {"activity_global_cad58de0", &out.UnknownCAD58DE0}, {"activity_global_cad58de3", &out.UnknownCAD58DE3},
		{"activity_global_4bf49688", &out.Unknown4BF49688}, {"activity_global_d97716a8", &out.UnknownD97716A8},
		{"activity_global_42cf25b4", &out.Unknown42CF25B4}, {"activity_global_039c3505", &out.Unknown039C3505}, {"activity_global_8d2661a5", &out.Unknown8D2661A5}, {"activity_global_3f6557c9", &out.Unknown3F6557C9},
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
	return out, nil
}
