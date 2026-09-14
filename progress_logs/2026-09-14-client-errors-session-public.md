# 2026-09-14 Client Session/Public Error-Code Static RE

## Scope

Traced all 28 catalog entries whose state-mapping source is `session_reason`, plus public-transition errors `0x0b6..0x0bd`, `0x0e4`, and `0x10b..0x10f`. This was a static-only pass. It did not run RPCS3, modify a binary, edit the main catalog, or perform a live experiment.

The pristine input was `.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`, SHA-256 `e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`. Read-only Ghidra work used project `destiny`, program `EBOOT.1.24.elf`, with raw PowerPC disassembly from `tools/disasm_ppc_elf.py` used to validate control flow and register arguments.

## Session-reason path

Started from translator `0x0035dd14` and tables `0x012f9ca0`, `0x012f9ccc`, and `0x012f9cf8`. The translator reaches those tables for selected slot state 31 with session category 11/reason nonzero, or state 35 with the reason returned by `0x00335940`. It explicitly rejects reason zero, proving that `badger` and the reason-0 aliases of `emu`/`koala` are not emitted by this route.

Instruction and decompiler-reference searches found the actual current-session field writers:

- `0x00900344` is the category/reason/time setter behind thunk `0x0090033c`.
- `0x00900454` is the current-member/per-member setter behind thunk `0x0090044c`.
- `0x00902d28`, `0x008f9c2c`, and `0x008fa4d8` reset category/reason to `-1/0`.
- `0x0090d720` copies category, reason, and timestamp from an event record into the session setter.

The category-11 call chain is `0x0033b5f0..0x0033b734 -> 0x001dabb8 -> 0x0090044c`. Accessor `0x001dabb8` returns the signed byte at activity-membership member-record-relative `+0x248`. Function `0x00271604` copies the same byte into an outbound member/session event, so the reason is replicated membership state rather than a UI-local diagnosis.

An executable scan for stores to member-record `+0x248` found one direct store at `0x00519c64`. Decompilation showed it is generic zero initialization in an object constructor. No local switch assigning distinct semantics to reason values 1 through 10 was found. The durable result therefore records the proven member/session termination provenance and rendering context, while marking each numeric subtype's exact name unresolved.

## Public phase producers

Validated predicate 36 around `0x0035f760..0x0035f8dc` with raw disassembly. It reads the signed phase from `manager+0x89` through `0x00350648`, requires phase above 6, and dispatches phases 8 through 19 through `0x012f9a90`.

The producer audit found these direct `+0x89` stores:

| Store | Phase | Result |
| ---: | ---: | --- |
| `0x003542a0`, `0x00354f54` | 8 | Selected activity-slice resolver cannot advance. |
| `0x00354d7c` | 9 | `atomic-cascade-join-data` goal member is terminal/failed. |
| `0x00354ab8` | 12 | Current-session-member state-10 wait timer expired. |
| `0x00351074` | 13 | Slice resolver status 0/5. |
| `0x003510a8` | 14 | Slice resolver status 6. |
| `0x003510dc` | 15 | Slice resolver status 7. |
| `0x00351014` | 16 | Cached/live public service identity mismatch. |
| `0x00350e50` | 17 or 18 | Primary or secondary public slot state is above 8. |
| `0x00350eb8`, `0x00350f1c` | 19 | Missing/unusable target membership or identity reference. |

The two phase-8 paths differ slightly: `0x00354144` maps resolver status 5/6, while the reconciliation path at `0x00354e70` maps 5/6/7. Reading jump table `0x012f6fec` confirmed targets for all seven statuses. `ResolveActivitySliceSetStatus` at `0x0014db90` establishes status 5 as invalid/missing activity-resource data, 6 as set `+0x1154`, and 7 as failure set `+0x1194`.

The phase-12 path was bounded at `0x00354980..0x00354ab8`: it resolves the current member, requires member field `+0x5c == 10`, arms timestamp `+0x580`, loads the configured timeout from `0x00126e54+0x1c`, and stores phase 12 after expiry. The enum label for member state 10 was not recovered.

The phase-16 static writer agrees with existing live evidence in `progress_logs/evidence/20260914-strike-pair-live/identity-mismatch.json`. Phase 19 has several branches in `0x00350cd8`, all bounded to absent backing state or public target references that cannot be resolved or matched; the summarized semantic label is therefore marked inferred.

An executable-wide direct `+0x89` audit was supplemented with `GhidraFindOffsetStoreContext.java 0x88 10` to find word/halfword stores that could overlap the phase byte. In the public-manager region, the only `+0x88` store was a byte store at `0x00350c3c`; it cannot write `+0x89`. No producer for phase 10 or 11 was found. Predicate 36 nevertheless supports them and invokes the primary/secondary public translator in mode 1 before falling back to `chupacabra`/`cobra`. These phases are recorded as reserved, indirect, or unreachable rather than assigned speculative meanings.

## Predicate 37 handoff

The controller-predicate audit supplied predicate 37's bounded mechanics. It subtracts `0x008c0e70(...,2)` satisfied bits from requested mask `param+0x28`, holds if `0x0034b448(2)` says the service/transport object is absent, and otherwise calls `0x0034c19c(2,remaining)`. That helper runs callbacks for bits 0, 8, and 3 in manager states 6 through 9. `mantis` is the default when lower-23 dependency bits remain. Their symbolic labels were not recovered.

## Outputs

- `tools/data/client_error_re/session_public.json`: 42 assigned codes, each with explicit `proven`, `inferred`, or `unresolved` confidence.
- `notes/client-errors-session-public.md`: current concise model and unresolved boundaries.

No main-catalog changes or commits were made.
