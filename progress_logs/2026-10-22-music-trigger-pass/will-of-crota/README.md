# Will of Crota music reconstruction — 2026-10-22

Ordinary node300 now starts source-backed cue3 during earned indoor defense,
cue1 during outdoor defense, and cue2 during final Omnigul admission. The
selected authored playing bits are2,2,4 respectively. Actual owned departure,
interruption and completion release music; transient scene loss does not.
This is a best-effort event reconstruction under the
[music contract](../worker-contract.md), with uncertain exact choice/callback
explicit below. Existing VO, cohorts, door interactions, rewards and difficulty
identity are unchanged. No health-based mask changes or server timers are added.

## Source review and policy

Reused the complete [prior review](../../2026-10-22-audio-rollout/strikes/will-of-crota/README.md),
installed mission/full catalogue and both full audio scans. A is9i3btfPN3WI,
899.053424s, uploader-labelled PS3/July2016 but exact patch unverified. B is
MteuwLxAqLI,1316.316009s, pre-TTK PS4 footage; shared installed audio and
original event order corroborate, without transferring its balance/choreography.
Independent clocks and source hashes remain in the original intake and
[input hashes](input-hashes.json).

New deterministic context review covers28A/26B frames across the complete
activity and21A/22B denser boundary frames. See [A](contact-a.jpg),
[B](contact-b.jpg), [A boundaries](contact-boundaries-a.jpg) and
[B boundaries](contact-boundaries-b.jpg), with corresponding context JSONs.
Matching support means first/last measured landmarks, not onset or continuous
music throughout the interval. Sparse matches remain candidate identities in
[music supports](music-support-candidates.json); no music identity was promoted
for evaluator credit.

| Operation and chosen earned event | Source support/context | Confidence; strongest alternative |
| --- | --- | --- |
| Start cue3 bit2 on indoor defense admission | A95955690 has9 distributed landmarks38.406–138.553 while fighting inside Terrestrial. A38–210/B120–230 show this defense. | Medium-low. Source bits2/4 and release all contain95955690;4 may be intended, or the passage shared/retained. Exact entry callback is unknown. |
| Change to cue1 bit2 after the last indoor clear admits outdoor defense | A17282811 supports270.559–271.116 and375229488294.266–308.733 outdoors; A230–240 shows indoor→Eliminate Fallen, B300–320 the corresponding objective/travel. | Medium event/low-medium identity. A nearby wave/volume could own the exact start. |
| Release cue1 on earned defense completion | B364309025494.167–494.980 is the source ending branch; B490–510 still shows Eliminate Fallen, B530–540 has travel. A400–420 is corresponding late combat/travel. | Medium-low. Baron death or a late-wave event could start ending before every remaining add is cleared. Sparse B support does not locate the callback or require a server delay. |
| Start cue2 bit4 only at final chamber after Ghost door | A2171124649.485–649.578 has3 candidate landmarks near final entry630–650; A148863894883.101–883.589 has5 after completion870. B710 begins final Kill Omnigul; boss remains through1230, terminal by1240–1270. | Low-medium. Bit8 contains the same late media; an earlier pursuit start or different intensity remains plausible. The post-terminal match is retained/queued/release-compatible evidence, not a boss-music onset. |
| Keep cue2 through all support rounds, release on qualified final death | A865 still boss;870 complete. B1230 boss;1240 onward terminal/rewards. Existing runtime current-life death witness qualifies completion. | Medium cleanup policy; exact ending transition/state/native callback remains unverified. |

Other weak cue2 peaks occur during early/late Terrestrial combat, including
A89.884–97.245 and393.927–401.357. Shared stems/false candidates or earlier
activation remain alternatives; these do not justify inventing additional
phase/health choices. The [ranked hypotheses](hypotheses.json) preserve this
contradiction and the cue2 bit8 alternative. Intro01 has insufficient distributed
support and possible native/loading ownership, so it is not forced. No new
pursuit-only command or ending argument bit is guessed.

## Installed commands and native ownership

The [controller inventory](controller-inventory.json) retains all four named
music controllers and their authored parameter tables. Registry63a7c9c8 has
cue1F5:1 (bits1/2/4), cue2F5:2 (1/2/4/8/16), cue3F5:19(1/2/4/8), introF5:0
(no choices). Native tree1 is empty for each selected cue;2 is playing. Cue2's
4/8 playlists share the post-terminal media; selecting4 is a reconstruction,
not a waveform deduction that excludes8. The mission has no music-named
Family11 in the coordinator's separate all-catalog inventory. This does not
prove every native audio owner has been recovered.

Raw-bank verification uses the frozen [verifier](native-verifier.py.txt) and
[cue1](cue1-native.json.gz), [cue2](cue2-native.json.gz), [cue3](cue3-native.json.gz)
reports. [Native choice joins](native-choice-joins.json) follow actual playlist
SegmentID membership, excluding unused child declarations. Direct primary Play
targets are048fc460/08685c2a/2234e6e6. The outer unresolved depth0 tree is
bypassed by these direct targets; source eligibility/State556e3739 remains
qualified, rather than being treated as a reason to omit all music.

Secondaries select Switcha26a34dd=2f056c5d and schedule native Stop40/20/35s
for cue1/2/3. Cue1/2 reset State d72f1b3f to37798a64; cue3 instead sets6277173e
(active). Inactive cleanup therefore orders cue3 before those resets, and
active Play last. Native playlists, fades/beat transitions and delayed stops
stay client-owned. Their release paths are source facts; no audible ending,
secondary-dispatch success or stinger score is claimed from server cleanup.

## Executable comparison

The registered runtime completes indoor waves→outdoor waves→Ghost door→first
appearance→hillside→final chamber→qualified Omnigul death→Results. New checks
force nonempty production objective projection and cover withheld/stale/future
clears, premature boss volume, delayed Ghost door, stale final entry, duplicate
input, observer restart and terminal cleanup. Music is retained phase state,
not a narrative-once intent. The existing three narrative producers stay once.

Actual selected-writer tests check cold stopped constructors, VM reopen and a
genuinely different admitted primary core retaining StartTick. Empty scene
observation projects a real objective without music mutation. Owned departure
publishes stop and earned return starts afresh. Pending-stop cancellation
retains age; delivered-stop cancellation/same-epoch respawn starts anew;
stale/foreign resume stays stopped. Retry returns to the actual Ghost door,
and final music needs earned door/volume again. Handler-emitted refresh
commands are projected rather than asking for state afterward and concealing
a missing producer.

[Final coverage](final-coverage-tests.jsonl.gz) passes73 tests/subcases. The
[old-source control](final-control-tests.jsonl.gz) fails both new music checks
while its full gameplay driver completes. A first after-run compile failure
used a mistyped helper name; it is retained in the logs and fixed to the
existing primarySequenceCommand. [Validation](validation.json) records commands
and all retained results. [Production patch](production-diff.patch) and
[source receipt](source-receipt.json) pin the final owned files. Scratch is
`a3950x:/tmp/d1-music-trigger-20261022-will-of-crota`; the shared seed remains
unchanged. Registered aliases keep existing difficulty/launch policy; this is
not a separate complete playthrough of every alias.

The same original reviewed ledger and separate [coverage](trusted-controller-coverage.json)
score [before](runtime-before.json)/[after](runtime-after.json) runtime exports.
Audio remains3 possible VO bindings and327 unresolved identities
([before](feedback-before.json.gz), [after](feedback-after.json.gz)). Executable
music policy coverage improves from no active commands to the three earned
stages. This does not increase music identity, exact callback or audible
accuracy. Synthetic driver time is never assigned to recording clocks.
No RPCS3, commit or push.
