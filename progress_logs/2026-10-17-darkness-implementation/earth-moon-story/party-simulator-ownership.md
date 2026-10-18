Pair12 exposed a checkpoint admission error after both players actually died in
Current64. The host alone simulated map8; the guest had its own live player
sensor and a disabled map8 ownership projection. The original checkpoint arm
required each recipient to be the simulator. It published the host countdown,
then returned `checkpoint current sensor owner unavailable` for the guest.

The frozen native prefix is SHA256
`c305146f54f0c399bc5fb8823f67d829f5cfa4b607399b731d4b87fb2d36a109`.
Host death frame 8911 preceded its multi-record dead F12 frame 8914; guest death
frame 8933 preceded any guest dead F12. Only the host received a running timer
of 40 ticks at frame 8937. The independent ownership/lifecycle and native producer review is
under [pair12-independent-review](../ttk-special-story/pair12-independent-review/).

The implementation now preflights the complete admitted cohort before any
countdown publication. Every recipient retains its authenticated hardware
identity, core, generation, occurrence and load epoch. Canonical simulation
authority comes from the room's receipt-owned ledger and its exact admitted
source manager. A missing or transiently stale view projection defers the
retained death instead of treating that view as malformed.

The reset acquisition keeps each recipient's identity through the normal
writer projection. Existing room revocation and grant receipts continue to
select the sole simulator. A separate whole-written acquisition marker admits
auxiliary continuation for a view whose matching canonical ownership is
disabled. The Requested and expiry callers delegate only their acquisition
predicate; their existing authentication, lease, operation and publication
guards remain intact. A later solo reset in a retained group accepts only its
own exact canonical identity.

Countdown receipts pin the precommit canonical ledger. Ordinary traffic can
retire and reprepare a stale unwritten countdown after actual departure and
owner promotion. An accepted revive retires it and cancels the pending wipe
without reconstruction. Reset control receipts fence the recipient's exact
admission, occurrence, prepared epoch, room and slot while allowing normal
postcommit simulator migration.

The [final nine-file manifest](party-simulator-ownership-source-manifest-final.json)
extends the original eight-file freeze with one clock-only fixture identity
line. That fixture bypasses C03 and already declared simulator 123; it now also
declares its own matching manager identity. Its deadlines and assertions are
unchanged. The failed broad run is retained in the
[validation receipt](party-simulator-ownership-validation.json).

Validation passed against an isolated immutable candidate13 copy plus the exact
manifest: seven new party tests in 4.011s, broader controls with 183 top-level
tests/1424 pass rows in 25.518s, and the final race selection with 15 top-level
tests/25 pass rows in 44.149s. Local and remote source hashes match before and
after testing. The receipt links the complete raw outputs and reviewer records.

The paired native capture ended before either view completed reset. The two
ordering regressions therefore replay the accepted solo C15 transition
structure with per-view identities/counters and empty C20 inputs, retaining
the real Load3 readiness barrier. Native production of C20 by a continuously
nonSIM guest remains unproved; optional C19 is omitted. Those tests establish
server continuation, acquisition identity and receipt isolation. A new paired
native trial is still required for reset acceptance.

The subsequent full combined candidate14b run found six additional BAP test
failures outside the earlier name-filtered selection. The
[three-file repair manifest](party-simulator-ownership-14b-test-repair-manifest.json)
preserves their original assertions and deadlines. The K membership replay now
supplies the own identity matching its already-declared source. The promoted
guest test runs the real membership publisher and its revoke/grant path before
arming at admitted slot1. The four scoped auxiliary cases had performed a real
second arm, then used an older synthetic step/owner shortcut. They now receive
the independent Will C15/C20 sequence through the outer handler and finish the
actual acquisition write. Source references and allocated entity identities
belong to that test's own admission; the early-acquisition test starts before
that input instead of rewinding a completed reset.

Those tests pass in 3.621s. A complete file-set/hash comparison found 7115 files
in both immutable14b and the tested copy, with exactly those three test leaves
different and all other bytes identical. The
[whole-tree comparison](party-ownership-validation/14b-tested-tree-diff.json)
preserves that join. Full BAP and affected race validation follow separately;
the runtime and native acceptance status remain unchanged by these test repairs.

Final repair validation passed the complete BAP package in 153.528s: 1807
top-level tests, 6799 pass rows, no skips or failures. The affected race
selection passed all 11 top-level tests/23 rows in 37.270s with no race reports.
The complete 7115-file comparison remained identical before and after those
runs except for the same three test replacements. The
[repair validation receipt](party-simulator-ownership-14b-repair-validation.json)
links the full compressed package output, exact race/focus logs, source hashes
and independent whole-tree review. Production remains byte-identical to
candidate14b; paired native continuation is still a separate acceptance gate.
