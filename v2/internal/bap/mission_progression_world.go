package bap

import (
	"context"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Mission XP updates investment progressions and the separate gameplay card
// cache. Native June16 main3165/5331/5340 publish root3 fractional levels and
// root4's fraction beside those awards. Do not refresh unrelated equipment,
// identity, Light, or appearance merely because XP changed.
func buildMissionProgressionWorldBody(c db.Character, values [][3]int32, publishInteger bool) ([]byte, error) {
	if c.Level < 1 || c.Level > 40 {
		return nil, fmt.Errorf("invalid mission progression level %d", c.Level)
	}
	fraction := storedLevelFraction(values)
	var w SchemaBitWriter
	for range 3 {
		w.WriteBit(false)
	}
	w.WriteBit(true)           // root3: character build.
	w.WriteBit(publishInteger) // Native updates this field only when rank changes.
	if publishInteger {
		w.WriteUint(uint64(uint32(c.Level)^0x80000000), 32)
	}
	fractionalLevel := float32(c.Level) + fraction
	for _, value := range []float32{fractionalLevel, characterEffectiveRank(fractionalLevel, c.Light)} {
		w.WriteBit(true)
		w.WriteUint(uint64(math.Float32bits(value)), 32)
	}
	for range 13 {
		w.WriteBit(false)
	}
	w.WriteBit(true) // root4: cached display; only fractional progress.
	w.WriteBit(true)
	w.WriteUint(uint64(math.Float32bits(fraction)), 32)
	w.WriteBit(false) // Grimoire unchanged.
	w.WriteBit(false) // Emblem unchanged.
	return w.Bytes(), nil
}

// Append current persisted state on retries too: a durable award can precede
// a failed publication, and an old receipt must never restore an older level.
func (s *Session) appendMissionProgressionWorld(ctx context.Context, cid string, list *ResourceList) error {
	if s.role != "main" || s.server == nil || s.server.Store == nil {
		return fmt.Errorf("mission progression requires owned main state")
	}
	selected, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	if selected != cid {
		return fmt.Errorf("mission progression character mismatch")
	}
	c, err := s.server.Store.Character(ctx, cid)
	if err != nil {
		return err
	}
	values, _, err := loadCharacterProgressions(ctx, s.server.Store, c)
	if err != nil {
		return err
	}
	account, _, err := s.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	parentKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	characterKey, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		return err
	}
	previous, known := s.publishedMissionLevel(missionWorldLevelKey{parentKey, characterKey})
	if !known {
		return fmt.Errorf("mission progression world level baseline unavailable")
	}
	body, err := buildMissionProgressionWorldBody(c, values, previous != c.Level)
	if err != nil {
		return err
	}
	list.Parents = append(list.Parents, ResourceParent{Type: ResourceParentWorld, Key: parentKey,
		Sequence: s.nextResourceSeqForParent(ctx, ResourceParentWorld, parentKey, 1),
		Children: []ResourceChild{{Token: worldCharacterChecksum(s.activityBuild()), Key: characterKey, Body: body}}})
	return nil
}
