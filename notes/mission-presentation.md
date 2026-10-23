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
Ishtar retry rearming, earlier Warmind/Spire/Array music activation, exact Lair
wave-music/cleanup predicates and delays, and several later Earth/Moon endings. Observed
packet delays alone do not supply their missing predicates or timers.

## Audio-informed strike reconstruction

The [October 22 rollout](../progress_logs/2026-10-22-audio-rollout/synthesis.md)
compares ordinary strike producers against installed assets and qualified
recordings. Its reports distinguish reconstructed route/combat anchors from
captured activation boundaries. Added speech uses the existing durable
presentation helper and native sequence-owned alternatives/delays. Several
positively identified post-boss lines remain unresolved because two independent
starts are not known to queue safely: the inspected native scheduler supports
priority deferral and dropping after a budget is exhausted, not a proven FIFO.

Devil’s Lair now selects captured music masks 2/4 after complete accepted
current-generation retirement cohorts, retaining activation age. Final cage
acknowledgement stops the spatial alarm before music; committed Blast admission
is a cleanup fallback if optional feedback is missing. These are bounded earned
anchors, not recovered explanations for the capture’s additional delays or
separate laser feedback. Same-activity primary replacement retains typed
mission authority; reopening script state alone does not reconstruct authority
lost with a cold server/activity-manager restart.

Audio feedback grades emitted controllers, possible media binding and qualified
action compatibility separately. Bank stream membership cannot distinguish
primary playback from secondary stop/release behavior. Music arguments select
allowed choices; state, native eligibility and queued audio can affect playback.
Video offsets do not establish server activation or audible onset. An unmatched
cue is not evidence that its producer should be removed.

The [music-only follow-up](../progress_logs/2026-10-22-music-trigger-pass/README.md)
uses earned gameplay events as explicitly inferred activation policies where
the exact retail callback is unknown. Music must survive observation refresh
and supported primary replacement; an accepted stop followed by same-encounter
respawn also needs a new start. Tests distinguish that restart from preserving
activation age across ordinary refresh or argument changes.

Several inspected music secondary events select Switch
`a26a34dd=2f056c5d`, schedule a native delayed Stop and reset State
`d72f1b3f=37798a64`. The [Undying Mind join](../progress_logs/2026-10-22-music-trigger-pass/undying-mind/release-event-join.json)
connects that exit branch to its matched ending media. It needs neither an
invented ending argument bit nor a server fade timer. Actual native dispatch,
upstream State and audible playback remain separate verification questions.
Devil's Lair `cue2` only changes this State and owns no Play action or waveform;
absence of a fingerprint does not make such a controller irrelevant. Its
[cue3 playlist](../progress_logs/2026-10-22-music-trigger-pass/devils-lair/README.md)
also explains a 68-second opening followed by repeated 152-second passages
without repeated server activations.

The newer strikes have a separate [Family 11 music controller](../progress_logs/2026-10-22-music-trigger-pass/shared-f11-native/README.md):
component `808031e2`, initializer `8080307e`, authority `80803116`. Its complete
vector contains at most three allowed-choice masks, with no marker or playback
clock. Native code reads the configured argument slots even if the transmitted
count is shorter, so stopping a one-parameter controller requires `[0]`, not an
empty vector. Ordinary repeated updates do not restart audio. Changing choices
within the same **audio descriptor resource** updates its Switch and retains
the playing handle; changing descriptors can restart even if bank/media bytes
alias. Authority-buffer reset and audio restart are distinct operations.

The controller's authored row flags classify the shared active State. A clear
bit does **not** disable that choice: native `00c8ead4` still admits its predicate
and selects its descriptor, while `00c8a11c` classifies the selected row as
inactive and restores State value `2ca33bdb`. The Dreadnaught's row4/bit16 is an
example: it has a finite bank branch despite its clear active-State flag. This
source structure does not establish its retail trigger or audible onset. See the
[native contract](../progress_logs/2026-10-22-music-trigger-pass/shared-f11-native/native-contract.json)
and [source-qualified Dreadnaught branch map](../progress_logs/2026-10-22-story-av-pass/the-dreadnaught/branch-media-map.json.gz).
The native inactive value differs from the older F5 secondary event's reset value. The two controller families own independent handles, with
no recovered arbitration between them. SABER, Sunless Cell, Shield Brothers,
Echo Chamber and Blighted Chalice now use their mission F11 controller as the
sole reconstructed music producer in the ordinary Director activity. The
provisional F5 music candidates were replaced; existing narration and quest
variants retain their separate paths. The
[full-family inventory](../progress_logs/2026-10-22-music-trigger-pass/family11-full-inventory.json)
also distinguishes unrelated public Court of Oryx controllers.

The [per-strike synthesis](../progress_logs/2026-10-22-music-trigger-pass/synthesis.md)
records policies for all 14 ordinary strikes: earned objective/interaction
boundaries, wave or boss admission, existing combat-phase changes and terminal
events. These anchors are explicit best-effort inferences, with alternatives
and unused choices retained in the reports. Native playlists own their intros,
loops and transitions; video offsets do not become mission timers. Finite
arrival and victory presentation needs ownership separate from general mission
progress so reconnecting or restoring old state does not invent an intro or
historical ending.

Family 11 publication has its own typed writer observations. The older audio
compatibility scorer deliberately leaves those observations ungraded rather
than applying Family 5 marker/clock rules. Source-backed choice selection,
event-policy execution and actual audible acceptance remain separate claims.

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

The [October 22 prerequisite review](../progress_logs/2026-10-22-story-av-pass/eye-of-a-gate-lord/native-f5/README.md)
resolves the configuration's `+4c/+50` array of sensor references. The native
consumer blocks on a resolved reference whose predicate is false; unresolved
references are ignored. An F58 reference checks the native volume bit, without
creating a reportable F29 trigger. An F5 reference checks that the referenced
controller has started or attempted playback and now has an inactive handle.
An explicit stop or failed start can satisfy that condition too; it is not proof
that a spoken line finished successfully.

Pending mode-2 activation is rechecked by the native tick, but its eventual
starter still uses the original authority timestamp. It can seek past the
beginning of a finite line while waiting. Do not arm a dialogue chain at once
or arm spatial lines at mission startup merely because these predicates exist.
Use them to qualify nearby earned event anchors; missing activation boundaries
remain explicit gaps rather than an assumed speech queue.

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

## Combined story reconstruction

The [combined story pass](../progress_logs/2026-10-22-story-av-pass/README.md)
reviews all 39 registered story/tutorial/special missions, plus six standalone
film handoffs. Its [per-activity coverage](../progress_logs/2026-10-22-story-av-pass/coverage.md)
links the installed-source census, qualified recordings, original capture
comparisons, implementation decisions and remaining gaps for each. The pass
examines enemy staging alongside dialogue and music, because all three can
depend on the same scan, volume crossing, wave retirement or boss threshold.

Keep those evidence classes separate. Source placements identify possible
actors, not an instruction to enable every variant simultaneously. Recordings
can establish event order without proving an exact native timer or population
count. Waveform matches identify playable media, while a descriptor/bank join
and native action semantics are still needed to select a controller. Family 11
coverage remains ungraded by the current acoustic feedback evaluator; inspected
branch choices and actual serialized vectors are separate best-effort evidence.

The executable drivers run registered scripts, native-shaped input adapters,
projection and actual selected-account writes. Harmful omission/reordering
controls distinguish successful mission completion from correct presentation: a
mission can still finish with a missing line, late line or absent music change.
Do not infer causal timing from an improved aggregate audio score alone.

Restoration also needs gameplay proof. Keep surviving enemy lifetimes and earned
deaths on observation replacement. For a required actor that reported a current
retired-zero lifetime without an independent terminal, preserve scoped recovery
intent before discarding observations and renew only the unresolved actor. That
recovery grants no kill. A partially proved finite cohort can instead require
whole-cohort renewal; opt-in policy and exact published generation distinguish
it from a unique actor. Pending cancellable checkpoint proposals, committed
retries and legacy immediate respawns have distinct recovery and music policies.

Unrecovered performance task/acknowledgement producers, competing dialogue
starts, optional-group routing and exact music eligibility remain explicit in
the reports. Regicide's accepted October 13 immediate film handoff already
visibly includes Oryx dissolution and the title card. Its exact local-scene versus
movie ownership and retail callback timing remain unresolved; an added server
delay is not justified. The [second-pass correction](../progress_logs/2026-10-23-mission-second-pass/regicide/README.md)
pins that native evidence without extending its acceptance scope. This offline
work does not establish new audible playback or full retail parity.

The [second strike pass](../progress_logs/2026-10-22-strike-second-pass/synthesis.md)
extends this review to all fourteen ordinary Director strikes. Classified
cancellable checkpoint proposals retain the earned F5 occurrence or F11 handle;
committed retry and legacy accepted interruption remain separate policies.
Test both the initial emitter and a later unprepared command behind a failed
writer. A projector reading the later interrupted snapshot can otherwise stop
music even after the death handler has been corrected. Native F11 `[0]` releases
the handle; it is not an inert refresh.

Four additional narration triggers have source and two-recording support:
Will's outdoor Fallen warning and Echo's organic-Vex, ascent and bridge lines.
Their earned objective/deposit/entrance anchors remain reconstructed; finer
volume callbacks are unproved. Native action delays and alternatives are
preserved. The pass adds no guessed timer, speech queue or music identity.
Aggregate presence scores cannot distinguish swapped anchors; actual-writer
event-order controls are required. Missing population producers and rejected
speech anchors remain explicit in the per-strike reports.

Required-life recovery also distinguishes passive availability from active
combat progress. An opted-in primary F2 getter can commit while a checkpoint
proposal holds the script. The shared
[availability collector](../v2/internal/bap/authored_strike_actor_availability.go)
checks current selection, join, player, load, committed occurrence and successful
published generation before recording separate passive evidence. It awards no
kill and changes no objective. Consume an unavailable-life proof before clearing
observations; a separately published newer life can supersede an old issued
recovery request. Preserve this evidence through cancellation, invalidate it on
true attempt/scene changes, and keep sparse received fields within one generation.
The [shared contract](../progress_logs/2026-10-22-strike-second-pass/shared-actor-availability/README.md)
defines opt-in policy and compatibility with previously qualified journals.

Retained primary admission must run before mission-input or movie fences that
can themselves wait for the replacement player's Started acknowledgement.
The ordinary admission helper and per-manager acknowledgement identity remain
authoritative; unknown Current and Ready-only are not permission to renew an
actor. Actual repeated C03 tests distinguish this from direct script Resume.

An active retained movie on a replacement primary core must first complete the
normal received-readiness/F12 acknowledgement path. Movie ownership still
requires the exact retained typed state and authenticated selection/character.
Player acknowledgement delivery IDs are scoped to a native manager occurrence;
an activity-wide constant suppresses the second reconnect’s required write. A
failed old acknowledgement can be rehomed by the existing publication recovery
without granting the replacement fresh readiness. These are offline serving
controls, not proof of native film playhead continuity after reconnect. See the
[Hangar readmission repair](../progress_logs/2026-10-22-story-av-pass/hangar-stakes/README.md).

The [second story pass](../progress_logs/2026-10-23-mission-second-pass/coverage.md)
adds original-input and recording-based corrections. Guardian's quota arrays
provide previously missed music/voice and Dock squad producers; World's Grave
restores the original startup sequence activations while preserving their native
spatial prerequisites. Restoration releases its music at the qualified Riksis
terminal rather than waiting for surviving support. Enemy of My Enemy's third
physical statue scan selects final-complete response 16 instead of response 15;
two recordings and the installed bank identify the former. Response 15's owner
remains unresolved, so it is not played simultaneously.

Last Array now publishes the earned final music choice followed by its explicit
native ending request before the return approach; the bank owns the delayed
tail. Dread Patrol retains settled scouting progress across exits and owns the
survey loop through admitted occupancy. Eye of a Gate Lord's first eligible
cohort terminal receipt earns a progress line without granting individual gate
credit or weakening the all-six proof. Last Rites replays its short cloak line
only after a committed early checkpoint retry: staged stop/start writes create
a fresh occurrence, while a repeated start marker alone preserves old age.

These corrections preserve the difference between emitted controller state and
audible playback. Additional mission fixes preserve music across cancellable
wipes, restore omitted objective/count presentation, and apply the existing
passive availability contract to required Echo and Goliath lives. Per-activity
reports retain the precise evidence, negative controls and remaining gaps;
review acceptance does not imply complete retail reconstruction.
