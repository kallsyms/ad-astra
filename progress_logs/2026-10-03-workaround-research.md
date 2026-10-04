# October 3: workaround and seed research spike

## Scope and starting point

Committed the preceding remediation as `826f797`, **Harden session handling and
consolidate protocol implementations** (159 files). No push was requested or
performed. The new request was research into sections 2 and 3 of
`progress_logs/code-review-2026-10-03.md`; the complete root-level
`code-review-2026-10-03.md` supplied the detailed appendix.

Read the current notes before following the review's historical leads. No
subagents, live emulator run, game memory writes or production behavior changes
were used in this spike. Current conclusions are consolidated in
`notes/server-workaround-research.md`.

## Methods and provenance

The Ghidra MCP reported no running instances. Used read-only headless Ghidra on
a7950x with the existing PS3 1.24 project and image
`netbugz/ghidra-mcp:7.0.0`. Program identity was checked in Ghidra and independently
against the local ELF: SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
This is the CA-only artifact recorded by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The local copy is `.d1/ps3-capture/EBOOT.1.24.ca.elf`; it is not a durable artifact.

Independent evidence sources:

- Native descriptor fields, decoder dispatch, C06 send and idle C0f generation.
- Four tracked hardware exports, listed in `incident-layouts.json` below.
- Existing package-derived object-token joins in
  `notes/mission-player-interaction-state.md`.
- Current Guardian grant, seed materialization, migration and projection code.
- A disposable SQLite experiment reproducing the legacy-item collision.

Durable output: `captures/ps3/analysis/20261003-workaround-research/`.
No raw binaries, project databases, authentication material or bulk logs were
added. The Ghidra extraction script verifies the input hash and creates missing
instruction listings only; changes are discarded by `-readOnly`.

Reproduce the native excerpt in an existing compatible project:

```sh
docker run --rm --name d1-workaround-readonly --memory 6g --cpus 4 --user 0 \
  -e JAVA_TOOL_OPTIONS=-Duser.name=nickgregory \
  -v /path/to/project:/project -v /path/to/evidence:/work \
  --entrypoint /opt/ghidra/support/analyzeHeadless \
  netbugz/ghidra-mcp:7.0.0 /project destiny -readOnly -noanalysis \
  -process EBOOT.1.24.elf -scriptPath /work \
  -postScript ReadWorkaroundEvidence.java
```

Reproduce the capture audit from the repository root:

```sh
python3 captures/ps3/analysis/20261003-workaround-research/audit_incidents.py \
  --elf .d1/ps3-capture/EBOOT.1.24.ca.elf --output /tmp/incident-layouts.json \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260731-002503/decrypted/decrypted_bap.jsonl
```

## Findings

1. Native C06 success writes activity-client `+de8`; the idle keepalive path
   compares that timestamp with current time and interval `+6bac`. Continuous
   sensed traffic genuinely suppresses C0f, unless the separate `+0d` flag
   forces it. Guardian's workaround has a general transport explanation.
   The receiving watchdog and precise timeout threshold remain separate work.
2. All 36 spawn, 19 short interaction and 22 target-bearing interaction reports
   in the chosen corpus consumed their candidate descriptors completely, with
   zero padding. There were no envelope or candidate-decode failures. Spawn
   enum `+18=2` identified the four observed respawns; 0/1 covered the other
   32. These are observations, not proof that all legal enum values are covered.
3. Target-bearing interaction `+40` matches six independent June 16 authored
   target tokens. Its three-float vector is plausible world position data;
   the trailing word and precise positional role remain unnamed. The short
   report contains only the common header. Dark Within currently accepts these
   events by tag/length without checking their subject key.
4. The first main C0c selectors are 4, 0, 2 for one account, followed later by
   additional 0/2 pairs for peer keys. The request's selector and key are better
   state-machine inputs than a count of arbitrary requests. This does not yet
   prove the required Director/configuration ordering.
5. Guardian's legacy item key collides with showcase Fatebringer. The disposable
   test passed by reproducing the defect: the legacy ownership branch matches,
   the grant transaction returns false, Fatebringer survives, and no Khvostov
   exists. The test was removed after recording `seed-collision.txt`. A new
   character without that key is unaffected by this particular branch.
6. Exact demo identity suffixes are not required by the inspected projection
   paths. Migration provenance and aliases remain functional. Deleting those
   markers would change inventory recovery behavior; removing a literal from
   normal projection is a different task.

## Negative results and limits

Searching schema parents narrowed the spawn/interaction layouts, but did not
produce a valid combat decoder. An experimental reader for type25 did not
consume the combat bodies; it was not retained or used to claim field meanings.
The 634 combat reports remain explicitly outside the audit's decoded coverage.
The 58-byte interaction also fits a five-u32 descriptor, so exact consumption
alone is insufficient; target-token joins and vector structure provide the
additional evidence favoring `80802f35`.

An early decompiler helper only bypassed the `00d989xx` ABI save thunks;
functions using `010a21xx` or misclassified bit-reader calls were truncated.
Final claims use complete forced instruction listings, not those decompiles.
Exploratory references at arbitrary words preceding schema roots did not reveal
useful constructors and are not treated as evidence.

The timer constant is absent as a literal signed32 value in the inspected ELF.
A float pair ±63,072,000 at `013c0270/013c0274` is a numerical lead for a 10-Hz
conversion, but bounded reference searches did not connect it to the wipe timer.
No field rename or timing change follows from it. Extra/Goal, cinematic cue
durations, general fixed-actor/squad demand, door triplets, Warmind wave overlap
and the remaining investment write predicates were not solved in this pass.
Existing October 3 investment findings are not presented as new discoveries.

## Validation and next implementation boundaries

Passed the one-off collision reproduction and these existing behavior tests:

```sh
go test ./v2/internal/bap -run \
  '^(TestCommittedInventoryMutationUsesOwnedStateAfterEnqueue|TestGuardianCinematicCommonStateUsesLiveIdentityAndCounters|TestNoSeedBAPSessionPersistsActivitySessionWithoutCharacter)$' \
  -count=1 -v
```

The inventory test emitted its existing missing-session sequence-persistence
warning; its independent-owner and projected-item assertions passed. The empty
store test deliberately uses the local service-token fixture, so it is not
evidence for arbitrary service-token compatibility. No new in-game compatibility
claim is made. The preceding commit's broader validation remains recorded in
`progress_logs/2026-10-03-review-remediation.md`.

The highest-confidence follow-ups are a provenance-aware legacy weapon repair,
owned target-aware interaction parsing, a typed spawn incident adapter, and
shared activity liveness scheduling. Full combat decoding and replacing resource
ordering gates should proceed independently, with native producer/consumer
traces rather than more capture-length exceptions. Keep the remaining mission
policies explicit until their dependencies are recovered.
