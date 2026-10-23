# Read-only recovery review — 2026-10-23

Reviewed current Nexus, Shadow Thief, Dust Palace and Will of Crota recovery
adapters, their script handlers, common actor ingress/publication helpers and
focused tests. Will's owner confirmed its recovery design is stable while the
separate VO candidate remains in flight. No production edits, builds or test
runs were performed for this review. Earlier accepted test results belong to
their individual reports.

One concrete input-order gap needs the bounded runtime reproduction assigned
by root to the Dust worker. A modern checkpoint proposal can precede a required
actor's matching-generation retired-zero getter. The core can admit that C06,
but `AuthoredStrikeCommon.accept` rejects its script actor event while
`interrupted=true`. Each new recovery qualifier requires that the script actor
sequence changed during the input, so it cannot qualify this retirement.
The real checkpoint transport explicitly passes ordinary input through while
its countdown timer runs (`checkpoint_session.go:459–495`), so this order does
not require bypassing an armed reset's serving fence.
Cancellation retains the observation epoch; subsequent Resume has no new
qualified retirement proof to preserve before resetting observations. Existing
Dust checkpoint tests retire the unavailable Flayer **before** the proposal and
do not cover this order.

This is a normal lifecycle order, for example lingering damage after a final
player death followed by resurrection before a reload commits. Whether native
code subsequently retransmits an unchanged retired getter is not established;
this review does not claim that every such cancellation becomes stuck. The
root-assigned experiment must use actual current-generation C06 ingress after
the classified proposal, with living/retired twins, then cancellation and actual
Resume/readmission. It must retain earned peers, independent parents, living
actors and music, without awarding a death. A repair should follow the failing
case rather than broaden every actor observer or accept staged authority.

Relevant call chain:

- [Core actor generation admission](../../v2/internal/bap/authored_strike_actor_generation.go:25)
  and committed actor extraction feed
  [registered actor dispatch](../../v2/internal/bap/authored_strike_input.go:202).
- [Common script admission](../../v2/internal/game/scripts/authored_strike.js:24)
  rejects observation during interruption.
- The post-input sequence guards are in
  [Nexus](../../v2/internal/bap/nexus_recovery.go:105),
  [Shadow](../../v2/internal/bap/shadow_thief_recovery.go:160),
  [Dust](../../v2/internal/bap/dust_palace_recovery.go:139) and
  [Will](../../v2/internal/bap/will_of_crota_recovery.go:98).
- [Dust's existing checkpoint test](../../v2/internal/bap/dust_palace_second_pass_test.go:425)
  establishes the reverse order. The new reproducer is owned by its original
  worker; this review adds no oracle or fixture.

Outside that boundary, no additional concrete recovery defect was established.
All four paths use `missionAdmittedPlayerReady` and
`publishedStrikeCaptureAuthority`. They join fresh accepted script state to the
exact primary selection, scene, load epoch, core sense sequence and successfully
published generation. A later unrelated drain error does not erase committed
input. Same-command frozen retries use the existing immutable delivery plan;
generation/scene/attempt guards reject obsolete unprepared requests. New-life
acknowledgement remains separate from generic staged actor state. The scripts
grant no kill or terminal merely from retirement, and required F2 recovery
preserves independent F1 parents and peers.

`ResumeAllocation` is not a substitute for these explicit recoveries: it retains
an enabled published generation, including a required actor whose native entity
is unavailable. Likewise, cancelled-cohort recovery has different declaration
and terminal-receipt semantics. The repeated mission wrappers are not grounds
for a shared refactor in this pass; existing readiness and publication helpers
are already reused.

The checkpoint music matcher comparison is a compatible reuse opportunity,
not a demonstrated bug. Will and Echo already call
`authoredStrikePendingCohortCheckpoint`. Winter's local matcher checks current
scene, phase and epoch, while its caller separately fences completion; it omits
the helper's exact index and forced-failure checks. Undying retains authority
for any typed checkpoint-target map. The ordinary Winter/Undying scripts do not
set `checkpointRequired`, and valid target creation, cancellation, committed
retry and Resume constrain/retire the target. No reachable stale-map or forced
failure defect was found. The existing helper fits the proven same-scene
targets, but [checkpoint target production](../../v2/internal/bap/mission_checkpoint_target.go:13)
intentionally allows participant Current to differ from the party's last
traversal state. Preserve that distinction when deciding future reuse. Root
requested no forced matcher refactor or per-mission helper copies.

A supplementary read of the in-flight Sunless adapter found the same published
proof pattern, scoped to ordinary Crypts F2:7 and excluding Sword 289. Its
withheld-C12 original getter control establishes the conditional unavailable
life; it does not prove packet loss on an ordered stream. Existing terminal
admission during unrelated pending output is one concrete source of absent
terminal proof. The interrupted-before-retirement boundary also applies if this
pattern is reused; root owns its resolution.

Reviewed source hashes are in
[refinery-cross-lane-review-source-pins.json](refinery-cross-lane-review-source-pins.json).
Later worker changes are outside this snapshot. Cerberus cleanup was completed
only after a clean NAS archive extraction and verification of all 3,797 member
sizes/hashes; its separate receipt preserves that boundary.

## Confirmed runtime counterexample and shared follow-up

Dust's original owner subsequently reproduced the disputed order through actual
native-shaped C06 ingress. Both twins commit generation 1, sequence 30046 to the
core while the interrupted script remains at live sequence 30043/body 13.
Cancellation, exact duplicate raw replay and actual Resume/Started preserve the
living twin correctly but leave the retired twin unavailable at generation 1.
A later fresh retired getter alone does not renew it; another Resume then
creates generation 2. Earned Arc, living Void, independent parents and music
remain unchanged. Full exports are at the owned NAS
`assets/dust-palace/interrupted-order/writer-retired-{false,true}.json.gz`.
This confirms the conditional lifecycle defect without assuming automatic
retransmission of an unchanged native retirement.

Root approved one shared passive mechanism, implemented by the Dust owner under
an exact lease, with mission-specific opt-in. Independent design review supports
capturing already committed F2 records against current readiness and successfully
published generation, then recording availability separately from script combat
state. Cancellation retains that proof; true attempt/scene changes invalidate
it; the existing mission selector consumes it before observation reset. There
must be no actor-state mutation, death, quota, score, phase or reward progress
from passive capture. Current projectors still own new-life publication.

Two concrete integration cases were sent to the owner before implementation
review. First, a published generation 2 can retire during a hold before its first
new-life acknowledgement clears the old generation-1 request. Qualified passive
generation-2 proof must supersede that request; staged generation 2 must not.
Second, multiple accepted same-actor records in one C06 must be merged in packet
order: an earlier body-zero record followed by retirement with omitted body
cannot be dropped merely because the retained core sequence points at the final
record. Existing committed record/index proof should determine freshness. The
shared implementation and these controls are still under owner/root review;
this reviewer has made no production edits or test runs.

## Passive implementation design review

The shared draft uses a `TrackActorAvailability` opt-in validated against a
primary fixed actor's source identity. Under the session lock, one collector
joins committed record/index proof to current selection, service/resource join,
player identity, scene/load/readiness and successfully published enabled F2
generation. Ordered passive events are durable before unrelated output can fail.
The common recorder merges only received fields within the same generation;
new generations do not borrow old body values. The accessor suppresses an issued
request only for its exact life, so published generation 2 can supersede a still
issued generation-1 request. Living/new-life passive observations override old
retirement receipts. A fallback accepts only the owner's previously qualified
receipt and matching retained actor, preserving older journals.

New mission-specific retirement producers must be disabled once this shared
path is enabled. Their existing acknowledgement logic and saved-receipt handlers
remain. Otherwise an older weaker qualifier could turn a rejected shared
observation into a newly trusted legacy receipt. Each owner must apply that same
contract; generic `actors` state alone is not a fallback.

One review objection was withdrawn after checking the native schema. F2 schema
`808005d9` has a mandatory one-bit retirement field 10; the decoder retains its
zero value. Body field 8 is optional. Therefore a valid body-zero delta still
includes `retired=false`, and a later retire-only delta can omit body while
carrying `retired=true`. The existing parser remains appropriate. The source
assertion is in `a_kell_rising_actor_input_test.go:21–24`, and mandatory values
are decoded in `story_decode.go:150–164`. No absent-retirement semantics or
broader active admission should be invented for a malformed hypothetical.

The owner also identified that adding the new opt-in to the pre-existing active
authority-selection condition would narrow combat input as a side effect. The
review recommends removing that condition: the passive collector independently
checks successfully published generation, so it can reject staged evidence while
leaving the existing generic active observer unchanged.

Read-only inspection of the new focused tests covers passive state without
actors/kills/effects, qualified legacy-journal precedence, an actual-schema
same-packet sparse pair, first retirement of published generation 2 during a
second hold, repeat reset, staged/foreign-join negatives and proof retained
through unrelated failed output. Final owner execution and source pins remain
the release authority; this review does not claim to have run those tests.

A later consumer review found a separate order requiring a focused Dust control:
retirement during the proposal followed by actual Resume **before** explicit
cancellation. Dust's selector still returned on `interrupted=true`, then the
common observation reset retired the target and cleared the passive map. The
proof could therefore disappear before becoming a durable recovery request.
The other selectors either permit intent to be saved before reset or, in
Shadow's case, save first and emit after reset. The owner was asked to cover the
no-explicit-cancel living/retired twins and preserve the projector's interruption
and native Started gates. No production edit was made by this reviewer.

## Released shared source and consumer reviews

All seven released shared source/test hashes were checked against
`shared-actor-availability/source-pins.json`. The final source keeps the original
active authority selection unchanged and applies the additional fences only to
passive proof. No shared-mechanism blocker remains from this review. The Dust
owner reports the common controls and plain build passing, including passive
omission with the old local producer disabled. This reviewer did not execute
those runs.

All five consumer production diffs have now been read. Nexus and Will call the
shared accessor directly for their required final actor; Sunless enables only
ordinary Darkblade and excludes Sword 289. They copy the accessor's generation
and attempt, and retain no stale active-actor or prior-issued preguard. Shadow
enumerates its explicit five required identities, preserving active-phase and
earned-retreat predicates; it saves proof before reset and emits afterwards.
The old producer becomes ACK-only in every consumer, with legacy handlers kept
for saved journals. All continue to use their existing guarded projector.

Dust's exact-modern-hold selector correction is verified by its owner: the
direct-Resume old-guard control fails only the retired twin; the final
139-case/32-top-level cohort and production build pass. Its three production
hashes and complete owned pin file match current local source. Shadow's three
production files match its source-ready owner pins; its new test remains in
flight and has changed since that candidate pin file. Test-source review
includes first-ever held getters without active actor keys, both cancel and
direct-Resume orders, newer published-life retirement and repeat reset. No
remaining consumer source concern was found.

[Additive final review pins](refinery-passive-consumer-review-source-pins.json)
record the 15 consumer production files, released shared files, reviewed test
sources and owner-pin comparisons. Runtime validation for the other consumer
owners is still in progress at this snapshot; root owns their acceptance and
the final coherent suite. These are read-only source approvals, not a claim that
the reviewer ran those tests or validated native playback/retransmission.

Nexus subsequently reported 38 passing top-level checks, including all 20
previous Nexus tests plus three new cases, both accepted-owner/old-issued-guard
controls discriminating the intended assertions, and a plain production build.
All four of its final owner source pins match current local files. Dust's seven
final owned pins and all seven released common pins also match. Shadow's added
persisted-journal test source was reviewed separately; its initial candidate
test hash is deliberately not represented as a final match while that run is
still in flight. The additive pin file labels these validation boundaries.
