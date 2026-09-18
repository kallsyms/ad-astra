# Restoration P original primary drop: 2026-09-18

Read-only audit of the owner's P trace and server log. The compact receipt is
[restoration-p-primary-silence.json](mission-initialization-20260917-evidence/restoration-p-primary-silence.json).
It includes exact frame/time/counts, payload hashes, and small schema-only
samples with the selected-account envelope removed. No full trace, service
credentials, emulator controls, or server changes are included.

The original primary stream (connection 1) closes at **00:30:31.113 PDT**;
the original world stream (connection 2) closes at **31.238**. The important
primary sequence is:

| Frame | Local time | Event |
|---|---|---|
| 6645 / 6646 | 00:30:07.170 / .172 | Last primary idle C0f / server S05 heartbeat |
| 6654 / 6655 | 00:30:10.451 / .454 | Combat C12 / final primary server S05 |
| 6657 through 6745 | 00:30:10.461 through 30.539 | 61 C06 updates and one C2f; no server replies |
| 6744 / 6746 | 00:30:30.534 / .542 | World C0f / S05 still healthy |
| 6749 / 6750 / 6753 | 00:30:31.115 / .119 / .234 | World C0e / C20 / C15 after primary close |

There are **20.659308 seconds** between the final primary server reply and its
logged close, despite 62 incoming requests. The largest gap between these
requests is only **1.879441 seconds**. Idle C0f pings stop when dense C06 sensing
begins. This is exactly the situation described by the existing liveness branch
in `v2/internal/bap/restoration.go`: active simulation replaces idle keepalives
with sense deltas, so the server must answer admitted streams periodically.

At audit time `mission_liveness.go:senseStatus` accepted only crossed Dark
Within or admitted Devil's Lair. Restoration and Warmind were excluded. This is
a concrete source gap and the trace strongly supports a primary receive-timeout
failure. Root owns the focused eligibility fix and tests; this audit changes no
runtime policy or mission state.

No primary C01/C0e or read/handle warning immediately precedes the close.
`server.go` silently returns for EOF or `net.ErrClosed`, and also when the
context is canceled; other read/handle failures produce warnings. Thus the
trace alone does not prove the precise TCP close initiator. No FIN/RST capture
was inspected.

The first fresh-connection `public host admission requires a prepared shore
peer` warning occurs at **00:30:32.431**, more than a second after the original
primary close. It is a separate recovery failure, not the initiating cause.
The saved diagnostic sample at 1789716726.492 reports error 104 / stage 36 with
diagnostic timestamp 1789716692, also after reconnection attempts. The existing
`notes/client-error-codes.md` identifies that combination as a primary activity
failure/timeout path, but this late sample must not be assigned to the original
close without an earlier observation.

Owner evidence records real movement and firing immediately before the drop;
there was no fifteen-minute input gap. No AFK policy change is justified here.
Validation: normalized receipt reconstructed directly from the private trace;
checked exact frame kinds, counts, chronology and selected schema samples.
