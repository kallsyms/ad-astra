# 2026-09-11: Headless collectible initialization investigation

The user asked whether server initialization controls the two missing
Spinmetal nodes, and requested headless Ghidra because no desktop is available.
This pass used static analysis and the existing native Patrol U trace. It did
not start RPCS3, alter server behavior, or change the game binary. The missing
nodes remain unexplained; no harvest or quest-counter success is claimed.

## Headless analysis and provenance

The existing `destiny.gpr` project opens `EBOOT.1.24.elf` under Ghidra 12.0.4.
The analyzed unmodified ELF has SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The Ghidra MCP instance list was empty. The installed extension's headless
server opened the project but failed during endpoint registration with
`IllegalArgumentException: cannot add context to list` at
`GhidraMCPHeadlessServer.safeContext:561`. Inspection of the JDK context list
identified duplicate HTTP context registration as the failure, not a limit
on the number of endpoints. No extension changes were made.

The fallback was the standard headless analyzer in read-only mode, using
repo tools for string/xref, OPD/vtable, and function analysis:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath tools \
  -postScript GhidraDecompileFunction.java 0x0012f264 \
  -log /dev/null -scriptlog /dev/null
```

Several functions had incorrect function boundaries/no-return treatment at
outlined GCC register-save helpers. Their initial pseudocode stopped at the
prologue and was not usable as evidence. For selected, manually bounded
functions, a temporary script rebuilt the analysis body and normalized only
prologue calls targeting the register-save helper range `0x00d989e0` through
`0x00d98c00` in the in-memory Ghidra view. Each invocation used `-readOnly`;
those edits were discarded and no ELF was exported. Raw PPC disassembly via
`tools/disasm_ppc_elf.py` corroborated the relevant comparisons, offsets,
packet constant, and control flow. This was analysis normalization, not a
runtime game patch. Unknown callee types remain a limitation of pseudocode.

Temporary output is under `.d1/runlogs/collectible-init-re/`; it is not a
durable documentation dependency. The function addresses, predicates, and
uncertainties are retained in `notes/collectible-initialization.md`. A low
disk-space interruption was resolved by removing approximately 296 MB of
reproducible, inactive Go build-cache entries; sources and captures were
preserved. No headless analyzer/server launched by this pass remains running.

## Findings

- S05 flows through the selected-account manager, queued event 19, and
  `001d9440` into `001df644`. Matching active context/epoch is required.
  Record identifiers resolve to local schema handles, and decoded state is
  subsequently delivered through `0027a304` to local component/event wiring.
  The byte at sensor `+0x42` is a pending-update marker cleared by dispatch;
  it must not be mistaken for a collectible visibility flag.
- A separately traced loot component checks actor/player identity, searches
  a 64-entry player-state eligibility table, and gates sending on local
  already-sent and delay flags. Its sender `00472518` constructs request
  `0x0259`, independently connecting existing capture understanding of normal
  item acquisition to client component code. Applicability to Spinmetal is
  unproven. The nearby loot manager's own 64-entry nonce ring is a different
  structure from the player eligibility table.
- Neither trace identifies the actual local definition/record for either
  measured Spinmetal location. There is no established universal visible bit
  or once-per-load resource lifetime. A frozen captured spawn choice and
  missing ongoing state are hypotheses, not demonstrated causes.

## Bootstrap comparison and verification

Added `tools/compare_patrol_sensor_snapshots.py` and documented its usage in
`tools/README.md`. It compares record identifiers and payload hashes for the
three initial native Patrol snapshots, rejecting ambiguous launch matches.
It does not compare ownership/epoch/sequence envelopes or prove application
by the client. It also summarizes later reference updates without proposing
that they be replayed unconditionally.

```sh
python3 tools/compare_patrol_sensor_snapshots.py \
  .d1/runlogs/patrol-spinmetal-u/traces/decrypted_bap.jsonl \
  --output captures/rpcs3/analysis/20260911-collection/patrol-initial-sensor-audit.json
python3 -m py_compile tools/compare_patrol_sensor_snapshots.py
```

The source is the hardware capture
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`:

| Reference stream/frame | Record count | Identical payloads | Missing/extra |
| --- | ---: | ---: | --- |
| 10 / 13498 | 270 | 269 | None |
| 10 / 13700 | 246 | 245 | None |
| 11 / 13663 | 285 | 285 | None |

Both primary differences are record `4786c0e0:15:0`. There are 109 further
nonempty S05 updates in the original two streams between 3 and 120 seconds
after the world snapshot. The fixed bootstrap does not implement a general
controller for this later state; some changes reflect travel/player actions.
No listed family was identified as Spinmetal in this pass.

The comparison was also run with an isolated three-frame subset of the
reference as its live input, mapping live stream indices to 10/11. All
payloads then matched. Using the entire reference as live input correctly
rejected its ambiguous repeated snapshot sizes. Python compilation and
`git diff --check` passed. No Go implementation changed in this pass.

Next useful evidence is a mapping from an actual resource placement/component
to its resolved sensor identifier and typed state, followed by observation
of initialization and collection for that same object. Generic S05 framing
or generic loot eligibility alone cannot justify a Spinmetal state patch.
