# Shared sparse command publication — September 27, 2026

Completed the bounded shared apply/publication correction. No gameplay, FTP,
native RE, commit or push. Root's orchestration log and prior dirty work were
preserved. Detailed field evidence and limits are in
`captures/rpcs3/analysis/20260927-offline-command-deltas/README.md` and its four
JSON reports. Previous capture sources were reused honestly; neither Guardian
run is a new holdout.

## Change and causal evidence

`missionSensorApplication` distinguishes retained authority from resolved sparse
publication. `applyMissionSensorCommand` resolves generated values before making
that distinction. Guardian, story and Lair serialize `Publication` for ordinary
commands; fresh/reset/refresh state remains in `MissionAuthority`. Wire-required
scalars and vectors remain present. First-use authority publishes known resolved
initial state, while an omitted initial objective phase no longer invents zero.

The shared `missionCommandPreparation` validates whole effects against private
authority and sensed-map copies. Only touched keys commit, including shared
world mirrors, after validation. Guardian also stages response contexts in a
private wire state. This corrects a proven world-cache leak from an earlier
command when a later command fails. A root review caught that the initial
preparation refactor had dropped the old Senses-map clone; it was restored before
final validation and covered by focused player-token race checks.

NUX vectors previously filled caller slices in place and discarded inactive
slots when count shrank. They now share actor optional-slot retention. Newly
active retained slots are explicitly published on regrowth because a client
reset during the smaller count cannot retain hidden native capacity. Old active
omissions remain sparse; explicit empty command selections and empty vectors
still replace/clear state. No large golden tests were added.

Actual-handler May 28 / July 30 audits each accept 1,200 captured inputs.
Independent decoding proves identical before/after retained actor/squad state
at 189 / 210 publication checkpoints, and objective/performance state across
19,130 / 18,803 records (including repeated snapshots). First-drop route changes
910 → 308 bits, cohort 1,000 → 104, demand 157 → 71. All three new May records
match corresponding retail bytes. July combines route/cohort; its demand matches
exactly. Nineteen performance records in each independent run now match retail
exactly, as does the changed Guardian objective record. Unload becomes 517 bits
while fresh reset snapshots still publish retained command slot 3.

The 18-effect Lair projector sequence has 39 touched-controller observations per
snapshot mode. Independently accumulated sparse deltas equal generated refresh
and re-entry authority; those snapshots are unchanged from baseline. Wave
progress changes 3,160 → 50 bits and Walker routes 603 → 148, matching selected
July 27 records. This is one independent effect sequence, not the two-run scene
coverage claimed by an earlier stage. Dark Within's ten-milestone retained
control comparison is unchanged through durable completion, timer, reopen and
retry. Reward checks are current-policy idempotency, not retail reward parity.

Permanent regressions cover emitted delta presence, generated task generations,
explicit argument clear, phase omission, emitted reset progress, retained actor
slots, duplicate effects and failure atomicity. The strengthened story late-
invalid-effect test fails baseline because shared world state changes. Separate
bounded baseline probes fail for NUX input alias mutation and lost inactive
tail; the same probes pass after the correction. The temporary probe was removed
from the final checkout. Native slot semantics reuse previously established
00e30738 traversal; no new Ghidra process was needed.

## Explicit limits

Grouping remains different: generated route/cohort are separate S05 updates,
and retail groups multiple controllers differently. May loaded/unloaded state
still has 12 explicit differences and July three, including initial transform
and optional-default presence. No unknown field, reset or presence was masked.
The source and per-record hashes are retained in the reports. Equal accumulated
state does not prove equal callback timing or resolve the initial missing troops.

Dark Within phase 2 → 3, lifetime `Unknown4C4`, objective constructor omissions,
Lair passenger scalar semantics and transition dependency gaps remain open.
No encounter policy, timer recipe or new scene coverage was introduced.

## Source and check provenance

Owned a3950x base: `/home/nickgregory/d1-generated-acceptance-20260926`.
Baseline checkout `check-story-causal`, 1,137-file manifest SHA256
`aebd4ae2ea6546eeb78909b4cd6716fbbbde34485fa12015f10281cb1e8cfbb4`.
Before-regression checkout `check-command-delta-before-regression` is a separate
extraction plus the strengthened preflight test and temporary native-slot probe;
its failures are in `delta-before-regressions.log`.

Final checked/delivered checkout: `check-command-delta`.
Archive `source-command-delta-final.tar.gz`; 1,140-file manifest
`source-command-delta-final-manifest.json`, SHA256
`b247c995febd6d6c6e21152e36537937ff2bc95a1199e9c13dc44b3ea4e474b2`.
All file hashes were verified remotely, zero mismatches. Snapshot includes actual
dirty/untracked source and surviving paths, not HEAD alone. Notes/progress and
compact evidence are outside this source-only manifest.

The first full Go run passed. Staticcheck then rejected repeated side-effecting
bit reads in two test conditions; those were rewritten as named-field loops.
Final source passed:

```sh
go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./v2/internal/bap -run 'Test(GuardianEffectPublishes|StoryObjectiveDelta|MissionCommandPreparation|StoryProjection|ActorCommands|GuardianCommandRefresh|InitialObjectiveProgress|PerformanceArgumentClear|StoryPlayerToken|LairRefresh)' -count=1
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 -tags offlineaudit ./v2/internal/bap
python3 -m py_compile tools/audit_command_publication.py
```

All source Go files pass `gofmt -l`; `git diff --check` passes. No unrelated
PostgreSQL/UI/image checks were run for this protocol-only change. Final logs:

| Remote log | SHA256 |
| --- | --- |
| `delta-go-test-final.log` | `23ed7276b6393bf8a0cdc3095d98e32804e80062cc5653da4001a18bd8a7d206` |
| `delta-staticcheck-final.log` | `c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5` |
| `delta-race-final.log` | `b0c77b89c1572e8a895d7eb6ee38e30adc32bf6b038d5267122b5360fcfc5ae1` |
| `delta-offline-staticcheck-final.log` | `c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5` |

Final exact-source opt-in runs: Guardian May 2.410 s, July 2.658 s, Lair effects
0.475 s, Dark Within lifecycle 0.454 s. Reproduction commands are documented in
`tools/README.md`; Guardian uses connection 1, limit 1,200, and absolute capture/
output paths. Full generated streams stay remote:

| Output | SHA256 |
| --- | --- |
| `delta-after-may28.jsonl` | `de8cd37c6bc754b4dd4ad14bb19592dac8446d1b11df6d593ca22b201415923c` |
| `delta-after-july30.jsonl` | `bd30ac0ce21eb7afede786662ef5ac9cbf9e40e08d9bf1e00d7d38952c11568a` |
| `delta-after-lair.jsonl` | `10ba6259ab41e85a29940c37f9dff06f5ca53c069e3c5291f4b2f94a6d654829` |
| `delta-after-dark.jsonl` | `66681cd49e2dd18f1a89c74d9b065e828801d4964405eadc887be55e1aa02f69` |

Full report SHA256 values:
May `59f46304e456c8858640360d40a41166470027a2636c23f32855f7e6e3c867b0`;
July `194bbc385d20f375ec8a336a2d68e4c8af4ba7f4f538ffe0a7120239f1e60fa4`;
Lair `b74e8da08cd79d073dba1e55e03a8115d2be8e3e0076ec5b8d0297de86a4732b`;
Dark `4dfd31c89de37091b4333a837b12c7c89399b9709a7cb877a6447c85e3bd3af9`.
The two compact Guardian reports are complete; Lair/Dark summaries identify the
full reports by hash. Nothing was injected into production state from captures.

Local disk briefly filled while creating the evidence directory. Only three
owned redundant archives were deleted after comparing their complete SHA256
with remote copies: `source-story-causal-checked.tar.gz`,
`source-command-delta-work.tar.gz`, `source-command-delta-checked.tar.gz`.
This reclaimed about 14.4 MiB directly; subsequent disk observation showed
131 MiB free. All manifests, final local archive and remote baseline archives
remain. No unrelated files, containers, serving binary or DB were changed.
