# 2026-09-14 Client Error Controller Predicate RE

## Scope

Statically analyzed the v1.24 PS3 world-controller default predicate evaluator
at `0x0035ead4` (body `0x0035eadc`) and default-code table `0x012f9c08`.
Covered predicates 0..37, the predicate-19 result mapper, and the adjacent
Chicken/Chimpanzee wrappers. Public-transition phase internals under predicate
36 and the detailed Mantis entry under predicate 37 were coordinated with the
session-controller analysis rather than duplicated.

The input was the pristine local ELF:

- `.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`
- SHA-256: `e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`

No emulator was started and no game binary was patched.

## Method

Read the current client-error, controller-tripwire, and network notes before
examining the catalog. Used the catalog's `default_predicates` values to verify
the 38 table positions and 37 distinct default codes. Decompiled the dispatcher
and its immediate/deeper callees from the existing read-only Ghidra project,
serializing project access with the other RE agents. Saved local raw output in:

- `.d1/runlogs/client-errors-controller-20260914/immediate.txt`
- `.d1/runlogs/client-errors-controller-20260914/deeper.txt`

Used `tools/elf_ppc_refs.py` for executable-wide direct-call and data-reference
checks and `uv run --with capstone tools/disasm_ppc_elf.py` to verify branch
arguments and stores where the decompiler lost prototypes. In particular, the
disassembly confirmed the predicate-22 producer's stores to object `+0xc2` and
the predicate-19 wrapper calls and immediate error codes.

## Results

Created the durable machine-readable evidence map at
`tools/data/client_error_re/controller.json` and the current findings note at
`notes/client-errors-controller.md`.

High-value results:

- Predicate 0 is a stage-specific watchdog rather than a generic network
  timeout. Stage 28 selects Mongoose `0x011`; stage 32 uses 600 seconds; all
  other stages select a field from the controller config.
- Predicate 1 is a selected-platform-user inactivity watchdog. Its stage-23/27
  branch selects `0x013`; its stage-36 branch retains `0x012` and requires both
  stage and user timers to cross thresholds.
- Raptor is the configured minimum-MTU check using
  `CELL_NET_CTL_INFO_MTU`.
- Orange is global platform/account state not equal to enum 3 while online
  player state exists.
- Weasel is primary BAP slot-0 status not equal to resolved/connected state 3.
- Olive is the successful virtual-owner path followed by false character/data
  readiness.
- Bird is a queued replication diagnostic failure; the writer is named
  `SetReplicationDiagnosticFailure` in the analyzed program.
- Bison is absence of an active activity resource.
- Predicate 19's Pig/Pigeon/Pony/Porcupine/Porpoise sequence is grounded in its
  producers: descriptor lookup failure, subtable lookup failure, destination
  slot failure, installed identity mismatch, and the state-3 incremental
  sequence/ordinal mismatch (initial/full flag-bit-0 operations bypass it).
- Chicken additionally has a configured activity-startup timeout wrapper.
  Chimpanzee reads the adjacent version-incompatibility flag.
- Predicates 26 and 27 are switch holes. Predicates 12, 13, and 35 explicitly
  return no error, making their defaults unreachable from this evaluator.
- Peach and Papaya are slot-0/slot-1 unsatisfied service-prerequisite masks.
  Missing transport returns HOLD; failure after a live transport selects the
  default code. Mantis is the corresponding slot-2 predicate and was handed to
  the session-controller catalog owner with its mask/validator evidence.

Some subsystem labels could not be recovered safely. Codes `0x091`, `0x092`,
and Mulberry are therefore documented with their concrete counter/gate/object
conditions, producer or callee addresses, and suggested runtime observations
instead of assigning folklore meanings. Marionberry has two independent
producers; the code name alone does not distinguish them.

## Validation

Parsed `tools/data/client_error_re/controller.json` with Python's JSON parser
and checked that every entry uses one of `proven`, `inferred`, or `unresolved`.
The file contains the 36 controller-owned distinct default codes plus nine
special/substituted codes. Mantis `0x10f` is intentionally maintained by the
session-controller owner.

## Authentication follow-up

After the controller pass, traced the ten-code authentication/SignOn family
feeding `MapSubsystemFailureToWorldControllerError` at `0x00535cc8`. Located
the runtime state-handler vtables from their initialization stores at
`0x00c62ecc..0x00c62ee4`, then followed the state-2 handler `0x00c62b40` to the
SignOn core result and its HTTP completion/response parser producers.

The durable result is `tools/data/client_error_re/auth.json`, with a compact
pipeline table appended to `notes/client-errors-controller.md`. The main
distinctions are:

- Squirrel is a received-body payload decode/use failure.
- Tapir is HTTP 500 or the decoded response's failure-reason enum 10.
- HTTP 503 and 509 enter retry result 4 and do not directly select Tapir.
- Swan is the fallback for a decoded failure-reason enum outside the explicit
  set 1, 4, 5, 6, 7, 8, 10.
- The other codes retain their exact numeric SignOn failure-reason enum rather
  than guessed policy names.
- `0x079` also has a distinct direct producer at `0x00368484` when context
  `+0x15c >= 1`; the field role remains unresolved.

Saved the read-only Ghidra evidence locally under
`.d1/runlogs/client-errors-auth-20260914/`. Project access was serialized with
the other RE agents and released after the batch.
