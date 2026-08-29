# Patrol Plains / Oasis: checksum and admission investigation

Date: 2026-08-19

This is an append-only continuation of
`progress_logs/2026-08-11-patrol-plains-oasis-server-driven.md`.  The goal
remains a server-driven load of `patrol_plains_com01`, requested slice-set
name `oasis` (`FNV32 0x299009a8`), without an EBOOT activity-force patch.

## Experiment-selection rule

Before choosing another packet mutation or runtime probe:

1. Re-read the current notes and the older run record, not only the most
   recent experiment.
2. Reconstruct the strongest phase-matched positive and negative A/B.
3. Verify that the candidate run reaches the same UI, connection, authority,
   and request phase as the control.
4. State a falsifiable prediction before starting the run.
5. Treat a missing hit as evidence only when a known-positive sentinel in the
   same trace also fires.

This rule changed the direction of the investigation twice in this addendum:
the old state-6 readiness traces were found to be teardown samples rather than
forward-transition samples, and the zero-hit slice traces were rejected after
their positive sentinels also failed.

## Re-evaluation of runs 318-324

- Runs 318 and 321 reached the state-6 handler only after role state had
  already become `36`.  Both skipped the intended readiness predicates and
  entered failure/timeout handling.  The nominally native run therefore does
  not provide a positive control for that handler.
- Runs 322-324 did not hit the proposed `0x36e9xx..0x36ecxx` transition-stage
  sites in a native run.  Those sites were discarded as the next
  discriminator.
- The useful older A/B remains the activity response/slice lifecycle:
  run 281 (native Mars) reached `0x333714`, `0x333764`, `0x14d700`,
  `0x333694`, `0x3336a8`, `0x2fcf74`, `0x92edc4`, `0x91f940`, and
  `0x91fa40`; run 282 (Deltas-primary) reached the early world-state apply but
  none of those slice-success sites and did reach reset handling.  Run 305's
  local-status negative similarly failed before those success sites.

## Runs 325-334: authority, resource load, and continuation

- Run 325 reproduced native Mars authority: installed owner
  `act_mars_m01_valley` and initial slice worklist `0x91,0x91,0x48`.
- Run 326 changed only the transplanted primary authority and installed owner
  `patrol_deltas_com01` with one initial slice `0x18`.  This is strong evidence
  that global authority selects both the scenario resource and initial-slice
  worklist.
- Runs 327/328 installed target owner `patrol_plains_com01`, but did not
  activate it.
- Runs 329/330 showed the Plains package request and alternate-resource load.
- Runs 331/332 showed successful target readiness, resource swap, and setup;
  the remaining divergence was the post-package continuation result.
- Runs 333/334 localized that divergence to an `activity checksum mismatch`
  diagnostic in the chain
  `0x1555c4 -> 0x35c174 -> 0x33600c -> 0x335dac`.

## Correct interpretation of global-state `+0x5c`

Static and runtime work around `FUN_00272a78 @ 0x00272a78` proved that decoded
global activity state `+0x5c` is an activity-resource checksum, not the
requested slice-set hash.  It is compared against the role-specific installed
activity resource descriptor:

- native Mars primary/full checksum: `0xfaed265c`
- Plains primary/full checksum: `0x3997675b`
- Mars/Plains auxiliary compact checksum: `0x325c4bed`
- Deltas primary/full checksum: `0x6a556a7f`
- Deltas compact checksum: `0xe354f1ea`

The installed Plains descriptor was observed as:

```text
00000ad9 07c2bdb2 3997675b 325c4bed
```

The target installed resource is
`patrol_plains_com01:scenario_client`, tag `0x80d00042`, reference
`0x8106467d`, from `ps3_mars_activities_activityo_0280_5.pkg`.

The replay implementation was corrected so full/Mars-shaped state carries
`0x3997675b`, compact auxiliary state carries `0x325c4bed`, and
`0x299009a8` remains only the requested `oasis` name hash.  Logging now labels
these separately.  `go test ./internal/bap` passed after the change.

## Runs 338-345: admission and world commit

- Runs 338/339 armed at the wrong Director phase and did not open activity
  TCP.  They are invalid zero-hit attempts.
- Re-reading run 335 recovered the required order: open and visually verify
  the activity card first, then arm the debugger, then press Launch.  Opening
  the card itself does not open the activity connection.
- Run 340 followed that order and proved the old mismatch exactly:
  host/global value `0x299009a8` versus local resource `0x3997675b`.
- Run 342, an uninstrumented run with the corrected checksum, advanced much
  farther through the selected-account request sequence but returned to orbit
  with `lobster` rather than rendering.
- Runs 341 and 343 were invalidated by debugger/SPU failure and timing.
- Run 344 used a register-only admission probe and proved both gates pass:
  checksum `0x3997675b == 0x3997675b`, then bubble count `29 == 29`; both
  validators returned true and neither mismatch path fired.
- Run 345 used a register-only post-admission probe and proved the entire
  outer commit chain returns success.  `0x335fc0`, `0x335fc8`, `0x335fdc`,
  `0x336000`, `0x336040`, `0x336044`, `0x35c190`, `0x35c194`,
  `0x155654`, `0x15565c`, `0x155668`, `0x155684`, and `0x333e18` fired;
  `0x333e68` and `0x333f04` did not.  The first success named
  `patrol_plains_com01`; the second named `orbit`.

Therefore the current blocker is downstream of package load, resource
readiness/swap/setup, activity-checksum admission, bubble-count admission,
world-controller commit, post-package continuation, and outer change-world
success.

## Runs 346-348: invalid non-stopping slice traces

The broad register-only slice-lifecycle preset was derived from the valid
run-281/run-282 A/B.  Run 346 had an arming race.  Run 347 explicitly reached
`Qd1TraceClearHits -> OK`, opened connection 20 with all required replay
invariants, and then reported zero at every site, including the already proven
`0x333e18` sentinel.  Its timeout cleanup also closed the GDB remote.

Run 348 reduced this to eight register-only sites and again used the exact,
screenshot-verified activity-card-before-debugger order.  Activity TCP opened,
the target global carriers were substituted, and its client request-kind
sequence matched run 345 (`3,37,48,15`, counting repeated responses), yet both
proven sentinels (`0x336044` and `0x333e18`) and every slice site reported
zero.  RSP cleanup left RPCS3 paused with SPU segfaults.

Runs 346-348 are instrumentation failures, not evidence that the corrected
replay no longer reaches commit.  Do not mutate packets based on these zero
counts.  The next probe should be a single ordinary software breakpoint at a
proven safe success gate in a fresh emulator process.  Only after that
sentinel is observed should the first slice-publication boundary be tested one
site at a time.

## Added runtime probes

`tools/rpcs3_rsp_probe.py` now contains:

- `activity-admission-gates-minimal-v124`
- `activity-change-world-post-admission-minimal-v124`
- `activity-state6-readiness-minimal-v124` (retained for provenance; the old
  native trace does not make it the next useful experiment)
- `activity-slice-lifecycle-minimal-v124`
- `activity-slice-boundary-narrow-v124`

All are diagnostic-only; none mutates client code or activity state.

## Runs 349-352: all-stop breakpoint path closed

- Run 349 hit the already-proven `0x00333e18` success gate with `r3=1`, but
  single-step timed out and RPCS3's SPURS/SPU workers crashed.
- Run 350 did not reach a valid Launch phase before its paired stopping trace
  timed out.
- Run 351 coupled the arm and Launch correctly.  `0x00333e18` hit with
  `r3=1`, but removing the breakpoint and continuing left NIP at the same
  instruction.
- Run 352 explicitly emulated the original `cmpwi`/branch outcome and moved
  NIP from `0x00333e18` to `0x00333e20`.  The PPU still did not continue.
  RPCS3 logged four SPURS/SPU fatal faults immediately after the stop.

This closes the all-stop breakpoint path for activity-transition work.  The
stop itself destabilizes the active SPUs; instruction emulation cannot repair
the run afterward.

## Pre-armed passive tracepoints

The custom RPCS3 build can install persistent non-stopping tracepoints before
the game boots through `RPCS3_D1_TRACE`.  The implementation is in
`.d1/rpcs3-src/rpcs3/Emu/GDB.cpp` (`load_d1_trace_env` and
`try_prearm_d1_tracepoints`).  These points survive a passive GDB query and do
not require attaching during the transition.  Query them with:

```text
python3 tools/rpcs3_rsp_probe.py <preset> --trace-dump-only --trace-counts-only
```

Do not substitute a late `--trace-only` attach: runs 346-348 showed that a
late-added trace can report zero even at a proven-positive sentinel.

## Run 353: commit succeeds, original boundary trace was sampled too early

Run directory:
`.d1/runlogs/activity-prearmed-slice-boundary-plains-oasis-v52-v41-20260819-353/`.

RPCS3 was pre-armed with the two commit sentinels and the first slice-lifecycle
sites.  The screenshot-verified Exclusion Zone card was used as the launch
trigger.  Relative to the pre-launch baseline, the first post-launch query
showed:

```text
0x00336044 +1  world-controller commit returned
0x00333e18 +1  outer change-world success
all initial-slice/instantiation/callback sites +0
reset site +0
```

At that sampling point this proved that Plains/Oasis committed successfully
but had not yet entered the native initial-slice path.  Run 354 below showed
that the stage transition polls for longer than this first sampling window,
so the `+0` slice result is timing-bounded rather than a permanent absence.

## Run 354: stage 32 eventually advances to initial-slice loading

Run directory:
`.d1/runlogs/activity-prearmed-stage32-plains-oasis-v52-v41-20260819-354/`.

Static analysis identified the stage-32 completion handler at `0x00371844`:

```text
first = FUN_0033e4a8()
if first != 0:
    request stage 0x21
else if FUN_0033d4f8() == 0:
    request stage 0x21
else:
    FUN_0033d950()
    FUN_00534d0c()
```

Stage `0x21` is `activity:initial_slice_set_loading`.  Run 354 pre-armed both
predicate returns, both branch outcomes, the stage-transition entry, the
commit sentinels, and the initial-slice marker.  Before Launch the relevant
stage-32 counts were zero.  After Launch the stable counts were:

```text
0x00336044 = 5  (baseline 3)
0x00333e18 = 5  (baseline 3)
0x00371844 = 100
0x00371858 = 100  first predicate returned
0x00371864 = 100  alternate predicate returned
0x0037186c = 99   alternate/poll path
0x00371870 = 99   alternate/poll completion
0x00371878 = 1    select stage 0x21
0x0037187c = 1    request stage 0x21
0x00355d54 = 29  (baseline 17)
0x00333714 = 4   (baseline 3; initial-slice marker +1)
0x00335784 = 0
```

The result falsifies the hypothesis that Plains/Oasis is permanently diverted
before stage 33.  The client polls the alternate/not-ready path 99 times,
then requests stage 33 once, and enters the initial-slice handler once.  A
later screenshot shows the eventual `lobster` return to orbit.  The current
blocker is therefore inside or after initial-slice processing, not between
world commit and stage 33.

The next experiment returns to the strongest older phase-matched A/B rather
than inventing a new packet mutation: run 281 native Mars reached event
`0x12`, slice transition/instantiation, event `0x11`, callback, and kind
`0x20`; runs 282/305 did not.  A fresh pre-boot passive trace will arm that
entire lifecycle.  Its falsifiable result is the first native-positive site
whose launch-relative count does not advance, with `0x00333e18` and
`0x00333714` retained as same-trace positive sentinels.

## Run 355: Oasis completes slice instantiation but misses current-slice callback

Run directory:
`.d1/runlogs/activity-prearmed-full-lifecycle-plains-oasis-v52-v41-20260819-355/`.

This was the planned full-lifecycle follow-up, pre-armed before boot and
launched from a screenshot-verified Exclusion Zone card.  Relative to its
pre-Launch baseline, the target transition added:

```text
0x00336044 +2  world-controller commit returned (target, then orbit)
0x00333e18 +2  outer change-world success (target, then orbit)
0x00333714 +1  event 0x12 / initial-slice marker
0x00333764 +1  TransitionActivitySliceSet
0x0014d700 +1  successful slice-set instantiation
0x00333694 +1  event 0x11 / completion marker
0x003336a8 +1  current-slice completion notifier
0x002fcf74 +0  activity-client current-slice callback
0x0092edc4 +0  activity transport current-slice dispatcher
0x0091fa40 +0  selected-account kind-0x20 generator
0x0033ad1c +1  state-7 watchdog expiry
0x00335784 +0  older sibling state-apply failure reset
```

The launch-relative slice ordinal was `0x48`; earlier boot-local slice
transitions used `0`, `0x10`, and `0x18`.  At watchdog expiry the role state
was still 7 and its elapsed counter was `0x66` against threshold `0x64`, after
which the client emitted reset event `0x1f` and returned to orbit with
`lobster`.  This is a different failure mode from the old Deltas/state-36
sibling reset.

The selected-account choreography agrees with the runtime boundary.  Native
run 281 eventually emits kind `0x20`; run 355 never does and closes the
activity connection after the terminal `0x0e` sequence.  Because
`0x0091fa40` is downstream of `0x002fcf74`, the missing packet is currently a
symptom of the missing callback, not evidence for a new inbound packet
requirement.

Static analysis of `0x003336a8 -> 0x0014c324 -> 0x0014c008` and a passive
post-run memory read refined the next boundary.  The publisher object is
valid: object `0x01a1dc7c` points to backing object `0x60155c80`, whose
`+0x110c` current-slice slot is `0x48`, not `-1`.  The wrapper at
`0x0012f5cc` dispatches through the global activity-client interface's vtable
slot `+0x1d8`; in native run 281 its direct `bctrl` reaches `0x002fcf74` with
LR `0x0012f5fc`.  The global interface and vtable are still live after the
failed run (`0x01897c44 -> 0x01ab9d7c`, slot descriptor
`0x01854148 -> 0x002fcf74`).

This leaves a tightly falsifiable control experiment before any replay
mutation: pre-arm `0x0014c008`, its `+0x110c == -1` gate, the
`0x0012f5cc` call/return, and `0x002fcf74` for both native Mars and the same
Plains/Oasis topology.  If native calls `0x0012f5cc` for slice `0x91` and
Oasis exits early with `+0x110c == -1`, the current-slice publication is
racing teardown.  If both call `0x0012f5cc` but only native reaches
`0x002fcf74`, the interface target/registration changes during the Oasis
transition.  No packet or client mutation should be attempted until that A/B
is measured.

## 2026-08-20 Addendum: Publisher Ordering And Early-State Experiment, Runs 356-370

This pass again started by reconstructing the strongest older A/B rather than
choosing a new payload field.  Native locally hosted Mars is the positive:
install current slice, event `0x11`, callback, live transport, kind `0x20`.
The phase/topology-matched Plains/Oasis primary/local-status replay is the
negative: successful target slice instantiation, event `0x11`, no callback or
kind `0x20`, then the state-7 watchdog and `lobster`.

Runs 356 and 358 re-established the native publisher and transport controls.
Native retained slot `0x91` through event `0x11`, called `0x002fcf74`, reached
the live transport accessor/dispatcher, and generated kind `0x20`.  Run 357
was not a target-slice comparator because its publisher call used `0x18`.
Runs 359 and 360 repeated the target topology: target transition,
instantiation, event `0x11`, and notifier all ran, but the event-time publisher
slot was `-1` and the callback was absent.

Run 361 traced the complete native slot lifecycle: store `0x91`, retain it
through event `0x11` and the callback, then clear normally.  Run 363 traced the
valid Oasis lifecycle: store/instantiate `0x48`, but event `0x11` observed
`-1`; no normal clear ran, and a later PINE read still returned `0x48`.
Per-PC trace rings do not establish cross-PC order by themselves, but this
exactly matches the older run-262 hybrid sequence and differs from native
run 263.  The target slot is not being destroyed before publication; the
completion event is scheduled before the target store.

The wire chronology then supplied one narrow server-side hypothesis.  Native
run 361 made its full activity state available before continuation and the
main-BAP preparation batch.  In run 363 the target bootstrap arrived first,
the main preparation rows followed, and only then did the client request the
large target state.  The experimental mode
`patrol-plains-oasis-primary-early-state-local-status` copies the future full
state phase into the first bootstrap heartbeat while retaining the proven
primary/local-status topology and consuming the original phase later.

Runs 364-367 did not actually exercise that hypothesis.  The first versions
missed the live replay return path.  An exact offline replay of run 367 then
found the remaining matcher defect: promotion runs before normal server-side
projection, so the bootstrap frames still have raw Mars body lengths
`0x01/342` and `0x05/339`, while the predicate accepted only projected target
lengths `0x01/351` and `0x05/285`.  The predicate now accepts both raw and
projected carrier shapes, and the durable unit test exercises the raw form.
The temporary ignored-run regression test was removed after it proved this
sequence:

```text
first 0x25:
  bootstrap 0x01/342, 0x02/5, 0x05/339
  promoted full state 0x05/8568, 0x01/342, 0x02/5
later compact 0x15:
  consumed without queuing a duplicate state phase
next 0x25:
  continuation 0x0b/26, 0x01/342, 0x02/5, 0x12/62
```

Run 368 was discarded before Launch.  Its Mars destination POST had been
accidentally placed after a no-match `rg` under `&&`, so it never executed;
the screenshot correctly showed a Director with no Mars node.  Run 369 used
a fresh DB, independently verified
`mars_exclusion_zone_full_companions`, showed the Exclusion Zone card, and is
the first valid live early-state result.  The server logged
`selected_account_promote_patrol_primary_state_at_25=true` and the actual
promotion.  Projection expands the promoted full-state carrier to the target
`0x05/33942` form.  The response chronology was:

```text
11:11:55.840  target bootstrap 0x01/351, 0x02/5, 0x05/285
11:11:55.940  promoted full target state 0x05/33942
11:11:55.983  promoted target global/status 0x01/351, 0x02/5
11:11:56.001  continuation 0x0b/26
11:11:56.036  main-BAP preparation batch begins
```

Despite this native-like wire order, run 369 returned `lobster`.  Relative to
the exact pre-Launch baseline, callback, dispatcher, transport generator, and
kind `0x20` remained zero.  The target event publisher still recorded
`r3=-1` with target argument/current context `0x48`; target `0x48` was stored
and instantiated afterward and remained readable at `0x60156d8c`.

Run 370 tested the only remaining timing interpretation justified by that
trace.  It used the selected-account semantic prep marker and delayed the
main-BAP prep batch by 100 ms after readiness.  This gave the promoted 33,942-
byte target state more processing time without changing any rows or publishing
prep early.  The marker, promotion, semantic gate, and delay all fired.  The
result and complete passive counts were identical to run 369: event `0x11`
still saw `-1`, target `0x48` installed later, and callback/transport/kind
`0x20` had no launch-relative hits.  This closes further wall-clock tuning of
the same response family.  The client chooses the event-versus-install order
from state/response semantics, not from a small processing-time gap.

Useful local evidence:

- `.d1/runlogs/activity-prearmed-current-slice-slot-native-mars-v52-v41-20260820-361/`;
- `.d1/runlogs/activity-prearmed-current-slice-slot-plains-oasis-v52-v41-20260820-363/`;
- `.d1/runlogs/activity-bootstrap-promoted-valid-plains-oasis-v57-v41-20260820-369/`;
- `.d1/runlogs/activity-bootstrap-promoted-gated100ms-plains-oasis-v57-v41-20260820-370/`.

Before the next mutation, re-read the response-boundary controls from runs
229-238 and 279-307 together with the slot-order controls above.  A useful next
experiment must change the semantic boundary that selects the event schedule,
or identify its client-side input, rather than moving the same state/prep rows
earlier or later.

## 2026-08-20 Addendum: Persistent-Task Producer Model And Delegated Run 373

The next experiment was chosen only after another complete read of both Oasis
progress logs and the current `notes/private-server.md` model.  The positive
remains native locally hosted Mars: install slice `0x91`, publish event `0x11`,
call the current-slice callback, reach live transport, and emit kind `0x20`.
The negative remains Plains/Oasis primary/local-status: event `0x11` observes
`-1`, target slice `0x48` installs afterward, and the state-7 watchdog expires.
Runs 229-238 and 279-307 again rule out native response placement, membership
bridges, or another coarse preparation delay as sufficient changes.

The improved annotations in the local `EBOOT.1.24.elf` Ghidra program sharpen
the ordering boundary.  The two observed callbacks are different persistent
tasks, not two parts of one callback:

- `0x00333658` is the slot-1 current-slice completion/event-`0x11` task;
- `0x003336dc` is the slot-2 initial-slice/event-`0x12` task, which calls
  `TransitionActivitySliceSet` at `0x00333764`.

The common scheduler begins at `0x00126aa8` and walks 19 task slots in
ascending order.  Callback descriptors are at scheduler `+0x80 + slot*4`, and
ready states are at `+0x11c + slot*4`.  State `2` is runnable, becomes `3`
while the callback executes, and is reset afterward.  If slots 1 and 2 are
runnable in the same pass, slot 1 necessarily runs first.

The common task submitter at `0x001268d4` takes scheduler base in `r3`, slot in
`r4`, and an optional copied payload in `r5`.  The concrete producers found so
far are:

- `0x00532b90`: activity-resource state machine submits slot 1;
- `0x00532e88`: the same state machine submits slot 2 after its initial-slice
  readiness path;
- `0x00354240`: an alternate world-controller path submits slot 2.

This produces a falsifiable discriminator before another replay mutation.
Native Mars is predicted to submit/readify slot 2 through `0x00354240` before
slot 1 becomes runnable.  Plains/Oasis is predicted to submit slot 1 first and
later submit slot 2 through `0x00532e88`.  A global ordered trace can directly
support or falsify both parts.

`tools/rpcs3_rsp_probe.py` now contains the passive preset
`activity-task-submit-order-v124`.  It traces the common submitter, both slot-2
producers, the slot-1 producer, the two callbacks, the slice-transition call,
and a world-transition sentinel.  Its default memory rules capture the
scheduler callback/state header and submitted payload.  The preset
intentionally has no per-PC dump filter because the global hit-ring order is
the evidence under test.  Python compilation and `git diff --check` passed.

Run 371 was interrupted during the deterministic title initialization before
the activity card or Launch.  It opened no relevant launch trace and is not
protocol evidence.

At the user's request, live RPCS3 execution is now delegated to one Daybreak
Blue xhigh subagent at a time.  The durable prompt and failure-prevention
standard is `notes/rpcs3-subagent.txt`.  It fixes the custom RPCS3 binary, the
marker-free signed-manifest ELF and hash, deterministic-script serialization,
pre-login destination verification, pre-boot trace arming, same-command
time-relative capture, validity sentinels, and cleanup requirements.  Run 373
is the fresh delegated native-Mars producer-order control.  No Plains/Oasis
variant will be selected until that control yields a valid global order.

### Run 373: invalid active-collector native control

Run directory:
`.d1/runlogs/activity-task-submit-order-native-mars-v57-v41-20260820-373/`.

The first delegated native control verified the exact custom RPCS3 binary,
marker-free signed-manifest ELF and hash, fresh Mars projection, Exclusion Zone
card, connection 20, and all required replay invariants.  The launch-window
collector cleared the pre-armed trace successfully before Launch.  The run is
nevertheless invalid for the producer-order question because the known native
slot-2 sentinels did not fire:

```text
0x001268d4  2  (slot 1, then slot 3)
0x00333658  1  slot-1 callback
0x003336dc  0  slot-2 callback
0x00333764  0  TransitionActivitySliceSet
0x00354240  0  alternate slot-2 producer
0x00532e88  0  state-machine slot-2 producer
```

The client disconnected after only `0x03,0x11,0x25` selected-account requests
and showed `porpoise`.  This differs from the valid run-361 native control,
whose server flags and authority mode were otherwise equivalent.  The material
new variable was leaving an RSP `--trace-only` collector attached across
Launch.  Do not interpret the observed slot-1 hit as native ordering; the same-
trace positive lifecycle was absent.

The retry will keep the same pre-boot tracepoints but remove that perturbation:
use passive `--trace-dump-only` queries before and after Launch and compare the
global rings, without clearing/continuing/interruption across the transition.
Its falsifiable result is restoration of the native slot-2 lifecycle.  If the
native sentinel remains absent, the next controlled difference is the legacy
server binary version or UI route, not Plains/Oasis state.

The delegated-run standard was updated after run 373.  Headless runs now use
`tools/input_examples/from_charselect_titan_orbit_settled.d1script` instead of
a YAML flow whose final ordinary-window screenshot fails without a window.
Native PNG copies must also validate a stable nonempty temporary file before
renaming; the run-373 `+8s` copy raced the renderer and was zero bytes.

### Run 374: passive retry remained an invalid native control

Run directory:
`.d1/runlogs/activity-task-submit-order-passive-native-mars-v57-v41-20260820-374/`.

Run 374 repeated the exact custom RPCS3/EBOOT/hash, fresh v57/v41 servers,
independently verified Mars projection, Exclusion Zone card, connection 20,
and replay-acceptance invariants.  Unlike run 373, no RSP collector remained
attached across Launch.  The already armed trace was read passively before and
after Launch without clearing it.

The client progressed farther than run 373, issuing selected-account kinds
`0x03,0x11,0x25,0x30,0x15,0x25`, but still ended at `porpoise` without kind
`0x20`.  The launch-relative trace-count changes were:

```text
0x001268d4  13 -> 15  common submitter
0x00333658   3 ->  4  slot-1 callback
0x003336dc   3 ->  3  slot-2 callback
0x00333764   3 ->  3  TransitionActivitySliceSet
0x00354240   0 ->  0  alternate slot-2 producer
0x0036ebf8   0 ->  0  world-transition sentinel
0x00532b90   2 ->  2  state-machine slot-1 producer
0x00532c90   3 ->  3
0x00532e24 265 -> 265
0x00532e88   3 ->  3  state-machine slot-2 producer
```

The exact appended global-ring delta was submit slot 1 (`r4=1`), run the
slot-1 callback, then submit slot 3 (`r4=3`).  There was no launch-time slot-2
submit, producer, callback, or transition.  Earlier entries in the same global
ring do contain the state-machine slot-2 lifecycle for an earlier boot/orbit
slice (`0x18`), proving that the trace and producer are functional, but those
hits precede the activity-card baseline and are not Mars-launch evidence.

This remains invalid/inconclusive for the proposed native-versus-Oasis task
ordering discriminator: the native positive lifecycle itself is absent.
Removing the active collector was therefore not sufficient to restore the
successful run-361 behavior.  Do not run the matched Oasis comparator yet.
The next step is an exact historical audit of run 361 versus run 374, especially
the deleted legacy-v52/current-v57 server difference and their selected-account
response streams.  Only after the first material divergence is identified
should another live native control be selected.

The +4-second screenshot was partial despite passing `sips`, the +8-second
frame was black, and the +12-second frame showed `porpoise`.  The durable
subagent prompt now requires source size/mtime or hash stability across two
checks before copying a headless frame.  RPCS3 and both run-specific servers
were stopped, their ports were free, and the global headless marker was left
unchanged as required.

### Historical audit after run 374

The run-361/run-374 audit found a client-side divergence before any optional
authority rewrite can act.  Successful native runs 356, 358, and 361 all sent
the initial sequence:

```text
0x03, 0x11, 0x25, 0x15, 0x25, 0x30
```

The phase-matched Oasis runs 363, 369, and 370 also retained that ordering.
Run 374 instead sent:

```text
0x03, 0x11, 0x25, 0x30, 0x15, 0x25
```

Up to that inversion, run 361 and run 374 received the same replay payload
families and byte lengths.  Their only differing response bytes are expected
live session/identity projections.  The current v57 server reports every new
native-affecting option disabled when the authority override is empty; the
new code paths are flag-gated.  The v57/v52 server difference therefore cannot
explain why the client chose `0x30` before seeing the response to `0x15`.

The trace load can explain it.  Run 361's successful lifecycle preset was
sparse around one-shot publication sites.  Run 374's new task-order preset
included `0x00532e24`, a polling/state-machine point that had fired 265 times
before Launch, plus memory snapshots at every common task submission.  A trace
is passive with respect to debugger attachment but not free inside the custom
emulator; that hot instrumentation can change the race which decides whether
`0x15` or `0x30` is emitted first.

The next native control removes `0x00532e24`, `0x00532c90`, and all trace-memory
rules.  It retains only the low-frequency common submitter, both callbacks,
slice transition, candidate one-shot producers, and world-transition sentinel.
The falsifiable prediction is: if hot trace overhead caused run 374, the client
will restore `...0x25,0x15,0x25,0x30`, reach the launch-time slot-2 lifecycle,
and emit kind `0x20`.  If the inverted order or missing native slot-2 lifecycle
persists, trace load is not sufficient and the next control must isolate the
current v57 binary or the deterministic UI route.  No Oasis comparison is
valid until this native positive succeeds.

### Run 375: valid minimally instrumented native positive

Run directory:
`.d1/runlogs/activity-task-submit-order-minimal-native-mars-v57-v41-20260820-375/`.

Run 375 used the exact custom RPCS3 build, clean signed-manifest ELF, fresh
v57/v41 servers, independently persisted Mars projection, connection 20, and
the deterministic split route to the Exclusion Zone card.  It armed only:

```text
001268d4,00333658,003336dc,00333764,
00354240,00532b90,00532e88,0036ebf8
```

`RPCS3_D1_TRACE_MEM` was explicitly absent, and no RSP collector remained
attached across Launch.  The controlled prediction was supported.  The client
restored the historical first-six request order
`0x03,0x11,0x25,0x15,0x25,0x30`, emitted kind `0x20`, and retained a live
native activity session.  The +20- and +45-second frames show Mars activity
transit/loading without porpoise.

Counts changed from:

```text
001268d4=13  00333658=3  003336dc=3  00333764=3
00354240=0   0036ebf8=0 00532b90=2  00532e88=3
```

to:

```text
001268d4=17  00333658=4  003336dc=5  00333764=5
00354240=2   0036ebf8=1 00532b90=2  00532e88=3
```

The prelaunch global ring is an exact prefix of the postlaunch ring.  Its 12
new records are:

```text
submit, world transition, alternate slot-2 producer, submit slot 2,
slot-2 callback, TransitionActivitySliceSet,
submit slot 1, slot-1 callback,
alternate slot-2 producer, submit slot 2,
slot-2 callback, TransitionActivitySliceSet
```

The world-transition record identifies `act_mars_m01_val`.  Both alternate
slot-2 submissions carry ordinal `0x91`.  Native therefore schedules and runs
its first target slot-2 transition before slot 1, then publishes slot 1, then
runs slot 2 again.  This directly supports the producer-order half of the new
model and proves the trace set is a valid positive control.

Run 374's inverted request order and missing lifecycle were caused by the hot
trace/memory load, not by the current v57 native replay path.  The next run is
now the valid matched comparator: identical instrumentation, EBOOT, servers,
Mars trigger, and UI phase, changing only the explicit
`patrol-plains-oasis-primary-early-state-local-status` authority override.
It predicts slot 1 will run before the target `0x48` slot-2 transition and kind
`0x20` will remain absent.  If Oasis instead produces the native ordering and
kind `0x20`, this task-schedule model is falsified.

### Run 376: target ring supports the producer split, but the strict comparator was invalid

Run directory:
`.d1/runlogs/activity-task-submit-order-minimal-plains-oasis-v57-v41-20260820-376/`.

Run 376 kept the run-375 EBOOT, custom RPCS3 build, server binaries, Mars
trigger, deterministic UI route, and minimally perturbing trace set.  It
changed only the legacy activity authority mode to
`patrol-plains-oasis-primary-early-state-local-status`.  The expected card,
activity connection 20, replay-acceptance flags, target world-transition string
`patrol_plains_com01`, and target slice ordinal `0x48` were all present.

The run is nevertheless invalid/inconclusive as the preregistered matched
comparator because its first-six selected-account request kinds were:

```text
0x03,0x11,0x25,0x25,0x15,0x0f
```

rather than the required native/older-target control order:

```text
0x03,0x11,0x25,0x15,0x25,0x30
```

The early-state promotion fired on the first `0x25`, and the client emitted a
continuation `0x25` before the usual `0x15`.  Older runs 369 and 370 used the
same early-state family while preserving `0x15` before the second `0x25`, so
this is a real timing race.  Kind `0x20` remained absent and the run eventually
reported `lobster`.

The trace still provides useful non-adjudicating evidence.  Its prelaunch
counts matched the run-375 native baseline.  The postlaunch global-ring delta
was exactly:

```text
submit slot 3, world transition patrol_plains_com01,
submit slot 3, submit slot 3,
state-machine slot-1 producer, submit slot 1, slot-1 callback,
state-machine slot-2 producer (ordinal 0x48), submit slot 2,
slot-2 callback, TransitionActivitySliceSet(0x48)
```

The alternate world-controller producer at `0x00354240` remained at zero.
The target state-machine producer at `0x00532e88` ran only after slot 1.  This
is the predicted target ordering, but it is not by itself a valid A/B result
because the request-order prerequisite failed.  It becomes stronger when
triangulated with runs 363, 369, and 370, which preserved the normal request
order yet already showed event completion before the target slice store.

The capture batch also exposed an automation defect: screenshot validation was
serialized after each nominal sleep, shifting requested `+8s` and `+12s`
frames to approximately `+10s` and `+15s`.  Future delegated runs use one
absolute monotonic launch timestamp for all capture deadlines.

### Producer-selection static analysis after run 376

The native and target paths do not merely submit the same work item at
different wall-clock times.  They have distinct producers.

The native producer belongs to the world-controller function beginning near
`0x00354144`.  It obtains the global controller pointer from `0x003402d0`,
reads the selected slice ordinal at controller `+0xa8`, resolves it, and only
continues when the resolver status is `3`.  A jump table selected by the
controller state at `+0x00` skips states `0/1` and admits states `2/3/4`.
Provided scheduler slot 2 is free and the global gate returned by `0x00154f98`
is false, it builds the slot-2 payload from selected ordinal `+0xa8` and key
`+0xac`, then submits through the common scheduler.  Run 375 observed ordinal
`0x91` and key `0x811c9dc5` on this path.

The target producer belongs to the later activity-resource state machine near
`0x00532b20..0x00532ecc`.  Its state 0 submits slot 1, states 2/3 wait for and
resolve the activity's initial slice, and `0x00532e88` submits slot 2 after the
resolver reports status `3`.  Run 376 observed ordinal `0x48` and the same key
`0x811c9dc5` there.

The current causal hypothesis is therefore semantic and upstream of the
activity-side timer.  Native Mars already has a coherent desired/current
world-controller selection for ordinal `0x91` when the world transition
completes, so the world-controller producer can schedule slice work before
slot 1.  The Oasis projection changes the active activity resource but does
not coherently populate the world-controller's selected ordinal/key for the
target.  The world-controller producer skips; the later activity-resource
state machine eventually resolves `0x48` and submits it after slot 1.  The next
experiment must identify and project the main/world-controller input that
populates `+0xa8/+0xac`.  More activity-side timer tuning is not a meaningful
test of this model.

The selected fields are part of a replicated 0x168-byte world-controller
state, not a direct view into an activity replay row.  Construction near
`0x00350ad0` initializes two 0xa0-byte selection records: the primary begins at
object `+0x08` and the secondary/fallback begins at `+0xa8`; their keys are at
`+0x0c/+0xac`.  `0x00350a8c` exposes the primary record, and its caller falls
back to the secondary record when the primary ordinal is `-1`.  A local-host
copy lives at outer-controller `+0x88`, with a prior snapshot at `+0x1f0`.
Change detection near `0x00350be4` broadcasts simulation event `0x4f`; the
receive callback at `0x0092c920` copies the full 0x168-byte state into the
global current object through `0x0035094c`.  This means a watch on the global
`+0xa8` can stop at the later replicated copy rather than at the originating
local mutation.

`0x00340230` is the relevant outer-controller accessor.  It loads the pointer
from absolute slot `0x01abc8ac` (`0x01abc898 + 0x14`), making the native host
secondary ordinal address `*(u32 *)0x01abc8ac + 0x130`.  The next bounded
native run will arm a true one-shot RSP write watchpoint there only after the
Exclusion Zone card is reached.  Prediction: Launch writes native ordinal
`0x91` to that word before the alternate producer at `0x00354240`.  The stop PC
and registers should identify the local setter.  A stop only in the whole-state
copy path, no stop, or a different value falsifies the address/ownership model
and requires offline correction before another gameplay variant.

### Run 377: stopping watchpoint invalidated the native launch control

Run directory:
`.d1/runlogs/native-mars-world-controller-secondary-watch-20260820-377/`.

At the verified Exclusion Zone card, the outer-controller slot resolved to
`0x3073e780`.  The intended host secondary ordinal was therefore
`0x3073e8b0`; it contained `0xffffffff`, and its adjacent key was
`0x811c9dc5`.  Both primary and secondary ordinals in the global current copy
were also `-1`.  The true RSP `Z2` insertion returned `OK`, the collector was
continuing before the deterministic Launch script began, and no PINE or
screenshot request ran during the bounded window.

No write stop occurred in 90 seconds.  The timeout interrupt at `0x000fe158`
is not a writer and provides no field value or caller evidence.  More
importantly, the run failed its native lifecycle control: selected-account
order changed to `03 11 25 15 30 25`, rather than run 375's
`03 11 25 15 25 30`, and kind `0x20` was absent.  Thus the expected native
writer path is not proven to have run while watched.  The outcome is
invalid/inconclusive, not evidence against `outer+0x130`.

Static analysis independently found the exact direct store:

```text
0x00352288  lwz r4,0x70(r1)
0x0035228c  stb r28,0x89(r29)
0x00352294  stw r4,0x130(r29)
0x00352298  stw r4,0x80(r1)
```

It lies in setter `0x00352138`, whose inputs are the outer controller, desired
controller state, slice ordinal, and key pointer.  Its five direct callers set
states 2, 3, 4, 6, or copy the current state.  Because a stopping debugger
attachment changed the launch race, the next diagnostic will pre-arm
`0x00352294` as one low-frequency passive trace PC and compare its pre/post
global ring alongside the already validated run-375 set.  Prediction: a valid
native lifecycle records the store with `r29=outer`, `r4=0x91`, then reaches
producer `0x00354240`.  If the passive run retains the native lifecycle but
does not hit the store, the address/path model is falsified.

### Run 378: passive trace proves the native state-2 bootstrap setter

Run directory:
`.d1/runlogs/native-mars-world-controller-setter-passive-trace-20260820-378/`.

This delegated native control used the exact run-375 server commands and
minimally perturbing trace set, with only the direct secondary setter store
`0x00352294` added.  It is a valid supporting trace: the first six selected-
account requests were the native sequence `03 11 25 15 25 30`, activity kind
`0x20` was present, connection 20 retained the required rewrite/bypass
invariants, and the 27-record prelaunch global ring was an exact prefix of the
37-record postlaunch ring.  Mars rendered without an activity error at both
the +20- and +45-second captures.

The postlaunch trace added these records in order:

```text
001268d4,0036ebf8,00352294,00354240,001268d4,
003336dc,00333764,00352294,001268d4,00333658
```

The first setter record immediately preceded the native world-controller
producer.  Its registers were:

```text
PC=0x00352294 LR=0x00352288
r4=0x00000091 r27=0xd010d480 r28=2 r29=0x3073e780
```

Thus setter `0x00352138`, called through its controller-state-2 path, writes
native Mars ordinal `0x91` directly to outer-controller `+0x130`; the next
record is producer `0x00354240`, which consumes that selection.  A second
setter record later used the same ordinal and outer controller with state 6.
This confirms both the address/ownership model and the causal order without a
stopping debugger.

Immediately before Launch, the outer primary and secondary ordinals were both
`-1`, with default keys `0x811c9dc5`; the global current primary and secondary
ordinals were also `-1`.  Therefore the value is installed during the native
launch bootstrap, not left over from the Director card.

Static analysis of the state-2 caller near `0x00352680` narrows its ordinal
source.  It first considers outer-controller `+0x368`.  If that value is `-1`
or fails its resolver check, it calls `0x00c07a04` for an ordinal and
`0x00c07a68` for the associated key, then invokes the proven setter with state
2.  Both helpers read a launch-intent singleton whose pointer is stored at
`0x01c1774c`; its identity fields are at object `+0x08/+0x0c`.  This singleton,
or the server-driven input that populates it, is now the most proximal
candidate for selecting native `0x91` versus target `0x48`.

Before changing the Oasis replay, the next bounded native diagnostic should
distinguish the two state-2 source branches and passively capture the singleton
fields.  Prediction: because the prelaunch outer selections were unset, the
native path uses the `0x00c07a04` fallback and that singleton resolves to
ordinal `0x91`.  A direct `outer+0x368` branch, a different singleton value, or
a valid lifecycle without either source falsifies that narrower model.

### 2026-08-20 correction: the ordinary state-2 source is global activity state

The preceding conclusion over-weighted the override branches.  Complete
disassembly of the state-2 caller shows that it first obtains the selected
account's persistent `GlobalActivityStateDecoded1624` through `0x001da240`
(activity-client core `+0x50b0`) and reads native fields `+0x54/+0x58` at
`0x00352678/0x0035267c`.  These become the baseline ordinal/key inputs to the
proven setter.  Outer-controller `+0x368` and the
`0x00c07a04/0x00c07a68` launch-intent singleton are possible overrides, not
the only or most proximal source.

The persistent object is installed from selected-account response kind
`0x01`, `global_activity_state`.  Its wire prefix carries the pair at bits
`0x263` (biased 10-bit ordinal) and `0x26d` (32-bit key).  An annotated Ghidra
name containing `SimulationQueueEvent15` refers to an internal simulation
event boundary; it does **not** change the selected-account response kind from
`0x01` to request kind `0x0f`.  The end-to-end native chain is now:

```text
selected-account kind 0x01 global state
  -> decoded native +0x54/+0x58
  -> state-2 caller
  -> setter 0x00352138 / store 0x00352294 (ordinal 0x91)
  -> producer 0x00354240
```

Historical target runs make the new server comparator concrete.  The existing
Oasis builder writes decoded pair `46/0x198b9b1f`, while the target
`patrol_plains_com01` state-machine path later submitted ordinal/key
`0x48/0x811c9dc5`.  A new override,
`patrol-plains-oasis-primary-bootstrap-slice-local-status`, preserves the exact
run-376 early-state/local-status topology and changes only these two global
prefix fields to the observed target pair.  A focused test restores those two
fields and verifies byte-for-byte equality with the previous early-state mode.

Preregistered prediction for the delegated live comparator: require the
run-375/378 lifecycle validity controls and target scenario identity.  The
state-2 setter should execute with `r4=0x48`, followed by producer
`0x00354240` before slot 1.  Setter value 46 means the intended wire fields did
not reach this caller.  Setter `0x48` without `0x00354240` means target ordinal
resolution/readiness, not response timing, blocks the producer.  Producer
execution followed by failure moves the blocker to a later slice-state or
content transition.  A changed first-six request order or missing activity
lifecycle sentinel makes the run inconclusive rather than negative.

### Run 379: projected pair reaches the setter, but request-order race recurs

Run directory:
`.d1/runlogs/oasis-global-bootstrap-slice-v58-v41-20260820-379/`.

The delegated run used the exact custom RPCS3 binary, marker-free signed-
manifest ELF, deterministic split Mars route, run-378 passive trace set, fresh
v58/v41 servers, and the new
`patrol-plains-oasis-primary-bootstrap-slice-local-status` override.  The
server-side setup was exact.  An independent decode of all five emitted
target-bearing selected-account response kind-`0x01` rows found wire value
`0x49` at bits `0x263` (decoded ordinal `0x48`) and key `0x811c9dc5` at bits
`0x26d`; every row carried `patrol_plains_com01`.

The passive global ring was intact: its 27-record prelaunch contents were an
exact prefix of the 31-record postlaunch ring.  Four records were appended:

```text
001268d4,0036ebf8,00352294,001268d4
```

The target world transition identified `patrol_plains_com01`, and setter store
`0x00352294` recorded `r4=0x48`, `r28=2`, `r29=0x3073e780`.  This is direct
non-adjudicating confirmation that the changed server wire pair reached the
predicted state-2 setter.  Producer `0x00354240`, both activity-resource
producers, and all slice callbacks had no new hit.  Screenshots through +45
seconds remained in Mars-like transit with no activity error; they are not an
Oasis render claim.

The first six selected-account requests were
`03 11 25 30 15 25`, not `03 11 25 15 25 30`; `0x30` and `0x15` were only one
millisecond apart.  Therefore run 379 is invalid/inconclusive for the strict
producer comparison.  It does not yet establish that ordinal `0x48` failed the
world-controller resolver.

Historical re-evaluation corrected one circular validity rule in the run-379
assignment.  Runs 369 and 370 used the same early-state target family, retained
the exact `03 11 25 15 25 30` request order, and had no kind `0x20`; that
missing kind was the measured target failure, not a setup failure.  For the
next exact repeat, validity requires the known request order, server/emitted-
field proof, passive-ring integrity, and target identity.  Kind `0x20`,
producer/callback hits, and rendering are outcomes.  Because run 379 otherwise
proved the intended field path and the ordering mismatch is a known race, the
next experiment repeats it unchanged in a fresh process rather than adding a
new trace PC or server mutation.

### Run 380: valid negative after the target state-2 setter

Run directory:
`.d1/runlogs/oasis-global-bootstrap-slice-repeat-v58-v41-20260820-380/`.

The exact fresh repeat passed the corrected preregistered validity gate. Its
first six selected-account requests were exactly `03 11 25 15 25 30`. All
five emitted target-bearing response-kind-`0x01` global rows independently
decoded to ordinal/key `0x48/0x811c9dc5` and scenario
`patrol_plains_com01`. Runtime trace `0x0036ebf8` identified the same target.
The complete 27-record prelaunch global ring was an exact prefix of the
31-record postlaunch ring, so the four appended records have valid global
ordering:

```text
001268d4,0036ebf8,00352294,001268d4
```

Store `0x00352294` executed with `r4=0x48` and `r28=2`, proving the projected
server pair reached the state-2 setter. Producer `0x00354240` did not execute.
No slot-1/slot-2 callback or activity-resource producer gained a launch-time
hit, kind `0x20` remained absent, and native screenshots through +45 seconds
showed only Mars/source-carrier transit. Those are outcomes, not validity
conditions. Under the preregistered decision rule this is a **valid negative**:
the immediate blocker is world-controller ordinal resolution/readiness/state
gating after the setter and before the producer. It is no longer credible to
attribute this particular stop to the target pair failing to serialize,
decode, or reach the setter.

An initial setup accidentally overlapped long input-script terminal sessions
while validating the prelaunch frame. It was stopped before activity TCP or
Launch and preserved separately under
`.d1/runlogs/oasis-global-bootstrap-slice-repeat-v58-v41-20260820-380-aborted-prelaunch-script-overlap/`.
The evidence run used a fresh DB, fresh servers, and fresh RPCS3 process and
explicitly polled every script session to exit. This exposed a prompt-level
automation rule: an exec result containing a session ID means the script is
still running, not complete.

The full exact commands, hashes, timestamps, trace records, field decode,
captures, validity audit, and cleanup record are in the run-local
`result-summary.txt`.

### Post-run-380 historical re-evaluation and resolver-state preregistration

Before selecting another mutation, the older runs and current static notes
were read again against the run-380 result. They prevent one tempting but
unsupported conclusion: target ordinal `0x48` is proven as the later
activity-resource initial slice, but is not thereby proven to be the correct
early world-controller bootstrap value. Native Mars installed owner
`act_mars_m01_valley` with worklist `0x91,0x91,0x48`; captured Deltas has
global prefix ordinal `56` while its installed initial-slice worklist is
`0x18`. Those are direct counterexamples to treating every observed ordinal
as one interchangeable index domain.

Static disassembly now gives the exact `0x0014db90` resolver outcomes. After
validating the ordinal and its eight-byte resource-table entry, it returns
`6` for membership in backing `+0x1154`, `7` for `+0x1194`, `4` when current
`+0x110c` matches, `2` when loading `+0x1110` matches, `3` for membership in
the registered/ready bitset at `+0x1114`, and `1` otherwise; invalid/missing
entries return `5`. The early world-controller path submits only for status
`3`. The later activity-resource machine starts a load for status `1`, waits
for `2`, and submits for `3`. Therefore run 380's missing producer is
consistent with several materially different causes that should be measured
before another wire change.

The next bounded diagnostic repeats run 380 without changing a server field or
adding a hot trace PC. In the same prebuilt command batch as deterministic
Launch, a direct PINE helper will take rapid read-only snapshots of the global
activity-slice backing object immediately after the Launch script and at one
fixed later offset. It will record the resource-table entries and resolver
state words for target ordinal `0x48`, original projected ordinal `0x2e`, and
native Mars control ordinal `0x91`: entry at `backing+8+ordinal*8`, current
`+0x110c`, loading `+0x1110`, and the containing words in `+0x1114`,
`+0x1154`, and `+0x1194`.

Preregistered interpretation: missing entry means status `5` and a wrong or
not-yet-installed ordinal/resource domain; an entry with no matching state
means status `1` and the early path has not started the required load; a
loading match means status `2`; a failure/special-set match means `7`/`6`; a
current match means `4`; and a registered-bit match means `3`. A status-`3`
snapshot paired with no producer would falsify the assumption that the
snapshot reflects the producer's decision instant and require trigger-time
capture. Exact request order, accepted/emitted target state, runtime target
identity, passive-ring prefix integrity, and the target setter are the run
validity controls. Kind `0x20`, producer/callback hits, and rendering remain
outcomes. If the extra reads disturb request order or those controls, the run
is automation-inconclusive and no packet mutation follows from it.

### Run 381: invalid resolver snapshot because the capture preceded the target transition

The delegated run used the unchanged run-380 binaries, authority mode, exact
first-six control, serialized deterministic route, and validated passive trace
set. Its evidence is under
`.d1/runlogs/oasis-resolver-state-snapshot-v58-v41-20260820-381/`, with the
complete audit in `result-summary.txt`.

The selected-account first six were exactly `03 11 25 15 25 30`, the
prelaunch 27-record trace ring was an exact prefix of the postlaunch ring, and
the three target-bearing kind-1 rows emitted before shutdown all independently
decoded to `patrol_plains_com01`, ordinal `0x48`, and key `0x811c9dc5`.
However, the postlaunch trace dump was unchanged: target scenario site
`0x0036ebf8` and setter `0x00352294` had not executed. Only three of the five
required target rows had been emitted when the emulator was stopped. The run
therefore failed the preregistered validity gate and is invalid/inconclusive,
not a repeat of run 380's valid negative.

The timing cause is concrete. Activity TCP connected roughly five seconds
after deterministic Launch-script completion, and the first selected-account
request arrived later still. The nominal immediate resolver sample actually
started at `+0.842964416s` because its helper process was started after the
Launch script; the second began at `+1.009106708s`. Both were pre-activity.
At the prelaunch, `+0.843s`, and `+1.009s` samples, backing was
`0x60155c80`, current was `0x18`, and loading was `-1`. Ordinal `0x48` had
entry `0x80b52003/0x000002ec` and resolver status `1`; ordinal `0x2e` had a
missing `0xffffffff` entry and status `5`; ordinal `0x91` had a zero/zero but
non-missing entry and status `1`. These are useful contextual baseline values
only and make no claim about the post-setter state.

### Post-run-381 event-triggered resolver preregistration

The next run again changes no server field. It prestarts a single in-process
watcher/sampler before Launch, then counts run-local activity-server lines
that contain both `substituted patrol activity state carrier` and
`response_kind=0x01`. It must not count the similarly logged response-kind
`0x05` rows. The fifth matching kind-1 row is the transition epoch: resolver
snapshots will be taken immediately and at fixed absolute offsets from that
event, while RPCS3 remains alive for a full run-380-length post-Launch window.
Only after that window will the passive trace be dumped and validity audited.

Prediction and interpretation remain the exact resolver model preregistered
after run 380. If ordinal `0x48` is status `1` through and after the proven
target setter while `0x00354240` stays absent, the client has a real resource
entry but the server-driven state never starts or registers its load. Status
`2` would prove a load begins but does not complete; status `3` would prove it
becomes registered and shift the blocker to decision timing or a different
gate; status `6/7` would expose special/failure state. A changed entry would
show that target activity installation replaced the carrier table. The run is
valid only with the exact first six, all five exact emitted target rows,
runtime target identity, target setter, and trace-prefix integrity. Otherwise
the samples are retained as context but no causal conclusion is drawn.

### Run 382: target resource loads and registers after the missed producer decision

The valid event-triggered repeat is preserved under
`.d1/runlogs/oasis-resolver-fifth-row-v58-v41-20260820-382/`; its complete
machine-readable and narrative audit is `result-summary.txt`. A watcher was
ready before deterministic Launch and detected the fifth exact target-bearing
kind-`0x01` row with 8.268 ms latency. This fixes run 381's pre-target timing
error without adding a hot trace PC or changing a server field.

All preregistered validity gates passed. The first six selected-account
requests were exactly `03 11 25 15 25 30`; all five target globals decoded to
`patrol_plains_com01`, ordinal/key `0x48/0x811c9dc5`; runtime site
`0x0036ebf8` observed the target; setter `0x00352294` received `r4=0x48` and
`r28=2`; and the 27-record prelaunch ring was an exact prefix of the final
35-record ring.

The fifth target row replaced ordinal `0x48`'s prelaunch table entry
`0x80b52003/0x000002ec` with `0x80d00042/0x000004bc`. Resolver status was `2`
at actual offsets `+0.023`, `+0.085`, `+0.100`, `+0.264`, `+0.522`, `+1.010`,
`+2.007`, and `+5.003s`; it was status `3` at `+10.010` and `+20.009s`. The
final full enumeration had `0x48` as the only registered ordinal,
current/loading both `-1`, and empty special/failure sets.

The final appended trace was:

```text
001268d4,0036ebf8,00352294,001268d4,001268d4,00532b90,001268d4,00333658
```

Producer `0x00354240` remained absent. This is a resolver-state positive and a
world-controller re-evaluation negative: the projected target resource really
loads and registers, but the first decision occurs during status `2` and no
observed client path retries it after status `3`.

### Post-run-382 delayed global-state re-notification preregistration

The smallest server-only causal test preserves every run-382 target field,
response topology, and deterministic route. After the fifth target global, it
counts later short selected-account kind-`0x0f` polls and answers the sixth
with one normal kind-`0x01` response containing the same exact target global
state. Run 382 reached status `3` by roughly ten seconds; six approximately
two-second polls are the first conservative protocol boundary after that
ready transition. This is neither an unsolicited packet nor a client/ELF
force patch.

Preregistered prediction: if an authoritative global-state notification
re-runs the missing ready decision, the passive ring will contain a second
target setter followed by producer `0x00354240`; native slot-2 callback
`0x00532e88`, kind `0x20`, or target rendering would be stronger downstream
successes. If the response is emitted after resolver status `3` but the
producer remains absent, identical global state is de-duplicated or global
state is not the missing trigger. The next static/dynamic target would then be
the writer/event path that invokes the resolver caller around `0x00354144`,
not another arbitrary wire-field permutation.

Run validity requires the exact first six, all five original exact target
globals, target runtime identity and setter, trace-prefix integrity, resolver
status `3` before re-notification, one explicit sixth-poll republish log, and
an independently decoded republished kind-`0x01` row. The second setter,
producer, callbacks, kind `0x20`, and rendering are outcomes rather than
setup gates.

### Run 383: ready-state global re-notification is suppressed before the setter

The one delegated run is preserved under
`.d1/runlogs/oasis-ready-global-republish-v59-v41-20260820-383/`, with the
complete audit in `result-summary.txt`. It used v59 mode
`patrol-plains-oasis-primary-bootstrap-slice-ready-republish`, the exact
run-382 deterministic route and passive trace set, and no client patch beyond
the established clean signed-manifest boot ELF.

Every validity gate passed. The first six requests were exactly
`03 11 25 15 25 30`. The five original target globals and one constructed
sixth row all independently decoded to body length 351,
`patrol_plains_com01`, wire ordinal `0x49` / decoded `0x48`, and key
`0x811c9dc5`. The one republish occurred with `target_global_rows=5` and
`post_target_poll=6`, `12.445975524s` after the fifth original. Resolver
status `3` completed `2.410825646s` before it and remained `3` at republish
`+0.025`, `+2.004`, `+5.046`, `+10.005`, and `+20.007s`.

The 27-record prelaunch trace was an exact prefix of the final 39-record ring.
Only the original `0x0036ebf8` target handler and original `0x00352294` setter
appeared; the setter retained `r4=0x48`, `r28=2`. There was no second setter
and producer `0x00354240` remained at zero. The later activity-resource path
did complete its slot-2 producer/callback/transition sequence, but the client
remained in a changing warp/loading render with no world, HUD, or error by
republish `+20s`.

The watcher exited `5` only because it incorrectly expected the constructed
sixth row to emit a sixth rewrite-specific substitution log. Raw logs have
five rewrite lines followed by the distinct republish line, and
`activity-bap.jsonl` proves the sixth exact frame. This was reconciled without
a retry and does not invalidate the protocol result.

Classification: valid negative. An unchanged authoritative global response
after readiness does not re-enter the target setter/producer chain. It is
de-duplicated or is not the notification that schedules the world-controller
decision. Do not spend another run on a longer delay or another identical
global repeat. Before the next live mutation, recover the caller/member-event
path for the function around `0x00354144` and define a server-representable
trigger that differs causally from global-state replacement.

### Post-run-383 native producer-invocation preregistration

Read-only static review confirms the function body beginning at `0x00354144`
reads selected ordinal `controller+0xa8`, calls resolver `0x0014db90`, and
returns immediately for status `2`. Status `3` proceeds through the
controller-state jump table, scheduler-slot-2 availability, and global gate
before submission at `0x00354240`. The current Ghidra database still lacks a
usable caller/xref or complete function extent for this PS3 prologue, so a
server-representable member trigger cannot yet be named honestly.

The next bounded run changes no server payload. It repeats the already-valid
native Mars run-378 control with a few additional passive register-only PCs:
function entry `0x00354144`, resolver-result branch `0x00354198`, status-3
path `0x003541c8`, controller-state admitted path `0x003541f8`, scheduler gate
`0x00354204`, global gate `0x00354210`, and producer `0x00354240`. No memory
trace, stopping probe, or client write is allowed.

Prediction: a valid native Mars load should show a low-frequency invocation
after its state-2 setter, resolver status `3` in `r28`, and the admitted path
through `0x00354240`. If entry/status PCs are unexpectedly hot or overflow
the passive ring, this run remains a frequency measurement and the target
comparator must use a narrower filtered/dynamic capture. If the trace is
stable, the subsequent unchanged Plains/Oasis comparator will reveal whether
the producer function is invoked only once at status `2`, never invoked, or
invoked after status `3` but stopped by a later gate. This positive control is
required before adding the new polling/function PCs to a target run.

### Run 384: invalid native control before the producer lifecycle

The single delegated run is preserved at
`.d1/runlogs/native-mars-producer-invocation-passive-v57-v41-20260820-384/`,
with its audit in `result-summary.txt`. It is invalid for the producer-cadence
question. The selected-account first six were `03 11 25 15 25 15`, only ten
requests arrived, kind `0x20` was absent, and both `+20/+45s` frames displayed
`lime`. Runtime identity `0x0036ebf8`, setter `0x00352294`, producer
`0x00354240`, and every newly armed path PC all remained at zero. There is no
entry LR to interpret.

The passive ring itself was intact: the 27-record prelaunch ring was an exact
prefix of the 38-record final ring and did not wrap. Thus this is not evidence
that the function is absent or hot; the native activity lifecycle failed
before it. Consistent with the prior run-379/run-380 race correction, do not
change a server field or infer from the zeros.

### Post-run-384 single-PC native control preregistration

The next fresh control returns to the exact valid run-378 server commands,
route, and nine-PC passive trace and adds only function entry `0x00354144`.
The staged control must pass the exact native first-six, runtime Mars identity,
state-2 setter `r4=0x91/r28=2`, producer `0x00354240` with ordinal `0x91`,
kind `0x20`, ring prefix, and non-error render before the new entry record or
LR can be interpreted.

Prediction: if the entry is the native decision body identified statically,
one low-frequency record should occur immediately between the first setter and
producer, with LR exposing the indirect dispatcher/caller. A zero entry in an
otherwise valid native producer lifecycle would falsify the trace address/
function-boundary assumption. Another invalid request-order lifecycle is
discarded without an instrumentation or protocol conclusion.

### Run 385: valid native control proves repeated same-caller polling

The staged run is preserved at
`.d1/runlogs/native-mars-producer-entry-passive-v57-v41-20260820-385/`; its
full audit is `result-summary.txt` and `audit.txt`. Every validity gate passed:
exact first six `03 11 25 15 25 30`, native Mars identity, first setter
`r4=0x91/r28=2`, producer ordinal `0x91`, kind `0x20`, exact 27-to-67 record
ring prefix, and non-error Mars transit at `+20/+45s`.

The single-entry prediction was falsified constructively. Entry `0x00354144`
had 23 launch-time hits and zero prelaunch hits. Twenty-two consecutive hits
occurred between the first setter and first producer; one more occurred
between the later state-6 setter and second producer. Every entry had
`LR=0x00355754` and `r3=0x3073e780`. Static disassembly confirms a direct
`bl 0x00354144` at `0x00355750`; its immediate caller gates are byte
`object+0x89 < 7` and latch `object+0x80 == 0`.

This changes the causal model. Native status `2` does not cause a permanently
missed one-shot decision: the body returns without setting `+0x80`, and the
caller retries repeatedly until status `3` permits `0x00354240`. Plains/Oasis
must instead suppress this polling entirely, terminate it before the later
ready transition, or fail an in-function gate after reaching status `3`.

### Post-run-385 matched target-entry preregistration

The next fresh target comparator makes no server-field change and returns to
the valid run-382 bootstrap-slice/local-status mode. Its passive trace is the
valid run-385 set, so the only new target diagnostic remains entry
`0x00354144`. The event-triggered resolver watcher retains the fifth target
row epoch and status-`2` to status-`3` samples; no delayed global republish is
sent.

Prediction: valid target entry hits after setter `r4=0x48` but ending before
the later activity-resource slot-2 producer/callback sequence would show that
the native poll starts and then its caller gates/latch terminate before
readiness. Zero entry hits with a valid setter and eventual status `3` would
place the divergence before the caller. Entry hits continuing into the later
ready/slot-2 sequence without `0x00354240` would shift the blocker inside the
decision function after resolver readiness and justify a separately staged
status/gate-PC control. Producer execution would move the blocker downstream.
Exact request order, five target rows, runtime target identity, setter,
resolver readiness, and ring prefix remain validity gates; entry cardinality,
LR/order, producer, kind `0x20`, and rendering are outcomes.

### Run 386: invalid matched comparator due the known early request race

The single run is preserved at
`.d1/runlogs/oasis-producer-entry-passive-v58-v41-20260820-386/`, with
`result-summary.txt` and `audit.txt`. It is invalid for entry/caller
interpretation. The first six were `03 11 25 15 25 15`, with `0x30` seventh,
and only four of the five required original target globals arrived. The four
rows were independently exact, and the target runtime identity, setter
`r4=0x48/r28=2`, acceptance mode, and 27-to-39 record ring prefix all passed,
but there was no fifth-row epoch or resolver-ready series.

Entry `0x00354144` and producer `0x00354240` both remained zero, but those
zeros are uninterpretable because the preregistered lifecycle gates failed.
The watcher correctly returned `4` after its bounded wait; no quick samples or
screenshots were mislabeled as post-fifth-row evidence.

The next run repeats Run 386 unchanged in a new directory and fresh emulator
process. This follows the established Run-379/Run-380 correction: no server
field, trace PC, watcher behavior, or deterministic route changes until one
matched comparator passes the exact request and five-row validity gates.

### Run 387: valid matched target comparator diverges before the caller

The exact fresh repeat is preserved at
`.d1/runlogs/oasis-producer-entry-passive-v58-v41-20260820-387/`; its complete
run-local evidence is `result-summary.txt` and `audit.txt`. No server field,
trace PC, watcher behavior, timing, input script, or binary changed from Run
386.

Every preregistered validity gate passed. The first six requests were
`03 11 25 15 25 30`; all five target response-kind-`0x01` rows independently
decoded to `patrol_plains_com01`, ordinal/key `0x48/0x811c9dc5`; the runtime
identity and setter `r4=0x48/r28=2` appeared; and the 27-record prelaunch trace
was an exact prefix of the 35-record final ring. Resolver samples relative to
the fifth row were `[2,2,2,3,3]`, and the final full enumeration contained
only ordinal `0x48` in the ready set with no current, loading, special, or
failed ordinal.

Entry `0x00354144` had zero hits after the setter and through the observed
status-2-to-status-3 transition. Producer `0x00354240` and selected-account
kind `0x20` were also absent. This is the preregistered valid zero-entry
outcome. Compared with valid native Run 385's 23 entry calls, all returning to
`0x00355754`, the target never enters the caller-side polling decision path.
The blocker is therefore before the direct call at `0x00355750`, not inside
`0x00354144`, the resolver serialization, or the target resource load.

Both fifth-row-relative screenshots remained in the loading tunnel. The next
experiment must be derived from the caller's update-byte/latch scheduling and
the server-applied world-controller goal/member event that activates it. A
further unchanged global republish, longer readiness delay, or internal
resolver-PC trace would not distinguish the remaining cause.

### Post-run-387 immediate-writer preregistration

Re-reading the earlier producer-selection work changes the next boundary from
a broad goal-schema guess to one concrete local flag transition. The
`0x00355258` caller processes bits from replicated controller byte `+0x02`;
bit `0x40` admits the final group and direct call to `0x00354144`. Static
disassembly shows one candidate immediate writer at `0x00354a00`: the
preceding controller phase ORs `0x40` into outer-controller byte `+0x8a`,
which is the local-host counterpart of replicated byte `+0x02`. An alternate
writer exists at `0x00354dc4`, so the two sites must be staged rather than
added together with the whole decision path.

The next run is a fresh native Run-385 control with no server or route change
and only passive trace PC `0x00354a00` added. Prediction: if this is the native
bit-6 promotion used for initial-slice polling, it will occur after the
state-2 setter and before the first `0x00354144` entry. A valid native
lifecycle with ordinary `0x00354144`/producer hits but zero `0x00354a00` does
not implicate the server; it selects the alternate writer for a separately
staged control. Any failure of the established request order, native identity,
setter, producer, kind-`0x20`, render, or trace-prefix gates invalidates the
new-PC count.

### Run 388: invalid native writer control due the known early race

The single delegated run is preserved at
`.d1/runlogs/native-mars-bit6-writer-354a00-passive-v57-v41-20260820-388/`;
its complete evidence is `result-summary.txt` and `audit.txt`. It repeated
Run 385's native server commands, deterministic route, capture batch, and
passive trace, with only `0x00354a00` added. No authority override, server
field, client binary, input script, or timing changed.

The positive-control lifecycle failed before the new PC could be interpreted.
The first six selected-account requests were `03 11 25 15 25 15`, with
`0x30` seventh; kind `0x20` was absent; native runtime identity, setter
`0x00352294`, entry `0x00354144`, and producer `0x00354240` all remained
absent. Both `+20s` and `+45s` frames showed `lime`. The 27-record prelaunch
ring remained an exact prefix of the 38-record postlaunch ring, but prefix
integrity cannot substitute for the failed lifecycle gates.

Candidate writer `0x00354a00` had zero records. That zero is setup-invalid and
makes no claim about the writer, its order, alternate site `0x00354dc4`, or
server semantics. The agent correctly made no in-run retry, stopped its sole
tracked RPCS3 process and both exact server processes, and left the ports
clean.

### Post-run-388 exact-repeat preregistration

The next experiment is one fresh, unchanged repeat of Run 388 in a new run
directory and emulator process. It must copy Run 388's exact legacy/v2
commands and trace set; the sole added PC remains `0x00354a00`. No timing,
watcher, deterministic script, capture offset, server option, or second PC may
change.

Prediction remains unchanged: in a valid native Mars lifecycle, if
`0x00354a00` is the bit-`0x40` promotion used to admit the final polling group,
it will execute after the first state-2 setter and before the first
`0x00354144` entry. A fully valid native lifecycle with ordinary entries and
ordinal-`0x91` producers but zero `0x00354a00` selects `0x00354dc4` for a
later separately staged native control. Another failure of any positive-
control gate is discarded without changing the hypothesis or probe set.

### Run 389: the unchanged writer repeat is setup-invalid again

The exact fresh repeat is preserved at
`.d1/runlogs/native-mars-bit6-writer-354a00-passive-v57-v41-20260820-389/`;
its complete evidence is `result-summary.txt` and `audit.txt`. It retained the
same server commands, process identity, deterministic route, trace set,
capture batch, and sole candidate PC as Run 388.

The lifecycle raced differently but failed the same control boundary. The
complete selected-account sequence was
`03 11 25 15 30 25 15 0f 25 0e`; kind `0x20` was absent; runtime Mars
identity, setter, entry, producer, and `0x00354a00` were all absent. The
27-record prelaunch ring remained an exact prefix of the 38-record postlaunch
ring, with the same 11 baseline records appended as Run 388. The correct
Exclusion Zone card was visible before Launch, while both `+20s` and `+45s`
frames showed `lime`.

This is a second setup-invalid zero for `0x00354a00`, not a negative writer
result. The agent made no retry or probe change and cleaned up its sole RPCS3
and exact server processes.

### Post-run-389 reduced-instrumentation writer preregistration

The older trace-set history supplies a concrete competing cause for the two
invalid repeats. Native Runs 375, 378, and 385 passed with 8, 9, and 10 passive
PCs. Run 384 failed with 17 PCs; Runs 388 and 389 both failed with 11. This
does not prove a hard count threshold because the client request ordering is
also timing-sensitive, but a third identical 11-PC run would not efficiently
separate those causes.

The next fresh native experiment retains the writer question but reduces the
trace to nine PCs:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00354a00,0036ebf8
```

Relative to Run 385, this adds only candidate writer `0x00354a00` and removes
target activity-resource PCs `0x00532b90` and `0x00532e88`. Both removed PCs
had zero appended launch records in valid native Run 385, so they do not
weaken the direct native ordering test. The retained set still proves the
runtime Mars transition, state-2 setter, caller entry, ordinal-`0x91`
producer, common submit/callback transition, and global ordering.

Prediction: a valid native lifecycle restores exact first six
`03 11 25 15 25 30`, kind `0x20`, direct lifecycle records, and non-error Mars
render. If `0x00354a00` is the native bit-`0x40` promotion, it then appears
after the first setter and before the first `0x00354144` entry. If every
retained positive-control gate passes but it remains zero, select alternate
writer `0x00354dc4` for a separately staged reduced trace. Another invalid
lifecycle makes no writer claim; it instead requires an exact contemporary
Run-385 trace replay before attributing the failure to this PC.

### Run 390: reduced instrumentation does not restore the native lifecycle

The delegated run is preserved at
`.d1/runlogs/native-mars-bit6-writer-354a00-reduced-passive-v57-v41-20260820-390/`;
its complete evidence is `result-summary.txt` and `audit.txt`. It used exactly
the nine preregistered PCs and omitted both target-only sites and alternate
writer `0x00354dc4`.

The first six requests were `03 11 25 15 25 15`, with `0x30` seventh, and
kind `0x20` was absent. Runtime identity, setter, caller entry, producer, and
candidate writer were all zero. The reduced trace's 22-record prelaunch ring
was an exact prefix of its 31-record postlaunch ring, but both `+20s` and
`+45s` frames showed `lime`. The agent ran each deterministic script once,
made no retry, and cleaned up the sole RPCS3 and exact server processes.

This remains setup-invalid for the writer question. It also weakens the
simple trace-count explanation: reducing below valid Run 385's ten PCs did
not recover the lifecycle in this attempt. It does not show that
`0x00354a00` itself perturbs the run, because the client request ordering is
independently timing-sensitive.

### Post-run-390 contemporary positive-control preregistration

Before another writer-bearing run, replay valid native Run 385 exactly in a
fresh process and directory. Use its exact ten PCs and omit both writer sites:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00532b90,00532e88,0036ebf8
```

No server, route, script, timing, capture, or authority setting changes. The
prediction is the historical positive control: exact first six
`03 11 25 15 25 30`, kind `0x20`, runtime Mars identity, setter
`r4=0x91/r28=2`, repeated `0x00354144` calls from LR `0x00355754`, ordinal-
`0x91` producers, exact ring prefix, and non-error Mars transit/loading.

If this contemporary control passes, the native lifecycle is still available
and the writer-bearing trace variants become the leading perturbation class;
the next writer design must avoid tracing `0x00354a00` directly or substitute
it into an otherwise exact validated footprint. If it fails, make no writer
claim: the current blocker is reproducibility of the native replay lifecycle,
and another server or client semantic experiment is not justified until that
control is restored.

### Run 391: contemporary exact Run-385 control is valid

The exact fresh replay is preserved at
`.d1/runlogs/native-mars-producer-entry-contemporary-v57-v41-20260820-391/`;
its complete evidence is `result-summary.txt` and `audit.txt`. It used Run
385's original ten-PC trace and omitted both immediate writer sites.

Every gate passed. The first six requests were exactly
`03 11 25 15 25 30`; kind `0x20` occurred once; runtime Mars identity and two
setters appeared; the first setter carried `r4=0x91/r28=2`; and both producers
carried ordinal `0x91`. Entry `0x00354144` ran 22 times, all from LR
`0x00355754`: 21 between the first setter and producer, plus one between the
second setter and producer. The 27-record prelaunch ring was an exact prefix
of the 66-record final ring, and both timed frames showed non-error Mars
transit/loading.

The one-call difference from Run 385's 23 entries is ordinary poll cadence,
not a gate failure. This contemporary positive proves the native replay is
still reproducible and makes the writer-bearing trace variants the leading
perturbation class. Runs 388--390 remain setup-invalid and do not falsify
either writer.

### Post-run-391 static phase correction and preregistration

Fresh disassembly corrects the phase assignment. Immediate writer
`0x00354a00` is inside function `0x00354578`, which the dispatcher calls at
`0x00355498`. Alternate writer `0x00354dc4` is inside earlier function
`0x00354acc`, called at `0x0035541c`. Function `0x00354acc` ordinarily
promotes bit `0x20`; function `0x00354578` can then promote bit `0x40`; the
final dispatcher group calls polling body `0x00354144` at `0x00355750`.
Function `0x003542cc` is a later distinct phase and contains neither writer.

The next native run does not trace an immediate writer. It keeps Run 391's
validated ten-PC footprint, replacing only launch-cold target PC
`0x00532e88` with phase entry `0x00354578`:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00354578,00532b90,0036ebf8
```

Prediction: a valid native lifecycle records `0x00354578` after the first
state-2 setter and before the first `0x00354144` poll. That would establish
that the canonical candidate-writer phase is active without instrumenting the
writer instruction itself, enabling an identically traced Oasis comparator.
A fully valid lifecycle with zero phase entries would instead select earlier
phase `0x00354acc` for a separate staged control. Any lifecycle failure remains
setup-invalid and permits no phase or server inference.

### Run 392: first phase-entry control is setup-invalid

The single delegated run is preserved at
`.d1/runlogs/native-mars-phase-354578-passive-v57-v41-20260820-392/`; its
complete evidence is `result-summary.txt` and `audit.txt`. It used exactly the
preregistered ten-PC substitution and did not arm either immediate writer or
another phase.

The selected-account first six were `03 11 25 15 25 15`, with `0x30` seventh,
and kind `0x20` was absent. The trace did record Mars runtime identity and one
state-2 setter, but that setter carried `r4=0x38/r28=2` rather than canonical
native ordinal `0x91`. Caller entry `0x00354144`, producer `0x00354240`, and
phase entry `0x00354578` were all absent. The 24-record prelaunch ring was an
exact prefix of the 27-record final ring; its only appended records were
`0x001268d4,0x0036ebf8,0x00352294`. Timed frames progressed without a normal
activity error, although the later render was degraded.

This is not a valid phase zero. The run entered a different partial native
lifecycle before the phase/caller chain, consistent with the known request-
ordering race. Rendering and trace-prefix integrity do not substitute for the
failed request, kind-`0x20`, setter-ordinal, caller, and producer gates.

### Post-run-392 unchanged phase-control repeat preregistration

Run one fresh unchanged repeat with the same server commands, deterministic
route, capture batch, and exact trace:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00354578,00532b90,0036ebf8
```

The prediction remains: only a fully valid native lifecycle may interpret the
phase count. In that lifecycle `0x00354578` is expected after the first
`r4=0x91/r28=2` setter and before the first `0x00354144` poll. A valid zero
selects earlier phase `0x00354acc`; another invalid lifecycle makes no phase
claim and ends exact phase-entry repeats.

### Run 393: valid native lifecycle excludes phase `0x00354578`

The unchanged fresh repeat is preserved at
`.d1/runlogs/native-mars-phase-354578-passive-v57-v41-20260820-393/`; its
complete evidence is `result-summary.txt`, `audit.txt`, and `analysis.txt`.

Every positive-control gate passed. The first six were exactly
`03 11 25 15 25 30`; kind `0x20` occurred; native Mars identity appeared;
the first setter carried `r4=0x91/r28=2`; 21 `0x00354144` entries all returned
to `0x00355754`; and the producer carried `r7=0x91`. The 24-record prelaunch
ring was an exact prefix of the 55-record final ring, and both timed frames
showed non-error Mars transit/loading. The decisive order was runtime identity
position 2, setter position 3, caller entries positions 4--24, and producer
position 25.

Phase entry `0x00354578` had zero records. This is the preregistered valid
phase-negative, not another setup race. Native Mars reaches the final
bit-`0x40` polling group without using the phase containing candidate writer
`0x00354a00`. Exact `0x00354578` repeats end.

### Post-run-393 earlier-phase preregistration

The next fresh native control keeps the validated ten-PC footprint and swaps
only phase `0x00354578` for earlier phase `0x00354acc`:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00354acc,00532b90,0036ebf8
```

Static disassembly places alternate bit-`0x40` writer `0x00354dc4` inside
`0x00354acc`, and the dispatcher calls that phase at `0x0035541c`. Prediction:
in a fully valid native lifecycle, phase `0x00354acc` appears after the first
state-2 setter and before the first `0x00354144` poll. A phase-positive result
selects this earlier stage for an identically traced Oasis comparator but does
not yet prove the internal immediate-writer branch. A valid zero would require
reopening the static writer/caller map; an invalid lifecycle makes no phase
claim and permits one unchanged fresh repeat only.

### Run 394: first earlier-phase control is setup-invalid

The single run is preserved at
`.d1/runlogs/native-mars-phase-354acc-passive-v57-v41-20260820-394/`; its
complete evidence is `result-summary.txt`, `audit.txt`, and `analysis.txt`.
The intended trace substitution and all setup/automation invariants were
correct.

The first six requests were `03 11 25 15 25 15`, with `0x30` seventh, and
kind `0x20` was absent. Runtime identity, setter, caller, producer, and phase
`0x00354acc` all remained zero. The 24-record prelaunch ring was an exact
prefix of the 34-record final ring, but both timed frames showed `lime`.
This is the known early lifecycle race and makes no phase or writer claim.

### Post-run-394 unchanged earlier-phase repeat preregistration

Run one fresh unchanged repeat with the exact same server commands, route,
batch, and ten-PC trace. Only a fully valid native lifecycle may interpret
`0x00354acc`. The predicted phase order remains after the first
`r4=0x91/r28=2` setter and before the first `0x00354144` poll. Another invalid
lifecycle ends exact `0x00354acc` repeats; it must not trigger an in-run retry,
timing tweak, or immediate-writer probe.

### Run 395: unchanged earlier-phase repeat is setup-invalid

The exact repeat is preserved at
`.d1/runlogs/native-mars-phase-354acc-passive-v57-v41-20260820-395/`; its
complete evidence is `result-summary.txt` and `audit.txt`. It again produced
first six `03 11 25 15 25 15`, no kind `0x20`, no runtime identity, setter,
caller, producer, or phase entry, and `lime` at both timed captures. The trace
prefix was intact, but the lifecycle was not. This exhausts exact
`0x00354acc` entry repeats without a phase or writer conclusion.

### Post-run-395 flag-snapshot preregistration

The next native control changes observation method rather than choosing a new
phase instruction. It returns to Run 391's exact validated ten PCs:

```text
001268d4,00333658,003336dc,00333764,00352294,
00354144,00354240,00532b90,00532e88,0036ebf8
```

It adds one persistent trace-memory rule on the already-proven polling entry:

```text
RPCS3_D1_TRACE_MEM=00354144:r3:80:10
```

At `0x00354144`, `r3` is the outer controller. The 16-byte capture therefore
covers completion latch `+0x80`, phase byte `+0x89`, and local update flags
`+0x8a`. Take one non-reactive prelaunch PINE snapshot of those bytes after
resolving the outer pointer from `0x01abc8ac`; no PINE polling runs across
Launch. The passive entry record supplies exact-time post-promotion state.

Prediction: in a fully valid native lifecycle, entry captures have latch
`+0x80 == 0`, phase `+0x89 < 7`, and flags `+0x8a` containing bit `0x40`.
Prelaunch flags should not yet contain that final bit. Combined with valid Run
393's zero `0x00354578` phase entries and the two statically identified local
bit-`0x40` writers, that would select the earlier `0x00354acc`/
`0x00354dc4` route without tracing it directly. The trace-memory rule is a new
perturbation, so any failure of the complete Run-391 positive-control gate
makes the memory bytes uninterpretable and permits no flag/server claim.

### Run 396: first entry-memory control is setup-invalid

The delegated run is preserved at
`.d1/runlogs/native-mars-entry-flags-mem-passive-v57-v41-20260820-396/`.
It used Run 391's exact ten passive PCs plus the one preregistered memory rule
`00354144:r3:80:10`. The prelaunch card and automation setup were valid. A
single read of global slot `0x01abc8ac` resolved the familiar outer controller
`0x3073e780`; before Launch its latch/phase/flag bytes were
`+0x80=0`, `+0x89=0xff`, and `+0x8a=0`, so bit `0x40` was not already set.

The activity lifecycle then failed before the evidence boundary. The first six
selected-account requests were `03 11 25 25 15 15`, only ten requests arrived,
kind `0x20` was absent, and both timed frames displayed `lime`. The 27-record
prelaunch ring remained an exact prefix of the 38-record final ring, but Mars
identity `0x0036ebf8`, setter `0x00352294`, polling entry `0x00354144`, and
producer `0x00354240` all stayed at zero. Consequently there are no entry
memory captures to interpret. This makes no claim about the post-promotion
flag, phase, or writer route.

### Post-run-396 unchanged entry-memory repeat preregistration

The historical rule applied after Runs 379/386 and Run 392 supports one fresh
unchanged repeat after this first setup race. Run 397 must use the same
binaries, server commands, deterministic route, ten PCs, trace-memory rule,
prelaunch one-shot reads, and prepared capture batch. No input timing, server
field, trace PC, or memory rule changes are allowed.

Only a complete Run-391 native lifecycle makes the entry bytes evidence:
first six `03 11 25 15 25 30`, kind `0x20`, Mars runtime identity, first
setter `r4=0x91/r28=2`, entry calls returning to `0x00355754`, ordinal-`0x91`
producer, exact trace prefix, and non-error Mars frames. In that valid case the
prediction remains `+0x80=0`, signed `+0x89<7`, and `+0x8a & 0x40 != 0` in
every polling-entry capture. Another setup-invalid lifecycle ends exact
entry-memory repeats; it must not trigger an in-run retry or a third repeat.

### Static reinterpretation: the earlier phase is goal member 2

Re-reading the older Ghidra world-structure annotations against the exact
`0x00354acc` disassembly identifies the formerly generic status query. The
phase calls `0x00340c08` with constant argument `2`. That helper indexes a
per-member array with stride `0x6368`; the annotated world-controller goal
registry identifies member ID 2 as `atomic-cascade-join-data` with native type
`WorldControllerAtomicCascadeJoinData72`.

The direct `0x40` promotion at `0x00354dc4` occurs only when member 2's status
returned by `0x00340c08(2)` is neither `0` nor `1` and is less than `4`--in
practice enum `2` or `3`. Helper `0x00340d50` is exactly the `status >= 4`
predicate; that terminal branch instead moves local phase `+0x89` to `9`
when permitted and clears flags `+0x8a`. This does not yet prove which enum
native or target holds dynamically, but it changes the next server-facing
question from an unnamed phase to the atomic-cascade join-data goal-member
transition. A future lower-perturbation comparator should snapshot or recover
member-2 state, then identify the captured goal update that drives it, rather
than permuting global-activity fields again.

### Run 397: valid native entry memory falsifies the bit-`0x40` model

The unchanged delegated repeat is preserved at
`.d1/runlogs/native-mars-entry-flags-mem-passive-v57-v41-20260820-397/`.
Unlike Run 396, it passed every native validity gate: first six
`03 11 25 15 25 30`, one kind `0x20`, Mars runtime identity, first setter
`r4=0x91/r28=2`, 21 calls to `0x00354144` all returning to `0x00355754`, two
ordinal-`0x91` producers, exact 27-to-65 ring prefix, and non-error loading
frames. There was one process, no retry, and no extra trace PC or PINE call
during Launch.

All 21 entry records carried the preregistered 16-byte capture at
`outer+0x80`. Nineteen were
`00000000000000000102800000000000`; the two remaining variants changed
`+0x88` or `+0x89` only. Decoded, every capture had `+0x80=0` and
`+0x8a=0x80`; signed `+0x89` was 2 twenty times and 6 once. The prelaunch
snapshot had `+0x80=0`, `+0x89=-1`, and `+0x8a=0`. Therefore the launch did
set a final local flag, but it was bit `0x80`; bit `0x40` was clear in every
polling entry. This valid result falsifies the exact Run-397 bit-`0x40`
prediction and ends exact entry-memory repeats.

### Static correction after Run 397: final group is bit `0x80`

Re-disassembly of the caller makes the prior bit mapping error explicit. The
final group begins at `0x00355624`, tests bit `0x80` in the replicated
controller byte at `+0x02`, passes its lower-bit latch checks, and directly
calls `0x00354144` at `0x00355750`. The earlier bit-`0x40` writers at
`0x00354a00` and `0x00354dc4` belong to preceding groups. Their phase and
typed atomic-cascade findings remain real but do not explain final admission.

Scanning stores to local outer byte `+0x8a` found the matching promotion at
`0x0035164c`/`0x00351650`: it ORs `0x80` and stores it. Function
`0x0035149c` owns this writer. It reads outer secondary ordinal `+0x130`,
resolves its status, requires status 3 on the main promotion path, checks
additional local activity/roster state, sets bit `0x80`, and invokes
`0x00346f50` with phase 7. Its only direct caller is `0x00351de0` in function
`0x00351a20`; the scheduler calls that owner update at `0x00353ce8`.

### Post-run-397 matched target outer-state preregistration

The next experiment returns to valid target Run 387 instead of adding another
native tracepoint. Reuse its exact binaries, server commands, target override
`patrol-plains-oasis-primary-bootstrap-slice-local-status`, ten passive PCs,
deterministic scripts, and fifth-target-row watcher. The only observation
change is read-only capture of the already-resolved outer controller's
`+0x80..+0x8f` block and secondary ordinal `+0x130` at the watcher's existing
immediate/+2/+5/+10/+20 epochs. Do not add a trace PC, trace-memory rule,
client write, second run, manual input, or altered server field.

Interpret snapshots only if all Run-387 target gates pass: exact first six,
five exact target rows, runtime `patrol_plains_com01`, setter
`r4=0x48/r28=2`, resolver statuses `[2,2,2,3,3]`, final ready set exactly
`[0x48]`, server acceptance invariants, and exact trace prefix. Kind `0x20`,
`0x00354144`, `0x00354240`, and rendering remain measured outcomes.

Prediction branches are preregistered. If `+0x8a` never gains bit `0x80`, the
target diverges at or before the `0x0035149c` status-3/local promotion gates.
If local bit `0x80` appears but `0x00354144` remains absent, the blocker moves
to local-to-replicated flag propagation or the final caller's latch/phase
gates. If polling begins, its first timing relative to ordinal readiness and
the producer must be reported rather than treating it as an automatic load
success.

### Run 398: valid target lacks the local bit-`0x80` promotion

The delegated comparator is preserved at
`.d1/runlogs/oasis-outer-state-passive-v58-v41-20260820-398/`. It made only
the preregistered observation change to Run 387: the fifth-row watcher took
five read-only outer-controller snapshots. No trace PC, memory rule, server
field, input script, client write, retry, or second RPCS3 process changed.

Every target validity gate passed. The first six requests were
`03 11 25 15 25 30`; all five original kind-`0x01` rows independently decoded
to `patrol_plains_com01` and `0x48/0x811c9dc5`; target runtime identity and
setter `r4=0x48/r28=2` appeared; resolver statuses were `[2,2,2,3,3]`; final
ready set was exactly `[0x48]`; and the complete 27-record prelaunch ring was
an exact prefix of the 35-record final ring.

The outer pointer was `0x3073e780`. At the immediate/+2/+5/+10/+20 epochs,
`+0x130` remained `0x48`, latch `+0x80` remained zero, local activity byte
`+0x88` remained 1, and signed phase `+0x89` remained 2. Flags `+0x8a` were
`[0x04,0x04,0x04,0x00,0x00]`: bit `0x04` was present while ordinal `0x48`
loaded and absent once it became ready, but bit `0x80` was absent from every
sample. Poll `0x00354144`, producer `0x00354240`, and kind `0x20` remained
absent. Both images remained in the loading tunnel.

This selects preregistered Branch A. The target has the correct secondary
ordinal and reaches resolver status 3, yet never reaches the native local
bit-`0x80` state. The matched divergence is at or before function
`0x0035149c`'s local promotion gates, not destination selection, package
readiness, local-to-replicated propagation, or the final poll body. The result
is bounded to the five sampled epochs and does not exclude an unsampled
sub-epoch transient.

### Post-run-398 local-promotion gate snapshot preregistration

Function `0x0035149c` has a small set of directly readable gates after it
resolves `outer+0x130`: mode byte `+0x1d2`; local selection fields
`+0x13c/+0x141`; flag bit `0x02` in `+0x8a`; activity records rooted at
`+0x390`, `+0x3b4`, and `+0x490`; local byte `+0x1d0`; and a comparison byte
at `outer + read32(+0x3b4) + 0x4c8`. The target already proves `+0x8a & 2=0`
at ready epochs. The next experiment should classify the remaining simple
field gates without tracing the high-frequency function.

Run 399 reuses Run 398 exactly and adds read-only gate snapshots at the
existing +10/+20 ready epochs only. Capture `+0x130..+0x141`,
`+0x1d0..+0x1d2`, `+0x390..+0x39c`, `+0x490..+0x49a`, and the derived byte at
`outer + read32(+0x3b4) + 0x4c8`; retain the original five resolver and
`+0x80..+0x8f/+0x130` observations. Add no trace PC, memory rule, client write,
server mutation, or second run.

Interpret only after the full Run-398 validity gate passes. If `+0x1d2 != 4`,
the function's first mode branch excludes the writer path. If `+0x13c == 1`
with `+0x141 != 2`, that selection-state pair excludes it. If `+0x490 != -1`
and the derived byte differs from `+0x1d0`, the local record comparison falls
through to the final external gate. Other field combinations narrow the
remaining cause to helpers `0x0034b030` or `0x00336410`, which cannot be
classified from these bytes alone. Do not infer a helper result merely from a
compatible field snapshot.

### Run 399: direct promotion fields pass; helper chain remains

The delegated run is preserved at
`.d1/runlogs/oasis-local-promotion-gates-passive-v58-v41-20260820-399/`.
It was one fresh RPCS3 process with the exact Run398 servers, override, ten
passive PCs, deterministic route, fifth-row watcher, and no retry, new trace
PC, memory rule, client write, server mutation, or manual input.

Every target validity gate passed: first six requests
`03 11 25 15 25 30`; five independently exact original kind-`0x01` target
rows; runtime `patrol_plains_com01`; setter `r4=0x48/r28=2`; resolver
statuses `[2,2,2,3,3]`; final ready set exactly `[0x48]`; acceptance
invariants; and an exact 27-to-35 trace prefix. Kind `0x20`, polling entry
`0x00354144`, and producer `0x00354240` remained absent, and both timed frames
showed the loading tunnel.

The coherent +10-second ready snapshot had `+0x1d2=4`,
`+0x13c/+0x141=0/0`, `+0x8a=0`, and `+0x490=-1`. Therefore the directly
stored A/B/C predicates do not exclude `0x0035164c`. Because `+0x13c=0`, the
first unresolved boundary is helper `0x0034b030(2,0)` followed by the earlier
value returned from `0x0033502c(1,1)`. If those permit continuation,
`+0x490=-1` routes to `0x00336410(0,0)`; it is not itself a rejection.

The +20-second sequence was non-atomic. Its early individual bytes still held
ordinal `0x48`, while later read32 calls for `+0x130/+0x138/+0x3b4` returned
`-1` during the same roughly 59 ms sample. Exact reads are retained, but no
simultaneous-state inference is made. The coherent +10 sample independently
supports the classification.

Static follow-up connects the remaining helpers to the older activity-slot
work. `0x0033502c(1,1)` obtains the slot base from `0x01abc8a4`, indexes table
`0x01abc79c` at `+0x0c`, applies record stride `0x170`, and returns record
state `+0x4e0` (or `-1` if the base is absent). `0x00336410(0,0)` uses the
same base/table at offset zero and calls `0x00335124`, which checks record
`+0x4e0`, current mode `0x01abff04`, and selected handle `+0x550` before
resolving that handle through the table at `0x01a20b70`.
`0x0034b030(2,0)` uses manager pointer `0x01abca14`; for index 2 it reads
`manager+0x24410+0x08`, selects bank `(word ^ 1)*0x9100`, and returns whether
the bank word at `+0x8478` is nonzero.

This reuses rather than supersedes the older Oasis result: the activity-slot
state machine and its selected-object authority path were already implicated
in teardown, but their exact values were not sampled at the current ordinal-
ready/local-promotion epoch.

### Post-run-399 helper-backing preregistration

Run 400 should reuse Run399 exactly and add read-only helper-backing snapshots
at the coherent +10 epoch only. Capture absolute pointers `0x01abca14`,
`0x01abc8a4`, and `0x01abc79c`; selected table indices at `+0x00/+0x0c`;
derived slot `+0x4e0/+0x550`; mode `0x01abff04`; handle-table base/stride
`0x01a20b78/0x01a20b7c`; and the index-2 manager selector/predicate described
above. Every pointer and signed index must be range-checked before a derived
read. Add no trace PC, trace-memory rule, client write, server mutation,
second run, or manual input.

Interpret only after all Run399 validity gates pass. If
`0x0034b030(2,0) != 0`, it is the first rejecting helper. Otherwise,
`0x0033502c(1,1) != -1` rejects at `0x003515bc`. If both permit continuation,
a nonzero result from `0x00336410(0,0)` rejects at `0x003515fc`. If all three
permit continuation while local bit `0x80` remains absent, the next boundary
is scheduling or an unsampled transient rather than another directly stored
gate. Do not infer a helper return from a partial or non-atomic snapshot.

### Static follow-up after Run-400 preregistration: source of `+0x13c`

The state-2 setter computes outer byte `+0x13c` immediately after storing the
secondary ordinal. At `0x003522b8..0x003522d8`, it passes that ordinal to
`0x0033374c8` and stores the boolean result. `0x0033374c8` calls
`0x003337364`, which resolves ordinal-backed resource metadata and returns a
pointer; the wrapper returns one only when that pointer exists and its first
byte is nonzero.

Thus Run399's `+0x13c=0` is a retained resource-backed selection predicate,
not an arbitrary local flag. The target setter made that decision while
ordinal `0x48` was status 2, and the byte remained zero after status 3. That
selects the helper-dependent branch now being measured. This alone does not
establish that native Mars has `+0x13c=1`, nor does it authorize forcing the
byte; a native comparator may be needed after the helper result is known.

### Run 400: first helper passes; slot snapshot rejected by watcher cap

The delegated run is preserved at
`.d1/runlogs/oasis-helper-backing-passive-v58-v41-20260820-400/`. It used one
fresh exact RPCS3 process, the Run399 server pair and override, the prescribed
four deterministic input scripts, the same ten passive trace PCs, and one
batched launch/capture sequence. There was no retry, manual input, client
write, server mutation, memory trace, or second emulator process. RPCS3 and
both servers were stopped and the required ports were clear at handoff.

Every target validity gate passed again: first six requests
`03 11 25 15 25 30`; five exact original target kind-`0x01` rows; runtime
`patrol_plains_com01`; setter `r4=0x48/r28=2`; resolver statuses
`[2,2,2,3,3]`; final ready set exactly `[0x48]`; acceptance invariants; and
an exact 27-to-35 passive-ring prefix. Kind `0x20`, `0x00354144`, and
`0x00354240` remained absent, and both timed frames showed the loading tunnel.

At +10.095 seconds, absolute manager, slot-base, and index-table pointers were
stable across a 0.409 ms sample. Manager helper `0x0034b030(2,0)` was exact:
manager `0x30650150` was enabled, record-2 selector was 1, active-bank
predicate at `0x3067c9d8` was zero, so the helper returned zero and permitted
the branch at `0x003515a4`.

The full helper-chain experiment is setup-invalid/partial. The index-table
pointer was stable at `0x601548e0`, but the watcher admitted only
`0x30000000..0x3fffffff`; it safely skipped `idx00`, `idx11`, and all derived
slot reads. This was an observation-setup mistake, not evidence of invalid
client state: the established resolver watcher in this same run successfully
read backing allocation `0x60155c80` and adjacent `0x60......` bitsets.
Therefore no result is claimed for `0x0033502c(1,1)` or
`0x00336410(0,0)`, and the preregistered chain is not fully classified.

The next run should repeat Run400 once and change only the read-only pointer
validator. Permit an index-table pointer in the known `0x30......` or
`0x60......` allocation bands; read only `table+0x00/+0x0c`; require small
nonnegative signed indices, separately range-check each `0x30......` derived
slot address, and re-read both pointers and indices for equality. Preserve the
same lifecycle gates. With the manager helper already known to pass, a
non-`-1` `0x0033502c(1,1)` result is the first rejection at `0x003515bc`; if
that helper returns `-1`, a nonzero `0x00336410(0,0)` rejects at
`0x003515fc`; if both pass and bit `0x80` remains absent, move the boundary to
scheduling/transient behavior or a native comparator.

Static cross-reference work also refines `+0x13c`. Callback `0x002fd014`
calls `0x0033374c8`, publishes the boolean through `0x0033822c`, and is tied
to literal `in-public-bubble` with `true`/`false` branches. The retained target
zero is therefore best described as an ordinal-backed `in-public-bubble`
classification. It remains a comparator lead, not authority to force the
field or proof of the final cause.

Address correction: the two preceding static addenda contain an extra `3` in
the predicate addresses. Exact v1.24 disassembly shows the setter call at
`0x003522c4` targets `0x003374c8`, whose resolver is `0x00337364`; callback
`0x002fd014` also calls `0x003374c8`. Passive-trace PC `0x00333764` is a
separate function and should not be conflated with either address.

### Run 401: corrected watcher prepared, prelaunch lifecycle invalid

Run 401 is preserved at
`.d1/runlogs/oasis-helper-backing-rangefix-passive-v58-v41-20260820-401/`.
It used one fresh exact RPCS3 process and the intended v58/v41 servers. The
Mars destination POST succeeded, and the first three prescribed deterministic
scripts each ran once, serialized, and exited zero. The mandatory native
prelaunch screenshot nevertheless showed character select with Titan
highlighted and a loading spinner, not the Exclusion Zone card. The main BAP
connection arrived unusually late and remained in selected-character polling.
Activity BAP stayed empty.

The operator correctly sent no Launch input, started no watcher, performed no
helper read or detached trace dump, and did not retry. No target lifecycle or
causal result exists for this run. The corrected watcher itself was prepared
with known `0x30......`/`0x60......` index-table bands, small nonnegative
indices, nonwrapping `0x30......` derived-slot checks, PINE-error handling, and
early/late equality requirements, but it never executed.

This is a setup race under the established first-race/one-repeat policy. One
separately preregistered Run402 may repeat Run401 unchanged in a fresh process
and directory. If the native Exclusion Zone prelaunch card and full target
lifecycle pass, apply the existing Run400 helper-chain interpretation. If the
repeat again fails before the card or target lifecycle, end exact repeats and
redesign the deterministic cold-boot path separately; do not add manual input
or alter the helper experiment to rescue the run.

### Run 402: corrected snapshot complete, request-order gate invalid

Run 402 is preserved at
`.d1/runlogs/oasis-helper-backing-rangefix-repeat-passive-v58-v41-20260820-402/`.
It was the single separately preregistered repeat after Run401. One fresh exact
RPCS3 process used the same v58/v41 servers, corrected watcher, ten passive
PCs, and four serialized deterministic scripts. The Exclusion Zone card was
valid; the watcher and batch completed; both trace dumps returned `D -> OK`;
the 27-record ring was an exact prefix of the 35-record final ring; and cleanup
stopped only the recorded emulator/server processes.

The target lifecycle is nevertheless invalid for causal classification. Its
first six requests were `03 11 25 15 30 25`, not preregistered
`03 11 25 15 25 30`. All other target gates passed: five exact target
kind-`0x01` rows, runtime `patrol_plains_com01`, setter `0x48/2`, resolver
statuses `[2,2,2,3,3]`, final ready set `[0x48]`, and replay acceptance
invariants. Poll, producer, kind `0x20`, and rendering remained at the familiar
failure outcome.

The +10 corrected snapshot itself was complete and coherent over 1.267 ms.
Manager/slot/table pointers and indices all matched early/late; `idx00=0` and
`idx11=2`; no PINE read failed. Raw exact values were:

- `0x0034b030(2,0)=0`;
- `0x0033502c(1,1)=-1`, from role-1 `+0x4e0=0xffffffff`;
- `0x00336410(0,0)=0x33ba9300`, from role-0 `+0x4e0=6`,
  `+0x550=0x00fce000`, masked handle zero, mode 3, and base/stride
  `0x33ba9300/0x6bc0`.

These are raw observations only. They may not be merged with Run400's valid
protocol lifecycle to claim that the third helper rejects. The exact corrected
target repeat is now exhausted under the stated policy.

### Post-run-402 native comparator preregistration

The next run should return to valid native Mars Run391, with no activity-
authority override and its exact v57/v41 commands, ten-PC trace, deterministic
Exclusion Zone route, and lifecycle gates. Add only a read-only comparator at
the fifth native kind-`0x01` window: outer `+0x130/+0x13c/+0x141/+0x8a`,
ordinal-`0x91` resolver status, and the same corrected helper backing. Retain
early/late pointer/index equality and do not add a trace PC, memory rule,
client write, server mutation, or manual input.

Interpret only after Run391's native gates pass: exact first six, kind `0x20`,
no authority override, native Mars identity, first setter `0x91/2`, repeated
polls from `0x00355754`, ordinal-`0x91` producers, ring prefix, and non-error
rendering. If native retains `+0x13c=1`, its promotion bypasses the slot-helper
branch and the target's independently valid retained zero becomes the leading
resource-metadata difference. If native also retains zero, compare its helper
values and their timing, but do not elevate Run402's invalid raw target values
to a causal A/B.

### Run 403: invalid native comparator; fixed window is post-promotion

Run 403 is preserved at
`.d1/runlogs/native-mars-promotion-gates-passive-v57-v41-20260820-403/`.
It used one exact native v57/v41 attempt with no authority override, the
Run391 ten-PC trace, four serialized deterministic scripts, and a read-only
watcher triggered by the fifth native kind-`0x01` response. Cleanup stopped
the sole emulator and both servers.

Strict native validity failed. The first six requests were
`03 11 25 30 25 15`, not `03 11 25 15 25 30`. Kind `0x20`, native Mars
identity, first setter `0x91/2`, 20 same-caller polling entries, and one
ordinal-`0x91` producer passed; a second setter `0x91/6` appeared without a
subsequent entry/producer before the preregistered stop. The exact 27-to-57
ring prefix passed. No native/target causal comparison is allowed.

Raw watcher mechanics were coherent. Native kind-`0x01` contexts were
`[4,8,12,17,20]`; samples at fifth/context-20 plus 0/2/5/10/20 seconds kept
outer `+0x130=0x91` and `+0x13c/+0x141=0/0`. Resolver statuses were
`[2,2,2,2,3]`. The +10 helper tuple again was manager zero, role-1 state
`-1`, and nonzero role-0 selected object `0x33ba9300`. These values resemble
invalid Run402 but may not be compared causally.

Static/dynamic ordering also shows that the fixed window asks the wrong time-
local question. The passive trace's first setter, repeated polling calls, and
first producer occur before the later ready/post-promotion state sampled by
the watcher. A selected object that resolves after promotion says nothing
about `0x00336410` when `0x0035164c` first wrote bit `0x80`.

### Post-run-403 transition-timeline preregistration

Do not use the native one-repeat allowance on the same fixed window. Return to
Run391's native control, but change the observation to an autonomous read-only
change timeline beginning at activity connection and lasting through the
first 30 seconds. At a fixed modest cadence, sample only the pointers/indices
and words needed to emit changes in: outer `+0x130/+0x13c/+0x8a`, ordinal
`0x91` resolver status, slot-0 `+0x4e0/+0x550`, slot-1 `+0x4e0`, and the exact
three helper returns. Re-read pointer/index inputs around each emitted row and
discard incoherent rows. Add no PC, trace-memory rule, client write, server
mutation, or manual input.

Interpret only after full Run391 native validity. If bit `0x80` first appears
while `0x00336410=0` and the slot-0 handle is absent, then the helper becomes
nonzero only after local admission/object creation; that would explain why a
late native snapshot resembles the blocked target. If the selected object is
already nonzero before bit `0x80`, the static branch predicts rejection and
the model needs correction. If passive polling occurs but the timeline misses
bit `0x80`, record an unsampled transient rather than assigning an order.

### Run 404: transition timeline not launched due screenshot-path mismatch

Run 404 is preserved at
`.d1/runlogs/native-mars-promotion-transition-timeline-passive-v57-v41-20260820-404/`.
The exact custom RPCS3, signed-manifest ELF, v57/v41 servers, Mars destination,
and three deterministic prelaunch scripts passed their setup checks. The sole
native screenshot trigger also produced a valid 1280x720 frame showing
`EXCLUSION ZONE`, `Meridian Bay, Mars`, and `LAUNCH`.

The live start omitted `D1_RPCS3_HEADLESS_SCREENSHOT`, however, so RPCS3 wrote
that frame to `/tmp/d1-rpcs3-headless.png` while the capture helper waited on
the run-local `live.png`. The helper timed out and the preregistered gate
cleaned up before the default-path artifact was identified. There was no
Launch input, activity connection, watcher start, trace dump, retry, manual
input, or second emulator. Run404 is setup-invalid/incomplete and supports no
transition ordering or global-state conclusion.

Permit one separately preregistered Run405 repeat that changes only this path
wiring. Before RPCS3 starts, assert that the recorded process environment,
native screenshot publisher, and capture helper all name the same absolute
`<run-dir>/live.png`. Reuse the validated watcher, autonomous batch, binaries,
server flags, ten passive PCs, deterministic scripts, 25 ms cadence, full
Run391 gates, and outcomes A--D unchanged. Do not retry a screenshot or rescue
the run manually.

### Run 405: corrected card gate, invalid scalar-PINE observer

Run 405 is preserved at
`.d1/runlogs/native-mars-promotion-transition-timeline-pathfix-passive-v57-v41-20260820-405/`.
The screenshot-path preflight, exact binaries/servers, deterministic route,
Mars card gate, first-six order, and native kind-`0x01` contexts passed. The
autonomous batch ran once and produced 258 timeline attempts, 256 coherent
rows, and seven emitted state changes.

Strict control validity failed. Kind `0x20` was absent, the posttrace connection
reset, runtime/setter/poll/producer/ring gates were unproven, and the fixed
post-frame did not publish. RPCS3 reported guest package-open `errno=24` and
four fatal SPU faults. No retry was attempted; exact processes and ports were
cleaned up and the WAL was checkpointed.

The observer caused the failure. Although it constructed one `PineClient`
object, every scalar `read()` opened a new Unix socket. A complete candidate
made 39 requests, so 256 coherent candidates created roughly 10,000 accepted
connections before RPCS3 exhausted descriptors. The raw rows therefore cannot
select any preregistered outcome. The first row already had a nonzero role-0
handle/helper, role-0 state advanced `3 -> 4 -> 5 -> 6`, the ordinal entered
loading at about +10.65 seconds, and no bit `0x80` was sampled, but none of that
is causal without the native trace/render gates.

`PineClient.read_many()` was added to `tools/rpcs3ctl.py` after the run. It
encodes multiple standard PINE read opcodes in one frame/connection; an offline
fake Unix-socket test verified mixed-width values and exactly one accept. The
next observer must cache validated dependent addresses, send at most one batch
per ordinary candidate, include early/late roots and indices in that frame,
discard any cache/coherence mismatch, and rebuild through a bounded bootstrap.
It must also record frame/descriptor counts and stop immediately on the first
IPC timeout rather than letting an in-flight sample extend beyond the requested
window. No further live run is warranted until that batched watcher passes
offline syntax/protocol/budget checks.

### Run 406: batched observer valid; trace environment and lifecycle invalid

Run 406 is preserved at
`.d1/runlogs/native-mars-promotion-transition-batched-passive-v57-v41-20260820-406/`.
The offline watcher tests and live transport passed. A two-frame bootstrap
prepared cached dependent addresses; each ordinary sample used one 39-opcode
`read_many()` frame. The run completed 1,082 ordinary candidates, 1,081
coherent samples, one discarded selector/cache mismatch followed by a bounded
rebuild, and ten emitted changes. It stopped at +29.750780 seconds. RPCS3 host
descriptor count changed from 238 to 1,324, exactly the 1,086 total batch
frames. There was no scalar fallback, PINE error, `errno=24`, or fatal SPU
fault. This validates the observation transport and frame budget.

The native control failed independently. Requests began
`03 11 25 15 25 15 30 0f 25 0e`, kind `0x20` was absent, kind-`0x01` contexts
were `[4,8,11,14,17]`, and the post-frame showed `lime`. Both detached trace
dumps returned empty counts, leaving identity/setter/poll/producer/ring gates
unproven. The timeline is raw only and selects no outcome A--D.

The empty ring was a prompt/start mistake. The sole PID environment contained
`RPCS3_D1_TRACE_PCS=...`, but the custom RPCS3 source reads
`RPCS3_D1_TRACE` (or fallback `RPCS3_D1_TRACEPOINTS`) in
`.d1/rpcs3-src/rpcs3/Emu/GDB.cpp`. `_TRACE_PCS` has no consumer. The audit's
claim that this was the exact runtime trace environment was therefore wrong.

Permit one separately preregistered Run407 repeat changing only the variable
name to exact `RPCS3_D1_TRACE=<ten PCs>`. Explicitly unset `_TRACE_PCS` and
`_TRACEPOINTS`, verify the live process environment, and require nonempty
boot-time counts in the detached prelaunch dump before Launch. Reuse the
Run406 watcher, server commands, deterministic scripts, screenshot contract,
cadence, frame/descriptor ceilings, validity gates, and interpretations
unchanged. Do not tune request timing or server behavior in the same repeat.

### Run 407: valid native timeline; selected-object timing falsified

Run 407 is preserved at
`.d1/runlogs/native-mars-promotion-transition-batched-tracefix-passive-v57-v41-20260820-407/`.
It used the exact recognized ten-PC `RPCS3_D1_TRACE`, verified the live PID
environment, and obtained a nonempty 27-hit boot pretrace before Launch. The
strict native control passed: first six `03 11 25 15 25 30`, exactly one kind
`0x20`, kind-`0x01` contexts `[4,8,11,17,20]`, native
`act_mars_m01_val`, first setter `0x91/2`, 22 polls at `0x00354144` all from
LR `0x00355754`, two ordinal-`0x91` producers, exact 27-to-59 trace prefix,
and a non-error transition render.

The batched timeline completed 1,107 ordinary candidates plus four bootstrap
frames over 29.752748 seconds. The selected role-0 state/object was already
`3`/nonzero in the first coherent row near +0.047 seconds. Role state advanced
through 4, 5, and 6 while the object stayed nonzero. Ordinal resources appeared
near +10.2 seconds; outer `+0x130` became `0x91` and `+0x8a=0x04` near +10.4
seconds. At +24.726748 seconds the ordinal became status 3 and `+0x8a` changed
from `0x04` to `0x80`, while the helper tuple remained manager zero, role-1
state `-1`, and selected-object return `0x33ba9300`. This selects the
preregistered timing outcome B and falsifies the claim that native promotion
depends on the selected object still being absent.

Static reinspection changes the interpretation. In `0x0035149c`, after the
earlier gates, `lwz r3,+0x490(r31)` at `0x003515c4` chooses between two routes.
For `+0x490 != -1`, the function reads byte `+0x1d0`, offset `+0x3b4`, and the
byte at `r31 + offset + 0x4c8`; equality branches at `0x003515e8` past the
call to `0x00336410`. If `+0x490==-1` or the bytes differ, it calls
`0x00336410(0,0)` at `0x003515f8`, and a nonzero return branches away at
`0x00351600`. The local bit writer remains `0x0035164c/0x00351650`.

Valid target Run399 had `+0x490=-1`, so it is forced through the nonzero
selected-object helper. Run407 did not sample native `+0x490`, `+0x1d0`,
`+0x3b4`, or the derived comparison byte. The next strict native comparator
will add only those read-only values to the proven one-frame watcher. If
native has `+0x490 != -1` and equal bytes when bit `0x80` appears, that is the
first concrete local target/native branch difference. If native is also on the
helper path with a nonzero object, another writer or an incorrect outer-object
mapping must be investigated. Same-frame field changes remain unresolved.

An offline whole-executable Capstone scan covered executable virtual range
`0x10230:0x10a2360`. It found 116 `stb` instructions targeting displacement
`+0x8a`; only `0x00351650` had an `ori ...,0x80` in the preceding 23
instructions, specifically the known `0x0035164c` operation. This is evidence
against a second nearby canonical OR-and-store writer, not proof that no other
constant, copied, or indirect path can set the byte.

Further disassembly identifies the `+0x490` producer. Function `0x00351df0`
calls `0x00336410(0,0)` to resolve the selected role-0 activity object, obtains
an object-derived index through `0x002765f8`, and stores it at outer `+0x3b4`.
It then iterates 40 source records of size `0xd8` starting at selected-object
offset `+0x2e50`. For each source record, a leading identity matching outer
`+0x98` copies the record to outer `+0x3b8`; a leading identity matching outer
`+0x138` proceeds through the secondary path. That path additionally compares
source byte `record + *(outer+0x3b4) + 0x38` with outer byte `+0x1d0`. On
equality, `memcpy(...,0xd8)` at `0x00352050` copies the source record into
outer `+0x490`.

This makes the valid target's `+0x490=-1` semantically stronger than a failed
boolean. Its selected activity object has not supplied a record coherent with
the projected controller's secondary identity (`+0x138`) and current epoch/
index byte. The older experiments already showed the target projected ordinal
and resource loading while activity-slot/object state remained carrier-shaped.
The new static path provides a concrete mechanism joining those observations.
Run408 remains useful to prove that valid native Mars has the copied secondary
record and equality bypass at its bit-`0x80` transition.

### Run 408: bypass watcher rejected valid sentinel arithmetic

Run 408 is preserved at
`.d1/runlogs/native-mars-promotion-bypass-fields-batched-passive-v57-v41-20260820-408/`.
It made exactly one native live attempt. Exact binary hashes, native topology,
the Exclusion Zone card, recognized ten-PC trace environment, and the
27-boot-hit detached pretrace gate passed. The watcher layout also passed its
offline 45-operation/no-scalar-read tests.

The live watcher nevertheless emitted zero ordinary candidates. Outer
`+0x3b4` was initially `0xffffffff` in each bootstrap, and the host-side helper
rejected `outer + offset + 0x4c8` as uint32 wrap. Twenty-five bounded bootstrap
attempts consumed all 50 permitted frames by +0.981792500 seconds. The
autonomous batch then captured its fixed post-frame/posttrace and cleaned up.
The later request sequence was `03 11 25 15 25 15 ...`, so the native control
would not have been interpretation-eligible independently. Outcomes A--D are
all unselected.

The overflow rule was wrong. Guest instructions at `0x003515d0` load the raw
32-bit offset, `addc` it to outer, and `clrldi ...,32` before `lbz +0x4c8`.
The intended effective address is modular:
`(((outer + rawOffset) & 0xffffffff) + 0x4c8) & 0xffffffff`. With sentinel
`0xffffffff`, this is `outer+0x4c7`. A separately preregistered correction must
validate that final address, not reject the intermediate carry, and must test
sentinel-to-normal cache rebuilding offline before another live start.

Run408's `result-summary.txt`, `bypass-analysis.json`, `strict-validity.json`,
`batch-layout.json`, `timeline-summary.json`, `audit-report.json`, and
`final-verification.json` are nonempty. Cleanup stopped the exact RPCS3 and
server PIDs, cleared listeners, retained clean runtime health, and checkpointed
the SQLite WAL to zero. No retry or tracked edit occurred.

### Older packet-map reconciliation: `+0x490` comes from kind `0x0b`

Re-reading the older selected-account notes after the `0x00351df0` finding
resolves the source object. `0x002751d4` is a trivial accessor returning the
selected slot object's `+0xe00` membership wrapper. `0x002765f8` passes wrapper
`+8` to the persistent membership accessor. The established kind-`0x0b`
decoded layout has an 8-byte header, 20 `0x250` group-like records, and 40
`0xd8` member-like records. Therefore its member array begins at decoded
offset `0x2e48`, exactly wrapper `+0x2e50`, which is the source iterated by
`0x00351df0`.

This converts the local symptom into a server-message coherence requirement.
Selected-account response kind `0x01` supplies the projected global activity
identity/resource state. Response kind `0x0b` independently supplies the
member records from which the controller copies its primary `+0x3b8` and
secondary `+0x490` snapshots. The current authority override projects kind
`0x01` while replaying carrier membership deltas; its existing kind-`0x0b`
rewrites cover request/account identity mirrors, not an arbitrary target's
activity/member record. A target ordinal can consequently load and become
ready while the controller cannot find a matching kind-`0x0b` secondary
record, retaining `+0x490=-1` and entering the rejecting helper route.

This is now the leading implementation direction if the corrected native
comparator confirms `+0x490` population: decode or narrowly project the
relevant kind-`0x0b` member record so its leading identity and indexed state
byte agree with the projected kind-`0x01` target. Do not blindly force outer
`+0x490`; it is a derived copy of server-authoritative membership state.

Primary evidence is `result-summary.txt`, `audit-report.json`,
`final-verification.json`, `strict-validity.json`, `ring-analysis.json`,
`timeline-analysis.json`, and `timeline.jsonl` in the run directory. Cleanup
stopped the exact emulator and server processes.

### Run 409: native membership equality bypass confirmed

Run409 is preserved at
`.d1/runlogs/native-mars-promotion-bypass-modular-batched-passive-v57-v41-20260820-409/`.
It changed only Run408's derived-address arithmetic to match 32-bit guest
modular addition. Offline tests passed the sentinel, normal-offset,
sentinel-to-normal rebuild, final-band rejection, exact 45-operation layout,
single-connection `read_many()`, no-scalar-fallback, and A/B/C/D classifier
cases before the one permitted live start.

The run passed the full strict native Mars control: exact request order and
contexts, kind `0x20`, native identity, first `0x91` setter role 2, both ordinal
producers, all 21 passive poll entries from LR `0x00355754`, exact trace prefix,
and non-error rendering. The watcher completed 1,056 ordinary frames plus six
bootstrap frames over the fixed 30-second window. Two candidates around
separate cached offset/manager-selector changes were discarded and rebuilt;
1,054 ordinary candidates were coherent. No scalar fallback or retry occurred.

Outer `+0x3b4` changed from `0xffffffff` to zero at +10.537288375 seconds.
At +10.984184959 seconds, secondary snapshot `+0x490` populated with `145`
and the derived comparison byte became `1`. The first coherent bit-`0x80`
gain occurred at attempt 867, +24.802101292 seconds. In that exact row,
`+0x490=145`, `+0x1d0=1`, the derived byte was `1`, and no bypass input or
derived address changed. The analyzer therefore selected preregistered outcome
A: native Mars takes the equality bypass around `0x00336410` into the local
writer at `0x0035164c/0x00351650`.

This completes the target/native A/B pair. Valid target Run399 retained
`+0x490=-1` and was forced through the nonzero selected-object helper; strict
native Run409 had the coherent secondary record and bypassed the helper. Older
packet/schema work identifies the source as selected-account kind `0x0b`
`replicate_membership` `MemberLike[40]`, while the current arbitrary-authority
projection only changes kind `0x01` global activity state. The current blocker
is therefore cross-row server coherence: synthesize or narrowly project the
relevant kind-`0x0b` member record so its leading identity and indexed byte
match projected kind `0x01`. Do not force controller `+0x490` or patch the
client.

`result-summary.txt`, `bypass-analysis.json`, `strict-validity.json`,
`timeline-summary.json`, `audit-report.json`, and `final-verification.json`
are nonempty. The audit passed all 32 checks. Cleanup stopped the exact RPCS3
and both server PIDs, cleared listeners, and checkpointed the SQLite WAL to
zero.

### Run 410: runtime kind-0x0b descriptor registration probe

Run410 is preserved at
`.d1/runlogs/runtime-replicate-membership-descriptor-20260820-410/`. The
reusable daybreak-blue xhigh driver performed one bounded boot with the exact
custom RPCS3 and signed-manifest ELF. It ran no server, sent no controller
input, made no gameplay transition, and performed no guest write. All reads
used batched `read_many()` frames and cleanup passed.

Provider slot `0x018ded98` resolved to runtime tuple `0x01aab720`. Its first
four words are schema handle `0x808009ed`, static descriptor base
`0x011897fc`, runtime codec `0x01bdff68`, and context `0x018e0540`. The handle
resolves to static root `0x0118983c`, with seven fields, decoded stride
`0x5038`, bit span `0x4a94`, and extra value `0x1f9`. This independently joins
the kind-`0x0b` handler's provider slot to the statically decoded
`replicate_membership` layout.

The run has one preserved limitation: the driver treated `0x808009ed` as a
pointer classification and emitted only `0x44`, not the requested `0x100`,
bytes around that value. That does not affect the tuple/root identity, but it
is not a complete raw-extent capture. The reusable subagent prompt now states
that `0x8080xxxx` values are schema handles, not guest pointers, and requires
requested/emitted extent audits independent of semantic classification.

### First server-side membership-key projection

The native and target evidence motivated a deliberately isolated override,
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership`. It
inherits every response-order, early-state, bootstrap-slice, and local-status
predicate from Run399's valid target mode. The existing mode remains unchanged
as the negative control.

Capture connection 20's 1704-byte kind-`0x0b` membership row contains exact
biased secondary key `0x80000091` at body bit offsets `0x71` and `0x137`; the
1680-byte follow-up contains it at `0x8a`. The new mode projects only those
32-bit patterns to target key `0x80000048`. It preserves the native primary
key `0x80000090`, every member payload bit, input buffers, and all non-kind-
`0x0b` rows. Integration occurs after ordinary request/account-identity
rewrites and before the existing status/global-authority projection.

Capture-backed tests prove exact rewrite counts 2 and 1, exact bit offsets,
input immutability, primary-key preservation, non-kind isolation, old-mode
isolation, inherited topology predicates, and the integrated server path.
`go test ./internal/bap -count=1` and `go test ./...` both pass.
The live candidate is `.d1/bin/d1-server-oasis-v59`, SHA-256
`c8f219c1c352455c2b568198b56e92accce75662f421d93eb31d73b63c688109`;
it is paired with unchanged v2 binary `.d1/bin/d1-v2-server-oasis-v41`,
SHA-256 `e20a5776df4baddf3598767aa1c9746822cb52aae9a87b10edb2ce4f0f9624da`.

The live result is preregistered as follows. Outcome A: a strict-valid target
populates `+0x490` with leading value `0x48`, the derived member byte equals
`+0x1d0`, and bit `0x80`/producer/poll progression begins; the key-only
projection restored sufficient cross-row coherence. Outcome B: `+0x490=0x48`
but the derived byte mismatches or promotion remains absent; keyed selection
worked and the indexed member state is the next server-owned field. Outcome C:
`+0x490` remains `-1`; the chosen occurrences are not the required keyed-array
identity or another membership phase/key must be projected. Outcome D: any
lifecycle/card/trace/render/watcher gate fails; retain raw evidence but make no
semantic claim. No client patch or direct controller write is permitted.

An offline schema cross-check after preregistration strengthens the selected
bits. Decoding member child schema `0x80800c6f` at connection 20's 1704-byte
body bit `0x137` yields field 0 `0x80000091`, decoded identity `145`; its
1680-byte frame-order-38005 row yields the same typed value at bit `0x8a`.
Connection 24 frame order `58335` carries typed field-0 value `0x80000048` at
the same bit. However, the later target record's nested 20-byte state array
begins `0x1b`, whereas the Mars record begins `0x01`. Since valid target Run399
had controller `+0x1d0=1`, wholesale substitution of that later record would
be cross-epoch. The key-only projection preserves the phase-matching Mars
payload and remains the correct minimal experiment.

### Run 411: membership key reaches the complete promotion chain in a raw-only lifecycle

Run411 is preserved at
`.d1/runlogs/oasis-membership-key-projection-batched-passive-v59-v41-20260820-411/`.
It made one live attempt with legacy v59, unchanged v2 v41, the exact custom
RPCS3/boot ELF, deterministic route, recognized passive trace, and the fixed
30-second one-frame watcher. Wire and implementation gates passed: the server
logged kind-`0x0b` rewrite counts `2,1`; the 1704-byte response contained
target key `0x80000048` at body bit offsets `0x71,0x137`; the 1680-byte response
contained it at `0x8a`; and source key `0x80000091` was absent at those rows.

The preregistered strict lifecycle did not pass. Its first six requests were
`03 11 25 15 25 15` rather than `03 11 25 15 25 30`, the four fixed resolver
milestones were still status `2`, and the final enumeration found no ready
ordinal. The formal result is therefore `D / RAW_ONLY / NOT_ELIGIBLE`; do not
retroactively relabel Run411 outcome A.

The preserved raw timeline nevertheless contains the exact predicted causal
chain. Outer `+0x490` changed from `-1` to `72` at +11.047547458 seconds with
controller `+0x1d0=1` and derived member byte `1`. At +28.159312 seconds,
`+0x8a` changed from `0x04` to `0x80` in the same coherent row that resolver
ordinal `0x48` changed from loading/status 2 to ready/status 3. The passive
trace then recorded 24 calls to `0x00354144`, all from LR `0x00355754`, one
producer at `0x00354240`, and selected-account kind `0x20` once. At
+29.013259291 seconds ordinal `0x48` advanced to resolver current/status 4;
later teardown cleared the controller and ready set.

Re-reading strict-valid native Run409 corrects the final-ready interpretation.
Its native ordinal `0x91` likewise advanced from ready/status 3 to
current/status 4 and cleared controller-ready state inside the same 30-second
watcher. A final empty ready set after a coherent ready-to-current transition
is downstream progress, not a failed resolver. It does not repair Run411's
failed first-six preregistration gate, but it removes the final snapshot as an
independent failure.

### Post-run-411 unchanged comparator preregistration

Run412 is a separately preregistered fresh repeat of Run411. It changes no
server binary, override, v2 binary, passive PC, input script, launch timing,
watcher operation, or 30-second observation window. One attempt is permitted;
there is no retry within the assignment. This is justified by the older run
history: the `03 11 25 15 25 15` first-six branch occurred in Runs 384, 386,
388, 390, 392, 394, 395, 406, and 408, while unchanged fresh runs have also
returned to the strict `03 11 25 15 25 30` branch.

Validity still requires the exact Run399 first six, five exact Plains/Oasis
kind-`0x01` rows, runtime target identity, first setter `0x48/2`, membership
wire/log counts, accepted replay invariants, exact passive-ring prefix,
one-frame watcher integrity, and healthy rendering. Resolver validity is now
event based: it requires a coherent status-2 to status-3 transition for
ordinal `0x48`; a later status-4/current transition and ready-set consumption
are recorded as downstream outcomes and do not invalidate the earlier event.
Outcome A requires `+0x490=0x48`, equality of `+0x1d0` and the derived byte,
bit `0x80`, same-caller polling, producer, and kind `0x20`. B and C retain
their prior meanings. Any failed base gate remains D/raw-only.

### Run 412: unchanged repeat reproduces the complete target chain

Run412 is preserved at
`.d1/runlogs/oasis-membership-key-projection-batched-passive-v59-v41-20260820-412/`.
It made exactly one RPCS3 start and one Launch with no retry or tracked edit.
All hashes, the Exclusion Zone card, exact v59/v41 commands, membership wire
offsets/counts, five target globals, runtime target identity, first setter,
acceptance invariants, passive-ring prefix, 45-operation watcher, rendering,
runtime health, and cleanup passed. The run was 3.6 MiB; PINE and scoped ports
were clear and the SQLite WAL was zero after cleanup.

The preregistered result remains `D / RAW_ONLY / NOT_ELIGIBLE` solely because
the first six were again `03 11 25 15 25 15`, with `0x30` seventh. Do not
retroactively change that label. Every direct lifecycle and predicted outcome
reproduced independently. `+0x490` became `72` at +10.862903086 seconds with
derived byte and `+0x1d0` both `1`. At +27.962617669 seconds bit `0x80` and
resolver status 2 -> 3 appeared coherently. The resolver subsequently reached
status 4/current for ordinal `0x48`; the complete event sequence was
`[1,5,1,2,3,4,3,1]`. The passive trace was an exact 27-to-71 prefix, with 25
polls all from LR `0x00355754`, one target producer (`r7=0x48`, role 2), and
one kind-`0x20`. Server rewrite counts were again `2,1`, with exact 1704-byte
offsets `0x71/0x137` and 1680-byte offset `0x8a`.

Runs411 and 412 therefore reproduce the same wire-to-consumer-to-producer
chain under independent fresh processes. The historical exact-first-six rule
was a conservative proxy for lifecycle health: older runs on the extra-`0x15`
branch usually also lacked target rows, setter, resolver transition, producer,
kind `0x20`, or rendering. Here every direct invariant passes twice and
`0x30` is delayed by one request rather than absent. Prospectively, do not use
the exact sixth position as a semantic veto when the sequence begins
`03 11 25 15 25`, `0x30` arrives sixth or seventh, and all direct target,
resolver, trace, wire, and runtime gates pass. This prospective correction
does not rewrite either preregistered D result.

The 30-second observation window ended only about two seconds after Run412's
ready/current transition, while the frame still showed a black loading spinner.
It is therefore too short to classify the next downstream boundary. The next
unchanged experiment must alter only observation: stop the high-rate watcher
after it records current `0x48`, then retain the same RPCS3/server lifecycle and
capture deterministic post-current frames and trace snapshots at bounded
later deadlines. No membership or authority payload change is justified.

### Post-run-412 observation-only preregistration

Run413 keeps exact v59/v41 binaries, membership override, destination POST,
custom RPCS3/ELF, ten passive PCs, deterministic scripts, card gate, and all
server payloads from Run412. The only experimental change is observation after
promotion. The high-rate 45-operation watcher may run until it has coherently
seen ordinal `0x48` status 2 -> 3 and then status 4/current, with a 35-second
hard ceiling. It must then stop high-rate sampling and, inside the same
autonomous batch, capture stable screenshots and compact trace/socket/runtime
snapshots at +5, +15, +30, and +45 seconds relative to the first current event.
No agent decision or controller input is allowed between those deadlines.

Prospective lifecycle validity requires `0x30` in request position six or
seven after prefix `03 11 25 15 25`, five exact target rows, target runtime and
setter, exact membership wire/log evidence, coherent equality/bit-`0x80` and
resolver ready/current events, producer/kind-`0x20`, trace integrity, watcher
integrity, and healthy process/runtime state. Rendering outcomes are:

- `RENDERED`: a post-current frame leaves the black transition and shows a
  world, HUD, or target-specific non-error UI; preserve any visible location
  text and explicitly reject Ishtar Sink/Venus as the old false redirect;
- `STALLED`: all four frames remain the black loading spinner through +45
  seconds after current while RPCS3/server health remains good and no visible
  error occurs;
- `ERROR`: a visible error, return to orbit/card, crash/fatal log, or unhealthy
  process occurs after an otherwise valid current event;
- `INVALID`: the direct lifecycle or observation/integrity gates fail.

Mars-region text is not by itself a failure because Oasis may be a Mars
sublocation. This run observes only; it must not change or patch the client,
membership payload, global activity state, slice identity, or timeout.

### Run 413: target reaches current, then enters peer-leave/lobster

Run413 is preserved at
`.d1/runlogs/oasis-membership-post-current-observation-v59-v41-20260820-413/`.
It made exactly one RPCS3 start and one Launch, changed only observation, and
passed the prospective lifecycle and observer gates. The formal rendering
result is `ERROR`: the target reached resolver ready and current, but the +5
second frame had already returned to Orbit with error code `lobster`; the
+15/+30/+45 frames remained on the Orbit/Set Destination UI. No frame showed
Ishtar Sink/Venus or world geometry.

The direct lifecycle was complete. The first seven selected-account requests
were `03 11 25 15 25 30 15`; five exact target globals, target runtime
identity, first setter `0x48/2`, membership rewrite counts `2,1`, exact target
member keys, `+0x490=72`, derived-byte equality, bit `0x80`, status
2 -> 3 -> 4/current, 25 same-LR polls, one target producer, kind `0x20`, and
the passive trace prefix all passed. `+0x490` populated at activity +11.1538
seconds, bit `0x80` appeared at +27.6827, and current `0x48` appeared at
+28.7427. RPCS3, PINE, both server processes, and their logs stayed healthy
through every fixed observation deadline.

The activity BAP client disconnected at wall +29.172 seconds, only about 0.43
seconds after current selection. Main BAP remained established. Immediately
before the client-side close, the activity selected-account stream sent a
terminal burst containing request-state refresh `0x11`, client-authoritative
update `0x15`, a large abdicate-authority `0x20` whose leading state value was
`0x09`, heartbeat `0x25`, and peer-leave request `0x0e`. The server's ordinary
defer behavior did not initiate the close; the client had already selected
the peer-leave path. A strict native Run409 comparator instead carried refresh
state `0x12`, a large authority body beginning `0x12`, then another refresh,
and retained the activity connection until controlled cleanup.

The passive trace supplies a second post-current discrepancy. Both native and
target execute the first role-2 setter, poll, producer, slot-2 callback, and
transition. The target then executes a second setter with carrier ordinal
`0x91` and role 6, even though its first setter and target transition used
`0x48`. Before +15 it adds an activity-resource sequence through
`0x00532b90`, `0x00532e88`, and another slot-2 transition with `0x48`.
Consequently the next server-side question is the source of the role-6 setter
and the authority state value `0x09`, not another membership projection or a
longer observation window. Static or annotated-database work must identify
the server-authored source before any mutation; do not patch the setter or
answer peer-leave blindly.

Primary artifacts are `result-summary.txt`, `validity.json`,
`render-classification.json`, `timeline-analysis.json`, `ring-analysis.json`,
`membership-analysis.json`, `post-current-observations.jsonl`,
`deadline-analysis.json`, `audit-report.json`, and `final-verification.json`
in the run directory. Cleanup stopped the exact emulator and server processes,
cleared PINE/listeners, and checkpointed the WAL.

### Post-run-413 queue-writer/leave-branch preregistration

Read-only Ghidra reference recovery corrects the earlier assumption that the
setter had only the state-2 direct caller. Setter `0x00352138` has direct calls
at `0x003526fc`, `0x00352f88`, `0x00353394`, and `0x00353760`. The observed
role-6 call is the last one. It loads pending ordinal/key/flag from outer
controller `+0x3a4/+0x3a8/+0x3ac`, passes role 6, calls the setter, copies the
flag to `+0x3ad`, and clears the pending selection.

The exact local pending-selection writer is `0x003509c4..0x003509cc`, inside
function entry `0x0035097c`. Its arguments are pending ordinal in `r3`, pointer
to key in `r4`, and flag in `r5`; after two local gates it stores those as the
three controller fields. Thus the later carrier ordinal is queued by an
earlier event rather than retained or invented inside the setter. The dynamic
caller is still unknown because the current database has no reference to the
function entry.

Run414 keeps Run413's exact v59/v41 server payloads and deterministic route and
changes only the ten passive trace PCs to:

```text
0036ebf8,00352294,00354240,00333764,0035097c,
003509c8,002728dc,00272910,00339440,00335754
```

These retain target identity, both setter roles, producer, and transition,
while adding the pending queue entry/store and the already documented
activity-slot terminal path. At helper `0x002728dc`, `r3` is transport-ready,
`r28` is aux status readiness, and `r29` is the aux readiness byte result;
`0x00272910` proves the later `+0x6442` and `+0x0128&0x0100` gates also passed.
`0x00339440` is the state-5 -> state-6 activity-slot store, and `0x00335754`
emits `peer_leave_request`. No trace-memory rule, guest write, client patch,
payload change, timeout change, or retry is permitted.

Validity requires one launch; the Run413 request-prefix rule; five exact target
globals; membership wire counts/keys; target runtime identity; first setter
`0x48/2`; coherent membership equality, bit `0x80`, resolver ready/current,
producer, and transition; recognized trace name; exact pre/final ring prefix;
and healthy processes. Outcome A is a queue entry/store with ordinal `0x91`
whose dynamic entry LR identifies its caller, followed by helper success,
state-6 store, and peer-leave emission in that order. Outcome B is the same
leave path without the queue writer, proving the role-6 inconsistency is
parallel rather than upstream. Outcome C is a different state-6 writer/leave
path or a queued target ordinal. Any failed lifecycle/instrumentation gate is
D/raw-only. Capture transition-time trace/socket state and the first stable
error frame in the same autonomous batch; agent/tool latency must not sit
between current selection and the sub-second disconnect.

### Run 414: invalid pre-Launch navigation and orchestration correction

Run414 is preserved at
`.d1/runlogs/oasis-queue-writer-terminal-branch-v59-v41-20260820-414/`.
It is formally `D/RAW_ONLY (prelaunch-invalid)`. The stable validation frame
showed Character Select rather than Exclusion Zone/Mars/Story/LAUNCH, so the
runner correctly withheld the Launch script. Activity TCP remained
listener-only, with zero activity connections and zero selected-account
activity requests. Consequently no queue-writer, readiness-helper, state-6,
or peer-leave inference is permitted. The one RPCS3 process and exact server
PIDs were stopped, listeners/PINE were clear, and the WAL checkpoint passed.

The postmortem identifies an agent orchestration error rather than game or
protocol behavior. The title, character-to-orbit, and orbit-to-card scripts
require 120.20, 62.65, and 17.75 seconds when serialized. For the first two,
`exec_command` yielded a live session id after about 30 seconds, but the
calling wrapper emitted only the yielded output and discarded the session
handle. It then launched the next script while the previous child continued
its wait. The inputs therefore overlapped and landed during bootstrap rather
than their intended UI phases. The timeline independently proves this: the
first post-navigation screenshot arrived too early even for the title script
alone, and main BAP never emitted the selected-account request that character
selection would have caused.

The next attempt must preserve the Run414 hypothesis and trace PCs unchanged.
It must run all three navigation scripts through one sequential local wrapper,
record each child's wall/monotonic start and end, return code, and elapsed time,
and require minimum elapsed durations of 120.0, 62.4, and 17.5 seconds. The
single outer command's yielded session id must be retained and polled through
an actual exit code before any screenshot, trace dump, or Launch work begins.
Only a visually verified Exclusion Zone card may release the existing
autonomous Launch/transition batch.

### Run 415: valid queue-writer and terminal-helper ordering

Run415 is preserved at
`.d1/runlogs/oasis-queue-writer-terminal-branch-v59-v41-20260820-415/`.
It repeated Run414's trace-only experiment with the corrected serialized
navigation wrapper. The three script durations were 120.442, 63.971, and
19.071 seconds, each returned zero, the Exclusion Zone card gate passed, and
the run made exactly one RPCS3 start and one Launch with no retry. All target
lifecycle, membership, resolver, trace-prefix, watcher, runtime-health, and
cleanup gates passed. The result is valid preregistered Outcome C.

The new global-ring records appeared in this order:

```text
002728dc x4, 00272910, 00339440,
0036ebf8, 00352294(target 0x48/role 2), 00354240,
00333764, 0035097c, 003509c8,
00352294(carrier 0x91/role 6), 00335754, 00333764
```

At the four `0x002728dc` returns, selected-account transport readiness in `r3`
was always `1`; aux status/readiness in `r28/r29` was `(0,0)` for the first
three and `(1,1)` for the fourth. `0x00272910` then proved every remaining
gate, including `selected_account+0x6442` and `+0x0128 & 0x0100`, had passed.
The terminal-helper writer `0x00339440` immediately stored state `6`. This
happened before target runtime identity, the first target setter, producer,
transition callback, resolver current selection, or the later role-6 setter.

The later pending-selection writer was present, but it is downstream of the
state-6 decision. At entry `0x0035097c`, the arguments were ordinal `0x91`,
key pointer `0xd010d660`, and flag `1`; the store at `0x003509c8` wrote
ordinal `0x91`, key `0x811c9dc5`, and flag `1`. The trace tuple layout is
`hit,pc,thread_id,LR,CTR`, so its dynamic return LR is `0x003ae068` and CTR is
`0x0057c4b0`. This selects the statically identified event-record/vtable path,
not the timer/manager caller. The pending value then fed the role-6 setter and
the client emitted peer leave.

The direct target chain still completed: selected-account prefix
`03 11 25 15 25 30 15`, five exact target rows, membership rewrite counts
`2,1`, `+0x490=0x48`, equality and bit `0x80`, resolver statuses
`[1,5,1,2,3,4]`, producer, and target current all passed. Activity BAP closed
0.542 seconds after current, the terminal burst remained
`11 15 20 25 0e 15` with authority state `0x09`, and the +5 frame showed
`lobster`. RPCS3 and both servers stayed healthy.

This ordering rules out the stale role-6 `0x91` queue as the upstream cause of
the state-6/leave decision. It revives the older Tower-local finding at the
same `0x00339440` writer: the suspicious server-facing boundary is the early
overlap of snapshot/transport flags with the aux session/status readiness
behind `selected_account+0x0df4 -> +8 -> +0x50a8/+0x50b0`. Before changing a
response, use an otherwise valid native Mars load with the same passive helper
and state-6 PCs to determine whether successful native progression avoids this
overlap or takes it at a different phase.

### Post-run-415 native terminal-helper comparator preregistration

Run416 is a native Mars positive comparator, not another Oasis payload
variant. It keeps the custom RPCS3/ELF, deterministic serialized route, v59/v41
servers, connection 20, destination POST, exact ten passive PCs, no trace
memory, and autonomous post-current capture from Run415. The only server-state
change is removal of the Plains/Oasis authority override, leaving the capture's
native locally hosted Mars state and membership unmodified.

Native validity requires the exact `03 11 25 15 25 30` opening, native Mars
runtime identity, first setter `0x91/role 2`, native producer and transition,
resolver loading/ready/current for `0x91`, kind `0x20`, an activity connection
retained beyond current +5, non-error Mars rendering, exact trace-prefix and
watcher integrity, and healthy processes. A failed native control is invalid
and cannot be joined to Run415.

Outcome A is the predicted native/target difference: transport-helper returns
may occur, but no `0x00272910 -> 0x00339440` all-gates/state-6 sequence occurs
before native current, and no peer leave follows. Outcome B is a valid native
render despite the same helper-success/state-6 sequence, which would show that
state 6 or its slot/phase is not independently terminal. Outcome C is another
valid nonterminal helper ordering distinct from A/B. Any peer leave, lobster,
missing native lifecycle gate, or trace/instrumentation failure makes the run
invalid rather than evidence that the target and native paths are equivalent.
The global ring, not separate per-PC counts, supplies ordering. Record the
helper `r3/r28/r29` tuples, all-gates PC, state-6 writer, native setter/
producer/transition, and any peer-leave hit in one autonomous batch.

### Run 416: native comparator proves state 6 is not the split

Run416 is preserved at
`.d1/runlogs/native-mars-terminal-helper-comparator-v59-v41-20260820-416/`.
It is strict-valid Outcome B. The corrected three-script route completed in
120.464, 63.565, and 19.070 seconds, the exact Exclusion Zone card passed,
and the run made one Launch with no retry. The native opening was exactly
`03 11 25 15 25 30`, one kind `0x20` was present, native Mars runtime and
ordinal `0x91` reached resolver loading/ready/current, the activity socket was
still established 14.952 seconds after current, and the +5 frame showed the
non-error Mars transit. Cleanup stopped only the exact processes, cleared
listeners/PINE, and checkpointed a zero-byte WAL.

Native reproduced the complete helper prefix from target Run415. Its first
three `0x002728dc` tuples were `(transport,aux-status,aux-byte)=(1,0,0)` and
the fourth was `(1,1,1)`; `0x00272910` and state-6 writer `0x00339440` then
fired before native runtime. State 6 therefore is not independently a terminal
Oasis condition. The ordered native suffix was:

```text
runtime Mars -> setter 0x91/role 2 -> producer 0x91 -> transition 0x91
-> queue/store 0x91 -> setter 0x91/role 6
-> producer 0x91 -> transition 0x91
```

The queue provenance also matched target exactly: LR `0x003ae068`, CTR
`0x0057c4b0`, key `0x811c9dc5`, flag `1`. Native never hit peer-leave
`0x00335754`. Target Run415 instead installed/promoted `0x48` in the first
role-2 path, then the same event-record path queued/set role 6 to source
ordinal `0x91`; it skipped the second producer, emitted peer leave, and closed.

Static inspection of producer poll `0x00354144` explains the split. It reads
the selected ordinal, resolves its local status, and reaches producer
`0x00354240` only through the ready/status-3 branch. Native's later `0x91`
matches its resolved/current activity and produces again. In the target run,
resolver/current is `0x48` while role 6 reinstalls untouched launch-source
`0x91`; that source ordinal is not the ready target, so the second producer is
not reached. Immediately after kind `0x20`, native continues with another
kind `0x11`; target sends heartbeat `0x25`, peer leave `0x0e`, and closes.

This restores the earlier pre-membership selector conclusion with a concrete
runtime sink. The D1 subtype-4 response is target-free, while the request/local
launch intent already contains Mars. Later global and membership projection
can carry Oasis through target current, but cannot make the later event-record
role path forget the client's sacrificial selection. Do not change the normal
helper/state-6 prefix or add another late authority field. The next server-only
direction is a server-owned join/current-group/target-group launch that supplies
the activity without a local Director selection; first re-audit retained
captures for such a path before synthesizing one.

### Post-run-416 capture/static re-audit and Run417 preregistration

The complete retained-capture index still has no launch that begins with an
orbiting client being told to join a remote fireteam/current group. The
peerful Tower and remote-authority world captures all begin after this client
has already made a local activity choice. Their successful kind-`0x04`
`join_result` rows therefore do not supply the missing pre-selector trigger.

A fresh aggregate parser checked all 22
`captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl` files. It found exactly
75 client kind-`0x03` requests and 75 server kind-`0x04` results. There were
zero unsolicited results, zero unmatched counts, and all 75 results began with
the exact 234-byte echo of their request. Every request also had an earlier
client subtype-4 activity selection in the capture timeline. Later
auxiliary/world joins sometimes reused a selector emitted tens or hundreds of
seconds earlier, which is expected for multiple sessions of the same locally
chosen launch; none supplies an orbit-to-remote-group initiation example.

Static inspection rules out an unsolicited kind-`0x04` experiment.
`SendSelectedAccountJoinRequest` at `0x002742dc` has exactly one direct caller,
`0x00338f80`, in activity-slot state-5 handler `0x003388b8`. The handler only
builds and sends the correlated join request after the transition controller
has reached one of modes 6 through 9 and resolved the local activity/session
object. The result consumer at `0x00270e4c` requires that outstanding request
snapshot. Pushing a result earlier cannot initiate a join; pushing it later
cannot erase the local Mars intent already materialized by the Director path.

Run417 is a read-only event-ingress trace, not a payload variant. It repeats
Run415's exact target v59/v41 server configuration, destination POST,
deterministic serialized Exclusion Zone route, one-start/one-Launch/no-retry
contract, target lifecycle watcher, and cleanup. It changes only the passive
trace set to:

```text
0057c4b0,003adf8c,003adfe0,003ae064,00338f80,
0036ebf8,00352294,00354240,00333764,0035097c,00335754
```

At adapter `0x0057c4b0`, wrapper `r5` points to the incoming 0x14-byte event
record and wrapper `r6` points to the destination record. At inner entry
`0x003adf8c`, those are `r4` and `r5`; `0x003adfe0` is the state-0 copy path,
and `0x003ae064` is the state-1 queue call. Prearmed trace-memory rules capture
at least 0x20 bytes from each incoming/destination pointer. The same global
ring includes the join sender, target runtime/setter/producer/transition,
queue writer, and peer-leave sites. Interpret trace tuples as
`hit,pc,thread_id,LR,CTR,<registers...>`.

Valid target setup still requires the direct Run415 gates: request prefix with
`0x30` sixth or seventh, five target globals, membership rewrite counts 2/1
at the exact offsets, target runtime and first `0x48`/role-2 setter, equality,
bit `0x80`, resolver ready/current, first producer, trace integrity, healthy
processes, and the expected terminal observation. Outcome A is the leading
prediction: an incoming record already containing ordinal `0x91`, key
`0x811c9dc5`, and flag 1 is installed before target runtime/current, proving
that the later role-6 value is prebuilt local launch intent. Outcome B is that
the first relevant incoming record is target-shaped (`0x48`) but the
destination or later queue remains `0x91`, locating a stale-record merge bug.
Outcome C is that `0x91` first arrives only after target state from a distinct
callback, making that callback/producer a possible server-influenceable
boundary for the next static xref. Missing pointer captures, lifecycle gates,
sentinels, or card/Launch integrity make the run invalid; they are not evidence
for any outcome. No client write, breakpoint, response change, timeout change,
or reactive input is permitted.

### Run 417: useful record contents, invalid first-ingress ordering

Run417 is preserved at
`.d1/runlogs/oasis-event-ingress-provenance-v59-v41-20260820-417/`.
It completed exactly one custom-RPCS3 start and one Launch through the
serialized deterministic route, reached target current `0x48`, observed the
expected peer leave and `lobster`, and cleaned up RPCS3, both servers,
listeners, and the SQLite WAL. The compact run is 7.5 MiB. Its formal result
is `INVALID`, not A, B, or C.

The trace did recover concrete record contents. All 512 retained wrapper and
inner incoming records were state `2`, flag `1`, ordinal `0x91`, key
`0x811c9dc5`. The one-shot copy branch at `0x003adfe0` saw that same incoming
record and a destination-before-write record with state `0`, flag `0`,
ordinal `0xffffffff`, and key `0x811c9dc5`. The later queue call at
`0x003ae064` saw destination state `1`, flag `1`, ordinal `0x91`, key
`0x811c9dc5`. No retained incoming record contained `0x48`.

That content cannot be promoted to a chronology claim because the two hot
per-frame PCs, `0x0057c4b0` and `0x003adf8c`, each fired 560 times. Their
per-PC histories retained only 512 hits, and their alternating hits filled
the 128-entry global ring, overwriting target runtime and the first target
setter. Transition-time and final filtered dumps also timed out. The retained
suffix orders many Mars-shaped ingress polls before the target producer and
the state-1 queue afterward, but does not prove when the first Mars-shaped
record was installed relative to target creation.

The validity audit also incorrectly revived a stale request-position rule and
failed when `0x30` appeared fourth. Runs411/412 had already established that
the exact sixth/seventh position is not a prospective semantic gate when the
direct target rows, membership rewrite, setter, resolver, producer, runtime,
and terminal observations all pass. Preserve the request sequence as evidence,
but do not invalidate the next chronology experiment solely on `0x30`'s exact
position.

### Post-run-417 minimal first-installation preregistration

The next run repeats the exact unchanged Run417 server payload and deterministic
route. It changes only passive instrumentation. Omit hot adapter/inner entries
`0x0057c4b0` and `0x003adf8c`; the source has fixed global/per-PC capacities
of 128/512, and those entries add no chronology once the one-shot state-0 copy
branch is captured. Prearm exactly:

```text
003adfe0,003ae064,00338f80,0036ebf8,00352294,
00354240,00333764,0035097c,00335754
```

At `0x003adfe0`, capture 0x20 bytes from incoming `r4` and destination `r30`.
At `0x003ae064`, capture 0x20 bytes from destination `r30`. The complete
global ring must contain every counted hit; any wrap, missing memory capture,
filtered-dump timeout, or failed direct target lifecycle gate makes the run
invalid. The exact position of request `0x30` is observational only.

Outcome A, the leading prediction, is that the one-shot copy installs an
incoming Mars-shaped record (`0x91`/`0x811c9dc5`/flag 1) before target runtime
and the first `0x48`/role-2 setter. This proves that the later role-6 value was
prebuilt local launch intent. Its incoming state byte may be `2`; Run417 proves
that requiring state `1` was an incorrect preregistration detail because the
copy branch advances destination state independently. Outcome B is a first
copy input or destination that is target-shaped `0x48` before a later
Mars-shaped queue, locating a stale merge/overwrite boundary. Outcome C is the
first Mars-shaped copy only after target runtime/setter, locating a later
callback that may still be server-influenceable. No payload, timeout, client,
or input behavior changes are permitted.

### Run 418: valid first-installation ordering proves prebuilt Mars intent

Run418 is preserved at
`.d1/runlogs/oasis-event-first-install-minimal-v59-v41-20260820-418/`.
It is strict-valid preregistered Outcome A. The unchanged v59/v41 target
configuration completed one custom-RPCS3 start, one serialized deterministic
route, and one Launch with no retry. All direct gates passed: five exact target
rows, membership rewrite counts `2,1` at the expected wire offsets,
`+0x490=0x48` equality and bit `0x80`, runtime `patrol_plains_com01`, first
setter `0x48`/role 2, resolver events `[1,5,1,2,3,4]` and current `0x48`, one
target producer, peer leave, `lobster`, runtime health, and exact cleanup.

The minimal instrumentation solved Run417's retention failure. Prelaunch had
three transition sentinels. Terminal counts and returned global hits were both
13, so the ring was complete and unwrapped. The ordered new portion was:

```text
00338f80 join sender
003adfe0 one-shot event copy
0036ebf8 target runtime
00352294 setter 0x48 / role 2
00354240 producer 0x48
00333764 transition 0x48
003ae064 queue call 0x91
0035097c pending writer 0x91
00352294 setter 0x91 / role 6
00335754 peer leave
```

At the copy, incoming `r4` decoded as state `2`, flag `1`, ordinal `0x91`,
key `0x811c9dc5`; destination-before-write `r30` was state `0`, flag `0`,
ordinal `0xffffffff`, key `0x811c9dc5`. The later queue destination was state
`1`, flag `1`, ordinal `0x91`, key `0x811c9dc5`. Thus the client installs the
Mars-shaped launch event after it originates the correlated join request but
before the server-projected Oasis runtime or first target setter exists. The
later role-6 `0x91` is delayed consumption of prebuilt local intent, not a
late server-row decode error or target-to-source merge.

The activity connection closed 0.462 seconds after target current and the +5
frame showed `lobster`, matching Runs413/415. Evidence is 3.71 MiB, the SQLite
WAL is zero, and RPCS3/servers/listeners were clear after cleanup.

One artifact-only orchestration mistake did not affect the live result. A
cloned navigation wrapper initially retained Run417's relative artifact path;
the Run418 scripts still executed once, serially, for 120.518, 63.989, and
19.176 seconds, but initially wrote their short logs/metadata into Run417.
The agent copied the Run418 evidence into the correct directory and restored
Run417's audited metadata. Run417's three short navigation logs and prestart
free-disk report are marked as replaced; its live trace/server/watcher/
screenshot evidence is unchanged. Future wrappers must accept the run
directory as an explicit argument and fail if any resolved output path is
outside it.

The next boundary is earlier than the copy. Identify the author/constructor of
the incoming record supplied to `0x003adfe0` and determine whether any field is
derived from server-owned group/current-activity state before the join sender.
Do not add another late global/membership projection: Run418 proves those rows
arrive after local source intent has already been materialized.

### 2026-08-20 static addendum: source-record constructor identified

Read-only analysis of the unbooted baseline ELF locates the Run418 copy input
at `activity_client+0x5080`; the destination passed to the adapter is
`activity_client+0x20`. At `0x001da20c..0x001da22c`, the activity client passes
source `+0x5080` and destination `+0x20` through provider vtable slot `+0x84`,
whose OPD resolves to `0x0057c4b0` and then the one-shot copy branch.

The source is built by the constructor beginning at `0x00392f60`. At
`0x003930b0` it calls `0x00733454(0)`. The low 16 bits of that result select a
`0x2930`-stride entry; entry field `+0x262c` is resolved through the resource
manager. At `0x00393174`, the resulting object is passed as `r3` and
`activity_client+0x5080` as `r4` to `0x0038d068`. The builder zeroes 0x30
bytes, installs the default `0x811c9dc5`/`-1` fields, resolves object handles,
and writes the live record fields. Its only direct call is this constructor
site. The completed source accessor at `0x003931fc` has one reader at
`0x008129a8`; no independent late writer was found.

This replaces the broad "find the record author" task with a bounded live
question. The next passive trace should order join sender, slot result
`0x003930b4`, selected entry handle `0x00393110`, builder call/source object
`0x00393174`, builder return/completed record `0x00393178`, target runtime, and
first target setter. Capturing the source object's first 0xb0 bytes and the
48-byte destination before/after the builder should reveal which local
resource supplies Mars ordinal `0x91` and whether its selector is potentially
replaceable by an earlier server-owned group/current-activity transition.

### Run 419 preregistration: constructor input and builder output

Run419 changes only passive trace points from strict-valid Run418. It retains
the exact v59/v41 Oasis target, Mars Exclusion Zone carrier, payloads,
destination POST, deterministic serialized navigation, and one-start/
one-Launch/no-retry contract. The global ring will include the join sender,
slot result `0x003930b4`, entry pointer/handle sites `0x00393110/0x00393114`,
builder call/return `0x00393174/0x00393178`, one-shot copy, target runtime,
setter, producer/transition, later queue/writer, and peer leave. It must remain
complete and unwrapped.

Leading Outcome A is that the builder executes after the join sender but
before target runtime, resolves a stable local entry/resource, and its return
record is already Mars-shaped (`0x91`) before any target `0x48` setter.
Outcome B is a target-shaped builder result followed by a Mars-shaped copy,
which would locate an overwrite between builder and adapter. Outcome C is
constructor materialization only after target runtime, contradicting the
current static ordering model. Missing memory, wrong card, ring wrap, lifecycle
failure, path contamination, retry, or extra Launch makes the run invalid.

### Run 419: constructor trace rejected before Launch

Run419 is preserved at
`.d1/runlogs/oasis-constructor-input-provenance-v59-v41-20260820-419/`.
It is instrumentation-invalid and was correctly stopped before Launch. The
exact custom RPCS3/boot ELF/server hashes, fresh Run419 directory and sentinel,
six memory rules, serialized deterministic navigation, and visual Exclusion
Zone card gate all passed. There was one RPCS3 start, zero Launches, zero
retries, and exact cleanup of RPCS3, both servers, listeners, and the WAL.

The preregistered assumption that the constructor sites were cold was false.
Before Launch, `0x003930b4` and `0x00393178` each fired 2,908 times, with 5,819
total trace hits. Only the fixed 128-entry global-ring suffix remained. The
retained builder outputs were the same default-shaped record beginning
`000000000000000000000000ffffffff811c9dc5ffffffff`, but the overwritten
history makes that suffix non-causal. No target lifecycle or A/B/C outcome was
entered. Evidence is 9,081,752 bytes; it exceeded the compact target because
the preserved raw RPCS3 log alone was 5.08 MiB.

This retires process-start tracing of the activity-client constructor. Future
work must either arm/clear after deterministic navigation or use a colder
upstream writer. The prelaunch completeness gate remains mandatory.

### 2026-08-20 static addendum: cold investment-selection writer

Read-only analysis of baseline `EBOOT.1.24.elf` identifies the colder upstream
path. Generic investment-state delta dispatcher `0x0048024c` calls
`0x0047f8b8` for group 4/variant 1. That handler compares old/new objects,
watches the selected-row handle at `+0x29a0`, and enters the decisive branch
only when activation byte `+0x29b8` changes from zero to nonzero. It resolves
the selected investment row, validates type key `0x811c9dc5`, and constructs a
0x34-byte activity descriptor from the resolved row and its definition.

At `0x004801b8` the handler gets the manager named
`investment_activity_selection_manager`; at `0x004801c0` it calls
`0x0048269c` to copy the complete descriptor into that manager. The manager is
not UI-only: world-controller path `0x0037062c` gets it at `0x003706bc` and at
`0x003706c0` passes it to the annotated
`CopyCurrentActivityIdentifierToDesiredGoalEntry` (`0x0035a21c`) before the
initial world transition. This is the first concrete path linking an
investment-state selection edge to desired world activity.

The exact transport origin of dispatcher group 4/variant 1 is not yet proven.
Because the handler consumes investment-state deltas and runs before the late
global-activity projection, it is a strong candidate for an earlier server-fed
state object that the current Mars replay leaves carrier-shaped. That claim
must be grounded by runtime ordering and then mapped back to a BAP row; it is
not yet permission to rewrite an arbitrary capture offset.

### Run 420 preregistration: selection-manager writer and consumer

Run420 will repeat Run418's unchanged target server configuration and
deterministic Exclusion Zone carrier route, changing only passive trace points.
It will omit both hot Run419 constructor sites and trace the cold manager writer
`0x004801c0`, manager consumer `0x003706c0`, Run418's join/copy boundary, and
the target lifecycle/queue/peer-leave sentinels in one complete global ring.
It will capture the 0x34-byte incoming descriptor at `0x004801c0:r4`, the
manager before-copy at `r3`, the consumed descriptor at `0x003706c0:r3`, and
the one-shot event input/destination at `0x003adfe0`.

Leading Outcome A is that a Mars/Exclusion descriptor is installed and consumed
before the join sender and the Mars-shaped one-shot event. This would tie the
stale `0x91` path to early investment selection and make dispatcher group
4/variant 1 the next wire provenance target. Outcome B is a target/Oasis
descriptor consumed before a Mars-shaped event, separating this manager from
the per-participant `+0x262c` resource path. Outcome C is no retained writer
but a Mars manager consumer, indicating an earlier alternate writer. Any
prelaunch/terminal wrap, missing capture, wrong card, lifecycle failure, extra
input/start/Launch, or path contamination makes the run invalid.
## 2026-08-20 Addendum: Run420 Eliminates The Selection-Manager Candidate

Run420 is preserved at
`.d1/runlogs/oasis-investment-selection-manager-v59-v41-20260820-420/`.
It reused the strict-valid Run418 v59/v41 Oasis target configuration and the
same deterministic, serialized Exclusion Zone trigger. RPCS3 used the custom
binary and exact marker-free signed-manifest ELF recorded in
`notes/rpcs3-subagent.txt`. The passive tracepoints were armed before boot and
were not cleared during navigation.

The direct target lifecycle was independently strict-valid: exact card and one
Launch, five target rows, membership projections `2/1`, target runtime,
role-2 setter/producer/transition, resolver sequence `1,5,1,2,3,4` to current
`0x48`, the later Mars-shaped event/role-6 path, peer leave, and `lobster` all
occurred in a complete unwrapped ring. The investment-selection-manager writer
`0x004801c0` and world consumer `0x003706c0` both had zero hits. The formal
classification is `INVALID_MISSING_SELECTION_MANAGER_CAPTURE` for its
preregistered A/B/C descriptor comparison, but the zero counts are still a
valid elimination result because known-positive sentinels fired throughout the
whole prearmed process window. They do not mean the manager was populated
before tracing; this particular manager path did not participate in the
sacrificial Mars launch.

Static re-audit corrected the associated layout interpretation. In the broad
`0xeb4b8439` selected-character/activity object, the 20 u64 runtime/equipment
keys occupy `+0x2900..+0x299f`. Offset `+0x29a0` is the first short in the
following activity-preparation tuple (`root.0.6.0`), and `+0x29b8` is its
activation/presence state. Decoding Run220's exact main-BAP trace confirms that
`patrol-plains-oasis-mars-prep` changed that tuple from native Mars Activity
node/root `193/15` to Plains `92/8`. The prior negative cannot be explained by
a distinct unrewritten local short at the same address.

The active upstream candidate is now the per-character entry used by the
proven event builder. The entry has stride `0x2930`; merge function
`0x00725430` reads its resource handle at `+0x262c` (`0x007257d4`). When that
handle is present, it resolves the object and calls the specialized updater at
`0x00725810 -> 0x0038cd3c`. Activity-client constructor `0x00392f60` later
resolves the same `+0x262c` handle and passes the object to builder
`0x0038d068`, which materializes the `activity_client+0x5080` record copied by
Run418. The next matched experiment is therefore exact native Mars
preparation versus `patrol-plains-oasis-mars-prep`, tracing the activation edge,
`+0x262c` resource ingestion, and the later one-shot event. The hot
constructor/builder sites from invalid Run419 must remain excluded.

### Run 421: invalid prelaunch watcher ordering

Run421A is preserved at
`.d1/runlogs/oasis-event-resource-nativeprep-v59-v41-20260820-421a/`.
It used the exact custom RPCS3, signed-manifest ELF, v59/v41 servers, prearmed
13-PC trace, and serialized title-to-character-select, character-select-to-
orbit, and orbit-to-Exclusion-Zone-card scripts. The card route completed, but
the autonomous watcher then rejected a missing activity-server log before it
ran the separate Launch script. That precondition was backwards: the activity
BAP connection and its log are not expected to exist until after Launch.

The formal result is `INVALID_PRELAUNCH_WATCHER_ORDERING`, with zero Launches,
an empty activity BAP trace, no terminal target lifecycle, and no A/B/C
resource-ingestion result. Run421B was correctly withheld and is recorded as
`NOT_RUN_A_INVALID`. The prelaunch main-BAP rows do not contain the required
native `193/15` launch-preparation row, so their other broad-row tuples are not
a substitute comparator. RPCS3, PINE, both servers, all target listeners, and
the SQLite WAL were clean after teardown.

Future paired runs must keep card verification and passive-ring completeness
as prelaunch gates, but activity-log existence is only a post-Launch
condition. The watcher must be armed immediately before Launch in the same
autonomous batch, tolerate a missing or empty activity log until its
post-Launch deadline, and use fresh evidence directories rather than retrying
or overwriting Run421.

### Static addendum: whole-entry copy remains an indirect boundary

Read-only Ghidra review confirms `0x00e9152c` is a generated whole-object copy
for the same broad `0x2930`-byte entry. The instruction at `0x00e920a0` copies
source `+0x262c` into the destination, alongside the neighboring resource
handles. Ghidra found no direct code reference and no raw big-endian address
word for either the function entry or exact store, so this copy is likely
reached through an indirect/generated callback and does not yet provide a
statically identified caller. It remains a fallback live boundary if the
matched `0x00725810 -> 0x0038cd3c` resource-ingestion trace is absent or
Mars-equivalent.

## 2026-08-20 Addendum: Run422 Proves The Final Preparation Rewrite Is Late

The corrected matched pair is preserved at:

- `.d1/runlogs/oasis-event-resource-nativeprep-v59-v41-20260820-422a/`
- `.d1/runlogs/oasis-event-resource-oasisprep-v59-v41-20260820-422b/`

Both runs used the exact custom RPCS3, signed-manifest boot ELF, v59 legacy
server, v41 v2 server, deterministic serialized Exclusion Zone route, one
Launch, pre-boot passive trace, and exact teardown recorded in
`notes/rpcs3-subagent.txt`. Run422A is `VALID_MATCHED_CONTROL`; Run422B is
`VALID_MATCHED_EXPERIMENT`. Both terminal rings retained all 15 hits without
wrapping, reached target resolver current `0x48`, disconnected about half a
second later, and rendered `lobster`. All RPCS3/server processes, listeners,
and SQLite WAL state were clean afterward.

The wire mutation worked exactly as implemented. A's final selected-character
preparation row decoded as Activity node/root `193/15`; B's decoded as `92/8`.
The broad context-536 rows differed only at bit indices
`15,18,19,20,22,100,101,102`, which are confined to the activity/root fields.
The v2 log recorded two separate one-row rewrites, corresponding to compact
context 535 and broad context 536.

The runtime boundary did not change. A and B captured byte-identical
`0x0048007c` activation records, first `190/12` and then `192/13`; neither
added a post-Launch `193/15` or target `92/8` activation. The event-copy input
and destination were also byte-identical and remained Mars ordinal `0x91`.
The selection-manager writer `0x004801c0` and the resource-ingestion candidates
`0x00725810`/`0x0038cd3c` were zero in both complete whole-process traces.
This selects preregistered Outcome C: the final target wire tuple is real, but
it does not drive the activation/event boundary.

A precise scan for the 97-bit activity/root tuple across the native main trace
locates the actual provenance:

- context 223, frame order 280: `190/12`;
- context 477, frame order 532: another `190/12` copy;
- context 492, frame order 547: `192/13`;
- context 498, frame order 553: another `192/13` copy;
- context 536, frame order 645: final `193/15`.

Contexts 223 through 498 arrive in the initial main-session burst around
`1787299136.30..36`; context 536 arrives around `1787299247.15`, roughly 111
seconds later and after Launch. Static review of `0x0047f8b8` agrees with the
trace: `0x0048007c` is reached only after the old row has activation byte
`+0x29b8 == 0` and the new row has it nonzero. The existing override rewrites
only the final `193/15` compact/broad preparation fixtures, after those earlier
activation edges have already established native Mars intent.

The next bounded server-only experiment will add an explicit projection for
the later early activation source `192/13 -> 92/8` while retaining final
`193/15 -> 92/8` coherence. It will first prove the exact early emitted row,
then classify the runtime result:

- Outcome A: target `92/8` reaches `0x0048007c` and the manager/resource/event
  path becomes target-shaped;
- Outcome B: target activation occurs but the writer/resource/event remains
  inactive or Mars-shaped, locating a later validation/ownership boundary;
- Outcome C: the early wire row changes but activation remains native-shaped,
  proving this is still not the consumed source row.

Missing row proof, a wrapped ring, wrong card, incomplete lifecycle, extra
input/start/Launch, or cleanup failure is invalid rather than an outcome.

### Run423 implementation and preregistration

V2 now accepts the explicit authority mode
`patrol-plains-oasis-mars-activation`. In the Mars progression catch-up path it
matches only broad selected-character rows with exact source Activity/root
`192/13`, rewriting them to Plains `92/8`. The existing final Mars preparation
predicate also recognizes the new mode, so compact/broad `193/15 -> 92/8`
coherence is retained. The server logs fixture name, captured frame order,
context, source/target tuple, and rewrite count for every early match.

Tests prove that the early matcher changes exactly captured frame orders
36943/37045 at contexts 492/498, leaves every other one of the 526 catch-up
fixtures unchanged, and still changes exactly the final compact+broad
preparation rows. `go test ./v2/...` passes. The distinct live-test binary is
`.d1/bin/d1-v2-server-oasis-v42`, SHA-256
`e73ec4e806f0b3ab6943ec5d521704aa3252bd261d771c8955180f49bd27f752`.

Run423 will be a single fresh experimental run compared with frozen strict-
valid Run422B. It keeps the exact v59 legacy server, custom RPCS3, boot ELF,
Exclusion Zone route, deterministic scripts, trace timing, one Launch, and
cleanup contract. The semantic server delta is replacing the old final-only
override with the tested early+final mode. Its A/B/C outcomes and validity
gates are recorded in `notes/rpcs3-subagent.txt` before the run.

## 2026-08-20 Addendum: Run423 Reaches The Target Activation Edge

Run423 is preserved at
`.d1/runlogs/oasis-event-earlyactivation-v59-v42-20260820-423/`. It is
`VALID_RUN423_EXPERIMENT` and selects preregistered Outcome B. All exact
identity, path, deterministic input, visual card, one-start/one-Launch,
wire-proof, target lifecycle, trace-prefix, runtime-health, and cleanup gates
passed. The terminal ring retained all 15 hits without wrapping. The target
again reached resolver current `0x48`, disconnected, and rendered `lobster`;
rendering was an outcome rather than a validity condition.

The new server projection behaved exactly as tested. Main-BAP contexts 492 and
498 independently decoded as Activity/root `92/8`, and v2 emitted exactly two
`rows=1` provenance logs naming captured frame orders 36943 and 37045. Final
compact context 535 and broad context 536 also retained the existing target
preparation rewrite; context 536 decoded `92/8`.

The runtime activation changed decisively. Frozen Run422B captured
`[190/12,192/13]`; Run423 captured `[190/12,92/8]`. The first capture was
byte-identical, while the second carried the same surrounding native row bytes
with only the intended Activity/root identity changed. No activation was added
at Launch. Thus contexts 492/498 are the actual consumed source of the second
pre-Launch activation edge, and that edge is server-driven.

The downstream event did not change. `0x004801c0` remained a complete
whole-process zero, while `0x003adfe0` source and destination were byte-identical
to Run422B at state 2, flag 1, Mars ordinal `0x91`, and key `0x811c9dc5`.
The later target role-2 setter/producer/current path and Mars role-6/leave path
also retained the established order. Early activation is therefore necessary
progress but is not itself the event owner.

Read-only disassembly of `0x0048007c..0x004801c0` defines the next diagnostic.
After the activation gate the handler resolves the incoming short's definition
and requires type key `0x811c9dc5` (`0x004800c8` success), a local activity
object (`0x004800d0`), an available active table (`0x004800e4`), equality
between that table's active short and the incoming short (`0x00480100`), a
nonzero definition member offset (`0x00480110`), and optional subsystem
membership (`0x0048014c`) before reaching manager lookup/write
`0x004801b8/0x004801c0`. Run424 will keep Run423's server state unchanged and
passively compare these checkpoints for its native `190/12` and target `92/8`
activation calls. Its preregistration is in `notes/rpcs3-subagent.txt`.

## 2026-08-20 Addendum: Run424 Is Strictly Invalid And Exposes The Correct Control

Run424 is preserved at
`.d1/runlogs/oasis-activation-gates-v59-v42-20260820-424/`. The delegated run
used the exact custom RPCS3, signed-manifest ELF, v59/v42 servers, four
serialized deterministic scripts, one Launch, pre-boot trace, and exact
teardown. Exact early contexts 492/498 and final context 536 decoded `92/8`;
the target lifecycle reached resolver current `0x48`, the later event remained
Mars `0x91`, the complete rings were unwrapped (13/13 prelaunch and 23/23
terminal), and manager writer `0x004801c0` remained zero.

The run is nevertheless `INVALID_RUN424_DIRECT_GATE_MISMATCH`, with no formal
A/B/C result. Frozen Run423 emitted five target kind-`0x01` rows and both
membership projection counts `2,1`; Run424 emitted four target rows and only
count `1`. Its request sequence substituted a 24-byte kind-`0x15` request for
Run423's 12-byte kind-`0x15`, kind-`0x24`, 13-byte kind-`0x15` primary-host
membership sequence. The strict direct-run parity gate therefore failed and
the run was not retried.

The passive checkpoint evidence is still exact and temporally earlier than
that divergence. Both pre-Launch activations followed
`0x0048007c -> 0x004800c8 -> 0x004800d0 -> 0x004800e4 -> 0x004801c4`.
They matched definition type `0x811c9dc5`, had a local object and available
table, then exited before equality-success PC `0x00480100`; neither reached
the writer. The captured inputs were bootstrap `190/12` and target `92/8`.
These hits occurred in the main-session prelaunch phase roughly two and a half
minutes before the activity connection and its differing membership sequence,
so the later mismatch cannot have caused the checkpoint result.

Re-evaluating frozen Run422/423 reveals that the preregistration compared the
wrong semantic edges. Target `92/8` replaces the second native carrier edge
`192/13`; the first `190/12` edge is unchanged bootstrap state. Both Run424
calls also used the same local object pointer at `0x004800e4`. Disassembly
shows the handler then calls `0x01048074`, which returns `r31+0xd8`, reads a
signed short at member `+2`, and compares it with incoming `r30`. A local short
still equal to carrier `192` would reject both observed `190` and `92`, exactly
as Run424 did, while accepting the unmeasured native `192` edge. Run424 cannot
eliminate this handler as the target-specific split.

### Run425 preregistration

Run425 will be a prelaunch-only native control, not another full load. It will
use the same v59/v42 binaries and arguments as Run424 except v2 mode
`patrol-plains-oasis-mars-prep`, preserving native contexts 492/498 at
`192/13`. The delegated agent will use the first three deterministic scripts
once each to reach and visually verify the Exclusion Zone card, without
pressing Launch or opening an activity connection. The trace will retain the
post-activation checkpoints, add return PC `0x004800ec`, and capture 16 bytes
at `r31+0xd8` on `0x004800e4` so the compared local short at member `+2` is
explicit.

Preregistered outcomes:

- A: native `192` reaches `0x00480100` or later while frozen target `92` did
  not, and the captured local short is `192`; the immediate blocker is a
  still-carrier-owned companion active-table short.
- B: native `192` exits before `0x00480100` as well; this equality handler does
  not distinguish the corresponding semantic edges.
- C: the captured local short/path contradicts both models; preserve the exact
  bytes and return state before selecting another source.

Wrong binaries, wrong card, rewritten early wire, missing `[190/12,192/13]`,
ring wrap, any Launch/activity connection, reactive input, retry/second
instance, or cleanup failure is invalid.

## 2026-08-20 Addendum: Run425 Eliminates The Prelaunch Selection Handler

Run425 is preserved at
`.d1/runlogs/oasis-activation-native-control-v59-v42-20260820-425/`. It is
`VALID_RUN425_PRELAUNCH_CONTROL` and selects preregistered Outcome C. The
delegated agent used the exact custom RPCS3, signed-manifest ELF, v59/v42
binaries, final-only Mars-prep control mode, and three deterministic scripts
once each in series. The native renderer screenshot verifies Exclusion Zone,
Meridian Bay, Mars, Story, and the Launch button. Launch actions and activity
BAP connections were both zero. Exact cleanup passed with no PINE/process/
listener residue and a zero-byte WAL.

Wire contexts 492/498 decoded native Activity/root `192/13`, with no early
target rewrite logs. The complete unwrapped 15/15 global ring contained the
exact activation pair `[190/12,192/13]` and three `0x00333764` sentinels. Both
native edges took the same path:

`0x0048007c -> 0x004800c8 -> 0x004800d0 -> 0x004800e4 -> 0x004800ec -> 0x004801c4`

Neither reached equality-success `0x00480100` or writer `0x004801c0`.
At each `0x004800e4`, the 16-byte `r31+0xd8` capture was
`0000ffffff0000000000000000000000`. Bytes `+2:+4` decode as signed `-1`.
The getter return at `0x004800ec` pointed to the same `0x30657198` address and
captured byte-identical data. The hypothesis that the local member remained
carrier short `192` is false.

This resolves the Run424 comparison problem without another full load. Native
carrier `192` itself is rejected by this equality test while native Mars still
later constructs and copies ordinal `0x91`. The investment-state activation
handler is therefore not the author of native launch intent in this phase.
Its input can be changed server-side, but its inline active member is unset and
its manager writer remains inactive.

The current blocker is again the independent event-source path. The durable
source record lives at `activity_client+0x5080` and is later copied to
`activity_client+0x20` at `0x003adfe0`. The Run419 interpretation that directly
linked this runtime record to a hot constructor/builder is corrected in the
next addendum. The next work should establish its exact producer before adding
another server rewrite to the now-eliminated selection-manager chain.

## 2026-08-20 Addendum: Run419 Shared-Return Correction And Run426 Preregistration

Read-only disassembly corrects two earlier claims. Activity-client core
constructor `0x001d9f34` initializes the large object containing
`+0x5080/+0x50b0`; `0x00392f60` is not that constructor. It is a repeated
producer/update over the object at global pointer `0x01adbdf4`. Each call
clears the 48-byte `+0x5080` record and calls `0x00733454(0)`. If the returned
slot is `-1`, control branches from `0x003930f0` directly to shared return site
`0x00393178`. If a slot exists, the function indexes a `0x2930`-stride entry,
resolves its `+0x262c` resource handle, and calls `0x0038d068` at actual call
site `0x00393174`. Unique tail `0x0038d3f0` sees the completed output.

Therefore Run419's 2,908 pre-Launch hits at `0x003930b4` and `0x00393178`
measured the repeated slot check/no-slot return, not 2,908 builder calls. The
actual call `0x00393174` had zero pre-Launch hits. Run419 remains invalid for
chronology, but it does not establish that the guarded builder is hot. The
prior comparison between a Run419 object address and a Run418/423 event-source
address was also non-evidence because the addresses came from different
processes.

Run426 will reuse strict-valid Run423's exact v59/v42 commands and
`patrol-plains-oasis-mars-activation` mode, changing only passive trace PCs.
It will trace actual builder call `0x00393174`, unique builder tail
`0x0038d3f0`, one-shot copy `0x003adfe0`, join sender, and the minimal target
lifecycle. It will capture the builder's 0xb0-byte resource input, 48-byte
destination before/after the builder, and 48-byte copy source/destination.
The four deterministic scripts will run once each, serially, in one delegated
autonomous batch.

Preregistered outcomes are:

- A: builder destination `r4`, completed tail `r31`, and copy source `r4` are
  the same pointer; completed bytes are already Mars `0x91/0x811c9dc5` before
  the copy. This proves the exact local producer and moves the next boundary
  to slot accessor `0x00733454(0)` and its `+0x262c` resource.
- B: the builder runs, but its destination differs from the copy source. The
  apparent same-offset path belongs to another object.
- C: the one-shot copy occurs with no actual builder call. The producer link is
  false and the source writer remains elsewhere.

Wrong binaries/card/wire, any extra input or retry, missing memory captures,
or a wrapped ring is invalid. Validity is phase-local through the builder/copy;
a later activity membership variant cannot retroactively change pointer
identity. If the guarded call unexpectedly becomes hot, the autonomous batch
must preserve a rapid post-Launch dump rather than wait for another agent
decision.

## 2026-08-21 Addendum: Run426 Early Disconnect And Run427 Settling Control

Run426 is preserved under
`.d1/runlogs/oasis-builder-source-link-v59-v42-20260820-426/`. It used the
exact custom RPCS3, signed-manifest boot ELF, v59/v42 binaries and Run423
server arguments, target early-activation mode, prearmed 11-PC/five-memory
trace, four deterministic scripts once and serially, one RPCS3 start, one
Launch, and no reactive input or retry. The prelaunch card screenshot verifies
Exclusion Zone / Meridian Bay, Mars / Story / Launch. Contexts 492/498 decoded
target `92/8` with both expected `rows=1` provenance messages. Cleanup passed:
no RPCS3/PINE/server/listener residue and a zero-byte SQLite WAL.

The intended discriminator did not execute. The prelaunch ring was complete
and unwrapped at three known-positive `0x00333764` hits. The terminal ring was
also complete and unwrapped at four hits: those same three sentinels followed
by join sender `0x00338f80`. Actual builder call `0x00393174`, unique tail
`0x0038d3f0`, and one-shot copy `0x003adfe0` were all zero. The activity
connection received only request kind `0x03`; the replay sent response kinds
`0x04`, `0x05`, `0x00`, and `0x0b`, then the client disconnected roughly
1.44 seconds later and rendered `porpoise`. Because Outcome C requires a
one-shot copy without the builder, Run426 is `INVALID_RUN426` with no formal
outcome.

The exact commands and initial replay payload kinds match valid Run423, but
wall-clock comparison exposes a controlled timing difference. Run423 opened
the activity connection about 60 seconds after its card script finished and
128 seconds after the early activation rows. Run424 waited about 81 and 153
seconds respectively. Run426 waited only about 18 seconds after the card and
85 seconds after the early rows. The faster autonomous batch likely removed a
previously implicit client/server settling interval.

Run427 is preregistered as a timing control, not a semantic server change. It
will use Run426's exact binaries, commands, destination POST, trace PCs/memory
rules, card path, and A/B/C definitions. After the third deterministic script
and card verification, the autonomous batch will wait a fixed 90 seconds with
no polling or input, then run the same Launch script once and immediately
capture the rapid/terminal trace and cleanup. Progress beyond request `0x03`
and into the copy phase supports the settling hypothesis; another `0x03`-only
disconnect falsifies it and invalidates the run for A/B/C. In the latter case,
preserve and compare dynamic identity spans in response kind `0x0b` rather
than retrying.

Read-only static work during Run426 also identified the local-slot table's
remap path. `0x00733454(0)` reads signed word
`(*(0x01b294f0))+0xcc`. Function `0x0073367c` rewrites the paired `+0xcc`
entries and is called only at `0x007230b0` from function `0x00722b44`.
Handler case 1 at `0x00925128` reaches it after comparing two incoming
eight-byte identities with the opposite existing peers, making the operation
a manager/resource-index swap. This is useful upstream provenance if Run427
proves that the guarded builder owns the copied event, but it is not itself a
world destination setter.

## 2026-08-21 Addendum: Run427 Valid Outcome C

Run427 is preserved under
`.d1/runlogs/oasis-builder-source-link-settled-v59-v42-20260820-427/`. It is
`VALID_RUN427_EXPERIMENT`, formal Outcome C. All exact binary/hash, server
command, destination POST, target-wire, deterministic input, visual card,
trace environment, one-start/one-Launch, ring, protocol, and cleanup gates
passed. The Exclusion Zone / Meridian Bay, Mars / Story / Launch card was
visually verified. The terminal screenshot retained a black native loading
frame with the lower-right activity spinner; rendering was downstream of the
phase-local discriminator.

The single experimental delta from Run426 worked. After the third script and
card gates, the autonomous batch waited 90.005796 seconds with recorded zero
input and zero polling. The activity selected-account sequence then advanced
from opening `03,11,25,15,25,30` through kind `20` and terminal `0e`, rather
than disconnecting after `03`. This reaches the copy phase and supports the
settling hypothesis. Future full activity runs on this route need a fixed
post-card dwell of at least 90 seconds; time-critical Launch capture remains
batched immediately after that interval.

The complete unwrapped terminal ring retained 13/13 hits in order:

`00333764 x3 -> 00338f80 -> 003adfe0 -> 0036ebf8 -> 00352294 -> 00354240 -> 00333764 -> 003ae064 -> 0035097c -> 00352294 -> 00335754`

Actual guarded builder call `0x00393174` and unique builder tail `0x0038d3f0`
both had zero hits; one-shot copy `0x003adfe0` had exactly one. Its source
pointer `0x60245b00` held the exact 48-byte Mars record beginning
`020000000100000000000091811c9dc5`; decoded state/flag/ordinal/key were
`2/1/0x91/0x811c9dc5`. Destination-before pointer `0x60240aa0` held state 0,
flag 0, ordinal `-1`, and the same type key. This satisfies preregistered
Outcome C: the runtime copy occurs without the supposed builder. The result
falsifies `0x00392f60 -> 0x0038d068` as the author in this launch path and
returns the immediate task to other writers of `activity_client+0x5080`.

Exact cleanup passed: no RPCS3/PINE/server/listener residue, the two server
sessions were reaped, and the SQLite WAL was zero. The active headless marker
was moved to `/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260821-run427` as
part of the recorded baseline cleanup. No tracked code or notes were edited by
the delegated driver.

## Post-Run427 static audit and Run428 preregistration

The terminal source pointer is stable across more history than Run427 alone.
Extracting the `0x003adfe0` hit from Runs417, 418, 420, 422a, 422b, 423, 424,
and 427 produced `r4=0x60245b00` in every run. This spans v41/v42 activity
server binaries and multiple trace sets, so the next exact-identity run can
use the custom RPCS3 build's preboot persistent non-stopping memory trace at
that absolute range without a late debugger-installed stopping watchpoint.

Read-only constructor/xref work resolved the tentative `+0x5010` lead. Core
constructor `0x001d9f34` passes `core+0x68` to wrapper constructor
`0x002764bc`; it adds eight and calls `0x001da9fc`, so the exact `0x5038`
decoded `replicate_membership` object spans `core+0x70..core+0x50a8`.
Membership-local `+0x5010` is exactly source `core+0x5080`, initialized by
`0x001daa84 -> 0x00e2a344`. The global object used by
`0x00392f60 -> 0x0038d068` merely has a same-offset record and is already
eliminated by Run427's zero builder/tail counts.

The full kind-`0x0b` apply path explains why a corrected raw PPC store scan
found no normal direct four-field setter. Handler `0x00271494` copies the
persistent object, schema-applies the incoming delta, commits the complete
`0x5038` bytes at `0x00271598 -> 0x002765d4`, and calls activity-client bridge
`0x0012f474`. `0x003adfe0` later copies the tail event to `core+0x20` without
mutating the source. Same-offset accesses around `0x001e0d8c` still belong to
a different manager. This changes the upstream model from an unknown gap
writer to a concrete server-authored `replicate_membership` tail field.

Run428 will preserve Run427's exact v59/v42 commands, destination POST,
`patrol-plains-oasis-mars-activation` projection, four serialized scripts,
verified Exclusion Zone card, and fixed >=90-second no-input/no-polling dwell.
The only diagnostic delta is preboot
`RPCS3_D1_MEMTRACE=60245b00:20` plus sparse passive checkpoints
`001d9f34,00333764,00338f80,003adfe0,0036ebf8,00352294,00354240,
003ae064,0035097c,00335754`. Adapter source/destination captures remain at
`003adfe0`. One autonomous batch will dump trace+memtrace after each of the
first three scripts, after the quiet dwell, rapidly after Launch, and at
terminal, without clearing rings.

The falsifiable prediction is that the source changes before the terminal
copy and the first observed change localizes to initialization/title (A),
orbit/card navigation (B), or the post-card launch interval at join/copy (C).
The memtrace PC is only the first checkpoint after a change, never proof of
the writing instruction. A Mars-shaped terminal source with zero recorded
changes is inconclusive because prearm could have baselined after population.
Missing prearm proof, ring reset/wrap, wrong wire/card/binary, copy absence,
terminal `r4 != 0x60245b00`, shortened dwell, extra input/start/Launch, or
cleanup failure is invalid.

## 2026-08-21 Addendum: Exact Membership Tail Wire Leaf

Static schema decoding completed while delegated Run428 was in flight. The
source is `replicate_membership.root.3.2`: decoded object offset `+0x5010`,
handle `0x80800bf9`, native stride `0x10`. Its 53 wire bits decode to a 3-bit
biased state, 8-bit flag, 10-bit biased ordinal, and 32-bit key. The valid Mars
runtime tuple `2/1/0x91/0x811c9dc5` corresponds to exact bit string
`01100000001001001001010000001000111001001110111000101`.

An offline scan of tracked connection-20 capture
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl` found that
exact pattern once in four kind-`0x0b` bodies: capture contexts `3`, `16`,
`19`, and `29`, at body-length/bit-offset pairs `7297/58189`, `1704/13554`,
`1680/13381`, and `1713/13642`. Run427 actually sent the first three carrier
rows at replay contexts `3`, `19`, and `22`; its activity log marks all three
`selected_account_rewritten=true`. The existing rewrite changed a separate
secondary membership identity but left this tail ordinal at Mars `0x91`.

This converts the next hypothesis from a broad membership rewrite into an
exact typed-leaf projection. Preserve state `2`, flag `1`, and empty key
`0x811c9dc5`, change only ordinal `0x91 -> 0x48` in the exact 53-bit source
tuple, require strict occurrence counts, and verify the result offline before
another live run. Run428 remains unchanged because its purpose is to establish
when the already-proven Mars tuple first appears in native state.

## 2026-08-21 Addendum: Run428 Valid Outcome C

Delegated Run428 is preserved at
`.d1/runlogs/oasis-core-event-memtrace-v59-v42-20260820-428/` and independently
audited as `VALID_RUN428_EXPERIMENT`, formal Outcome C. The exact custom RPCS3,
boot ELF, v59/v42 servers, destination POST, contexts `492/498 = 92/8`,
deterministic scripts, verified Exclusion Zone card, one Launch, one activity
connection/disconnect, and cleanup all passed. The fixed quiet dwell was
90.007906 seconds with zero input and polling. The selected-account stream
reached ordered request kinds `03 -> 20 -> 0e`.

The six cumulative phase dumps recorded memtrace counts `0,0,0,0,1,2` with
complete unwrapped rings and no clears. The address `0x60245b00` remained zero
through title, orbit, card selection, and the dwell. The first observed change
fell between constructor entry `0x001d9f34` and join-sender checkpoint
`0x00338f80`, producing scaffold
`0000000000000000ffffffff811c9dc5`. The second fell between that checkpoint
and `0x003adfe0`, producing exact Mars
`020000000100000000000091811c9dc5...`. One adapter copy then captured the
same stable source pointer. These are passive observation windows, not claims
that either checkpoint instruction wrote the bytes.

This result agrees with the static wire model: launch constructs an empty
event record, then the activity membership stream supplies the final Mars
`root.3.2` tuple before consumption. The next live experiment should retain
the valid Run428 lifecycle and project only the exact kind-`0x0b` 53-bit tuple
ordinal `0x91 -> 0x48` while keeping state `2`, flag `1`, and key
`0x811c9dc5` unchanged.

## 2026-08-21 Addendum: Run429 Preregistration

Run429 will preserve the valid Run428 client, v2 server, activation projection,
input scripts, verified card, >=90-second quiet dwell, trace set, and one-run
discipline. Its only semantic delta is a new legacy activity-authority mode
derived from
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership`. The new
mode keeps the existing global/bootstrap and secondary membership-key changes,
then projects exact membership `root.3.2` event tuple
`2/1/0x91/0x811c9dc5` to `2/1/0x48/0x811c9dc5`.

Implementation is preregistered to require both the exact 53 source bits and a
known carrier shape: body length/bit offset `7297/58189`, `1704/13554`,
`1680/13381`, or `1713/13642`. It must leave all other bits and payloads
unchanged. Offline capture tests must find/rewrite exactly these four rows and
prove a nonmembership response and the prior mode are unchanged. Live wire
evidence must show exactly three rewrites for the Run428 lifecycle and no
remaining source tuple in those three transmitted bodies.

Formal Outcome A is native adapter source
`020000000100000000000048811c9dc5` plus ordinal `0x48` through downstream
`0x003ae064`, `0x0035097c`, and later `0x00352294`. Outcome B has the target
adapter source but not the target downstream ordinal. Outcome C has exact
target wire rows but the adapter source remains Mars. Any source/offset/count
mismatch, wrong identity/card, shortened dwell, ring reset/wrap, extra input or
run, missing copy, or cleanup failure is invalid. Any non-error UI or loading
render remains an additional success signal rather than a validity gate.

Implementation adds the new mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event`
without changing the prior membership-only mode. The direct rewrite rejects
unknown body lengths, wrong offsets, nonunique source patterns, corrupt source
bits, non-kind-`0x0b` rows, and prior modes. Tests enumerate all four exact
connection-20 carriers, compare the full output byte-for-byte against a
single-leaf expected copy, and exercise the integrated selected-account server
path. Focused tests and `go test ./...` passed. Built legacy binary
`.d1/bin/d1-server-oasis-v60` has SHA-256
`6e1636dfed293a0a06bf78f84bef5a5fb19c8ed5087fe9fd27c4814e01fa1932`.

## 2026-08-21 Addendum: Run429 Invalid Gate, Successful Target Propagation

Delegated Run429 is preserved at
`.d1/runlogs/oasis-membership-event-v60-v42-20260820-429/`. Its formal label is
`INVALID_RUN429`: the preregistered wire gate required exactly three event rows,
ordered progression through terminal kind `0x0e`, and a clean disconnect. The
target branch instead emitted four known event rows, omitted `0x0e`, and ended
by reset. Exact identities, commands, destination POST, deterministic scripts,
verified Exclusion Zone card, one Launch, 90.026766-second quiet dwell, complete
unwrapped trace/memtrace, one activity connection, and cleanup all passed.

The semantic result is stronger than the invalid formal classification might
suggest. Event-leaf logs and independent transmitted-body scans found target
tuple `2/1/0x48/0x811c9dc5` exactly once in all four known carrier shapes:
`7297/58189`, `1704/13554`, `1680/13381`, and `1713/13642`; the source tuple
was absent. Native `0x003adfe0` copied source prefix
`020000000100000000000048811c9dc5` from stable pointer `0x60245b00`.
Downstream `0x003ae064` queued ordinal 72, `0x0035097c` observed pending 72,
and both the earlier role-2 and later role-6 hits at `0x00352294` observed 72.
The target leaf therefore propagated end to end and changed the client branch.

The first request-order divergence from Run428 occurred before the copy: after
the same opening responses, Run428 requested kind `0x30` where Run429 requested
kind `0x15`. After kind `0x20`, Run429 continued far enough to receive the
fourth carrier. Its activity connection lasted roughly 51 seconds rather than
Run428's 30 seconds, then rendered `BABOON` and reset. These differences are
not evidence of collateral server mutation; the event ordinal was the only
controlled semantic response delta.

## 2026-08-21 Addendum: Run430 Exact Kind-0x24 Sequence Admission

Read-only comparison found the immediate post-carrier boundary. Run429 sent
kind `0x24`, body length 4, empty body, trailer sequence `8`:
`0000f134070741310100000024000000040000000000000008`. At the current replay
position, connection-20 capture frame order `38034` has the identical request
with trailer `7`, followed by response kinds `0x01/0x02/0x0b` and raw body
lengths `342/5/1679`. The capture then has a later kind-`0x24` sequence `8`
with no response. The ordinary content-keyed matcher skipped the responding
sequence-`7` exchange and consumed that later no-response sequence-`8` request;
the failure was a skipped burst rather than a total replay miss.

New derivative mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance`
preserves all Run429 projections and adds only one session-local admission:
exact captured frame order `38034`, client id `0x08`, kind `0x24`, both payloads
25 bytes with body length 4, equal variant/kind/body bytes, captured trailer 7,
and live trailer 8. It does not normalize other sequences or modify the Run429
mode. Tests prove the old mode skips to the later no-response request, the new
mode emits exactly the captured three-row burst, and wrong frame/sequence
values fail. `go test ./...` passes.

Run430 is preregistered to keep the exact Run429 lifecycle and use only this
new mode. Outcome A is one exact admission log, the three response kinds, and
at least one later selected-account request. Outcome B emits the exact burst
but resets before a later request. Outcome C repeats four target carriers and
native target propagation without exercising the admission. Do not require
the Mars control's exact request order, terminal `0x0e`, or clean disconnect.
Wrong identities/card, shortened dwell, extra input/run, missing target
propagation, ring reset/wrap, or failed cleanup remain invalid. Built legacy
binary `.d1/bin/d1-server-oasis-v61` has SHA-256
`60ee4b77b794e4df4309cdda16114de226ed6ad3ec8d0c83b1b10b6a8c6f43f9`;
v2 remains `.d1/bin/d1-v2-server-oasis-v42`, SHA-256
`e73ec4e806f0b3ab6943ec5d521704aa3252bd261d771c8955180f49bd27f752`.

## 2026-08-21 Addendum: Run430 Result And Post-Burst Cluster

Delegated Run430 is preserved at
`.d1/runlogs/oasis-membership-event-sequence-advance-v61-v42-20260821-430/`.
Its formal label is `INVALID_RUN430`, because the preregistered validator
required all four known event-carrier shapes and this branch emitted three.
That requirement was inappropriate for a branch-changing experiment; the
preserved validator was not edited or rerun.

The exact frame-38034 admission logged once at `04:16:50.476`, captured/live
sequence `7 -> 8`. It immediately sent response kinds `0x01`, `0x02`, and
`0x0b` with raw capture body lengths `342`, `5`, and `1679`. A live kind
`0x11` followed 18 ms later. The connection remained alive for about 20.85
seconds and disconnected cleanly, without reset or `BABOON`. Screenshots
showed the ship in warp and the terminal Destiny loading-emblem screen.

Emitted carrier shapes were `7297/58189`, `1680/13381`, and `1713/13642`;
each contained target tuple `2/1/0x48/0x811c9dc5` and none contained Mars.
The stable `0x003adfe0` source was `0x60245b00` with prefix
`020000000100000000000048811c9dc5`. Queue `0x003ae064`, pending
`0x0035097c`, and role-2/role-6 `0x00352294` checkpoints all observed ordinal
72. Eight cumulative memtrace counts were `0,0,0,0,1,2,2,2`; trace rings were
complete and unwrapped.

Connection-20 capture next has client frames `38040/38042`:
`24(seq8), 11(state9/trailer18), 24(seq9), 15(body33)`, followed by server
kind `0x05` body 8704, kind `0x0b` body 1711, and
`0x01/0x02/0x0b` bodies `342/5/1679`. Run430 instead sent
`11(state8/trailer9), 15(body22), 24(seq9), 15(body12)` and received no
response. The likely difference is a local-only update split into two `0x15`
requests where the capture authority branch combined it. The next derivative
mode should consume only this exact staged split and release the captured
batch on the second live `0x15`; v61 must remain unchanged.

The driver retained exact identities, four deterministic scripts once, one
Launch, a 90.009085833-second zero-input/zero-poll dwell, one activity
connection, and exact cleanup. One prompt defect was measured:
`capture_native.sh` takes about six seconds per stable publication, so two
serial publications cannot be spaced 0.5--1.0 seconds apart. Future close-
timing prompts must prearm asynchronous slots or use a lower-latency primitive
in the same autonomous batch.

## 2026-08-21 Addendum: Run431 Exact Split-Update Adaptation

Static replay modeling confirmed the response-association rule: because the
four captured client frames are followed only by selected-account id-`0x09`
rows, `splitCapturedForcedFramesForClients` assigns the complete response batch
to the final captured kind-`0x15`. The target client did not omit that semantic
update; it serialized it as two smaller kind-`0x15` requests around sequence
9. This explains why ordinary content matching stopped without response.

New derivative mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update`
leaves v61 unchanged and enables an activity-only staged matcher after exact
frame-38034 admission. It accepts only the observed sequence:

1. exact live kind `0x11`, state 8/trailer 9, while consuming captured
   no-response sequence 8 and captured kind `0x11` state 9/trailer 18;
2. exact first live kind `0x15`, body length 22, without advancing capture;
3. exact kind `0x24` sequence 9, consuming captured sequence 9;
4. exact second live kind `0x15`, body length 12, mapped to the captured
   combined kind `0x15`, body length 33.

The last stage releases capture responses `0x05/0x0b/0x01/0x02/0x0b` with
raw body lengths `8704/1711/342/5/1679`; normal activity-authority projection
still rewrites their destination-bearing content. Unit tests walk the complete
Run430 live payload sequence, verify cursor advance to captured sequence 10,
and reject wrong stage/trailer plus the unchanged v61 mode.
`go test ./internal/bap` and `go test ./...` pass; `git diff --check` passes.

Run431 is preregistered with the valid Run430 lifecycle, corrected target-only
carrier invariant, and no requirement that all control carriers appear.
Outcome A is exact sequence admission plus all four split-stage logs, the
five-row response burst, and a later selected-account request. Outcome B sends
the staged burst but receives no later request before disconnect/reset.
Outcome C retains target-only wire/native propagation but the split matcher
does not complete. Wrong identities/card, shortened dwell, extra input/run,
ring reset/wrap, missing target native propagation, or cleanup failure are
invalid. Built legacy binary `.d1/bin/d1-server-oasis-v62` has SHA-256
`f3f3971de5efe2b51c59021658733c6a9fe69e44e881b3791640516f455aae82`;
v2 remains SHA-256
`e73ec4e806f0b3ab6943ec5d521704aa3252bd261d771c8955180f49bd27f752`.

## 2026-08-21 Addendum: Run431 Valid Outcome A And Control Reassessment

Delegated Run431 is preserved at
`.d1/runlogs/oasis-post-membership-split-update-v62-v42-20260821-431/`.
It is `VALID_RUN431_EXPERIMENT`, formal and measured Outcome A. Exact
frame-38034 admission and all four split-update stages each fired once in
order. The released response kinds were `05/0b/01/02/0b`, with live body
lengths `8704/1711/351/5/1679`; membership acknowledgement sequence 10 arrived
144 ms later, followed by sequence 11 and later selected-account traffic.

Three known event carriers were emitted at length/bit-offset pairs
`7297/58189`, `1680/13381`, and `1713/13642`. Every carrier contained only
target tuple `2/1/0x48/0x811c9dc5`. Native source pointer `0x60245b00` held
prefix `020000000100000000000048811c9dc5`; queue `0x003ae064`, pending path
`0x0035097c`, and role-2/role-6 setters all observed ordinal 72. The complete
target suffix was:

```text
001d9f34,00338f80,003adfe0,0036ebf8,00352294,00354240,
00333764,003ae064,0035097c,00352294,00354240,00333764
```

Both world-controller producers therefore carried target ordinal `0x48`, and
both downstream transition callbacks ran. The immediate and terminal frames
showed the ship in a non-error red/orange portal transition; no frame proved
Oasis terrain or HUD. The activity connection remained alive until planned
cleanup roughly 50 seconds after split release, when the sole reset occurred.

The run used the exact custom RPCS3 and boot ELF, four deterministic scripts
once and in series, one Launch, a 90.009853541-second zero-input/zero-poll
dwell, complete unwrapped 15/15 trace and 2/2 memtrace rings, and exact
cleanup. A pre-live legacy-listener stdout sink was found attached to a dead
PTY and corrected before the destination POST, marker, RPCS3 start, or input;
the audit proves no live attempt was consumed.

Re-reading valid native Mars Run391 changes the next interpretation. Its
complete 45-request sequence also contains no kind `0x06`, and it likewise
sent no packet to the world UDP listener. Run391 reached the equivalent two
ordinal-`0x91` setter/producer/transition phases and displayed the same class
of non-error transit/loading rather than terrain. Consequently absent
kind-`0x06` or world UDP is not an Oasis-specific blocker and does not justify
another replay mutation. Run431 has reached the native Mars protocol/lifecycle
ceiling with target ordinal `0x48`; target-specific geometry remains unproven.

A later read-only RPCS3-log audit strengthens the activity result. The startup
package catalog generated many `sys_fs_stat` rows, so package names alone are
not evidence. At the late launch boundary, however, the FIOS media thread made
actual `sys_fs_open` calls at elapsed `0:05:40.845..855` for
`ps3_mars_activities_activityo_0280_3.pkg`, `_2.pkg`, `_1.pkg`, and `_0.pkg`.
Static extraction associates package family 0280 with residual Plains root
`0x80d00008`, scenario `0x80d00042`, and `patrol_plains_com01`. Source-card
Mars families 0284/0285 were also opened, but no Venus activity package was
opened during the late transition window. This distinguishes Run431 from the
2026-08-11 target-key run that still opened Ishtar/Venus world packages. The
client resolved the target activity package family and executed the target
native lifecycle; only visual proof of the `oasis` slice remains absent.

The selector terminology is important for subsequent work. Ordinal `0x48`
resolves resource-table entry `0x80d00042/0x000004bc`, the target scenario; it
is not the Oasis activity-local record index `46`. The exact projected
351-byte global state separately encodes insertion `46`, spawn hash
`0x198b9b1f`, and slice-set hash `0x299009a8`. Run431 proves the target
scenario/package/native-producer chain and wire carriage of the Oasis fields.
Its two appended `0x00333764` records are specifically
`TransitionActivitySliceSet` calls with `r5=0x48`, so it also observes the
final transition input. It does not yet distinguish successful nested
`InstantiateActivitySliceSet` completion from rollback, which is the remaining
falsifiable native boundary.

### Preregistered Run432: observe nested instantiation without replay changes

Run432 will repeat the exact Run431 v62/v42 route without code or payload
changes. The only new variable is an ordered trace list covering the last
producer phase, `TransitionActivitySliceSet` call/return, and nested
`InstantiateActivitySliceSet` entry, bundle-registration completion, success,
failure cleanup, and return:
`0036ebf8,00352294,00354240,00333764,00333768,0014d2f8,0014d6f0,`
`0014d700,0014d720,0014d82c`.

After the deterministic Mars card flow and fixed 90-second zero-input dwell,
a stable prelaunch prefix must be captured and subtracted from the post-Launch
ring. Outcome A is target transition `r5=0x48`, nested entry `r5=0x48`, and
success without rollback. Outcome B is target nested entry with rollback or no
success. Outcome C is an otherwise valid target lifecycle with no nested
entry. Wrong identities/card, any extra input/start/Launch, shortened dwell,
trace wrap/reset, dead log sink, or incomplete cleanup invalidates the run.
Package opens and screenshots are corroborating evidence only.

### Run432: target nested instantiation succeeds twice on an unexpected branch

Delegated Run432 is preserved at
`.d1/runlogs/oasis-slice-instantiation-v62-v42-20260821-432/`. It used the
exact custom RPCS3 and boot ELF, unchanged v62/v42 servers and authority mode,
the verified Exclusion Zone card, four deterministic scripts once, one
Launch, a measured 90.000-second zero-input/zero-poll dwell, a stable
unwrapped prefix, and exact cleanup. None of the enumerated run invalidators
fired and no retry occurred.

The preserved strict classifier reports `INVALID_RUN432/UNCLASSIFIED` because
the preregistration required both `0x00354240` producer phases and only one was
recorded. A separate immutable interpretation audit reports
`VALID_UNEXPECTED_BRANCH`. The appended 16-hit suffix was:

```text
0036ebf8,
00352294(role 2, 0x48),00354240(0x48),00333764(r5=0x48),
0014d2f8(r5=0x48),0014d6f0,0014d700,0014d82c(r3=1),00333768(r3=1),
00352294(role 6, 0x48),00333764(r5=0x48),
0014d2f8(r5=0x48),0014d6f0,0014d700,0014d82c(r3=1),00333768(r3=1)
```

There were two target nested entries, two bundle completions, two successes,
two nested and outer `r3=1` returns, and zero failure-cleanup hits. The target
scenario resource and its client bundles therefore instantiate successfully;
rollback is falsified as the current materialization blocker. The missing
second `0x00354240` identifies an alternate role-6 producer path, not a failed
transition.

This was not a clean continuation of Run431's protocol branch. None of the
four split-update stage logs fired, the three projected carrier shapes were
`7297/58189`, `1704/13554`, and `1680/13381`, and activity TCP reset 7.681
seconds before the first retrospective trace observation. The detection-time
frame showed a non-error Mars transition, but it is not event-immediate
evidence; the +45-second frame showed `BABOON`. All four
`ps3_mars_activities_activityo_0280_{0,1,2,3}.pkg` files had late real opens
and no Venus activity family opened.

The result resolves nested scenario-bundle instantiation while preserving two
limits: it does not prove the exact Run431 split branch committed, and it does
not observe the separate activity-local insertion `46`, Oasis slice hash
`0x299009a8`, or spawn hash `0x198b9b1f` at their final consumers. The next
work should identify those consumers statically before another live run.

## 2026-08-21 Addendum: Run431 Wire Correction And Staged Oasis Pair

Decoding the actual 351-byte kind-`0x01` body sent in Run431 corrects the
preceding interpretation. Schema `0x80800b8f` reports:

```text
root.6 bit 0x263: encoded 0x49, decoded 72 (0x48)
root.7 bit 0x26d: 0x811c9dc5
root.8 bit 0x28d: 0x3997675b
```

The tested v62 bootstrap-slice mode overwrote the constructed global's
insertion/spawn pair on every publication. Run431 therefore carried the
working target-scenario bootstrap pair `0x48/0x811c9dc5`, not activity-local
Oasis insertion `46` and spawn hash `0x198b9b1f`. Bit `0x28d` is the Plains
activity checksum `0x3997675b`; `0x299009a8` is the FNV hash of the requested
slice-set name `oasis` and must not be written into that checksum field.

This preserves the strong Run431/432 conclusions--target descriptor,
scenario, package family, and nested scenario bundles all resolved--but
withdraws the claim that either run asked the ready target scenario to select
its Oasis activity-local state. That is the current blocker.

New derivative mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis`
retains the complete v62 membership/event/sequence/split topology. Before the
exact split matcher completes, its kind-`0x01` globals use bootstrap pair
`0x48/0x811c9dc5`. After completion, the released kind-`0x01` retains the
constructed pair `46/0x198b9b1f`; both phases carry checksum `0x3997675b`.
The v2 builder and guards now also label bit `0x28d` as checksum and emit the
same Plains checksum rather than `0x299009a8`.

A focused legacy test verifies the complete mode topology, early and late
pairs, checksum, and byte equality outside bits `0x263/0x26d`. Focused v2
tests verify the corrected checksum. After clearing only the reproducible Go
build cache to recover disk space, `go test ./...` passes. The earlier failed
full-suite attempt was an environmental disk-full failure, not a code-test
failure.

### Preregistered Run433: exact post-readiness Oasis-pair release

Run433 will keep the Run431 deterministic Mars Exclusion Zone carrier, fixed
90-second zero-input/zero-poll card dwell, one Launch, exact split matcher,
target-only event-carrier invariant, and one-emulator cleanup discipline. Its
only server semantic delta is the staged pair above.

The matched-branch wire gate requires exact frame-38034 admission, all four
split-update stages, and the released `05/0b/01/02/0b` batch. Decode every
351-byte global row. Early rows must be `0x48/0x811c9dc5/0x3997675b`; the
post-split released kind-`0x01` must be
`46/0x198b9b1f/0x3997675b`. No row may use `0x299009a8` at checksum bit
`0x28d`.

The passive trace must cover scenario setter/producer/transition and both
known producer paths, plus nested success/failure and the state-machine path:
`0036ebf8,00352294,00354240,00532e88,00333764,00333768,0014d2f8,`
`0014d6f0,0014d700,0014d720,0014d82c`. Capture fixed dense launch-relative
frames from a prearmed autonomous batch; do not label a retrospective
detection frame event-immediate.

Formal Outcome A is matched split branch, correct late pair, and a native
setter/transition/instantiation for insertion `46` that succeeds without
rollback. Outcome B is the same wire gate followed by insertion-46 failure or
rollback. Outcome C is the correct late wire pair with healthy target-scenario
state but no native insertion-46 consumer before reset/cleanup. If the exact
split branch does not recur, preserve it as a valid unexpected branch rather
than forcing A/B/C. Wrong binaries/card, shortened dwell, extra input/start/
Launch, incomplete rings, dead log sinks, or failed cleanup invalidate the
run. Late Mars 0280 package opens and rendering are corroborating evidence.

Built binaries for this experiment are `.d1/bin/d1-server-oasis-v63`, SHA-256
`6670832c112867de2ecab5194072edc947d64bac654ade863fdd56992b872527`,
and `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.
Run433 must use these exact files; v43 is required so main-BAP construction
also carries checksum `0x3997675b` rather than the formerly mislabeled name
hash.

## 2026-08-21 Addendum: Run433 Valid Outcome C

Delegated Run433 is preserved at
`.d1/runlogs/oasis-post-readiness-pair-v63-v43-20260821-433/`. It used exactly
one RPCS3 start, four deterministic scripts once, one Launch, and a
90.009629-second zero-input/zero-poll post-card dwell. Identity, card, trace,
log-sink, package, artifact-budget, and exact cleanup gates all passed. The
formal result is `VALID_RUN433_OUTCOME_C`.

The exact split branch reproduced: frame-38034 admission fired once, all four
stages fired once in order, and response kinds `05/0b/01/02/0b` were sent
with live body lengths `8704/1711/351/5/1679`. Seven early 351-byte globals
decoded to `72/0x811c9dc5/0x3997675b`. Released frame 79/context 38 at Launch
`+38.402088s` decoded to `46/0x198b9b1f/0x3997675b`; no checksum field held
`0x299009a8`.

The native ring remained unwrapped and prefix-preserved from 21 prelaunch hits
to 23 at `+20s` and 38 at `+45s`. Every one of 14 setter/producer/transition/
nested ordinal observations was `72`; insertion `46` appeared at none. Two
complete scenario `0x48` transitions reached nested success and returned
`r3=1`, with zero rollback and zero postlaunch `0x00532e88` hits. Fixed frames
showed continuing ship/portal loading without an error. All four Mars 0280
packages had post-card real opens and no Venus package did. The activity
connection disconnected at Launch `+50.454s`.

This moves the blocker from state construction to notification semantics. The
last typed membership load-event in Run433 remained
`2/1/0x48/0x811c9dc5`, while the only `46/0x198b9b1f` value arrived in the
later global. Run383 already proved an unchanged ready-state global does not
re-enter the setter, and Run429 proved `root.3.2` changes the native load
branch. A phase-aligned event is the smallest grounded follow-up.

### Preregistered Run434: post-membership global plus typed Oasis event

New mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-event`
keeps the Run433 topology and all pre-membership globals on
`0x48/0x811c9dc5`. When the exact primary post-membership carrier is released,
its global and every later global use `46/0x198b9b1f` with checksum
`0x3997675b`. The first three typed `root.3.2` carriers remain
`2/1/0x48/0x811c9dc5`; only the final 1713-byte carrier at bit 13642 becomes
`2/1/46/0x198b9b1f`. Secondary membership-record keys remain target scenario
`0x80000048`.

Offline tests decode both typed tuples, find each of the four exact hardware
carrier shapes once, prove only the final carrier receives the local pair,
and prove the post-membership global differs from its early form only at bits
`0x263/0x26d`. All earlier modes remain reproducible and `go test ./...`
passes. Legacy binary `.d1/bin/d1-server-oasis-v64` has SHA-256
`b26b1006b789778de850eeeb5bee3a1e8a116bc95999f145b301107f2886c595`;
v2 remains `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.

Run434 must verify actual wire rather than logs: the first five expected
351-byte globals remain bootstrap and the post-membership globals are local;
the first three tuple carriers remain `0x48/0x811c9dc5`, while the final
1713-byte carrier is `46/0x198b9b1f`. Because this change intentionally
alters the scheduler event before sequence admission, failure to reproduce the
later split cluster is a valid branch result, not automatic instrumentation
invalidity.

Formal Outcome A is actual local event at adapter source and downstream
queue/pending/setter, followed by insertion-46 transition/instantiation
success. Outcome B is actual local event at the adapter source but downstream
retains `0x48` or insertion-46 rolls back/fails. Outcome C is correct local
wire event but the adapter source remains `0x48`. A valid branch that does not
emit the final carrier is `VALID_UNEXPECTED_BRANCH`, not A/B/C. Wrong
identities/card, shortened or polled dwell, extra input/start/Launch, missing
positive sentinel, ring wrap/reset, dead sinks, or incomplete cleanup are
invalid.

## 2026-08-21 Addendum: Run434 Early-Global Branch And Run435 Gate

Delegated Run434 is preserved at
`.d1/runlogs/oasis-post-membership-event-v64-v43-20260821-434/`. It used the
fixed custom RPCS3, fixed boot ELF, one start, the deterministic Exclusion Zone
script chain, one Launch, a measured 90-second zero-input/zero-poll dwell,
prearmed passive tracing, fixed autonomous screenshots, and exact cleanup.
Every setup and instrumentation gate passed; no retry occurred. The formal
result is `VALID_RUN434_UNEXPECTED_BRANCH` rather than A/B/C.

Actual outbound decode found five global rows: four at
`72/0x811c9dc5/0x3997675b`, followed by one at
`46/0x198b9b1f/0x3997675b`. Typed `root.3.2` decode found only the 7297,
1704, and 1680-byte carriers, all at `2/1/72/0x811c9dc5`. The intended
1713-byte local carrier did not exist on the wire. Native tracing therefore
remained a healthy positive control: the adapter and two successful nested
scenario transitions carried `0x48`, with no rollback. Mars 0280 packages
opened, no Venus activity package opened, and fixed frames showed continuous
non-error ship/portal loading.

The server log and frame order explain the branch. The exact post-membership
release was client `0x24`, client `0x15`, server 1680-byte `0x0b`, server
351-byte local `0x01`, and server `0x02`. The replay sets
`patrolPrimaryPostMembershipSent` before rewriting that response batch, so the
global switched immediately after the third scenario event. In Run433 the
later 1713-byte event occurs only after another bootstrap global. Run434's
early local global therefore preempted the very carrier being tested.

The new derivative mode is
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event`.
It adds a session gate that is set only after an actual 1713-byte carrier is
successfully rewritten and decoded as `2/1/46/0x198b9b1f`. Every earlier
global remains bootstrap even if the coarse post-membership milestone has
already fired. Subsequent globals use `46/0x198b9b1f` with Plains checksum
`0x3997675b`. Tests reproduce the early milestone, verify the event gate, and
prove byte equality outside the global pair. `go test ./...` passes.

### Preregistered Run435: final-event-gated local global

Run435 uses legacy `.d1/bin/d1-server-oasis-v65`, SHA-256
`116d9e7d74f33c423838b3b4802283a2d10b18795f3ae892edb9c72259aef866`,
and unchanged v2 `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.
It retains the exact Run434 emulator, ELF, deterministic scripts, destination
POST, Exclusion Zone card, 90-second quiet dwell, tracepoints, autonomous
screenshots, one-attempt rule, artifact budget, and cleanup.

The primary wire gate is the 1713-byte event itself. The first three typed
carriers must remain `2/1/72/0x811c9dc5`; the 1713-byte carrier must be
`2/1/46/0x198b9b1f`. Every global before that carrier must remain
`72/0x811c9dc5/0x3997675b`; only globals sent afterward may become
`46/0x198b9b1f/0x3997675b`. No checksum may contain `0x299009a8`.

Outcome A is the correct local event reaching the native adapter and a
successful downstream insertion-46 transition/instantiation. Outcome B is
the local event reaching the adapter but failing, rolling back, or remaining
`0x48` downstream. Outcome C is correct local wire event without a local
adapter observation. If the final carrier is absent despite valid setup, keep
`VALID_UNEXPECTED_BRANCH`; do not retry or force A/B/C.

## 2026-08-21 Addendum: Run435 Combined-Membership Branch And Run436

Delegated Run435 is preserved at
`.d1/runlogs/oasis-final-event-gated-v65-v43-20260821-435/`. Exact identities,
destination projection, deterministic scripts, Exclusion Zone card, 90-second
zero-input/zero-poll dwell, one Launch, passive trace, autonomous screenshots,
artifact budget, and cleanup all passed. One RPCS3 instance was started, no
retry occurred, and all tracked files were preserved. Formal result is
`VALID_RUN435_UNEXPECTED_BRANCH`, with A/B/C unset.

Actual wire contained only typed carriers 7297 and 1680, both exact
`2/1/72/0x811c9dc5`. The 1704 and 1713 shapes were absent. All four globals
remained `72/0x811c9dc5/0x3997675b`, confirming the v65 final-event gate did
not switch without its event. Native trace retained the exact prefix and a
healthy `0x48` adapter/transition/nested-success path with no rollback. Mars
0280 packages opened, no Venus activity package opened, and ten fixed frames
remained in non-error ship/portal loading. Cleanup left no process/listener,
zero WAL, no active marker, and no Python cache.

The earlier complete-log exercise was decisive. Run435 diverged where Run434
sent body-12 kind `0x15`, kind `0x24`, and body-13 kind `0x15`. Run435 sent
kind `0x24` followed by one body-24 kind `0x15`; therefore
`replayPatrolPrimaryLocalMembershipFrames`, which requires body 13, never
released the 1704/global/marker carrier. Run424 had independently preserved
the same alternate body-24 branch.

Raw bodies prove semantic structure rather than mere length coincidence.
Run424's first combined body is
`00000000a89302393b8b00000090a4056a0124a047277160`; Run435's is
`00000000a89302393b8b00000090a4056a01126047277160`. Bytes 0..17 and
20..23 are identical; only bytes 18..19 vary. Run435's later unrelated
body-24 row begins `00000000b126...` and is excluded.

New mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-final-event-combined-membership`
retains all v65 behavior and enables the combined adapter only for this mode.
At the existing post-continuation/post-status phase it accepts the exact stable
prefix/suffix and releases the same captured body-13 response burst. Tests
cover both Run424/435 variants, reject the later row, verify the 1704/global/
marker shapes and cursor state, prove v65 was not widened, and recheck final-
event-gated globals. Full `go test ./...` passes.

### Preregistered Run436: normalize split or combined primary membership

Run436 uses `.d1/bin/d1-server-oasis-v66`, SHA-256
`0f51e685e75f131e3817e86dcdf099b62ca6704193400fffb6799ee4dcf15410`,
and unchanged `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.
All RPCS3, ELF, destination, script, card, dwell, trace, one-attempt, capture,
artifact, and cleanup requirements remain those of Run435.

If the client sends the split form, the existing body-13 bridge must release
the 1704/global/marker burst. If it sends the combined form, the new log must
show `live_request_body_len=24 combined_live_membership=true` and actual wire
must contain the same 1704-byte scenario event. Either branch must retain the
first three typed tuples at `2/1/72/0x811c9dc5`. The decisive 1713-byte event
must become `2/1/46/0x198b9b1f`, with all preceding globals bootstrap and only
following globals local. Actual wire, not the release log, is the validity
boundary.

Outcome A is local 46 at the adapter followed by successful local transition/
instantiation. Outcome B reaches the adapter with 46 but fails, rolls back, or
stays 48 downstream. Outcome C sends the correct local event but the adapter
does not observe it. A valid branch still missing 1704 or 1713 is an
unexpected branch and is not retried.

## 2026-08-21 Addendum: Run436 Valid Outcome C

Delegated Run436 is preserved at
`.d1/runlogs/oasis-combined-membership-v66-v43-20260821-436/` and classified
`VALID_RUN436_OUTCOME_C`. Exactly one RPCS3 attempt ran. Fixed emulator/ELF,
v66/v43 servers, destination POST, deterministic navigation, verified Mars
Exclusion Zone card, measured 90-second quiet dwell, one Launch, passive
trace, autonomous capture batch, artifact budget, and exact cleanup all
passed.

The client selected the normal split primary-membership encoding:
kind-`0x15` body 12, kind-`0x24`, kind-`0x15` body 13. The server sent the
1704-byte response. Independent actual-wire decoding found exact typed events
at frame orders 10/37/42/68:
`7297/1704/1680 = 2/1/72/0x811c9dc5`, then
`1713 = 2/1/46/0x198b9b1f`. Their Launch offsets were approximately
`+6.008/+15.995/+16.343/+36.047s`. Six globals strictly before the final
event decoded as `72/0x811c9dc5/0x3997675b`; two after it decoded as
`46/0x198b9b1f/0x3997675b`. The official decoder agrees, source secondary
`0x80000091` and checksum `0x299009a8` were absent.

Native source `0x003adfe0` and adapter output `0x003ae064` still carried
scenario `0x48/0x811c9dc5`. Both downstream transition/instantiation phases
completed successfully and no rollback hit. The screen remained in animated
non-error ship/portal loading, all four Mars 0280 package shards opened, and
no Venus activity family opened. Thus the final local event is correctly
constructed and sequenced but does not replace the event consumed by the
one-shot native adapter.

Re-evaluating older Runs428/429 changes the next experiment. Run428 observed
the source empty before Launch and membership traffic materializing Mars
before the copy. Run429 changed all four exact carriers and the adapter copied
the target. Run436 changed only the fourth and the adapter stayed scenario.
The fourth carrier follows the third by about 19.7 seconds. The narrow causal
comparator is therefore the preceding 1680-byte carrier, not another later
global or post-final replay continuation.

## 2026-08-21 Addendum: Run437 Pre-Copy Event Preregistration

Run437 uses legacy binary `.d1/bin/d1-server-oasis-v67`, SHA-256
`884409272c85d89f057b57d188f9e4eb666984159980fcdb5031e6e3ba288ab4`,
and unchanged v2 `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.
Its authority mode is
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-precopy-event-combined-membership`.

The only semantic delta from v66 is the typed load event. The 7297- and
1704-byte carriers remain scenario `2/1/72/0x811c9dc5`; the 1680- and
1713-byte carriers become local `2/1/46/0x198b9b1f`. Every global remains
scenario bootstrap until the 1713-byte event is actually emitted, after which
later globals may switch to the local pair. Combined and split primary-
membership request encodings remain accepted under the exact v66 guards.

Outcome A requires actual local 1680-byte wire carriage, local 46 at the
native adapter, and successful insertion-46 transition/instantiation without
rollback. Outcome B reaches the adapter with local 46 but does not complete a
local transition or rolls back. Outcome C sends the local 1680-byte carrier
but the adapter remains scenario `0x48`. The changed third event may alter the
later request branch; absence of 1713 is not by itself invalid for this
experiment. Preserve it as a valid branch result if identities, card, dwell,
one-run, 1680-wire, trace, input, and cleanup gates pass. Do not retry.

Focused exact-bit tests prove only 1680/1713 receive the local tuple, v66's
1680 behavior remains scenario-only, the 1680 row cannot arm the global gate,
and the 1713 row does. `go test ./...` passes and `git diff --check` is clean.

## 2026-08-21 Addendum: Run437 Valid Outcome C

Delegated Run437 is preserved at
`.d1/runlogs/oasis-precopy-event-v67-v43-20260821-437/`. Exactly one live
attempt used the fixed custom RPCS3 and boot ELF, v67/v43 servers, exact
destination POST, three deterministic navigation scripts, verified Mars
Exclusion Zone card, 90.0017-second zero-input/zero-poll dwell, one scripted
Launch, and one autonomous capture batch. Ten frames and six cumulative trace
snapshots were collected without post-Launch input, polling, retry, or a
second emulator. Cleanup found no RPCS3, listeners, owned server, active
marker, or WAL residue.

The first artifact audit failed only because the subagent's later Python
syntax check created `__pycache__/run437_analyze.cpython-314.pyc` inside the
run directory. That exact owned bytecode file and now-empty directory were
removed without touching other evidence. Final no-Python audit
`artifact-audit-final.json` passes with no pycache/pyc and about 16.709 MiB.

Actual membership encoding was split. Typed wire at frame orders 10/36/41
and Launch offsets approximately `+6.254/+16.125/+16.553s` decoded as
`7297=2/1/72/0x811c9dc5`, `1704=2/1/72/0x811c9dc5`, and
`1680=2/1/46/0x198b9b1f`. No 1713-byte carrier followed. All five global
rows, including frame 42 immediately after the local 1680 event, remained
`72/0x811c9dc5/0x3997675b`. The official decoder agreed and checksum
`0x299009a8` was absent. This satisfies the preregistered typed-event isolation
gate exactly.

Native source `0x003adfe0` still contained
`020000000100000000000048811c9dc5`. The appended scenario setter/transition/
nested path succeeded once, rollback was absent, and no local-46 consumer
appeared. Adapter output `0x003ae064` did not hit on this shortened branch, so
the classification rests on the exact source capture and successful scenario
downstream path, not an inferred output. Formal result is Outcome C.

Visuals remained in portal/loading through `+38s`; `BABOON` was explicit at
`+42/+50s`. Mars 0280 package shards 0--3 opened and no Venus activity family
did. The local third event therefore changed later client behavior and removed
the final-event branch, but it arrived after the source used for the successful
scenario transition was fixed.

## 2026-08-21 Addendum: Run438 Host-Membership Event Preregistration

Run438 uses `.d1/bin/d1-server-oasis-v68`, SHA-256
`19af839b5b33320523e161fe5aa6f79896f67336f002c3323a0c26934de2b20b`,
and unchanged `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`.
Authority mode is
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-host-membership-event-combined-membership`.

The only semantic delta from v67 is that the 1704-byte primary-host membership
event becomes local too. Expected typed sequence is 7297 scenario, then any
emitted 1704/1680/1713 carriers local `2/1/46/0x198b9b1f`. Every global must
remain scenario until a 1713-byte event is actually emitted; the global paired
with 1704 must therefore remain bootstrap. Split and combined primary-
membership request forms retain the same exact adapters.

Outcome A requires actual local 1704 wire carriage, local 46 at native source/
adapter, and successful local transition/instantiation without rollback.
Outcome B reaches native source/adapter with local 46 but does not complete a
local transition or rolls back. Outcome C sends local 1704 but native source
remains scenario `0x48`. Changing this earlier event may legitimately remove
1680/1713 or alter request order; those later rows are optional for validity.
Do not retry. If no 1704 is emitted because the client takes a combined form,
the exact combined adapter must release it or the branch is an unexpected
result rather than A/B/C.

Tests prove 7297 remains scenario, 1704/1680/1713 become local, the Run437
mode's 1704 row remains scenario, 1704 cannot arm the global gate, and only
1713 can. Focused tests and `go test ./...` pass; `git diff --check` is clean.

## 2026-08-21 Addendum: Run438 Valid Outcome C

Delegated Run438 is preserved at
`.d1/runlogs/oasis-host-membership-event-v68-v43-20260821-438/` and classified
`VALID_RUN438_OUTCOME_C`. Fixed identities, exact destination, deterministic
scripts, verified card, 90.0126-second quiet dwell, one RPCS3 start, one
Launch, autonomous fixed capture, no reactive input/polling, no retry, cleanup,
and final artifact gates passed. Evidence is 17.537 MiB with no pycache/pyc.

Actual client membership encoding was split. Frames 34--37 carried body-12
kind `0x15`, kind `0x24`, body-13 kind `0x15`, then the 1704-byte response.
Typed wire was frame 10/7297 scenario, frame 37/1704 local, and frame 42/1680
local; 1713 was absent. All five globals remained
`72/0x811c9dc5/0x3997675b`, including the global paired immediately after the
1704 event. The official decoder agreed and forbidden checksum was absent.

Native source/adapter remained scenario `0x48`; downstream scenario
transition and nested instantiation succeeded without rollback, and no local
output hit appeared. Visuals were fully black by `+17s` and showed explicit
`BABOON` at `+42/+50s`. Mars 0280 shards 0--3 opened and no Venus activity
family did. This excludes the 1704-byte event as sufficient without confusing
its later branch effect with source authorship.

## 2026-08-21 Addendum: Run439 Initial-Snapshot Preregistration

Run439 uses `.d1/bin/d1-server-oasis-v69`, SHA-256
`e1335c5702de972d73086e13ce6fade54571a11631fb2688a33050bd039c1ca3`,
unchanged v2 `.d1/bin/d1-v2-server-oasis-v43`, SHA-256
`a5d19a88c0126b4d354626caf4ef7d7534558fa63410ec099410986e37210d26`,
and authority mode
`patrol-plains-oasis-primary-bootstrap-slice-local-status-membership-event-sequence-advance-split-update-oasis-all-local-events-combined-membership`.

Its only semantic delta from v68 is that the initial 7297-byte event becomes
local too. Every emitted known carrier must therefore carry
`2/1/46/0x198b9b1f`. Globals remain scenario until an actual 1713-byte event
is emitted; later carrier absence is valid because changing the initial
snapshot may alter the branch. Split and combined membership adapters remain
exactly guarded.

Outcome A requires local 7297 wire, local 46 at native source/adapter, and a
successful local transition/nested instantiation without rollback. Outcome B
reaches source/adapter with 46 but local downstream processing fails, stays
scenario-only, or rolls back. Outcome C carries local 7297 but native source
remains scenario `0x48`. The 7297 row is the sole mandatory typed carrier;
1704/1680/1713 are optional observations and must never trigger a retry.

Focused tests prove all four fixture shapes become local bit-for-bit, v68's
7297 row remains scenario-only, the initial row cannot arm the global gate,
and only 1713 can. Full `go test ./...` and `git diff --check` pass.

## 2026-08-21 Addendum: Run439 Valid Short Branch Without Native Source

Delegated Run439 is preserved at
`.d1/runlogs/oasis-all-local-events-v69-v43-20260821-439/`. Exactly one custom
RPCS3 start and one scripted Launch used the fixed signed-manifest ELF, v69/v43
servers, exact destination POST, deterministic navigation, verified Mars card,
and a 90.0117-second zero-input/zero-poll dwell. A prebuilt autonomous batch
captured the short early window. No retry or post-Launch input occurred.

Actual typed wire contained only frame-order 10, length 7297, at the required
local `2/1/46/0x198b9b1f`. The optional 1704/1680/1713 rows were absent. Three
actual globals all remained `72/0x811c9dc5/0x3997675b`; the official decoder
agreed and the forbidden checksum was absent. The client never reached a
primary-membership request and disconnected cleanly.

The native trace fired ingress `0x00338f80` once. Source `0x003adfe0`, adapter
output, setter, transition, nested-instantiation, and rollback tracepoints were
all absent. Therefore literal Outcome C is not available: there was no observed
scenario source. The formal classification is
`VALID_RUN439_SHORT_BRANCH_NO_SOURCE` / `UNCLASSIFIED_SHORT_BRANCH`.

Visual capture was black by `+5s` and showed explicit `PORPOISE` at `+10s` and
`+20s`. Mars 0280 shards 0--3 opened and no Venus activity family did. Cleanup
passed. Final audit
`.d1/runlogs/oasis-all-local-events-v69-v43-20260821-439/artifact-audit.json`
reports 11,539,224 bytes (11.005 MiB), no pycache/pyc, and a complete compact
artifact set; `final-verification.json` records the formal result.

This completes the four-carrier localization. The final three events can alter
later client behavior but arrive after the scenario source has been selected.
The initial event controls the earlier branch, yet the local
`46/0x198b9b1f` pair is semantically invalid there and prevents source creation.
Older Runs158--170 and 214--216 independently warn that early/coarse Oasis
globals cause membership or `LIME` failures. The next experiment must not be
another blind early-global projection. First recover the actual insertion or
slice-set scheduling field from captures/packages and the annotated native
world-controller slice-set path.

## 2026-08-21 Addendum: Run432 Definition-Context Correction

Full re-review of Run432's retained trace corrects its original
ordinal-only interpretation. The first appended `0x48` transition enters
`InstantiateActivitySliceSet` with resolver allocation `0x60155c80` beginning
`80d24003 000000e8 80d00042 000001ec`; this is the Plains scenario and it
completes successfully. The later role-6 `0x48` transition enters the same
function with the same allocation beginning
`80b5202c 00000080 80b52003 0000015c`; this is the prelaunch/source Deltas
definition and it also completes successfully. The ordinal stayed target-like
while its definition context reverted.

The global context object did not change: `0x01a1dc7c + 4` continued to point
to `0x60155c80`. Therefore the missing boundary is a write into the live
allocation, not a replacement of the global pointer and not another failure
inside `TransitionActivitySliceSet`. Ghidra confirms that the transition
resolves its ordinal through the current backing activity state. The next
read-only run is preregistered to stop at `0x00333768` only when the successful
Plains return exposes `r5=0x80d24003`, arm a one-shot write watchpoint on
`r4+0`, and capture the first writer that changes the active definition.
