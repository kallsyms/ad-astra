package bap

import (
	"fmt"
	"math"
)

// HolderSensorState is8080065c. Native+08 selects a filter; when that
// reference is null,00c11ef0 iterates the tagged target collection at+10.
// An absent collection selects no targets. The sensed8080048a tail is absent.
// With a null filter, the player collection/absent/player collection contrast
// reverses one owned Abyss player's Shielded label; damage is not tested.
type HolderSensorState struct {
	Unknown00 bool
	Unknown04 int32
	Filter    SensorReference
	Targets   HolderTargets
}

// HolderTargets is the native entity-collection union, separate from a
// family33 filter. Add variants only after decoding their iterator semantics.
type HolderTargets interface {
	writeHolderTargets(*SchemaBitWriter) error
}

// AllPlayerHolderTargets selects80800c8f's player collection with the empty
// selector80800e32. Native00c742d0 enumerates the20 participant slots;
// 00c73b1c/00c73a70 resolve their live entities, skipping missing avatars.
type AllPlayerHolderTargets struct{}

func (AllPlayerHolderTargets) writeHolderTargets(w *SchemaBitWriter) error {
	w.WriteUint(0x80800c8f, 32)
	w.WriteBit(true)
	w.WriteUint(0x80800e32, 32)
	return nil
}

func (s HolderSensorState) record(reset bool) (initialSensorRecord, error) {
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.Unknown00)
	w.WriteUint(uint64(uint32(s.Unknown04)^0x80000000), 32)
	if err := s.Filter.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteBit(s.Targets != nil)
	if s.Targets != nil {
		if err := s.Targets.writeHolderTargets(&w); err != nil {
			return initialSensorRecord{}, err
		}
	}
	w.WriteBit(false)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// TriggerGroupState is8080040e: a source reference and native+08 enum.
// Authored trigger-group names establish routing, not the enum's full meaning.
type TriggerGroupState struct {
	Source    SensorReference
	Unknown08 int8
}

func (s TriggerGroupState) record(reset bool) (initialSensorRecord, error) {
	if s.Unknown08 < -1 || s.Unknown08 > 2 {
		return initialSensorRecord{}, fmt.Errorf("trigger group enum outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	if err := s.Source.write(&w); err != nil {
		return initialSensorRecord{}, err
	}
	w.WriteUint(uint64(s.Unknown08+1), 2)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// ObjectFilterState is80800750, a capacity8 vector of tagged predicates.
// ActorFilterPredicate is its8080091d variant, used by the authored Ghost light.
type ObjectFilterState struct{ Predicates []ObjectFilterPredicate }
type ObjectFilterPredicate interface{ writeFilter(*SchemaBitWriter) error }

// Filter operations build an ordered set of entity IDs. Native002867f4
// includes on0 and removes on1; an exclusion does not enumerate a complement.
type ObjectFilterOperation int8

const (
	ObjectFilterInclude ObjectFilterOperation = iota
	ObjectFilterExclude
)

func writeObjectFilterHeader(w *SchemaBitWriter, schema uint32, operation ObjectFilterOperation) error {
	if operation != ObjectFilterInclude && operation != ObjectFilterExclude {
		return fmt.Errorf("unsupported object filter operation")
	}
	w.WriteUint(uint64(schema), 32)
	w.WriteUint(uint64(operation+1), 2)
	return nil
}

// PlayerFilterPredicate (808008f2) enumerates the player entity list through
// native002868d8. It is distinct from8080091d, which resolves an AI actor.
// In the qualified Lair Hash-seeded external filter, PlayerInclude0 keeps
// Deploy Ghost visible; PlayerExclude1 removes it and restoring0 returns it.
// This validates that ordered-set consumer, not every predicate or permission.
type PlayerFilterPredicate struct{ Operation ObjectFilterOperation }

func (p PlayerFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	return writeObjectFilterHeader(w, 0x808008f2, p.Operation)
}

// PlayerSensorReferenceFilterPredicate (808005f2) resolves one family12
// player controller through00210a20/002106c0, then obtains its unit through
// controller+130 and00158b20. Native00286a28 returns no entity for an unresolved
// player. It does not enumerate all players or test an attached effect.
type PlayerSensorReferenceFilterPredicate struct {
	Operation ObjectFilterOperation
	Player    SensorReference
}

func (p PlayerSensorReferenceFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if p.Player.Family != 12 || p.Player.Index < 0 || p.Player.Registry == EmptyDefinitionHash {
		return fmt.Errorf("player filter requires an allocated family12 reference")
	}
	if err := writeObjectFilterHeader(w, 0x808005f2, p.Operation); err != nil {
		return err
	}
	return p.Player.write(w)
}

// PlayerEffectFilterPredicate (80800623) enumerates attached player components
// through interface808027dc. Native00581308 passes Identifier to00291dc0;
// implementation004a0cb4 compares it to the8080255d definition's +54 field.
// This tests attachment, not an independently enabled/active state.
// With a fixed Exclude predicate, Identifier 0/e40065e2/0 reverses one owned
// Abyss player's Shielded label. Zero is absent from that complete stream.
// With Identifier e40065e2 fixed, Include/Exclude/Include reverses that label
// for the same recipient; this does not cover other predicates or a shared enum.
type PlayerEffectFilterPredicate struct {
	Operation  ObjectFilterOperation
	Identifier uint32
}

func (p PlayerEffectFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if err := writeObjectFilterHeader(w, 0x80800623, p.Operation); err != nil {
		return err
	}
	w.WriteUint(uint64(p.Identifier), 32)
	return nil
}

// VolumeFilterPredicate (8080046e) uses native 00286d48. Include adds cached
// occupants only when Inside is true; Exclude removes existing candidates
// whose cached membership equals Inside. An unresolved reference is a no-op.
// The resolved volume needs its own physical/contact initialization; coordinates
// alone do not establish membership. Include players before excluding Outside
// to restrict a player set; including occupants can also admit non-player entities.
type VolumeFilterPredicate struct {
	Operation ObjectFilterOperation
	Inside    bool
	Volume    SensorReference
}

func (p VolumeFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if err := writeObjectFilterHeader(w, 0x8080046e, p.Operation); err != nil {
		return err
	}
	w.WriteBit(p.Inside)
	return p.Volume.write(w)
}

type ActorFilterPredicate struct {
	Unknown00 int8
	Actor     SensorReference
}

// HashFilterPredicate matches an entity's counted identifiers through native
// 0028696c→00158110→00158358. In the qualified Lair console, Hash 0 removes the
// prompt with the held list [1c450a3d]; it is not a general null or wildcard.
// See notes/mission-player-interaction-state.md for the scoped result.
type HashFilterPredicate struct {
	Unknown00 int8
	Hash      uint32
}

func (p ActorFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if p.Unknown00 < -1 || p.Unknown00 > 2 {
		return fmt.Errorf("object filter enum outside native bounds")
	}
	w.WriteUint(0x8080091d, 32)
	w.WriteUint(uint64(p.Unknown00+1), 2)
	return p.Actor.write(w)
}
func (p HashFilterPredicate) writeFilter(w *SchemaBitWriter) error {
	if p.Unknown00 < -1 || p.Unknown00 > 2 {
		return fmt.Errorf("object filter enum outside native bounds")
	}
	w.WriteUint(0x80800952, 32)
	w.WriteUint(uint64(p.Unknown00+1), 2)
	w.WriteUint(uint64(p.Hash), 32)
	return nil
}
func (s ObjectFilterState) record(reset bool) (initialSensorRecord, error) {
	if len(s.Predicates) > 8 {
		return initialSensorRecord{}, fmt.Errorf("object filter capacity")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Predicates)), 4)
	for _, predicate := range s.Predicates {
		w.WriteBit(predicate != nil)
		if predicate != nil {
			if err := predicate.writeFilter(&w); err != nil {
				return initialSensorRecord{}, err
			}
		}
	}
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

// HardWipeState is808004a4. Boolean0 enables restricted respawn when Current's
// map equals ActivityLifetimeState.MapBubble (native00391574/00395388). Boolean1
// and the standalone enum retain their offset names pending consumer proof.
// The embedded80800ab3 timer is independent of that restriction predicate.
type HardWipeState struct {
	// RespawnRestricted also toggles the living HUD skull in a matched-map Lair
	// trial. Death and timer effects were not isolated by that contrast.
	// Evidence: progress_logs/2026-10-26-visual-semantics/actors/restriction-hud-result.md.
	RespawnRestricted bool
	Unknown01         bool
	Unknown02         int8
	Timer             ActivityTimerState
}

func (s HardWipeState) record(reset bool) (initialSensorRecord, error) {
	if s.Unknown02 < -1 || s.Unknown02 > 2 {
		return initialSensorRecord{}, fmt.Errorf("hard wipe enum outside native bounds")
	}
	var w SchemaBitWriter
	w.WriteBit(reset)
	w.WriteBit(true)
	w.WriteBit(s.RespawnRestricted)
	w.WriteBit(s.Unknown01)
	w.WriteUint(uint64(s.Unknown02+1), 2)
	s.Timer.writeCore(&w)
	return initialSensorRecord{w.Bytes(), w.BitLen()}, nil
}

func (s HardWipeState) withRespawnRestriction(restricted bool) HardWipeState {
	s.RespawnRestricted = restricted
	return s
}

func readHardWipeRecord(record initialSensorRecord) (HardWipeState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		return HardWipeState{}, fmt.Errorf("hard wipe authority absent")
	}
	s := HardWipeState{RespawnRestricted: r.bit(), Unknown01: r.bit(), Unknown02: int8(r.u(2)) - 1}
	s.Timer.Running = r.bit()
	s.Timer.MinElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Timer.MaxElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Timer.ElapsedTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Timer.RemainingTicks = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Timer.SampleTick = int32(uint32(r.u(32)) ^ 0x80000000)
	s.Timer.Rate = math.Float32frombits(uint32(r.u(32)))
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return s, fmt.Errorf("invalid hard wipe authority extent")
	}
	return s, nil
}
