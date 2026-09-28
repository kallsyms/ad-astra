# September 26 — generated replies, preface and local SignOn

Completed inventory sites R2, R4 and E3 from
`notes/capture-replacement-plan.md`. This is the first bounded implementation
handoff, not completion of the overall capture replacement. Prior uncommitted
immediate bug fixes were preserved; no commit or push was made.

## Generated replies (R2)

`internal/bapwire/generated_profile.go` implements typed full snapshots for
summary `80801827` and profile `80801825`, sharing `80801941`. The latter has
two uint64 fields, five counted vectors with capacities 20/50/50/5/50, and a
uint32 scalar. Nested vector entries have their actual native scalar widths,
signed biases and native-offset names, rather than stored encoded bytes.

Profile AccountKey comes from the scoped database account. Its completion
sequence comes from the session; summary/profile time comes from the current
clock. The parameter defaults are explicitly named Unknown fields, not claimed
to be decoded gameplay policy. Across the durable decrypted traffic corpus,
67 summaries were identical after removing the live clock. Both profile
Unknown10/14 values also match across two different account keys in July30.
This supports static defaults for this client/content version; the application
meanings of those fields remain unresolved.

`generatedCompletionMessage(token, context)` no longer takes an ordinal or
loads a fixture. Every summary request returns the full typed snapshot,
including Guardian, post-create and repeated City→Tower transitions. Profile
responses no longer need outbound account bit-search replacement or clock byte
patching. Existing roster generation supplies current DB characters/items for
all normal and experimental destination variants and empty accounts. Roster
and profile now reject a missing account rather than inventing a historical
account key. Local SignOn establishes its explicit empty account first.

Participation02be and Director-preparation0068 responses are compact
`80801796` result/sequence completions; their state-bearing updates are separate
7b messages. Existing resource-stage ordinal policies remain for the later
resource/phase tasks. This task removed **response** ordinal selection, not
those remaining R6/R1 policies.

The complete native result/sequence header is 36 bits (result4, sequence32).
The legacy sequence helper API represents its native value shifted left four.
Profile uses the native integer. The create completion builder now serializes
a `CreateCharacterResponse` and all64 character-key bits at payload bit68.
Previously it appended only the low32 bits after an already-padded status,
losing the high identity bits unless a caller accidentally encoded them in the
sequence's low nibble. The old captured example still matches; a test now uses
a different high/middle key pattern to detect that loss.

All generated response readers, definitions, roster variants and the preface
reader now compile only in `generated_capture_test.go`. Serving code cannot
call them. The old generated clock-patching file was removed.

## Preface (R4)

Ghidra/static PPC established that the formerly opaque120 bytes are sixty
16-bit PRNG samples. The client builder at `008c75bc–008c75f4` iterates
`state = 1664525 * state + 1013904223` and writes the upper16 bits sixty times.
S1f decoder `00478764` checks its128-byte body and copies it. The consumer at
`008c7c94` checks status200, calls this decoder into temporary stack storage,
and discards the decoded preface. Only S1a login material is retained.

`RetailPrefaceRequest/Response.RandomPadding [60]uint16` now models this
boundary. Both initial authenticated connection handling and normal clear
session dispatch validate the request and generate fresh random response
padding. Crypto/rand is a local generator choice, not an emulation of a
cryptographic retail secret or claim that server and client PRNGs must match.

## Local SignOn ticket (E3)

Following `0028d9ec` beyond its save-register thunk into body `0028d9f4`
confirmed the SignOn authentication value is copied using its supplied length:
native input `+3c` length, `+40` data. It is not decoded or decrypted there.
The retail sealed ticket's internal plaintext format remains unknown.

The embedded `retail_auth_ticket.bin` and obsolete session-ticket wrapper are
removed. Shared SignOn always returns its supplied opaque local bearer in
success protobuf field4. The client transports it unchanged in C19 field1.
Verified RPCN keeps the existing32-byte random DB-issued bearer protocol.
Explicitly insecure local SignOn now calls `Store.IssueLocalLogin`, selecting
the same stored account as unscoped local BAP and creating the deliberately
local account only if none exists. It never seeds a character. Each SignOn
request receives a fresh bearer, whose hash/account/expiry are stored using the
same helper as verified RPCN login. Insecure BAP still intentionally retains
its local routing and authentication bypass settings.

An integration test performs two HTTP SignOns on a fresh database, extracts
the actual response field, exchanges typed preface messages, and feeds each
credential through `authenticateConnection`. Both resolve the same empty
account, tokens differ, and no character is created.

## RE provenance and uncertainty

Read-only Ghidra12.0.4 project `destiny`, program `EBOOT.1.24.elf`; metadata
and on-disk SHA256 both identify
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The source executable is `.d1/ps3-capture/EBOOT.1.24.elf`, the CA-only image
recorded by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No executable or project was modified.

Headless queries used `-readOnly -noanalysis`, batched addresses where useful,
and discarded temporary function definitions. Ghidra's shared register-save
thunks can truncate decompilation. Querying function bodies after their first
two instructions and checking PPC disassembly resolved the misleading initial
`0028d9ec → 00d98a10` return-only output.

Summary/profile descriptors: `011d9788`/`011779bc`, shared `0118ed9c`, common
completion `011ddfb0`. Nested descriptors and every unknown native offset are
listed in the shared plan ledger. Ghidra reference searches found no references
to these descriptor roots. Offset-cluster searches for `3c,108,29c,2dc,2e0`
and follow-up decompilations at `0028f308`, `00bb3d24`, profile builder/caller
`00472278`/`002afff8` and `002b01a4`/`002aee74` did not recover application
names. Unknown fields retain native-offset names rather than invented meanings.
The summary/profile framing includes zero fill through the next byte even
when the schema is byte-aligned; the exact native framing writer was not found.
No additional application field is claimed for that fill.

## Verification

- One-off complete comparisons matched Tower first/second summaries, May28
  post-create summary, Guardian summary and Tower profile at captured timestamps
  and identity. The equality-only test was removed after checking it; durable
  tests focus on behavior and constraints.
- All tests passed for `internal/bapwire`, `internal/signon`,
  `v2/internal/{signon,http,db,app,bap}` with SQLite. Full BAP suite took about20s.
- Added behavior tests cover empty/nondefault accounts, no invented account,
  capture-free cwd, repeated/reordered response types, current clock and
  monotonic sequence, complete created character identity, bounded vector
  rejection, fresh preface padding and HTTP→C19 bearer consistency.
- Pinned staticcheck `v0.8.1` passed across those affected packages.
- `gofmt` and `git diff --check` passed. Production-source grep found no
  generated/preface fixture-reader references or embedded retail-ticket use.
- PostgreSQL, whole-repository checks and remote RPCS3 validation remain owned
  by the later integration task. No gameplay validation is claimed here.

Shared contracts for the next agent are in the plan's bootstrap API handoff.
Director code should call token-only `generatedCompletionMessage`; resource
work should retain DB-based roster/profile identities and supply its separate
resource updates without reintroducing response fixtures.
