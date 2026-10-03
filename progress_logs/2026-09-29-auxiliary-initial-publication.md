# Auxiliary initial publication, September29

The preceding no-peer Ishtar trial is recorded in
`2026-09-29-venus-membership-causal.md` and compact evidence
`captures/ps3/analysis/peer-parity-20260929/venus-local-host-trial.json`.
It reached repeated auxiliary attachment, not HUD/movement. All owned runtime
was stopped and baseline files restored before this correction.

Survey:18 auxiliary admissions/four independent retail runs, with no C25 before
initial globals. Most have separate admission triple, membership, and
globals/ownership triple. Venus S05/339 contains30 ownership entries and zero
records; its initial S05/43 contains count29, stream-start, zero owners/records.
The compact survey has per-source hashes, frame numbers and decoded counts.

Changed auxiliary C03 success to arm initialization on the existing
admission-owned publisher. The shared initializer materializes at enqueue,
allocating contexts and sensor sequence once; prepare alone allocates neither.
Initial bodies survive failed writes, retries get new contexts, and successful
receipts remain core/generation-specific. Initial semantic observation occurs
under the same core lock. Duplicate C03 cannot restart completed publication;
retirement cancels pending initialization. Primary heartbeat and shared-room
special admissions keep their existing entry points. Lease entropy is owned
by the issuing main session; default is crypto/rand, not global test mutation.

The permanent regression drives actual C03 with a real issued auxiliary lease
and actual writeMessages acknowledgements, advances virtual publication time
without C25, and checks ownership/globals, duplicate join and live-pending
retirement. The opt-in oracle is
`TestOfflineAuxiliaryInitialPublication` in the offlineaudit build.

Oracle boundaries:

- June16 Restoration connection3 cutoff2050→target2061:3/3 literal rows.
- July28 Ishtar connection3 cutoff13943→target13955:3/3.
- July28 Ishtar connection4 cutoff14195→target14208:3/3 (same independent run).
- July30 Patrol connection11 cutoff13640→target13651:2/3. S01 differs only
  WorldServerTime:declared earlier handshake second1785478423 versus retail
  1785478424, within independently observed handshake→C03 interval
  [1785478423,1785478425]. No target-derived substitution or production clock
  policy change. The typed comparison classifies this difference but the log
  explicitly records STRICT MISMATCH and literal_rows=2/3.

Earlier C03 identity/credentials and auxiliary S04/S05/grant/membership are
the declared cutoff. Real lease issuance uses the earlier captured token as
entropy. Context and sensor state are restored from those earlier responses;
target triple is used only for comparison. Publisher time is an explicit
event, not recovered retail dispatch time. Initial admission differences are
logged separately. These are complete selected-account payload/context
comparisons, not complete encrypted BAP frame equality.

Remote owned checkout:
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.
Production checked manifest1203files
`7e5a8ca6788d95906a44dcd15e6f83463b7d98dcaf6696a155f9911dc605bd79`:
full BAP17.289s (`auxiliary-publication-bap.log`), pinnedstaticcheck0.8.1
(`auxiliary-publication-staticcheck.log`). First race check found only an audit
output-slice synchronization gap; mutex snapshots replaced direct reads.
Final source manifest1203files
`f1fc87d3613dafdc79fa5d8d1bde1ae83e76b420e025ba6d362aa6e0df0cc3ca`,
archive `source-auxiliary-publication-final.tar.gz`, differs only in those test
snapshots. Final affected race/oracle log is
`auxiliary-publication-race-final.log` in the remote base.
The final race/oracle check passed9.254s; formatting and `git diff --check`
passed. Candidate server binary SHA256
`52e68fa569365fb240f508a3606b358262f8ef5451d79b029aa7536acf398b12`.

Commands: `go test -timeout 120s ./v2/internal/bap -count=1`;
`go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/bap`;
`go test -race -tags offlineaudit -timeout 120s ./v2/internal/bap -run
'Test(AuxiliaryAdmission|OfflineAuxiliaryInitialPublication|SelectedAccountPublication)'
-count=1 -v`. No full repository/PG/UI repeats were needed for this boundary.
Docs/capture evidence are outside the source snapshot manifest.

Local ENOSPC temporarily prevented creating the test file. Two old owned source
archives were transferred to the remote base as
`local-preserved-source-encounter-check.tar.gz` and
`local-preserved-source-story-causal-before.tar.gz`, verified SHA256 respectively
`4bff57baa58b6808917a54288b03fcde4fb718e95e166216e083d344fbfd99d9`
and `455584d77b3b097ab73284c2d58e1b9530703346fe1d91e26233f2d4185250ec`,
then only their local copies were removed. Trial evidence and runtime baseline
were preserved.

## Targeted native trial

One default no-peer Ishtar trial used the checked candidate above and a fresh
SQLite backup of the unchanged provisioned destination fixture. Starting DB
SHA256 `3b36b5dd008736b065584aa53c7b00def2f2d3f4633c0f6818c64920b53faa86`
matches the first trial. Titan2000000011f35ec8/level40/light8 uses imported
fixture progression, not naturally earned progress. No player/peer fabrication,
debug launch, memory changes, assists or force patches were used.

Custom emulator SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`,
PPU and SPU LLVM. ELF SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
provenance `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
An owned-container stale X99 lock prevented the first emulator process from
starting before login. After verifying no X server, only that container's stale
lock/socket were removed; normal Xvfb and custom RPCS3 then started. No gameplay
retry occurred. Title/character/orbit helper completed, then the previously
measured controller route selected the visible Ishtar Collective card. Launch
sent activity3399843403/type1686739444 at frame143.

The intended correction was crossed: auxiliary connection2 C03frame248 emitted
S01/195, S02/5 and ownership S05/339 at255–257, then scene S05/5035 at258.
Primary and auxiliary reported Current80 at276/277. Before failure the primary
sent2 C06 records and auxiliary30. HUD and controller movement were not verified;
the captured end screen is black loading.

First next divergence is a legitimate overlapping destination handoff, not an
old socket that simply forgot to close. Primary/old auxiliary requested scene224
at428/431 while retaining Current80. New auxiliary C03frame443 names the primary
and previous auxiliary services in its profile. Its first C15frame449 contains
foreign Current80 (old auxiliary's owner token) plus Requested224 (unassigned
owner), Flags2/State3. The generator claims Current80 unconditionally and rejects
it as already owned. Later224 owner publication at450/451 fails because the new
auxiliary has just closed. No C0e precedes the rejection. The correct next audit
is auxiliary owned-reference selection across claim, publication and sensing;
unconditional takeover or relaxing real conflicts is not justified.

Compact tracked evidence:
`captures/ps3/analysis/peer-parity-20260929/venus-auxiliary-trial.json`.
Full ignored evidence in remote `venus-auxiliary-20260929/`: baseline/cleanup
receipts, server/native logs, typed first-attempt report, post-trial DB. Trace
`server/venus-auxiliary-traces/decrypted_bap.jsonl` SHA256
`a95b3fe21d4bd65f54b1a53eb4c1c6d119374770d143a1b4ff609d98f66e5499`.
Local screenshots/menu evidence are under `.d1/runlogs/venus-auxiliary-20260929/`.
The temporary observation-only Go reader was removed after execution; an initial
relative-path invocation failed harmlessly and its corrected absolute-path run
passed0.170s. No source changes came from that diagnostic.

RPCS3 stopped through rpcs3ctl; owned server/client1 containers stopped. Original
server binary/start script and client config/launch restored with exact prior
hashes in cleanup-receipt.json. Other containers were untouched. No relaunch.
