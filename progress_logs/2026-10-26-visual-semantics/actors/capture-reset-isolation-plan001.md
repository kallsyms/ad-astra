The proposed witness is the Moon Patrol Archer's Line Warsat, using the same
installed receiver and readable native progress display as root reviews 164
and 165. Those reviews remain historical joint observations. This plan does
not claim that HoldReset or the revision comparator has already been isolated.

The exact source is `moon_world/1/25211add/pf_event_countdown_dropship[0]`:
F4 `25211add:4:41`, config `80d5e3bc`, entity `80d5e98f`, capture component
`80aa856a` / definition `808028fb`. Its authored duration is 180 seconds.
One eligible contact selects rate 1.0; no contact selects zero. F32
`25211add:32:0` already binds ProgressSource to this F4. The F33 filter is
`25211add:33:222`. These are Moon bindings, not SABER bindings.

Native `00397fa4` copies Revision to receiver `+0x3c` independently. Only a
strictly greater signed ResetRevision updates retained `+0x38` and latches
HoldReset into `+0x31`. An equal revision does not latch a changed Boolean.
Recomputation at `0039729c` with the latch true restores configured capture
time and clears the selected rate and capturing team. This is reset plus hold,
not a claim that it merely pauses elapsed progress. The existing pristine/boot
instruction windows are sealed in `warsat-capture-historical-review.json`.

Use a disposable copy of the stopped actor account fixture, with all source
rows retained and a complete cell-diff receipt. Launch ordinary Moon Patrol,
qualify Current 8 and the actual public-world owner, then use the measured safe
waiting floor in `tools/input_examples/routes/moon_patrol_warsat_approach.json`.
Wait for physical landing outside its footprint. Approach normally, use the
ordinary Ghost interaction, and establish early defense with readable positive
progress. No saved event phase, timer, progress, occupancy, feedback, reward or
completion field is prepared. Re-entry uses a fresh measured occurrence; old
dynamic handles are never reused.

The measured block holds the same source object, generation, owner, controller,
filter and predicate list, character, scene, pose/view, raw contact mask,
effective contact mask of one, participant team, uncontested state, duration
and authored rate selectors. The selected runtime rate is an effect: it should
clear while held and return to the same one-contact rate after release. It is
recorded separately from the independently held rate definition and occupancy.

Let R be the ordinary accepted defense reset revision. Read native `+0x38`
before and after every leg; distinguish the received authority from the applied
latch. All other ObjectCaptureArgument fields and other F4 arguments stay equal.
The production `qualifiedObjectCapture` matcher rejects a sensed Boolean that
differs from current authority. Such a mismatch is expected in equal-revision
legs B and D, so the experiment must retain original C06 plus direct read-only
latch observations rather than require a fabricated matching acknowledgement.
The policy's retained capture observation may remain at its preceding value;
the visible display still reads the native progress interface directly.

| Leg | Sole authority change | Expected applied state and visible oracle |
| --- | --- | --- |
| A | None: ordinary false / R | Readable positive capture progress; rate 1.0. |
| N | ResetRevision R to R+1, false held | Matched same-value control; progress continues without reset. |
| B | HoldReset false to true, revision R+1 held | Applied latch remains false and progress continues. |
| C | ResetRevision R+1 to R+2, true held | Latch becomes true; native time resets and the display returns to zero. |
| D | HoldReset true to false, revision R+2 held | Applied latch remains true; time/display remain held at zero. |
| E | ResetRevision R+2 to R+3, false held | Latch becomes false; ordinary native progress visibly resumes. |

Use continuous original video and compact timed native brackets, with original
S05/C06 records and full trace hash. A and E need several seconds of readable
positive motion; N and B are short matched continuation intervals. C and D
need two distinct held observations. No field effect follows from publication
alone. Any insensitive display or changed binding ends the claim.

The Moon site has eight source waves. `captureWave` takes
`floor(fraction.LowerBound * 8)`: codes 0 through 2 retain wave 0; code 3 has
lower bound 2/14 and first permits wave 1. At rate 1.0 on a 180-second capture,
that boundary is at least 25.714 seconds. Require native elapsed time below
18 seconds in every bracket, phase defend and wave 0 throughout, and a total
measured wall interval below 45 seconds. Reset C begins a new zero-time
interval; E runs at most eight seconds. Stop if a natural wave, phase, owner,
generation, team or contact change occurs, or incoming damage obscures the
oracle. These bounds must pass the complete offline host-batch preflight.

Cleanup restores authored HoldReset=false and all non-revision authority,
while retaining the last accepted monotonic revision R+3. This restores the
Boolean/policy meaning, not byte-identical original revision or original
elapsed progress. Capture restoration on original wire and native cache before
owned teardown. If scope expires, refuse restoration through the old identity.
No lower/negative/wrap behavior, terminal ownership, earned event completion,
reward, generic Revision effect or alternate rate domain is proposed.

There is one concrete capability gap before activation. Build 10's existing
object probe requires the primary story socket; Moon's ambient manager is a
CurrentWorldStream with no authored story socket. The minimal private adapter
must select the exact admitted ambient session through its authenticated main
launch, reuse typed mission preparation and `destinationFeedbackRowsLocked`,
and attach the existing whole-write public-world receipt plus a queued guard.
It must not install a fake story socket or relax the primary probe. Its narrow
diff and focused actual-writer tests require review before any build or boot.
