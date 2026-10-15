# Shared objective HUD countdown implementation — October 15, 2026

The follow-up request was to explain countdown presentation across missions and
fix supported shared defects, preserving the already accepted Sleeper quest
gameplay. The implementation lane owned the family 32 record, sparse updates,
Shadow and Patrol Warsat producers, regression tests, and a targeted Shadow
display check. The separate native research lane owned read-only Ghidra queries;
the Warsat lane owned its independent public-event display check. The coordinator
owned coherent builds and repository checks. No commit or push was requested.

## Independent controls and recovered mechanism

The old Shadow completion trial had an authoritative four-minute deadline and
working timeout/retry/completion, but no visible race digits. Its captured full
F32 record independently preserves `Running=true` and the separate authority
Boolean at +0x2c as false. The compact regression fixture is
`v2/testdata/research/rpcs3/analysis/20261015-hud-countdown/shadow-hidden-running-objective.json`.
The captured hidden-running record test passed before the fix; the actual Shadow
projector test failed because the presentation request was absent. This was a
producer defect, not evidence that the core clock needed a different rate.

[Native research evidence](../captures/ps3/analysis/20261015-hud-countdown/native-evidence.json)
traces the +0x2c Boolean through native consumers `003a6e38`/`003a72a4`, the
objective HUD provider and the widget timer-present bit. A false request or
missing owning scene yields -1, which suppresses the timer. A true request samples
the existing core and clamps expired remaining time to 0. Core `Running=false`
retains a frozen sample independently of the request. Phase 0 and additional
authored objective gates can suppress presentation. See the companion
[research log](2026-10-15-hud-countdown-research.md) for exact client provenance
and consumer addresses.

The [retail frame receipt](../captures/ps3/analysis/20261015-hud-countdown/retail-shadow-hud-presentation.json)
records Esoterickk's October 7, 2015 walkthrough: [9:38](https://www.youtube.com/watch?v=l-tl-z7CO3A&t=578)
shows teal 3:53 beside the objective diamond below the radar, and 9:50 shows
3:41. The expanded objective banner at 9:35 does not display digits. These
frames establish expected placement and appearance, not wire semantics.

## Shared change and static coverage

`PlayerObjectiveState.ShowTimer` names the recovered presentation request while
retaining the serialized JSON key `Unknown2C` and its original wire position.
Initial and checkpoint states remain hidden. Sparse objective updates preserve
omitted presentation and timer fields. Shadow's active race and Patrol Warsat
deploy/defend explicitly request presentation; failed, finished, scheduled and
terminal phases do not. Deadlines, cadence, reward policy and clock sampling are
unchanged. No generic timer constructor automatically enables HUD output.

The capture-derived regression checks that enabling presentation changes only
fixture bit 290, while pausing changes only the independent core Running bit 96.
It also covers zero remaining, legacy JSON, sparse updates and actual Shadow
active/terminal projection. A checkpoint regression starts with a true request
and verifies the normal reset clears it. Public-event tests cover all 13 typed
catalog sites, deploy/defend versus scheduled/terminal publication, refreshes,
and a still-active zero sample without shifting the deadline.

The producer audit in
`captures/ps3/analysis/20261015-hud-countdown/producer-audit.json` inspected 22
tracked hardware traces: 1,197 objective records, including 997 timer-present
records and 184 unique timer-present payloads, but no running positive. These
inactive records are useful negative controls. Installed Dreadnaught deadflower
race source uses the same F32 objective schema, but no server countdown producer
for that race was found; this follow-up does not implement it. Crota Liturgy uses
authored actor effects, Oversoul an object timer, and mission-end/checkpoint
countdowns separate lifecycle paths. Sharing core `80800ab3` alone is insufficient
to opt those paths into objective HUD presentation.

The coordinator's focused HUD/objective/Shadow/Warsat tests passed in 1.735s,
followed by the build, full SQLite `go test ./...`, pinned staticcheck, tracked
Go formatting and diff checks. The sealed native artifact is build
`20261015-215758`, SHA256
`9ea7f3f1163a4566c2e2bc9907ae12311acc3186d3c55d41cbf93fe93c03e5b2`.
A subsequent tagged offline-audit compile exposed two old test references to
`ActivityTimerState.Unknown14`; both were updated to the already recovered
`SampleTick` name without changing the delay calculation or logged value.

## Targeted native Shadow display check

The [native HUD receipt](../captures/rpcs3/analysis/20261015-hud-countdown-shadow/receipt.json)
contains the compact screenshots, publication extracts and exact timestamps.
The trial used the existing isolated a3950x custom LLVM RPCS3 profile and an
independent consistent copy of the preserved failed Shadow fixture. That branch
held a Broadcasting Transceiver earned through all four native codes from a
prepared original transceiver. Level 40/Light 300 and malformed prepared gear
remain disclosed fixture limitations. No health, ammo, super, travel or other
memory assists were used for this display check, and no chest or combat was
repeated. The client patch manifest is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

One instance, `shadow-call-340849ae8423cb1a2bd9cdd30c9ad163`, retained deadline
`1792102238281` (22:10:38.281 UTC). Capture starts at 22:06:52.453 and
22:07:10.324 UTC were 17.871 seconds apart. The native HUD displayed 3:46 and
3:28 at the retail location. Corresponding remaining values were approximately
225.828 and 207.956 seconds, and both running publications requested ShowTimer.
The samples are consistent with ceiling remaining seconds; the exact digit
formatter and every rounding boundary are not qualified.

Ordinary Ghost/held-Triangle input exited to settled, connected Orbit. Persisted
state remained incomplete with 0 kills, 0 deaths, no award and no Fusion Core;
Broadcasting item key `60000021f00091f5` remained owned. The accepted completed
Shadow backup retained SHA256
`78c73c28449eede0f8b1a3b024efc936a677ba5d5d48a8af67bae3d7b48db870`.
Both owned server and RPCS3 processes and the trace follower were stopped. All
seven trace files were archived remotely and hash-verified. A direct SQLite
backup onto NAS stalled, so only that owned backup process was stopped; a local
SQLite backup passed quick/FK checks and was copied to NAS with matching SHA256
`c30dc3d5b2f83cc39ac70036582d7a8aeeb586b4eeeb0c76e83c5b788ac86ba1`.
The private launch wrapper was restored to the accepted Shadow DB path.

## Lessons and remaining limits

An advancing replicated clock does not imply visible presentation. Initial
implementation should separate core simulation, objective eligibility and HUD
requests, compare an actual retail frame, and retain a hidden-running negative
control. The recovered request fixes a shared producer defect without changing
authoritative time or replaying completed quest combat. Static tests exercise
paused, zero, hidden, sparse and reset cases; those cases were not artificially
forced in the native display trial. Exact numeric formatting remains a bounded
unknown. The independent Warsat check is recorded by its owner separately.

## Resumed Warsat eligibility correction

The additional Moon Warsat check exposed a second independent presentation
condition: a running Phase3/ShowTimer publication could advance Transmitting
progress without displaying digits. Its installed Archer's Line objective
configuration80d5e2b8 has source category1. The independent native research lane
qualified the gate and its identity join in
`captures/ps3/analysis/20261015-hud-countdown/category-eligibility-evidence.json`
and `category-eligibility-native.txt`, using the same hashed TLS-only client and
patch manifest as the original research. No additional client patch was used.

F32 authority+2c0 is now `PlayerMask` with type `ObjectivePlayerMask`, retaining
legacy JSON key `Unknown2C0`, signed32-bit JSON values, and its unchanged biased
wire field. Native player+04 is assigned by a reserved-membership lookup of the
first8 identity bytes (`HardwareID`); it is a GROUP index, not an F12 sensor
ordinal. Original001dac78 scans GROUP0..18 although the schema holds20 slots.
Category1/5 authority application projects these GROUP bits through the native
player pool and establishes local runtime+404, independently of ShowTimer.

The shared helper resolves the actual publication core's admitted group,
requires its connected and reserved bits, and rejects duplicate reserved
hardware identities. Missing/replaced/disconnected ownership and GROUP19 clear
the selection to zero. This deliberately stricter behavior avoids native's
first-match ambiguity; it does not invent a retail participation policy. Both
deploy and defend select the current owner before any Ghost participation can
be earned. Scheduled and terminal states clear the selection. Timer deadlines,
download cadence, participation/reward decisions and all13 authored sites remain
unchanged.

Regression coverage separates GROUP4 from F12 slot9 and entity-recipient bit9,
checks GROUP18 and the native GROUP19 exclusion, C14 identity refresh, duplicate
hardware/full identities, reservation without connection, disconnect, replaced
characters and missing masks. The captured Shadow record independently checks
the player-mask field at bit2875, including the signed high-bit representation;
legacy JSON, sparse preservation and checkpoint clearing cover both recovered
presentation fields. The actual public-event transport test freezes the old
selection across a failed write, then requires a same-phase publication to clear
changed eligibility without creating another actor cohort. Selection changes
must be detected independently of objective progress, otherwise a correct
sparse codec alone can leave stale recipients on the client.

Selection refresh still requires the current admission's validated, committed
scene. If a replaced identity loses that authority entirely, publication is
refused; the helper is not permission to clear another owner's scene state.

The initial focused local regressions passed in2.188s before the final transport
refresh regression was added. The coordinator owns the final exact-tree remote
checks and sealed native build; no further local compilation or emulator work
was performed by the implementation lane. The Warsat owner records its negative
and targeted positive display evidence separately; full accepted quest/reward
gameplay is not repeated for this presentation change.

The coordinator's exact-tree checks for sealed build20261015-224308 passed:
focused objective-mask/HUD tests in1.702s, full SQLite `go test ./...`, pinned
staticcheckv0.8.1, and tagged offline-audit compilation. The binary SHA256 is
`c0a965ecff5d50b351b32a01d12a58df49c5bb031621f1a661166cea90f677f0`.
The implementation lane's scoped formatting and diff checks also passed. The
targeted Warsat display spot check remains owned by its native validation lane.
