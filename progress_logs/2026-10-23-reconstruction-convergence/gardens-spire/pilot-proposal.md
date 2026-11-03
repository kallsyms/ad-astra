# Garden's Spire pilot proposal — deferred after review

The full original capture supplies the three previously omitted passenger
bindings. This is an evidence correction to the filtered second-pass export,
followed by a proposed producer/population refinement. No production edit has
been made. Root deferred this proposal pending the execution boundaries below;
independent review is retained in the final report. The current health/volume
anchors and VO/music policy remain intact.

## Exact independent joins

All references below are `f305afe6` in ordinary node197, warbase scene224.
[The evidence join](pilot-evidence-join.json) retains all24 S05 pilot records,
selected changed C06 fields, record extents/hashes and six source task hashes.
[All359 decoded pilot inputs](pilot-input-records.json) remain available, along
with the full1942-input/3002-nonpilot-record decode on NAS. Neither stream was
prefiltered by enabled/generation/authority-change before decoding; malformed0.

| Pilot / zero-demand parent | Source arrival → departure F56 | Attached F1 / positive demand |
| --- | --- | --- |
|32 `sq_dropship__pilot` /31 `sq_dropship`|117 `cps_colossus_enter` (`80d00704`) →118 `cps_colossus_exit` (`80d00705`)|16 `sq_lastline_top_a` (`80d007ce`), `[1]`, generation0|
|36 `sq_dropship_c2__pilot` /35 `sq_dropship_c2`|119 `cps_boss_a_enter` (`80d00706`) →120 `cps_boss_a_exit` (`80d00707`)|29 `sq_boss_wave_a` (`80d007da`), `[3,1]`, generation0|
|34 `sq_dropship_c1__pilot` /33 `sq_dropship_c1`|121 `cps_boss_b_enter` (`80d00708`) →122 `cps_boss_b_exit` (`80d00709`)|30 `sq_boss_wave_b` (`80d007db`), `[3,1]`, generation0|

Pilot32 does **not** carry `sq_bridge_b_a` (F1:12). Bridge A/B's duplicate fixed
member identities and their later B release remain outside this change.

## Complete relevant capture order

Frame order is retained, not converted to a server delay. C06 sequence numbers
below belong to each pilot, not a shared clock. All started pilot generations1;
all attached passenger generations1. Retirement disables the pilot and changes
its actor generation to2; the native reset subsequently acknowledges generation2.

| Stage | Pilot32 | Pilot36 | Pilot34 |
| --- | --- | --- | --- |
|Start, command revision1/cursor0|58455|60061|60470|
|Current-life C06 generation1 seed|58457 seq2|60063 seq2|60472 seq2|
|Arrival route operation0, empty arguments|58460|60070|60478|
|Arrival C06 path field2|58505 seq57 path1;58509 seq59 path2|60124 seq57 path1|60508 seq30 path1|
|S05 positive F1 + exact attached passenger vector|58511 F1:16 + pilot32|60127 F1:29 + pilot36|60516 F1:30 + pilot34|
|C06 fields5/7 cohort1/ACK1, field6=2|58516 seq61|60129 seq59|60518 seq32|
|C06 field6 returns1|58545 seq66|60140 seq62|60527 seq35|
|Departure commands revision2/cursor0; passengers cleared retaining generation1|58557|60147|60530|
|C06 path field2 advances|58559 seq68 path3|60149 seq65 path2|60535 seq37 path2|
|S05 arrival route op0, zero input, enums3/3|58562|60152|60538|
|S05 departure route op0, zero input, enums3/3|58564|60154|60541|
|C06 final path advance|58613 seq125 path4|60186 seq122 path3|60576 seq95 path3|
|S05 disabled generation2, commands reset, null route, passenger generation0|58616|60189|60578|
|C06 explicit generation2 reset|58618 seq131|60191 seq128|60584 seq100|

The original trigger49 `pt_bridge_spawn_close` occurs58453 before pilot32 starts;
trigger48 `pt_bridge_spawn` occurs58468 before its path2 and passenger demand.
The source binding is separately present in `gardens-spire-source-contract.json`.
Boss start anchors remain best-effort current11/6 quantized BODY policy; these
records do not establish the exact retail health-start callback.

Every arrival has ordered reference `80800547`, performance `808008d3`, reference
`80800661`, input `8080051e` (`80296344`, four ones); boss pilots additionally
retain the two authored `80800335` pairs(3,3). Performance namespace is
`07ebf354`; arrivals32/36=`052c60a0`,34=`5783b29a`. Departure order is pair(3,3),
zero input, reference `8080040b` to its exit, pair(3,3), performance `7b0d3643`.
Unknown fields remain numeric. Input fields1 and11 are not given new meanings.

## Considered policy — not selected

1. Fresh activity snapshots opt into the three pilot transports. Start32 at the
   existing bridge-close event; start36/34 at the existing boss11/6 anchors.
   The existing mission staging helper can project the typed source command
   vector then arrival route0 as separate S05 application records inside one
   transport batch. It does not provide independent per-frame write receipts.
   No guessed elapsed wait, command-cursor acknowledgment or trigger is justified.
2. Replace only these three existing ground producers on fresh snapshots.
   Keep trigger48 eligibility for top-A. Its one passenger is released after both
   that existing trigger and pilot32's fresh current-life path>=2. Boss A/B retain
   their start eligibility and release on their own fresh path>=1. Publish each
   exact F1 vector as generation0 with its exact pilot passenger vector. The
   generic passenger proof also requires Unknown75=3; this pass has not independently
   decoded that Spire scalar, so it cannot be imported as a default from Exclusion. Never also allocate a generation-positive ground copy.
3. Reuse the existing `missionPassengerSquadBinding`/successful-writer receipt
   machinery for exactly32→16,36→29,34→30. A fresh native cohort ACK must refer to
   the successfully written pilot life, passenger generation and F1 vector.
   Route progress cannot manufacture the ACK or mark the troop cohort dead.
4. After receiving that actual cohort ACK and then the observed field6 return1,
   publish the source departure command vector/empty retained-generation cohort.
   On a fresh subsequent path3 (bridge) or2 (boss), project arrival-zero route then
   exit-zero route in order. Retire only on a fresh subsequent path4/3. These are
   explicit bounded reconstruction predicates from observed order; they do not
   claim the exact native internal callback or an observed command-cursor ACK.
5. Reserve pilot C06 records for a Spire-owned policy adapter before the ordinary
   actor adapter consumes accepted receipts, as Exclusion already does. Reuse
   ordinary current-life admission and typed actor commands. No shared framework
   change is presently needed. Require owned primary/current scene224, settled
   load/readiness, matching epoch/observation/join, a successfully published
   enabled positive generation and a strictly fresh accepted record. Partial
   native fields remain omitted; don't fill default path/cohort/retirement data.
6. Observation/reopen uses retained actor authority and `ResumeAllocation`:
   never resend command vectors/passenger vectors merely to refresh them, which
   would increment execution/cohort revisions. Rebind current receiver proofs
   through existing passenger initializer rules. Clear unearned receiver-specific
   partial ACK state at observation boundaries; preserve earned allocation and
   cleared-cohort facts without respawning living peers. A committed retry must
   restart only unearned/incomplete transport state under its new scene/actor
   generation and preserve earned mission milestones. A cancelled wipe changes
   no transport execution state. Old snapshots lacking the version marker keep
   the already-serving ground policy for all three cohorts, preventing migration
   from attaching a duplicate troop group or replaying an old command list.

## Hazards and acceptance checks

- Wrong pilot, foreign session/scene/epoch, stale/duplicate sequence, old actor
  generation, unqualified sparse record, pre-attachment ACK and wrong passenger
  generation must not release/depart/retire or clear any troop cohort.
- Failed pilot/vector writes cannot authorize allocation; route progress and a
  pending vector are not publication receipts. Retiring a ship must preserve
  already unloaded living passengers and their earned allocation identity.
- Freeze source-backed command/route/vector expectations before implementation;
  run actual registered C06/C12 ingress and successful selected writer before
  and after. Old-policy/omitted-pilot control must reproduce the absence and
  immediate ground allocation. A wrong-ACK control must suppress the candidate
  handoff. Test the new top-A path guard with both trigger/path orderings.
- Keep the existing ambush/post-gate/bridge A/B, preboss/Primus/claim, VO/music,
  rewards and checkpoint conditions as invariants. Run focused tests, affected
  package staticcheckv0.8.1 and one plain server build under a root lease.
- New native/gameplay/physical ship execution is untested: no RPCS3 is authorized.
  If retained-state or writer-order evidence cannot support this bounded policy,
  stop at the concrete evidence correction rather than inventing a callback.

## Blocking boundaries and disposition

The new evidence is sufficient to correct the earlier export's negative claim;
it is insufficient to select the full transport producer safely in this pass.
Root explicitly deferred production implementation, without further open-ended RE.

- Native field6 changes2→1 after each actual passenger ACK, but no recovered
  callback/helper establishes a durable unload-completion meaning. A literal
  chronology guard would be reconstruction. It has no proven recovery rule for
  missing2, reconnect-first1, or an ACK earned on an earlier receiver. Existing
  passenger allocation receipts preserve the actual cohort allocation, not this
  unproved phase semantic or task/cursor completion.
- `missionPublicationStages.addRecord` creates a barrier for repeated keys, hence
  distinct S05 decode/apply boundaries. The records share a transport batch.
  `story_delivery_test.go` explicitly gives no per-frame receipt on partial
  writes. Frozen delivery and equal actor-command revision avoid manufacturing
  another execution revision, but do not prove which client task applications
  happened before a failed batch. A candidate-specific failed-write/replacement
  result is absent. Separate S05 records must not be called independently
  successful writes or task acknowledgments.

No pilot enable, passenger attachment, phase default or timer was added. The owned production/test
files remain byte-for-byte at321cf163; the existing three ground producers remain.
The exact missing discriminator is a qualified native consumer/callback plus
recovery contract for unload/departure and staged application, or a meaningful
actual-ingress/writer counterexample establishing a narrower safe producer. The
new complete stream/probe should be reused before any later implementation.

The [independent review](independent-review.md), accepted by root, confirms the
positive bindings and deferral. It additionally identifies a source-derived,
untested first-start receipt hazard: publication snapshots retain the last
same-key row; a sparse route after start in one batch can omit the new generation,
and passenger qualification can inherit that generation only from a prior
successful receipt. It also records immutable reopen command-capability and
legacy/new-state migration requirements. These are approval conditions for a
future candidate, not demonstrated serving failures or tests run in this pass.
