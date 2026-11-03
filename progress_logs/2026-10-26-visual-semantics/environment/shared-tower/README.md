# Shared Tower pair — 2026-10-26

Environment owns the new shared server and its row3 client; presentation owns
its new row4 client. Infrastructure prepared the isolated network236 namespace
and merged stopped, hash-pinned fixture copies. The original trials, profiles
and immutable DB snapshots remain preserved. The shared lease and merge/
projection receipts are under
`progress_logs/2026-10-26-visual-semantics/infrastructure/shared-tower-*.json`.
The disposable fixture is unearned;
sharing a Tower does not itself establish fireteam membership.

## Baseline login boundary

The first row3 title input reached actual SignOn and returned503, before any
BAP traffic. [The stopped receipt](baseline-503-receipt.json) records zero
login/activity session rows and a zero-byte independent closed BAP trace.
[The information log](baseline-503-server-info.log) preserves the HTTP result.
Presentation reached title only and did not attempt login. No unchanged retry
ran.

The pinned server's insecure-local-auth callback used an unscoped Store, which
correctly rejects two accounts. The existing source-IP account bindings applied
to BAP, not HTTP SignOn. This is a baseline local harness limitation, not a
native identity/name failure or evidence for any visual field.

## Private routing adapter

Root reviewed and approved [the exact private patch](private-http-adapter.patch).
It lives only in the independent remote `shared-check-source` copy, with
[before/after hashes](private-http-source-receipt.json). Actual `RemoteAddr`
selects only the two leased IPv4 addresses; an unknown/malformed source or
changed lease fails closed. The callback calls the existing account-scoped
Store and local login helper. Forwarded headers supply no identity, and the
verified-RPCN branch is unchanged. This is test routing for explicitly insecure
local auth, not production authentication.

The [focused tests](private-http-account-routing_test.go.txt) use a copy of the
actual immutable initial fixture. They check the baseline ambiguity failure,
both response-token/account mappings, login keys, spoofed forwarded headers,
unknown sources and rejection without issuing credentials. Tests and a separate
binary build are pending infrastructure's slot; no adapter gameplay run has
started. The next server start must use a new trace path with atomic refusal
of an existing directory.

## Checked overlay rollout — 2026-10-26

Infrastructure passed the private SignOn lease-boundary tests, existing HTTP
SignOn/Demonware/manifest tests, auth configuration rejection and DB login/
account-isolation tests, then built a separate binary. The immutable fixture
remained unchanged; only the four reviewed private app/HTTP source files differ
from the frozen manifest. [The exact build receipt](private-http-build-receipt.json)
records commands, timings, source and log hashes. Binary SHA256 is
`3d0414c4ec4507c91dcd63395b6ff1b2530fc2306f873ee361e7a4eff7131a75`.

[The run002 binding](http-run-002-binding.json) records checked scripts and
preserved first-run client logs. The server uses
`/run/server/bin/d1-v2-server-shared-http`; its baseline read-only executable
mount remains unchanged. It atomically created the fresh `traces-run-002`
directory and actual process arguments were checked before the bounded native
retry. These are harness validation results, not gameplay or field acceptance.

## Paired baseline and combined controls — 2026-10-26

Both owners independently rendered the other named Guardian in Tower Plaza.
Presentation captured the environment owner's single ordinary jump, with fixed
observer view and matching input/capture brackets. The reciprocal burst retained
standing/early motion/landing poses but missed a clearly isolated airborne peak;
it does not independently qualify jump height. Source and selected-character
keys are preserved in [the immutable C01f8 prefix receipt](character-select-prefix-receipt.json).
The native roster separated the self FIRETEAM row from the two GAME participants.

[The complete stopped run002 receipt](paired-preflight-closed-receipt.json)
pins the original paired trace and consistent DB snapshot. No social field
treatment ran there. All native source/role/slot bindings must be re-established
for the next lifetime.

Root approved the [combined private overlay](combined-private-overlay.patch)
after exact hook review. It retains the checked HTTP routing and installs only
the two main domains in [the request schema](combined-request-schema.json):
the owned roster slot0 DisplayName and the exact peer authority Team. Clan
fields remain out of this overlay because their native display surface is not
qualified. The normal playerScene merge precedes Team override, cached
sense.Team stays untouched, and both actual writers must receipt transport.

[The combined build receipt](combined-build-receipt.json) records passing
focused pair tests and relevant Tower/public-peer/participation, HTTP/auth and
DB isolation suites, with all nine source hashes unchanged from review. One
missing tracked readiness fixture was copied byte-for-byte with its SHA; the
original failed check is retained. Binary SHA256 is
`a6bfdb2df4cb93349df77f04a8dd9bbadcc40b9aedf2e04a346cf2ee0c4cc866`.

[Run003](paired-controls-run003-binding.json) uses an unchanged SQLite backup of
the closed paired fixture and a fresh atomic-refusal trace directory. Both
profiles/cache remain their independent owned copies. Native requalification
and the short Name/Team contrast are pending; no new visual field result is
claimed from source tests or build success.
