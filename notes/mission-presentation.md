# Mission presentation

The October 17 pass adds source-qualified sequence commands to story missions
and strikes. The activity reports under
[`progress_logs/2026-10-17-presentation-pass/`](../progress_logs/2026-10-17-presentation-pass/README.md)
join individual cues to installed controllers, authored assets and meaningful
gameplay events. Controller counts are not spoken-line counts. Static delivery
checks do not establish audible playback, subtitle timing or complete outros.

## Prefer original capture timing

The [capture regression pass](../progress_logs/2026-10-18-presentation-capture-regressions/README.md)
compares original retail inputs and sequence authority with the real mission
runtime and serving path. Qualified original behavior takes precedence over a
trigger inferred from the dialogue's wording. A controller armed early can own
later or conditional actions; text meaning alone does not establish its server
activation point. The October 18 review corrects several such mistakes in the
preceding reconstruction.

Compare the activation sample with the owning S05 clock and lifetime, not just
the first packet's receipt time. Later snapshots may retain the original age;
music argument changes can select a new state without restarting the sequence.
Recorded travel time is not evidence of a fixed timer. Distinguish correct
controller/phase selection, age retention and established activation timing in
test coverage, and retain observed outputs whose causal input remains unknown
as explicit gaps rather than invented test setup.

The executable cases use source-pinned original C06/C12 requests, the registered
JavaScript runtime, input adapters and selected-account writer at declared
capture cutoffs. Complete original S05 messages independently verify each
expected authority record. An explicit controller watch scope catches extra
or premature cues, including when no cue is expected. Captured prior music
authority is normalized by its native age, rather than copying an absolute
retail clock into the serving clock. Guardian's first-weapon exception uses its
actual Go-owned grant/retry producer and writer, not a JavaScript or full pickup
replay. None of these bounded cases establishes whole-mission parity.

Four independent starts (Restoration, Dark Within, Warmind and Dark Beyond)
separate Playing-origin controllers from landing speech by exactly 25 native
ticks. Their original S02 messages specify 100 ms ticks. The registered
`StartupPresentation` policy preserves that empirical 2.5-second interval only
for those four missions. F16 Playing and gameplay/objective publication remain
independent; the capture already advances gameplay before the landing cue.
This is a reconstructed policy, not recovered retail server code.

Its durable deadline uses the original owning sensor-clock anchor and rounds
up to millisecond timer precision. A separate timer wakes the durable outbox;
it cannot replace a gameplay deadline. Failed storage/publication gets bounded
retries without moving the original deadline. Only the fireteam coordinator
may issue or cancel it, including after coordinator migration. Same-occurrence
legacy reconnect retains an undelivered cue and its frozen activation sample;
known native reset/crossing still retires it even while the script scene is
temporarily empty. Normal scene admission remains authoritative: an apparent
Dark Beyond freshness issue was a harness observation consuming admission too
early, and did not justify a production readiness exception.

The [coverage ledger](../progress_logs/2026-10-18-presentation-capture-regressions/coverage-ledger.json)
separates tested producer boundaries from observed but unresolved transitions.
Important remaining gaps include later Eye/Stranger follow-up producers,
Ishtar retry rearming, earlier Warmind/Spire/Array music activation, Lair wave
music and cleanup ordering, and several later Earth/Moon endings. Observed
packet delays alone do not supply their missing predicates or timers.

## Sequence and movie ownership

Family 5 component `808026b9`, authority `808029a1`, carries a signed activation
sample, marker byte, up to three uint32 arguments and a sensor reference.
[`2026-09-17-sequence-clock-consumer.md`](../progress_logs/2026-09-17-sequence-clock-consumer.md)
retains the hardware capture and native consumer provenance. The October 17
bounded read-only follow-up confirms:

- `00c8e164` compares incoming authority `+4` with retained `+10c`. A changed
  non-255 marker requests activation; 255 stops. Clock-only changes do not
  demonstrate restart. In the inspected executor/argument paths the marker is
  not an authored line or entry index.
- `00c8d988` computes playback age from the owning activity clock and its tick
  interval. Source comes from authority `+18/+1c/+1e`; the argument updater
  `00c8d7e0` starts at retained `+110` (authority `+8`). A universal 10 Hz/30 Hz
  conversion is unsupported.
- Configuration sequence reference `+44`, duration `+48` and mode `+54` still
  gate activation. Mode 2 bypasses duration expiry, while preserving elapsed
  seek. A valid wire record is not unconditional native playback acceptance.

`primarySequenceCommand` uses a null source and explicit marker/arguments.
Marker 0 is the common fresh-start default, preserving separately evidenced
capture variants. `stopSequenceCommand` omits arguments so the retained vector
survives; source-bearing or explicit-argument stops use the full typed state.
`stoppedSequenceInitialCommands` validates only named current-scene primary
controllers and their exact schema. It does not adopt an entire registry.
Ordinary `initializeMissionScene` skips already retained controller authority,
so refresh/reentry does not by itself reset an active sequence's age.

The existing publication stages bind fresh starts to the final S05 header minus
one, retain same-marker age, and freeze uncertain whole-write retries. Repeating
a controller serializes separate S05 application boundaries. `Restart` can
resample a start clock; it alone is not proof of a native replay.

Family 6 uses the separate cinematic admission, Playing/Stopping/Retired and
native incident path. Movie audio/subtitles do not require duplicated family 5
speech. Actor performance, animation, event/pattern VFX and environment/device
effects can also execute natively. Their existing producers must be inspected
before adding another server-issued sequence.

## Durable one-shot intent

`MissionCommon.presentation(ctx, id)` and its `AuthoredStrikeCommon` alias record
one named intent per durable activity. The activity must grant its exact
`encounter.activate` capability `presentation/<id>` and own the gameplay/phase
predicate. The helper records source scene and scene epoch with the outbox in
one transaction; older snapshots lazily create the map. Reconnect, reentry and
checkpoint retry preserve that intent. This is not per-player heard history,
subtitle completion or a global speech priority queue.

Scene-owned intents require a real source scene; landing producers use the
first qualified initial scene observation. Explicit activity ownership exists
only for a caller that deliberately requests it. Music/environment steady state
uses ordinary restoration policy rather than the one-shot set.

The shared projector checks retirement before evaluating mutable earned flags.
Missing Current, Ready-only, unsettled Current/handoff and stale player
observations remain pending. Presentation inspects the admitted source scene's
Current/Started freshness floor, rather than interaction-only active, initial
Goal and restriction-constructor gates. Resumed loads retain their idle-Goal
requirement. The owning scoreboard must retain a nonterminal Playing clock;
its cumulative-time pause alone does not pause the separate family 5 sensor
publication clock. A positive source crossing, native occurrence/reset change or script
scene-epoch supersession retires the optional cue, preserving later gameplay
outbox commands. A dead owned player may receive narrative after a terminal;
interaction admission retains its separate living-player requirement.

Writer guards recheck the exact source. Cancellation and whole-write commit
share the owner's session lock; a written prefix stays published, an uncertain
prefix never gains a false successful receipt, and later scene constructors and
deferred snapshots survive. Same-occurrence transport replacement retains the
existing sequence authority/age. This does not retract audio already executed
from an uncertain prefix or establish a universal drop/resume rule for playing
audio after death. Explicit sequence stops and native resource retirement remain
separate mechanisms.

## Authored timing and limits

One sequence can own multiple speech, music and effect actions. Event component
`80800610` retains independent trigger, sustained and one-shot namespaces and
authored delay/duration fields. The inspected kind-5 action `808007aa` dispatches
through `00455008` into the dialogue path; kind-2 `80801f00` dispatches through
`005f9548` into audio submission. Expression inputs and named audio parameter
tables must be followed: an empty event-input list alone does not prove that
empty family 5 arguments are correct. Exact field meanings remain qualified in
the assets report; no general speaker priority/interruption policy is recovered.

The normal Results deadline remains 30 seconds from the durable completion
award's issue time. Final cues precede `activity.complete` in the ordered outbox,
but delivery is not playback completion. For example, Wolves' Gambit's installed
final controller duration is 29.717 seconds; a delayed write can consume its
remaining window. Several strike mixed endings have duration 0 and branch-owned
timing. Movies can supersede independently. No new arbitrary completion delays
were introduced, and full audible outro acceptance needs targeted observation.

Focused tests cover durable reopen/duplicate suppression, failed transaction and
capability rollback, cold Current/Ready-only admission, native-shaped player
readiness, marker/clock/stop/start serialization, frozen partial-write retry,
queued old-scene rejection, stale outbox retirement before cleared earned flags,
separate carry policy, dead-player narrative, and late whole-write preservation.
Installed strike startup controls cover both combined and separate publication;
clock ownership, authored Current floors and reset epochs retain explicit
negative serving controls.
Their run receipts and remaining native boundaries are in the
[shared report](../progress_logs/2026-10-17-presentation-pass/shared/README.md).
