package bap

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const (
	GeneratedTokenEquipItem       uint16 = bapwire.GeneratedTokenEquipItem
	GeneratedTokenVaultTransfer   uint16 = bapwire.GeneratedTokenVaultTransfer
	GeneratedTokenSelectCharacter uint16 = bapwire.GeneratedTokenSelectCharacter
	GeneratedTokenChangeCharacter uint16 = bapwire.GeneratedTokenChangeCharacter

	identityLookupRequestLen = 40
	identityLookupParentKey  = 0x4000000007bad13f
)

type EquipItemRequest = bapwire.EquipItemRequest

type VaultTransferRequest = bapwire.VaultTransferRequest

type ChangeCharacterRequest = bapwire.ChangeCharacterRequest

type SelectCharacterRequest = bapwire.SelectCharacterRequest

func GeneratedRequestToken(payload []byte) (uint16, bool) {
	return bapwire.GeneratedRequestToken(payload)
}

func ParseEquipItemRequest(payload []byte) (EquipItemRequest, bool) {
	return bapwire.ParseEquipItemRequest(payload)
}

func ParseVaultTransferRequest(payload []byte) (VaultTransferRequest, bool) {
	return bapwire.ParseVaultTransferRequest(payload)
}

func ParseChangeCharacterRequest(payload []byte) (ChangeCharacterRequest, bool) {
	return bapwire.ParseChangeCharacterRequest(payload)
}

func ParseSelectCharacterRequest(payload []byte) (SelectCharacterRequest, bool) {
	return bapwire.ParseSelectCharacterRequest(payload)
}

func buildIdentityLookupResponse(requestPayload []byte) ([]byte, bool) {
	return buildIdentityLookupResponseWithParentKey(requestPayload, identityLookupParentKey)
}

func buildIdentityLookupResponseWithParentKey(requestPayload []byte, parentKey uint64) ([]byte, bool) {
	if len(requestPayload) != identityLookupRequestLen {
		return nil, false
	}
	response := make([]byte, 2+len(requestPayload)+8)
	binary.BigEndian.PutUint16(response[:2], 200)
	copy(response[2:], requestPayload)
	binary.BigEndian.PutUint64(response[2+len(requestPayload):], parentKey)
	return response, true
}

func generatedRequestLogAttrs(msgID uint16, payload []byte) []any {
	if msgID != 0x0a {
		return nil
	}
	token, ok := GeneratedRequestToken(payload)
	if !ok {
		return nil
	}

	attrs := []any{
		"generated_token", fmt.Sprintf("0x%04x", token),
	}
	switch token {
	case GeneratedTokenEquipItem:
		if request, ok := ParseEquipItemRequest(payload); ok {
			attrs = append(attrs,
				"generated_item_key", fmt.Sprintf("0x%016x", request.ItemKey),
				"generated_tail", fmt.Sprintf("0x%02x", request.Tail),
			)
		}
	case GeneratedTokenVaultTransfer:
		if request, ok := ParseVaultTransferRequest(payload); ok {
			attrs = append(attrs,
				"generated_transfer_op", fmt.Sprintf("0x%04x", request.Operation),
				"generated_item_key", fmt.Sprintf("0x%016x", request.ItemKey),
				"generated_tail", fmt.Sprintf("0x%x", request.Tail),
			)
		}
	case GeneratedTokenSelectCharacter:
		if request, ok := ParseSelectCharacterRequest(payload); ok {
			attrs = append(attrs,
				"generated_character_key", fmt.Sprintf("0x%016x", request.CharacterKey),
				"generated_tail", fmt.Sprintf("0x%02x", request.Tail),
			)
		}
	case GeneratedTokenChangeCharacter:
		if request, ok := ParseChangeCharacterRequest(payload); ok {
			attrs = append(attrs, "generated_tail", fmt.Sprintf("0x%02x", request.Tail))
		}
	}
	return attrs
}
