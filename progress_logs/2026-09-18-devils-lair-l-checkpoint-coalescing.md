# 2026-09-18: L checkpoint sparse phase ordering

L confirms the K membership-cache fix reaches checkpoint countdown and initial
reload. The next failure was `out-of-order checkpoint phase`, at23:19:28.707 UTC.
It is a coalescing assumption in the planner, not an invalid world reference or
an unrelated report left over from before the wipe.

Primary L records:

| Frame | Timestamp | Report |
|---|---:|---|
|1029|1789773568.4467266|C15 Extra1 + Goal1, both counter2147487415|
|1030|1789773568.4484496|C20 release|
|1031|1789773568.4500804|C19 purge|
|1033|1789773568.7058566|C15 Extra2 + Goal3, same counters; Current empty, Requested ordinal/index152 hash3b7ef6f6, State2|

Hardware July27 conn1 frame9818 instead sends Extra1 alone, then Extra2 + Goal1;
release follows, then frame9826 supplies Goal3. The previous planner required
Goal1 and Extra2 in one report. L therefore never armed its pending withdrawal,
remained atstep1, and rejected frame1033's Goal3.

The correction retains independently witnessed Goal1 and Extra2 for the current
counter-validated operation. Neither phase alone authorizes withdrawal. Once
both and actual release are present, withdrawal is planned. The same input may
then authorize rejoin only with the existing purge, State2, generation and exact
world-reference checks. All actions remain pure until the complete plan passes
validation; a failed guard discards the entire plan. L's combined plan orders
withdraw, membership acknowledgement, acquire, membership acknowledgement.
Duplicate sparse reports do not repeat those effects. Error diagnostics include
step and observed phases/readiness, without adding account identities.

Compact exact C15 payloads and timestamps are embedded in
`v2/internal/bap/testdata/devils_lair_l_checkpoint_authority.json`.
Tests cover the real L ordering, independent sparse orders and duplicates,
wrong operation counters, missing release/purge/phase witnesses, foreign
references, and the existing native ending. The original hardware roundtrip
fixture remains unchanged. This does not establish a completed live checkpoint;
L disconnected at the rejected report.

L used
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No emulator/server controls or memory writes were performed for this change.
