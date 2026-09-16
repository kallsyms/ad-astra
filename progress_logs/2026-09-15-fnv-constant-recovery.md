# September 15: source-constant FNV recovery

Request: identify random-looking 32-bit constants in server code and try to
recover their source names using QuickTag's wordlist and underscore splitting.

Read the existing global-activity, package-tooling, newer-type and protocol
notes first. These already established FNV-1 and recorded unsuccessful direct
lookups for twelve shared global flags. No emulator or server changes were
needed for this static experiment.

Added `tools/fnv-recover`, using Go AST inventory rather than matching numbers
inside comments or packed packet hex. Tests cover known FNV-1/FNV-1a vectors,
inverse arithmetic, full small pair/triple search spaces, retention of real
colliding prefixes, dictionary fragments, affixes, and inventory exclusions.

Scanned the local QuickTag dictionary at commit
`5abe72c742e89fde050f328c502fb9dd9d081711`: 4,449,879 entries. The initial
inventory cutoff of `0x01000000` omitted the valid `chest` hash `0x00d94704`;
lowered it to `0x00010000`, added a regression test, and reran. Final coverage
was 229 source values and 402,485 distinct underscore components. Ran all
component pairs, top-1000 triples, four separators, and whole-wordlist
prefix/suffix combinations. Exact command and corpus digest are preserved in
the tool documentation and current notes.

Useful new recombinations: `tower_common`, `vehicle_horn`, `vault_weapons`,
`vault_armor`, and `vault_items`. The names agree with their existing code
contexts. `ambient_penthouse` matches a Mars spawn hash but lacks enough context
to adopt. All twelve shared flags and the BAP child tokens remain unresolved.
Broad brute force produced many unrelated collisions, including ones for
known non-name constants; none were promoted to protocol facts or enums.

Durable result: `notes/fnv-constant-preimages.csv` (65 candidates, assessed) and
`notes/fnv-constant-recovery.md` (coverage, interpretation and limits). Full
4.4 MB candidate output and the 135 MB decompressed third-party wordlist remain
ignored. The scanner and documentation reproduce the search without them.

Validation: `go test ./...` passed; staticcheck v0.8.1 passed for the new tool;
`git diff --check` passed. A separate Python implementation independently
rehashed all 65 CSV entries and verified every recorded value.
