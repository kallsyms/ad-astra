# October 9: Echo checkpoint policy and script consistency

The bounded SABER/Echo mechanics review identified a concrete mismatch in Echo:
Campus and Steps advertised checkpoint encounters, but the production script
only marked Tracker deaths interrupted. The original diagnostic exercised a
classified retained native death and an admitted solo checkpoint arm; Campus and
Steps were rejected. Completed southern/northern travel also failed the source
checkpoint lookup. The diagnostic source and its original results remain in
`captures/rpcs3/analysis/20261009-saber-echo-mechanics-review/`.

The correction adds source-zone travel to the existing Campus/Steps policies,
marks solo deaths in the three declared private checkpoint scenes interrupted,
and requires an exact current scene and consecutive scene epoch for retry.
Scene-ready events cannot bypass an interrupted checkpoint or use stale scene or
observation epochs. Waking Ruins remains outside this private checkpoint policy.
The existing Tracker arena reset is unchanged.

New production-path tests found a second defect: after one or two southern
deliveries, reset retained the earned gate count while initialization closed the
doors. Retry only enabled the next charge. The first focused run failed both
partial-gate door assertions. Retry and re-entry now restore already-earned
southern gates before enabling the remaining charge. The original focused
failure is retained with the final validation receipts.

`echo_chamber_checkpoint_test.go` uses the unchanged independently classified
native death fixture from
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json`.
Its NPC identity and coordinates do not define an Echo checkpoint. Tests drive
the production Echo script through guards, zero/one/two/three southern deposits,
Steps delivery and all existing Tracker checkpoint phases. Real admitted solo
membership and acknowledged countdown publication gate arming. Generated scene,
both lifecycle modes, reset, actual retry and command projection check retained
progress and doors. Wrong Current, wrong scene/epochs, duplicate death/retry,
party death and old-source retry after next-scene admission are negative cases.
The explicit already-delivered test boundary is not a native recovery claim.

Root review requested a partial guard witness as well. Clearing only guard[0],
then death and reset, retains its earned completion while projection requests
only guard[1]. Reset removes guard[0]'s old positive authority and generation
emits its empty constructor reset, so the retained flag does not describe a
respawned cohort. The remaining current clear releases the charge. The added
test initially expected authority payload presence; the corrected assertion
checks the actual three-bit reset/auth-absent/sense-absent record. Both attempts
are retained. Root accepted this existing population-filtering behavior.

The isolated source is the accepted story-world-departure parent plus four Echo
leaves. Manifests, original failure, final checks, old-code negative control and
Linux build are retained under
`captures/rpcs3/analysis/20261009-echo-checkpoint-consistency/`.
No shared transport, carry recovery, reward or shield policy changed. The static
intrinsic priority0 shield and explicit priority99 holder remain separate; only
a native arena deposit/damage experiment can qualify their actual lifecycle.
Active Nexus/Will/Shadow/Shield trials were not changed. This log and the current
note are later documentation outside the immutable four-source-leaf snapshot.

Final source manifest is `191077e107a0b9ed185e210087c8fb0ee49687277a2fc01cbd06cffb32e08507`;
overlay is `cc5716b999ee7212b2b73de7df0627d3e17c093f3ebe50be20f666c084f6a3e4`.
Final focused checks passed38 events, pinned staticcheck0.8.1 passed, and Linux
binary SHA256 is `3a005fbf91a2ed7c8de2c110836dd224aaa10e1a981707e79a9e001984a2fd50`.
The earlier exact `918ef2f0` snapshot passed full BAP45.327s/game16.719s
(3242 pass events); the final refreeze adds only the partial-guard test and keeps
every production hash and the binary identical. Root authorized focused final
checks rather than repeating the unchanged full suite. Both exact source copies
and receipts remain separate. The old-code control changes only Echo factory/JS
to the accepted parent and fails all selected death/travel positives. Venus
received the reviewed binary for a future new ordinary294 trial; active Nexus
was not replaced.
