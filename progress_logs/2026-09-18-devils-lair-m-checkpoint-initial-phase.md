# 2026-09-18: M checkpoint begins with a phase2 snapshot

M progressed past the fixed admission cache and began the reload, then failed
at23:39:33.573 UTC with `checkpoint extra did not start at phase1`.
The initial checkpoint state is sparse/current state, not a guaranteed report
of every intermediate phase.

| Primary frame | Timestamp | Evidence |
|---|---:|---|
|1225–1227|1789774773.0297031–1789774773.0302022|Server begins load, installs reset scene, selects same-scene target|
|1231|1789774773.292171|C20 release|
|1232|1789774773.2942827|C19 purge|
|1234|1789774773.5718331|First C15: Extra2 + Goal2, both counter2147488038; Requested ordinal/index152 hash3b7ef6f6, Flags4, State2, Current absent|

Exact frame1234 is preserved in
`v2/internal/bap/testdata/devils_lair_m_checkpoint_authority.json`.
No earlier checkpoint Extra1/Goal1 report occurs on this primary connection.
This differs from L (Extra1+Goal1 first) and July27 hardware (Extra1 then
Extra2+Goal1). Existing static notes establish the layouts, not a semantic name
or concrete client consumer for Goal2; this change assigns no such name.

The bounded admission extension accepts M's complete Extra2+Goal2 snapshot only
at the begun checkpoint step, after verified release and purge, with matching
operation counters, exact requested scene, State2, present generation, and
absent/empty Current. It records those counters as the operation baseline and
plans withdrawal plus membership acknowledgement. The adapter then sends its
existing S18 mask acknowledgement. The Goal2 field is echoed exactly instead
of inventing an unseen Goal1; no ownership reacquisition or scene-ready/game
retry follows from Goal2. Those still require the later guarded Goal3/current
ready/Extra3 handshake. Repeating the same phase2 snapshot has no extra effect.

Tests replay M's first report and require exactly withdrawal+membership, the
exact Extra/Goal acknowledgement, duplicate idempotence, and continuation with
the native later reports translated only to this scene/counters. Missing
release/purge/reference/generation, wrong state, nonempty Current, isolated
phase fields, mixed counters and unsupported future starts all fail without
delivering actions. Existing L coalescing and hardware roundtrip tests remain
unchanged. This is not completed live checkpoint proof: M disconnected at1234.

Client provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No emulator controls, memory writes or server/profile changes were performed.
