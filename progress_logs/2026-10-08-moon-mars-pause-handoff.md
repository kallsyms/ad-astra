# Moon and Mars pause handoff — October 8, 2026

Paused immediately at the user's request to restart the CLI/model. No strike
completion is claimed. All edits remain uncommitted and must be preserved.

## Native Pits trial 4: stopped and archived

The only controlled host was `a3950x`; the other agent's `a7950x` was untouched.
Both `d1-strikes-client-20261008` and `d1-strikes-server-20261008` are stopped
(`exited`, PID 0). Luna PID 6887, remote vitality/super helper PIDs 119310/119328,
RPCS3 PID 102707, and local trace follower PID 4118 are stopped. Pad state was
cleared before emulator teardown. The helper SIGINT tracebacks are intentional
shutdowns, not trial failures.

Durable, sanitized evidence:
`captures/rpcs3/analysis/20261008-strike-trials/pits-trial4-gate-progress.json`.
The accepted client patch provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The server binary SHA256 is
`253263e4a93241da663f51a4a5a262ec21f45a64f06167919fd6d1f15fc5715c`.
Both PPU and SPU used LLVM. The account remains the unlocked level-40/light-300
generated Titan; assistance was guarded player travel, bounded player vitality
scaling/refresh, and bounded Striker super refresh. No enemy-health changes,
mission-sensor writes, or completion-counter writes were used in this trial.

An ordinary controller crossing from Hellmouth Current 16 to Gatehouse Current
96 occurred in primary frame 1777 and world frame 1780. The root agent's shared
Current hash fix is confirmed: persisted state reached `gatehouse/deploy-ghost`
and the client displayed OPEN THE GATE. A guarded survey of the authored map-12
player spawn landed on a floor before the gate with a visible Deploy Ghost
prompt. Actual Square input deployed Ghost. Actual attacks cleared the first
wave's native squad quotas. At stop, revision 195 was `gatehouse/gate-defense`,
wave 2, 15 kills, zero deaths, `gateComplete=false`, `completed=false`.
Gate opening, later travel, Phogoth, rewards, and results are still unverified.

Private bulk state is preserved remotely under
`/home/nickgregory/d1-strikes-20261008/server/trials/pits-trial4-paused/`:
SQLite backup, final game-instance JSON, traces, assist journals, final screenshot,
provenance, and a SHA256 manifest. All 12 archived file hashes and SQLite
`integrity_check` passed. The archive script's final print failed on a generator
after writing everything; the independent verification subsequently passed.
The active stopped database remains `server/server.sqlite`; do not replace it
with the old baseline or rerun account preparation. Trial 3 remains archived
under `server/trials/pits-trial3/`.

Local screenshots, route receipts, trace, and final state remain under
`.d1/strike-framework-20261008/pits-trial-4/`. The game's now-ended Luna thread was
`01a11c07-1cdc-7aa0-9514-e11aa1dffe54`; after reboot use a new thread. Use
`tools/strike_trials/README.md` for lifecycle operations, inspect before restart,
and rediscover current actor ownership after re-entry. Checkpoint re-entry from
this partial encounter has not yet been validated.

Reusable route: `tools/input_examples/routes/summoning_pits_fortress_approach.json`.
`connector-stairs` and `connector-corner` passed guarded replay. From corner
(-55.61, 68.05, -1.287), yaw 3.88228, two ordinary four-second forward bursts
reached (-73.03, 51.61, -7.18); a short left turn then forward sprint crossed
the Gatehouse boundary. `gatehouse-ghost` is valid only once Current 96 is loaded.
The visual combat instructions are
`tools/input_examples/routes/summoning_pits_gate_combat.md`. The driver spent too
long firing from spawn at distant enemies; the next pass should inspect live
aim and remaining squad members instead of repeating ineffective bursts.

The local Pits projection now uses retained `DeviceTargets` revisions for the
gate-open command, preserving its existing channel-0 target semantics. Focused
tests pass, but this change is newer than the live trial binary. Native door
polarity is unresolved. Do not infer a door pass from the script state.

## Dust Palace implementation: focused tests pass, no native trial

Added the game script/definition/tests, BAP projection/population/tests, compact
runtime catalog/candidates, and compact package contract under
`captures/ps3/analysis/20261008-dust-palace/encounter-contract.json`.
Primary files are `v2/internal/game/scripts/dust_palace.js`,
`v2/internal/game/dust_palace_definition.go`, and
`v2/internal/bap/dust_palace{,_population,_test}.go`.
Normal node 301 is registered in `activity_definitions.go`; at the root agent's
request, ready Sunless Cell node 288 is registered there too.

Dust uses installed activity hash `030ef566`, level 20, `mars_portal_1`, the
authored four Ghost object/filter pairs, three distinct fixed Flayer actors,
three private encounter registries, and family-44 authored waypoint points.
All three Flayer deaths are required; stale/retired generations and duplicates
cannot complete the mission. The initial Hollow spawn, native door polarity,
AI routing, shields, and final rewards still require gameplay verification.
Defender quantities and grouping are explicitly reconstructed server policy;
each door currently activates its configured defense groups together. Harvester
delivery is not implemented. Native elemental Flayer shields remain untouched.

Focused remote tests passed: Dust game behavior, BAP projection/checkpoints/fixed
actors, registered/generated startup, and the Pits door change. The root agent's
shared BAP/game/wire pass included Dust and Sunless source plus the expanded 310
schema catalog, just before the final registration edits. Tests/builds ran on
the dedicated `/home/nickgregory/d1-strike-framework-20261008/source` copy with
Go 1.26.3, not the disk-constrained Mac. Required full pre-push checks remain
the root agent's responsibility against the exact final tree.

## Remaining Moon/Mars work

Blighted Chalice has a game script, tests, and catalogs from the preceding lane.
BAP projection/registration and the exact Tomb Husk holder predicate remain
unfinished. Do not replace the predicate with permissive deposit acceptance.

Shadow Thief has compact static research and recursive tags, but no mission
implementation. Root is tracing Taniks health continuity. Latest promising
finding: holders 174/175/176 attach `80d4dec3/c4/c5`, with spawn-trigger event
impulses `80d4df9c/d/e`; native hit-power fields are 5600/12600/11200. These may
provide authored pre-damage for later incarnations; the semantic conclusion is
not yet established. Root said route/Walker/final scaffolding can proceed with
an explicit continuity integration point, but do not register full-health
respawns that violate continuity. The same fixed actor across the two map-7
Ketch encounters may also be worth checking against authored AI goals.

Remote extracted tags live at
`/home/nickgregory/d1-strike-framework-20261008/shadow-thief-tags/`, including
`80d547d3_ref-80800734_type-10_subtype-00.bin`, plus shared definitions under
`/home/nickgregory/d1-destination-core-20260926/strike-inventory-20261008`.
Coordinate Ghidra locking with root and the other lanes.

Cerberus recursive extraction completed: 759 definitions, no unresolved explicit
references after five passes, integrity reports retained remotely. The graph is
`/home/nickgregory/d1-strike-framework-20261008/cerberus-mechanisms.json`, tags in
`cerberus-tags/`. The graph has not yet been copied locally. Local
`mars_portal_2-{catalog,runtime,candidates}.json` are in the ignored framework
directory. Node 302/hash `030ef565`, scenario root `80d000f1`; encounter registries
are global `3637bb69`, Iron Line `8f0e5f60` (map 9), Trenchworks `70def2b4`
(map 10), and Cerberus Vae III `a27c9787` (map 23). The Goliath is Trenchworks
squad 24/actor 25; Valus is Cerberus squad 28/actor 29. Guides and encounter
mechanism inspection are still required before implementation.

Undying Mind has not been started. Installed variant coverage is also unfinished.
This pause deliberately stops all new implementation and reverse engineering.
