# Enemy spawn restoration and general lifecycle

User request: continue until generated enemy spawns work dynamically, and
understand the mechanism beyond the first Guardian dropship encounter.

## Coordination and acceptance

Root remains the orchestrator. Only one repository delegate runs at a time.
The first assignment reuses the remote validator's existing native evidence
and tooling context for an offline Ghidra investigation. Runtime is initially
stopped; a new trial follows a reviewed causal hypothesis and instrumentation
that handles component replacement without silently reading stale storage.

- [x] Establish the general demand, eligibility, reservation, attachment,
  release and member-observation lifecycle, including constructor/reset gates.
- [x] Compare successful historical local behavior, independent retail runs,
  and the current generated failure; separate evidence from hypotheses.
- [x] Correct demonstrated shared defects and run meaningful behavior tests
  plus independent multi-capture comparisons.
- [x] Confirm actual spawned enemies, controller combat and resulting
  progression dynamically on the generated implementation.
- [x] Check an additional spawn path/encounter to establish the correction's
  generality; document which behavior is shared and which is authored policy.
- [x] Update current notes, preserve compact evidence/provenance, run applicable
  checks and stop owned runtime/helpers with temporary assists restored.

No hard-coded encounter timing, forced mission/sensor completion, or enemy
health writes count as a fix or acceptance. No commit/push is requested.
Use current tools/rpcs3ctl.py and the custom RPCS3 build under the repository's
rpcs3-control skill; normal gameplay uses PPU/SPU LLVM. Heavy RE/build/runtime
artifacts remain on the owned remote hosts because local disk is constrained.
Do not modify host binfmt registrations or unrelated containers.

## Starting evidence

- Current generated failure and cleanup:
  progress_logs/2026-09-27-targeted-current-gameplay.md.
- Guarded state, old/new carrier component bindings and missed transient:
  captures/rpcs3/analysis/20260927-targeted-current/drop-result.json.
- Native optional-array retention and sparse publication corrections:
  progress_logs/2026-09-27-offline-encounter-publication.md and
  progress_logs/2026-09-27-offline-command-deltas.md.
- Independent May Guardian capture:
  captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl.
- Independent July Guardian capture:
  captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl.
- Historical successful local run R provenance:
  captures/rpcs3/analysis/20260916-guardian-full/README.md.

Scoped offline parity is established for several emitted records and retained
state transitions. Complete initialization, packet grouping, native callback
timing and spawning equivalence are not established. The latest settled failure
has demand [3,1], generation 1 and zero reservations/members; an 86.149-second
gap prevents conclusions about transient attachment callbacks.

## Initial offline refinement

The delegate found that carrier component and provider addresses both moved by
5,136 bytes while actor/entity identities, provider reference/handle, schema
and definition remained unchanged. This supports storage relocation as an
alternative to component destruction/reset; neither a reset nor a missing
attachment callback follows from the old observer's guard failure. The settled
carrier retains a squad handle in an inactive vector slot, so an attachment
followed by clearing remains another candidate. Native phase/clear consumers
and full S05 envelopes/order are being compared before choosing a fix.

Future observation must follow proven stable indirection across relocation
while retaining lifetime/schema checks, rather than weaken guards or lose the
entire activation window. Dynamic acceptance should cover the first drop and
an additional spawn path on the same corrected build, with actual enemies,
controller combat and corresponding sensed/progression evidence.

The next native finding establishes an application boundary: S05 handler
001df644 decodes the complete record chain, collects updated sensors, applies
three passes through 001e0bbc, then invokes pending callbacks through 0027a47c.
Exact callee ordering remains under investigation. The generated effect builder
currently sends one S05 per command despite transactional server-state commit;
May retail combines cohort and demand, while July also combines the route.
Immediate attachment with zero authored delays can inspect current squad demand.
This is a concrete grouping hypothesis, not yet a demonstrated causal fix.
Completion callback 002587b0 clears actor runtime +13c, so inactive settled state
must not be interpreted as evidence that activation never happened.

Root review identified a batching constraint: commands may intentionally repeat
a sensor key (objective phase 2 then 3, or actor route then cohort). Map-based
last-write-wins batching would lose state or transitions. Any shared correction
must preserve those semantics and the failure-atomicity/retention guarantees
already checked by the previous offline stage.

## Implementation handoff

Native investigation completed with its limits in
progress_logs/2026-09-27-spawn-lifecycle-re.md. Root reviewed the four-run
publication comparison and the instruction sequence placing the callback loop
after the three authority passes. Ordinary non-carrier allocation and carrier
attachment share candidate selection but use different availability constraints.
One indirect registration link remains unresolved; dynamic causality is still
to be tested. The owned RE container was removed and gameplay stayed stopped.

The sole active delegate is now offline_encounter_publication, which owns the
previous shared merger work. Assignment: implement shared per-stream stages
for Guardian/story/Lair, flush before a repeated sensor key, preserve sparse
updates and ordered phases, validate all stages before committing, and reject
an unsendable stage rather than split dependencies arbitrarily. Check clocks,
contexts, roles, duplicate effects and retained snapshots. Run behavioral
regressions and both independent Guardian dispatch audits plus Lair/story
comparisons and the appropriate exact-source Go checks before returning a
candidate to the remote runtime delegate. No runtime start in this stage.

## Staged-publication candidate checks

The implementation delegate reports all final checks passed on the exact
1,141-file candidate manifest
0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c,
remote checkout a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-mission-stages.
Checks: full Go, staticcheck v0.8.1, focused race, offlineaudit staticcheck,
formatting and Python compile. Root reviewed shared framing/stages, fresh locked
story counter allocation, and the role/intermediate-phase/rollback regressions;
git diff --check passed. The drop regression fails on the prior implementation
because it emits four singleton messages instead of two coherent stages.

Both 1,200-input Guardian audits, 18 Lair effects and the Dark Within lifecycle
pass. Guardian final per-input clocks and retained actor/squad checkpoints are
unchanged. Raw record differences are confined to squad native +48 spawn seeds;
each was independently checked against FNV-1a of that run's actual issued token,
sensor identity and generation, rather than silently masked. No unexplained
record differences remain. Lair ordered records and refresh/re-entry snapshots
are unchanged, as is the Dark Within comparison. These results justify a live
candidate trial but do not establish restored enemy spawning yet.

The implementation handoff is
progress_logs/2026-09-27-mission-application-stages.md, with compact evidence in
captures/rpcs3/analysis/20260927-mission-application-stages/.
Root reviewed that report and final behavioral tests. The implementation
delegate is idle; remote_bootstrap_validation is now the sole active delegate.

Runtime assignment: first validate relocation-aware read-only observation, then
build the exact candidate and use the existing owned a3950x infrastructure with
a fresh disposable copy of the immutable actual-created character backup.
Do not repeat unrelated a7950x bootstrap. Use the established route and current
custom LLVM RPCS3 setup; record any guarded travel/vitality/camera assistance.
Require actual first-drop enemies, controller combat and sensed/progression
evidence, then continue in the same session to a second spawn path. If the
candidate fails, preserve the first divergence and return to focused offline
analysis; the user's task remains active, but blind identical retries are not
an acceptable investigation method. No new force patches or completion writes.

The candidate runtime binary is
ecb17303564aa5f34dae9666f1b1cd31d0e3dbe15050f8107bde901204b29ecc.
The relocation-aware observer passed a one-off replay of stable old/new storage,
torn relocation, changed owner and retired sensor guards before launch; source
and receipt are in captures/rpcs3/analysis/20260927-spawn-stages/.
Live cadence and carrier results remain pending at this point.

The same fresh actual-created character reached playable Guardian, acquired and
fired the rifle, then spawned and killed the ordinary Vandal. The controller
shot sequence changed ammo 24 to 10, with a visible body and native incident
2396 in frame 2581. Root reviewed ordinary-vandal-after.png in that evidence
directory. Vitality and camera assistance were disclosed; enemy health and
mission state were not written. This is the current-build non-carrier control,
not yet restoration of the failed carrier encounter. The same session continues
through the known Breach connectors to the Divide.

The delegate reports the first positive carrier result on the staged candidate:
after trigger 29, cohort generation 1 and demand [3,1] produced four members,
three Dreg definitions and one Vandal. Carrier phases progressed 3 to 5 to 0;
members rose from zero to four within 0.73 seconds. The renewed pre-trigger
observer followed three storage epochs without rejected samples, at 24.95 Hz
with median 12.5 ms read duration. Unlike the previous failure, the activation
window was observed continuously. These are native allocation results; rendered
troops, actual controller kills and the second carrier remain pending.

Root subsequently reviewed first-drop-ground-enemies.png and the compact native
timeline. It records generation/demand at +133.856 seconds, four members by
+134.580 seconds, then carrier phases 5 and 0. Median active read duration in
the final summary is 12.607 ms. The screenshot shows attacking ground Fallen.
Root also reviewed first-drop-dreg-before.png and first-drop-dreg-killed.png:
full-health Dreg, then collapsed body and +55 XP, with ammunition 25 to 14.
The delegate identifies that target as owner 1526432593 from squad 14 and reports
native kill incident 2396 in frame 10441. First-drop dynamic restoration is now
supported by allocation, rendered behavior and controller combat. Second-drop
group attribution and final documentation/cleanup are still in progress.

Second-drop evidence is now positive: distinct squad 15 and 16 bindings contain
two and three members respectively, with actor 11 path/passenger acknowledgments.
Root reviewed second-drop-ground-enemies.png showing several attacking Fallen;
the delegate aimed at independently resolved squad 16 owner 2096857956. First
drop kill frame 10441 is followed by squad 14 sensed field 3 changing to 3 in
frame 10444. This extends the current-build check to ordinary allocation plus
two carrier groups, with real controller combat and sensed feedback. It does
not claim complete Guardian mission acceptance or every authored spawn policy.

The delegate restored original player vitality limits 65/65/85/85 to the same
owner, cleared controls, stopped assistance and RPCS3, and is finishing runner
restoration and documentation. The general lifecycle is established to the
documented scope; detailed candidate eligibility and an indirect native callback
registration link remain explicit limits, not invented field meanings. The old
failed transient was missed, so its exact empty-attachment branch remains an
inference supported by native semantics and this successful correction.

Final handoff reviewed: notes/enemy-spawning.md documents the general mechanism,
revision domains and limits; notes/package-sensor-state.md links it and the
current capture-replacement status records the bounded pass. Compact evidence,
wire boundaries, ownership, restoration receipt and hashes are in
captures/rpcs3/analysis/20260927-spawn-stages/README.md and acceptance.json.
The raw trace SHA256 is
e6cc2dc973678d4556eec0175970687c2ea2e22eb002584bb74e6287ac96681c.
Root reviewed the final acceptance record and independently checked its local
artifact hashes and JSON parsing. Full implementation checks retain the exact
candidate scope recorded above; final diff checking passes. Owned runtimes and
helpers are stopped, original runner bytes restored, client configuration
unchanged, and player vitality restored. All acceptance tasks are complete;
no commit or push was performed.
