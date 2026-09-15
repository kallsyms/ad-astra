# 2026-09-15: Base campaign reward definition research

Request: find quest-step reward definitions, preferentially from packages, and
populate story reward data beyond The Dark Within.

## Work and evidence

Read the existing quest, bounty and mission reconciliation notes. The old
research catalog contained broad public metadata but only 41 distinct checked
quest/item rows; the later bounty generator independently checked all 261
bounties. Story step values could not safely use bounty-style numeric policies:
the known Xander claim already disproves treating parent display values as
per-step grants.

Joined the local official final D1 SQLite manifest with active kind table
`80a5f241`. SSH to a7950x worked for this pass. Used the existing package reader
under `/dev/shm/d1-collection-pkg`, its `tag_meta` example and coherent `pkg4`
inputs to extract all 34 definitions for Nothing Left but the Fall, Against the
Hive and Fruit of the Garden. Each checked row agrees with public identity and
reward values; all three parent arrays agree with public successor ordering.

Local exploratory inputs/rows are ignored under
`.d1/runlogs/story-rewards-20260915/`; they are not durable documentation
requirements. The tracked `v2/internal/investment/story_rewards.json` records
input SHA256 values, package definition tags and per-row SHA256 values, plus all
necessary derived metadata. No extracted game rows or binaries were committed.

Further examined public vendor definitions. Discovered useful concrete
quantities and exchanges in `sales`, including Speaker's Writ and Arms
Requisition weapon choices at the Gunsmith. Preserved 36 groups / 114 offers,
including hidden early-campaign choices and legacy token exchanges. Did not
infer hidden-category eligibility or native vendor operation IDs from public
array positions. Public `saleItemIndex` fields are zero here; vendor class
names do not restrict all items to that class.

Selected 24 normal activity entries for 23 campaign mission names. Excluded
heroic tiers and playlists. Activity XP Bonus values and zero quest values are
kept as declarations. Added separately marked, web-corroborated Stranger's Rifle
campaign reward evidence using its active Legendary identity. No automatic
repeatable Black Garden rifle grant was introduced.

Current conclusions and linked web references are in
`notes/story-rewards.md`. Legacy mission token lists and Year 2 quest
advertisements coexist and must not be combined into an invented universal
policy. Specific item pairs in the June16 capture remain observed result rolls,
not fixed tables. Warmind's observed +3700 XP update remains an unresolved
aggregate, not a verified flat completion reward.

## Implementation and verification

- Added a reproducible generator, small web-reference input, embedded catalog,
  validated Go loader and copied-slice lookup functions.
- Go tests cover unresolved zero values, successor selection, token costs,
  class-compatible armor choices, vendor scope, mutation isolation, malformed
  catalog rejection and separation of campaign evidence from activity drops.
- Python generator tests use synthetic package rows and manifest tables to
  exercise actual package decoding, wrong public identities, missing package
  quest arrays, missing selected vendors, and category array semantics.
- Regenerated from all real inputs successfully; required coverage is three
  chains, 31 steps, 24 activities, 36 groups / 114 offers.
- `go test ./...`: passed.
- `.d1/bin/staticcheck ./...`: passed.
- Python quest decoder and story generator suites: eight tests passed.
- Go formatting and `git diff --check`: passed.

No game-wire behavior or grant execution changed, so no RPCS3 trial was run and
no remote emulator/server state was changed. This is definition population;
additional mission completion, vendor authorization, exact XP/scaling, item
roll initialization and claim timing still need implementation and dynamic
verification before those rewards can be enabled.
