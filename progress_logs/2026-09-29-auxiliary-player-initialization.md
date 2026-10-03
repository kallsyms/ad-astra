# Auxiliary player initialization and admitted group ownership

This bounded continuation follows `2026-09-29-auxiliary-owned-scenes.md`.
Gameplay stayed stopped. No commit/push or gameplay ELF changes.

The full initial ambient player records in independent July28 Ishtar and
July30 Patrol runs include a separately reset sensed buffer. Ishtar source13966,
preload14213 and committed14277, plus Patrol source13663, use 520-bit records:
Unknown70=-1 for occupied and empty authority, empty sensed state, sequence0.
Later authority-only updates are244 bits. The generic native initialization
path002785e4→0010ed4c and descriptor0117d770 (808022a5+70, required signed32)
were inspected; a semantic name/default constructor for +70 was not recovered.
The new -1 policy is explicitly ambient and capture-grounded, not a rename or
change to primary/Tower defaults. Original ELF and analysis-only mutation
provenance remain in the existing peer native-role artifacts.

`initialPlayerSensorRecord` now shares the existing primary sensed initializer.
Ambient full initialization includes it; refresh omits it. Retained authority
and feedback must match the assigned character, so an old empty slot cannot
overwrite a joining character and stale senses cannot transfer ownership.
C06 does not establish S05 UnknownFlag: no unconditional true bit is synthesized.
An existing live buffer is left intact, but initializing a new manager with
that live state remains a gap requiring retained typed S05 metadata/consumer RE.

Earlier Patrol membership14308 places the joining identity in group1, with an
independent foreign group0. C15, C14, public peer projection, owned-reference
selection and the core-bound observer now locate the unique active admitted
identity. Missing/ambiguous matches fail closed. ConnectionIdentity may update;
the remaining admitted identity is immutable. Group reconciliation preserves
foreign participation and foreign-owner Ready as minimal isolation, without
claiming a global all-groups readiness rule. Original five solo membership
bodies remain exact. No-core shared Tower observers retain their previous
room-specific guard; strike guests use their actual core/room membership.

Player sensor allocation is separate: retained player authority establishes
existing placement. The bounded initial roster convention cannot alias20 groups
into16 sensors; unsupported placement fails instead. Actual-handler Patrol
handoff regression now uses local group1 and checks foreign group preservation.
The fresh/live/reassigned player regression checks independent reset lifetime.

The causal harness now applies each stream's earlier inputs/observations in
order and restores earlier typed player authority/observations. Shared resource
history across streams remains incomplete. The older five-window harness had
admitted synthetic hardware identity before restoring retail membership; the
new ownership check caught that setup error. It now admits the actual earlier
C03 identity with a real issued lease (the preexisting explicit token mapping
remains). All five exact membership bodies and five declared-event target-row
checks pass again. Expected targets still never initialize generator state.

`captures/ps3/analysis/peer-parity-20260929/auxiliary-player-comparison.json`
records the new strict results: Ishtar16/17 target records exact (all16 players),
Patrol136/148 exact, but complete target equality remains0/2. Ishtar generates89
records versus17 in one target; Patrol now exposes341 versus148 in one S05,
including193 extra authored actor/squad/object/other records. The prior148
count came from incomplete observation/group restoration. No size/family filter
was added. Resource registration/preload lifecycle is the next discriminator;
Requested/Current alone cannot choose small/full output. Header/context/clock
and foreign live player state remain explicit mismatches.

Remote workspace: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.
Logs are in its parent directory. Source archives contain exact dirty/untracked
source, not HEAD; local streaming helper created no local archive.

- Full BAP `go test -timeout120s ./v2/internal/bap`:16.999s, pass,
  `auxiliary-player-group-full.log`, manifest1207 files
  `fa91b8a1d53869643133e4e4e66b7165879816148211567ee5ec6a98466a4ff1`.
- Focused causal/group checks pass, `auxiliary-player-group-history.log`.
- Race: `go test -race -tags offlineaudit -timeout120s ./v2/internal/bap
  -run 'TestAdmittedGroup|TestAmbientPlayer|TestPublicWorld|TestSharedTower|TestGeneratedStrike|TestOfflineMembership|TestOfflineAuxiliaryHandoff' -count=1`:
  37.515s, pass, `auxiliary-player-group-race.log`.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/bap`: pass,
  `auxiliary-player-group-staticcheck.log` (tool selects Go1.26.8).
- Race/static/extra-family diagnostic manifest:
  `2c5fab427e72e2c8df54bb5a8dcfbb224fc310c2aa03d652548563293a90796b`.
  Only extra-family diagnostic logging changed after the full BAP run.
- Delivery archive `source-auxiliary-player-group-delivery.tar.gz`,1207 files,
  manifest `c5989315ed60a875ccc12af3a5d29d63b2900513e03d642f4dd737bc318bd0e1`.
  Only tools/README changed after race/static. Notes, progress logs and durable
  comparison/provenance JSON are outside this source manifest.
- All680 present Go files formatted; `git diff --check` passes. No full
  repository/Postgres/UI repetition was needed for this BAP-only tranche.

Next: complete resource-scope/registration history for preload versus committed
publication, and retain/derive S05 sensed metadata for occupied/new managers.
The two earlier independent full windows and literal credentials remain the
oracle; no new native trial until their concrete initialization gaps are resolved.
