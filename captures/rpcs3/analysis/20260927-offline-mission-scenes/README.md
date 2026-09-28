# Offline mission scenes and Lair command composition

September 27, 2026. These are generated-server comparisons with hardware
retail observations, not live acceptance. No production behavior was changed.

`mission-corpus.json` records six independent source pcaps and decrypted hashes.
The `capture` members are paths within the remote audit workspace; the
`retail_source` members identify durable repository sources. Decrypt the latter
with `tools/ps3_decrypt_capture.py` when recreating missing derivatives; never
publish its secret summary. July27/29 derivatives were previously produced for
the September14 strike analysis. September11 was decrypted for this stage.

The September11 Patrol run was held out from initial comparison development,
then evaluated without changing scene policy. Its pcap contains PS3 TCP SYNs to
`172.97.56.116:7501` and `172.97.56.156:30001`; it is retail traffic, not the
September13 local multiplayer trial. Its capture LOG describes a clean Patrol
load and Mothyards transition. It is no longer an unused holdout.

## Scene coverage

The opt-in Go diagnostic performs an owned selected-account admission, then
calls the current destination builder. It supplies no captured authority or
sensed state. Seed `0x8123456789abcdef` is a declared test input; character
identity comes from the admitted disposable account. These are direct builder
checks, not historical primary/auxiliary client dispatch or prior gameplay.

| Scene | Retail run/frame | Generated / retail records | Complete records exactly equal |
| --- | --- | ---: | ---: |
| Restoration Dock | June16 / 3640 | 96 / 100 | 2 |
| Dark Lunar | June16 / 46221 | 113 / 117 | 12 |
| Warmind Terrestrial | June16 / 58400 | 120 / 124 | 4 |
| Steppes | July30 / 13663 | 285 / 285 | 86 |
| Steppes | September11 / 1736 | 285 / 285 | 86 |
| Mothyards | September11 / 2331 | 341 / 341 | 129 |
| Venus | July28 / 13966 | 280 / 280 | 73 |
| Refinery | July27 / 3145 | 170 / 179 | 76 |
| Refinery | July29 / 2396 | 170 / 179 | 76 |
| Blast | July27 / 8770 | 121 / 131 | 68 |

These counts are an inventory, not a pass rate. Complete comparisons retain
reset flags, optional field presence, unknown fields, publication grouping,
clock/seed differences and sensed tails. `mission-scene-summary.json` gives
native decode boundaries, family counts and the full report hash.

Both Refinery runs agree on the differing coverage: eight `fe8501fa` sequences
and its family33 controller are absent from the selected authored scene.
Blast additionally omits `4c63792c:33:67`. The three story scenes omit
`51f665ba:33:30`, `6071a5f0:17:17`, and `bdf3e29c:17:26,30`.
These belong to other/global registry state in retail's retained union; no
new unconditional roster entries were added. Whether an earlier publication
must retain each dependency needs a complete transition trace.

Public authored identity coverage holds for all four comparisons, including
the independent Steppes run. Retail population demand and seeds differ from
the explicitly reconstructed solo population policy. We did not tune that
policy. Many retail objects also explicitly publish defaults and observations
that generated reset-only records delegate to native initialization. They
remain differences, not normalized equivalences.

## Lair command/state coverage

`TestOfflineMissionEffectsAudit` sends 18 named policy effects through the
actual common `projectStoryCommands` path after owned admission. A bounded
outbound sink acknowledges its batches; no network writer or gameplay sensor
gate is simulated. Stimuli cover approach/barrier, selected wave activations,
all three wave completions, Blast objective, Walker activation/routes/release
and departure. Intermediate combat events are deliberately omitted.

The independent oracle is the July27 authority extract
`captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl`, whose
original frame/schema/extent provenance remains intact. Across 113 last
publications per effect, every reference target is emitted and no additional
target appears. Only two complete records match exactly; fuller retained
authority, resets, clocks and seeds account for substantial differences.
The report does not infer retained-state equivalence merely from target sets.

Native objective offsets `+30/+34` independently decode to `Completed/Required`:
the emitted completion commands, subsequent nonreset refresh, and fresh reset
re-entry each preserve **1/3, 2/3 and 3/3**. The summary retains wire codes
biased by `0x80000000` and the actual reset bits, not an assertion against Go
state. Grouping/order inventories remain visible for every effect.

A specific unresolved discrepancy: fresh Blast initialization sends the null
family37 passenger scalar `Unknown00=1`, then attach/release sends `2/3`.
Retail has `0→1→2`; the direct checkpoint template starts at `0`. Shared
`applyMissionSensorCommand` increments on a first publication even when the
actor reference is null. The scalar's consumer is still unidentified (see
the Lair migration log); no claim of semantic equivalence or breakage is made,
and it was not changed only to force numerical parity.

## Bounds and reproduction

`tools/offline_schema_record.py` reads native descriptors directly from the
CA1.24 ELF, using established scalar/vector/array layouts. Actor type38 uses
the earlier independent actor decoder. Dynamic tagged values (native types34,
38,41) outside that actor decoder fail explicitly and remain unclassified;
captured sensed tails remain raw. No new Ghidra session or gameplay ran.
ELF SHA256: `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Full outputs are retained on the owned a3950x audit workspace under
`mission-scenes.jsonl`, `mission-effects.jsonl`, `mission-comparison.json`,
and `mission-effects-comparison.json`. Their hashes are in the compact reports.
Commands are documented in `tools/README.md`; source/check provenance is in
`progress_logs/2026-09-27-offline-mission-scene-audit.md`.

Not covered here: story dynamic objective/result composition beyond migration
one-offs; a second independent story/Venus run; a second Blast/Walker run;
public Shore retail comparison; late Sepiks results; full companion-lease
dispatch and historical transition dependency retention. Checkpoint templates
were generated and existing state/identity/reward regressions rerun, but this
stage does not claim independent whole-checkpoint parity. Guardian's existing
two-run evidence is reused; missing first-drop troops remain unexplained.
