# 2026-08-05 package item/quest showcase scan

## Goal

Inspect final Destiny 1 inventory/quest package data for incomplete, internal,
placeholder, or otherwise interesting definitions suitable for a private
server demonstration. If no safely named cut content emerged, prepare a
separate demo inventory and quest log containing iconic released content.

## Package and manifest workflow

The scan resumed from the active resolver documented in
`progress_logs/2026-06-11-charm-package-name-resolver.md` and
`progress_logs/2026-06-25-quest-kind-table-runtime-reindex-re.md`:

1. Read the active `0x80a5f241/ref=0x80801933` table extracted from
   `ps3_investment_globals_012f_4`.
2. Parse its 6,557 12-byte entries as `(public_hash, reserved,
   active_definition_tag)`; raw wire kind is `entry_index | 0x8000`.
3. Join normalized unsigned public hashes to the final official
   `DestinyInventoryItemDefinition` SQLite table.
4. Resolve active third-word handles using the matching package patch
   generation. In particular, the 68 manifest-missing definitions are real
   `0x80801806` rows in `ps3_investment_globals_0131_4`; latest-only `_0131_5`
   lookup gives misleading results.

The reusable implementation is
`tools/find_package_showcase_candidates.py`. It reports the exact narrow
candidate set and every active definition absent from the final public
manifest.

## Results

The active/public join produced:

- 6,557 active kind rows;
- 6,489 final-manifest joins;
- 68 active package definitions absent from the final public inventory
  manifest;
- 54 active definitions whose public name is `Classified`; and
- 40 narrow review candidates.

The narrow set is:

- `Bank TEST`, public `0x0ab186cb`, raw `0x8dbf`, active definition
  `0x80a61af1`, Basic Currency, description `THIS IS JUST A TEST`;
- `Ship Shader Template`, public `0x1a0e195d`, raw `0x836b`, active definition
  `0x80a6109d`;
- `Vehicle Shader Template`, public `0x0789250d`, raw `0x836c`, active
  definition `0x80a6109e`; and
- 37 contiguous Mission-bucket component definitions at raw kinds
  `0x8657..0x867b`, all with description exactly `PLACEHOLDER`.

QuickTag's localized graph independently resolves `Bank TEST` through string
row `0x80a5f67f`: offset `0x34` is `Bank TEST` and offset `0x44` is
`THIS IS JUST A TEST`. An exact scan over 903,390 cached tags returned zero
hits for `Test Quest`, `Test Item`, `Test Weapon`, `Test Armor`, `Do Not Use`,
`Debug`, `Temp`, and `Unknown`; it returned one `Bank TEST` hit and four
`PLACEHOLDER` hits. That closes the simplest unlinked-string route to an
obviously named hidden test quest.

Representative placeholder names are `Wire Wraps`, `Shock Cores`, `Swivel
Turrets`, `Marrow Dust`, `Grafted Bones`, `Stasis Disruptors`, `Anti-Grav
Nodes`, `Thread-Metal Strands`, and `Force Harnesses`. All 37 have nonzero
active definition handles. Their bucket is `BUCKET_MISSION`, not a normal
weapon/armor bucket.

The 68 final-manifest omissions cluster in raw ranges `0x8e59..0x8e7a`,
`0x90fb..0x91e0`, `0x94fa..0x9509`, `0x9685..0x96a3`, and
`0x98fa..0x990c`. Package extraction confirmed all 68 corresponding third-word
handles are complete `0x80801806` definitions. Their readable display bridge
was not resolved in this pass. They remain strong targets for later package
name work, but assigning names or claiming unreleased status now would exceed
the evidence.

Several amusing names were excluded after validation. `I PROTEST` has a
contemporary retail drop report on Bungie's forum, the Häkke/Omolon test guns
are Gunsmith field-test weapons, and `Teacup Tempest` is released Rise of Iron
gear. These checks are why the durable current note describes only package
facts rather than calling all odd names cut content.

## Showcase implementation

Added a named `d1-showcase` v2 seed. It calls the unchanged
`tower-solo-gold` base seed, then idempotently persists:

- 14 iconic active weapon identities across the ten primary, two special, and
  two heavy selected-reference slots; and
- seven live-presented quest identities at selected slots `278..284`, mixing
  original destination introductions with expansion/campaign finales.

The curated weapons include Fatebringer, Vex Mythoclast, Thorn, The Last Word,
Hawkmoon, Touch of Malice, Black Hammer, Ice Breaker, Gjallarhorn, and Sleeper
Simulant. The quest page includes The Dark Beyond, A Stranger's Call, Talk to
Ikora, The Black Garden, The Wakening, Queen's Ransom, and Regicide. Keeping
the live-proven `Talk to Ikora` step at slot `280` also demonstrates the
alternating green/purple Ikora Tower marker. Exact IDs are recorded in
`notes/package-item-quest-showcase.md` and in the seed source.

Expanded the first-class quest definition registry with the previously tested
terminal and Ikora identities, including the proven `0x1d8b` Fruit of the
Garden tail and inferred `0x1bc3` Chamber of Night tail. The expansion finale
rows whose tails remain unknown are represented explicitly with zero.

The curiosities were not placed into UI-visible slots. A later live experiment
should first identify safe currency/material/mission selected-reference slots
and a suitable item-instance template; injecting the test currency into the
Glimmer bucket without that proof is not appropriate for the ready-to-demo
seed.

## Verification

- `python3 -m py_compile tools/find_package_showcase_candidates.py`
- full local scan reproduced counts `6557 / 6489 / 68 / 54 / 40`
- QuickTag localized-string scan covered 903,390 cached tags and resolved the
  complete `Bank TEST` display row while returning no exact test-quest label
- `go test ./v2/internal/db ./v2/internal/bap`
- DB tests prove `tower-solo-gold` remains two items and `d1-showcase` is
  idempotently 23 rows (two fixture items plus 14 weapons and seven quests)
- projector test proves the named seed produces a parseable 44-child
  selected-character resource with Gjallarhorn, tailed Black Garden, and
  zero-tail Regicide runtime rows
- `git diff --check`

## 2026-08-05 live RPCS3 addendum

The initial full showcase projection reached orbit and presented the Venus
destination-reveal modal, but opening the character page left the primary
bucket on a permanent loading spinner. A quest-only projection loaded normally
and displayed both quest pages, isolating the failure to the weapon overlay.

Two independent coherence problems were found:

1. DB-only weapon rows were cloned from the first 155-byte runtime item in the
   selected-character fixture. That row is compact kind `0x82c6`, not a weapon.
   The projector now clones the capture-backed Khvostov `0x8e0e` row for
   primary/special/heavy DB items. A unit test compares the complete rewritten
   Gjallarhorn body to that captured weapon template.
2. The seed assigned Fatebringer and Vex Mythoclast to selected slots 93 and
   94 even though the fixture already uses those slots for Khvostov and
   Marshal-A. A one-Fatebringer probe in free slot 95 rendered correctly. The
   final seed therefore rewrites those two captured runtime instances in place
   to Fatebringer and Vex, then appends the other primaries only in slots
   95..102.

The corrected full seed live-rendered the ten-item primary grid and item cards
for Vex Mythoclast, Fatebringer, Thorn, The Last Word, and Vision of
Confluence. The seven quests rendered across two pages. A Stranger's Call
caused the expected `VENUS: ISHTAR SINK — DESTINATION REVEALED` modal. The
normal Inventory tab also rendered its four materials and one consumable.

The capture-backed Titan is level 2, so native special/heavy buckets remain
locked. A final focused run rewrote the two unlocked captured primary
instances to Gjallarhorn and Ice Breaker. Both displayed correct exotic cards,
weapon classes, icons, flavor text, and held models. This was a presentation
probe, not a claim that those item types use primary slots in the final seed.

After the in-place primary rewrite, the correct seed totals supersede the
earlier pre-live numbers above: 21 persisted items and a 42-child selected
character projection. The automated DB/BAP tests were updated accordingly.
