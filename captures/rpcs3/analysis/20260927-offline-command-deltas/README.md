# Shared mission command publication — September 27, 2026

Ordinary commands now publish their resolved sparse change. Retained authority
remains the source for refresh, reset and re-entry. This shared correction covers
Guardian, story and Lair; it does not change authored encounter policy or packet
grouping. No gameplay process was started.

## Causal and wire comparisons

Before/after runs use the actual captured-input Guardian handler, 1,200 inputs
per independent run, with owned admission and successful transport observers.
Neither run is an unseen holdout: both were used by preceding stages.

| Publication | Before | After | Independent retail evidence |
| --- | ---: | ---: | --- |
| First-drop actor route | 910 bits | 308 bits | May 28 frame 2337, byte-identical |
| First-drop actor cohort | 1,000 bits | 104 bits | May 28 frame 2339, byte-identical |
| First-drop squad demand/routing | 157 bits | 71 bits | May 28 frame 2339 and July 30 frame 4510, byte-identical |
| Actor unload | 858 bits | 517 bits | May 28 frame 2366 and July 30 frame 4548, byte-identical |
| Performance arguments, one pair | 167 bits | 71 bits | Corresponding independent records in both runs, byte-identical |
| Guardian objective waypoint update | 2,536 bits | 2,481 bits | May 28 frame 945 and July 30 frame 3254, byte-identical |
| Lair wave progress | 3,160 bits | 50 bits | July 27 wave-one and wave-two command records, byte-identical |
| Lair Walker route | 603 bits | 148 bits | July 27 command records, byte-identical |

The cohort delta omits prior activation generation, route and command vector.
The demand delta omits prior AI objective and other retained optional fields.
Performance argument updates omit the retained task, while task updates still
publish their newly resolved generation. Objective progress omits unchanged
phase, waypoint and other initialized fields. Required wire scalars remain.

Independent reconstruction finds **identical before/after retained state** at
all 189 May and 210 July actor/squad publication checkpoints, plus 19,130 May
and 18,803 July objective/performance records. Counts include repeated scene
snapshots; they are not numbers of independent encounters. Each run has 19
changed performance records that now exactly match retail, including larger
argument vectors reduced from 231/295/359 to 135/199/263 bits.

The Lair diagnostic executes 18 actual projector effects with explicit domain
inputs. Its generated initial scene is independently decoded, followed by every
command delta. Across 39 touched-controller observations per snapshot mode, the
accumulated state equals the emitted refresh and reset/re-entry state. Those
snapshots are unchanged from baseline. This covers squad, actor, objective and
performance families; it is not a full gameplay or checkpoint admission replay.
The July 27 effect source is one independent run; earlier July 29 overlap was
scene-level evidence and is not claimed as a second full effect sequence here.

The complete Dark Within adapter/results/retry comparison also remains unchanged
across all ten milestones. Current reward-policy persistence/idempotency still
passes. It is not independent retail award-policy parity.

## Shared state and atomicity corrections

`missionSensorApplication` carries retained authority and publication separately.
Resolution happens before publication: clocks, seeds, revisions, starting cursor
and cohort generations are not discarded by serializing raw input. First-time
commands publish all resolved known initial state. An omitted first objective
phase now delegates to the native constructor instead of inventing phase zero.

Actor and tutorial (NUX) counted optional arrays use one retention helper. Active
omission, explicit empty selection, array shrink, zero count and regrowth remain
distinct. Inactive capacity never raises the serialized count. Newly active
retained slots are published on growth so reset clients recover values that
cannot be represented in their earlier smaller-count snapshot. Both vectors of
NUX state now avoid filling the caller's slices in place.

Story/Lair and Guardian prepare whole effects against detached authority before
committing. Public-world mirrors update only at commit, after every payload is
validated. Sensed maps are also detached under the owner lock. Failed later
commands leave live authority, shared world state, clocks and delivery untouched.
Committed-state-before-send behavior is preserved: a retired failed transport
recovers through a fresh retained snapshot, not a second command revision.

The strengthened late-invalid-effect regression fails on the baseline world
cache leak. Separate baseline probes fail for NUX input alias mutation and lost
inactive tail; all pass with the correction. Permanent tests inspect emitted
cohort/progress/clear/task records, reset progress and retained unload slot 3,
as well as duplicate effects, fresh phase omission and failure atomicity. No
large golden byte arrays were added.

## Remaining differences and provenance

July combines the first-drop actor route and cohort in one record; generation
still publishes them separately. Both retail runs combine records differently
from generated S05 messages. May retains 12 explicit retail/generated field
differences at the loaded/unloaded checkpoints; July retains three. These
include initial transform and optional-default presence; they
are preserved in the JSON reports, not normalized. Matching deltas and retained
state do not establish callback timing, client acceptance or the cause of the
missing first-drop troops.

Dark Within phase 2 → 3, lifetime `Unknown4C4`, objective constructor omissions,
Lair passenger scalar semantics and missing scene dependency publications remain
open. This stage did not investigate those fields or add new native RE.

Sources:

- May 28 corrected full mission: `captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl`, SHA256 `cd54a5a73301b093e118411e7e5879d569a4ccbed24613222af64742d09910ac`.
- July 30 connection 1: `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`, SHA256 `3d57d29347e62609ac18883943a3865703539d4c7b655f9938eac311e78897ae`.
- June 16 Dark Within: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, SHA256 `f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099`.
- Lair source catalog and exact independent-run provenance: `captures/rpcs3/analysis/20260927-offline-mission-scenes/README.md` and `mission-corpus.json`.

The independent decoder uses CA 1.24 ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Native optional-array/cursor evidence is retained in the earlier encounter audit;
no Ghidra container was started in this stage.

The two Guardian JSON reports preserve changed native fields, raw record sizes,
exact reference frame matches and remaining retail differences. Lair and Dark
summaries link full remote reports by SHA256. Full queues and report payloads
remain in the owned a3950x workspace; no expected response is installed in
production state. Reproduction commands are in `tools/README.md`; exact checked
source and test provenance are in the accompanying progress log.
