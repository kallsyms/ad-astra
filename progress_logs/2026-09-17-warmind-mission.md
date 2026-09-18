# 2026-09-17 — The Warmind implementation and live verification

Work is isolated on branch `work/warmind-20260917`. Emulator/server run on
`a3950x`, container `d1-tower-pair-2-20260913`, with own loopback listeners,
SQLite database, traces and tools under `/run/mission-warmind-20260917`.
No other container or existing process was controlled. The initial active
emulator list contained only defunct processes. Existing config/RPCN/IPC
files were backed up before setting both PPU and SPU to LLVM and selecting a
distinct public RPCN identity.

RPCS3 SHA256`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`
includes the surface dependency-cycle fix. EBOOT UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay client patches, NPC health edits or completion pokes were made.

The database was copied via SQLite backup from the existing successful
DarkWithinAD Titan demo, preserving its inventory and initial mission unlocks.
The visible character card is Titan40/light8. Initial publicRPCN profile setup
required normal Join-and-Conquer dismissal, screen bounds, brightness and
subtitle choices before reaching character select. LLVM built the existing
SPU cache and reached title normally. A second boot uses that cache.

## Protocol/content work

Mapped native Warmind launch54845 and both initial admission streams, including
an extra duplicate global/clock pair within heartbeat2. Only that unchanged
pair is removed to reuse the existing admission interleave.

Recovered package objective names from mission registry79d97fdd and final
encounter85639451. The mission script is independent from transport and uses
declarative capabilities. Public interaction evidence belongs to role3 for
the vehicle grid, role4 for both amplifiers, and role1 for the final terminal.

Generalized private transitions by activity/content/source role. Focused tests
caught and corrected an initial hand-converted Warmind hash typo:3054488556 is
`b60fcbec`. Tests exercise actual capture reference, preload generation refresh,
source-role4 destination/purge retention and source mapslot calculation.

Private runtime fixture export originally dropped connection markers used by
projection readers. The exporter now preserves minimal markers without endpoint
or key metadata and normalizes explicit connection indices. Three tests cover
grouped and interleaved input plus missing identity rejection.

Whole `v2/internal/bap` and `v2/internal/game` test suites passed before the
next explicit-index projection improvement. Mission-specific live objectives
are not yet verified; record each new result below without overstating it.

## Adapter integration and initial live menu check

Completed authored-name bindings for the vehicle grid, amplifiers, terminal,
array and arrival/guard triggers in the full22-scene catalog. Registry identity
is scoped by activity and scene. Scene serialization remains capture-backed.
The script requires active-then-cleared native evidence for every normal-tier
squad, then the exact array destruction report. Wave2 currently waits for all
wave1 squads; hardware overlapped the last squad, so this is conservative pending
recovery of its authored overlap condition. Tests cover missing interaction
parts, repeated amplifier evidence, premature squad clears, repeated sequence,
premature array events and duplicate completion.

All bap/game tests pass. A live LLVM run reached Titan selection, orbit and the
Earth map. A LevelUp tutorial dims that map; the image alone does not establish
locked missions. No progression edits were made. The server/client were stopped
and restarted to include the completed adapter, still using the isolated copy.
No in-world Warmind objective is yet verified.

## Live launch blocker after tutorial

After opening the subclass menu with Start/Triangle and purchasing the available
Flashbang Grenade via Cross, the tutorial overlay cleared. Earth remained gray
with no mission card or selector change when an exact node was hovered and
Cross held0.5seconds. Evidence:
`progress_logs/warmind-20260917-evidence/earth-node-unavailable.png`.
The parallel Restoration client reproduces this using a fresh demo seed. No
eligibility/progression/entitlement mutation or launch override was applied.
The parent agent is investigating the shared launch state. This evidence is a
menu failure, not Warmind in-world verification.

## Capture-backed combat XP

Integrated the shared Warmind-specific combat XP mapping from all63 native kill
reports (1685XP), separately from mission3700 and owned-quest500. The script's
capability bounds each combat grant to1..55. Tests verify duplicate event
idempotence and rollback above55, alongside the full bap/game suites (pass).
The launch blocker remains under investigation; these are protocol/runtime
checks, not live mission rewards evidence.

## Sparrow objective reward

Decoded main frames 55863–55865 after the role-3 interaction at 55811. Frame
55865 creates kind `8dc9`, selected slot 143, equipped slot 10; its selected body
consumes 5313 bits with seven padding bits. Reduced evidence is
`progress_logs/warmind-20260917-evidence/sparrow-award.json`.
The new bounded DB helper commits the grant, history and receipt atomically.
A character-level receipt prevents duplication across mission instances and
prevents restoring a dismantled Sparrow. Existing vehicle ownership/equipment
is preserved. Focused tests cover wrong mission, first grant, retries, existing
vehicle and a later replay after deletion. The adapter's existing named
`warmind_reach_shore` command publishes current inventory before objective
projection; no arbitrary script item-grant capability was added.
