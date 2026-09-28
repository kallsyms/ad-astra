# Offline encounter publication — September 27, 2026

All gameplay servers, emulators, controllers and assists stayed stopped. This
bounded stage inspected actor/squad retained authority using two independent
retail Guardian runs, then fixed one shared state-retention defect. No commit or
push was made. Root's orchestration log and unrelated dirty work were preserved.

## Finding and correction

May28 activationframe2276 and July30 activationframe4439 establish the same
seven actor commands. Unloadframe2366/4548 supplies revision2, active count5,
with slot3 absent. Native schema traversal preserves that slot's previous
type80800335 pair(3,3). The server replaced the Entries slice and retained nil.
A continuously connected client still preserved the old slot; a generated
fresh/reset scene snapshot omitted it and thereby used native constructor state.

`applyMissionSensorCommand` now retains omitted active slots and inactive native
capacity separately. Shrink/zero count does not activate that tail; subsequent
growth explicitly projects retained values into active slots. Explicit empty
type38 selections replace entries. Copies use new slice storage so later
updates do not mutate earlier state. The shared path covers Guardian, story
missions and Lair. `Unknown04` in ActorCommandChanges is now `StartingCursor`,
with native+04 provenance; the passenger-generation comment is corrected to+44.

The real scene snapshot before the fix produces an842-bit reset actor with
slot3 absent; after the fix it produces858bits with the pair present. The
independent Python native-layout decoder confirms that this is the only actor
field difference. Tests read emitted snapshot bits as well as retained state,
and cover new revision, explicit empty selection, shrink/clear/regrow, ordinary
refresh, client reset/re-entry and prior-snapshot aliasing. Both new regressions
fail against the previous merger and pass with the fix.

## What this does not establish

The fix occurs at unloading, later than the first-drop missing-troops symptom.
It is not that symptom's demonstrated cause. Equal command revision retains
the runtime cursor; retransmitting a full vector alone does not replay commands.
May sends route308bits then cohort104bits; July combines those fields in398bits.
Both place cohort and squad demand in one S05; generation still sends separate
S05 messages within one transport batch. No captured grouping recipe or delay
was introduced. Initial transform and squad optional-default differences remain
explicit, as do callback timing and earlier admission/global/order differences.

Inactive native memory cannot be fully reproduced by a reset packet without
increasing the active count. The server instead preserves hidden tail values
and publishes them when later growth activates those slots. Never-published
slots still delegate to the native constructor; this stage does not invent an
empty-command meaning for those defaults.

Native branch/default/cursor evidence, independent packet inventories and
before/after reset bytes are in
`captures/rpcs3/analysis/20260927-offline-encounter-audit/`. Existing full drop
neighborhoods and source capture hashes remain in the preceding Guardian audit.
The original July capture was already audited; it is not claimed newly held out.

## Verification and reproduction

Owned a3950x workspace:
`/home/nickgregory/d1-generated-acceptance-20260926/`.
Checked source checkout: `check-encounter-fix/`. Exact Go-checked source archive
and manifest: `source-encounter-validation.tar.gz` and
`source-encounter-validation-manifest.json`,1128 files, manifest SHA256
`1a8524cc071ce5fe7ec1c2c60534bf54403dcfe27553bbf8ebbb0c649225c778`.
Every source file hash was verified before running checks.

- `go test ./...` passed (`encounter-go-test.log`).
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...` passed
  (`encounter-staticcheck.log`).
- Focused BAP race checks for command retention, Lair refresh and story
  projection passed (`encounter-race.log`).
- Actual captured-input dispatch accepted1200 inputs each for May/July,
  taking2.452s/3.719s (`encounter-dispatch-may28.log`,
  `encounter-dispatch-july30.log`). This is counterfactual dispatch coverage,
  not live gameplay or full packet parity.
- Both reset diagnostics passed and independent decoding confirmed the
  before/after slot change. Old-code regression failures are retained in
  `encounter-before-regressions.log`.

Use the commands under tools/README.md's offline audit section. Actual-dispatch
inputs use connection1, limit1200, and absolute capture/output paths. Run
`audit_encounter_publication.py` against each JSONL for strict whole-response and
retained-active-state reports; `--compact` removes unchanged publications only.
Full report/stream hashes are embedded in durable `comparison.json`; bulk
`encounter-before-{may28,july30}.json`, `encounter-after-{may28,july30}.json`,
`encounter-dispatch-{may28,july30}.jsonl`, and reset outputs remain remotely.

The previous production behavior was replayed in `check-encounter-before/`,
from `source-encounter-before*`, plus the final two diagnostic/regression files.
That baseline already contains the wire-neutral StartingCursor rename.
Native analysis used a bounded read-only a7950x Ghidra container; all20 project
files still match their original hashes, and every owned Ghidra container was
removed after its run. No serving binary, startup configuration or DB changed.
No PostgreSQL/UI/image checks were needed for this protocol-only correction.

Final delivery archive/manifest: `source-encounter-delivery*`,1128 files,
manifest SHA256
`6cf35cb1b1023434802d1ef2c9ad82fa3d4f32206b307fd1fec656c7c515f1ed`.
Every final remote source hash was verified. Compared with the checked snapshot,
only `tools/README.md` and the analyzer's compact-report/documentation support
changed; all Go hashes are identical. The final analyzer parses successfully,
all present tracked/untracked Go files are formatted, and `git diff --check`
passes. Baseline plus final diagnostic manifest:
`encounter-before-diagnostic-manifest.json`, SHA256
`5bcf17491c68cf08e4cee0d2362ad72aa3d8718624c8a54f545a13b16d231b3c`.
