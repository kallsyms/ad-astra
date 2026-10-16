# 2026-10-15 Last Rites survival-heading verification

Scope: qualify the authored survival-entry heading identified as an observation
gap in `progress_logs/2026-10-15-hud-audit-story-timers.md`. No numeric survival
clock is supported by that retail comparison. No production Last Rites change,
phase bounce, repeated banner or replacement text was added.

## Installed source and lifecycle

Registry `8108ecad`, SHA256
`46b056a33f9304605f72ad6252835b30f72cd06bbfc55f59d7064232a7239071`,
references string container `81096009` at +18. Its SHA256 is
`0b5d78f50513f38781c8e5b116ce6dbc50429ba7bc0f2bca25e112d58c0f20d1`;
its English bank `810968af` hashes to
`a7511db1835db9a572a332259ec759bae6e523cd2322e85c068e343d3bbde41b`.

F32 `6828d1a7:32:36` is
`lens_bomb_phase.survive_taken_objective._player_objective`. Its retained raw
configuration `8109604a` is already in
`v2/internal/bap/testdata/last-rites-source-contract.json`, SHA256
`6ffd16e82b2051f381bb674625c720c91b4e226b7710ceceb0fa26c6f2f7c62a`.
Definition offset1124 +4c is category0. The sole authored20-byte text row at1264
is `4e99b2df811c9dc568646dce811c9dc500000000`: description hash4e99b2df
resolves to “Survive the Taken onslaught long enough to escape Crota's realm.”
and title68646dce to “Stay Alive”. Category0 does not use the category1/5
membership eligibility gate described in `notes/mission-objective-markers.md`.

The production script's real coffin F4 interaction ACK or qualified F63 scan
enters `survive`, sets the reconstructed future180-second deadline and emits
one objective restoration. Duplicate ACKs/scans cannot repeat the transition.
`lastRitesObjective` sets this exact controller to Phase3 and text row0, with
ShowTimer false and an inactive F32 clock. All other authored objectives are
inactive. `extract` retains exactly the same objective state; it does not bounce
the phase to redisplay the banner. Actual readmission restores once, while a
duplicate scene-ready event does not repeat restoration. Native banner fading
is a separate UI behavior, not a reason to periodically resend an activation.

The old `admitted1-preview.jpg` was about30.87 seconds after survival admission.
The `survival1-preview.jpg` is Results. Neither establishes a missing entry
heading; the primary retail1260-second frame shows STAY ALIVE and later samples
hide it. The existing audit retains the exact retail URL, timestamp and hashes.

## Focused regressions

`v2/internal/bap/last_rites_objective_test.go` joins the retained source row to
the production selection and uses ordinary authenticated admission, earned
carry/deposit/triggers, and the unchanged captured native coffin ACK through
the actual Input/projector. It checks disabled-before-entry, Phase3/row0 after
ACK, no unsupported clock, duplicate state/write stability and identical
survival/extract presentation.

`TestLastRitesSurvivalHeadingRestoresOnceAfterReadmission` in
`v2/internal/game/last_rites_test.go` checks one entry command, duplicate scan
and clock silence, one actual readmission restoration and duplicate-ready
silence. The coordinator runs these against the coherent current tree on the
shared build host; native observations below are independently scoped.

## Native trial provenance

Reserved epyc2 containers
`d1-last-rites-heading-client-20261015` and
`d1-last-rites-heading-server-20261015`, network172.31.245.0/24 and NPID
`RPCS3_3c8hMRy3CA`, with an isolated copied profile and disposable DB under
`/home/nickgregory/d1-last-rites-heading-20261015`.

Starting DB is a byte-identical copy of the already authorized audited3459
earned survival snapshot, SHA256
`28cec7fb52e374c1a56400878dbe9c874095ddb8cf6859e5b363ff8d08e29a9b`.
Its derivation from the actual captured coffin ACK and preservation of21 deaths
is documented in
`captures/ps3/analysis/20261013-last-rites-earned-survival-continuation/starting-setup/independent-release.json`.
No progress, sensor, enemy-health or completion edits are made in this trial.

The inherited audited disposable restoration binary hashes to
`96a95266da11d9bc865052cc11b3dd266daa2a77ac8f875d47847ed3ea24ffe1`.
Its private restoration is disclosed: this trial tests a fresh survival
restoration entry, not a newly earned coffin transition or a full mission.
The custom RPCS3 binary hashes to
`1f2f79e7c0af5f837973f7a8ca39742b4baa04624766ce08983377adebc80c25`;
both PPU and SPU use LLVM. Original111 containers/profile/DB remain stopped
and unchanged. Standard `tools/rpcs3ctl.py` is used through its existing
runtime-log wrapper, with fresh discover/status/network checks.

The retained binary's `last_rites.go`, `last_rites.js` and
`destination_startup.go` are byte-identical to the current tree. The shared
objective codec/retention changes rename Unknown38/2C/2C0/2C4 to
ProgressSource/ShowTimer/PlayerMask/ObjectiveCount, preserve JSON names and wire
order, and retain the same null/false/zero defaults used here. Typed PlayerMask
keeps signed32 serialization. New command deadline/guard fields are opt-in and
absent for Last Rites. This is scoped source equivalence, not validation of
the entire current server build.

A NAS profile clone was stopped before launch because per-file shader-cache
metadata was slow. Only the owned partial copy was removed; epyc2's verified
811GiB local free space allowed the isolated local clone. No existing run,
capture or profile was deleted.

## Accepted observation and closure

Compact durable evidence is
`captures/rpcs3/analysis/20261015-last-rites-heading/receipt.json`, SHA256
`b140db80900bdea15ddfac34d0e25d275965956c7f8b5f5d477d51a57c6a2f00`.
Its artifacts include the independent native decoder, compressed complete
decode, packet summary, source equivalence review, authored text-row join,
screenshot timing/state observations, small reviewed previews and stopped
earned-state audit. Full screenshot/trace/profile originals remain ignored on
the owned remote trial. No credentials or service-token bytes are published.

The complete native F12 body at frame235 reports Ready-only, content ordinal4,
at1792112660.0071054; frame276 reports fresh Started at1792112691.0993986.
F16 frame236 advertises Ready for phase4/map4, then frame278 advertises Playing.
The actual F32 survival row is Phase0 in frames186/228/231, then Phase3/row0/
ShowTimer0 in frames279 and282 at1792112691.1069164/1792112691.1648328.
All five F32 records consume exactly3160 bits with zero padding.

`previews/entry-heading.jpg` visibly shows STAY ALIVE. Its capture bracket is
4.046–5.269 seconds after actual Started; the observer's nominal4-second
schedule is not the image timestamp. `previews/natural-hide.jpg` shows ordinary
HUD with the heading hidden at28.046–29.346 seconds. All six timed observations
retain phase `survive`, survivalRevision2 and deadline1792112871102, plus
0kills/0precision/21deaths. This directly explains why a31-second screenshot
does not establish a missing heading.

Ordinary Select subsequently shows the exact authored title and description
in `previews/nav-details.jpg`. A real four-second Triangle hold produces leave
C0e frame798 at1792112791.6309953 and visible settled Orbit in
`previews/ordinary-orbit.jpg`. The capture occurs before the unfinished survival
deadline. Later Start/Circle screenshots caught black menu fades and are
explicitly excluded from positive acceptance; they do not establish settled
inventory/returned-Orbit responsiveness. No further native experiment followed.

The offline native reader consumes all63 S05 frames and415 C06 bodies with
zero refusals, using the pinned ELF descriptor reader. An initial disposable
extractor mistakenly selected a body-length byte as the row kind and refused
those unrelated rows; the retained reader instead validates the complete
selected-account envelope and reads its32-bit kind at+9. No guessed packet
offset or partial decode contributes to the accepted join.

The stopped DB advances through ordinary observations from revision3459 to4102
but preserves all scoped earned flags, unfinished phase, stats, quest38925 and
native history. Owned instance awards remain0. Session/login/resource-sequence
and game observation tables change normally; no blanket byte-equality claim is
made for the whole DB. The immutable starting clone remains28cec7; final DB
hash is `a405d7c6760f73cfd220aadc938a202b856a24bca917332b81c453b2b35de8f9`.
No health/ammo/Super/idle assist or other native memory write was applied.

Standard control stopped owned RPCS3 PID60 and reported no tracked/detected
process. Both task containers are stopped with PID0; GPU and RPCN reservation
were released to the coordinator. Original111 state remains untouched.

The current-tree test files match the shared host exactly. The coordinator's
`go test ./...` passed in
`epyc2:/home/nickgregory/d1-hud-fixes-build-20261015/full-sqlite-2.log`, SHA256
`c58a10b89accb8564fc95871075111bace6b8ed1f75ce0f099671e09ecda4605`.
The focused game survival cohort also passed in `focused-split-1.log`;
its BAP portion was blocked by a contemporaneous partial shared edit, so the
complete-suite result supplies BAP acceptance. Local gofmt and scoped diff
review pass. No commit or push was made.

## Retrospective

The audit gap was missing transition coverage, not missing source authority.
Qualifying the exact authored row and observing one fresh entry avoided a
fabricated timer or repeated banner. Future HUD audits should pin screenshot
times to actual Started/publication and retain an entry/fade pair. For menu
setup, the generic cursor detector confused the Titan model with the pointer;
the owned helper was stopped and input cleared before bounded deterministic
controls continued. The native scope remained one restoration entry and exit,
preserving the earlier accepted mission completion and rewards.
