# 2026-09-14 client error catalog

Requested: reverse-engineer error codes so future debugging can go beyond
animal names. Used headless Ghidra in the read-only Destiny project, direct
instruction checks against the pristine 1.24 ELF, and package extraction on
a7950x. No game, server or RPCS3 process was launched or modified.

## Findings

- Constructor `0x00356c00` initializes all 284 numeric error slots. Their
  hashes reference dialog records, not directly localized strings. Following
  the UI-global dialog body hashes resolves 218 animal names.
- Seven translator tables contain 153 entries across activity-slot states
  and session reasons; a separate 38-entry predicate table supplies defaults.
- Baboon is primary activity slot state 36. The state-6 timeout writer at
  `0x0033ab60` and elapsed-time helper `0x00275a5c` corroborate the earlier
  Mars/Oasis run-317 watchpoint. Packet loss is not the only possible cause.
- Olive is predicate 21 / outer readiness status 5. Corrected the tempting
  interpretation of the inner data readiness test: `0x004885c8` returns false,
  not enum value 3. Pending resource work can fail readiness.
- Weasel is predicate 17 / required BAP slot not ready; status 3 corresponds
  to connection state 8 at `+0x10f8`. Cockatoo is public transition phase 16,
  including the already-proven peer service-identity mismatch.
- Corrected stale notes calling manager `+0x128` a timestamp. The store uses
  the requested stage argument; the tick compares it with current stage.

Current details and bounds are in `notes/client-error-codes.md`.

## Extraction and limits

Ghidra project ELF SHA256 is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The catalog instead requires pristine ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
The inspected constructor, error/slot functions, and translation-table ranges
match byte-for-byte. The SHA check prevents accidentally applying these
addresses to a different build.

Local Docker was unavailable; used the existing Rust/tiger-pkg environment on
a7950x. Initial extraction failed because the package symlink targets were
not mounted, then because linoodle needed its DLL in the working directory.
Both were corrected. Patch-4 and patch-5 package sets have different dialog
rows: the newer core row resolves Weasel where an older orbit row did not.
Some patch-5 globals string-container payloads export as zero-filled headers,
even though entry metadata reports a string container. Retained exact-hash
resolution through the readable patch-4 English bank; recorded all hashes and
explicitly preserved missing strings/dialogs. Did not invent missing names or
silently use table ordinals across revisions.

Tools added: bounded constructor/table/string decoder and offline trace
annotator; a small Rust string-bank exporter; separate maintained condition
annotations. Generated assets remain ignored. Only names, hashes, derived
conditions and reduced trace evidence are tracked. Full semantic meaning of
every slot/reason producer remains future work; the catalog marks unannotated
causes rather than claiming that localization proves a root cause.

## Validation

- Seven Python tests cover known numeric/name pairs, Baboon state mapping,
  duplicate names, fragmented/shifted strings, malformed tables, unknown
  errors and trace filtering.
- Catalog regenerated from the pristine ELF and extracted package inputs.
- Decoder correctly classifies saved run-10 Cockatoo and run-13 Olive and
  preserves LR and target stage. Reduced reproducible inputs and outputs are
  tracked in `progress_logs/evidence/20260914-client-errors/`.
- Rust exporter built and ran with the existing tiger-pkg 0.20.1 dependencies;
  source formatted with rustfmt. No Go implementation was changed.

Ignored working output: `.d1/runlogs/client-error-catalog-20260914/`.
Small diagnostic outputs are durable in the evidence directory above; game
assets and raw trace dumps are not documentation dependencies.
