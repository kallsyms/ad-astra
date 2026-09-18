# 2026-09-18: K checkpoint admission cache correction

K reached Refinery, then registered one owned environmental death. The first
server failure was `unsupported Devils Lair checkpoint context` at
23:01:04.290 UTC. Subsequent reconnect failures are consequences of that session
close, not the initiating cause.

The client reference is valid, not an ordinal/index mismatch. Primary C15 frame
1231 at 1789772382.9773 reports Current ordinal152, index152, hash3b7ef6f6.
Primary outgoing membership frame1234 commits that same reference, with Identity4
present and peer-bearing Current/Requested fields. Sparse C15 frame1300 later
clears Requested but does not replace Current. Sensor epoch remains0.

Replaying K's primary outgoing responses through the old `towerBubbleState.observe`
leaves `current=nil`. Its legacy `readBubbleDelta` rejects identity and extended
peer optionals. The checkpoint adapter then created a zero reference; enabled
sensor owner slot0 let it reach the policy guard, which correctly rejected it.
`Ordinal` belongs to the embedded `bubbleReference`; that conversion loses no
ordinal. No checkpoint scene/index/hash guard has been loosened.

The observer now uses the existing complete, strict membership decoder. Valid
rows still update the wire revision; only solo group0 rows update the reference
and member caches. Sparse absence retains prior state. Invalid/truncated rows do
not mutate the cache. The adapter explicitly rejects a missing current reference
before owner-slot lookup. Unsupported context errors now include scene, epochs,
and numeric reference fields, but not account/death identities.

The minimized fixture is
`v2/internal/bap/testdata/devils_lair_k_membership.json`: ready frame1196 and
commit frame1234, preserving their timestamps and complete S0b bodies. The test
replays them, verifies current152 and40member slots, arms the concrete Refinery
session adapter, and begins reload. It fails against the original observer with
`current=<nil>` and passes after the correction. Additional tests cover sparse
retention, malformed/foreign membership, non-solo revision observation and a
missing current despite enabled global owner slot0. The existing complete
Refinery/Blast handshake and delivery-retry tests remain in coverage.

This is a server cache fix; no client patch or checkpoint policy change. K used
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No emulator inputs, memory writes, server changes, or live checkpoint proof were
performed by this audit. Full BAP tests were run against current main via a
read-only Go source overlay from the isolated worktree.
