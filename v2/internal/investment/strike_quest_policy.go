package investment

import "slices"

// StrikeQuestCredit binds a server-validated encounter outcome to an installed
// activity and its manifest objectives. It grants no items or guessed XP.
// Sources: 20261008-strike-inventory/dreadnaught/quest-variant-bindings.json
// and 20261008-strike-inventory/director-quest-unlocks.json; Hunger Pangs uses
// 20261008-strike-inventory/undying-morgath-quest-binding.json. Sleeper uses
// 20261008-strike-inventory/saber-sleeper-quest-binding.json. At the Gates uses
// 20261009-chalice-quest-credit/binding.json.
type StrikeQuestCredit struct {
	Activity           string
	ActivityHashes     []uint32
	RawKind            uint16
	Objectives         []uint32
	RequiresCompletion bool
}

func (c StrikeQuestCredit) AllowsActivity(activity string, hash uint32) bool {
	return activity == c.Activity && slices.Contains(c.ActivityHashes, hash)
}

func StrikeQuestCreditByName(name string) (StrikeQuestCredit, bool) {
	var credit StrikeQuestCredit
	switch name {
	case "scourge-of-winter.complete":
		// Installed venus6.complete_venus6 names ordinary188. This credits
		// only an already owned incomplete39114; no item/NPC provisioning.
		credit = StrikeQuestCredit{
			Activity: "scourge-of-winter", RawKind: 39114, Objectives: []uint32{2348628703}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xcaa57e4f},
		}
	case "sword-crota.complete":
		// Installed Dark Below prerequisite explicitly names ordinary175.
		// Only an owned incomplete98a9 is credited; eligibility setup is
		// separate and this policy provisions no item or successor.
		credit = StrikeQuestCredit{
			Activity: "sword-crota", RawKind: 39081, Objectives: []uint32{4246490442}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xdd37b121},
		}
	case "the-dreadnaught.complete":
		// The installed touchdown.complete_touchdown objective explicitly
		// names ordinary272; only an already active owned38916 is eligible.
		credit = StrikeQuestCredit{
			Activity: "the-dreadnaught", RawKind: 38916, Objectives: []uint32{2123788216}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xbe2a2b4d},
		}
	case "worlds-grave.complete":
		// Ordinary173's installed moon3 completion objective. Only an
		// existing owned incomplete98c3 step is eligible; no NPC advance.
		credit = StrikeQuestCredit{
			Activity: "worlds-grave", RawKind: 39107, Objectives: []uint32{2364793135}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xdd37b126},
		}
	case "dark-beyond.complete":
		// Installed ordinary171 and the existing active quest objective.
		// Final Ghost interaction follows the owned Wizard death and clear.
		credit = StrikeQuestCredit{
			Activity: "dark-beyond", RawKind: 39105, Objectives: []uint32{1357179807}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xdd37b124},
		}
	case "coming-war.complete":
		// Ordinary232 and its installed active quest objective. The mission
		// completes only after the authored escape cinematic retires.
		credit = StrikeQuestCredit{
			Activity: "coming-war", RawKind: 38913, Objectives: []uint32{3420587798}, RequiresCompletion: true,
			ActivityHashes: []uint32{0x8c78c021},
		}
	case "cayde-stash.complete":
		// Installed objective elevator.complete_elevator explicitly names
		// ordinary238. Credit follows the owned Echo death and cache scan.
		// See 20261010-story-rollout-inventory/caydes-stash-quest-binding.json.
		credit = StrikeQuestCredit{
			Activity: "cayde-stash", RawKind: 38915, Objectives: []uint32{4272908578}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xf3a68342},
		}
	case "a-strangers-call.complete":
		// The installed objective names completion of the ordinary181 mission.
		// Its outro retirement gates the explicit mission completion command.
		credit = StrikeQuestCredit{
			Activity: "a-strangers-call", RawKind: 39132, Objectives: []uint32{3123999972}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xcaa57e48},
		}
	case "undying.morgath":
		credit = StrikeQuestCredit{Activity: "undying-mind-taken", ActivityHashes: []uint32{0xf9988d64}, RawKind: 38955, Objectives: []uint32{2970726348}}
	case "sunless.arc":
		credit = StrikeQuestCredit{Activity: "sunless-cell", ActivityHashes: []uint32{0x8529c59a}, RawKind: 38716, Objectives: []uint32{1192713050, 931729854}}
	case "sunless.solar":
		credit = StrikeQuestCredit{Activity: "sunless-cell", ActivityHashes: []uint32{0x8529c59a}, RawKind: 38723, Objectives: []uint32{2825558101, 468692081}}
	case "sunless.void":
		credit = StrikeQuestCredit{Activity: "sunless-cell", ActivityHashes: []uint32{0x8529c59a}, RawKind: 38730, Objectives: []uint32{4178311024, 2130021968}}
	case "shield.valus-mauual":
		credit = StrikeQuestCredit{Activity: "shield-brothers", ActivityHashes: []uint32{0xd51e1dca}, RawKind: 38986, Objectives: []uint32{3848368720}}
	case "shield.valus-tluurn":
		credit = StrikeQuestCredit{Activity: "shield-brothers", ActivityHashes: []uint32{0xd51e1dca}, RawKind: 38986, Objectives: []uint32{3848368721}}
	case "sunless.complete":
		credit = StrikeQuestCredit{
			Activity: "sunless-cell", RawKind: 39066, Objectives: []uint32{3347186395}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xab4b382b, 0x7c3a7eb1, 0x920d685b, 0x8529c59a, 0x40a5ff3e, 0xa9a7de7a}, // nodes73/281/288/289/290/320
		}
	case "shield.complete":
		credit = StrikeQuestCredit{
			Activity: "shield-brothers", RawKind: 39060, Objectives: []uint32{1360771612}, RequiresCompletion: true,
			ActivityHashes: []uint32{0x152bedd1, 0xf012232b, 0xbdbb8a41, 0xd51e1dca, 0x60dabc09, 0xb47b3ff6}, // nodes74/282/291/292/293/321
		}
	case "saber.complete":
		credit = StrikeQuestCredit{
			Activity: "fallen-saber", RawKind: 39069, Objectives: []uint32{3243408835}, RequiresCompletion: true,
			ActivityHashes: []uint32{0xb70aca6c, 0xcc45a218, 0x020bca3c, 0x31a01db8, 0x2d231990, 0x96f423a5}, // nodes72/280/285/286/287/319
		}
	case "saber.sleeper":
		// Director286's incomplete-objective flag joins raw39031, despite
		// the final public manifest naming that step The First Firewall.
		// This credits its counter only; no reward or successor is inferred.
		credit = StrikeQuestCredit{
			Activity: "fallen-saber", ActivityHashes: []uint32{0x31a01db8},
			RawKind: 39031, Objectives: []uint32{2094613315}, RequiresCompletion: true,
		}
	case "chalice.complete":
		// The installed step requires Malok's defeat. The mission completion
		// transition already requires the current bound boss death witness.
		credit = StrikeQuestCredit{
			Activity: "blighted-chalice", RawKind: 39320, Objectives: []uint32{3017066024}, RequiresCompletion: true,
			ActivityHashes: []uint32{0x75aaf5c8, 0x7b8b5941, 0x78882a7c, 0xacb681d8}, // nodes87/327/335/336
		}
	default:
		return StrikeQuestCredit{}, false
	}
	return credit, true
}
