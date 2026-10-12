package investment

// These are the installed children of Nightfall playlist 71/6841edf8. The
// published December 2015 rule grants 500 Vanguard reputation on each
// character's first weekly completion. This does not define base strike
// reputation, loot weights or playlist streak rewards.
// See progress_logs/2026-10-09-nightfall-weekly-reputation-plan.md.
var nightfallStrikeActivities = map[uint32]string{
	0xcc01ce00: "devils-lair",
	0xcc01ce03: "will-of-crota",
	0x3b4a9696: "dust-palace",
	0x494032b9: "dust-palace-taken",
	0x3b4a9695: "cerberus-vae-iii",
	0x6e03eeee: "cerberus-vae-iii-taken",
	0x3b4a9694: "undying-mind",
	0xb2367e7f: "undying-mind-taken",
	0x670ac18a: "summoning-pits",
	0x152bedd1: "shield-brothers",
	0xab4b382b: "sunless-cell",
	0xb70aca6c: "fallen-saber",
	0x81b74818: "shadow-thief",
	0xaca2e82a: "nexus",
	0xaca2e829: "winters-run",
	0x75aaf5c8: "blighted-chalice",
	0xaa934392: "winters-run-taken",
	0xbc7afc7a: "echo-chamber",
}

const (
	NightfallVanguardReputationSlot         = "ttk-nightfall/vanguard-reputation/v1"
	NightfallVanguardReputationAmount int32 = 500
)

func NightfallStrikeActivity(activityHash uint32) (string, bool) {
	kind, ok := nightfallStrikeActivities[activityHash]
	return kind, ok
}
