# 2026-10-17: bound checkpoint preload continuation

Candidate11 extends the single retained checkpoint Requested path introduced for
candidate10 to an already bound authored CurrentWorld socket. This is a separate
change; candidate10 source, validation and binary receipts remain immutable.

The independent Will capture in
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-reload-control.json`
contains same-transport C0e and C15 Requested. Frame 1358's unchanged schema
body has Requested 72 / hash `b60fcbec`, Flags 3 and descriptive State 2, with no
Current, reset, goal or OtherFlags. The native capture supplies this independent
body shape: its primary acquisition row 1356 precedes auxiliary 1358 by about
31ms. It does not prove early scheduling or a resend guarantee. The new actual
handler regression deliberately delivers this one-shot before primary whole
acquisition to exercise cross-transport processing order. It pins the original
SHA256 and full typed decode. The immutable10 negative drops that only intent;
previous tests instead resent Requested after acquisition.

The continuation now accepts an exact same-source Requested for an existing
bound proof as well as an unbound proof. Bound requests may carry the captured
State 2; unbound Queen remains State-absent only. Reset/goal/completion controls
are excluded. The desired reference is the source's own `peerScene()`, which can
be distinct from the primary's private Current. Foreign contextual Current
cannot supersede that intent. After retaining intent, actual Current must match
the complete source reference, not just the scene index.

The same immutable request, pending owner and frozen whole-write receipt are
used for both roles. The queued writer validates the bound activity/socket or
unbound role separately, with the source's own captured epoch. It does not take
the activity lock. Cancellation, source replacement, changed primary/lease and
actual source Current retire the old pending owner. Primary acquisition still
requires its complete receipt and release fences; source admission still waits
for received Current and normal source publication. No Current, player readiness,
authentication or socket assignment is synthesized.

The retained-request callback has a defensive pre-apply guard for an existing
source publisher: its distinct busy result precedes reference claims, membership
or visitation mutations, leaving the request unapplied. Transport failures are
not treated as this outcome. Review found no legitimate producer of
MissionPublishing on the fresh withdrawn core. A failed story plan is not
therefore assumed to drain through C0e. The lifecycle coverage uses an actually
completed Role2 publication before withdrawal, rather than fabricating a
publisher on the fresh withdrawn core. The shared queue/receipt code is now in
`checkpoint_auxiliary_requested.go`; narrow unbound admission proof stays in
`checkpoint_auxiliary_unbound.go`.

The final frozen actual top-handler tests pass without manual primary-acquire
helpers or a second native Requested. Seven bound tests cover duplicates,
lifecycle/foreign-reference rejection, actual half-write/frozen retry,
cancellation, real queued-writer ownership and a completed Role2 publication
before withdrawal. The separate active-source publisher test covers only the
defensive callback API contract. Focused checks pass in 2.469s; broader
checkpoint/state/departure checks pass in 21.221s. Two complementary race groups
pass in 60.933s and 34.442s and include all 19 bound/unbound continuation tests.
Exact files, hashes and logs are in `bound-auxiliary-source-manifest.json` and
`bound-auxiliary-validation.json`. The initial fixture-error run is retained;
its waiter-error expectation was corrected without changing production.

There is no new native acceptance claim. Queen's unresolved native recovery and
its distinct contextual manager 224 remain explicit in the candidate10 report.
