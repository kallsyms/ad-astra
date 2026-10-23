# The World's Grave173 — combined offline AV reconstruction

Ordinary activity173/dd37b126 only. This pass adds the missing Hall approach
encounters, separates the entry-tunnel Thrall from pool defense, restores a
source-qualified late Cleaver pair, adds six narrative controllers, and restores
capture-grounded strength music. No RPCS3/gameplay acceptance, commit or push.

## Recording and source coverage

[recordings.json](recordings.json) pins complete video/audio paths, hashes,
version limitations and source-clock mapping. Primary
[s-b1evPYdfQ](https://www.youtube.com/watch?v=s-b1evPYdfQ) is Sheaffer117's
2015-10-10 PS4 Moon walkthrough, **Worlds150–825s only**; the later Sword portion
is excluded. Secondary [o7MrZPRu-Zc](https://www.youtube.com/watch?v=o7MrZPRu-Zc)
is LVnative's 2017 upload, complete Director launch through orbit. Exact builds,
ordinary Director aliases and difficulty are unverified. Commentary and the
secondary's royalty-free-music description limit music inference. Primary TTK
footage and installed PS3 1.24 identities are distinct source qualifications.

Both mission scopes received coarse deterministic frame review, then dense
console/defense review; full PCM was fingerprint-scanned. This is sampled visual
coverage, not continuous playback of every second. Reviewed sample paths/hashes
and deterministic access are in [reviewed-frames.json.gz](reviewed-frames.json.gz).
Camera occlusion and intervals between samples do not prove full enemy census,
exact arrival time or clearance. Media0=YouTube0, rate1; no server clock mapping.

Independent guides:
[Prima](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/the-worlds-grave),
[GamerGuides](https://www.gamerguides.com/destiny/guide/walkthrough/moon/the-worlds-grave/the-objective-is-to-),
and [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-worlds-grave).
Both describe the Hall fights, Kranox/key, Ghost console and three defense waves.
Prima independently identifies two right-side Cleavers late. Its normal eight
Thrall versus heroic12 and different next-wave rule are retained as version/
difficulty limits; eight was not fabricated by combining convenient source slots.

Installed scenario80d4c023 and source metadata are frozen in
[testdata supplement](../../../testdata/research/ps3/analysis/20261022-worlds-grave-av/source-contract.json).
The older October11 fixture is unchanged. The new supplement retains exact
candidate/entity/component/interface spans for six new actors, scoped source
controllers and spatial metadata. No Ghidra or native schema changes were needed.
[asset-preparation.json.gz](asset-preparation.json.gz) pins verified bank/payload
blocks and decoded waveform hashes. Fifteen narrative banks/24 unique references
were decoded with the corrected BE-tree parser; malformed-tree count was zero.

## Complete inventory and chosen policy

[group-inventory.json.gz](group-inventory.json.gz) preserves all314 original
scoped F1/F2 rows:36 used (18 F1 parents/18 F2 fixed members),167 public ambient,
111 unresolved private/shared-Moon rows. It preserves candidate alternatives,
configuration and scope hashes. Resource-group1/2 is not a Taken/heroic label.
Unresolved side-route, cave, exploder and dropship populations are not enabled
together to fit a guide count. Public-world producers retain their shared policy.

[presentation-family-inventory.json.gz](presentation-family-inventory.json.gz)
records every family without a music-name filter:35 F5, no F6/F11/F40. Eighteen
helper controllers,15 mission objective/wave wrappers and two global Ogre
sequences remain distinct. The complete18-helper bank bundle was scanned;
objective wrappers and the original local announcement are not silently folded
into it. [timeline.json](timeline.json) records all chosen source-relative anchors.

- Hall F29:20 and21 admit eight exact candidate groups in two spatial regions.
  Demand is finite one-per-category reconstruction, not recovered retail census.
  There is no mandatory Hall clear gate on Kranox/key progression.
- Room F1:18 `sq_m3_thrall_intro` belongs to the entrance tunnel, selector8/row6.
  Its old three-category demand moves to owned `pt_intro_thrall`, before Ghost.
  Room F1:41 and its four distinct fixed slots form the bounded pool defense;
  dynamic parent demand stays zero to avoid duplicate actors. Three ordinary
  Thrall and one Cursed Thrall are exact candidate identities; all-four allocation
  is a finite reconstruction, not proof every slot is always live in retail.
- Existing Acolyte/Wizard and final Boomer/Cleaver demand is retained. The late
  F1:37/F2:38–39 side-stair Cleavers require current qualified terminals. Old or
  future terminal reports cannot pre-earn them. No optional resident-guard clear
  gate is added to the actual Ghost ACK.
- Six exact helper rows3/5/6/9/12/15 join the shared map/source fixture. Landing
  uses fresh startup/Playing; Hall, knight-near and room narration use owned
  source reports; route12 uses fresh key-earned Grave admission; Bekenstein uses
  earned final defense. Early route anchors and the late Bekenstein anchor are
  qualified reconstructions. Bekenstein has subtitle/context support but weak
  waveform evidence. Native multi-action VO sequences retain their own delays.
- Existing cue13 now requires `pt_obj`, rather than whole-bubble entry. Travel VO
  is finite across ordinary restore. Legacy journals lacking new travel fields
  do not gain historical narration. Original key/deploy/ending and outro remain.

## Music and native capture ordering

Own config80d4c969/sequence80d4c97e/descriptor80d4c99f/bank80d4c9ad are pinned in
[strength-music-verified.json.gz](strength-music-verified.json.gz). Parameter
values are allowed-choice masks with the native predicate/State machinery,
**not wave ordinals or singleton masks**. Capture authority overrides the first
weak media-only hypothesis (4→16), which was rejected by the unchanged retail
Ghost regression. Raw peaks/nulls remain in both matcher files; unique media
179347671 and187445512 are weak context only, not proof of onset or absent cues.

Original `earth-moon-july-brackets.json/worlds-grave-terminal` proves:

1. S05@8409 carries music15, StartTick10132 and already-enabled room F29:69,
   ActivationTick10825.
2. Ghost ACK precedes VO14@8471. It does **not** change music.
3. S05@8485 re-arms F29:69 enabled/reset with ActivationTick11093. The same frame
   has mission F5:16 announcement sourced by F44:35.
4. Owned C12@8487 reports `7da1d578:F29:69 pt_bubble`.
5. S05@8496 changes music15→31 and retains StartTick10132. First pool C06 is8502.

The source trigger refers to F55:127 `strength` bubble, not a narrow new F58
crossing. Cold-enabled baseline is retained; fresh earned defense1 re-arms it,
ordinary restore does not. Its current post-Ghost report updates music31. Music
never gates gameplay. No cold-disable/new-crossing condition or first-actor
substitute is imposed. Logs pin the independent original outputs and decoding.

Owned strength-start F29:28 earns15. Restore retains the earned mask and F5 age;
completion, committed departure and committed retry use marker255. Native
secondarye3a56cdd retains Switcha26a34dd→2f056c5d, authored Stop20s, and State
reset. No independent timer, unsupported32 branch or queue assumption is added.
The unrelated State556e3739 predicate remains native, unforced.

The original F5:16/contextF44:35 announcement producer remains unjoined and is
**not** duplicated through helper17. Intro F5:0 has an authored audio action but
no adequately qualified ordinary activation/audible identity; it remains an
explicit gap. These limits are separate from strength music's captured behavior.

## Actual runtime feedback and controls

Frozen [audio-ledger.json.gz](audio-ledger.json.gz) contains217 observations:
13 independently reviewed supported VO observations,204 weak/unscored candidates.
Same frozen trusted18-controller coverage and identical eight-step driver inputs
are used before/after. No runtime timing registration is claimed.

- Intake actual registered script/projector/selected writer:7 missing compatible
  supported observations,6 compatible. Final:0 missing,13 compatible. This is
  compatible controller output, not audible/native playback acceptance.
- Removal control deletes only route12 dispatch in the remote scratch:12
  compatible/1 missing, plus real writer travel assertion failure.
- Misorder control advances31 at Ghost ACK: unchanged retail ordering regression
  and new original-C12 music test both fail. Exact source is restored afterward.
- Actual native C06@8502 continuation admits source pool actor generation1 /
  sequence3 through the real collector. Its sparse packet does not carry BODY;
  tests require no invented BODY or terminal. Duplicate/positive formation does
  not clear the wave. Full defense terminals otherwise use admitted decoder-
  boundary premises, not a claim of captured native full combat.
- Real Resume + persisted VM reopen + fresh Started retain the current pool and
  later Cleaver actor generation, entry cohort generation/seed, earned terminals,
  music31 age and native trigger tick. Pending wipe/stale cancellation/current
  cancellation preserve age. Committed departure stops; return resumes a new
  occurrence; committed retry resets the defense and allocates new fixed actors.
- Actual completion drains reward/quest commands and preserves173 identity,
  no item grant, XP2000 in slots3/5 and history57. Existing native key callback,
  Kranox, cold Ready/Started, token, cage/gate and checkpoint restrictions pass.

[validation.json](validation.json) records exact commands, passing/failing runs,
fixture dependencies, hashes and limitations. Candidate1/2 and one sparse-native
assertion failure remain documented; infrastructure failures are not acceptance.
The shared retail fixture was overlaid at root-released hashf19f703e, preserving
production guards. Its source selection and ActivityHash now match production.

## Shared edits and limits

Leases cover only Worlds six shared map/source-fixture rows, ten candidate
insertions, and the single shared game presentation test's corrected pt_obj
expectation. Existing Sword/other rows are preserved. Exact fixture:
`v2/internal/bap/testdata/earth-moon-presentation-source.json`.

No new phases were introduced, so Circle/grave checkpoint and darkness phase
sets remain unchanged and tested. Exact retail population totals, every side
route, dropship choreography, local announcement callback and intro music remain
unrecovered. Guide/recording version variation and hidden actors remain explicit.
Offline source publication tests cannot prove native audio, physical placement,
combat pacing or complete retail parity; the prior accepted gameplay evidence
is retained without relabeling it as a new run.

## 2026-10-22 final native-defense addendum

A bounded complete-S05 audit after the preceding draft recovered one additional
concurrent cohort. This addendum supersedes the earlier36-used/111-unresolved
inventory and the static pool AI estimate; earlier artifacts remain available.
[group-inventory-final.json.gz](group-inventory-final.json.gz) now has37 used
(19 F1/18 F2),167 public ambient and110 unresolved rows.
[timeline-final.json](timeline-final.json) is the final policy timeline.

[Native defense authority](native-defense-authority.json) pins ordinary selection,
original S05@8500 ID/hash and exact source fields. All24 bounded original outputs
were inspected; F1:30/41 authority occurs only8500. The corrected full derivative
is not available here, so this does not prove absence of an earlier allocation.
Rear F1:30 explicitly supplies demand[3,1], generation1 and seed1967524; the
server uses its own generation/seed. F1:41's sparse update omits demand,
generation and seed, which inherit native prior state. Omission is not a new
zero-demand instruction.

The generic schema scanner retains **encoded** scalar values. Rear routing raw6/4
is typed5/3; pool raw8/6 is typed7/5 because both enums encode -1 as0. Independent
original-record plus actual-writer tests catch copying these raw numbers into
typed commands. Pool7/5 supersedes the earlier4/2 static estimate. Fixed placed
actors still use explicit zero dynamic parent demand to avoid duplication.

Fresh Ghost admission also allocates rear Acolyte/Knight demand[3,1]. It remains
optional surviving adds through later defense waves; allocation does not prove
that all of it must die before progression. Resume retains its generation/seed,
pre-Ghost/stale reports cannot pre-earn its clear, and completion zeroes demand
without Restart or replacing its allocation. The separate source cue/music
order and all existing key/console boundaries remain unchanged. Exact candidate
F1:30 addition has a separate insertion receipt. This does not fit the guide's
eight-Thrall total or relabel a variant to satisfy it.
