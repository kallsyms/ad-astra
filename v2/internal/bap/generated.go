package bap

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/d1-server/v2/internal/db"
)

const (
	GeneratedTokenUseRewardPackage uint16 = 0x0192
	GeneratedTokenEquipItem        uint16 = 0x0193
	GeneratedTokenVaultTransfer    uint16 = 0x0195
	GeneratedTokenCreateCharacter  uint16 = 0x01f5
	GeneratedTokenSelectCharacter  uint16 = 0x01f8
	GeneratedTokenChangeCharacter  uint16 = 0x01f9
	GeneratedTokenRahoolDecryption uint16 = 0x0385
	GeneratedTokenQuestProgression uint16 = 0x0388

	identityLookupRequestLen = 40
	identityLookupParentKey  = 0x4000000007bad13f
)

var rahoolDecryptionEngramTo8149RequestPayload = []byte{0x03, 0x85, 0x91, 0x80, 0x71, 0x80, 0x00, 0x00, 0x00, 0x35, 0x18, 0xf3, 0x3e, 0x80}
var questProgressionZavalaRestorationRequestPayload = []byte{0x03, 0x88, 0x89, 0x80, 0x23, 0x80, 0x00, 0x7f, 0xff, 0xff, 0xff, 0x00}
var questProgressionInitial975BTo98B4RequestPayload = []byte{0x03, 0x88, 0x96, 0x80, 0x01, 0x80, 0x00, 0x80, 0x00, 0x00, 0x44, 0x00}

type CreateCharacterRequest struct {
	Class   string
	Race    string
	Gender  string
	RawBody []byte
}

type QuestProgressionRequest struct {
	Marker     string
	RawPayload []byte
}

type RahoolDecryptionRequest struct {
	Marker     string
	RawPayload []byte
}

type EquipItemRequest struct {
	ItemKey uint64
	Tail    byte
}

type UseRewardPackageRequest struct {
	HasKey     bool
	RawKind    uint16
	Count      int32
	PackageKey uint64
	Tail       []byte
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

func ParseQuestProgressionRequest(payload []byte) (QuestProgressionRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenQuestProgression {
		return QuestProgressionRequest{}, false
	}
	request := QuestProgressionRequest{RawPayload: append([]byte(nil), payload...)}
	if bytes.Equal(payload, questProgressionInitial975BTo98B4RequestPayload) {
		request.Marker = QuestProgressionInitial975BTo98B4
	} else if bytes.Equal(payload, questProgressionZavalaRestorationRequestPayload) {
		request.Marker = QuestProgressionZavalaRestoration
	}
	return request, true
}

func ParseRahoolDecryptionRequest(payload []byte) (RahoolDecryptionRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenRahoolDecryption {
		return RahoolDecryptionRequest{}, false
	}
	request := RahoolDecryptionRequest{RawPayload: append([]byte(nil), payload...)}
	if bytes.Equal(payload, rahoolDecryptionEngramTo8149RequestPayload) {
		request.Marker = RahoolDecryptionEngramTo8149
	}
	return request, true
}

func ParseUseRewardPackageRequest(payload []byte) (UseRewardPackageRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenUseRewardPackage || len(payload) != 17 || readMSBUintBits(payload, 129, 7) != 0 {
		return UseRewardPackageRequest{}, false
	}
	return UseRewardPackageRequest{
		HasKey:     readMSBUintBits(payload, 16, 1) != 0,
		PackageKey: readMSBUintBits(payload, 17, 64),
		RawKind:    uint16(readMSBUintBits(payload, 81, 16)),
		Count:      int32(readMSBUintBits(payload, 97, 32) - 0x80000000),
		Tail:       append([]byte(nil), payload[10:]...),
	}, true
}

func ParseCreateCharacterRequest(payload []byte) (CreateCharacterRequest, bool) {
	token, ok := GeneratedRequestToken(payload)
	if !ok || token != GeneratedTokenCreateCharacter || len(payload) < 3 {
		return CreateCharacterRequest{}, false
	}
	body := payload[2:]
	// 808017fc: three presence-tagged, 128-biased bytes, followed by
	// the fixed 234-bit 8080181a appearance. Hardware create frame363 and
	// selected-character frame364 (20260528-235221) carry identical bits.
	if len(body)*8 < 27+db.CharacterAppearanceBits {
		return CreateCharacterRequest{}, false
	}
	r := newBubbleReader(body)
	var values [3]uint64
	for i := range values {
		if !r.bit() {
			return CreateCharacterRequest{}, false
		}
		values[i] = r.u(8) - 128
	}
	raceCode, genderCode, classCode := values[0], values[1], values[2]
	if r.err != nil || raceCode > 2 || genderCode > 1 || classCode > 2 {
		return CreateCharacterRequest{}, false
	}
	return CreateCharacterRequest{
		Class:   classFromCreateCode(classCode),
		Race:    raceFromCreateCode(raceCode),
		Gender:  genderFromCreateCode(genderCode),
		RawBody: append([]byte(nil), body...),
	}, true
}

func classFromCreateCode(code uint64) string {
	return []string{"titan", "hunter", "warlock"}[code]
}

func raceFromCreateCode(code uint64) string {
	switch code {
	case 0:
		return "human"
	case 1:
		return "awoken"
	case 2:
		return "exo"
	default:
		return "human"
	}
}

func genderFromCreateCode(code uint64) string {
	if code == 1 {
		return "feminine"
	}
	return "masculine"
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
	case GeneratedTokenCreateCharacter:
		if request, ok := ParseCreateCharacterRequest(payload); ok {
			attrs = append(attrs,
				"generated_class", request.Class,
				"generated_race", request.Race,
				"generated_gender", request.Gender,
			)
		}
	case GeneratedTokenUseRewardPackage:
		if request, ok := ParseUseRewardPackageRequest(payload); ok {
			attrs = append(attrs,
				"generated_package_key", fmt.Sprintf("0x%016x", request.PackageKey),
				"generated_tail", fmt.Sprintf("0x%x", request.Tail),
			)
		}
	case GeneratedTokenRahoolDecryption:
		if request, ok := ParseRahoolDecryptionRequest(payload); ok && request.Marker != "" {
			attrs = append(attrs, "generated_marker", request.Marker)
		}
	case GeneratedTokenQuestProgression:
		if request, ok := ParseQuestProgressionRequest(payload); ok && request.Marker != "" {
			attrs = append(attrs, "generated_marker", request.Marker)
		}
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
			if IsCapturedContainerClaim0195(request) {
				attrs = append(attrs, "generated_marker", ContainerClaimSterling0195)
			}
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
