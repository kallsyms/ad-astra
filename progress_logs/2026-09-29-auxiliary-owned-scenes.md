# Auxiliary scene ownership correction — 2026-09-29

The preceding native trial and cleanup are recorded in
`2026-09-29-auxiliary-initial-publication.md`. No runtime was started in this
stage. All prior dirty work is preserved; no commit/push.

## Cause and independent evidence

The stopped Ishtar trial's new auxiliary reported foreign Current80 and
Requested224. The old auxiliary remained valid and continued carrying Current80.
The rejection was an incorrect scene selection, not proof that a closed owner
needed replacement. July28 retail Ishtar connection4/frame14209 independently
has the same80→224 references; July30 Patrol connection12/frame14340 has56→48.
Both first report owner-zero Requested, then their own issued token in a second
C15 in the same input frame. That ordering does not establish which input made
scene publication eligible. No guessed token gate or latest-wins takeover added.

`selectedAccountCore.auxiliarySceneReference` retains full Current/Requested peer
ownership across sparse updates. Own Current wins; otherwise eligible Requested
belongs to this stream. Primary behavior remains unchanged. The selector now
feeds public scene claims, initial publication, refresh snapshots, C06 resource
scope, story-world role binding and committed-scene/active/VisitedScenes decisions.
Membership still retains the complete group references. A foreign Current must
not set this target's ClientSceneInitialized or replace its insertion point.
Actual simultaneous claims for the same scene still reject.

The behavioral regression drives real C15 handlers with admitted leases and
normal write receipts for both scene pairs. It checks owner-zero/issued-token
updates, sparse retention, distinct live source/target owners, target refresh
scope, own-Current commit and genuine conflict rejection. It also keeps the
source clock/committed state unchanged. Existing scene-catalog tests now seed
the full owned reference instead of only the narrow bubble cache; the first
full suite exposed that incomplete fixture as a nil-row panic. The existing
Mothyards binding test now carries a foreign Current beside its own Requested,
covering the additional role-selection correction.

## Causal diagnostic and honest remaining differences

`offline_auxiliary_handoff_test.go` restores earlier primary/source/target C03
identities through the real issuer, with per-issuer captured entropy. It restores
earlier membership/global/sensor-header state and pending auxiliary initialization
when no S01 precedes the cutoff. It then dispatches captured target input and an
explicit normal publisher event. The source is independently claimed under its
still-live admitted lease. Target records do not initialize generation.

The fixed clock floor is a declared audit input, not recovered server dispatch
time. Historical player/encounter state is not fully reconstructed. The first
Patrol diagnostic lacked its story owner and pending initial publication; those
harness omissions were corrected, not hidden by bypassing lease checks.

| Independent run | Prior cutoff → target | Strict target | Record comparison |
| --- | --- | --- | --- |
| July28 Ishtar, conn4 |14208→14213 |0/1 |Generated89 vs retail17;0 exact overlapping target records |
| July30 Patrol, conn12 |14339→14355 |0/1 |Generated148 vs retail148;121 exact records |

Whole selected-account target bytes/contexts differ in both cases. Extra rows
and sensor sequences are logged; they are not normalized away. The diagnostic
passing means valid dispatch/reporting, not parity. Ishtar generated sequence13
vs target16; Patrol scene sequence900 vs target903 under the declared frozen
floor/publication event. Credential bytes remain literal.

The surrounding retail window prevents mistaking the first Ishtar packet for
its whole scene initialization:14213 contains16 ambient players and sequence19;
Current224 arrives14269, then14272 has an ownership-only packet and14277 has89
records/11940bytes with stream-start. The generator's early89-record snapshot
therefore needs preload-versus-commit policy/state analysis, not a fitted chunk
size. Patrol14355 contains148 records (16 players,8 family33,5 family32,
119 sequences);14372/14406/14439 are ownership-only updates. Remaining27 record
differences include player authority/sense presence and sequence/state fields.
They are unresolved state/default differences, not established fresh defaults.

Source captures:
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl` and
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`.
Compact window evidence is
`captures/ps3/analysis/peer-parity-20260929/auxiliary-owned-scene-comparison.json`.
No encrypted BAP framing equality or native HUD/movement pass is claimed.

## Checks and next boundary

Remote base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/`;
checkout `check-peer-parity`. Source1204-file manifest
`fa97f7fbb06ee420bfdb459855289e592b54801589eb315fa37dfceee3b057dc`
is `source-auxiliary-owned-scene-check-manifest.json`, archived as
`source-auxiliary-owned-scene-check.tar.gz`. It includes all production changes.

- Full BAP: `go test -timeout120s ./v2/internal/bap`, pass17.291s,
  `auxiliary-owned-scene-full.log`.
- Focused ordinary/offline race: `go test -race -tags offlineaudit -timeout120s
  ./v2/internal/bap -run 'TestOfflineAuxiliaryHandoff|TestPublicWorld|TestPublicTarget|TestAuxiliaryAdmission|TestSelectedAccountPublication'
  -count=1`, pass14.028s, `auxiliary-owned-scene-race.log`.
- Pinned staticcheck0.8.1 for `./v2/internal/bap`, pass,
  `auxiliary-owned-scene-staticcheck.log`.
- Detailed causal output: `auxiliary-owned-scene-check.log`; full compactly
  decoded retail windows remain remote in `auxiliary-handoff-retail-windows.json`.

A final small test-only addition strengthens refresh resource scope and source
clock retention; its final manifest/focused result is appended below. No unchanged
repo-wide/PG/UI suites repeated at this boundary. Next work is the independently
observed preload/committed sensor publication and retained player/default state,
then a targeted native trial when that static boundary justifies it. Socket-only
owner retirement remains a distinct later lifecycle question; it was not the
observed overlap defect.

Local ENOSPC was relieved by preserving the old generated `.d1/bin/d1-v2-server`
remotely as `preserved-local-d1-v2-server-20260929`, SHA256
`7f576ce14d898adc4e9b3d76e713bd001b10160f1f03626d5334a521c7b05d3a`,
before removing only its local copy. Snapshot helper streams archives remotely;
it does not accumulate new local archives. Emulator/Ghidra state untouched.

Final source1204-file manifest
`e8b0c2b898d7a72477fb17353017904610cecea7afc5712e40fcb73e68549c0c`
(`source-auxiliary-owned-scene-final.tar.gz`) differs from the checked production
snapshot only by stronger test assertions and tools documentation. Focused
ownership regression under race passes5.260s in
`auxiliary-owned-scene-final-focused.log`. All679 present Go files are formatted;
`git diff --check` passes. Notes/progress/capture reports are outside this source
manifest. Work continues directly into the complete preload→commit lifecycle;
no claimed parity or new native trial at this checkpoint.
