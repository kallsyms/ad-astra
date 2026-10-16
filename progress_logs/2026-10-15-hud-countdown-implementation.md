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

## Guardians Linked implementation follow-up

After the countdown fix was accepted at revision621ca384, the user requested
the adjacent Guardians Linked counter, which remained0 while the player was
inside the Warsat circle. This is a distinct correction. The preserved native
21-byte C06 in
`captures/rpcs3/analysis/20261015-warsat-linked-players/native-f28-count-negative.json`
decodes Moon25211add:28:221 sequence3, Any/All=true, count1 and occurrence1;
the independent same-trial screenshots show Guardians Linked:0. An initial copy
under `v2/testdata/research/rpcs3/analysis/20261015-warsat-linked-players/` feeds
the production decoder and admitted world-feedback adapter in regression tests.

The native research lane qualified a separate integer path from F32 authority
+2c4 to HUD+34, provider+e4 (third slot+1d4), widget+184 and its registered typed
integer getter. The authored text row resolves to Guardians Linked:. Category1
does not substitute PlayerMask popcount; +2c8 uses a separate float property.
That source evidence is
`captures/ps3/analysis/20261015-guardians-linked/native-evidence.json` and its
separate research chronology is `progress_logs/2026-10-15-guardians-linked.md`.

`PlayerObjectiveState.ObjectiveCount` names the generic integer, retaining
legacy JSON `Unknown2C4` and the signed32-bit biased wire field. Sparse commands
retain it; constructors and checkpoint reset clear it. The captured full F32
fixture independently locates its value at bit2908 and verifies count1 changes
only that field's least-significant bit. JSON negative/high-bit compatibility
and omission semantics remain covered independently of Warsat's nonnegative
count policy.

The server previously discarded F28 MatchedCount into a Boolean. It now retains
the actual accepted aggregate ephemerally and publishes count-only changes
without waiting for percentage or phase changes. Counts0→1→2→1→0 are static
source-shaped invariants; this does not fabricate another player or broaden
the selected-character public-world scope into cooperative matchmaking.
Download rate, original deadlines and reward decisions are unchanged. Ring
exit, terminal state, owner retirement, proven disconnect and the existing
three-second traffic gap clear the displayed count. A missing/ambiguous timer
PlayerMask is not a new gameplay prerequisite. Explicit removal of both
membership masks still finds the retained full admission identity for cleanup;
fully unowned scenes continue to refuse authority publication.

A failed public-event write previously returned before processing new C06,
losing change-only monitor updates already retained by core feedback. Frozen
rows still retry literally. A qualified monitor change received during that
retry is queued with its admission, occurrence and actual receive time;
duplicate sequences do not renew that time. When normal processing resumes,
a fresh queued count establishes current presence with lastTick=now, granting
no elapsed occupancy for the uncertain interval. Expired, detached and
replaced-occurrence observations are discarded. The delivered count snapshot
is compared with current count so successful retry cannot consume the repair
publication merely by clearing Pending. Same-core sequence highwater remains
aligned with the core's monotonic F28 admission; new cores and occurrences use
their own explicit reset boundaries.

Regressions exercise the original native C06 through actual feedback/publication,
count-only deltas at unchanged percentage, invalid and stale controls, paused
retry input and literal output, stale queued expiry, same-core reentry versus
new-core sequence1, terminal/checkpoint clears, both-mask removal, and a
connected admission with ambiguous hardware presentation mask. Formatting and
scoped diff checks passed. The coordinator owns exact-tree tests/builds and the
Warsat worker owns the targeted native0→1→0→1 check; no local compilation or
emulator operation was performed by this implementation lane for the follow-up.

The coordinator's first remote attempt put Go temporary state on NAS and all
SQLite constructors, including unchanged tests, failed with SQLITE_BUSY. The
known-good local temporary directory removed that infrastructure failure. The
resulting focused run exposed a real regression-fixture error: direct accepted
record controls assigned into an uninitialized Senses map. The shared test
fixture now initializes it as the actual C06 adapter does. A subsequent compile
was interrupted by host disk exhaustion; the coordinator retained closed-run
evidence on NAS before retrying. No production workaround was added for either
infrastructure failure.

The exact corrected-tree focused suite passed in2.048s. The sealed server SHA256
is `643709c2246cfa9d385c76acb005856f3d9f44f6deeb97b9f901fc148d7745be`.
Full repository checks and the targeted native count-transition check remain
with the coordinator and Warsat validation lane respectively.

Final static validation of the same sealed tree passed: full SQLite
`go test ./...` (BAP111.947s), staticcheckv0.8.1, and tagged offline-audit
compilation in0.196s with `[no tests to run]`. The latter is compilation only;
it is not a capture-oracle execution. The production source and test fixtures
remain frozen while the native worker checks the sealed binary.

The targeted sealed-build trial produced a decisive display negative. Actual
ordinary ring crossings generated F28 sequences4/5/6/7 and source counts
0→1→0→1; complete F32+2c4 publications carried the same values, but all four
native screenshots still displayed Guardians Linked:0. The countdown continued
3:52/3:45/3:39/3:32 against original deadline1792107834990. Outside download
progress paused and occupied progress advanced. The compact receipt is
`captures/rpcs3/analysis/20261015-warsat-linked-players/counter-publication-negative.json`.
Ordinary Orbit exit and owned teardown preserved accepted quest state; no full
defense/reward flow was repeated.

This falsifies the initial caption-to-changing+2c4 association, not the recovered
generic integer-property chain or the native ring observations. Inspection of
the retained00814edc decompilation found that widget+184/+188 are copied only
on full identity/phase/text-row rebuild branches; the stable Phase3 path updates
other numeric arguments and the timer. Both deploy and defend currently retain
Phase3. The native research lane is qualifying the actual caption property and
refresh mechanism before another producer change. No adjacent-float write,
phase flip or text-row toggle was introduced as a speculative workaround.


The follow-up installed-source lookup moved from literal UI-property searches to
the F32 progress-source interface. The bounded UI search extracted all256
hex-type10 UI resources in the manifest-selected core3/menus4/pve3/pvp3 view
(616386bytes total); none contained any of the33 native widgetproperty tokens
in the checked byte orders. This is a bounded negative, not evidence that the
properties are unused or that local revision5 is active. Actual trial menu4
was independently hash-matched against the runtime package snapshot.

The native lane then supplied interface GUIDd868ec81/schema80802183. Existing
verified Warsat graphs join all13 source spawners to three installed entities:
Earth80ccb61e, Moon80d5e98f and Mars80d132da. All three export exactly the same
single receiver: component80aa856a, runtime808026f4, definition view888 and
metadata80aaaa6d. A fresh read-only metadata extraction verified its compressed
block before decompression. The64-byte metadata encodes interface80802183,
receiver808026f4, reflected method ordinal19 and zero this-adjustment.
`captures/ps3/analysis/20261015-guardians-linked/warsat-progress-source.json`
retains all13 joins, graph/entity/component/metadata hashes, complete metadata
bytes and clean five-block verification. The native lane owns qualification of
the actual receiver callback. Production source remains frozen until that
callback establishes a concrete contract; no interface binding is inferred
merely from an export's existence.


The native lane qualified reflected method19 as00399120: the Warsat receiver
supplies HUDmode6, maximum1, fractional progress and popcount of its filtered
contact mask as the dynamic integer argument. This is the stable widget update
path missing from the failed candidate. `Unknown38` is now named ProgressSource
with its legacy JSON key retained. Codec order, sparse retention, reset and
existing patrol-scan/Warmind source users retain their prior behavior. Active
Warsat objectives bind their actual installed family4 spawner; inactive/terminal
objectives explicitly clear the source.

The failed server ObjectiveCount policy was removed: no ephemeral aggregate,
count-only Pending, delivered-count snapshot or Warsat+2c4 count writer remains.
The generic signed integer field and its independent codec/legacy evidence stay.
The separate frozen-C06 loss fix now retains only qualified Boolean occupancy
observations and their freshness/ownership boundaries, with no extra objective
publication for presence alone. Regressions use the actual native C06, source
joins across all13 sites, ambiguous HUD-mask and disconnected-owner controls,
and literal retry plus conservative presence reconciliation. The obsolete
public_events_count_test.go was replaced by public_events_progress_test.go.
Source/test formatting and scoped diff checks passed; the coordinator owns the
new exact-tree tests/build and final source freeze follows native contact-mask
identity confirmation. No local Go compilation was performed.


The coordinator accepted the proven receiver callback as sufficient for the
bounded native trial; tracing the exact contact-subscription origin was stopped
without delaying it. The implementation source/test tree is now frozen and was
handed off with the obsolete remote count test removal and complete fixture
list. The native lane independently reviewed the simplified producer, generic
JSON/codec/sparse behavior and all13 five-phase bindings with no implementation
blocker. The next validation checks the live rendered counter against ordinary
ring crossings; no native display success is claimed before those pixels.


The revised frozen tree passed focused Test(Warsat|ObjectiveTimer|PublicEvent|
LairRefresh) in1.706s. The coordinator audited all1921 source files against
manifest SHA256b23fddd0d70d25ecf20239a9521738fd6e0cad22c91b1766982159bd2de307e2
and sealed server SHA256
`f22f1083e197b5ee407b3a809e4ea514b79333e31ceb42f118a2ad36976abe42`.
The native validation lane received that binary. Broader checks and the targeted
counter trial are still pending; production source remains frozen.


The corrected frozen tree also passed full SQLite `go test ./...`
(BAP114.475s), pinned staticcheckv0.8.1, tracked Go formatting and diff review.
Tagged offline-audit compilation passed in0.198s with `[no tests to run]`;
this is compilation only, not capture-oracle execution. The new sealed binary
was deployed and connected through title/character selection. Native rendered
counter acceptance remains the only outstanding validation.


The new native trial passed on sealed build
`f22f1083e197b5ee407b3a809e4ea514b79333e31ceb42f118a2ad36976abe42`.
Four ordinary solo Moon ring crossings displayed Guardians Linked0→1→0→1,
aligned with fresh F28 reports. ProgressSource retained25211add:4:41 while
+2c4 remained0. The countdown showed3:53/3:46/3:39/3:32 against the original
defense deadline. The coordinator independently reviewed both outside/inside
frames. Ordinary Orbit exit was sent; the validation lane is sealing the final
receipt and teardown/preservation result. No extra trial or source change was
needed. This accepts one native Moon site and the generic source contract;
all13 site bindings are source/static covered, without claiming native co-op
or separate native acceptance at the other12 sites.


The accepted native receipt is now sealed at
`captures/rpcs3/analysis/20261015-warsat-linked-players/counter-native-positive.json`,
SHA256 `3eef25104a1d54b581c401ca0896f7710311e327d8b944f8bd32752676df02c2`,
with five compact sibling frames. F28 sequences 4/5/6/7 agree with actual
Guardians Linked 0→1→0→1 pixels. The original deadline is 1792110043915;
ProgressSource remains 25211add:4:41 and the separate +2c4 value remains zero.
Outside progress pauses 4466→4466 and 11299→11299; occupied progress advances
7265→9273 and 14337→16371. Ordinary Orbit exit was confirmed. All three earned
receipts, core and history were preserved exactly, and all owned processes are
stopped. Current patrol/capture-plan notes now accept the solo Moon result and
state the installed-source/static boundary for the other 12 bindings. No full
reward flow or additional native trial was performed.
