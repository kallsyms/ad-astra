# 2026-09-13 — RPCN verification, PostgreSQL, private STUN

User requested independent STUN, real RPCN authentication, and PostgreSQL with
SQLite retained without an ORM. Initial worktree was clean.

## Findings and implementation

STUN was never removed from v2: the recent two-client Tower demonstration
already used its SignOn primary/alternate NAT replies. The missing piece was
consistent defaults/configuration. Aligned v2 default binds with the documented
127.0.0.2 split and added a complete `rpcs3ctl.py network` D1 preset, covering
SignOn and Demonware STUN names before broad game-domain rules. Historical
hardware capture instructions to leave retail STUN upstream remain explicitly
a separate workflow. Added an actual UDP socket/alternate-source regression.

SignOn had no ticket verification, and BAP ignored C19's credential. Read RPCN
upstream revision 6ada8fe0b5cc5f70c8b7d6a120f8304a0b86c256 and inspected a
previous local SignOn request structurally: field 2 is the complete NP ticket.
The ticket user section (including TLV header) is ECDSA/secp224k1/SHA224 signed;
Go's NIST P224 is not interchangeable. Added strict parser/verifier using the
pinned operator public key, service/lifetime/type checks, malformed/tampered
cases, and an independent OpenSSL signing compatibility test. The public-key
fixture under `v2/internal/http/testdata` is upstream's public key, not private
material. No actual client tickets are committed.

Verified issuer/user IDs map to DB accounts independently of names/IPs. SignOn
issues a random opaque 32-byte bearer; DB stores its SHA256 only. C19's field 1
echoes it. Main/activity authentication occurs before account projection and
registration. Secure mode supplies fresh transport keys/nonces, binds Tower
streams by account, disables debug HTTP and legacy IP bindings, and redacts
login credentials from traces. Offline tests require `-insecure-local-auth`.
Also closed inventory view/move/equip/delete cross-account holes encountered
while following those bindings. Existing fixture gameplay authority is still
research code; this is not a claim of complete production anticheat/security.

Kept handwritten SQL with a small database/sql dialect wrapper, pgx stdlib and
sqlx.Rebind. PostgreSQL needed 64-bit integers, explicit bool→integer binding,
identity columns/RETURNING, portable DISTINCT ordering and native triggers.
Serialized dependent PostgreSQL write transactions with a transaction advisory
lock shared across Store pools. Moved progression JSON merge into a transaction
and made connection IDs UUID-based to prevent per-process `main-1` collisions.
The lock is intentionally coarse, not a final high-throughput design.

Added `d1-db-copy` for offline durable-state moves to an empty backend, omitting
live connections/credentials/debug commands. Verified SQLite→PostgreSQL→SQLite
round trips and refusal to overwrite a populated destination.

## Live run

Used A3950X's existing custom RPCS3 container, Xvfb and the normal game ELF:
`EBOOT.1.24.signon8443.signedmanifest.elf`, with provenance
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patches or memory writes were necessary.

Enabled signing on the existing local RPCN using a newly generated private
secp224k1 key confined to the remote ignored runtime. D1 received its public
key. Started a separate PostgreSQL 17 Docker test instance and attached it to
the existing game-test network. Operator-bound RPCN user 2 to the seeded Titan
account in the disposable PostgreSQL database; no source-IP bindings enabled.

First run verified the actual RPCN ticket and accepted its new C19 credential,
but the randomized S1a response retained the old synthetic plaintext's 13-byte
padding. Overwriting 28 bytes made that padding invalid and the client closed
after 10 seconds. Fixed the new 28-byte crypto material to use four `0x04`
padding bytes. This is covered by authenticated-session tests.

Second run passed HTTPS SignOn, C19 on main, encrypted roster/character select,
orbit, C19 on activity, and the full Tower launch. Deterministic menu helper
reported `in_world` after 143.8 seconds starting from character select. Native
following-camera mode 0, visible Tower scenery and controller movement were
verified. Main/activity traffic continued for several minutes without error.
Both native NAT variants received replies from our primary and alternate IPs.

Durable non-secret evidence:
`captures/rpcs3/20260913-auth-postgres/verification.json`.
Temporary screenshots, exact logs, trace, binaries and the menu sequence are
under `.d1/runlogs/auth-postgres-stun-20260913/`; they are not portable anchors.
The live run used the corrected authentication build. Subsequent inventory
scope hardening, DB copy tooling and documentation were verified by tests.

## Checks and runtime cleanup

- `go test ./...`.
- Same DB contract on PostgreSQL 17 via `D1_TEST_POSTGRES`, including separate
  pools allocating unique resource sequences and reusing DB login credentials.
- Race checks for DB, RPCN verifier, HTTP and BAP.
- OpenSSL signing compatibility and mutation/wrong-service/expiry rejection.
- Main and activity BAP reject forged bearers before registering accounts.
- Authenticated two-account same-NAT stream binding regression.
- Private NAT primary/alternate socket regression and DNS preset matching.

Stopped the RPCS3 process and the D1/RPCN containers after verification. The
remote runtime retains signing configuration and the secure PostgreSQL launch
script; its previous script/config are preserved as `*-before-auth.*` files.
See `notes/server-auth-and-storage.md` for current setup and limitations.

Final review also removed selected-character assumptions from authenticated
account/roster bootstrap. A new account with zero characters now projects its
own empty roster and resource membership without selecting or seeding the
preserved local account. Added an authenticated empty-account regression and
reran the full suite plus focused BAP race tests. Final live evidence covers
518 seconds of main traffic and 408 seconds of activity traffic. PostgreSQL
and the temporary SSH tunnel were stopped after tests; an offline DB dump
(excluding login credential rows) is retained only under the ignored run path.
To resume this remote run, start `d1-postgres-test-20260913` before the D1 and
RPCN containers and reapply the STUN alternate-IP alias as in prior pair runs.
