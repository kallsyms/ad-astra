# Two-client shared Tower crossing acceptance

On October4, host connection1 and guest connection3 each completed Plaza24 → Hangar16 → Plaza24 while the other remained in Plaza. Each destination reached C15 state2, stayed loaded for at least60 seconds, and showed the NPC model/name: Amanda in Hangar and Rahool in Plaza. Both named remote avatars remained visible after the roundtrips. [proof.json](proof.json) pins the exact Tower source manifest, binary, client patch manifest, source checks, wire checks, native receipts and artifact hashes.

This evidence uses source manifest `d4bd58ac…` and server `4da57a2d…`, before later combat-decoder edits. The wire report's codec hashes identify the analysis tree; they are not a claim that a later analysis tree ran in the emulator. The frozen crossing trace precedes the separate fault/departure/rejoin trial.

## Reproduce offline checks

Run from the repository root:

```sh
python3 captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/run.py captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/repaired-wire.jsonl --output /tmp/repaired-report.json --require-roundtrip 1 --require-roundtrip 3 --require-active 1 --require-active 3 --require-settled
python3 captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/run.py captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/negative-wire.jsonl --output /tmp/negative-report.json --require-roundtrip 1 --require-roundtrip 3 --require-active 1 --require-active 3 --require-settled
```

The first command exits0. The negative control exits1: it detects two absent resident Hangar simulators, two recipient epoch skips, and one ownership-generation disagreement. Both negative-control roundtrips reached state2, showing why transition coverage alone is insufficient. Native failure context and disassembly are in [the parent evidence](../tower-failure-evidence.json).

`verifier.go.txt` is an offline Go overlay, not a package test. The runner creates a temporary overlay and immutable input snapshot; serving source is never changed. A successful Go test invocation only means the report was produced. The runner's exit status evaluates the actual invariants and requested coverage.

## Extraction and privacy

`run.py <original-combined-trace.jsonl> --extract --output <extract.jsonl>` creates an allowlisted extract plus its manifest. It retains frame order/time, activity connection, direction, selected-account message id and payload. No transport authentication, main-account, SignOn or Demonware traffic is retained.

Routing service tokens are zeroed in the typed envelopes and repeated C03/S04 join objects. Every other retained field is unchanged; the extractor first asserts unredacted typed serialization is byte-identical. These are explicitly transformed extracts, not complete raw captures. Activity hardware/account/character/session identities remain for admission and ownership equality. Original source hashes, extract hashes and codec hashes are recorded in manifests. Full original and compact reports agreed exactly apart from input/provenance before retaining the141-row repaired and131-row negative extracts.

The allowlist is C03/C0c/C0d/C0e/C15/C19/C1a/C20 and S04/S05/S0b/S17/S18/S1b/S2a. S05 retains ownership and stream-start rows only. C0c/C0d/S1b are preserved for separate reservation analysis; this verifier does not automatically prove all reservation lifecycle semantics.

## Independent acceptance rules

- C03/S04 identity and correlation agree; duplicate joins cannot rewind epoch, and late joins inherit the active room epoch.
- Native S2a/S18 advance exactly one byte with wrap; S17 accepts current/current+1. These rules come from native dispatch/assertions, independently of the server's counter implementation.
- Private crossing claims remain subsets of that recipient's C19/C20 releases. S18 mask/enum matches a preceding C1a anywhere in the room. Recovery claims outside release correlation are counted explicitly and require separate allocation analysis.
- Grants never duplicate active simulators. At each state2, exactly one current resident simulates the map; enabled ownership names that recipient's hardware; active streams agree on owner, generation and epoch.
- Post-Current stream-start publication contains every authored local sensor key. Codecs and package catalogs provide structural decoding; this audit does not independently re-prove their original reverse engineering.
- Both requested roundtrips require Current24→16→24 and state2 after both legs. Final settled checks require consistent ownership/epochs and no unanswered joins; active-connection checks require the specified streams to remain admitted.

The verifier supports one shared Tower room and evaluates wire evidence, not native rendering, controller response or dwell. Screenshots and driver receipts supply those separate observations. Guarded player relocation assists travel to measured boundary and inspection poses; ordinary controller inputs cross the boundaries. No authority, epoch, sensor or enemy-state memory was changed.

Original driver summaries deliberately preserve their `unverified` solo protocol-oracle result. That oracle assumes source reacquisition and same-stream purge matching that do not apply to shared rooms; its assertions were not weakened. Guest Rahool OCR also remains false, while direct screenshot review clearly confirms the model and Master Rahool/Cryptarch label. Existing RPCS3 graphics artifacts remain visible; this is not graphics-correctness acceptance.
