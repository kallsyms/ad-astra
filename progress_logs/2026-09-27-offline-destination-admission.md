# Offline cross-destination admission and shared Tower ownership

September 27, 2026. Bounded R1/R8 follow-up to the admission, encounter
publication and bootstrap-resource audits. No emulator, game server, controller,
assist, Ghidra, container, commit or push was started in this stage.

## Evidence and scope

The durable [corpus/report](../captures/rpcs3/analysis/20260927-offline-destination-admission/README.md)
contains 61 admissions from eight independent retail runs. Multiple connections
or extracts from a run are not independent runs. Coverage includes two City,
five solo Tower, two occupied Tower and two Moon runs; other supported
story/public/strike destinations have one independent run each in this corpus.
The report preserves raw initial scoreboard bytes, decoded presence/fields,
current membership slot sets, initial ownership, response order, later raw
scoreboard records and full remote audit hashes. Full later scene inventories
remain remote; this is not a giant golden test.

September11 occupied Tower provenance was verified beyond its directory:
`captures/ps3/traffic/20260911-214510/capture_metadata.json` names physical en7
capture and local HTTPS proxy192.168.1.196; LOG records another player and
Tower/Reef visits. Read-only pcap inspection:

```sh
tshark -r captures/ps3/traffic/20260911-214510/traffic.pcap \
  -Y 'tcp.flags.syn == 1 && tcp.flags.ack == 0 && ip.src == 192.168.1.195' \
  -T fields -e ip.dst -e tcp.dstport
```

The PS3 connected to retail activity172.97.56.156:30001 and
main172.97.56.77:7501. Local.196 was HTTPS only. This is not the later
September13 generated-server multiplayer run. June16 and September11 supply
independent occupied Tower evidence, nine admissions with 3–9 characters.

## Proven changes

City's board has explicit empty statistic vectors, rather than omitted fields:
one current player, empty player statistics/totals/team statistics, cleared
rewards, empty Unknown4438 and EmptyDefinitionHash. Both independent City runs
agree; unsupported cinematic-only indices164/192 independently corroborate the
layout. Guardian/Moon/Mars initially load cinematics but retain the standard
23-player-statistic/20-total layout. `ActivityGlobalDefinition` now derives this
policy from the authored cinematic-only Director category. The early admission,
destination initialization and existing City scene constructor share it.

City changes 1565→146 bits versus retail 243: only the previously unresolved
97-bit Unknown4460 block is absent. Both direct comparisons otherwise differ
only in sequence and raw extent/data caused by that block. All supported solo
primary initial boards have that same narrow mismatch set. No token/scalar
policy was guessed.

Shared Tower guests bypass the solo admission core. They previously got neither
initial stream start nor scoreboard, and later scene projection could recreate
fresh counters. The room now acquires the host's typed admission scoreboard
through the same helper used by solo initialization, outside the room lock;
it does not decode its serialized output or inspect another session under that
lock. Guest initialization requires that room ownership and projects connected
characters through existing slot-order logic. It starts the guest stream and
publishes a reset board with room totals/reference. The retained source remains
on the room across departure/promotion; projection does not erase departed
character state. There is no new global scoring or aggregation policy.

Duplicate C03 for the same stream/identity/token returns current join/membership
without another entity grant, membership revision or stream initialization.
Changed identity/token is rejected. New client/scene lifetime remains separate
from the room's retained state. Tests inspect emitted initial and committed
scene boards with nonzero player statistics/totals and a non-guest reference;
repeat join, replacement stream, refresh, typed ownership and host replacement
are covered. Existing player-sense and per-scene reset tests continue to pass.

Tower currently has no supported scoring producer beyond initialization. The
nonzero state used by retention tests is an ownership invariant, not a claim
that historical retail scoring was reconstructed. Captured board character sets
equal connected membership masks, but their order differs from slot order; no
historical insertion-order policy was invented. Missing typed room ownership
rejects guest admission instead of fabricating a fallback board.

## Actual handler validation and remaining boundaries

The generic `TestOfflineSelectedAccountDispatchAudit` extends the existing
Guardian harness with `D1_AUDIT_ACTIVITY_INDEX`. It executes captured selection,
Director, an issued owned service lease, C03 and real subsequent handlers;
successful discard-transport writes invoke normal observers. It initializes a
fresh Titan starter profile and imports only client identity/selection, not
captured authority, expected server data, roster, clocks or counters.

Seven prefixes accept all 30 attempted inputs: City May/July, Tower June8/July28,
Moon June16's two independent runs, and Mars July30. Patrol accepts26 of 27
attempted inputs, Venus 25 of 26, Lair 26 of 27. Rejected input 26/25/26 respectively
requires the companion live auxiliary lease, which this single-stream harness
has not reconstructed. Admission and first scene publication precede that
boundary. Authorization was not bypassed and no expected state was seeded.
The initial failures also exposed a harness cleanup bug: world publication
cancellation belonged to the virtual-time bubble but outer cleanup ran outside
it. Explicit retirement inside that bubble fixes cleanup and reveals the
legitimate missing-input error. Failed prefix status remains in the report.

All ten actual prefixes first differ in response kind at ordinal 8: retail S01,
generated membership S0b. No captured delay/order recipe was added. Shared guest
captures are structurally audited and the current-state join path has emitted
behavior regressions; complete historical host/guest dispatch is not claimed.

Unreconstructed inputs: fresh profile/history/appearance, existing room roster,
per-character counters, original bootstrap epoch and companion main/world
streams. Unexplained protocol/default differences: Unknown4460 scalar lifecycle,
host metadata, global predicates and response ordering. Existing-world token
correlation is not permission to use the guest service token. Next native RE:
808008d0/root011fe8b8+4460 embeds8080055b/root011f021c, required biased signed32+00
and optional u64+08. Constructor/default and application consumer remain the
next bounded target. Descriptor ELF/patch-manifest provenance is retained in
`captures/rpcs3/analysis/20260927-offline-admission-audit/scoreboard-descriptors.json`.
No new native binary or patch was used. Encounter behavior, departure, Docker
cleanup and live acceptance remain later work.

## Exact source and checks

All builds/checks ran on a3950x in the owned workspace
`/home/nickgregory/d1-generated-acceptance-20260926/check-multidestination-audit`.
Its captures came from the existing read-only corpus. No runtime mount or DB was
changed. The production before-state was the previous bootstrap delivery
(manifest d146ac84874b5243f05729c1a469da5e850dbd7ad807e61a7f10b855f036ebb9),
with the new diagnostic layered on it; the report hashes the exact before and
after output files rather than treating HEAD as the dirty source tree.

The exact Go validation snapshot is `source-multidestination-final.tar.gz`,
1131 files; source manifest SHA256:
`12701378c4578789d2a2c23908812dd3790a1740100fb676beea1dc1d0db477a`.
The final delivery adds only the report helper and tools documentation:
`source-multidestination-delivery.tar.gz`,1132 files; manifest SHA256:
`954fc9fd0c0b10dc351b6c7ae30945bf6fc53158d8576c6446fab15722a39bf2`.
Manifest comparison confirms all Go files unchanged between check and delivery.
Every delivered file hash was verified in the remote checkout. Archives and
manifests exist in that owned base and local ignored runlogs of the same name.

Passed against the exact Go snapshot:

```sh
go test ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...
go test -race ./v2/internal/bap \
  -run 'Test(SharedTower|SelectedAccountAdmission|SelectedAccountSensorAdmission|InitialSceneCommit|Scoreboard)' -count=1
```

Logs: `multidestination-go-test.log`, `multidestination-staticcheck.log`,
`multidestination-race.log`. All Go formatting passes and local `git diff --check`
passes. Remote `rg` is unavailable; formatting enumeration used Python pathlib.
Report regeneration and attempted/accepted count invariants pass on final
delivery. No PostgreSQL/UI/image code was affected; broader deployment checks
remain the parent's later stage.

Reproduction from the owned checkout (environment paths must be absolute because
Go tests run in their package directory):

```sh
D1_ADMISSION_CORPUS="$PWD/../multidestination-corpus.txt" \
D1_ADMISSION_CORPUS_OUTPUT="$PWD/../multidestination-after.jsonl" \
go test -tags offlineaudit ./v2/internal/bap \
  -run TestOfflineDestinationAdmissionCorpus -count=1

D1_AUDIT_ACTIVITY_INDEX=162 D1_AUDIT_CONNECTION=2 D1_AUDIT_LIMIT=30 \
D1_AUDIT_CAPTURE="$PWD/captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl" \
D1_AUDIT_OUTPUT="$PWD/../multidestination-dispatch-city-may.jsonl" \
go test -tags offlineaudit ./v2/internal/bap \
  -run '^TestOfflineSelectedAccountDispatchAudit$' -count=1

python3 tools/audit_destination_admission.py \
  ../multidestination-before.jsonl ../multidestination-after.jsonl \
  --dispatch ../multidestination-dispatch-city-may.jsonl \
  --dispatch ../multidestination-dispatch-city-july.jsonl \
  --output ../multidestination-comparison.json
```

The final report includes all ten `--dispatch` paths (city-may, city-july,
tower-june, tower-july, moon-a, moon-b, patrol, mars, venus, lair). Their exact
source/connection/setup and audit hashes are embedded. Remote
`multidestination-dispatch-results-final.json` records individual command
statuses. It intentionally includes three failed historical prefixes described
above; dispatch success is not parity.
