# 2026-09-14 full-fireteam launch timing

Checked whether a full strike fireteam is held until the 60-second deadline.
`Session.handleDirector` immediately acknowledges subtype 3 using
`BuildLaunchGateDirectorStatus`. The following main C10 marks the search as
launching and enters activity handoff without a queue-deadline check. No runtime
change was needed to permit early client-requested launch.

The queue deadline governs peer-discovery fallback, not launch permission.
Shortening it when the third reservation arrives would be incorrect: all three
clients may not have negotiated membership yet, and expiry switches guests to
self offers. Added a handler regression with three reservations, a future
deadline, continued host offers, and an immediate native launch success reply.

Validation: `go test ./v2/internal/bap`. This is server-side coverage only;
the earlier two-client live trial does not prove native 3/3 early departure.
No emulator or server processes were started for this check.
