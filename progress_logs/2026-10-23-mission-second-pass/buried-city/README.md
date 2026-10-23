# The Buried City — second offline pass

No production change was selected. This pass separates the final interaction,
machine geometry and cage owners, and recovers the cage's local retirement
action. That new lifecycle finding does not establish distinct server anchors
for the missing 14→17→15 sequence chain. The registered route still reaches
postgame, with all 329 presentation emissions equal to the accepted prior export.

The three preimplementation questions and outcomes are retained in
[hypotheses.json](hypotheses.json). No RPCS3, commit or push was performed.

## Machine owners and native lifecycle

The fresh [source contract](machine-source-contract.json.gz) distinguishes four
mission objects:

| F4 index | Source owner | Placement or binding |
| --- | --- | --- |
|24|`o_penthouse_ai_dummy`|Entity 80d12b75, DeviceGroup `dg_penthouse_ai`|
|25|`o_ghost_bottom_cage`|Entity 80d00ad2 at Z−63.3906, no placement arguments|
|26|`o_ghost_top_cage`|Same entity 80d00ad2 at Z−61.0906, no placement arguments|
|27|Final interaction wrapper|Entity 80d13844, unresolved 80802ba8 override; no `dg_penthouse_ai` override|

The two cage entities share event component `80aaf178`, outside the original
Family 5-only audio inventory. It owns local audio descriptor `80aaadf1` and an
enter-range [1,1] trigger on input `02410496`. Source bindings connect that input
through read-only expression channel 2 of `80aaadf3` to a getter supplied by
component `80aaae2a`. It is a genuine local getter transition, distinct from an
F4 target echo. Its exact native quantity is not renamed as animation progress.

The range branch invokes action `80802b6b`, dispatch 35, with flags `000100` at
payload+1d/+1e/+1f. The [bounded native contract](dispatch35-contract.json) joins
registration 004510b0/004510c0 through copier 001ee294 to OPD 01858490 and handler
`00454904..00454a28`. The [complete raw/decompiled evidence](dispatch35-handler.log.gz)
retains instruction bytes, range hash, program hash and discarded-analysis
receipt. The handler reads those flag bytes and invokes entity/group lifecycle
routines, including 0013f4b8 and 00212eb0. Existing independent entity-removal
contracts corroborate those calls. No direct C12 or Family5 completion publisher
appears in this bounded handler.

This explains a local retirement producer. It does not assign one cage's
retirement to speech 14 and the other's to SFX 17. Their template and overrides
are identical despite different positions. Removal may affect the ordinary F4
live-entity getter; that getter alone does not establish an independently
qualified mission speech stage. Local cage audio ownership is now explicit,
but descriptor 80aaadf1 has not received a new waveform/bank/action qualification.
It is not credited as the mission's separate SFX 17 descriptor 80d0058e.

The current producer enables the AI dummy and both cages together after the
earned machine interaction, sends their existing motion target 1, and publishes
existing 15/completion immediately. Reassigning sequential starts would need a
source-qualified stage producer and a migration policy. The recovered cleanup
branch alone supplies neither. No arbitrary cage sequence, copied elapsed wait
or additional sound producer was added.

## Ending and population questions

Fresh literal config reads preserve the original chain:

- 14 is mode 0, duration 3.36, without prerequisites.
- 17 is mode 2, duration 13.123, requiring 14.
- 15 is mode 2, duration 8.552, requiring 17.

The source event graphs retain immediate action starts; no newly discovered
internal delay safely serializes the three server activations. Established
mode 2 semantics keep the original authority age while waiting. Coarming the
chain can therefore seek later finite clips past their beginning. A local
retirement is not a proven speech-completion queue. Existing 15 remains intact,
and 14/17 remain explicit gaps.

The complete selected source re-export retains 398 unique F5, no F6/F11/F40 and
no F22, with no missing tags. Thus no authored Family22 physical-current getter
supplies the missing endpoint here. Existing Family4 dynamic device feedback
echoes targets and applied revisions, not interpolation progress; it is not an
alternative stage clock.

The [population review](population-review.json) retains all 39 private squads:
34 dynamic groups and five fixed-actor parents. Optional Atrium populations
stay optional. No new group identity omission was established. Source tiers
remain alternatives, while counts and routing remain reconstructed policy.
The prior bounded search did not find a full original retail 195 stream, so this
pass claims no new positive-demand or exact wave-timing oracle.

## Recording and source coverage

The [new viewing manifest](viewing-manifest.json.gz) pins 41 newly reviewed
source frames at 2-second cadence: [IGN 875–919](context/ign-machine.jpg) and
[RadBrad 715–749](context/radbrad-machine.jpg). These retained continuous
pre-TTK recordings show cage/electrical changes and later completion. They do
not identify a native controller lifetime or register video seconds to a server
clock. The RadBrad source is the existing video-only file; its separately
acquired same-ID audio was not substituted into this visual review.

The [modern transcript](https://www.ishtar-collective.net/transcripts/the-buried-city)
was rechecked for phrase order. Its underlying edited montage remains an asset
identity source, not a continuous timing discriminator. Prior full-route and
dense first-room reviews remain preserved. This pass performs sampled visual
review, not a new listening, onset or physical animation validation.

Machine/component resources were reused from the qualified installed roster
and the prior Buried native source tree. Exact bytes and hashes are in the
source contract. Native inspection used the existing Ghidra project with
`-readOnly -noanalysis`, maximum 2 CPUs and only the leased dispatch 35 question.
Temporary decompiler normalization was discarded; the lease is released. The
analysis ELF hash is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, qualified by
[the existing patch manifest](../../patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
No game executable was imported, patched or run.

## Validation and handoff

The focused registered game/BAP/recovery cohort passes 88 named cases/subcases
across 31 top-level tests, including the unchanged archive-only v2 exporter.
The plain production server build exits 0. The root-leased build lane used
`GOMAXPROCS=2`, shared warm cache and exclusive temp state, and was released
after compilation. The [complete test log](focused-tests.jsonl.gz),
[current runtime](runtime-current.json.gz), [commands](commands.json) and
[comparison](comparison.json) retain the exact boundaries.

All 329 Family5 emissions equal the accepted prior export. Both population
exports contain 172 records: 46 raw records are equal, and 126 F1 records differ
only in decoded `SpawnSeed` field 6. Every other decoded authority field matches.
Fresh seeds can select different authored alternatives; this is not a claim of
identical physical spawns. No oracle was rewritten to suppress that variation.

The same qualified audio ledger and coverage produce unchanged
[feedback](audio-feedback.json.gz): six compatible direct primary emissions,
three missing primary emissions and three possible unresolved music bindings.
The missing 14/17 evidence remains visible. These counts establish neither
native handle acceptance nor audibility, onset or causal timing.

[Source pins](source-receipt.json.gz) compare all 3,626 immutable baseline files,
excluding generated `__pycache__`; none differ. The only addition is the
unchanged archived v2 exporter. The [production patch](production.patch) is
empty. [Handoff hashes](handoff.json) identify the exact reconstructible overlay
and exclusive scratch/media paths. No full repository archive was created;
scratch remains for root review.

The useful new discriminator is the cage's native getter/range/removal branch,
with its own local audio. Distinct-stage attribution remains missing. Keeping
that boundary explicit avoids converting local cleanup or a target echo into
an invented narration callback.
