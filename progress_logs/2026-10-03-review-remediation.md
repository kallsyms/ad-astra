# October 3 review remediation

Scope: confirmed findings in sections 1, 4 and 5 of
`progress_logs/code-review-2026-10-03.md`. The fuller root-level review supplies
complete wording where the short version is truncated. Neither review is edited;
sections 2, 3 and 6 are outside this work except dependencies of an in-scope fix.
Starting implementation: c80b20f. Both review files were untracked user input.

## Work checklist

### Section 1

- [x] Per-login BAP envelope keys and fresh transport keys/IVs.
- [x] RPCN replay boundaries and Demonware transport confidentiality.
- [x] Bounded STUN handshake/session state and indexed tags.
- [x] Session identity isolation in bounty/guardian/peer iteration.
- [x] Shared sandbox inventory eligibility and movement rules.
- [x] Correct bounded activity/world metrics.
- [x] Explicit account selection; remove first-account ambiguity.
- [x] Remove silent captured-parent fallback and schema default.
- [x] IPv4 socket-address fallback width.
- [x] Bound session message history.
- [x] Activity service lease retirement and main-session binding lookup.
- [x] TransferItem validation/error ordering.
- [x] Safe persisted mission upgrade after script changes.

### Section 4

- [x] Typed Director/config/launch protobuf and canonical token echo.
- [x] Typed announcements and character links.
- [x] Typed Tower authority, claim and shared sensor messages.
- [x] Remove post-serialization field pokes and structural extent guesses.
- [x] Typed mission reward item serialization.
- [x] Review typed command declarations and rename unresolved fields by native offset.

### Section 5

- [x] Shared bit/opaque-copy/varint primitives.
- [x] One sensor-record-list writer.
- [x] Shared initial/mission sensor encoders and command type.
- [x] One world-authority parser and Devils' Lair late-phase implementation.
- [x] Shared cinematic lifecycle.
- [x] Reconcile XP definitions with evidence.
- [x] Central activity definitions and builtin script selection.
- [x] Shared progression loading.
- [x] Shared inventory pushes and complete equipment/talent publication.
- [x] One quest-chain catalog.
- [x] Shared account history/offer storage codec.
- [x] Direct selected-request bodies.

## Validation and decisions

Implementation complete; final cross-backend and native validation in progress.

The review's command tables are already typed, editable mission policy, not
opaque payload arrays or generated files. Added current documentation of this
boundary and the existing capture-audit tools rather than introduce a second
source representation and overwrite live-state corrections with a capture
transcriber. Renamed schema 8080279a fields to Unknown00..Unknown20 using the
established native descriptor; SquadInitialState now uses Generation,
Unknown68 and ObjectiveAttachment consistently with runtime squad state.

The XP discrepancy is supported by independent hardware per-kill fixtures.
Preserved those activity-specific values. Removed accidental Dark Within
fallback for unsupported missions and strikes; strike scripts already disable
per-kill awards. The two quest documents cover disjoint chains, not conflicting
copies. A single validated index now serves both APIs while preserving each
source's richer reward/package evidence.

RPCN signature verification remains stateless: native short-lived bearer
credentials may be reused for service login/retries. TLS now protects both
native authentication endpoints. Account linking specifically requires a
signed cookie bound to the browser challenge, including before the RPCN account
has ever been linked; ordinary or intercepted other-session tickets fail.

Fresh SignOn login keys are stored separately with cascading login expiry;
BAP session material and IVs are random in both authenticated and insecure
network modes. Old login bearers without keys fail closed and require SignOn.
Fixed fixture material is confined to offline/insecure compatibility code;
the deterministic login-envelope builder was removed.

STUN state is capped at 1024 transports / 32 per endpoint and 64 new handshakes per
second globally. Pending handshakes expire after 30 seconds, established idle
transports after 5 minutes, and revoked ownership removes both indexes.
Validated activity refreshes the idle clock. Main-session bindings are indexed;
closed/generation-stale leases no longer retain transports indefinitely.

Account selection fails on ambiguous unscoped stores. Membership lookup errors
propagate instead of selecting captured retail identity. Migration 11 drops the
historical default without rebuilding account rows or their foreign-key
relationships; SQLite's replacement column uses required-value triggers and
fresh schemas use NOT NULL directly. Mission source-only deployments reload
through the validated transactional path while retaining state/outbox/dedupe;
capability and state-schema changes still require explicit migration.

SQLite `go test ./...`, focused capture/behavior suites, Python RPCN helper
checks and pinned staticcheck have passed during implementation. Final results
and native evidence follow below.


## Final validation

- Full `go test ./...` passed with SQLite locally and PostgreSQL 17 on a3950x.
  The migration regression preserves the selected character and membership,
  rejects omitted/null identities, and runs on both backends.
- Pinned staticcheck v0.8.1, tracked Go formatting and `git diff --check` passed.
- Race suites passed for DB, STUN, game runtime and accountservice locally;
  BAP passed on a3950x (289.550s). The first local BAP race build could not link
  because the disk was full. Removed regenerable Go cache files and reran the
  affected suite remotely; this was a resource failure, not a passing test.
- Python offline tools: 290 tests, six existing skips. Inventory model tests and
  the Playwright inventory/browser integration passed. Linking tests reject an
  intercepted proof before the victim identity has been linked anywhere.
- Hardware-capture fixtures and mission publication/retained-state checks pass
  through the ordinary BAP suite. The final authored-phase hash helper
  consolidation passed the focused Devils' Lair/phase/checkpoint tests.
- Native custom RPCS3 on a3950x, both LLVM recompilers: signed RPCN login,
  populated Orbit, Director Tower selection and live Tower spawn passed.
  Root inspected the rendered player and world; PINE camera mode 0 and the
  parsed live stream confirmed Tower map 24. No assists or memory writes.
  The initial Tower menu script missed its cursor target; bounded observed
  inputs continued the same running session successfully.

Compact native proof:
`captures/rpcs3/analysis/20261003-review-remediation/native.json`.
Client patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The proof records the tested binary, distinct login/session envelopes, source
polish after that build, and cleanup. Both owned native containers are stopped;
all four backed-up baseline file hashes match. Bulk logs, media and disposable
DBs remain ignored. The task's PostgreSQL container was also stopped.

Sections 2, 3 and 6 were not pursued independently. Removed only obsolete
helpers made unused by these in-scope changes. Neither input review file was
modified. Changes are left uncommitted for the user's review.
