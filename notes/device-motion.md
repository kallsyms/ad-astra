# Device motion authority

Family 22 authority `80803217` uses channel 0 for physical device motion through
`00c8ad34 → 005bca7c → 005ba408`. Its target is a normalized motion position,
not an open Boolean or movement speed. Endpoint direction belongs to the
authored device and animation.

The SABER shore hatch `3e36929d:22:84` is a qualified example. On one warm
binding, targets 0, 0.5 and 1 produced matching settled physical positions and
animation cursors, with visible intermediate movement. Target 0 retracts this
leaf; target 1 lowers it into the opening. Historical ordinary walking also
qualified passage at target 0. Those directions do not label other devices.

A positive revision must exceed the device's applied counter to invoke the
motion setter. In the fresh hatch trial, equal and lower positive revisions
changed received authority while leaving the physical target, position and
applied counter unchanged. Changing only the revision to a newer value then
caused movement. The tested positive values were 1 through 8. Revision 0,
wraparound and exhaustion were not isolated in this visual trial.

For matched movements from physical position 1 to target 0, Immediate=false
interpolated through observed intermediate positions. Immediate=true reached
position 0 in the first sample after the new revision was applied, with a
matching animation cursor and visible retraction. Sampling bounds the timing;
this does not establish zero latency. The accompanying monotonic revisions
differed in absolute value between the matched controls.

Family 4's `8080279a` object arguments reach the shared physical motion setter
through channel 2. Their wire fields and dispatch differ: F4 carries 32-bit
triplets, whereas F22 carries 16-bit revisions and separate Immediate Booleans.
The fresh F22 results do not establish F4 revision, mode or binding behavior.
The other two F22 channels also remain outside this visual acceptance.

F4 keeps each channel's target and Immediate revisions separately. Its setter
uses immediate assignment only when that channel's own Immediate revision is
newer in the same dispatch; the two revision numbers need not match. A separate
flag records any channel change for notification. The old decompiler merged
these flags; the [canonical register proof](../progress_logs/2026-10-26-visual-semantics/infrastructure/actor-object-arguments109/source109.json)
corrects that source-only warning without changing the historical trials.

The Council side shield `f8b8a075:4:8` now has a separate F4 appearance contrast.
On the exact owned `810b107d` component, channel 2 target 0 removes the shimmering
doorway panes and target 1 restores them. A same-target newer-revision control
preserves the panes; the other channel fields and player/camera pose stay fixed.
This qualifies the authored visual endpoints, with matching physical current
and original wire acknowledgments. It does not establish collision passage,
global endpoint polarity, intermediate targets or F4 Immediate behavior. See the
[Council shield result](../progress_logs/2026-10-26-visual-semantics/actors/f4-council-shield-result.md).

A separate same-binding F4 revision contrast held an opposite received target
at the equal applied revision, preserving the physical endpoint and visible
panes. Advancing only `Channel2Revision` then applied that held target. The
reverse equal/newer pair reproduced suppression and restored appearance at
revision 3. This verifies the signed application gate for positive revisions
1, 2 and 3 in this binding; lower values, wrapping/reset and Immediate remain
unverified. Received authority and applied physical target differ during the
equal controls. See the [revision result](../progress_logs/2026-10-26-visual-semantics/actors/f4-channel2-revision-result.md).

An absent group or motion wrapper does not suppress this Council device's
current interpolation or threshold selection. In native `005bb07c`, interpolation
through `005baaf0` precedes the optional motion-wrapper work, and `005bade8`
still updates the authored `vis/position_on` versus `position_off` selector.
The missing wrapper limits the moving-mesh oracle; it does not establish that
the physical current or pane selector cannot change. The
[bounded source correction](../progress_logs/2026-10-26-visual-semantics/environment/council-immediate-wrapper-correction-003.json)
retains the exact branch and call evidence.

Normal-transition readiness run006 observed channel 2 current passing through
approximately one-third and two-thirds in both directions while every Immediate
revision stayed 0. All 2,934 samples retained the source, owner and other channel
fields. The authored 0.1 duration is in native simulation time; it does not
establish 100ms of wall time or displayed latency. The original video bounds
pane disappearance and restoration conservatively, with a bright renderer
obstruction during disappearance. This adds scoped normal native evidence,
without a new field pass or a visually resolved Immediate comparison. See the
[independent readiness review](../progress_logs/2026-10-26-visual-semantics/environment/council-normal-motion-root-review006.json).

The Cayde car-b upper door `9d6d5f70:4:46` separately qualifies F4
`Channel2ImmediateRevision`. With fresh target revisions, normal motion had 61
intermediate current samples and reached target 0 in an observation at +2.100s;
advancing the independent Immediate counter reached 0 in the first applied
observation at +0.109s, with no sampled intermediate. The foreground grille
visibly closed faster, but still took several video frames; this is not zero
visual latency. Restoring target 1 with a newer target revision and stale
incoming Immediate 0 restored appearance while applied Immediate 1 remained
retained. Normal and Immediate used separate guarded windows on the same
device, with a continuous baseline/treatment/restoration clip for the latter.
Other channels, collision and global polarity remain unqualified. See the
[accepted scoped proof](../progress_logs/2026-10-26-visual-semantics/actors/f4-immediate001/actual-proof112.json).

The [fresh controlled trial](../progress_logs/2026-10-26-visual-semantics/actors/f22-saber-motion.md)
links the source identity, original wire, image hashes, same-owner native
samples, scoped root review and restoration receipts. The
[historical endpoint manifest](../progress_logs/2026-10-26-visual-semantics/actors/historical-saber-hatch-target-manifest.json)
separately records the ordinary walking evidence and unchanged native consumer.
