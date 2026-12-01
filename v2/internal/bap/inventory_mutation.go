package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// InventoryMutation identifies a committed mutation. The event never supplies
// an inventory snapshot: current references, rolls, progression and account
// state are loaded by the same serializers used at character selection.
type InventoryMutation struct {
	CharacterID           string `json:"character_id"`
	ParentKeyHex          string `json:"parent_key_hex"`
	OldRuntimeKeyHex      string `json:"old_runtime_key_hex"`
	RuntimeKeyHex         string `json:"runtime_key_hex"`
	RawBAPKind            uint16 `json:"raw_bap_kind"`
	Sequence              uint32 `json:"sequence"`
	Marker                string `json:"marker"`
	SelectedReferenceMode string `json:"selected_reference_mode"`
}

func BuildInventoryMutationResources(ctx context.Context, store *db.Store, mutation InventoryMutation) ([]byte, ResourceList, error) {
	return BuildInventoryMutationResourcesForBuild(ctx, store, mutation, bapwire.ClientBuildPS3)
}

func BuildInventoryMutationResourcesForBuild(ctx context.Context, store *db.Store, mutation InventoryMutation, build bapwire.ClientBuild) ([]byte, ResourceList, error) {
	if mutation.CharacterID == "" {
		return nil, ResourceList{}, fmt.Errorf("character_id is required")
	}
	character, err := store.Character(ctx, mutation.CharacterID)
	if err != nil {
		return nil, ResourceList{}, err
	}
	account, err := store.Account(ctx, character.AccountID)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if mutation.ParentKeyHex != "" {
		parent, e := parseHexUint64(mutation.ParentKeyHex)
		owned, e2 := parseHexUint64(account.ParentKeyHex)
		if e != nil || e2 != nil || parent != owned {
			return nil, ResourceList{}, fmt.Errorf("mutation parent does not own character")
		}
	}
	scoped, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		return nil, ResourceList{}, err
	}
	var payload []byte
	if build == bapwire.ClientBuildPS3 {
		payload, err = BuildCharacterInvestmentResources(ctx, scoped, character.ID, mutation.Sequence, false)
	} else {
		payload, err = BuildAPIInventoryUpdateForBuild(ctx, scoped, character.ID, mutation.Sequence, build)
	}
	if err != nil {
		return nil, ResourceList{}, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, ResourceList{}, err
	}
	items, err := scoped.ListItems(ctx)
	if err != nil {
		return nil, ResourceList{}, err
	}
	if mutation.RuntimeKeyHex != "" {
		found := false
		for _, item := range items {
			if item.RuntimeKeyHex == mutation.RuntimeKeyHex && item.CharacterID == character.ID && (mutation.RawBAPKind == 0 || item.RawBAPKind == int(mutation.RawBAPKind)) {
				found = true
			}
		}
		if !found {
			return nil, ResourceList{}, fmt.Errorf("created item is not in the character's committed inventory")
		}
	}
	if mutation.OldRuntimeKeyHex != "" {
		old, e := parseHexUint64(mutation.OldRuntimeKeyHex)
		if e != nil {
			return nil, ResourceList{}, e
		}
		for _, item := range items {
			k, e := parseHexUint64(item.RuntimeKeyHex)
			if e != nil {
				return nil, ResourceList{}, e
			}
			if k == old {
				return nil, ResourceList{}, fmt.Errorf("cannot tombstone an owned item that still exists")
			}
		}
		token := uint32(runtimeItemChildToken)
		if build == bapwire.ClientBuildOrbis56578 {
			token = orbisItemChecksum
		}
		list.Parents[0].Children = append([]ResourceChild{BuildZeroLengthResourceUpdate(token, old)}, list.Parents[0].Children...)
	}
	if build == bapwire.ClientBuildOrbis56578 {
		payload, err = list.MarshalPayload()
		return payload, list, err
	}
	selected, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return nil, ResourceList{}, err
	}
	state, err := loadAccountInvestmentState(ctx, scoped, account, selected)
	if err != nil {
		return nil, ResourceList{}, err
	}
	accountBody, err := state.Marshal()
	if err != nil {
		return nil, ResourceList{}, err
	}
	for i := range list.Parents[0].Children {
		child := &list.Parents[0].Children[i]
		if child.Token == BAP7BTokenAccountContainer {
			child.Body = accountBody
		}
	}
	payload, err = list.MarshalPayload()
	return payload, list, err
}

func (s *Session) pushInventoryMutation(ctx context.Context, mutation InventoryMutation) error {
	if s.server == nil || s.server.Store == nil {
		return fmt.Errorf("inventory mutation requires a database")
	}
	if s.role == "activity" {
		return nil
	}
	_, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return err
	}
	if mutation.CharacterID != character.ID {
		return fmt.Errorf("inventory event does not target the selected character")
	}
	if mutation.SelectedReferenceMode != "" && NormalizeItemReceivedSelectedReferenceMode(mutation.SelectedReferenceMode) != "current" {
		return fmt.Errorf("historical/sparse item-reference modes are retired; publish current owned state")
	}
	if mutation.Sequence == 0 {
		mutation.Sequence, err = s.nextResourceSeq(ctx)
		if err != nil {
			return err
		}
	}
	if err := s.server.Store.DeliverPendingStackAwards(ctx, mutation.CharacterID); err != nil {
		return err
	}
	payload, _, err := BuildInventoryMutationResourcesForBuild(ctx, s.server.Store, mutation, s.activityBuild())
	if err != nil {
		return err
	}
	messages := []outboundMessage{outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), payload)}

	return s.enqueueBatch(ctx, messages)
}

func ownedInvestmentKeys(ctx context.Context, store *db.Store, cid string) (uint64, uint64, error) {
	character, err := store.Character(ctx, cid)
	if err != nil {
		return 0, 0, err
	}
	account, err := store.Account(ctx, character.AccountID)
	if err != nil {
		return 0, 0, err
	}
	parent, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return 0, 0, err
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	return parent, key, err
}
