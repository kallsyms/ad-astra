package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/investment"
)

// Keep the bounded intro/create serializers, but bind their starter items to
// this character's actual class and DB instances. Never apply these aliases
// to weapons, quest rewards, imported characters or another player's rows.
func projectCreatedLoadout(ctx context.Context, store *db.Store, c db.Character, payload []byte) ([]byte, error) {
	var profile struct {
		CreatedBy      string `json:"created_by"`
		Intro          bool   `json:"guardian_intro"`
		StarterVersion int    `json:"starter_inventory_version"`
	}
	if err := json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	if profile.CreatedBy != "bap-0x01f5" || !profile.Intro || profile.StarterVersion != 1 {
		return payload, nil
	}
	items, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	byBucket := map[string]db.Item{}
	for _, item := range items {
		if _, ok := byBucket[item.Bucket]; !ok || item.Container == "equipped" {
			byBucket[item.Bucket] = item
		}
	}
	type alias struct {
		oldKey, newKey   uint64
		oldKind, newKind uint16
	}
	var aliases []alias
	for _, name := range []string{ResourceFixtureCreateInitialLoadout, "guardian-inventory"} {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("missing starter fixture %s", name)
		}
		for _, p := range fixture.List.Parents {
			for _, child := range p.Children {
				if child.Token != BAP7BTokenRuntimeItem || len(child.Body)*8 < itemKindBitOffset+16 {
					continue
				}
				kind := uint16(readMSBUintBits(child.Body, itemKindBitOffset, 16))
				d, ok := investment.APIItemByRawKind(kind)
				if !ok {
					continue
				}
				bucket := investment.BucketName(d.BucketHash)
				if kind == 0x82c4 || kind == 0x82c7 || kind == 0x82c8 {
					bucket = "class_ability"
				}
				switch bucket {
				case "subclass", "class_ability", "helmet", "gauntlets", "chest", "legs", "class_item", "ghost", "ship", "emblem", "shader", "emote":
				default:
					continue
				}
				item, ok := byBucket[bucket]
				if !ok {
					continue
				}
				key, err := parseHexUint64(item.RuntimeKeyHex)
				if err != nil {
					return nil, err
				}
				aliases = append(aliases, alias{child.Key, key, kind, uint16(item.RawBAPKind)})
			}
		}
	}
	byKey := make(map[uint64]alias, len(aliases))
	for _, a := range aliases {
		byKey[a.oldKey] = a
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		for ci := range list.Parents[pi].Children {
			child := &list.Parents[pi].Children[ci]
			original := append([]byte(nil), child.Body...)
			if a, ok := byKey[child.Key]; ok && child.Token == BAP7BTokenRuntimeItem {
				child.Key = a.newKey
				rewriteRuntimeItemRow(child.Body, a.newKey, a.newKind)
			}
			if len(original) < 8 {
				continue
			}
			window := readMSBUintBits(original, 0, 64)
			for bit := 0; bit+64 <= len(original)*8; bit++ {
				if a, ok := byKey[window]; ok {
					writeMSBUintBits(child.Body, bit, 64, a.newKey)
					kindBit := bit - itemReferenceKindBeforeKey
					if kindBit >= 0 && readMSBUintBits(original, kindBit, 16) == uint64(a.oldKind) {
						writeMSBUintBits(child.Body, kindBit, 16, uint64(a.newKind))
					}
					// World/roster equipment uses 8080183c: key first, then
					// a present kind. Selected inventory uses kind-before-key.
					kindBit = bit + 65
					if (child.Token == BAP7BTokenCharacterState || child.Token == rosterCharacterToken) && kindBit+16 <= len(original)*8 && readMSBUintBits(original, bit+64, 1) == 1 && readMSBUintBits(original, kindBit, 16) == uint64(a.oldKind) {
						writeMSBUintBits(child.Body, kindBit, 16, uint64(a.newKind))
					}
				}
				if bit+64 < len(original)*8 {
					window = window<<1 | readMSBUintBits(original, bit+64, 1)
				}
			}
		}
	}
	return list.MarshalPayload()
}
