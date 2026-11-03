# Existing launch and travel joins — 2026-10-27

This offline review joins original emitted packets from Guardian006 and Tower
v3 to source producers and already reviewed native imagery. It adds no live
intervention and does not establish isolated insertion, hash, load-phase or
spawn causality. Root review of these additional associations is pending.

The reproducible reader is `launch-source-joins-reader.py.txt`. It checks the
original trace and ELF hashes, follows native ELF descriptors, and requires
complete schema consumption plus zero padding for S01 globals, S0B membership
and F16 lifetime records. The membership kind is **0x0b**, not 0x04. C15 is an
explicitly limited authority-prefix decoder: Guardian frame120 is unsupported
and retained as unparsed. No result depends on that row.

The full 91-row output stays on epyc2 at
`/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/launch-source-joins-001/native-launch-joins.json`
(86,165 bytes, SHA256
`2b198c15cb5677da32c13d9fd672370151042e0f44bb5f9a8d577e945ec67a1e`).
`launch-source-joins-native-summary.json` retains representative native joins,
packet hashes, field offsets/values and the unsupported prefix row.
`launch-source-scope-proposals.jsonl` supplies one row for each of the 17 source
IDs, retaining both contexts for the shared insertion/hash declarations.

The frozen/current reconciliation is explicit in
`launch-source-frozen-current-reconciliation.json` and its exact diff. The
current activity-admission file adds only timer explanatory comments; all
non-comment source and the F16 declaration/serializer/parser are identical.
The current standalone bubble verifier contains the reviewed window-context
repair. Its `Bits` and `authority` helpers, the only imports used by this
offline reader, are byte-identical to the frozen versions. The reader ran
against the frozen helper files, so neither current delta changes its result.

## Guardian initial cinematic load

`ActivityGlobalDefinition.State` copies InitialInsertion/InitialSpawnHash into
the global pair. `Session.admitSelectedAccountCore` separately constructs the initial
cinematic MembershipLoadState goal from those same definition values.
Guardian's definition selects InitialActivityLoadCinematic, insertion113 and
hash `eaec2335`; its initial F16 producer sets MapBubble14.

| Original native event | Frame | Values |
| --- | ---: | --- |
| S0B initial membership, revision1 | 98 | GoalPhase2, goal113/eaec2335 |
| C11 before initial load | 99 | loaded map -1, revision0 |
| S01 global definition | 101 | insertion113/eaec2335, BubbleCount22 |
| S05 F16 initial authority | 104 | Phase0, MapBubble14 |
| C15 requested reference | 124 | ordinal/index113, hash eaec2335 |
| C11 loaded feedback | 138 | map14, revision5 |
| C15 Current reference | 144 | ordinal/index113, hash eaec2335 |
| S01 following Current | 149 | insertion113/eaec2335 |
| S0B goal progression | 157 / 167 | GoalPhase3 / 0, same goal113/eaec2335 |
| S05 F16 | 173 | Cinematic Phase4, MapBubble14 |
| C12 first-movie Started | 176 | exact first-movie sensor992bb471:6:1 |

C11 also briefly reports -1 at frame142 before the later settled map14 at
frame159. The initial and loaded indices are measured separately; this is not
a claim that every feedback update denotes a stable scene. Native imagery
and exact first-movie Started are already qualified by
`guardian-006-native-phase-proof.json`, `guardian-006-review.md` and the
original closed video. The measured Phase2/3 cinematic contrast starts later.

Global BubbleStates decode to 22 zero entries followed by 42 entries of -1.
This agrees with the definition's initializer. There was no isolated count,
selector or disabled-bubble contrast, so it supplies encoding/source evidence.
The checksum is measured as `8fe07299`; no integrity or visual meaning is
inferred from that equality.

## Tower ordinary travel

The already accepted route observes Current24 → 16 → 24, C11 loaded maps
3 → 2 → 3, and rendered Roni/Rahool in the corresponding settled scenes.
The new independent native decode finds **all 20 emitted S01 records retain
insertion24/hash811c9dc5**, including frame1805 after Current16 at frame1803.
The F16 records retain MapBubble -1; C11's loaded-map reports are separate.
The S0B load goal remains idle, with reference -1/hash811c9dc5.

This matches the Tower bubble path: `towerBubbleState.observe` caches the
outbound global body, `updates` resends that cached body, and
`handleTowerBubble` records Current without assigning a new global pair.
The generated selected-core path's explicit assignment from Current therefore
must not be generalized to this Tower route. These packets do not show that
hot-changing either global pair member causes travel.

At frame1801 C11 acknowledges revision7; the preceding full S0B at frame1770
actually carries revision7. On return, C11 frame1970 reports12 while the next
full S0B frame1973 carries14. Sparse memberships also appear between these
events. This supports keeping revision as a distinct feedback domain; it does
not qualify a universal acknowledgement or increment rule.

Original image paths/hashes and the corrected same-admission route verifier
are retained in `tower-boundary-review.md` and `tower-evidence-hashes.json`.
The verifier's repaired window context is not a new field result.

## Spawn-field boundary

F16 SpawnOverrideSlice and SpawnPointName decode to -1 and `811c9dc5` in both
trials. They are different fields from the global insertion/hash and the
membership load reference. Native spawn consumers00c0849c/003a9718, candidate
iteration00c16740 and group filter00c16b04 establish a source-level route for
F16 slice/group selection before fitness and collision ranking; see
`notes/static-encounter-reconstruction.md`, "Authored player spawn groups".
These trials use only defaults and establish no positive named-group choice,
position, orientation, respawn or unload/rejoin effect. Existing Lens group
evidence remains historical/source evidence until a matching serving revision
and original native contrast can be joined. No new spawn trial is proposed.

## Status limits

The evidence is suitable for reviewing explicit child/producer associations
and narrow ordinary-load observations. Insertion/hash causal behavior, bubble
count/selector behavior, F16 spawn defaults versus overrides, Valid,
VariableStateHash and checksum meaning remain unverified. The original clock,
cinematic003, cinematic006 and Tower loaded-map results retain their separate
case IDs and scopes.
