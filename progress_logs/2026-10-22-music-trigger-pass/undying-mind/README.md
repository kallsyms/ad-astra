# Undying Mind music triggers — 2026-10-22

Implemented ordinary node 303 music as retained phase authority. Cue1 starts on
earned upper-garden admission and remains through the Oculator; cue2 starts
only after both the boss-entry clear and boss-start trigger. Cue2 uses its
authored playing bit 2. Owned departure, wipe, completion and the Oculator-to-
Hypogeum transition stop the relevant music. Missing scene observations do not
stop it. Taken and Hunger Pangs receive none of these ordinary commands.

This is the user-requested best-effort inference pass under the
[music contract](../worker-contract.md). It supersedes the earlier conservative
decision without rewriting the [prior report](../../2026-10-22-audio-rollout/strikes/undying-mind/README.md).
VO, waves, interactions, objectives, rewards and difficulty policy are unchanged.

## Ranked event policy

Reused the prior complete-source scan and reviewed identities. Inspected 24
dense primary frames and 23 secondary frames before/after ascent, Oculator,
boss admission and death: [A contact](contact-a.jpg), [B contact](contact-b.jpg),
[A frame hashes](context-a.json), [B frame hashes](context-b.json).
Primary CRiQ0OotXsA is uploader-labelled PS3/July 2016; exact patch and recording
date remain unverified. Secondary Jj0CLizTUtA is pre-TTK, with camera/menu gaps.
Only matched shared music and the visible event order qualify this comparison.
All times below are independent source clocks, not synthetic runtime clocks.

| Operation | Source support and chosen trigger | Confidence; strongest alternative |
| --- | --- | --- |
| Start cue1, no arguments |865842882.wav supports A 637.434–642.775 and B 625.685–660.840 during stair ascent after lower-wave combat. Select upper admission with lowerCleared.|Medium; lower-wave completion or a nearby ascent volume could be the exact callback.|
| Stop cue1 |Selected earned Oculator death/transition to Hypogeum. A 730–770 and B 700–760 show the late upper fight/travel, after all positively matched cue1 support.|Medium-low cleanup inference; native playlist may transition/end earlier. No earlier matched passage is cut by this event policy.|
| Start cue2, mask2 |A 808.333–905.323 and B 863.643–964.603 contain boss music, with the Hydra visible at A 808/B820. Select existing earned boss admission after entry clear AND trigger.|Medium-high; an arena approach/first-sight event may precede admission. B's later passage/menu gap is not fitted as a server delay.|
| Retain cue2 during support rounds |Both recordings support multiple segments of the same playing playlist. Keep bit 2 through all boss health/support rounds.|Medium; exact native segment/beat transitions remain client-owned.|
| Stop/release cue2 |Qualified boss death. A final media 361945765 supports 1012.553–1017.127 after the terminal/reward boundary; B's final boss music remains matched through 1022.630 before later rewards.|Medium-high event policy. Release-event source joins the ending branch below; actual State/transition/audibility remain unverified.|

No lower-wave music is forced without a matched command identity. The separate
F5:1 ascent action points at the installed empty event bank 80ac2625, so it is
not duplicated as another music start. Cue2 permits bits 1/2: bit 1 is empty;
bit 2 is the playing branch. There are no new masks, fitted timers or health-
threshold music transitions.

## Native release path

The [release join](release-event-join.json) extracts source offsets and values
from the earlier raw-verified banks. Descriptor 80d0bfee's secondary event
39fffc5f invokes SetSwitch a26a34dd=2f056c5d, Stop target 17191a9c with native
DelayTime 20000, and State d72f1b3f=37798a64. The switch tree, conditional on
556e3739=2ca33bdb, reaches 037ed2f7→34ee87d1→0d1b04bc→source 361945765.
Thus the non-exported ending value has a real secondary-event path; it does
not need an invented F5 argument bit. Cue1 has the same switch/stop pattern.
The 20-second delay remains in Wwise. Required State, native secondary dispatch
and exact audible transition remain qualified. The source path is reported
separately from evaluator presence; cleanup is not counted as proven playback.

## Implementation and executable comparison

The production adapter derives music from existing earned state and opts only
the two source-qualified controllers into stopped cold constructors. Existing
typed sequence commands retain age on refresh. The ordinary script requests
state refresh on scene admission, observer replacement and a newly qualified
wipe. Retry starts only the currently earned encounter; a separately published
stop precedes a new start. Empty observations omit music mutation, while an
actual admitted departure stops old music. The ordinary-only capability keeps
Taken and Hunger Pangs separate.

Tests use the registered script, production effect projection and selected
writer. They exercise delayed/withheld prerequisites, stale input, real nonempty
negative publication, cold stopped state, ordinary observer refresh, actual
different primary-core admission with retained StartTick, owned departure/
return, wipe/retry with later activation age, VM reopen, final completion and
variant exclusion. The existing full ordinary driver still reaches Results
and asserts the two VO producers exactly once; it now logs music refreshes
alongside them. No report environment flag or shadow simulator was added.

The final run passes 32 tests/subcases. The old-source removal control fails both new BAP music checks while the full
gameplay driver remains valid. Logs and exact counts are in
[validation](validation.json), with [before](before-tests.jsonl.gz) and
[final](complete-tests.jsonl.gz) logs. The [final source receipt](source-receipt.json) and
[patch](production-diff.patch) isolate the change. Owned workspace:
a3950x:/tmp/d1-music-trigger-20261022-undying-mind.

The evaluator uses the exact same prior ledger, reviewed identities and trusted
coverage for both actual runtime artifacts ([before](runtime-before.json),
[after](runtime-complete.json)). Feedback changes from 2 compatible/10 missing
to 12 compatible/0 missing, with 336 unscored observations unchanged
([before](feedback-before.json.gz), [after](feedback-complete.json.gz)). These
legacy compatibility labels score controller presence across the observed
runtime, not audible success. Original start-role evidence is not automatically
regraded as stop-role evidence. Branch selection, native release reachability,
inferred event policy and unregistered timing remain separate dimensions.

[Hypotheses](hypotheses.json), [input hashes](input-hashes.json) and
[artifact hashes](artifact-hashes.json) close the evidence. No RPCS3, commit
or push was performed.

## 2026-10-22 bounded resume addendum

Integration review reopened and corrected music restoration after matching
checkpoint cancellation/same-epoch respawn. The two-line handler correction is
closed with51 passing tests/subcases and a failing pre-correction regression;
see the [addendum](resume-addendum/README.md). Original timing, native release
and audio feedback claims above are unchanged, and original receipts remain
historical snapshots.
