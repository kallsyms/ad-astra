# Unlock expression consumer inventory

Offline PS3 1.24 research, October 16, 2026. Current interpretation and limits:
`notes/unlock-expression-contexts.md`. Export command template:
`tools/README.md`, section Quest vendor rules and progression policies.

- `contexts.json.gz`: deterministic graph of installed expression bytecode,
  syntax trees, consumer contexts, flag/scalar reverse references, objective
  producers and input fingerprints. `offset` names the owning record;
  `expression_field_offset` names the count/relative-pointer pair for the
  expression. Public manifest/item names are identity annotations.
- `contexts.md`: compact character-slot index into that graph.
- `coverage.json`: union with the explicitly supplied older 339-slot catalog.
  New graph: 584 slots; union: 757; additional slots: 418. This is reference
  coverage, not 757 fully understood flag definitions. The older catalog's
  evidence remains in `notes/director-unlock-slot-catalog.md`.
- `native-excerpts.txt`: selected Ghidra decompilations showing expression
  evaluation, vendor action choice filtering, sale prerequisite consumption,
  and the child iterator's different subarray. Includes pristine ELF digest.
  The iterator was decompiled with analysis-only save-helper normalization;
  the project was read-only and changes were discarded.
- `action-namespace-review.json`: two concrete cases where blindly interpreting
  action `+0a` as a runtime flag makes a suspicious cross-feature association.
  These are unresolved hypotheses, excluded from coverage and write edges.
- `result-consumers.txt`: follow-up native result paths, including reverse
  Director state selection, global key publication and forward vendor event
  selection. Includes bounded analysis-only save-helper normalization records.
- `result-cases.json`: eight offline worked state-selection cases against
  installed predicates, with explicit hypothetical input assignments. These
  establish priority behavior, not actual retail account state or reward grants.
- `expression-direct-calls.json`: executable-section branch scan correcting
  incomplete Ghidra xref coverage. Indirect calls remain outside its scope.

This is derived structural evidence, not a capture of retail writes. No live
gameplay validation or state mutation was performed. There are no credentials,
console-private data, patched binaries, or raw package files here.

Validation: export twice with byte-identical gzip/Markdown output; all 57 vendor
rows reparsed equal to the existing independent October 14 vendor export;
152 scalar mappings agree with the existing generated native-source catalog;
focused polarity, malformed-expression and namespace-collision tests pass.
