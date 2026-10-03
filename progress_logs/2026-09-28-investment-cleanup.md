# Investment cleanup continuation — September 28, 2026

The previous delegate stopped at a usage limit with partial unvalidated edits.
This lane preserved all earlier account/transport/persistence/common changes and
recovered the exact common baseline 1f8522909c31b78e39bce2549925e33d2e35316b7590fb8201258bdb2cc923de
(1161 files), remote `check-common-implementations`. Owned workspace throughout:
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/`.

Initial audit found no owned RE/test jobs running; only unrelated Ghidra
containers remained. Completed pending investment native stdout was recovered
from the owned read-only a7950 project. The old focused log had a DB failure
(expected 320, generated 113); local files were newer. The recovered partial
source was streamed and hash-verified as 1167-file manifest 342131d9ff307d550611d905876b6ac2a2786ce4a3a877007268598bccb10087,
`source-investment-recovery-baseline.tar.gz`, with its manifest inside. Its
focused investment/DB/BAP tests passed after syncing; this was not approval of
its speculative semantics. No local build, DB or archive was created.

## Native header investigation and conservative decision

ELF SHA256 c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8;
patch provenance `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Project `/dev/shm/d1-guardian-ship-re-20260927/project`, destiny/EBOOT.1.24.elf,
read-only/no-analysis in owned container d1-investment-recovery-20260928,
image netbugz/ghidra-mcp:7.0.0, bounded 6 GiB / 4 CPUs, removed after each job.
No host registrations or unrelated containers changed.

Schema 80801714/root 011d7d7c field 3 is selected +0x30, nested 80804a18/root 0115a5b4.
Its field 0 is offset 0, type 5, width 32, bias 80000000; field 1 is offset 8, nested
fixed 320 array 8080547d. Native c40058/c40260 traverse 320 references at
selected +0x38/stride 0x20; c3fff4–c40000 swaps per-entry +0x14 metadata. These
establish layout and metadata use, not header allocation behavior. Pending
0109c9a4/0109d1a0 outputs concern stack capacity. Additional bounded
+0x30/+0x38 cluster candidates 0109fc50/0109fe54/c30464 proved package-handle
relocation, not selected-header consumption. The header consumer remains unknown.
Prior c5b068/c5b9d0/c5be74 merged-unlock mapping did not establish 617/708's
intent; absence of immediate literals does not exclude indirect consumers.

Root approved the conservative split: the provisional max(header, Meta1 + 1)
allocator, new snapshot header policy and assumption tests were removed. Their
complete partial source remains archived above. No schema/cursor was invented
for the all-references-deleted case. Existing 112 default and 320 snapshot/rebuild
header values are retained as named compatibility policies; fixed 320 capacity
has its own constant. Current touched comments no longer assert next-order
semantics. Prior state-derived membership/metadata preservation is unchanged.

## Retained cleanup and verification

- Mission/bounty XP targets resolve public progression identities through the
  catalog Slot, with explicit reward-hash→progression-hash conversion. Existing
  reward amounts, scopes and receipts are unchanged.
- Starter selection is keyed by class/bucket; template positions no longer
  choose class-specific items. Test reverses the template and compares each
  resulting bucket's complete item definition.
- Native two-bit versus historical three-bit history has named values and one
  conversion. All 8 legacy values survive actual JSON profile decode; expected
  native pairs remain 0/0, 1/1, 2/2, 3/3.
- Progression thresholds are deep-copied; test mutation cannot change later rank
  eligibility. Slot-relocation test swaps valid IDs 3↔23, 5↔25, 17↔37 and checks
  mission/bounty targets. An initial +200 test exceeded native capacity; a
  subsequent modulo-row-count revision exposed sparse-catalog assumptions.
  Final test uses explicit valid slots. Production 127 slot bounds are retained;
  catalog length must not replace them.
- Three authored mission bindings remain explicit local event policy. Only two
  bounty claim-history mappings are supported; catalog reward rows alone do not
  authorize expansion. Existing fail-closed tests remain.
- Warmind item/history identities resolve through shared catalogs. Policy docs
  distinguish preceding 530/frame 55863 from 613/617/708 plus grant/frame 55865.
  This is one confirmed Warmind capture; July 26 vehicle linking is Venus.
  Non-discovery flag semantics/write predicates remain unknown.

Temporary representative serializer audit compared the exact common baseline
and conservative source: 27 full snapshots (three classes, metadata -1/0/900,
headers 112/320/1200), four explicit deltas and one removal, 32 cases total.
Concatenated output SHA256 b6ed1ff54ee8ddda5f719cabac9145604969307cdf468613070f9fd6c96af01e
matched. No golden packet file or audit test remains in either checkout;
source/logs stay in remote `investment-audit/`. This verifies unchanged wire
values, not the unknown header's meaning. Removing its speculative snapshot test
initially left an unused import; it was removed before final focused checks.

Final source/check/cleanup receipt follows below. Full-suite/browser/final
whole-cleanup validation belongs to the later final lane; no gameplay, commit,
push or deployment is claimed here.


## Final delivery receipt

Exact final source: 1,165 files, manifest
`3ec75b9949d0c55b025d314f7b7361bdb1a3a340a38640679cf40b6d7fb241e3`,
`check-investment-cleanup/source-investment-final-manifest.json` in the remote
workspace. Archive `source-investment-final.tar.gz` SHA256:
`30ef734a79eaba2fe0bde5cb04353b96cc9ca0351c4d4d2905ab48ab1f7283c8`.
All manifest entries and absence of unexpected Go files were verified after
checks; all present Go files are formatted and `git diff --check` passes.

Focused SQLite investment/DB/BAP and PostgreSQL 17 DB passed on source manifest
`673e3ede997dd1639b5206e460532205b7a45a43104e2fdc47a8831c1548e24a`.
Staticcheck then caught two capitalized Warmind error strings. Only those
strings changed in the final source above; scoped staticcheck and the complete
focused race command passed on that final source. No unchanged PG/browser/full
suite was repeated for this wording delta.

```sh
pattern='Starter|History|Progression|Bounty|MissionQuest|WarmindSparrow|Reward|OwnedResource|ItemGrant|Import|Inventory'
go test ./v2/internal/investment ./v2/internal/db ./v2/internal/bap -run "$pattern" -count=1
D1_TEST_POSTGRES='postgres://ad_astra:ci-only-password@127.0.0.1:55439/ad_astra_test?sslmode=disable' go test ./v2/internal/db -run "$pattern" -count=1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/investment ./v2/internal/db ./v2/internal/bap
go test -race ./v2/internal/investment ./v2/internal/db ./v2/internal/bap -run "$pattern" -count=1
```

SQLite focused durations: investment 0.187s, DB 2.677s, BAP 2.047s;
PostgreSQL DB 31.535s. Final races: investment 2.689s, DB 50.394s, BAP 32.666s.
The disposable `postgres:17-alpine` container
`d1-investment-cleanup-pg-20260928` was removed; the six preexisting a3950x
containers and two unrelated a7950x Ghidra containers were untouched. The owned
read-only Ghidra container is absent. No local artifact pruning was necessary.
No runtime, controller, assist, host registration, commit, push or deployment.

Compact hashes, native layout evidence and limits:
`captures/ps3/analysis/20260928-investment-cleanup/summary.json`.
Current notes: `notes/investment-policy.md`, with schema and Warmind pointers.
The bounded investment lane is complete. SignOn and final whole-cleanup
validation remain separate queued work.
