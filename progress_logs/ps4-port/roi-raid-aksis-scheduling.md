# 2026-12-02 — Aksis target selection and scheduling

The shared offline candidate now selects containment targets and schedules Aksis teleports, damage windows and SIVA-density recovery. This is reconstructed server policy with installed source bindings. No native Aksis gameplay pass, physical vent opening, cannon ownership, charge impact or pillar survival is claimed by this work.

The implementation is in `v2/internal/bap/roi_raid_aksis_{targets,schedule}.go`, `v2/internal/game/roi_raid_aksis_schedule.go` and `v2/internal/game/scripts/roi_raid_aksis_schedule.js`. Narrow hooks are installed in the raid definition, reducer, projector, population and shared deadline list. The earlier `roi-raid-aksis-schedule-integration.patch` records the initial hook handoff; canonical source includes the subsequent missed-permission recovery fix described below.

## Installed source bindings

The existing `roi-raid-aksis-source.json.gz` supplies all seven map9/scene72 pairs in registry `c51f1499`: F4 indices 41,43,…53 (`o_exhaust_vent`) and F22 indices 42,44,…54 (`d_exhaust_vent`). F4 configs `8179e400`, `402`, …`40c` have class `8080092e`, definition root1048 and immutable bound-getter byte `root+0xa4=1`. These bytes avoid the immutable zero-byte early exit previously found in the Temple F4 producer. They do not alone establish native feedback, a hit or retirement.

New `roi-raid-aksis-vent-device-source.json.gz` was exported on epyc2 with the existing `tools/ps4/device_controllers.py:export`, `require_targets=True`, using the normalized native56578 image SHA256 `672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`. Input controllers were the fourteen source rows in the index range 41..54 above; the two wire descriptors came from the existing Vosik device proof. The exporter verifies native class registration, method table, channel consumers and descriptor layouts against the actual image.

Each F22 definition identity resolves uniquely to its own F4 config placement at offset1248 and template `8179e401+2*i`:

| Vent | F22 | Physical placement identity |
| --- | --- | --- |
| 0 | 42 | `de9657c9c54a47bf` |
| 1 | 44 | `19df4b55d396d55d` |
| 2 | 46 | `2027af0732b497ae` |
| 3 | 48 | `4cc86d7c23d776df` |
| 4 | 50 | `c0c6d61b1e1d9a77` |
| 5 | 52 | `58a16dfe7484646e` |
| 6 | 54 | `97d7404a94ae490c` |

The device consumer proves motion channel0 and its value/applied-revision feedback. **Numeric endpoint1 as the selected/open endpoint remains reconstruction policy.** The clip endpoint transform and visible native polarity are unproven. The source artifact deliberately makes no endpoint-polarity claim.

## Selection and publication

Retail guides describe 2, then 3, then 7 containment targets. The source supplies seven possible physical vents. The candidate uses an instance/epoch/round-seeded ranking to select distinct subsets; this is reproducible policy, not recovered retail randomness. [Digital Trends raid guide](https://www.digitaltrends.com/gaming/destiny-wrath-of-machine-raid-guide/)

Selection requires a normal raid definition/admission, current scene72, an actual current living party member and exactly one current native simulator for the source domain. It emits the existing server-owned `roi.containment.targets` event. No node hit, pickup, consumption or damage event is manufactured.

The durable command name carries round and remaining target mask. Initial full target sets restart selected F4 allocations and request `ReportBoundEntity`; withdrawing a consumed target preserves remaining allocation generations. Every projection addresses all seven F4/F22 pairs, closes unselected numeric channels and enables only selected objects. Existing targets are retained on reopen; the restore helper excludes consumed nodes. Wipe/clear closes the cohort. Whole-write failure retains the original decision and command mask for ordinary retry.

## Teleports, damage and recovery

The first teleport requires at least three accepted actual boss charge-impact observations, their exact accepted observation ledger/current boss generation, and an actually published empowerment assignment. Actor publication must include a positive bound native F2. Subsequent teleports require accepted native back use and a persisted damage window. Solo uses the existing one-to-three-owner empowerment policy.

The four authored interrupt destinations remain the existing native boss route selectors. Instance-seeded selection excludes the immediately preceding destination within a stun sequence. The allocated boss is retained. Guides support four first choices, three later choices, approximately five seconds for a back use and two short damage windows followed by a longer third window. [Digital Trends raid guide](https://www.digitaltrends.com/gaming/destiny-wrath-of-machine-raid-guide/), [Destinypedia raid mechanics](https://www.destinypedia.com/Wrath_of_the_Machine)

The candidate pins these bounded normal-mode policy values: 5s back window, 10s short damage, 20s third damage and 10s density recovery. The original authoritative script and exact timers were not recovered. A timer wakes the existing shared mission clock; it does not grant a stun or safe-pillar receipt. Original absolute cutoffs survive retry and reopen. Late wakeups do not extend either a damage window or recovery time. Stale phase/epoch/cycle, old actor generation, missing publication, terminal/final-stand and malformed observation cursors do not schedule a new teleport.

Missing a back use can be survived through the real pillar mechanic according to the retail guide. The previous immediate missed-stun failure now enters density at the original stun deadline, leaves the actual stun count unchanged and still requires a current personal native pillar sample at the fixed cutoff. An already late callback evaluates the expired density window in the same elapsed event. [Digital Trends missed-stun recovery](https://www.digitaltrends.com/gaming/destiny-wrath-of-machine-raid-guide/)

`expiredEmpowermentRevision` records a missed permission separately from `stunnedRevision`. It clears logical ownership when native density withdrawal is requested. Only a subsequent ordinary native Captain observation can prepare the next cycle's fresh assignment, and every recipient must still receive the real permission publication. Publication revisions stay sequential; no skipped back uses or extra stun counts are inserted. This closes the otherwise blocked continuation after legitimate pillar recovery.

## Offline validation and limits

On an isolated epyc2 snapshot, with no client/service/production-DB changes:

- `go test ./v2/internal/bap ./v2/internal/game -run 'Test(ROIRaid|Orbis|Weekly)' -count=1`: PASS (14.282s/10.270s).
- Focused scheduler/vent/missed-recovery/empowerment `-race` cohort: PASS (10.398s/5.469s on the final owned source).
- CI-pinned `staticcheck@v0.8.1` for BAP/game: PASS.
- `go build ./v2/cmd/d1-v2-server`: PASS; binary remains private on epyc2.

Tests independently join all fourteen controller rows and all seven physical device identities; reject changed actor, generation, cycle, epoch, ledger, publication and current admission; preserve frozen targets after a failed actual writer; cover accepted back cutoffs, real pillar requirements, late expiry and fresh post-recovery empowerment. An encoded native1932 back fixture crosses the ordinary input adapter and reaches the shared absolute deadline. Its preceding carry/charge combat is an explicitly disclosed semantic prerequisite fixture, not native gameplay evidence. A Servitor projection fixture was repaired to supply its explicit containment round; missing gear fixture files were copied only into the isolated mirror.

Production cannon/charge possession and authenticated impact emission remain the separate projectile lane. Target selection does not close those dependencies. The existing holder/filter projector is used for density gating and withdrawal; a visible native SIVA warning/effect sequence is not established here. The boss terminal/reward lane remains separate. This work does not register the raid globally, replace a controller, change player or enemy vitality, or modify the frozen serving-v4 source.
