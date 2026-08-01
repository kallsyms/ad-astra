# 2026-07-31 Reef Destination Unlock

## Question

Determine whether the Reef remains unlocked because a Fruit-of-the-Garden
quest step is present in the active character quest log, or because a separate
piece of character-login state records the unlock.

This work followed the earlier destination experiments documented in
`progress_logs/2026-06-25-destination-unlock-research.md` and
`progress_logs/2026-07-26-destination-terminal-quests-ikora-marker.md`.
Those experiments established two important boundaries:

- the exact `0x98c1` / The Dark Beyond runtime row and selected reference are
  sufficient for the first Moon node;
- the exact `0x98dc` / A Stranger's Call pair is sufficient for Venus;
- arbitrary late/finale quest rows, including a synthetic Black Garden row,
  are not a universal unlock switch.

## Retail Capture Timeline

The annotated hardware run
`captures/ps3/traffic/20260730-222358/LOG` records:

- `23:39:55`: quest-progress flash that the user expected to unlock Reef;
- `23:40:46`: first load into the Reef.

The nearest server-to-client progression update is frame order `37034` at
approximately `23:39:50` PDT. It advances a selected-character quest/runtime
row:

| State | Raw kind | Public hash | Runtime key | Tail |
| --- | --- | --- | --- | --- |
| Before | `0x98e1` | `0x7f355fc4` | same progressing item | pre-transition |
| After | `0x98e2` | `0x46a22716` | `0x60000019d7d7cb43` | `0x1cbb` |

The timing supports Fruit-of-the-Garden progression as the event that causes
the retail server to set the Reef unlock. It does not by itself prove that the
active quest row is how the client later remembers or evaluates that unlock.

The following clean login,
`captures/ps3/traffic/20260731-002503`, was explicitly recorded after Reef was
unlocked. Its selected-character inventory is frame order `152`, payload
length `30407`, with `60` children. Its visible Fruit-of-the-Garden row is:

- raw kind `0x98e6` / The Black Garden;
- public hash `0x46a22710`;
- runtime key `0x60000019d7ceb518`;
- support tail `0x1cdb`;
- selected slot `279`, metadata `(1,344,2)`.

The same character's pre-unlock selected snapshot was recovered from
`captures/ps3/traffic/20260730-222358`, frame order `10848`, payload length
`31868`. It contains `0x98e0` / Eye of a Gate Lord at selected slot `280`.

## Login-State Comparison

The selected-account/account-summary child `0xb5df2907`, key
`0x4000000007bad13f`, is byte-identical in the pre-unlock and clean post-unlock
snapshots:

```text
body = 1200000000ef35ec8000004e7b3793c0
sha256 = 4db2ca4c0759bc8a22fd19ecfbed20f75ce6d4b77dcd7800be424c0f7d42f98f
```

That rules out this account-summary child as the persisted Reef switch. The
large selected-character body and multiple runtime/support rows still differ.

The complete visible high-slot quest blocks were:

| Slot | Pre-unlock kind | Post-unlock kind |
| --- | --- | --- |
| 278 | `0x98bd` | `0x98bd` |
| 279 | `0x9777` | `0x98e6` |
| 280 | `0x98e0` | `0x9779` |
| 281 | `0x97c4` | `0x97c8` |
| 282 | `0x972c` | `0x98ca` |
| 283 | `0x98f3` | `0x98f3` |
| 284 | `0x9887` | `0x9887` |

## V2 Projection Modes

Two capture-backed fixtures and four Reef projection modes were added:

- `reef_20260731_inventory`: full clean Reef-unlocked selected-character
  fixture;
- `reef_20260731_quest_98e6`: Tower baseline plus only the exact captured
  selected reference/runtime row for `0x98e6`;
- `reef_20260731_quest_block`: Tower baseline plus exact post-unlock selected
  slots `278..284` and their matching runtime rows;
- `reef_20260731_without_late_quest`: full clean Reef-unlocked snapshot with
  slots `278..284` and matching runtime rows replaced by the same character's
  pre-unlock quest block.

The clean post-unlock and pre-unlock fixtures are defined in
`v2/internal/bap/projector.go`; tests cover fixture identity, selected-reference
replacement, and matching runtime-row presence.

## Live RPCS3 A/B

Every run used the required custom RPCS3 build reported as
`0.0.41-19545`, a fresh `tower-solo-gold` database, and the v2 server. RPCS3
and the server were restarted from stopped processes for the projection
variants.

| Projection | Selected init length | Director result |
| --- | ---: | --- |
| Full clean Reef snapshot | `30407` | Reef exposed |
| Exact captured `0x98e6` only on Tower | `23905` | Reef absent; Earth+Tower only |
| Full post-unlock quest block on Tower | `24760` | Reef absent; Earth+Tower only |
| Clean Reef snapshot with pre-unlock quest block | `30407` | Reef exposed, tooltip selectable, Reef destination screen opens |

Durable screenshots:

- `captures/rpcs3/destinations/20260731-reef-unlock/full-reef-snapshot-director.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/exact-98e6-only-director.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/postunlock-quest-block-only-director.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/reef-snapshot-preunlock-quest-block-director.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/reef-destination-selected.png`

Ignored per-run traces and full-resolution screenshots remain under:

- `.d1/runlogs/reef-unlock-20260731-live-full/`
- `.d1/runlogs/reef-unlock-20260731-live-98e6/`
- `.d1/runlogs/reef-unlock-20260731-live-without-late-quest/`
- `.d1/runlogs/reef-unlock-20260731-live-quest-block/`

## Conclusion

Fruit-of-the-Garden progression appears to be the event that causes the retail
server to unlock Reef, but the visible active quest log is neither necessary
nor sufficient for the persisted Director result:

- not sufficient: exact `0x98e6`, and even all seven post-unlock visible quest
  rows with matching runtime rows, do not unlock Reef on the Tower baseline;
- not necessary: Reef remains exposed and navigable when every one of those
  rows is reverted to the same character's pre-unlock state.

The clean login therefore carries a separate Reef-unlocked value in
selected-character state outside the visible active quest slots. It is not in
the tested selected-account summary child. The exact bit, field, or opaque
runtime/support row has not yet been isolated, so the current source-of-truth
claim should remain at that boundary.

This result refines, rather than overturns, the earlier Moon/Venus findings:
some initial destination gates are directly satisfied by exact coherent quest
rows, but destination availability is not governed by one universal
"completed/late quest present" rule.

## Verification

- `go test ./v2/internal/bap ./v2/internal/debugapi`
- `go test ./...`
- `git diff --check`
- visual review of all five durable screenshots
- final `tools/rpcs3ctl.py status`: RPCS3 not running
- final listener/process check: no v2 server process or listener left running

## 2026-07-31 Addendum: Exact Packed Gate Isolation

Further live bisection replaces the earlier conclusion that the singleton was
still unknown. The durable control is in the full selected-character child
`0xeb4b8439/0x200000000ef35ec8`, outside the visible selected-reference slots.

First, an important control correction: replaying
`reef_20260730_preunlock` from a fresh v2 database exposed a selectable Reef.
That fixture's historical name is wrong; frame `10848` is not a valid
Reef-negative snapshot. Durable evidence is
`captures/rpcs3/destinations/20260731-reef-unlock/replayed-20260730-snapshot-reef-selectable.png`.

The Tower-versus-2026-07-31 selected-body bisection then produced this chain:

| Projection on Tower baseline | Live Director result |
| --- | --- |
| All 68 changed selected refs/runtime rows | Reef absent |
| All refs plus complete selected body | Reef exposed/selectable |
| Selected byte `0x3834` only | Reef absent; separate Destination Revealed banners appeared |
| Selected bytes `0x3829..0x382d` | Reef absent |
| Selected bytes `0x382f..0x3832` | Reef exposed/selectable |
| Packed 3-bit entries `51,52,54` | Reef absent |
| Packed 3-bit entries `57,58,59` | Reef exposed |
| Entry `58` alone | Reef absent |
| Entries `58,59` with entry `57` withheld | Reef absent |
| Entry `57` alone, still with changed refs | Reef exposed/selectable |

The decisive live controls removed the remaining dependencies:

- `reef_tower_selected_entry_57` starts from the untouched Tower selected
  inventory and copies only packed entry `57` from the 2026-07-31 capture. It
  exposed Tower, Venus, and Reef, and the Reef tooltip was selectable:
  `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-57-director-positive.png`
  and
  `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-57-reef-selectable.png`.
- `reef_20260731_revert_selected_entry_57` starts from the complete
  Reef-positive capture and copies only entry `57` from Tower. It removed Reef
  and Venus while Tower, Moon, Mars, Vanguard, quests, references, runtime
  rows, and every other selected-body bit remained from the captured Reef
  snapshot:
  `captures/rpcs3/destinations/20260731-reef-unlock/reef-full-revert-selected-entry-57-negative.png`.

This is a sufficient-and-necessary bit-level A/B for the tested 20,416-byte
layout. The packed value changes from `011` (`3`) to `111` (`7`), so the actual
wire delta is one bit:

```text
selected-body 3-bit sequence anchor: 0x381c * 8
entry:                             57
entry start:                       0x1c18b bits
byte / MSB-first mask:             0x3831 / 0x10
locked -> exposed:                 3 -> 7 (011 -> 111)
```

The fixture lengths also resolve the apparent July 30 contradiction. Tower,
Moon, and the July 31 Reef snapshot have 20,416-byte selected bodies. Venus
and the July 30 snapshot have 20,338-byte bodies, and byte alignment across
`0x3400..0x3c00` shows the packed sequence shifted exactly 78 bytes earlier.
The aligned short-layout entry starts at bit `0x1bf1b` (byte `0x37e3`, mask
`0x10`). Capture-backed values are:

| Snapshot | Aligned entry 57 |
| --- | ---: |
| Tower | `3` |
| Moon | `3` |
| Venus | `7` |
| 2026-07-30 Reef-positive replay | `7` |
| 2026-07-31 Reef-positive login | `7` |

An attempted short-layout July 30 reversion did not reach orbit, so that mixed
state is explicitly not counted as live negative evidence. The static aligned
value is retained as correlation; the clean Tower sufficiency and full July 31
necessity runs are the causal proof.

The current schema walker consumes only the early fields of these full
selected snapshots and leaves the region containing entry `57` in a large
residual tail. Therefore `packed entry 57` is a precise wire-level name, not
yet a resolved static schema path or semantic Bungie field name.

The result refines the quest model:

- exact active `0x98c1` and `0x98dc` quest/runtime-reference pairs remain
  sufficient for the first Moon and Venus gates respectively;
- arbitrary late quest rows remain insufficient;
- for these later snapshots, the persisted Venus/Reef map exposure is carried
  by packed entry `57`, not by the visible active quest rows;
- the timed Fruit-of-the-Garden `0x98e1 -> 0x98e2` transition may be the retail
  event that updates this field, but timing alone does not prove that write;
- Destination Revealed banners are separate state: the byte-`0x3834` probe
  displayed banners without exposing Reef.

Implementation and regression coverage now include exact entry modes, a test
that proves the projection changes only byte `0x3831` mask `0x10`, and fixture
assertions for the aligned long/short-layout values. Debug API metadata no
longer claims every experimental Reef mode is live-positive and no longer
describes the July 30 fixture as a negative pre-unlock control.

## 2026-07-31 Addendum: Mars Entry 65 And Full-Array Dreadnaught Probe

Follow-up live work extended the same packed-status analysis beyond the first
66 entries. Aligning Tower, Moon, Venus, 2026-07-30, and 2026-07-31 selected
bodies shows an exact run of `668` three-bit statuses at the existing anchor:

```text
long-layout anchor:               0x381c * 8
valid status entries:             0..667
observed values in all captures:  3 or 7
first following three-bit value:  entry 668 = 5 in all captures
```

The first-stage post-July-30 delta within entries `0..65` was
`13,18,43,47,64,65`. Live bisection produced:

| Tower projection | Result |
| --- | --- |
| Entries `13,18,43,47,64,65 = 7` | Mars reveal; Meridian Bay selectable |
| Entries `13,18,43 = 7` | Mars absent |
| Entries `47,64,65 = 7` | Mars reveal |
| Entry `47 = 7` | Mars absent |
| Entries `64,65 = 7` | Mars reveal |
| Entry `64 = 7` | Mars absent |
| Entry `65 = 7` | Mars reveal; Meridian Bay selectable |

Entry `65` starts at long-layout body bit `0x1c1a3`, byte `0x3834`, bit index
`3`, so the only changed wire bit is MSB-first mask `0x10`. The sufficiency
evidence is:

- `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-65-mars-reveal.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-65-mars-selectable.png`

The inverse mode, `reef_20260731_revert_selected_entry_65`, starts from the
complete 2026-07-31 Mars-positive snapshot and changes only entry `65` from
`7` to Tower's `3`. Mars disappears, while Venus, Reef, Moon, Earth, Tower,
and Vanguard remain:

- `captures/rpcs3/destinations/20260731-reef-unlock/reef-full-revert-selected-entry-65-mars-negative.png`

This proves entry `65` sufficient and necessary for Mars on the tested
20,416-byte layout. It also resolves the earlier whole-byte `0x3834` probe:
that byte contains entry 65's causal bit, so the Mars Destination Revealed
banner was not evidence for an independent generic reveal-only field.

For the Dreadnaught, mode `reef_tower_selected_all_entries_7` sets every one of
the `668` statuses to `7` on Tower. The client showed Venus and Mars reveal
cards and the Director exposed Venus, Reef, Moon, Mars, Earth, and Tower, but
there was no Dreadnaught reveal or Director icon:

- `captures/rpcs3/destinations/20260731-reef-unlock/tower-all-668-entries-7-venus-reveal.png`
- `captures/rpcs3/destinations/20260731-reef-unlock/tower-all-668-entries-7-director-no-dreadnaught.png`

This is a strong negative for a simple Dreadnaught status in this array. It
does not prove the array is irrelevant to a multi-field Dreadnaught check; it
proves that saturating the complete array is not sufficient by itself. The
next Dreadnaught search should prioritize Taken King quest/runtime references,
account/entitlement state, or another selected-character field.

Verification after the implementation update:

```sh
go test ./v2/internal/bap ./v2/internal/debugapi
go test ./...
git diff --check
python3 tools/rpcs3ctl.py status
```

## 2026-07-31 Addendum: Correction To The 668-Entry Boundary

The preceding addendum's claim that the packed sequence ends at entry `667`
was disproved later the same day. The apparent `668`-entry run was an artifact
of an exploratory scan boundary, not a wire boundary. The selected-character
layout reserves `2048` three-bit source slots, and active 1.24 mapping row
`0x80a5f249` (`ps3_investment_globals_012f_4`) contains `1628` source-slot to
runtime-unlock records. Captured values after slot `667` are real:

- Tower-to-Moon later differences: `677,682,685,686,696,703,793`.
- Tower-to-Reef later differences:
  `677,682,685,686,696,703,704,793,896,1473,1475,1486,1487,1490,1498,1501`.

The all-`668=7` run therefore proves only that prefix `0..667` is insufficient
for the Dreadnaught. It is not a negative for the complete source array.

Static package joining maps Activity node `0x0110` / `The Dreadnaught` direct
simple requirement runtime ID `0x0ecf` to selected-character source slot
`879`. Two clean custom-build RPCS3 probes then produced stronger and more
specific negatives:

| Projection | Live result | Evidence |
| --- | --- | --- |
| Only slot `879=7` on Tower | Earth+Tower; Dreadnaught absent | `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-879-dreadnaught-negative.png` |
| All decoded Taken King campaign simple slots `469,470,871..880=7` | Earth+Tower; Dreadnaught and Crucible absent | `captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-ttk-simple-requirements-negative.png` |

A blanket `2048=7` diagnostic was accepted during login but is not a valid
completion state. It replayed the Mars intro cinematic and ended with an
Urchin activity rejection before a usable Director verdict:

- `captures/rpcs3/destinations/20260731-reef-unlock/tower-all-2048-entries-7-activity-rejected-urchin.png`

Ghidra analysis described in
`progress_logs/2026-07-31-director-unlock-rendering.md` explains why the direct
simple flags are insufficient: the Director also consumes a live top-level
node list and postfix compound child expressions. Crucible nodes have no
simple requirement rows at all, while Dreadnaught needs additional
compound/live-list state beyond its campaign simple gates.

## 2026-07-31 Addendum: Five-Entry Anchor Correction

Later binary/table joining and a live PINE A/B corrected the packed sequence
anchor. The long-layout diagnostic anchor used above (`0x381c * 8`) is source
slot `5`, not source slot `0`; the true source-slot-zero bit is `0x1c0d1`, 15
bits earlier. Old diagnostic entry `N` therefore maps to actual source slot
`N+5`.

The live conclusions for the physical bits remain valid, but their static slot
names change:

- old entry `57` is source slot `62`, public flag `0x8e61ff49`, runtime
  `0x00aa` (Venus/Reef);
- old entry `65` is source slot `70`, public flag `0xc08af40b`, runtime
  `0x00b9` (Mars).

Runtime `0x00b9` occurs in the active Director compound-expression set, so the
Mars bit now has an end-to-end binary path. The old search for runtime
`0x00af` joined the physical bit to the wrong table row.

This correction withdraws the Dreadnaught source-slot negative. The mode named
entry `879` changed actual source slot `884`; source slot `879` requires old
diagnostic entry `874`. The old-anchor all-2048 mode also overwrote five fields
after the real 2048-slot array and left slots `0..4` unchanged, explaining why
its intro-cinematic/Urchin result is invalid.

The six-short character-state array previously labelled the live top-level
Director list was also disproved by PINE: it remained empty in both the
Earth+Tower baseline and a Mars-visible old-entry-65 run. Its semantics remain
unresolved.

## 2026-07-31 Addendum: Corrected Source Slot 879 Is Still Insufficient

The withdrawn Dreadnaught singleton was rerun with the five-entry anchor error
fixed. The v2 mode now writes actual source slot `879=7` at body bit `0x1cb1e`,
which is historical diagnostic entry `874`, and unit coverage verifies that
exact physical target. A fresh custom-build RPCS3 session accepted the
23,905-byte selected-character projection and reached orbit without a reveal
card or activity rejection.

The opened Director still showed only Earth and Tower. No Dreadnaught icon was
present:

- `captures/rpcs3/destinations/20260731-reef-unlock/corrected-source-slot-879-dreadnaught-negative.png`

Therefore actual source slot `879` is live-proven insufficient by itself. The
corrected multi-slot Taken King campaign mode has not been live-retested, so
the old campaign-set screenshot remains withdrawn as evidence about the named
source slots.

## 2026-07-31 Addendum: Corrected Taken King Campaign-Set Retry

The corrected multi-slot mode was live-retested after the five-source-slot
anchor correction. A fresh `tower-solo-gold` v2 database used projection mode
`reef_tower_selected_taken_king_campaign_entries_7`, which writes exact source
slots `469`, `470`, and `871..880` to raw value `7` at the true source-slot-zero
anchor. Pre-boot debug API reads confirmed representative slots `469`, `470`,
`871`, `879`, and `880` all projected as `7`.

RPCS3 used custom build `0.0.41-19545` and marker-free
`EBOOT.1.24.signon8443.signedmanifest.elf`. The server sent the selected-
character initialization as BAP `0x007b`, context `2`, payload length `23905`.
The client reached orbit normally without an intro cinematic or activity
rejection, and the Director opened successfully.

The Director contained only Earth and Tower. The Dreadnaught was absent, so
all known Taken King campaign direct simple-requirement slots together are
insufficient. The remaining control must be in compound child expressions
and/or other Director materialization state rather than another correction to
these direct source-slot addresses.

Durable evidence:

- `captures/rpcs3/destinations/20260731-reef-unlock/corrected-taken-king-campaign-slots-dreadnaught-negative.png`
- SHA-256 `9931e70c679ccb9f18dcfb333dc05a13e0bfd6147eb4a7cbc0efbfa7e75e3f78`
