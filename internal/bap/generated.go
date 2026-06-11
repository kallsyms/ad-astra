package bap

import (
	"encoding/binary"
	"fmt"
)

const (
	GeneratedTokenEquipItem       uint16 = 0x0193
	GeneratedTokenVaultTransfer   uint16 = 0x0195
	GeneratedTokenSelectCharacter uint16 = 0x01f8
	GeneratedTokenChangeCharacter uint16 = 0x01f9

	identityLookupRequestLen = 40
	identityLookupParentKey  = 0x4000000007bad13f
)

type EquipItemRequest struct {
	ItemKey uint64
	Tail    byte
}

type VaultTransferRequest struct {
	Operation uint16
	ItemKey   uint64
	Tail      []byte
}

type ChangeCharacterRequest struct {
	Tail byte
}

type SelectCharacterRequest struct {
	CharacterKey uint64
	Tail         byte
}

func GeneratedRequestToken(payload []byte) (uint16, bool) {
	if len(payload) < 2 {
		return 0, false
	}
	return binary.BigEndian.Uint16(payload[:2]), true
}

func ParseEquipItemRequest(payload []byte) (EquipItemRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenEquipItem || len(payload) != 11 {
		return EquipItemRequest{}, false
	}
	return EquipItemRequest{
		ItemKey: binary.BigEndian.Uint64(payload[2:10]),
		Tail:    payload[10],
	}, true
}

func ParseVaultTransferRequest(payload []byte) (VaultTransferRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenVaultTransfer || len(payload) != 19 {
		return VaultTransferRequest{}, false
	}
	return VaultTransferRequest{
		Operation: binary.BigEndian.Uint16(payload[2:4]),
		ItemKey:   binary.BigEndian.Uint64(payload[4:12]),
		Tail:      append([]byte(nil), payload[12:]...),
	}, true
}

func ParseChangeCharacterRequest(payload []byte) (ChangeCharacterRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenChangeCharacter || len(payload) != 3 {
		return ChangeCharacterRequest{}, false
	}
	return ChangeCharacterRequest{Tail: payload[2]}, true
}

func ParseSelectCharacterRequest(payload []byte) (SelectCharacterRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenSelectCharacter || len(payload) != 11 {
		return SelectCharacterRequest{}, false
	}
	return SelectCharacterRequest{
		CharacterKey: binary.BigEndian.Uint64(payload[2:10]),
		Tail:         payload[10],
	}, true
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
