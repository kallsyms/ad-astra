# October 9 UTC: bounded Heroic weekly reward implementation

The coordinating agent reviewed and accepted this implementation after the
focused behavior checks. No native Heroic, Nightfall or quest trial is claimed.
The preceding research and preservation boundaries are in
`2026-10-09-strike-mode-audit.md` and
`2026-10-09-heroic-strike-weekly-plan.md`.

The installed children of parent 317/hash `cf3577bb` now receive the published
Taken King Heroic allowances: 10 Legendary Marks for the first three eligible
completions per account per week, plus one legendary engram for each character's
first eligible completion. Bungie's archived official
[Taken King launch notes](https://destiny.bungie.org/patchnotes/26), published for
September 15, 2015, specify those quantities and scopes. Bungie's
[August 20, 2015 update](https://www.bungie.net/7/en/News/article/13414/7_Bungie-Weekly-Update---08202015)
specifies the shared 200-Mark account balance cap.

`investment/heroic_strike_rewards.go` admits only the eleven installed child
hashes and their mission kinds. Ordinary, Legacy/Vanguard playlist, Nightfall,
Hunger Pangs, sword and shotgun quest aliases do not inherit Heroic rewards.
Registration and mission support remain separate launch guards. Currency hash
2534352370/raw 37340 and its cap live in the shared account-currency constants;
the existing quest-Marks path uses the same constants and row-lock grant helper.

The engram is the supported owned legendary primary input hash 197430987/raw
37715, MaxStack 1, consumed by Rahool 17/sale 88 and Reef 37/sale 80. Selecting
this slot is explicit preservation policy: the retail weekly slot distribution
is not recovered. Ordinary `StackAward` grants create individual runtime items
with normal reference/decryption semantics. This does not grant the loot proxy
or create stacked engrams. Ordinary curated two-item loot remains unchanged.

The persisted launch and pending `activity.complete` command establish bonus
eligibility. The command's committed `IssuedAtUnixMilli` determines Tuesday
09:00 UTC reset membership; a caller's timestamp or merely supplied activity
hash cannot establish eligibility. Commands with historical zero timestamps
still complete normally while withholding new weekly bonuses. Existing receipts
win before new eligibility processing and cannot acquire deployment backfill.
Latest-period account and character watermarks reject delayed older-period work
after a newer claim without rewinding their state.

Account allowance, character claim, actual capped credit, ordinary deferred
items, engram delivery or retained overflow decision, history and the immutable
receipt commit together. Different characters and quest grants serialize on the
particular currency balance before reading it. Receipts retain requested Marks,
claim index and actual credited delta. Imported balances above 200 are preserved.
Eligible completions consume allowances even at cap, with no later overflow
credit; this is a documented preservation choice where the retail excess-credit
consumer is not recovered.

Generic mixed delivery now lets deferred `Items` coexist with immediate or
queued `Stacks`. No special Heroic exception or third result-reference slot was
introduced. Normal pending-stack delivery survives reconnect, database copy and
inventory capacity changes. Completion republishes current owned inventory and
account currency before the early return for already delivered ordinary loot.

## Exact focused validation

The isolated a7950x snapshot contains 1,278 git-visible source/test files,
captured at `2026-10-09T03:38:44.863291+00:00`, from base revision
`e9d970bee63ca290030d7b745cd8e619c2b1cf07` plus the recorded dirty source.
The complete content manifest is
`2026-10-09-strike-mode-audit-evidence/heroic-source-manifest.json`, SHA256
`e86995547094a04abd26cfca54c83e4703ea8b4dde02fadbac59e4b1e0076d39`.
Every source hash was verified before and after both runs; all fourteen owned
production/test files still matched that snapshot at handoff. Their before/after
hashes are in the adjacent `heroic-owned-files.json`.

Both runs used `GOMAXPROCS=2` and `go test -p 2`, with focused tests selected in
the adjacent `heroic-focused-tests.json`: SQLite investment/DB/BAP passed 249
test events, including subtests; PostgreSQL DB passed 63. No failures remained.
The checks include exact installed parent eligibility and mission binding,
ordinary completion/drain regressions, account sharing and independent character
engrams, exact reset boundary and delayed work, cap/over-cap behavior, rollback
and reopen replay, concurrent characters plus the existing quest-Marks path,
weekly raid behavior, migration adoption/concurrent startup, offline copy,
queued delivery with preserved ordinary refs 163/164 and acquisition order,
actual Cryptarch consumption/retry, and completion transport failure/retry plus
bonus projection after ordinary results delivery. Cached fixture-copy hashes
and exact commands are recorded in the focused summary. Formatting and
`git diff --check` passed. Repository-wide pre-push CI remains the coordinator's
integration check; no push was performed here.

PostgreSQL used the workflow image `postgres:17-alpine`, actual PostgreSQL 17.11,
with 0.5 CPU/384 MiB and a random loopback-only port, its own container/network,
fresh locally stored disposable credentials and owned scratch data. The container,
network, credential files and both attempted test-data directories were removed.
`heroic-test-teardown.json` records the image identity and verified resource
limits. No live trial database, container or emulator was touched.

## Remaining mode-policy work

- Nightfall still lacks a distinct completion reward/weekly allowance policy;
  the current ordinary gear fallback does not establish parity. Retail reward
  tables, period consumer and supplemental/unique distributions are not recovered.
  Reuse exact-hash policies and the existing receipt/claim/grant helpers once the
  eligible bundle identities and semantics have evidence; do not invent weights.
- Playlist streak loot/reputation and strike Vanguard reputation are absent.
  The dated September 8, 2015 patch notes establish these behaviors, but exact
  installed rates and the retained-playlist admission lifecycle need recovery
  before a versioned policy can be implemented. Other variant XP amounts remain
  unrecovered; sharing a mission script is not grounds for copying ordinary XP.
- Strike-exclusive drops and their mode/power distribution remain unrecovered.
  The new guaranteed primary engram is preservation behavior, not that table.
- S.A.B.E.R. quest 286 still needs the exact Sleeper raw 39032/objective
  1921936865 activity binding and reward producer. Existing `saber.complete`
  discovery credit raw 39069 is a separate quest and cannot substitute for it.
- Shared-fireteam admission/replication and party-wide recovery remain deliberately
  unsupported. Rotating Nightfall skull selection is unclaimed. Generic four-second
  checkpoint countdown and differing JS retry guards are questions, not established
  defects; common epoch validation and durable event deduplication were reviewed.

Hunger Pangs exact-hash owned Morgath credit was separately implemented by the
Moon/Mars owner. Sunless sword timing and Shield shotgun credit use their existing
exact-hash owned-objective paths. Their native variant acceptance is not claimed.
All mode-audit implementation and RE leases are released at handoff.
