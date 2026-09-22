package bap

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func characterIdentity(c db.Character) [3]uint64 {
	race, _ := investment.ParseRace(c.Race)
	gender, _ := investment.ParseGender(c.Gender)
	class, _ := investment.ParseClass(c.Class)
	return [3]uint64{uint64(race), uint64(gender), uint64(class)}
}

// All three character resources begin with key, identity and appearance. Only
// replace present fields: a sparse equipment/quest update must stay sparse.
func projectAppearanceBody(body []byte, c db.Character, appearance []byte) ([]byte, error) {
	if len(body) == 0 {
		return body, nil
	} // tombstone
	out := append([]byte(nil), body...)
	r := newBubbleReader(body)
	if r.bit() {
		r.u(64)
	}
	if r.bit() {
		for _, value := range characterIdentity(c) {
			if r.bit() {
				at := r.BitOffset()
				r.u(8)
				if r.err == nil {
					writeMSBUintBits(out, at, 8, value+128)
				}
			}
		}
	}
	appearanceBit := r.BitOffset()
	if r.bit() {
		bapwire.ReadAppearance(r.u)
		if r.err == nil && appearance != nil {
			if err := bapwire.WriteAppearance(out, appearanceBit+1, appearance); err != nil {
				return nil, err
			}
		}
		if appearance == nil && r.err == nil {
			var w SchemaBitWriter
			for at := 0; at < appearanceBit; at++ {
				w.WriteBit(readMSBUintBits(out, at, 1) != 0)
			}
			w.WriteBit(false)
			for at := r.BitOffset(); at < len(body)*8; at++ {
				w.WriteBit(readMSBUintBits(out, at, 1) != 0)
			}
			out = w.Bytes()
		}
	}
	return out, r.err
}

func projectCharacterAppearance(payload []byte, c db.Character) ([]byte, error) {
	appearance, err := db.CharacterAppearance(c.AppearanceJSON)
	if err != nil {
		return nil, fmt.Errorf("character %s appearance: %w", c.ID, err)
	}
	key, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		for ci := range list.Parents[pi].Children {
			child := &list.Parents[pi].Children[ci]
			if child.Key != key {
				continue
			}
			switch child.Token {
			case rosterCharacterToken, BAP7BTokenSelectedActivity, BAP7BTokenCharacterState:
				child.Body, err = projectAppearanceBody(child.Body, c, appearance)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	return list.MarshalPayload()
}

func (s *Session) projectPersistedAppearance(ctx context.Context, payload []byte) ([]byte, error) {
	_, c, err := s.accountProjectionState(ctx)
	if err != nil {
		return nil, err
	}
	if c.ID == "" {
		return payload, nil
	}
	return projectCharacterAppearance(payload, c)
}

// Character keys inside schema bodies need not be byte-aligned.
func replaceCharacterKeyBits(body []byte, from, to uint64) {
	var oldKey, newKey [8]byte
	binary.BigEndian.PutUint64(oldKey[:], from)
	binary.BigEndian.PutUint64(newKey[:], to)
	replaceAllEqualLengthBits(body, oldKey[:], newKey[:])
}
