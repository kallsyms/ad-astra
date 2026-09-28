# Shared admission differential correction — September 27, 2026

All gameplay runtimes remain stopped. This bounded stage fixes publication and
optional-count semantics in shared selected-account admission. It does not
establish packet parity, solve the missing troops, or modify encounter commands.
No commit or push was made; previous dirty work is preserved.

## Independent evidence and resulting behavior

Five independent runs: full May28 Guardian, May28 opening runs23:52:21 and
23:56:41, July30 Guardian, and June16 Tower. Exact sources/hashes/frames are in
`captures/rpcs3/analysis/20260927-offline-admission-audit/corpus.json`.
All five initial S05 packets start the stream, initialize the authored count,
have no owners, and reset the global scoreboard for the C03 character.
Acquisition omits count in all five; its owner/generation/ready tuples already
matched generation. Tower additionally publishes a41bit scoreboard delta.

The shared admission path previously emitted no scoreboard and stream-start
false. It now emits the current typed scoreboard with stream-start true before
scene publication. Auxiliary world admission starts an empty stream. Acquisition
retains count by omission. Authored scoreboard identity comes from the existing
Tower/destination admission layouts, not a Guardian record/frame recipe.

Fresh host admission owns one joining character. Shared Tower guests dispatch
through `handleSharedTower -> joinSharedTower` before this core path; their
reserved room roster is projected by `a.playerScene`. That separate guest
admission still needs an audit and is not claimed corrected here. Duplicated
joins bypass sensor initialization. Resumed mission admission serializes its
retained scoreboard (including statistics/rewards/reference); it does not replace
owned state. Existing scene-init/refresh behavior remains intact.

## Strict remaining differences

The first generated scoreboard is1565bits versus1662bits in all five captures.
Typed comparison agrees on every included field, but optional `Unknown4460`
remains absent. Its+08 u64 equals the corresponding C03 service token in every
run. Its required+00 signed scalar is0 for Guardian,12 at Tower admission, then13
in Tower's sparse41bit acquisition delta (whose token is omitted). Correlation
does not establish the counter's initialization or update policy.

Read-only native descriptors confirm808008d0/root011fe8b8+4460 contains
8080055b/root011f021c: required biased signed32+00 and optional type10/u64+08.
Neither descriptor supplies an application constructor/default. Existing RE
had not resolved the consumer; no Ghidra instance was running and none was
started. The tracked descriptor extract retains the ELF hash and CA patch
manifest. Next RE must find this child's native constructor/default and consumer
before emitting its token together with an invented required scalar. This97bit
omission and Tower's41bit delta are deliberately visible.

Initial sequence still differs (generated1 versus retail10/11), because the
original service/bootstrap epoch is not reconstructed. Guardian acquisition
differs only in sequence in the direct comparison; Tower also lacks its41bit
counter delta. First response-kind divergence stays ordinal8 in all four
Guardian runs: retail S01, generated membership S0b after first C15. No captured
delay or reordering was introduced. Third-S05 scene composition, S04 metadata,
global assignment provenance, sparse/full actor publication, and departure
remain later work. Counterfactual dispatch success is not client acceptance.
The five initial boards do not establish all activity policies: July30's
cinematic-only City connection2 has a243bit initial board, outside this typed
comparison. This correction reuses the existing shared scoreboard defaults;
City/cardinality policy and shared guest admission need separate evidence.

## Checks and reproducible artifacts

Final owned a3950x checkout:
`/home/nickgregory/d1-generated-acceptance-20260926/check-admission-audit/`.
Final source archive/manifest: `source-admission-reported.tar.gz`,
`source-admission-reported-manifest.json`;1126 files, manifest SHA256
`9a6eca7dd04f4a3372305b020ef5d33e51746dac67651a8adadb1f0b390bb4a4`.
Every source hash was verified.

The exact Go-checked snapshot is `source-admission-delivery*`, manifest SHA256
`3ec32636f2dedae0308228f4cf7dbc37555a1584556666fd9652ad79adceae69`.
Final reporting differs only in `tools/README.md` and the Python analyzer's
signed count decoding. All Go source hashes are identical. The analyzer now
reports22/5 rather than biased raw2147483670/2147483653; actual Guardian/Tower
packets and the regenerated report were checked independently.

Before evidence was reproduced byte-identically in `check-admission-baseline/`
using untouched prior production plus the final diagnostic. Archive/manifest
`source-admission-baseline*`:1123 files, manifest SHA256
`f1ae6ca7a1a1441a5b7709740d2a21c9eb0d6709be0f0387c0f02928f78c1013`.

- `go test ./...` passed; `admission-go-test.log`.
- Pinned `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` passed;
  `admission-staticcheck.log` (toolchain selected Go1.26.8).
- Focused admission/shared Tower/client scene race checks passed;
  `admission-race.log`. Behavior tests cover primary/auxiliary admission,
  duplicate joins, repeated publication and retained statistics/rewards.
- All present tracked/untracked Go files formatted; `git diff --check` passed.
  No PG/UI/image checks were needed for this protocol-only change.
- Six affected Python schema-array/mission-reconciliation checks passed
  (`python3 -m unittest tools.tests.test_sensor_schema_arrays tools.tests.test_mission_reconciliation`);
  no ELF-dependent tests were skipped.
- Frozen actual-dispatch reruns accepted1200 inputs each for May/July,20 each
  for both opening variants, in2.448s/2.664s/0.454s/0.462s; no dispatch errors.

Run `TestOfflineAdmissionCaptureAudit` with absolute
`D1_ADMISSION_AUDIT_OUTPUT` in each source checkout. Then use
`tools/audit_selected_admission.py before.json after.json --dispatch AUDIT ...`
as documented in `tools/README.md`. Actual-dispatch audits use the existing
`TestOfflineGuardianDispatchAudit`, connection1, limits1200/1200/20/20 and
absolute capture/output paths. No expected server state is loaded into the
generator. The new direct diagnostic is separately labeled; it does not replace
the real handler/lease checks.

Bulk outputs retained in the owned remote workspace:

| File | SHA256 |
| --- | --- |
| `admission-before.json` | `6b76863c9b5aaba1e6b06c48eff9ccade42d9e164eca3cc1ae8cc197bd512d20` |
| `admission-after.json` | `768217ffda425152581f7fa719b9f4d66768fc4355be1bd579fc19c060536f6a` |
| `admission-comparison.json` | `3104db382f08dcf57a8e45369a0f90cd2471bbca420aeec3c4754457f68e2a69` |

The compact comparison is tracked under the new evidence directory; it includes
the four full `admission-dispatch-*.jsonl` hashes. No bulk stream was copied
locally. Production changes are `activity_admission.go`, `tower_admission.go`,
`selected_account_core.go`, and new `selected_account_sensor_admission.go`.
The existing offline harness additionally decodes scoreboards inside ownership
packets. New behavior/diagnostic tests, report helper, current ledger and tool
documentation record the scope; no serving capture reader was added.
