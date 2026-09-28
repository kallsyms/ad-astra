# September 27: native spawn lifecycle investigation

Offline follow-up to the current generated Guardian first-drop failure in
`2026-09-27-targeted-current-gameplay.md`. No game was restarted and no production
change has been made in this stage. The candidate remains source manifest
`b247c995febd6d6c6e21152e36537937ff2bc95a1199e9c13dc44b3ea4e474b2`.

## Evidence and scope

Read-only Ghidra uses the existing owned a7950x project under
`/dev/shm/d1-guardian-ship-re-20260927`, image `netbugz/ghidra-mcp:7.0.0`, and
temporary container `d1-spawn-re-20260927` (6 GiB, four CPUs, removed on exit).
Analyzed ELF SHA256 is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
its provenance is
`patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
This analysis ELF differs from the signed-manifest runtime ELF deliberately.
Decompiler ABI-save analysis adjustments are discarded with the read-only
project; no executable used for gameplay is modified.

The task-only envelope audit runs on a3950x under
`/home/nickgregory/d1-generated-acceptance-20260926/targeted-current-20260927/`.
`spawn-envelopes.py` records complete S05 envelopes, ordered record identities,
typed actor/squad fields, and surrounding client/server ownership messages.
All four source runs parse without errors. Bulk `spawn-{may,july,r,current}.json`
reports remain remote. Independent inputs are:

- May28 hardware: `captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl`,
  SHA256 `cd54a5a73301b093e118411e7e5879d569a4ccbed24613222af64742d09910ac`.
- July30 hardware: `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`,
  SHA256 `3d57d29347e62609ac18883943a3865703539d4c7b655f9938eac311e78897ae`.
- Historical capture-backed Guardian R: remote `historical-r-full.jsonl`,
  SHA256 `1ecc6089f1096ebd7861e1c1ffd9813a4f5a9b21e9b3b80865b5b7f4a241a839`.
  Durable optional excerpt/provenance remains in
  `captures/rpcs3/analysis/20260927-offline-guardian-audit/historical-r-drop.json`.
  This Guardian run is distinct from the historical Restoration R control.
- Current failure: `server/targeted-guardian-20260927-traces/decrypted_bap.jsonl`
  under the same remote base, SHA256
  `fd3d1b6c40e05c7b63b4a689cc8f7297d276180b884511aa2dc603a0227d825f`.

## Established observations

May frame2339 and July frame4510 carry actor cohort and squad demand together
in one S05. July also carries the new route in that actor record; May publishes
the route 109.72 ms earlier. Historical successful Guardian R frame4395 likewise
groups cohort and demand, without the retail player/scoreboard companions.
Current frames7562/7563/7564 publish route, cohort and demand in three separate
singleton S05 messages, 14 and 11 microseconds apart in the server trace. These
are all epoch0, stream-start=false, authority-reset=false, with sensed state
absent on the target records. No ownership exchange occurs within two seconds
of the drop in either local run. This proves a message grouping difference,
not yet that it causes the observed failure.

`prepareGuardianEffect` commits a detached complete server state and enqueues
the whole response slice, but serializes each command into its own S05 with
its own clock advance. `projectStoryCommands`, also used by Lair, has the same
singleton publication property. Transactional preparation is therefore not
equivalent to atomic native application of a multi-record sensor message.

Native001df644 reads the linked record chain before its application passes.
After the chain it collects updated sensors, runs three passes through001e0bbc,
then visits pending callbacks through0027a47c. Callee ordering and callback
registration are still being traced; the batching explanation remains a
hypothesis until those links are established.

Native00256788 consumes cohort revision separately from actor command revision.
00256144 resolves the carrier and squads. Carrier00c962f0 copies the squad vector
and starts its phase machine; authored zero delays can reach phase3 synchronously.
Phase3 calls0020da00, which computes deficits from current squad runtime demand,
reservations and members. The completion callback002587b0 clears actor runtime
active byte+13c. Consequently settled active=0 is compatible with a completed
empty attachment attempt and does not prove no callback ran.

The failed observer's old/new component, enclosing object and provider object
all moved by exactly -5136 bytes while stable actor/entity/provider handles and
metadata remained identical. This supports storage relocation; destruction or
schema reset is not established. A subsequent observer must re-resolve stable
handles and validate one coherent read transaction rather than treating a
changed component address as a changed gameplay identity.

No changes to squad seeds/defaults are justified: current notes already establish
zero as a valid candidate-scoring seed, plus historical non-carrier spawning
controls. Those controls are not current-build acceptance.

## Application boundary and diagnosis handoff

Instruction evidence now establishes the S05 boundary independently of the
decompiler: record decode marks sensor+42 at001df964; after the linked chain
ends,001dfd90 calls001e0bbc in three passes (loop comparison001dfdb0). Only
after those passes does001dfe38 invoke0027a47c for the collected bindings whose
sensor+42 has cleared.001e0bbc delegates to001e0a94, which calls the binding's
authority application method at+64 through0027a304, then clears sensor+42.
0027a47c invokes the separate method at binding+78 through00290210/002906c0.
These calls execute before001df644 returns; separate S05 messages are separate
application/callback boundaries even when sent in one TCP write or enqueue batch.

Actor method metadata0135a010 points through OPD0184fef8 to00256e30 (method hash
e00d3057);0135a040 points through0184fee8 to00256144 (hash4d7ddecb). Wrapper
0025668c also calls00256144. The remaining indirect link is the generic
construction of binding+78: it has not been tied conclusively to one of these
actor method descriptors. This is an explicit limit on the causal proof, not
permission to call every post-application callback an attachment callback.

The established failure mechanism to test is: applying a cohort revision while
the referenced squad still has zero runtime demand can consume an empty
attachment attempt; later demand or a retained refresh cannot restart that
same completed cohort generation.0020da00 can return satisfied when total
deficit is zero; phase3 removes satisfied pending squads.002587b0 clears the
actor's active byte, and00256788 requires a changed generation or a still-active
callback mismatch to schedule a new attempt. No generation bump is justified.
The first-drop transient was missed by the current observer, so dynamic proof
that this exact branch occurred remains outstanding.

## General population mechanism, separate from mission policy

Authored package definitions provide squad member types, candidate placements
and scoring policy. The server supplies desired counts, objective/routing state
and lifecycle revisions. Client/world-host simulation evaluates deficits and
eligibility, chooses candidates, reserves actors and executes the authored
spawn or carrier behavior; sensed members, deaths and incidents feed server
mission progression. A sensor record is therefore neither an enemy object nor
proof that an enemy was allocated.

The ordinary non-carrier allocation routine begins at0020c218 (verified PPC
prologue). It counts existing unattached members, subtracts them and reservations
from per-type runtime demand at+384, then calls candidate builder00248704 at
0020c43c and allocation00247300 at0020c44c for positive demand. Carrier phase3
00c94638 instead calls0020da00 with its available attachment capacity, sharing
the candidate builder but using carrier seats and a pending squad/member vector.
Both depend on current runtime demand, not merely the existence of a squad
definition or a nonzero PRNG seed. Detailed actor eligibility and all ordinary
spawn timing policies are outside this bounded handoff.

## Proposed shared correction and behavioral verification

The next implementation lane should stage semantic command effects for all
Guardian/story/Lair consumers. Collect distinct sensor keys into one S05;
flush before a repeated key or an explicitly required phase/role barrier. This
preserves route-before-cohort and phase2-before-phase3 application boundaries,
while publishing cohort and dependent demand together. Do not collapse repeated
keys to a final retained map or put duplicate records in a single message and
assume they create callbacks:001df644 accumulates schema updates before applying
them. Preserve sparse publication, retained state, record resets, stream-start,
ownership, command/cohort versions and causal ordering. Size handling must reject
or explicitly stage an oversized dependent effect, not split it arbitrarily.
Clock/context allocation needs a documented per-stage policy; never recover
grouping by capture filename, sensor index or encounter-specific delays.

Meaningful checks: inspect actual dispatcher outputs for coherent cohort+demand,
repeat-key phase barriers, separate roles, rollback on a late invalid command,
retained refresh equivalence and no reset/revision drift. Re-run the independent
May/July/R neighborhoods and existing full offline audits; different valid route
grouping in July is evidence against treating May's exact packet recipe as policy.
An independent native-semantics test can model the documented zero-demand
completion boundary, but it is not a substitute for client execution.

For the subsequent authorized live falsification, re-resolve component storage
through stable pool handles on every coherent read; double-check actor/entity,
schema and carrier interface identity around the sample. Record relocation as
a storage epoch and retry a torn read without accepting it. Observe cohort
activation, runtime demand, carrier phase, reservations/members and actual
rendered troops/kills; preserve missed-sample limits. No objective/enemy writes,
generation bump or timer workaround. If coherent publication still fails,
preserve the first native divergent boundary rather than repeat the route.

Durable compact evidence is under
`captures/rpcs3/analysis/20260927-spawn-lifecycle/`: `publication-comparison.json`,
`native-excerpts.json`, and `boundary-instructions.json`. Each records original
source hashes; decompile warnings/limits are retained. Bulk full logs/reports
remain at the remote paths above. No production code or test was changed and no
new runtime was started. All owned headless RE containers used `--rm`.
