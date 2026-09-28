# Dark Within causal control-state comparison

September27,2026. No live gameplay and no production change. This stage
reconstructs preceding retail state rather than comparing isolated deltas.

The independent retail source is June16 connection9 in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, SHA256
`f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099`.
Its capture LOG records the Dark Within launch and subsequent completion.
No second independently identified Dark Within completion was found in the
inspected capture catalog/logs. Other extracts of this run are not holdouts.

## Generated causal sequence

`TestOfflineDarkWithinLifecycleAudit` performs real owned admission using a
fresh disposable Titan account, opens the unmodified durable Dark Within
adapter and exercises:

1. Player-ready/opening publication and activity readiness.
2. Arrival trigger, both Ghost incidents and its sensed interaction evidence.
3. Hive entry, an explicitly supplied wizard kill and durable completion.
4. The actual30-second result timer under `testing/synctest` (no wall wait).
5. Reopening persisted runtime and replaying each accepted event, then retrying
   the completion publication after results.

These are explicit domain events at the adapter boundary, not a claim that
the historical wire inputs, eligibility/readiness handshake or combat were
replayed. No expected server authority is installed. Actual projectors, durable
outbox, award persistence and queued main/activity payloads execute; the output
sink acknowledges batches, without simulating client application. Initial
progression slots3/5 are declared zero; the mission seed is the test input
`0x8123456789abcdef`. Native constructor state is never copied from retail.

Each milestone emits a fresh reset/re-entry snapshot. The Python audit reads
the native ELF descriptors independently of the Go codec, reconstructs all39
retail authority transitions for lifetime plus the four Dark objective sensors,
and compares the resulting state at matched milestones. The production result
timer reaches `postgame`; game state reopens successfully, retries do not add
revisions, and completion retry preserves the same two-item receipt and3500 XP
in both progression slots. These are current reward-policy retention and
idempotency checks, not independent retail award-policy parity. An independent
resource-list parser verifies every
queued parent and selected-character child uses the current owned identity.

## Explained and unresolved differences

After player-ready projection, all transmitted lifetime control values match
retail except `ActivityLifetimeState.Unknown4C4`: retail45228, generated0.
That field is still unresolved; it is not normalized as a clock.

All populated waypoint arrays in these compared objective states agree.
The retained objective phases also agree except the Hive objective
`ff4a0c1a:32:9`: generated phase2 persists until completion; retail publishes
phase2 at frame46827, then a21-bit phase-only delta setting3 at frame46849.
The timestamp gap is1.995739 seconds. This is evidence of a missing/different
transition, **not proof of a two-second timer policy**.

`dark-phase-inputs.jsonl` structurally decodes all18 intervening C06 messages:
families1,2,3,4,12, no decode errors. They contain squad/actor state, AI objective,
door state and player updates. C12 incident messages also occur at46837; this
bounded stage did not establish which signal, authored behavior or timing
causes the promotion. The objective sensor itself has no sensed schema.

At results, the remaining110 objective field differences form55 pairs of
retail-present versus generated-absent root fields. They are explicitly listed
by native offset in the summary. Native reset constructs those omitted fields;
we did not recover their individual defaults, and do not call them equal to
retail just because the scene initializes. Earlier retail publications and
subsequent sparse deltas are included in reconstruction, so these differences
are not an artifact of forgetting the preceding reference state.

## Publication versus retained state

`projectStoryCommands` serializes the object returned by
`applyMissionSensorCommand`. That is the **fully merged state** stored in
`MissionAuthority`, not the incoming sparse command. This explains systematic
fuller retransmissions in both this sequence and the preceding113-target Lair
report. It does not establish behavioral equivalence across sensor families.

A future typed apply result could return separate retained state and an ordinary
publication delta. Serializing the incoming command unchanged would lose newly
resolved clocks, seeds, generations, performance revisions, actor command
revision/cursor/cohort state and omission-retained command slots. Reset/re-entry
must continue to publish retained active state. Explicit empty values, omitted
values, array shrink/regrowth and fresh native defaults remain distinct cases.

Native `00256e30`/`00287cb4` establish that a full actor command vector with the
same revision does not replay; `00256788` similarly gates actor cohort generation.
This is narrow actor evidence, not proof that every full sensor retransmission
is equivalent to a sparse publication. No separation was implemented here.

## Bounded native investigation

Read-only Ghidra found debug string `objective sensor client update state` at
`012da210`, loaded by001993a0. That function creates a0x6a0-byte update-state
pool and initializes global `01a1f370`; another known reference is writer
00199c7c within00199c44. This does **not** identify the phase consumer.
Descriptor011b88bc/schema80802a1b references and immediate scans found no direct
consumer. Follow-up should start with that pool's readers and objective mode
handling, not transplant the captured frame46849.

RE used the existing CA1.24 ELF, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
and `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The owned analysis container was removed; all20 project-file hashes remain
unchanged. No unrelated container was touched.

## Evidence and bounds

`dark-causal-summary.json` preserves identities, persisted state/receipts,
known-value mismatches, constructor omissions, waypoint equality and report
hashes. Full generated queues and full retained-field comparison stay in the
owned a3950x workspace as `dark-lifecycle.jsonl` and
`dark-causal-comparison.json`. Reproduce using the opt-in test plus
`tools/audit_story_lifecycle.py`; no reference bytes enter production state.

Restoration/Warmind complete causal sequences, actual Continue/return delivery,
Lair late Sepiks/checkpoint orchestration, passenger-scalar semantics and full
transition dependency retention remain uncovered here. Scope was narrowed to
explain one complete results sequence rather than expand shallow inventories.
