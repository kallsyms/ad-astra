package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The results page embeds complete 80801732 item rows in type-34 entries
// selecting 808019a8. Publish the same item identities in pending selected
// membership first; normal gear delivery follows the post-results return.
type missionRewardItem struct {
	State    RuntimeItemState
	Quantity uint32
	Kind     uint16
}

func buildMissionRewardRecord(items []missionRewardItem) ([]byte, int, error) {
	board := ActivityScoreboard{Players: resourcePointer([]ActivityScoreboardPlayer{{Rewards: &items}})}
	record, err := board.marshal(false)
	return record.Data, record.Bits, err
}

func writeMissionRewardItemsForBuild(w *SchemaBitWriter, items []missionRewardItem, build bapwire.ClientBuild) error {
	if len(items) > 4 {
		return fmt.Errorf("results reward capacity exceeded")
	}
	w.WriteUint(uint64(len(items)), 3)
	for _, item := range items {
		if err := validateMissionRewardItem(item); err != nil {
			return err
		}
		w.WriteBit(true)
		w.WriteUint(0x808019a8, 32)
		kind := item.Kind
		if build == bapwire.ClientBuildOrbis56578 {
			definition, known := investment.APIItemByRawKind(item.Kind)
			index, installed := investment.OrbisItemIndex(definition.Hash)
			if !known || !installed {
				return fmt.Errorf("results reward %04x has no native definition", item.Kind)
			}
			kind = uint16(index) ^ 0x8000
			body, err := orbisRuntimeItemBody(db.Item{PublicHash: int64(definition.Hash)}, item.State, kind)
			if err != nil {
				return err
			}
			reader := newBubbleReader(body)
			reader.build = build
			if _, err := scanSelectedSchema(reader, 0x80801732, -1, 0); err != nil {
				return err
			}
			copySchemaBits(w, body, 0, reader.Position)
		} else {
			item.State.write(w)
		}
		w.WriteUint(uint64(item.Quantity)^0x80000000, 32)
		w.WriteUint(uint64(kind), 16)
		if build == bapwire.ClientBuildOrbis56578 {
			// Native 808019a8 adds a required raw32 at +0xc0. The
			// scoreboard initializer at 010d7050 fills it with the empty
			// definition value in all four slots. Its use is unqualified.
			w.WriteUint(EmptyDefinitionHash, 32)
		}
	}
	return nil
}

func validateMissionRewardItem(item missionRewardItem) error {
	if item.Quantity == 0 || item.Quantity > 0x7fffffff || item.Kind == 0 || item.State.RawKind != item.Kind {
		return fmt.Errorf("unsupported results item snapshot")
	}
	return nil
}

func readMissionRewardItems(r *bubbleReader) ([]missionRewardItem, error) {
	count := int(r.u(3))
	if count > 4 {
		return nil, fmt.Errorf("results reward capacity exceeded")
	}
	items := make([]missionRewardItem, count)
	for i := range items {
		if !r.bit() || r.u(32) != 0x808019a8 {
			return nil, fmt.Errorf("unsupported results reward schema")
		}
		state, err := readRuntimeItemState(r)
		if err != nil {
			return nil, err
		}
		item := missionRewardItem{
			State:    state,
			Quantity: uint32(r.u(32)) ^ 0x80000000,
			Kind:     uint16(r.u(16)),
		}
		if r.err != nil {
			return nil, r.err
		}
		if err := validateMissionRewardItem(item); err != nil {
			return nil, err
		}
		items[i] = item
	}
	return items, r.err
}
