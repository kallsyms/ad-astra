# Sleeper shared build and integration validation — 2026-10-15

This records the coordinating checks for the Sleeper implementation. Lane
details, source qualifications, prepared fixtures and native evidence are in
`progress_logs/2026-10-15-sleeper-quest.md` and
`progress_logs/2026-10-15-sleeper-warsats.md`.

## Shared build

The immutable 20:04:29 UTC Linux build has SHA256
`f6e10c80d9f45d4b897cc6385da79ccb5b52966683c326e675553e4818bbca55`.
It includes the checkpoint fix that coalesces an encounter timeout and the
owned death caused by its wipe into one active reset. Its source manifest digest
is `e48bc2cba83b9df415db4a861fae646f0304eeeffd764c5f59bb600e3ec2c9e1`.
The remote trial artifact and full logs are working evidence, not durable
repository dependencies.

Two subsequent changes only lowercase error-message beginnings in
`first_firewall_population.go` and `relic_warsats.go` for staticcheck ST1005.
No gameplay restart was needed for those text changes. A two-way hash comparison
confirmed all 1,914 implementation files under `internal/`, `v2/internal/` and
`v2/cmd/d1-v2-server/` matched the remotely validated source. Remote AppleDouble
metadata and Python bytecode were excluded and removed from the staging copy.

## Automated validation

- Go 1.26.3: full `go test ./...` passed with SQLite.
- Full `go test ./...` passed with `D1_TEST_POSTGRES` pointed at an isolated
  PostgreSQL 17 Alpine instance. The disposable instance was removed afterward.
- CI-pinned `staticcheck@v0.8.1 ./...` passed after the two message corrections.
- Python discovery with the pinned NumPy 2.5.3 and Pillow 12.3.0 dependencies:
  555 tests, 14 skips, no failures.
- Inventory model: 11 tests passed.
- All tracked Go files passed gofmt; `git diff --check` passed. New implementation
  Go files were also checked. An unrelated, untracked historical capture source
  fragment was not reformatted.

This is not a push receipt: no commit or push was requested, and the browser UI
and container-image jobs were not rerun for this handoff.

## Native milestones

The inventory lane verified the transceiver codes, native weapon dismantling,
component repair/reactivation, Banshee hand-ins, reset eligibility, final Sleeper
grant and reconnect persistence. Prepared prerequisite/reset fixtures are
explicitly distinguished from native earnings in its lane log. A fresh
Fallen S.A.B.E.R. playthrough was not repeated; prior gameplay evidence and the
new static reward-path checks cover that branch.

First Firewall completed with 37 real kills, no deaths, the transceiver reward,
results and ordinary return to orbit. Shadow Call deliberately expired once;
the same instance automatically recovered into epoch 2 with a fresh 240-second
deadline. The saved climb then reached the chest, three actual Wizard kills
completed the encounter, and the sole reward transaction consumed Broadcasting
and granted the IKELOS Fusion Core. Completion preceded the renewed deadline by
86.378 seconds. Results recorded three kills and the deliberate wipe death;
ordinary input returned the client to connected orbit.

Moon, Earth and Mars Warsats each completed with 180,000 milliseconds of real
occupied defense time and their corresponding component receipt. Moon additionally
proved that leaving the ring pauses progress. Mars succeeded after replacing
blind fire and slow model-driven combat steps with bounded, guarded aiming and
real heavy-weapon attacks. It required no defense relocation after the initial
qualified floor. The original core's Earth, Moon and Mars nodes subsequently
showed enabled Select tooltips in the native UI; merely hovering did not consume
the components.

## Qualifications

These are assisted, segmented native checks, not one uninterrupted fresh-account
quest run. Travel, health/ammo and bounded inactivity assistance are disclosed
per lane. No fabricated kills, occupied time, completion or reward state supplies
the native success claims.

Shadow's authoritative deadline, wipe and retry are proven. A numeric race
countdown was not observed on the normal HUD; the published source F32 clock is
decoded, but its player-facing presentation semantics remain unconfirmed.
Other explicit reconstruction policies, including event scheduling and minimum
weapon salvage, retain their source/uncertainty documentation rather than being
claimed as recovered retail values.

## Handoff

Both native trial owners stopped their clients, servers and helpers. They
verified remote evidence archives and final database integrity before removing
only matching local bulk duplicates. Compact evidence, routes and current notes
remain in the repository. This reclaimed approximately 237 MB locally without
discarding the trial history. No large captures were staged or committed.

## HUD follow-up and interruption recovery — 22:34 UTC

The user requested further generic countdown research after the initial handoff.
The earlier Shadow presentation limitation is now resolved: native evidence
traces F32's separate `ShowTimer` request through the objective HUD widget, and
the corrected build displayed 3:46 then 3:28 against one unchanged deadline.
See `progress_logs/2026-10-15-hud-countdown-implementation.md` and the companion
research log. This follow-up did not repeat accepted mission combat.

Build `20261015-215758`, SHA256
`9ea7f3f1163a4566c2e2bc9907ae12311acc3186d3c55d41cbf93fe93c03e5b2`,
passed focused tests, full SQLite Go tests and pinned staticcheck. The tagged
`offlineaudit` package also compiles after correcting two stale test references
to the already recovered `SampleTick` name. The tagged command selected no
tests; it is a compilation check, not a new capture-oracle run.

The remaining investigation concerns the extra per-player gate on category 1/5
objectives, including Moon Warsats. Native research identified a mask at F32
authority +0x2c0 feeding runtime +0x404. Its player-index mapping must be recovered
before a production mask is generated. Membership group masks and F12 sensor
slots are not assumed interchangeable. No arbitrary all-player mask is approved.

Following the harness interruption, the old workers were absent and three fresh
Sol workers resumed explicit ownership: `hud_timer_native_re` for the Ghidra
lease/evidence, `hud_timer_implementation` for shared code/tests, and
`hud_timer_warsat` for recovery of the existing epyc2 trial and targeted HUD check.
The coordinator retains shared build staging and validation. All workers were
instructed to leave Codex session/rollout files untouched. The native worker
must recover surviving controller/process state before sending new input.

## Shared countdown acceptance — 22:56 UTC

The category-specific gate is now recovered. F32's signed `PlayerMask` selects
reserved membership GROUPs by hardware identity, independently of F12 sensor
placement. The native lookup scans GROUP indices 0 through 18. The shared helper
requires the current admitted, connected, uniquely matched owner; it does not
invent a universal mask. Public-event publication also refreshes changed
recipients while preserving the existing frozen-write retry contract. Its clock,
cadence, cohort and reward policies are unchanged.

The final sealed build is `20261015-224308`, SHA256
`c0a965ecff5d50b351b32a01d12a58df49c5bb031621f1a661166cea90f677f0`.
Focused mask/objective/Shadow/Warsat tests passed in 1.702 seconds, followed by
full SQLite `go test ./...`, CI-pinned staticcheck and the tagged offline-audit
compilation check. Current notes distinguish objective clock advancement,
`ShowTimer`, per-player eligibility and the separate object/lifecycle timer paths.

One qualified Moon negative on the previous build had a running clock and true
`ShowTimer`, but zero player mask and no digits. With the derived mask, native
deployment displayed 0:31 then 0:21. A real Ghost interaction began defense,
which displayed 3:58 then 3:47. The native worker paired these frames with the
original deadlines and published authority and returned to orbit through ordinary
input. Full defense/reward checks from the original quest validation were not
repeated. Optional objective-memory sampling failed its resource/schema guard
and is excluded; the accepted result uses visible HUD, original wire and native
interaction evidence, not a claimed live observation of the internal gate.

The general mechanism and its exact native provenance are documented in
`notes/mission-objective-markers.md`, with chronological research and implementation
in the HUD countdown logs. Exact numeral formatting at every rounding boundary
remains unqualified; the observed values agree with the authoritative deadlines.

Final Warsat evidence is in
`captures/rpcs3/analysis/20261015-hud-countdown-warsats/positive-observations.json`
and its negative companion. The worker stopped its emulator, server, controller,
assists and trace follower, then verified the database backup and all twelve raw
trace archives. The visible `Guardians Linked: 0` value during defense is a
separate unqualified counter-presentation gap; countdown acceptance does not
claim that this counter or the entire public-event HUD matches retail.
