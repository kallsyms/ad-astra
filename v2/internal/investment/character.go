package investment

// These values are shared by the PS3 identity schema and public D1 definitions.
// ClassAny is an item-eligibility value, never a playable character class.
type Class uint8

const (
	ClassTitan Class = iota
	ClassHunter
	ClassWarlock
	ClassAny
)

type Race uint8

const (
	RaceHuman Race = iota
	RaceAwoken
	RaceExo
)

type Gender uint8

const (
	GenderMasculine Gender = iota
	GenderFeminine
)

func (c Class) String() string {
	switch c {
	case ClassTitan:
		return "titan"
	case ClassHunter:
		return "hunter"
	case ClassWarlock:
		return "warlock"
	case ClassAny:
		return "any"
	}
	return ""
}
func (r Race) String() string {
	switch r {
	case RaceHuman:
		return "human"
	case RaceAwoken:
		return "awoken"
	case RaceExo:
		return "exo"
	}
	return ""
}
func (g Gender) String() string {
	switch g {
	case GenderMasculine:
		return "masculine"
	case GenderFeminine:
		return "feminine"
	}
	return ""
}
func ParseClass(s string) (Class, bool) {
	for c := ClassTitan; c <= ClassWarlock; c++ {
		if c.String() == s {
			return c, true
		}
	}
	return ClassAny, false
}
func ParseRace(s string) (Race, bool) {
	for r := RaceHuman; r <= RaceExo; r++ {
		if r.String() == s {
			return r, true
		}
	}
	return RaceHuman, false
}
func ParseGender(s string) (Gender, bool) {
	for g := GenderMasculine; g <= GenderFeminine; g++ {
		if g.String() == s {
			return g, true
		}
	}
	return GenderMasculine, false
}
func (c Class) Hash() uint32 {
	switch c {
	case ClassTitan:
		return 3655393761
	case ClassHunter:
		return 671679327
	case ClassWarlock:
		return 2271682572
	}
	return 0
}
func (r Race) Hash() uint32 {
	switch r {
	case RaceHuman:
		return 3887404748
	case RaceAwoken:
		return 2803282938
	case RaceExo:
		return 898834093
	}
	return 0
}
func (g Gender) Hash() uint32 {
	switch g {
	case GenderMasculine:
		return 3111576190
	case GenderFeminine:
		return 2204441813
	}
	return 0
}
func RaceByHash(hash uint32) (Race, bool) {
	for r := RaceHuman; r <= RaceExo; r++ {
		if r.Hash() == hash {
			return r, true
		}
	}
	return RaceHuman, false
}

const (
	MembershipXbox        = 1
	MembershipPlayStation = 2
	TierExotic            = 6
	ItemTypeArmor         = 2
	ItemTypeWeapon        = 3
	ItemStateLocked       = 1 << 0
	ItemStateTracked      = 1 << 1
)

// IsBungieImportMembershipType identifies the console families exposed by the
// current-generation Destiny 1 API. Both import into the local PS4 environment.
func IsBungieImportMembershipType(membershipType int) bool {
	return membershipType == MembershipPlayStation || membershipType == MembershipXbox
}

// Destiny item-location enumeration used by the public inventory API.
const (
	ItemLocationUnknown    = 0
	ItemLocationInventory  = 1
	ItemLocationVault      = 2
	ItemLocationVendor     = 3
	ItemLocationPostmaster = 4
)

const (
	StatLight       uint32 = 2391494160
	StatAttack      uint32 = 368428387
	StatDefense     uint32 = 3897883278
	BucketLostItems uint32 = 215593132
)

// Native appearance and account preference values share this two-bit enum.
const (
	HelmetOffInNonCombat uint8 = 1 // Native UI: "Off in Non-Combat Zones".
	HelmetAlwaysOn       uint8 = 2
)
