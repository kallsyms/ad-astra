package bap

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const rosterAccountToken = 0xa2ac2c74
const rosterCharacterToken = 0x7d473c17

// ParseCharacterRoster exposes the embedded resources without treating a
// character-list response as an opaque generated completion fixture.
func ParseCharacterRoster(payload []byte) (ResourceList, error) {
	r := newBubbleReader(payload)
	if r.u(16) != StatusOK || r.u(16) != uint64(GeneratedTokenCharacterRoster) || r.u(5) != 3 {
		return ResourceList{}, fmt.Errorf("invalid character roster envelope")
	}
	n := int(r.u(16))
	if len(payload)*8 != (53+n*8+7)/8*8 {
		return ResourceList{}, fmt.Errorf("invalid character roster length")
	}
	body := make([]byte, n)
	for i := range body {
		body[i] = byte(r.u(8))
	}
	if r.u(3) != 0 || r.err != nil {
		return ResourceList{}, fmt.Errorf("invalid character roster padding")
	}
	return ParseResourceListPayload(body)
}

// 0x00ce carries a type-3 resource list after a five-bit discriminator and
// sixteen-bit byte count. Its account row (80801951) enumerates the roster;
// each character card is a separate 80801954 row. Neither count nor membership
// may be inherited from an activity or character-creation capture.
func BuildCharacterRoster(account db.Account, characters []db.Character, sequence uint32, items ...db.Item) ([]byte, error) {
	return characterRosterForBuild(account, characters, sequence, bapwire.ClientBuildPS3, items...)
}
func characterRosterForBuild(account db.Account, characters []db.Character, sequence uint32, build bapwire.ClientBuild, items ...db.Item) ([]byte, error) {
	accountKey, err := strconv.ParseUint(account.ParentKeyHex, 16, 64)
	if err != nil {
		return nil, fmt.Errorf("roster account key: %w", err)
	}
	var keys []uint64
	var cards []ResourceChild
	seen := make(map[uint64]bool)
	for _, c := range characters {
		if c.AccountID != account.ID {
			continue
		}
		key, err := strconv.ParseUint(c.RuntimeKeyHex, 16, 64)
		if err != nil || key == 0 || seen[key] {
			return nil, fmt.Errorf("invalid or duplicate roster character key %q", c.RuntimeKeyHex)
		}
		seen[key] = true
		token := uint32(rosterCharacterToken)
		if build == bapwire.ClientBuildOrbis56578 {
			token = orbisRosterCharacterChecksum
		}
		body, err := buildRosterCardForBuild(c, key, build, items...)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
		cards = append(cards, ResourceChild{Token: token, Key: key, Body: body})
	}
	if len(keys) > 10 { // 80804621 -> 80804787 capacity, count width four.
		return nil, fmt.Errorf("roster exceeds ten-character wire capacity")
	}
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteUint(accountKey, 64)
	w.WriteBit(true)
	w.WriteUint(uint64(len(keys)), 4)
	for _, key := range keys {
		w.WriteUint(key, 64)
	}
	// Account counters: explicitly initialize the fixed arrays to zero.
	if build == bapwire.ClientBuildOrbis56578 {
		w.WriteUint(0, 2) // Both account counter vectors absent in the 56578 minimal roster.
	} else {
		w.WriteBit(true)
		for i := 0; i < 27; i++ {
			w.WriteUint(0x8000, 16)
		}
		w.WriteBit(true)
		for i := 0; i < 5; i++ {
			w.WriteUint(0x8000, 16)
		}
	}
	children := append([]ResourceChild{{Token: rosterAccountToken, Key: accountKey, Body: w.Bytes()}}, cards...)
	resource, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentRoster, Key: accountKey, Sequence: sequence, Flags: 1, Children: children}}}).MarshalPayload()
	if err != nil {
		return nil, err
	}
	if len(resource) > 65535 {
		return nil, fmt.Errorf("roster resource too large")
	}
	var out SchemaBitWriter
	out.WriteUint(StatusOK, 16)
	out.WriteUint(uint64(GeneratedTokenCharacterRoster), 16)
	out.WriteUint(3, 5)
	out.WriteUint(uint64(len(resource)), 16)
	for _, b := range resource {
		out.WriteUint(uint64(b), 8)
	}
	return out.Bytes(), nil
}

func buildRosterCardForBuild(c db.Character, key uint64, build bapwire.ClientBuild, items ...db.Item) ([]byte, error) {
	race, okRace := investment.ParseRace(c.Race)
	class, okClass := investment.ParseClass(c.Class)
	gender, okGender := investment.ParseGender(c.Gender)
	if !okRace || !okClass || !okGender || c.Level < 1 || c.Level > 40 || c.Light < 0 {
		return nil, fmt.Errorf("invalid roster card values for %s", c.ID)
	}
	var w SchemaBitWriter
	w.WriteBit(true) // 80801954.0: keyed identity.
	w.WriteUint(key, 64)
	w.WriteBit(true) // .1 -> 808017fc: race, gender, class.
	for _, value := range []uint64{uint64(race), uint64(gender), uint64(class)} {
		w.WriteBit(true)
		w.WriteUint(128+value, 8)
	}
	appearance, err := db.CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		return nil, err
	}
	w.WriteBit(appearance != nil) // .2: exact persisted 8080181a customization.
	if appearance != nil {
		for i := range db.CharacterAppearanceBits {
			w.WriteUint(readMSBUintBits(appearance, i, 1), 1)
		}
	}
	w.WriteBit(false) // .3: play-time/history metadata.
	if err := writeVisibleBuild(&w, c, build, items); err != nil {
		return nil, err
	}
	w.WriteBit(false) // .5: optional metadata.
	return w.Bytes(), nil
}

// 80801855 is shared by the character selector and the world character.
func writeVisibleBuild(w *SchemaBitWriter, c db.Character, build bapwire.ClientBuild, items []db.Item) error {
	return writeVisibleBuildWithWeaponStats(w, c, build, items, nil, nil)
}

func writeVisibleBuildWithWeaponStats(w *SchemaBitWriter, c db.Character, build bapwire.ClientBuild, items []db.Item, abilities *worldAbilitySlots, weaponStats map[int][]investment.NativeStat) error {
	w.WriteBit(true) // .4 -> 80801855: visible progression/loadout.
	w.WriteBit(true)
	w.WriteUint(0x80000000+uint64(c.Level), 32)
	for _, value := range []float32{float32(c.Level), characterEffectiveRank(float32(c.Level), c.Light), float32(c.Light)} {
		w.WriteBit(true)
		w.WriteUint(uint64(math.Float32bits(value)), 32)
	}
	for i := 4; i < 16; i++ {
		if i >= 13 && weaponStats != nil {
			w.WriteBit(true)
			if err := writeWeaponStatVector(w, weaponStats[i]); err != nil {
				return err
			}
			continue
		}
		if i == 4 && abilities != nil {
			w.WriteBit(true)
			writeAbilityPatternSlots(w, *abilities)
			continue
		}
		if i == 6 {
			if build == bapwire.ClientBuildOrbis56578 {
				if err := writeOrbisRosterEquipment(w, c, items); err != nil {
					return err
				}
			} else if err := writeRosterEquipment(w, c, items); err != nil {
				return err
			}
			continue
		}
		if i == 9 {
			// A full roster initializes the unused visual selector entries.
			// Absence is a sparse update, not an explicit empty vector.
			w.WriteBit(true)
			for range 16 {
				w.WriteBit(true)
				w.WriteUint(0x7fff, 16)
			}
			continue
		}
		if i != 12 {
			w.WriteBit(false) // No replayed equipment or unlocks.
			continue
		}
		// 80804703: sixteen 808017e3 stat-id/value pairs. The selector
		// reads cached stat ID 0 for Light; the
		// floating-point progression field above is insufficient.
		w.WriteBit(true)
		for slot := 0; slot < 16; slot++ {
			stat, value := int64(-1), int64(0)
			if slot == 0 {
				stat, value = 0, int64(c.Light)
			}
			w.WriteBit(true)
			w.WriteUint(uint64(128+stat), 8)
			w.WriteBit(true)
			w.WriteUint(uint64(0x80000000+value), 32)
		}
	}
	return nil
}

func (s *Session) characterRosterMessage(ctx context.Context, responseContext uint32) (outboundMessage, error) {
	account, characters, err := s.rosterDatabaseState(ctx)
	if err != nil {
		return outboundMessage{}, err
	}
	items, err := s.server.Store.ListItems(ctx)
	if err != nil {
		return outboundMessage{}, err
	}
	payload, err := characterRosterForBuild(account, characters, 0, s.server.clientBuild, items...)
	if err != nil {
		return outboundMessage{}, err
	}
	return outboundEncryptedMessage(MsgGeneratedResponse, responseContext, payload), nil
}

func (s *Session) rosterDatabaseState(ctx context.Context) (db.Account, []db.Character, error) {
	if s.server == nil || s.server.Store == nil {
		return db.Account{}, nil, fmt.Errorf("character roster requires a database")
	}
	account, err := s.server.Store.CurrentAccount(ctx)
	if err != nil {
		return db.Account{}, nil, err
	}
	view, err := s.server.Store.WithAccount(ctx, account.ID)
	if err != nil {
		return db.Account{}, nil, err
	}
	characters, err := view.ListCharacters(ctx)
	if err != nil {
		return db.Account{}, nil, err
	}
	return account, characters, nil
}
