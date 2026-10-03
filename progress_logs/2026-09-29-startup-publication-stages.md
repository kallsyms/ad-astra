# Startup publication stages — September 29, 2026

Follow-up to the accepted activity completion-edge checkpoint. Gameplay remains
stopped. This first section records diagnosis, not a serving correction or native
acceptance.

## Independent common startup survey

`captures/ps3/analysis/peer-parity-20260929/startup-state-survey.json` records
five source hashes, 36 observed common startup transitions, and 55 sampled
scoreboard clock updates from 11 Playing lifetimes. Sources cover Guardian,
Restoration, Dark Within, Warmind, City, Moon, Mars and Venus. The clock sample
is explicitly the first five sparse clock records following the first Playing
publication on each eligible connection; it is not a survey of every subsequent
record or of independent objects.

- Initial → Ready: lifetime followed by the live player authority.
- Ready → Playing or Cinematic: lifetime followed by the configured common
  player roster, 16 slots in these observations.
- Cinematic → Playing: lifetime without another player roster.
- The player publications have 244 bits, authority reset true, and no sensed
  block. Ready retains `Unknown44=0`; starting changes it to 1 for occupied and
  empty slots. This is distinct from the preceding 520-bit manager initialization.

All 55 sampled clock records satisfy:

```
ClockReference.Ticks = containing S05 sequence - first Playing S05 sequence
```

This also holds for multiple rows in one transport packet: Restoration starts
at403, then publishes clock1/header404 and clock2/header405. Dark Within starts
at308, then clock1/header309 and clock3/header311. July28 Venus starts at302,
then clock1/header303 and clock21/header323. This supports an owned publication
origin, rather than assigning tick1 from the expected target or measuring only
wall time. The exact transport dispatch origin remains a separate input.

## Typed prior-state diagnostic

`TestOfflineStartupFeedbackFromPriorState` now admits the actual preceding C03
identity/token and restores prior typed player and scoreboard authorities,
lifetime, response context and the preceding sensor sequence. The clock is
explicitly declared at that preceding floor with immediate dispatch. Targets
are opened only after the actual C06 handler generates its output. Ordered row
keys, contexts and sequences are preserved in the diagnostic; the old flattened
record comparison remains only a record-level diagnostic.

The source is still incorrect: Ready generates70 records instead of2, and
Playing generates one70-record row instead of the observed17-record lifetime/
player row followed by objective/clock. The complete Ready player matches after
changing only its authority-reset bit. Playing players additionally differ in
the typed `Unknown44` transition. The sparse scoreboard is a retained-reference
clock update, not a new full scoreboard. These diagnostics do not establish a
complete timed window, successful writer delivery, or retail ciphertext parity.

## Later Venus and Guardian boundaries

July28 Playing14081 is followed by auxiliary initial-spawn incident14084
(469/2841/1623), C15 updates, and membership acknowledgements. C24 acknowledges
membership revisions11/12; it is not a globals acknowledgement. Phase3 at14121
also starts resident sequence controllers `7e8804eb:5:5` and `7e8804eb:5:7`,
and advances the scoreboard clock. The exact authored activation condition is
not established merely because the last preceding request was C24. No delay or
incident trigger is inferred solely from adjacency.

The four original Guardian `encounter-loaded` rows are732/context77 S0b,
78 S01,79 S02, then733/context80 S0b. They contain no S05 player/lifetime
records. Playing arrives later at739/context84 after acknowledgements18/19 and
another C15. Their parity belongs to the common membership/load publication
path; adding four sensor rows would misrepresent the original behavior.

## Native field lookup

Read-only native inspection used the CA-only ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The static image address delta is0x10000. Schema808022a5 root0117d6bc contains
80800646 at native+3c; child root011dc494 has a required8-bit field at+08,
establishing containing offset+44. Ghidra type-name and direct address-load
searches for the two schemas/roots found no semantic consumer. An initial
file-offset rather than virtual-address search was discarded and rerun with
the proper image delta. The field remains `Unknown44`.

The existing clock consumer00c17200 resolves retained WorldID and uses that
world's tick interval; the sequence relation above supplies independent
publication evidence. Planned integration must preserve exact-admission whole-
write receipts, a pending same-batch origin for later rows, host reference on
replacement/guests, and a frozen terminal sample. Failed preparation/write must
not start an unrelated live clock.

## Destination publication checkpoint

The bounded destination integration is recorded in
`captures/ps3/analysis/peer-parity-20260929/startup-destination-checkpoint.json`
(SHA256 `70b8b247279c1ed7d62461d6667497d7f25d6056fa11ed664b640c6029b517e6`).
The exact1237-file source manifest is
`bd2bed11279dde16f0c75a154f8af8b2edc3f43d2a63d59702c246b7da93344d`.
The proof names all20 changed source hashes, the survey artifact, and all five
remote check logs/hashes. No commit, push, or native run occurred here.

Director selection now gives Venus, Moon and Mars explicit launch-owned
publication state with no gameplay script. Primary admission and replacement
reuse the mission ownership/delivery machinery; unknown activity kinds remain
rejected. Ready publishes the unique admitted character's retained authority.
Starting publishes the configured roster with the observed Unknown44 transition.
Cinematic-to-Playing does not reset that roster. Frozen stages reserve their own
sensor clocks, derive a plan-local Playing origin, and commit the scoreboard's
non-wire clock metadata only after a whole successful write for the exact core
and scoreboard world. Same-admission retries retain their origin; replacement
of an uncommitted start rebases the origin with its actual replayed Playing row.

One-shot cinematic retirement received while startup is blocked retains both
controller and load/global publication demand in the existing shared drain.
It does not wait under the session lock. Moon/Mars tests decode the actual
retired cinematic output, then observe globals/membership and later Playing.
A failed startup test additionally fails the replacement baseline write before
successfully resetting and replaying the complete configured roster. A blocked
write whose same core changes scoreboard world cannot mark the old receipt
complete. Existing scripted liveness/completion clocks still use wall timestamps;
this checkpoint does not claim their migration or shared-guest startup support.

The actual C06 handler and actual local writer now generate Ready2/2 ordered
records and Playing18/19 records across the captured one/two-row grouping.
Playing's first lifetime/player row is17/17 exact; the sparse clock is also
exact from the generated origin. The remaining objective is the existing early
Phase3/2481-bit record versus captured Phase2/21bits. Response contexts match
42 and46/47. Declared immediate-clock sequences205 versus207 and298/299 versus
302/303 remain unequal. Complete selected windows are therefore0/2. Targets
are opened only after generation; no expected timer, phase or header initializes
the builder. The later Phase2-to-3 causal trigger remains required work.

Checks on this exact source: focused0.780s, full bapwire0.004s/game12.497s/
BAP24.113s, affected race9.833s, staticcheck0.8.1 empty, and preserved results/
passenger/full-lifetime audits1.505s all passed. The first integration run caught
a full-lifetime reset regression when retained authority overwrote startup's
full record through the ordinary snapshot branch; that branch now uses the
existing shared full-authority policy. The corrected run and causal audit pass.

Checkpoint evidence addendum: the proof now includes the exact five validation
commands and unchanged log/source hashes. Final proof SHA256 `5498a5ae35fdd00569e334a84a157cddcb7889fa8cc87b36a4922742f20471b7`.
No serving source changed after the validated manifest.


### Bounded objective and dispatch investigation after destination checkpoint

The accepted serving source remains manifest
`bd2bed11279dde16f0c75a154f8af8b2edc3f43d2a63d59702c246b7da93344d`.
Read-only evidence is preserved in
`captures/ps3/analysis/peer-parity-20260929/startup-dispatch-investigation.json`
(SHA256 `7a67f6acd21a20c20574a2f1e8529a8d296a5891a5f3823d6f14183b1541503c`),
including exact source and native hashes, two decoded input observations, a
34-row chronology, and hashes of the retained native excerpts.

July28 primary Ready C06 frame14019 and Started C06 frame14076 each contain
one player12:5 record, sensed revisions1 and2. Both decode341bits with three
zero padding bits. Their native player schema contains no authoritative server
world-clock sample. S04 frame13813 carries anchor9; the advertised tick is100ms.
Prior empty S05 sequences advance by30, but observed arrivals vary by roughly
2.7–3.3seconds. These are receiver-side timestamps, not uniquely recovered
producer dispatch times. No target timestamp or sequence was used to choose a
clock origin. The existing explicit immediate-prior-floor oracle remains
record/order evidence with header differences; precise transport dispatch is an
input limitation, not a reason to insert a fitted delay.

The exact Venus objective6d4a34f4:32:7 Phase2→3 transition was found only in
July28 frame14081→14121 across the available hardware traffic. The intervening
C15s modify Requested224/preload and add a peer; they do not commit Current224.
C24 revisions11/12 remain membership acknowledgements. The auxiliary initial
spawn incident is another preceding event, but no causal gating rule has been
established. The current early Phase3 publication remains an unresolved converted
output defect, not a completed comparison.

A raw PPC address-materialization scan recovered consumers missed by ordinary
Ghidra xrefs: objective debug-name pool01a1f370 is cleared by00199414, visited by
00199678→00242a78, and invalidated by00199a4c. The latter worker walks authored
lists through object+10c/+110, runs scratch states0..5, and computes target
priority/distance fields. No link was established between that scratch state
and replicated family32/schema80802a1b. Its internal2→3 transition must not be
used as evidence for the wire objective phase. The first nearby-address
attempt started inside functions; retained excerpts use corrected prologue
addresses and the existing read-only analysis helper. No ELF patch was saved.
Future objective work must follow the actual family32 descriptor/consumer and
authored activation dependencies, rather than this unlinked debug string.

Next work is shared scripted startup/clock publication, preserving the accepted
results windows and later Playing/checkpoint clock lifetime. No runtime was
started and no serving policy changed in this investigation.

## Scripted startup and world-clock checkpoint

The next bounded implementation is recorded in
`captures/ps3/analysis/peer-parity-20260929/startup-scripted-checkpoint.json`
(SHA256 `b08171a199902a7d028df3e9237960d1cf0713f78a6bdd07489a67710025d7b8`).
Its exact1239-file manifest is
`9ec2facd116568baf953d22ea6e9233d98e75c67dfc3ff03dcda1840d44b2cc4`;
23 source files differ from the accepted destination checkpoint. No runtime,
commit or push was performed.

Primary scripted startup now uses the shared lifetime/roster handshake, including
combined Ready+Started and authored player-field folding. The status and terminal
clock producers sample the final reserved world sequence rather than elapsed
award timestamps. Whole-write receipts own clock commitment; terminal retries
freeze the winning sample, and replacement still requires successful baseline
reset delivery. The unused gameplay-start wall timestamp was removed. Guardian,
City, direct Lair adapters, and same-world resumable pause are not complete.

The independent controller survey covers66 rows from11 Playing lifetimes in five
captures. All32 new sequence activations have an explicitly stopped preceding
record and carry `StartTick = containing S05 sequence - 1`; every corresponding
row includes the scoreboard clock. Multiple controllers share this sample, so
command count cannot be used as world-clock progress. Native00c8d988's playback
age consumer supplies the existing semantic support. Typed active-primary stages
now reserve one publication tick, bind newly activated/restarted sequences at the
final sample, and compose clock updates with any existing scoreboard fields.
Already-running marker/argument updates retain their start. Bound bytes, retained
authority, and frozen batch recovery state agree. Same-admission retries keep the
same bytes; replacement rebinds unpublished activation after baseline recovery.
The actual writer tests cover failed primary and middle role batches, repeated
same-key argument/restart stages, late receipts, and replacement reset failure.

The family5 envelope survey additionally found8,044 complete records:7,869 of
99 bits and175 of131 bits, all with authority reset set. Complete sequence
records now use the common full-state policy, independently of playback restart.
The previous negative-control test falsely called SequenceSensorState sparse;
it now uses a genuinely sparse Performance argument update without a command.

The native-descriptor lifetime survey found200 full records. All123 same-phase
comparisons preserve `Unknown4C4`;59 of62 phase transitions do too. The only three
changes occur on Playing→Initial reinitialization. Shared command application
therefore inherits the existing scalar except when explicit Initial establishes
new authority. Direct source-state restoration remains separate. Earlier native
consumer searches did not establish the scalar's application meaning; it keeps
its unknown name.

`TestOfflineScriptedControllerStageFromPriorPlaying` establishes one complete
selected-response comparison: June16 connection9, earlier frame45006/context46
Playing sequence308, followed by context47/sequence309 containing six authored
controllers and clock1. Prior C03 supplies the service credential; earlier44907
supplies stopped controllers. The test declares the pending production controller
stage and immediate virtual-clock dispatch. It reads the comparison row only
after the real projector and successful writer finish. Variant, ServiceToken,
RowKind, Context and the entire Body match. This is an application-stage oracle;
it does not reconstruct the complete C06 scheduling history, retail cipher, or
TCP coalescing.

The complete Dark Started handler window intentionally still fails its separate
assertion:17/17 lifetime/roster records now match, but four generated rows differ
from three target rows. Declared prior floor293 produces294/295/296/297 rather
than308/309/311. Later opening-objective/player/sequence0/board commands remain
premature, while the local authored respawn timer rearm is absent. Its prior
sample10 plus remaining300 independently explains sample310, but does not prove
a generic repeat policy. Dark's later objective Phase2 installation is16 ticks/
1.501738 seconds after Playing; it does not establish a universal two-second
Phase3 activation rule. The known Venus Phase2→3 and original Guardian four-row
membership/global window remain open.

A further boundary survey rules out resetting gameplay time at those changed
lifetime scalars. All three reinitializations retain the same scoreboard WorldID
and cumulative ticks. July30, for example, freezes996 ticks across Initial and
resumes997 after Playing. The current first-entry origin model still needs an
explicit resumable segment with ordered receipts; terminal stop is separate.
No broad cinematic pause policy has been inferred.

Final exact-source checks on a3950x passed: codec0.004s, game12.683s, BAP17.650s,
affected race15.790s, staticcheck0.8.1 with empty output, and preserved offline
audits1.936s. The latter include the complete controller response, all three
complete results windows, passenger causal records, full lifetime survey, and
unchanged bounded Venus startup comparisons. All commands/log hashes and the
resolved normal-test failure are in the proof. Broader converted-window work,
crypto framing and the full historical native mission matrix remain required.

## Same-world manager pause/resume checkpoint

The bounded pause/resume implementation is recorded in
`captures/ps3/analysis/peer-parity-20260929/gameplay-clock-pause-checkpoint.json`
(SHA256 `e40a6457867ffcf69dce2073e2a7126cb4453376f6ead95abeb93318969cdcc6`).
The exact 1,241-file source manifest is
`77aae9c661b1748a488cbb7992c54b7da8c46a0233b81c5c3e42857b9b856923`, with
13 changed source files after the scripted checkpoint. No runtime, commit or
push was performed.

The scoreboard retains its original world lifetime, cumulative segment base,
segment start and ordered revision. Initial manager reconstruction pauses at
the application tick immediately before publication; Playing resumes at its
publication tick without resetting cumulative time. Repeated Initial snapshots
retain the paused sample. Terminal completion is distinct. An older segment's
late receipt cannot alter a newer segment, and both pause preparation and receipt
merge reject a boundary earlier than already committed time.

The actual Devils Lair checkpoint scene/reset and resume producers now use this
shared typed stage. Full scoreboard supplements retain WorldID and cumulative
time. A new test with a running clock exposed scene reset deleting the scoreboard
after its successful pause receipt; reset now preserves that world-owned state,
then merges the delivered statistics supplement without erasing clock metadata.
Blast, Refinery and Lair each exercise failed reset, frozen retry, two Initial
snapshots and one resume while preserving local reset behavior.

Checkpoint delivery also uses the existing frozen batch receipt and pending
writer-result channel. A canceled waiter retains in-flight work; late success
commits once. Same-socket replacement cannot commit the old receipt or merge its
checkpoint membership/authority. Explicit lifecycle cancellation retires unfinished
receipts and releases only its exact owner's publication gate. Story and terminal
publishers reject an already-owned gate. Already delivered reset state is applied
before interpreting a respawn whose previous waiter was canceled. These are local
whole-write receipts, not a new client acknowledgment or a claim that transport
bytes already written can be recalled.

`TestOfflineGameplayClockManagerReinitialization` reads earlier Playing and full
scoreboard authority through July 28 frame 16180 (connection 2), or July 30 frame
38394 (connection 20). It verifies the earlier origin against an earlier clock,
then generates reset/repeated reset/resume/clock at explicitly declared simulation
dispatch floors. The July 28 case chains both reinitializations from one origin:
paused 4605 resumes 4606, then paused 6790 resumes 6791. July 30 independently
pauses 996 and resumes 997. Expected rows are read only after generated writer
receipts. All nine original ClockReference spans match: six 98-bit fields with
WorldID and three 34-bit fields without it. The three complete 41-bit sparse
scoreboard records also match; three Playing rows correctly omit a clock record.
The full Initial board, lifetime scalar, scene composition, response framing and
network dispatch reconstruction are outside this audit's scope.

The typed Guardian outro survey separately decodes both 1339-bit reward/statistic
deltas (May frame 3376 and July 30 frame 5459): ClockReference is absent, not a
new stopped clock value. Each source must contain relevant scoreboard records
and a full world reference. The last explicit samples are on the preceding
Cinematic rows. This does not identify a generic Phase4 pause or its exact cause;
no such policy was added. Exact source hashes, rows, bitspan derivation and results
are preserved in `gameplay-clock-lifecycle-evidence.json` (SHA256
`75bccacc32ab2fe9f38b8fcb2ef08b0b53b680a01db8eaa75c5f86ed979bf153`).

Exact-source checks passed on a3950x: codec 0.004s, game 11.853s, BAP 17.780s,
affected race 16.104s, staticcheck 0.8.1 with empty output, and preserved offline
audits 3.146s. Commands and all four log hashes are in the proof. Existing complete
results windows, controller stage, passenger records, lifetime reset and bounded
Venus startup evidence remain passing. Guardian's observed/published startup
adapter is next; complete Started-window, later objective/timer, converted
companion/retained/framing and historical native mission requirements remain open.

### Guardian observed startup and cinematic publication checkpoint

Exact source `d3668f2bfaee5e01be7329fae223d28b7a7af740a2a265fa66e9d8fbd020dcc6`
(1,244-file remote manifest) separates Guardian observed intent from published
authority and uses the shared roster, world clock, frozen writer and deferred
publication machinery. Blocked writes retain one-shot cinematic incidents.
Successful late snapshots advance the replacement baseline; failed snapshots
preserve older independent demand alongside newer input. Replacement tests
cover both Ended and Retired following failed or late-successful movie writes,
failed baseline reset/retry, activation-sample retention and object generation.

The independent two-capture survey found eight cinematic activations at their
containing S05 sequence minus one. Stopping retains this sample; Retired resets
it to zero. The five-source full-schema survey found 294/294 complete cinematic
records with reset set (47/75/11/18/143), without skipped S05 rows. This layout
survey is not generation parity. Shared typed cinematic binding now uses the
final sensor clock independently of whether gameplay time has started. A valid
Ended incident after a partial activation write retains its previously frozen
activation lineage through replacement; it does not acquire an arbitrary new
sample from the requested command. No generic cinematic gameplay pause was
introduced. Destination/City direct serializers share the full-record reset
policy; their remaining publication timing work is still separate.

The authored intro entry `80cb801e`, phase hash `00bc0bb1`, owns
`cosmo_m0_phase00_highway_intro.skeleton_static_1` (992bb471:4:0). Earlier May
554/576 and July30 2790/2815 records have generation0/disabled, while their
startup606/context42 and2837/context38 records have generation1/enabled with
null source and no arguments. The named phase-entry policy applies existing
object generation and emits its full initialization before the movie. This is
reconstructed ordering supported by phase ownership and two captures; a direct
skeleton-to-movie dependency reference has not been recovered. Two source
comments overstate that relation and will be corrected with the next source
patch, leaving this exact checked tree identifiable.

The actual C06/writer audit matches Ready2/2 and Cinematic17/17 ordered handshake
records plus the complete93-bit object record. Generated/target row counts are
1/5 for Ready and3/3 for Cinematic. Complete windows remain0/2: the sensor-only
Ready audit excludes the coupled C15/membership/global coordination, and its
explicit immediate preceding-clock dispatch is earlier than the observed flush.
Cinematic sequences are92/93/94 versus97/98/99, with matching contexts41/42/43.
A separate stage oracle restores the earlier606/context42 application boundary
and retains the command derived from actual C06 frame603; the generated55-byte
selected movie response606/context43 and context match exactly. The target is
opened only after actual generation/write. This does not prove a complete C06
window, ciphertext or TCP framing.

Exact-source checks all exited0: bapwire/game/BAP0.004/13.494/18.170s,
affected race11.998s, staticcheck0.8.1 with empty output, preserved causal
checks3.389s and full cinematic/lifetime reset surveys1.539s. The preceding
candidate's static check found three capitalized errors and an unused wrapper;
those were corrected before all five final checks. Source/file hashes, exact
commands and all remote log hashes are in
`captures/ps3/analysis/peer-parity-20260929/guardian-startup-publication-checkpoint.json`;
raw survey and ordered window inventory are in the accompanying
`guardian-startup-publication-evidence.json`.

Next is the concrete final-outro continuation gap: Retired publication failure
can consume Movie3 before the completion hook, so its pending completion must
survive retry/replacement and run after its successful publication. Later intro
Retired622/header133→Playing624/header144 are distinct captured rows, whereas
the pending composer can currently combine those movie changes; that chronology
and the common membership/global coordinator remain required static work. No
arbitrary11-tick delay or native pass is claimed. The full converted-site and
historical gameplay acceptance queue remains active.

### Guardian final outro continuation and resident-global recovery

The final Retired observation now owns an in-memory continuation through its
exact write receipt, a shared frozen zero-countdown publication, and the durable
ship-results outbox. Ordinary admitted traffic resumes failure/cancellation and
replacement without repeating C12. Activity/runtime reentry guards prevent the
continuation from calling Dispatch/Drain inside an existing outbox callback.
The timer sample is bound after final sequence reservation and remains unchanged
when retry/replacement rebases its envelope. This is same-lifetime recovery,
not recovery after process restart.

The expanded test first exposed two incomplete preceding fixture conditions
(already-delivered ready and ship-load-ready), then a real results-replacement
gap. `seq_m_ascent` is an authored global in slice104 (map13/state0), absent from
the current movie slice105 (map13/state1). Shared baseline recovery now includes
affected globals supported by prior scene/sensor preparation history and
consistent authored definitions; frozen baseline state remains the authority
source. Preparation history is not itself a whole-write receipt. Former locals
and never-prepared globals remain blocked. The test generates the actual prior
Dock constructor and compares its complete record against the replacement reset.

All eight retirement/countdown/results failure, late-write and replacement
cases pass, including post-Dispatch failed results with one retained outbox
command. Decoded initial timer sample equals its reserved header; retries retain
identical record bits/bytes. Existing completion tests independently preserve
award/XP idempotence, which belongs to preceding ship-load readiness.

Exact source `9a2a72c54898e81f52264f7c0fab5973355430db36d708dac5ab145bd4ada900`
(1245 files): focused1.123s, full bapwire/game/BAP0.004/12.243/18.586s,
affected race16.677s, pinned staticcheck empty, preserved causal2.690s, diff
check clean. Complete commands, source/catalog hashes and all five remote log
hashes are in
`captures/ps3/analysis/peer-parity-20260929/guardian-outro-continuation-checkpoint.json`.
Two earlier phase-entry comments were corrected to describe observed ordering,
without claiming a recovered skeleton-to-movie reference.

No runtime was launched. Next is complete ordered-input Guardian membership
and startup comparison, followed by later intro chronology. Existing full-window
and historical native acceptance gaps remain unchanged.

### Ordered Ready windows and shared load publication

Full `handleSelectedAccount` comparison now restores earlier admitted identity,
roster/lifetime, merged membership/load, globals/world, scene initialization,
acknowledged revision and wire counters before delivering every input in the
selected frame. May frame598 is C24/C06/C15; July30 frame2831 is C24/C06.
Expected responses are opened only after generation and actual write receipts.

Independent May/July30 traffic separates echoed client load goals from applied
server goals. July30 applies Goal3 before the relevant C24 acknowledgment,
excluding an ACK gate. May Ready occurs while the applied server goal remains3.
The shared coordinator now retains typed before/after load demand, publishes
observation before application, and keeps Ready separate from cinematic/gameplay
eligibility. Coordinator timing is a declared local dispatch policy, not recovered
retail timing. No capture ordinal, revision constant or fitted delay was added.

Application eligibility follows its exact whole-write receipt. Retained Started
resumes through existing mission publishers. Failed/late writes and validated
replacement preserve ordered unreceived applications; replacement first writes
its complete frozen baseline. A late successful prefix advances the recovery
floor. Transport closure cancels scheduling but retains inert in-memory demand;
explicit admission retirement discards it. City fly-in acknowledgement resets
with the manager. Guardian ship readiness latches after successful completion,
and a named coordinator retry resumes later player/movie work even once the
completion latch is set.

Immediate prior-clock diagnostics produce all expected rows/contexts and both
Ready records exactly: May5/5 ordered rows with4 complete responses exact,
sequence87 versus91; July30 1/1 row with0 complete responses exact, sequence90
versus92. A separate conditional oracle supplies simulation clock samples90
and91 as explicit inputs and matches all6 complete selected responses across2
windows, including context, token, variant and body. This is state-plus-dispatch
input equality, not prediction of retail scheduling or cipher/TCP equality.

Nine real writer cases cover Guardian/Moon/City blocked writes, canceled waiters
with late success, and failed retries. Two replacement cases cover failed2→3
plus pending3→0 and late-successful2→3, failed baseline byte equality, late
baseline success, ordered applications and fresh manager readiness without a
repeated C15. Existing wrong-goal/reorder/duplicate tests retain their behavioral
assertions at explicit coordinator boundaries. Urgent coalescing and changed-goal
rejection are checked. The real five-mission award fixture now forces Guardian
completion failure through the wakeup before its existing identity/XP/idempotence
checks. A fixture-only connection type assumption was repaired during that test.

Exact source `3ba545dccd4ef007f0d64c960c277c10a0961f6434d9c5508a64e6aa534efb07`
(1248 files,20 changed from the accepted outro checkpoint) passes focused2.532s,
full bapwire/game/BAP0.006/12.160/20.346s, affected race30.429s,
staticcheck0.8.1 with empty output and combined causal4.862s. Diff check is clean.
Commands, manifests, source hashes and all5 check-log hashes are in
`captures/ps3/analysis/peer-parity-20260929/guardian-load-publication-checkpoint.json`;
source hashes and ordered capture details are in
`captures/ps3/analysis/peer-parity-20260929/guardian-load-publication-evidence.json`.

No runtime was launched. Next remains later Guardian intro chronology, original
encounter membership/global full-input comparison and shared City/direct-Lair
stage integration. Review identified existing downstream limitations: City
mutates movie/lifetime before its direct write, and scripted startup sets Started
before `a.ready` succeeds. Those remain explicit adapter work, not an end-to-end
continuation claim for this load checkpoint. Other converted windows and all
historical native acceptance runs remain open.


### September29 — Guardian intro successor publication chronology

First-movie Retired now records only that transition. Its exact successful
whole-write receipt retains typed second-movie demand; the existing snapshot
drain constructs a distinct frozen activation. The writer does not encode or
take the activity lock. Failed, canceled-waiter/late and replacement publications
retain the same-lifetime intent without another C12 or a gameplay clock start.

May622/context45 and624/context46, and July30 3066/context73 and3072/context74,
match all four complete55-byte selected responses in separate successful batches
from earlier retained authority/manager incidents plus explicit simulation
samples132/143 and1101/1116. These samples are exogenous inputs, not recovered
arrival-time scheduling; no fixed11/15tick production delay is added. May has no
intervening selected-account input. July3071 is C0f activity-client keepalive,
not refresh. The audit queues it between receipt stages and awaits completion;
its exact processing order relative to successor write remains unconstrained.
This is conditional output equality and receipt ordering, not complete
chronological request processing, cipher or TCP parity.

The first July harness omitted Session.lifetime and therefore idle ownership,
causing the legacy immediate-empty-status fallback. Restoring the earlier
successful S05 receipt with the declared non-due three-second idle deadline
corrected the fixture without serving changes. Metadata-only selection opens
only the actual intervening request payload before generation, not target S05s.

Exact source1bb183f6ea4a22867a29746525e6bdcb004e21f35b6205e3a4288e9d44be0c25
(1249files) passes focused2.840s, full bapwire/game/BAP0.004/12.022/20.103s,
affected race repeated twice54.755s, staticcheck0.8.1 empty and preserved causal
checks5.826s. Behavior checks inspect actual decoded separate writes through
failed/late retirement and replacement, including retained Ended activation
lineage. Commands/source/log hashes and scope are in
`captures/ps3/analysis/peer-parity-20260929/guardian-intro-chronology-checkpoint.json`;
raw source hashes and ordered frame inventories are in the adjacent
`guardian-intro-chronology-evidence.json`.

No runtime launched. Original encounter membership/global ordered-input audit,
City/scripted/direct-Lair continuation adapters, remaining converted windows
and the historical full native matrix remain required.


### September29 — Compound encounter load/startup publication

The complete May encounter input inventory showed Playing739/context84 before
server Goal0 application/context85. This corrects the earlier overly strict
packet-level load-before-startup assumption. The existing selected-account
publisher now prepares Guardian startup on a private typed core/wire between
observation/globals and final applied membership. The entire burst owns one
successful write boundary; authority and gameplay clock commit only then.
Frozen retry retains contexts and samples. Newer observed cinematic revisions
survive older receipt acknowledgment, and real replacement admission retains
published baseline plus validated Ended/Retired activation lineage. A canceled
waiter cannot strand a later rejected receipt: world rejection invalidates its
operation and stops retry scheduling without discarding typed recovery inputs.

Earlier719 proves all40 authored primary local keys for requested112 even while
Current is withdrawn. Cutoff731 restores already-published globals730, replays
outstanding actual C15 input728, then handles731(C12/C06),736(C24),737(C24/C15)
through the full admitted handler with declared coordinator flushes. All four
original732/733 responses match exactly. The nine-response window matches9/9
with explicit simulation dispatch388,8/9 at the immediate prior clock. This is
state-plus-dispatch-input equality, not recovered retail scheduling or cipher/
TCP parity. Wider cutoff728 remains9generated/11expected and0complete ordered
matches because the standalone730 globals boundary is not yet reconstructed.

Focused tests cover partial failure/frozen retry, newer one-shot movie input
while blocked, canceled-waiter late success, actual replacement Ended/Retired,
private context exhaustion and late world rejection. The latter first consumed
a preceding C15 scene/status batch; it now awaits the exact compound receipt.
The initial prior-input helper expansion also let coalesced C15 overwrite the
older C06-only Ready audit; preference was fixed without changing expectations.
Existing chronology changes only extract a metadata-only plural request reader,
and the ordered startup survey adds the encounter cutoff. No target-derived
state, altered expected bytes or production scheduling delay was introduced.

Exact source6af63f0032e0776c315b9da25a96d65a1ad74842081a4549f963a6a061fb74d7
(1251files,11changed) passes focused1.981s, full bapwire/game/BAP
0.004/12.428/19.721s, affected race40.010s, staticcheck0.8.1 empty, and preserved
causal suite6.372s including results3/3 and earlier startup/chronology/passenger
scopes. Diff check is clean. Exact commands and manifest/source/log hashes are
in `captures/ps3/analysis/peer-parity-20260929/guardian-compound-load-checkpoint.json`;
source hash, frame inventory and explicit comparison limits are in the adjacent
`guardian-compound-load-evidence.json`.

No runtime launched. Next is wider728 standalone globals classification, then
City/direct destination cinematic typed-stage delivery, scripted Started-before-
ready failure and direct Lair adapters. All remaining converted windows and
historical full native acceptance remain open.


### September29 — Wider encounter prior-global queue classification

Read-only cross-capture analysis found May730 globals byte-identical to706/717,
still insertion113;732 first publishes112. July30 Current3124 has the same
Current112/state5/clientGoal3/serverGoal2 but nextglobals3136 already112.
Other May/July wall and Venus Current transitions also publish the new insertion
next. Therefore no universal Current→old-global echo was added. Original69fe05b
explicitly replayed730 for guardian-gameplay-current; its scheduling/state
boundary stays in scope, but no earlier C11/C24 trigger for a repeated refresh
was established.

A separate conditional oracle declares an earlier queued globals refresh as
prior state, builds it from typed717 globals, freezes it before728 through the
existing prepare owner, then flushes after actualCurrent728. With dispatch388,
all11 responses through739 match complete selected bytes/context. The original
unconstrained9/11 diagnostic remains. This proves generative capability from
transparent pending state, not the historical cause of that pending stage or
retail scheduling. No serving code changed.

Audit source966f5f871d344393fd31eec357c6d92a786bd98503bc153b26366416493598e2
(1252files,2audit changes) passes focused1.587s, tagged staticcheck0.8.1 empty,
formatting/diff review. Detailed scope, four capture hashes, source and log hashes
are in `captures/ps3/analysis/peer-parity-20260929/guardian-prior-global-queue-audit.json`.
Proceed to concrete City/scripted/direct-Lair adapters; historical pending-refresh
cause remains explicit rather than an invented production retransmission rule.


### City owned cinematic publication and applied-load acknowledgment

The City inventory resolved C24 against actual fields in two independent runs:
hardware3683/context73 and P4514/context90 explicitly apply serverGoal0 at
revision20; their revision19 predecessors omit Load and retain serverGoal3.
The generated adapter now binds fly-in eligibility to its own successful matching
publication revision. Valid phase0 manager Ready precedes load completion, while
cinematic activation remains gated. Shared frozen sensor stages retain observed
intent separately from published authority, preserve activation lineage and
replacement baseline ownership, and advance retirement continuations only from
the exact receipt. Countdown derives its sample before final framing.

The new outer history retry test found that the City-only character refresh
returned queue-insertion success. It now waits on the existing writer completion.
The test injects a main-writer completion error, verifies the durable award exists
but movie publication waits, then ordinary traffic retries without another C24 or
new award timestamp. This is not an actual main-socket partial io.Copy test; the
movie writer and existing generic writer failure tests provide their own scopes.
Other new behavior covers early C24 under blocked/failed/late load writes,
replacement after committed Goal0 with no backlog, pending Ended after partial
movie write, transactional preparation failure, and separate final retirement,
timer/Countdown and Phase8 output.

Causal selected-stage results are explicitly bounded: Ready after earlier queued
coordinator publications is1/1 with dispatch64; initialCinematic is1/2 with
dispatch69 (740-byte handshake exact, movie71vs72); separate pending movie after
the earlier handshake is1/1 with dispatch71; hardware/P phase1 C24 each produce
an exact55-byte movie response with dispatch148. Immediate diagnostics remain;
S12 companions and full Ready/retirement windows are not closed. The historical
P161-row City prefix is now durable under
`captures/rpcs3/analysis/peer-parity-20260929/historical-p-city-startup-prefix.jsonl`.

Exact source1778a92bb72e96df425d6b876aa3b0cb0c4ce4aa7d00b44f216cc61dda5eedbd
has1255files/17changes against966f5f. Focused2.409s; full bapwire/game/BAP
0.004/13.542/20.962s; affected race11.819s; staticcheck0.8.1 empty; preserved
causal7.492s; diff review clean. Source/log/capture hashes and exact commands are
in `captures/ps3/analysis/peer-parity-20260929/city-owned-publication-checkpoint.json`
and `city-owned-publication-evidence.json`. No runtime launched. Required City
S12, destination/scripted/Lair adapters, remaining original converted windows,
final-tree CI and historical native mission matrix continue after this checkpoint.


### 2026-09-29 — City typed activity events and retirement windows

Recovered shared server S12 envelope8080097d and descriptor-backed phase/player/
result payload layouts8080048e/80800d14/80800595. Native receiver evidence and
remaining event-registration/class linkage limits are in
`captures/ps3/analysis/peer-parity-20260929/activity-events-native.txt`; the ELF
provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Unknown scalar semantics remain explicit; ScenarioHash derives from the full
authored package name. Corrected the earlier misaligned content-handle candidate.

Shared typed event state freezes serial/body once per occurrence, acknowledges
only exact whole writes, and clones pending state on same-world replacement.
City setup follows matching membership receipt, first retirement announces the
next phase/Goal1 before separate installation/Goal2, and the second load operation
includes its result event before applied membership. Current validated C16-aware
identity is an occurrence-time snapshot; its replacement retention is a chosen
server recovery policy, not proved native receiver behavior. Failed entry
membership/event replacement cannot bypass fresh matching receipt eligibility.

Causal windows: first retirement5/5 with declared dispatch (immediate3/5), final
retirement3/3 with declared dispatch (immediate0/3), actual load-result operation
5/5 without dispatch adjustment. Setup compares envelope/context and431 payload
bits plus padding while explicitly excluding the unknown initial32-bit serial;
it begins from an explicitly published member, not an end-to-end join oracle.
Actual subsequent3726/3728/3732 unload input remains0/2 ordered equality, with
early membership and extra S17 claim. This diagnostic PASS is not parity.

Six-source corpus inventory has187 events,164 in the three layouts and23 other
families. Original69fe05b registered-burst mapping resolves331 definitions;19
select21 event occurrences, all three current layouts. City integrates only its
three sites. Other formerly emitted setup/phase producers and direct minimized
projection loaders remain in scope; wider retail-only families are not assumed
conversion regressions. Durable inventories and source hashes are linked by
`city-activity-events-evidence.json` in the same analysis directory.

Exact sourcef75564ccdbc7a7332304b630ce506ad8773515d81578180780e0143c18f10201
has1268files. Final full bapwire/game/BAP0.004/23.514/25.791s, race15.049s,
staticcheck0.8.1 empty, preserved causal9.333s and focused2.733s all exited0.
An earlier grouped run found six capitalized error strings under ST1005; only
those strings changed before the final complete rerun. Exact commands, all
changed-source hashes and log hashes are in
`captures/ps3/analysis/peer-parity-20260929/city-activity-events-checkpoint.json`.
No runtime launched. Next bounded discriminator is shared City/Ishtar withdrawal
with actual prior claim/source lifetime, followed by remaining direct adapters
and mandatory formerly emitted event producers. Final-tree CI/native matrix remain.

## September 30 — shared withdrawal and owned leave checkpoint

The original `city-unload` loader starts at response frame3736 but continues
through3740 under its same-token/next-request termination rule. The complete
window is S05/context81, S0b/82, S17/83, S01/84 and S02/85. The old3736-only
comparison incorrectly called the already byte-exact S17 claim extra; its
historical checkpoint remains unchanged and is superseded by this full boundary.
Actual inputs remain3726 C15 Current-1/C20,3728 C25 and3732 C0e.

A shared source-qualified compound now preserves ownership-before-membership,
then claim. The source comes from earlier owned Current, before observing the
negative Current. Empty or other-source C20 cannot borrow pending membership,
and ordinary coordinator publication still handles C15 without C20. Urgent
member updates cannot flatten frozen entity work; later releases/purges wait for
its exact receipt even after a caller cancels. Entity commit validates every
field it replaces. C0e drains already-owned replication before retiring its
exact core/generation, without creating new load/startup work. Per-attempt
notification wakes all waiters even when enqueue fails after owner replacement.

Same-world replacement retains semantic release masks, processed bits and
pending globals, reconstructing connection-bearing membership only after fresh
validated C03 and whole baseline. A second replacement preserves that state;
leave immediately after the baseline drains it without repeated C15/C20. This is
in-memory recovery, not restart persistence or a native receiver claim.

Complete City unload bytes/context match5/5 with declared simulation dispatch250
before C20 (S05 sequence251); immediate dispatch remains4/5, differing only in
that clock. No latency was fitted and serving gained no capture-specific timer.
Ishtar14262 is empty ownership-only C20; its sparse membership follows a later
C15 State4. The broader auxiliary diagnostics remain incomplete and unchanged.

Final source manifest a24f8fa139347f9ddfdc52d5728ef52a31b444d606471864f9185efc04ec3035
contains1272files,13changed since the accepted City event checkpoint. Final
full bapwire/game/BAP0.005/18.994/24.545s, race13.318s, staticcheck0.8.1 empty,
preserved causal10.484s and focused1.267s all exited0. New tests first exposed
three test-only issues: synctest cannot wait durably on a mutex; an urgent member
fixture lacked required Load bytes; and a post-write assertion raced legitimate
coordinator progress. The final test uses bounded boundary synchronization, valid
admitted membership, and decoded eventual newer membership output. Serving did
not change during those corrections; final exact-source checks were rerun.

Durable evidence and exact commands/hashes:
`captures/ps3/analysis/peer-parity-20260930/withdrawal-checkpoint.json`
(SHA c6a0da496da6be65f9b82d0adcce5c4408947f53a2bf0a8e74ca490a88eb4d39),
`captures/ps3/analysis/peer-parity-20260930/withdrawal-evidence.json`
(SHA390e7e3f8bbcd5f6388711d9eaa5f1798f7674bb333ccbdf9873b3a72c66da2a).
No native run. Next: complete original direct-loader S12 inventory and shared
entry/phase producers, then queued destination/Lair/scripted adapters. Full City,
Ishtar and final native/whole-repository CI remain open.

## September 30 addendum: shared entry draft and phase inventory

The original direct-loader inventory adds Guardian inside927/context124 to the
registered fixture sites: 22 distinct physical S12 rows, three already restored
in the bounded City scopes, eight other entry rows and eleven phase rows.
See `captures/ps3/analysis/peer-parity-20260930/activity-event-direct-loaders.json`.
This inventory distinguishes definition aliases from physical rows and excludes
the S05-only projection loaders from the event count.

The uncheckpointed shared entry draft moves membership eligibility to core-owned
state. Only successful, exact-owner whole writes update the published binding;
each receipt carries the fields present in its immutable outgoing delta. This
also handles split kind/token reports in either order without borrowing newer
observations. City retains its separate load obligation and cinematic drain.
Other supported primary cores use the existing selected publication engine.
Immediate Tower/Strike membership batches need the same receipt explicitly;
the initial queued-only draft did not cover those producers. Focused actual C15
tests now cover a failed kind write, successful token write, canceled waiter and
late successful kind retry, followed by one shared entry event. Shared Tower
room/guest ownership remains outside this solo-core adapter.

All eight original non-City entry sites match envelope/context and the 431
non-serial payload bits plus padding from an earlier published-member boundary.
City preserves the same bounded comparison. This is not full-row equality:
the first 32-bit serial seed remains unknown and serving chooses a live seed.
The first five-oracle attempt lacked Session.serviceToken in the harness; it
now restores the real earlier C03. The Tower inventory's optional connection0
selector was not an actual connection index; its admitted stream is connection1.
Actual split and immediate handler cases pass, as does existing City entry
recovery. A late-write test initially canceled the normal stream context after
each successful helper call; its corrected fixture cancels only the intended
waiter. Latest focused iteration passed in 0.604s. No grouped checkpoint or
native acceptance is claimed for this draft.

Category field intent was checked before adding bounded Strike/Patrol defaults.
The manifest derives their +44 values from selected ActivityTypeHash. Neither
1,073 manifest activity-related definitions, 20,232 extracted authored records,
nor an aligned initialized EBOOT word scan established the +48 source. FNV-1
preimages are “portal” and “daily”; they are lexical evidence, not semantic
field names. Explicit Unknown48 defaults remain restricted to Devils' Lair and
Cosmodrome Patrol. See
`captures/ps3/analysis/peer-parity-20260930/activity-entry-category-evidence.json`
(SHA1c151b7ce1b58979c85c4bf7b202fa8dff9cf973c0794f7fecc02b8b1cedb43d).

The next phase-event inventory is read-only evidence, not completed producers.
Eight mandatory true notices precede primary scene S05 after owned Current;
Guardian inside's false notice accompanies the earlier authored phase change.
May683 and July30/3088 both contain false,false,true after the second movie
Retired, before Goal1 and a separate Goal2/lifetime installation. This excludes
a universal Current trigger and does not authorize a fixed three-event burst.
Distinct occurrence causes remain to be recovered. The evidence preserves
the corrected refinery source and the limits of adjacency:
`captures/ps3/analysis/peer-parity-20260930/activity-phase-lifecycle-inventory.json`
(SHA58a131b9ce078cb1f126e7be6e4302c66a6d367440fcf3876e0e29c5d557b41e).

The entry-only review candidate subsequently passed full BAP in 40.714s,
affected behavior in 1.773s, preserved selected causal audits in 7.477s,
entry/City race checks in 7.107s, and staticcheck0.8.1 with empty output.
All 1,274 source files match manifest
eda94b4af471f638c07a0048530afc4800d50bdd9d6d4de68eb5cb60b88a1bc3;
13 files changed since the accepted withdrawal tree. Exact commands, source
delta, artifact/log hashes and limits are in
`captures/ps3/analysis/peer-parity-20260930/shared-entry-review.json`
(SHA8e31b580d1fe0ac57b5fe56535ce7431fbc6614c4c74f6e2085beee3ff3affb3).
This is a review candidate, not parent acceptance or final whole-repository CI.

## October 2 addendum — acceptance and phase-boundary correction

The user clarified that capture equality is a useful differential check, not
the acceptance condition. Intentional serial and dispatch-clock differences
are acceptable when state, ordering, and behavior are sound and validated in
the native game. Unknown initial serials and unrecoverable retail scheduling
are therefore not blockers. No runtime acceptance is claimed by this addendum.

Correction to the September 30 phase inventory wording: there are eight
mandatory notices with Unknown28=true, but only seven follow owned Current.
Guardian's intro true notice is the eighth and precedes Goal1, the separate
Goal2/lifetime installation, and Current112. The preserved inventory's detailed
rows already show this counterexample; its opening sentence and the earlier
paragraph above overgeneralized the count. The frozen artifact is unchanged.

Read-only review found that immediate C15 scene publication initializes retained
authority, VisitedScenes, and ClientSceneInitialized before its direct write.
Deferred scenes already have an owned snapshot demand and frozen story receipt.
The next implementation will reuse that ownership boundary for phase notices
and scene rows, preserving failed-write intent and replacement baselines.
Authored phase announcements remain distinct from scene entry; neither a fixed
Guardian three-event burst nor a fitted delay follows from the observations.
The thirteen files in the shared-entry candidate remain held for parent review.
