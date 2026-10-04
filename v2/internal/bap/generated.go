package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	GeneratedTokenActivityParticipation uint16 = 0x02be
	GeneratedTokenSettingsWrite         uint16 = 0x02bd
	GeneratedTokenSummary               uint16 = 0x00cd
	GeneratedTokenCharacterRoster       uint16 = 0x00ce
	GeneratedTokenProfileGate           uint16 = 0x01f7
	GeneratedTokenUseRewardPackage      uint16 = 0x0192
	GeneratedTokenEquipItem             uint16 = bapwire.GeneratedTokenEquipItem
	GeneratedTokenVaultTransfer         uint16 = bapwire.GeneratedTokenVaultTransfer
	GeneratedTokenCreateCharacter       uint16 = 0x01f5
	GeneratedTokenSelectCharacter       uint16 = bapwire.GeneratedTokenSelectCharacter
	GeneratedTokenChangeCharacter       uint16 = bapwire.GeneratedTokenChangeCharacter
	GeneratedTokenRahoolDecryption      uint16 = 0x0385
	GeneratedTokenQuestProgression      uint16 = 0x0388
)

type CreateCharacterRequest struct {
	Class   string
	Race    string
	Gender  string
	RawBody []byte
}

type EquipItemRequest = bapwire.EquipItemRequest

type UseRewardPackageRequest struct {
	HasKey     bool
	RawKind    uint16
	Count      int32
	PackageKey uint64
	Tail       []byte
}

type VaultTransferRequest = bapwire.VaultTransferRequest

type ChangeCharacterRequest = bapwire.ChangeCharacterRequest

type SelectCharacterRequest = bapwire.SelectCharacterRequest

func GeneratedRequestToken(payload []byte) (uint16, bool) {
	return bapwire.GeneratedRequestToken(payload)
}

func ParseEquipItemRequest(payload []byte) (EquipItemRequest, bool) {
	return bapwire.ParseEquipItemRequest(payload)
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
	if r.err != nil || raceCode > uint64(investment.RaceExo) || genderCode > uint64(investment.GenderFeminine) || classCode > uint64(investment.ClassWarlock) {
		return CreateCharacterRequest{}, false
	}
	return CreateCharacterRequest{
		Class:   classFromCreateCode(classCode),
		Race:    raceFromCreateCode(raceCode),
		Gender:  genderFromCreateCode(genderCode),
		RawBody: append([]byte(nil), body...),
	}, true
}

func classFromCreateCode(code uint64) string  { return investment.Class(code).String() }
func raceFromCreateCode(code uint64) string   { return investment.Race(code).String() }
func genderFromCreateCode(code uint64) string { return investment.Gender(code).String() }

func ParseVaultTransferRequest(payload []byte) (VaultTransferRequest, bool) {
	return bapwire.ParseVaultTransferRequest(payload)
}

func ParseChangeCharacterRequest(payload []byte) (ChangeCharacterRequest, bool) {
	return bapwire.ParseChangeCharacterRequest(payload)
}

func ParseSelectCharacterRequest(payload []byte) (SelectCharacterRequest, bool) {
	return bapwire.ParseSelectCharacterRequest(payload)
}
