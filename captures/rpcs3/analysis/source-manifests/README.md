# Accepted native source provenance

`index.json` resolves source-manifest hashes in the accepted Guardian D, City F,
Dark J, Restoration W, Warmind X, Lair AC/AD, shared Tower and destination proofs.
Each manifest is preserved once under its own SHA256 filename. Proof bodies and local-path metadata remain unchanged except the documented
Warmind X filename-only supersession: its archived preflight harness is now
`.go.txt`, preventing accidental Go package discovery. The harness bytes and
all native assertions are unchanged. The index records old/new proof hashes
and supplies durable lookup for historical source-manifest paths.

The manifests contain only source/tool/test/packaging filenames, sizes and
SHA256 values. They bind the tested source, not a complete worktree, reproducible
binary archive or complete retail coverage. No source blobs, binaries, captures,
credentials or private runtime state are embedded here. City F's proof separately
records its diagnostic fixture overlay and that the selector override did not
activate; the manifest is the production source it names.

The final validation source differs from the latest accepted native production
only in three test files: the behavioral startup audit acceptance update and two
readability fixes required by staticcheck. `index.json` records exact old/new
file hashes. Documentation and proof artifacts are reviewed separately in
[the final validation record](../../../../progress_logs/2026-10-03-final-validation.md).

Verify each manifest SHA256 against its filename, then hash the source files to
check a checkout. Proof SHA256 values in the index bind the accepted evidence
without rewriting it. Different manifests record different historical source
snapshots; a newer tree is not expected to match every earlier trial.
