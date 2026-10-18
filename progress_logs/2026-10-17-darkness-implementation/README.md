# Darkness controls and checkpoint recovery — October 17

This work follows the dialogue/Darkness audit and preserves the earlier,
uncommitted population rollout. It covers the 53 registered gameplay kinds
(39 story/special/tutorial kinds and 14 ordinary strike kinds), their existing
aliases and variants, and six explicitly unrestricted cinematic kinds. The two
Crota selections retain their existing behavior outside this rollout.

## Recovered control contract

The [native investigation](shared-re/README.md) establishes that F34's first
Boolean enables restricted respawn when the native current map matches F16
`MapBubble`. Timer state is separate. Setting the lifetime to Initial does not
clear that predicate. The reset implementation therefore explicitly clears
restriction before unloading and requires fresh readiness before rearming it.

The native readiness report also echoes the committed membership load epoch.
Original hardware reset sequences corroborate that relationship, providing an
independent fence against a late Started report from the prior reset. These
findings do not recover the original server's complete per-activity schedule;
the activity lanes join guides, retail HUD/death evidence, source resources and
actual mission state transitions separately.

## Implementation and review boundaries

The shared runtime separates intended restriction, successfully published
restriction, checkpoint reconstruction capability, and qualified death. A
production `checkpointWipe:false` cannot fall back to a factual `solo:true`.
Historical events without the new field retain only their original supported
behavior. Newly introduced recovery phases require explicit qualification.

The activity review checks real constructors, physical traversal producers,
earned state and stale-input rejection. Notable findings so far include the
missing Sunless Founts checkpoint, incorrect lifetime map publication during
some restricted travel, Queen's earned lift/platform reconstruction, legacy
Ghost reports bypassing committed-input qualification, and Dust Palace trying
to restore devices belonging to another scene.

Party recovery is being checked against authenticated admissions and actual
death witnesses, once-only shared retry, per-player membership, whole-write
publication, fresh-readiness barriers, revives and departures. Split-bubble
all-dead recovery must be demonstrated with native ordinary respawn after
restriction clears; a false restriction Boolean alone is not acceptance.

## Integration status at this entry

Implementation and offline review are in progress. No new gameplay pass is
claimed here. The [coordination ledger](coordination.json) records exact owners,
snapshots and native reservations. The initial shared compile snapshots passed
after correcting a test factory name; they exclude later behavior refinements
and are not release artifacts.

The activity receipts live in [Earth/Moon](earth-moon-story/),
[Venus/Mars](venus-mars-story/), [Taken King/special](ttk-special-story/) and
[strikes](strikes/). Final coherent test and native acceptance results will be
appended after they run. No commit or push was requested.

## Research lessons already established

- Inspect full-resolution HUD crops. Downsampled contact sheets hid the
  restriction skull and produced several incorrect provisional off intervals.
- Geographic subtitles can coexist with the restriction skull. Missing OCR
  text or an ordinary location label does not establish unrestricted respawn.
- A completed encounter may clear restriction before leaving its map, but
  some earned travel remains restricted. Neither a kill nor a bubble boundary
  supplies a universal policy.
- Checkpoint registration is not proof of a safe reset. Actual reconstruction
  must restore current-scene devices and earned traversal without recreating
  completed combat or inventing pickups.
- Cancellation needs live-state checks. Clearing an interruption flag alone
  may leave squad observations changed by the earlier death handler.

## First coherent integration run

Candidate1 contains 3,008 source files, archive SHA256
`2834a0e2ec3138b9ff12fd7773b5747603fae808e2a66e7cb67f41d2fb83678b`.
The isolated remote copy verified every manifest hash before checks.

The Python tools suite passed 576 tests with 14 skips. Staticcheck found two
superseded strike objective wrappers; their owner removed them. The full Go
run exposed BAP admission/checkpoint fixture mismatches and the Last Array
explorer's changed mutation anchor. Fixes preserve the original behavior
assertions: real load epochs, received Playing state, complete writes, stale
terminal rejection and actual recovery reachability. This candidate is not a
native release and is not recorded as passing the Go suite.

Independent review also found substantive shared lifecycle issues: a promoted
remaining guest retained slot1 while solo qualification assumed slot0, and a
failed deferred snapshot could lose its retry owner after successful restriction
publication. The reviewer requires actual transition regressions before closing
these findings. Subsequent source cuts and acceptance results will be recorded
separately.

Native preparation found three active identities in unowned emulator sessions.
Those sessions remain untouched. The two inactive identities are assigned
sequentially: Dark Within and Queen first, then the paired story recovery trial,
then Undying Mind and Cayde. Existing strike admission remains solo-only through
the currently implemented reservation/matchmaking paths; the paired checkpoint
trial therefore uses a supported campaign fireteam. This is an existing
admission capability limit, not evidence that a strike fireteam was validated.

## Candidate2 integration and native release

The exact combined source set (3,008 files, archive SHA256
`4f40d1384154e3586a19ba3deaa81d95fb730245482b15631c9de8b16a8fd0b7`)
passed `go test ./...`, staticcheck v0.8.1, and all 576 Python tests
(14 skipped). Implementation Go formatting and `git diff --check` passed.
The isolated source tree excludes newly collected capture evidence and preserves
its original bytes. See [the integration receipt](integration/candidate2.json)
and [Go results](integration/candidate2-go-tests.txt).

The server SHA256 is
`d78ab5c93d13f59187f1c2321b423064674eee7fda04aeb2206f99ea5a7fef5e`.
Independent review joined all 53 registered gameplay kinds and 70 strike
selections to this exact source, with no intended restricted phase lacking
checkpoint registration. That is an offline coverage result, not a claim of
complete original-server policy recovery or 53 native trials.

Dark Within and Queen's Ransom native checks are released against this binary.
Paired campaign recovery follows their account release, then the Undying Mind
and Cayde checkpoint spot checks. Their actual acceptance results remain pending.

## Candidate2 native findings

Dark Within passed pre-Ghost restriction, actual Hive-damage death, exactly one
checkpoint retry, explicit native off during reset, fresh-epoch readiness and
rearm, regained movement and a fresh Ghost interaction reopening the restored
door. No combat/health assistance was used. See the
[accepted native receipt](earth-moon-story/native-dark-within-candidate2.json)
and [independent wire join](shared-runtime/private-continuation-review/earth-dark-within-wire.json).
The owned trial was stopped and its account released.

Queen's Ransom exposed a real new ordering defect before its death test. The
valid Citadel F12 Started report arrived 2.829 ms before Current32. Constructor
initialization then used that sequence as a fresh-readiness floor, leaving the
restriction off indefinitely because the client did not repeat the sparse report.
The corrected F16 current-map value itself arrived successfully. A narrow shared
ordering fix and independent stale-report regressions are in progress; this is
not recorded as a Citadel native pass.

## Candidate3 ordering correction and release

The shared fix accepts a normally admitted early target Started report when its
source map already has current readiness proof and the report passes the existing
native sequence domain. It supports repeated A→B→A transitions, without a
first-visit allowlist. Scripted loads retain their existing whole-written receipt
as the sole authority for sequence reset. Constructors still publish off before
readiness can enable restriction. Withdrawal, replacement, stale epochs, failed
writes and consumed arrival proofs have actual adapter regressions.

[Independent review](shared-re/ordering-review.json) closed the source change;
[focused tests](shared-runtime/ordering-validation.json) passed, including a
72.023-second race run. [Candidate3](integration/candidate3.json) then passed the
full Go suite, staticcheck v0.8.1, 576 Python tests (14 skips), implementation
formatting and diff checks. Its server SHA256 is
`e8bf56631a7bcdda03e7568ef5b0798b0c41d348f517463109dd267c6b7a6d32`.
Queen's ordinary cold retest and the first paired client are released on this
binary; the second paired account remains held until Queen finishes.

The [Dust Palace follow-up](strikes/dust-palace-door2-followup.json) also resolved
the earlier second-door boundary from full-resolution retail footage: the earned
exit clears restriction and Overwatch rearms it. This confirmed existing policy;
only its explanatory comment changed.

## Candidate3 Citadel acceptance and death-routing finding

The unchanged client-only restart recovered from the first pre-Current loading
stall. Normal Queen215 launch and qualified travel reached actual Citadel32.
Native restriction enabled correctly. Independent decoding shows target F12
Started preceded Current by17.954ms, followed by an off constructor and correct
Playing map4/B0true publication without requiring another Started report. See
[the entry receipt](shared-runtime/native-diagnostics/queen-candidate3-accepted-entry.json).

Actual local enemy damage then killed the player without combat assistance.
Primary F12 reported map4/loadEpoch0/sequence4 Ready+Started+Dead, but the death
incident arrived only through the current-world connection. The existing ambient
route persisted statistics without checkpoint qualification, leaving restriction
on and the timer idle. This is a shared lifecycle routing defect, not an activity
policy failure or a recovery pass. The preserved trace and consistent database
permit offline regression work; the live client can be stopped and its account
released for paired formation. The fix must qualify the exact admitted primary
life, handle revive/respawn as well as death, and deduplicate reports across
connections without granting ambient events encounter authority.

## Shared player lifecycle correction and final code validation

The current-world path now retains bounded evidence for an exact authenticated
primary life, joins it to committed primary player state, and routes qualified
death/respawn through the primary checkpoint owner. Original hardware captures
show both incident-first and state-first ordering; a zero sensed CharacterKey
does not replace authenticated identity ownership. Duplicate incidents, queued
live-state updates, repeated lives, failed publications, replacement, policy
changes and shared-scene advancement have actual adapter regressions. Existing
Guardian/non-checkpoint behavior and ordinary ambient statistics remain separate.

Candidate5's full suite caught an authoritative primary respawn being swallowed
while an already-owned countdown publication was pending. The correction retains
the existing exact controller's clear/retry operation before applying world-only
corroboration requirements. The original failing test remains unchanged.
[Candidate6](integration/candidate6.json) passed the full Go suite (BAP136.251s),
staticcheck v0.8.1, formatting and diff checks. Its normal server SHA256 is
`ed18963741d88c57869b017392fae29452b4acff79fa157aa0f78ac1ec7f94ad`.

The expanded race suite separately exposed a cold fixture setup timeout. Two
failed runs and a bounded stack located catalog JSON decoding before the first
countdown publication. Real admission already loads that catalog before marking
the scene active. Candidate7 changes only the test fixture to preload the same
catalog before its unchanged ten-second operation context; no production input
changed and no synthetic player state was added. The exact expanded race suite
then passed28 tests in81.671s. See [setup review](shared-re/clock-fixture-setup-review.json)
and [final race receipt](shared-runtime/lifecycle/clock-setup-race-validation.json).

The candidate6 executable is released for paired native checks. Candidate7's
production-equivalence proof also preserves the independently reviewed Cayde
and Undying private continuation binaries and unchanged earned fixtures.
Their native account release still follows the paired trial and Queen recovery
retest. Native recovery is not claimed from these source/fixture results.

## Paired entry findings and parallel recovery checks

Candidate6 completed actual native fireteam formation, shared Orbit, ordinary
Dark Within165 launch and qualified travel to Current64 on both clients. Both
native restriction predicates enabled. The guest deployed Ghost, but the host
reported a typed2805 whose Subject identified the reporter and whose Player
identified the guest. The older equality guard rejected it, leaving the door
closed. A hop beyond that closed door was explicitly rejected as progression;
no death/recovery case passed. See [native diagnosis](shared-runtime/native-diagnostics/pair-candidate6-ghost-door-diagnosis.json).

The same trial showed25 shared scene changes for each player traversing the
three scenes once. Unchanged Current reports replayed old arrivals as another
member advanced. The fix consumes each actual admitted Current occurrence,
including matching-scene no-ops, without consuming sparse readiness evidence.
Genuine return visits, new admissions and reset epochs remain new observations.
Its five-leaf source and15-test race run passed independent review; combined
validation and the native retest remain separate. See [review](shared-re/scene-observation-validation-review.json).

The mixed-player interaction fix is still under review, including one-shot F4
and2805 delivery while an earlier publication or acknowledgement fails. The
shared generic ownership decoder is unchanged. Read-only caller audits identify
other possible mission-scoped reuse, but do not establish native failures there.

Both paired clients eventually idled to Orbit and were stopped with their
evidence preserved. Accounts were explicitly released temporarily:7KC for the
normal candidate6 Queen recovery check, and vzMF for the already reviewed
candidate6 Undying continuation. The paired trial will reform on the next
coherent reviewed build after these bounded checks release their accounts.

## Candidate8 broad regression gate

The combined scene/Ghost source passed formatting, staticcheck and build, but
the full suite found14 top-level BAP cold-entry/reentry failures. Other packages
passed. [Candidate8](integration/candidate8.json) preserves every failing test
and the original log hash; this executable was not released to native testing.
Scene entry had acquired restrictions appropriate to final Darkness publication,
while some scripts establish their readiness during entry itself. Explicit
Resume on an already observed manager also needs a scoped restoration demand.
The shared owner is correcting these cases against unchanged existing tests.

The separate Ghost tranche passed49 focused and49 race rows. A negative control
restoring the former publication-busy rejection failed all four single-input
order/writer combinations, showing that these tests detect loss of the native
one-shot input. The broader race selection also found a direct Warmind fixture
calling input/drain without the production activity event lock. Its minimal
test-only correction retains the lock through deadline cleanup and preserves
all behavior assertions. See [Ghost validation](earth-moon-story/ghost-candidate8-validation.json).

The normal candidate6 Queen retest accepted actual enemy death, the four-second
countdown and explicit native restriction clear. It then remained in checkpoint
reset without rearming or regaining control. That failure is preserved for exact
handshake diagnosis and is not counted as native recovery acceptance.

## Candidate9 integration and Undying recovery

[Candidate9](integration/candidate9.json) combines the reviewed Ghost interaction,
scene observation/explicit Resume and sparse checkpoint-acquisition fixes. All
Go packages passed (BAP140.307s, game30.569s, DB30.628s), staticcheck v0.8.1
passed, and all1702 implementation Go files passed formatting. Each focused
race tranche passed with an independent source/log join. The released normal
server SHA256 is
`15f1bd4f01b79eb9c162a747c90cc7f9da17b6aa460f814e338f798d7cc3fae6`.

The revised scene logic keeps scene restoration separate from final Darkness
publication readiness. Its own actual-Current freshness floor prevents stale
A→B→A player reports, and a local explicit Resume demand preserves reconnect
restoration without letting unchanged peers replay an old scene. All14 original
cold-entry/reentry regressions pass unchanged.

Queen's actual later Goal3 report independently proves that the requested slice
was reached. Native producer analysis further establishes acquisition states2,3,4,
with state2 not guaranteed to be emitted. The narrow planner fix accepts that
explicit set only inside the already-begun, fully qualified acquisition tuple.
It leaves initial admission and all target/clock/generation/purge/write guards
unchanged. The original captured sequence fails against the prior planner and
passes against the correction. See [native proof](shared-re/queen-checkpoint-acquisition.json)
and [source/test review](shared-re/queen-checkpoint-acquisition-validation-review.json).

The reviewed private candidate6 Undying continuation established actual lower104
restriction, ordinary passage into200, one enemy-fire death, restriction clear,
one retry, fresh native rearm and2.210m of ordinary post-reset movement. The
earned lower clear and53 kills remained; no new strike awards were added. The
first route's unsuccessful fall survey was a navigation limit, not a recovery
pass. The second run used known floors and the open earned gate to reach real
enemies. See [native receipt](strikes/native-undying-run2/receipt.json) and the
[independent handshake comparison](shared-re/queen-undying-checkpoint-comparison.json).

Queen9 and Cayde6 are now separate targeted trials; the stopped paired9 harness
will start after both accounts return. Those native outcomes are not inferred
from the passing source checks or Undying's distinct recovery path.

## Candidate9 native scheduling and Cayde navigation correction

Queen9 now uses the released vzMF identity. The paired9 guest7KC has started;
its host remains stopped until the bounded solo checks release vzMF. Cayde's
private continuation is being rebased to candidate9 for the same account, with
an independently reviewed, disposable external-identity swap if required.
No account or character entities will be merged.

The apparent missing Cayde card was not established as an availability defect.
The earlier search inferred a Director location from physical Spire geography.
The installed Director book instead places the ordinary238 card at a purple
star already visible in those screenshots. The post-change selected-reference
wire did contain the changed eligibility fields, so another projection retry
would not address that navigation error. The two unnecessary eligibility
overrides have been removed with a proper SQLite backup and full table audit.
The original incomplete pre-change WAL backup remains a disclosed historical
limitation; an inverse reconstruction is not treated as that missing backup.

## Queen9 acquisition result and working lessons

The [Queen9 native receipt](venus-mars-story/native-queen/candidate9-native.json)
confirms the State3 acquisition correction: the server sends Load2/Goal3 after
the captured client State3. Recovery subsequently stalls before the actual
Current/Requested swap and fresh player report. Goal0 by itself does not prove
that swap; the completion guard remains intact while its prerequisites are
traced. The trial is stopped and its account released.

[Implementation and validation lessons](lessons.md) separates protocol defects
from navigation/tooling errors and records checks that would have found them
earlier. It does not promote the incomplete Queen recovery into acceptance.

## Cayde9 scoped native acceptance

The [Cayde9 receipt](ttk-special-story/native-cayde-candidate9/receipt.json) and
[independent lifecycle review](ttk-special-story/native-cayde-candidate9/independent-lifecycle-review.json)
establish ordinary238 launch, unrestricted earned climb, restricted Echo fight,
an actual enemy death, explicit clear, completed Current/Requested swap, a fresh
alive player epoch and rearm. The native map is1; scene index and named-spawn
slice are8. These fields must not be conflated.

The character remained exposed through an unintended long no-input observation
interval. Fifteen distinct new-life deaths explain the increase from five
inherited deaths to twenty; the trace does not show stale death replay. The
first later death occurred40.456seconds after fresh alive readiness. Ordinary
post-reset movement was not checked, and no full mission completion or reward
claim is made. Both owned containers and the emulator are stopped. The paired
trial now owns both available accounts.

## Candidate10 auxiliary checkpoint servicing

[Candidate10](integration/candidate10.json) passes all Go packages
(BAP147.293s, game26.864s, DB30.049s), staticcheck v0.8.1 and formatting of
all1704 implementation Go files. The exact binary SHA256 is
`6ac7ac28050d5308abd7cf3686c121cac13377694eeb02d26007836446470f25`.
The focused and broad checkpoint cases pass. Initial race runs exposed cold
metadata decoding inside an existing ten-second admission-test deadline; the
established fixture-only catalog preload preserves the deadline and assertions.
The affected normal and race reruns pass5.700s and71.285s, with unchanged
production inputs. The [independent validation join](shared-runtime/native-diagnostics/queen9-auxiliary-validation-review.json)
retains the failed runs and verifies the exact source and log lineage.

The correction preserves Queen's exact source-owning world connection during
checkpoint reset and retains its one-shot early request until acquisition.
Actual writer tests reject queued output after cancellation or replacement
while allowing a valid write during unrelated activity-lock contention.
Queen's adjacent manager owns224, not32; its target handoff is not silently
reclassified as another source owner. Native recovery remains to be checked.

The new tracked fixture sanitizes unused opaque C0e fields, retaining original
lengths and hashes for provenance; it does not claim those sanitized bytes are
identical to the original packets. Other required schema bodies remain exact.

A separate read-only audit confirmed early-request loss in authored auxiliary
connections too. Historical test resends and successful differently ordered
captures do not establish a retry guarantee. The next change will reuse the
same request/receipt machinery with the authored connection's ownership proof.

### Participant-local policy and coupled recovery follow-up

Candidate9 now accepts the guest-initiated Ghost interaction and actual door
passage. One guest death with the host alive did not cause a shared wipe. The
host subsequently idled to Orbit and stalled in Settings during an attempted
Character Select; that is not a completed intentional departure trial. The
guest successfully used ordinary Square respawn and demonstrated movement.

A separate actual backtrack exposed a policy defect: the stationary host in
Current64 changed restriction on/off/on as the guest traversed56/48/64. The
shared script scene is not an individual participant location. Earth/Moon owns
an explicit participant context and a coherent checkpoint target fix; independent
review also found shared-scene vetoes in death qualification, arm, interruption
and retry. Fixing only presentation would leave a restricted survivor without
recovery, so both changes are one acceptance boundary.

The seven-leaf authored auxiliary request extension has passed focused, broader
and both race groups (all19 affected methods), with independent source and
validation review. See `venus-mars-story/bound-auxiliary-validation.json` and
`shared-runtime/native-diagnostics/bound-auxiliary-validation-review.json`.
It is frozen pending the next coherent combined build. Queen10 remains approved
for its separate targeted native recovery check once the pair account is released.

### Queen10 first-cycle result and coupled script review

Queen10 reached ordinary215, Current224 and the Citadel Current32 using the
qualified route and ordinary boundary crossing. Native restriction was on; a
real Vex-damage death cleared it and began reset. The first cycle did not reach
final Current/fresh player/rearm in the bounded observation. Two departed-world
withdrawal errors make exact auxiliary admission ownership the next offline
regression target. This is not a recovery pass or evidence to broaden authority.
The original trace prefix and a consistent database were preserved by the owner.

Independent script review is checking every managed recovery family. It found
a pre-existing Shadow Thief board interval with registered restriction and
checkpoint support but no death-interruption eligibility; the qualified modern
path will be covered without broadening historical unstamped events. Shadow
Call also needs its forced timeout to supersede a pending death target. Two
mechanical unbraced cancellation guards introduced during helper migration were
caught before release and are being corrected with stale-event regressions.

Pair9 has now stopped all owned clients/server. Its guest also idled before
the promoted-slot next-death check, so that boundary remains unaccepted. The
next trial will use a private bounded movement/milestone supervisor; production
timeouts remain unchanged.

### Combined recovery implementation and candidate12 integration

The participant-local restriction and checkpoint work is now frozen and
independently reviewed. Each participant's admitted Current determines its
restriction; the shared script's latest scene does not move other players.
Checkpoint targets retain the qualified local scene and earned encounter phase,
while a Current occurrence prevents an A→B→A trip from reusing an old life or
publication. Ordinary revival and Resume retire transient death targets without
erasing earned gates. Shadow Call's forced failure remains distinct.

The script audit covers 55 managed checkpoint kinds across 107 activity aliases.
It corrected the Shadow Thief board death path, cancellation guards in Will and
Undying, and Resume cleanup in the legacy Lair adapter. Dread Patrol remains
explicitly unrestricted; its helper adaptation does not create a Darkness Zone.
This is source coverage, not a claim of native playthroughs for every alias.

Two transport fixes are grounded in retained native inputs. The actual Dark
Within release sequence must reach the armed checkpoint before ordinary group
crossing handles it, including after a historical participant has departed.
Only exact owned C19/C20 releases take that path; malformed, foreign and C1a
traffic retains ordinary routing. Queen10 released its source before sending
its unbound entry request. The fix retains only a proven, whole-committed release
from that exact source and operation; it does not admit an unrelated connection.
The split-party fallback clears restrictions for a positively all-dead party
whose maps cannot share a retry, allowing ordinary respawn until fresh readiness.

Candidate11 passed staticcheck, build and formatting but failed combined tests.
Two lifecycle expectations retained a transient checkpoint target after revival;
a third fixture qualified a death before establishing its initial actual Current
occurrence. The fixes assert the target before retirement and preserve the
remaining earned-state checks, and initialize Current through the real handler.
The Last Array mutation test's textual anchor changed during the helper migration;
its repaired anchor still traps both mutants while the controls reach recovery.

Candidate12 contains these corrections and the exact-owned release prefilter.
Its 3,040-file source copy is verified; full Go tests are running. Staticcheck
v0.8.1, server build, all 1,715 implementation Go files' formatting and diff
whitespace checks pass. Native release remains held until the combined tests
pass. The remaining lifecycle race setup timeout is separately traced to cold
immutable package JSON decoding inside the admission deadline; a fixture-only
preload is being checked without changing production deadlines or assertions.

Candidate12 full Go tests passed in178.946s. The released server is
`515504164642fd5649f135313742df7365d3bb88f600a0bb8cf961385b9ef905`;
see [the combined receipt](integration/candidate12.json). Queen receives the
shared vzMF account first; the pair may prepare its independent7KC client.

The final lifecycle fixture preload passed all16 normal tests in4.326s and
race tests in54.089s. The original cold-race stack identifies immutable package
JSON decoding, rather than a lifecycle wait or lock, inside the first request.
[The test-only overlay](integration/candidate12-test-overlay.json) verifies every
source file against candidate12: only that five-line preload changed, leaving
production and all deadlines unchanged. Native reset and pair acceptance are
still separate pending boundaries.

### Queen12 partial result: exact old release claim acknowledgement

Queen12 reached actual Current32 through the known three-hop route and ordinary
crossing, with native restriction on. A real enemy death cleared restriction
and displayed the reset sequence. Recovery stalled before fresh Current/player,
rearm or ordinary control. The exact first failure prefix and consistent DB were
preserved; both owned containers and the emulator were stopped, releasing vzMF
to the paired trial. This is a partial result, not accepted checkpoint recovery.

The source now progressed farther than Queen10. Independent wire review joined
source3 C20 frame1372 to whole-written S17 frame1377 (epoch1, 28 bits), followed
by C19 frame1378 and a disjoint S17 frame1379. After C0e1383 and Requested1387,
C1a1391 acknowledges exactly the first claim's mask, with no outside bits. No
S18 followed. The outer auxiliary reload handler rejected that acknowledgement,
and source withdrawal had already discarded its pending-claim lineage.

The correction is owned by the Queen worker and independently reviewed: retain
only that proven preleave claim and finish its acknowledgement, without granting
new authority. The next regression must drive the entire available outer-handler
sequence and check the actual acknowledgement publication. Candidate12 remains
immutable; the paired worker continues its same-scene acceptance on that build.

### Pair12 accepted entry controls and failed shared wipe

The two native clients formed a fireteam, returned to shared Orbit and launched
ordinary165. Independent binding joined host logical slot0/F12 index5 and guest
slot1/index6. Actual host Current64 received restriction on while the guest
remained in48 with restriction off. The guest's real unrestricted enemy death
used ordinary Square respawn and regained measured control. Both later entered64
with restriction on; the Ghost interaction and physical shutter passage worked.

Local disk exhaustion stopped the mirror while both games and the remote
canonical trace continued. Inactive reference media was copied to an approved
host and verified by SHA-256 before removing local copies, reclaiming about1.5GB;
[the archive manifest](integration/archived-retail-media.json) records recovery
locations. The mirror resumed from a verified complete prefix. A separate private
supervisor/mirror inode-contract mismatch was corrected without changing server
code, game state or production timeouts.

Real enemy damage then killed both players. The host showed the four-second
countdown, but the guest disconnected with Anteater and the host remained down.
No successful clear, final reset, fresh readiness, rearm or retry is claimed.
The native probe retained host restriction and a running timer afterward; the
initial visual loading impression was not a completed reset. The exact runtime
error was `checkpoint current sensor owner unavailable` while arming the guest.

The real guest is a view of a scene privately simulated by the host. The arming
path incorrectly demanded a local enabled simulator owner from every recipient;
the synthetic party fixture had incorrectly supplied one to both. Earth/Moon
owns the shared-authority/per-view recovery correction, with independent TTK
review, including coherent cohort preflight/failure handling. All three paired
containers and both emulators are stopped; both accounts are released. The
stopped trace SHA-256 is
`9f4cffb56bdb97896de8c0076f2cdc13ce7db0ee95d6f51eba091a6d9beddbc2`.
Same-room revival, successful shared wipe, split-party recovery and promoted-slot
next-life recovery remain unaccepted native boundaries.

### Queen second obligation and paired ownership integration

Queen candidate13 delivered the previously missing first S18, then rejected a second C1a for a different S17 already written to that same source. An ordinary two-claim exchange in the same native run independently establishes both obligations. The generic follow-up retains all delivered contributions while keeping the first-readiness barrier separate. Recovery remains unverified; the trial is stopped. See `shared-runtime/native-diagnostics/queen13-second-claim-boundary.json`.

Candidate14b isolates the reviewed paired simulator/recipient ownership fix and the old clock fixture identity correction from that ongoing work. Full combined checks precede paired native release. Source coverage and synthetic reset tests do not establish that a continuously non-simulating guest emits its native reset release.

### Candidate14c paired release

The full14b run found six failures outside the earlier name-filtered test selection. Three test-file corrections now supply the missing own identity, run the real ownership publisher after leader departure, and deliver actual reset/acquire packets rather than directly marking acquisition complete. Original assertions and operational deadlines remain. Production is unchanged from14b.

The complete BAP package passes1,807 top-level tests/6,799 result rows in153.528s, with no skips or failures; affected race and updated staticcheck also pass. Independent complete-tree hashes show exactly those three test replacements. Combined with unchanged other-package passes from14b, this releases14c for the two-player trial. See `integration/candidate14c.json`. Native reset remains a separate acceptance boundary.

### Candidate15 offline closure

The combined source includes the reviewed paired ownership changes, the three test-fixture repairs, and generic continuation of all whole-written old-source claims. It preserves the first-claim readiness barrier independently, including a first acknowledgement completed before withdrawal. Full Go tests pass in193.298s; staticcheck, formatting and build pass. The affected race selection passes44 top-level methods and100 subtests without races. See `integration/candidate15.json` and `venus-mars-story/multiple-claim-validation.json`.

Paired native validation remains on14c. Queen15 is prepared separately and waits for that trial to release its accounts; no native recovery pass is inferred from offline results.

### Paired14c reset tail failure

Both clients survived the reset transport without the previous guest disconnect. They reported fresh Current64 and owned Ready/Started in epoch1. The durable mission state records exactly one shared retry, with interruption cleared and earned Ghost state retained. Nevertheless both native clients remained on Restarting with restriction off; no post-reset control or rearm is accepted. The driver froze a consistent database and trace prefix before further changes. Earth owns the remaining-transition diagnosis, TTK independently checks native producers, and VM compares the outstanding auxiliary flow with the already-reviewed15 fix. Exact hashes and acceptance boundaries are in the coordination ledger.

#### Correction from the exact14c event journal

The preceding shared-retry inference was wrong. There is no checkpoint.retry event: the apparent state advance came from two legacy.observation.restarted events and a later scene.ready. Only fresh Current/player reports are accepted. The guest emitted C19 but no C20 in this reset window; the host emitted C20 and C19. That distinction is preserved as native evidence, rather than claiming a view-only guest emitted simulator abdication. Review now follows ordinary reconstruction interference and each recipient role's actual release obligations.

#### Full-envelope routing diagnosis

The later legacy-restart events belong to new primary reconnects after the stall; they did not initiate it. The original guest C19 has outer UnknownHeader1, and host C20/C19 have2. The checkpoint release router requires0, so these original requests take ordinary group-crossing handling. Earlier fixtures reused captured bodies but recreated zero-valued envelopes, hiding that branch. Native header semantics and each role's release producer are being recovered before changing acceptance. The guest was view-only at its C19, then received and lost a temporary simulator grant later; it was not continuously view-only throughout the reset.

### Candidate16 full-envelope correction and follow-up

The complete native envelope regression now reaches Load4 and one shared retry offline, retaining the initially view-only guest’s actual C19-only release and same-epoch readiness. It does not claim the absent native Extra0 or successful in-game reset. Focused tests and race checks pass; three independently restored old behaviors each fail the captured regression. See `earth-moon-story/pair-native-envelope-validation.json`.

The full suite found five cases requiring fixture initialization or expectation corrections; independent review preserves their original door, stale-report and replacement invariants. Review also found a separate real gap: matching C11/F12 reports from a foreign map could release the target checkpoint. The original candidate16 fails the new negative control. Candidate17 will bind readiness to the armed target map. Native16 remains held.

Queen15 now acknowledges both old-source claims natively, but stalls before source preload. All77 selected requests replay successfully in order on unchanged15. An independent contention control demonstrates a lost automatic continuation wake, while explicitly invoking the existing resumer succeeds with unchanged authority. This is a proven scheduling bug, not yet proof of the native stall’s cause. Its correction and review are a separate lane. Both native trials remain stopped.

### Candidate17 released for paired reset validation

The target-map correction and minimal fixture repairs pass the complete Go suite in189.221s, pinned staticcheck, formatting and build. Affected race checks pass in94.296s; independent review confirms exactly seven intended changes over16 and the old-negative/new-positive map regression. The exact staged binary is released for paired native validation. Neither test success nor this release constitutes native reset acceptance. See `integration/candidate17.json`.

### Candidate18 continuation worker validation

The retained Requested now schedules an exact-owner continuation through the existing publication timer. Activity or intent lock contention no longer drops its sole wake; cancellation, replacement and completed publication retire only that work. The original contention test now publishes automatically without another client packet. Source review and affected race controls pass; full Go tests pass in210.057s alongside staticcheck, formatting and build. See `integration/candidate18.json`. Queen’s native stall causation is not established by this isolated scheduling proof; its focused retry remains queued behind paired17.

### Paired17 inactivity and candidate19 cleanup correction

Paired17 reached the earned Ghost state at revision13, then one client explicitly returned to Orbit for inactivity before any deliberate deaths. This is a harness failure, not a checkpoint result. Both clients were stopped; the corrected private supervisor requires fresh real digital and stick input. A new earned-state binder was rejected as more work than the established one-minute route. See `shared-party/native-candidate17/receipt.json`.

The departure exposed a separate inert terminal C15 shape rejected after an owned completed leave. Candidate19 accepts only that fully cleared shape behind unchanged ownership guards; the exact packet fails old18 and passes fixed19. Focused tests, race checks and independent review pass. The complete Go suite passes in209.825s, with staticcheck, formatting and build also passing. See `integration/candidate19.json`.

### Queen18 transport-lifecycle correction

Queen18 had one actual restricted enemy death, native countdown and restriction clear, but remained on Restarting. The trial was frozen and stopped. Fresh independent review corrected the supposed missing-preload boundary: context2’s Requested32 is rejected and closed at21:10:06.739; source3 closes at06.781, before primary acquisition at12.851739. A closed source correctly has no later preload obligation. The selected-message replay omitted transport closure and tolerated the earlier error.

Isolated lifecycle controls confirm that context2 cleanup alone still allows source3 preload, whereas source3 closure correctly retires its pending request without cancelling primary recovery. The close initiator is unproven. Work now targets the earlier post-leave Requested message’s actual role and semantics; a live request is not covered by candidate19’s fully cleared terminal no-op. See `shared-runtime/native-diagnostics/queen18-transport-lifecycle/receipt.json` and `venus-mars-story/native-queen/candidate18-native.json`.

### Candidate19 first shared wipe accepted

Two real enemy deaths now complete one shared checkpoint retry on the same live
party. Independent review joins the exact `strike.checkpoint.retry` journal event,
each admitted player's fresh map8/epoch1 readiness and actual Extra0, and both
native probes changing ON → countdown → OFF → ON. Both clients remain connected
and respond to measured ordinary movement after reset. The simulator sends C20
and C19; the view-only peer sends C19 without C20. No health assistance or enemy
writes were used. See `earth-moon-story/pair19-first-shared-wipe/receipt.json`.

This accepts the first shared-wipe boundary, not the remaining same-room revive,
split-party fallback or leader-departure cases. Those continue on the same pair.

Queen18 analysis separately established that its post-leave C15 is a cached
descriptive delta and that the old auxiliary socket's short closure matches the
native leave-expiry path; keeping that socket alive is not the recovery goal. A
faithful primary Requested32 control now proves a server publication omission:
the armed checkpoint returns before the ordinary public-peer update, retaining
Requested224. The fix will retain a target-only effect through whole-written
delivery and schedule it with the existing publication worker. Native Queen
recovery remains unaccepted until a reviewed combined build crosses this boundary.

### Public-world handoff candidate20c

The target-only public-peer effect now survives the original one-shot Requested,
failed/cancelled writes and busy publication locks without another client packet.
It commits only after the whole-written target delivery and primary acquisition;
later ordinary selection, including A→B→A, retires the old effect. Independent
source, native-fixture and race reviews pass.

The combined full suite found one obsolete expectation that a descriptive
post-leave snapshot must error. Exact reproduction showed silent success with
no core, admission, checkpoint proof, queued output or state mutation. A test-only
repair preserves those authority boundaries. Full BAP now passes in204.358s;
all other packages passed unchanged in20b. Staticcheck, formatting and the
production build pass. See `integration/candidate20c.json`. The unchanged20
production binary is released for the finite Queen trial; native recovery is
still a separate gate.

### Paired post-retry interaction and object lifetime

After the accepted shared wipe, a centered new-simulator Ghost interaction
produced no prompt or native interaction report. Both constructors and player
tokens were delivered and consumed. A later inactivity exit is a separate
harness failure; small periodic movement did not prevent it. Both clients and
the server are stopped, with each evidence boundary preserved separately in
`shared-party/native-candidate19/`.

The captured fixed-object authority reused generation1 after reset despite
acknowledged generation1 before it. Native creation requires a strictly newer
generation in the recovered path; the generic reset deleted the allocation
history before constructing again. An actual-envelope regression fails the old
behavior. A shared lifetime repair is underway, including legacy consumers that
hard-code generation1. The absence of a predeparture applied entity snapshot
prevents claiming this is the sole cause before a targeted native retry.

### Object-lifetime candidate21b and Queen availability finding

The generic fixed-object lifetime change passed focused and race checks and
independent review. A structurally invalid Warmind fixture was repaired without
relaxing production ownership checks. The full BAP suite then passed in213.651s;
other packages passed on the identical production source, with staticcheck,
formatting and build passing. See `integration/candidate21b.json`. The paired
trial is released for actual Ghost interaction and remaining party recovery
cases; source success is not native acceptance.

Queen20 still failed recovery. Comparing initial entry with reset exposed a
client-visible membership difference: explicit State3/4 produces Ready=true on
normal admission but reset retained Ready=false. Native analysis connects that
member availability to local world-slot fallback and creation. The bounded fix
uses the ordinary availability predicate without relaxing player readiness,
Current, checkpoint completion or ownership barriers.

The earlier public-peer metadata fix established metadata consistency but has
not established a production consumer that causes native reconnection. Its
necessity is being reassessed separately; it must not be treated as proof of
the recovery mechanism.

### Availability correction and candidate23 offline closure

The Queen membership correction now shares ordinary State3/4 availability
semantics. A full-suite regression found that the first implementation echoed
unchanged coalesced retransmissions. The original 420 event-order cases and
Refinery idempotence assertion were preserved; the correction publishes the
extra coalesced update only when the acquired member's Ready value changes.
Whole-write failure freezes the same receipt and does not commit availability
early. Fourteen affected methods and 831 test/subtest rows pass normally and
under the race detector. The complete BAP suite passes in203.402s; unchanged
other packages passed candidate22. Staticcheck, build and all1728 Go formatting
checks pass. See `integration/candidate23.json`.

The candidate20 checkpoint-only public-peer metadata mechanism has been removed
after independent consumer review found no production client consumer for its
checkpoint effect. Ordinary public-world publication and source retirement
remain, as do the separately established auxiliary continuation, post-leave
snapshot handling and object-lifetime changes. The failed Queen20 result remains
recorded; these offline checks do not claim native recovery.

### Queen admission/retry and candidate24b offline closure

Queen23 reached fresh world-service connections after the availability fix,
then failed at two newly observed boundaries. Historical retired rooms still
carried reservation bits and were incorrectly selected as implicit admission
candidates. The original primary also rejected a changed requested-transition
version during the same-target loading retry. Native analysis establishes that
this version can change independently of the checkpoint operation clocks;
it is not an immutable reset identifier.

The admission fix excludes retired hosts only from implicit reservation lookup.
Explicit reclaim and live guest-owned reservations remain supported. The retry
fix accepts a nonzero version change only in the acquired, unloaded, same-target
window and mirrors it into membership. It does not manufacture Current, player
readiness or checkpoint completion. The captured input and affected controls
pass normally and under the race detector, with independent source/evidence
review in `shared-runtime/native-diagnostics/queen23-admission/`.

A separate fresh-participant regression demonstrated that Dark Within's earned
Ghost/door state was absent from a newly admitted scene manager. Its adapter now
projects understood stable earned object/objective state after that participant's
actual arrival and readiness. It does not replay actor restarts or reward/event
history. Same-runtime replacement continues to retain its existing authority.
See `earth-moon-story/legacy-latejoin-restore/`.

Candidate24's full BAP invocation failed exactly two older tests that required
this request version to remain immutable after acquisition. The original
failure is preserved. Candidate24b changes only those tests, retains their
operation/foreign-reference/epoch guards and checks the supported version-only
membership update plus invalid zero. Its affected normal/race checks and final
staticcheck/formatting pass; all other BAP methods passed candidate24, and other
packages passed the unchanged non-BAP source. This is a composed validation,
not a claim that a new full-suite invocation passed. Production24's binary is
unchanged. See `integration/candidate24b.json`.

The finite Queen24 death/reset trial is released after this offline closure.
Paired candidate21 already independently passed a shared wipe, both clients'
rearm/control, restored Ghost use and ordinary passage through the raised door.
Successful survivor revive, split-map recovery and promoted-member recovery
remain separate pending native cases. Their private continuation selects only
the exact previously earned instance and preserves the original database;
normal production admission and travel must establish the actual scene state.

### Queen24 native recovery accepted

The second Queen24 setup passed a complete bounded reset: actual enemy death,
countdown, explicit restriction OFF, fresh normally issued world admission and
baseline, actual Current32/State5, fresh owned player Ready/Started, Load3→4 and
actual Extra0, followed by restriction ON and0.944m ordinary movement with fresh
traffic. The frozen DB records one death and exactly one retry, with interrupted
and restore-needed state cleared. Independent review is recorded in
`shared-runtime/native-diagnostics/queen24-native-review/receipt.json`; the native
receipt is `venus-mars-story/native-queen/candidate24-native.json`. All owned
processes stopped and the account returned before paired testing resumed.

The first attempt stopped advancing before either helper could affect it; its
health journal has no writes and traffic was already quiet before the first
hop began. It is preserved as an unresolved native setup stall, not a checkpoint
failure. The successful attempt explicitly checked input and traffic before
starting the known route. Its request version stayed6 through completion, so
it does not independently exercise the earlier same-target version retry. That
case remains grounded in its actual failed-run input, native producer analysis
and regression coverage.

### Fresh earned-state shutter restoration: paired and solo negative

Paired private24 resumed the exact accepted revision31 database, with fresh
connections and normal56→48→64 travel. Both clients received the earned open
target, but the shutter remained closed and ordinary input did not pass it.
No additional death/retry was recorded. Solo private24 reproduced this with
the same binary and fixture, so multiplayer is not necessary for the failure.

The guarded read-only device probe found the exact authored door bound, live
and enabled. Both reads showed channel2 current and target equal1, revision1
and immediate0. Thus delivery and unfinished interpolation cannot explain this
negative. The group pointer exists and the raw wrapper-ready field is false;
that field is not yet established as abnormal for this device. Native group,
animation and collision application remain under investigation before choosing
a production fix. No guessed immediate/gen/delay command was introduced.

See `shared-party/native-candidate24-earned-continuation/receipt.json` and
`shared-party/native-solo-candidate24-earned-door/receipt.json`. The solo first
read was30.411s after actual64 and the second22.396s later, rather than the
planned four seconds. Both were already at target; no interpolation-progress
claim is made. Evidence froze75.973s after64 and all owned processes stopped.
The accepted paired21 shared reset, Ghost interaction and passage remain valid;
this negative concerns fresh earned-state reconstruction.

### Bounded door research and full-suite follow-up

The exact physical shutter is a separate device in the controller's named group.
Native group forwarding checks the physical entity's own authority bit; the
controller probe does not establish physical target or motion. The cold private
saved-ID fixture has no normal production launch equivalent. No actual fresh
participant joining a live canonical runtime has been shown to fail this gate.
The typed group/placement/consumer findings and applicability limit are recorded
in `ttk-special-story/solo24-physical-door-group/receipt.json` and
`earth-moon-story/legacy-latejoin-restore/native-candidate24-earned-door/applicability.json`.
No guessed F5 replay, delay, immediate update or generation change was added.
Remaining fireteam checks resume from a normal fresh production mission and
actual Ghost interaction, independently of this private reconstruction limit.

The complete `go test ./...` invocation on candidate24b passed in214.828s.
`integration/candidate24b-full-go-tests.json` records its exact source hashes and
log hash. Candidate24tools has identical Go source; this replaces the earlier
composed-only test status without altering candidate24's historical failure.

### Normal production24 party checks and promotion failure

Normal fresh missions on the unchanged production24 binary accepted actual
Ghost use and raised-door passage. The successful revive used a real enemy
death, actual super/controller combat to clear nearby Thralls, a real held
revive interaction and the native notification on both clients. The revived
player's own state changed dead→alive and ordinary movement measured1.0055m
with fresh traffic; no shared retry occurred. Survivor assistance was stopped
and original limits restored with guarded readback.

A forward-route split established simultaneous native restricted=true for the
player in64/map8 and false for the player in48/map6. The inside player died to
an enemy while the outside teammate lived, used the native Respawn action and
regained ordinary control (1.1896m). The teammate then regrouped through the
known forward route with the earned shutter open. No all-dead overlap or native
OFF edge was captured; the stronger incompatible-wipe fallback stays an offline
case. A reverse navigation attempt is not evidence of a server defect.

The real leader Change Character then exposed a supported-path failure: the
remaining player showed a sole native roster and departed-member notification,
but its next real death did not start a countdown/reset. The recorded combat
classification retained solo=false/teamWipe=false/checkpointWipe=false. Full
ordered traffic was frozen before any manual respawn; both clients and server
were stopped. The initial independent join finds connected mask2 with stale
reserved mask3 after a matching received reservation-release message. Source
diagnosis is in progress; this does not invalidate the separate accepted cases.

See `shared-party/native-production24-remaining/receipt.json`. An earlier revive
attempt failed due knockback and then guest inactivity. A normal Tower regroup
recovered the existing sessions; prearranged death→super→revive controls avoided
that delay. Routine recoverable navigation should preserve healthy sessions;
stop/freeze for actual identity, protocol or reset failures.

### Promotion repair and final targeted native acceptance

The actual production24 sequence exposed two independent solo-recovery vetoes:
a valid C0d echoed a written membership revision above canonical room revision,
and the main participation report still listed the positively departed account
at the next death. The shared repair validates releases against the exact live
core's successful-write high-water. A separate private publication floor orders
reservation renewals without changing semantic revisions used by frozen write
receipts. Only a precisely authenticated departed account with released
reservation and delivered solo membership may be ignored in a stale report;
unknown, live, pending and renewed members remain vetoes.

The original source fails the actual-handler/death regression. The first design
failed a broader withdrawal-receipt test and is preserved; the corrected design
and meaningful failure controls pass. Candidate25 full `go test ./...` passed
in220.263s. Candidate25b changes only an older test's input to use a genuinely
written membership serial, with normal/race verification; production is identical.
Final staticcheck, formatting and build pass. See `integration/candidate25.json`,
`integration/candidate25b.json` and the independently joined
`earth-moon-story/production24-promotion-independent/validation-review.json`.

The final normal production25 trial then accepted actual leader Change Character,
real guest release and solo masks2/2/2 while retaining logical slot1. A real enemy
death triggered countdown, OFF, fresh Current64/own F12 epoch1/map8 ReadyStarted,
actual Extra0 and ON. Native player/physics movement measured1.162766m under ordinary input,
with continued BAP keepalives; no assists were used. The frozen database has one death and exactly one retry,
revision25, interrupted=false and no pending commands. All owned processes and
both accounts were stopped/released afterward. Driver evidence is in
`shared-party/native-production25-promotion/receipt.json`.

The independent full-record decode found zero errors across848 C06 packets and
1919 records. The main report naturally became sole41.857s before the death;
this native run therefore accepts corrected release and promoted recovery, not
an isolated stale-report-at-death branch. That branch remains backed by the
actual production24 ordering and regression. The early departure screenshot is
a loading transition, not proof of a settled character-select menu. All-dead
incompatible-map fallback and precommit countdown cancellation remain offline
cases; no further live variant is implied by this bounded acceptance.

The final [independent native review](shared-runtime/native-diagnostics/promotion25-native-review/receipt.json)
accepts that bounded promoted recovery and records the natural-main timing and
control-evidence qualifications. The control window has native player/physics
displacement under ordinary input and continued BAP keepalives; it does not show
new C06/F12 gameplay records during the movement itself. Fresh owned life and
Extra0 are independently present earlier in the completed cycle. No further
source or native work is required for this scoped acceptance.
