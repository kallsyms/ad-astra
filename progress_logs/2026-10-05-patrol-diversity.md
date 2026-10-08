# 2026-10-05 — Three retail Patrol assignments per original planet

Work follows the initial Cosmodrome beacon lifecycle in
`progress_logs/2026-10-05-patrol-missions.md`. The user requested a small, diverse
selection of additional retail Patrol missions, about three per destination.

## Research and selection

Consulted the historical destination lists:

- https://www.destinygamewiki.com/wiki/Patrol_Cosmodrome_Missions
- https://www.destinygamewiki.com/wiki/Patrol_The_Moon_Missions
- https://www.destinygamewiki.com/wiki/Patrol_Venus_Missions
- https://www.destinygamewiki.com/wiki/Patrol_the_Buried_City_Missions

The package catalogs independently bind each selected objective to its English
localized title. Compact config hashes, title hashes and offsets are retained in
`captures/rpcs3/analysis/20261005-patrol-diversity/catalog.json`. Runtime identities
come from registered PS3 1.24 packages, not capture replay. Selected missions:

| Planet | Combat | Scan | Scan |
| --- | --- | --- | --- |
| Earth | Cosmodrome Cordon | Verbal Space Program | History of Flight |
| Moon | Surface Sanction | The Accelerator | Will it Blow? |
| Venus | Gonna Need More Bullets | Backup Power | Kilowatt Hours |
| Mars | Don't Stop Until They Drop | Caballistic | I Don't Get It |

The initial plan considered surveys, but their area-monitor behavior needs
further recovery. This pass instead provides two different retail scan targets
per planet and the ordinary combat assignment. All eight scan placements use
the same authored Ghost template, 80aa9f7e. Their object/filter, objective,
navigation/exclusion and target references are exported structurally by
`tools/package_patrol_missions.py` into `content/patrol_missions.json`.
The former separate runtime terminal catalog is superseded by this catalog.

There are 57 beacons: Earth15, Moon10, Venus16, Mars16. Each starting zone has
three beacon indices, assigned deterministically to the three selected missions.
This distribution, the ten-kill goal, ten-second analysis period and four-second
completion display are explicit local policies, not recovered retail scheduling.
Rewards reuse the ordinary ten-Vanguard durable activity receipt.

## Static validation

A temporary Go check resolved every command's authored sensor and serialized its
typed authority, and resolved every terminal in its map scene. All 12 definitions
and 57 beacons passed. That check was removed after use. Permanent behavior tests
exercise owned interactions, wrong maps/targets/positions, delayed incidents,
analysis evidence/deadlines, cancellation and completion idempotence.

The initial expanded tree passed `go test ./...` and pinned staticcheck v0.8.1.
The subsequent shared-filter correction passed the BAP suite before its build.
Final validation and native evidence are recorded in the addenda below.

## Native trial A and shared-filter correction

Used the existing a3950x validation containers with a disposable database copied
from the prepared destination fixture. Server binary SHA-256:
`4e00ad23bf77730b1194c2167121f853056669373e02291d9f14fb67c425ef8c`.
Custom RPCS3 executable UUID:
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`, using
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
PPU/SPU LLVM remained enabled. A timed Director script missed Set Destination
at the observed frame rate; screenshot-guided controller corrections and its
remaining deterministic steps launched the correct Cosmodrome selector.

The measured Steppes terminal1 route and real Square hold accepted Verbal Space
Program at native event serial1059516470. NavMode displayed the matching retail
title/description and the ship waypoint. A guarded hop reused the measured
Restoration crashed-ship approach; ordinary movement brought the player closer.
No scan interaction was emitted. Read-only native registry inspection confirmed
the objective and object were initialized, but code comparison identified missing
replicated family33 filter authority and inappropriate post-scan object parameters.

The correction initializes the token predicate before enabling the object and
shares the ready object/filter helpers with the existing story/public-world
controllers. The active player's object-token authorization remains separate.
No protocol or objective state was patched in the client to claim a pass.
A bounded 180-second player health/shield assist was used because ambient enemies
were shooting during inspection; it did not change enemies or mission counters.

## 2026-10-06 — Native trial B and interaction admission

Server B SHA-256 was
`78a193b763eaa923b439469f1d9804189cec2cf41aba8dcea732b2dfdea87e20`.
The shared ready/filter change made the native Ghost deploy at the ship after
an ordinary Square hold. World connection2 frame633 emitted event2805 with
serial571640622, token2f5ff302, position[-82.93237,-651.0854,8.524334], following
beacon acceptance frame441/serial571640620. The scan origin is exactly the
package position plus the same 0.2 vertical interaction offset as the beacon.
A preceding frame632 event2934 accompanied the deployment.

No family4 C06 from the primary Patrol registry accompanied this interaction;
all object observations in this trial belonged to public-world controllers.
Requiring Restoration's world-object C06 for a primary Patrol placement was an
unsupported assumption and blocked completion despite a valid native interaction.
Patrol analysis now starts from the structurally decoded event2805, requiring
both character identities, a newer serial, the authored token and position,
the loaded map, and an active, visited authoritative object. No sensor response
is fabricated. The two native incidents are retained in
`v2/internal/bap/testdata/patrol-scan-rpcs3.json` and drive the ownership/target
regression. The later analysis interval remains explicit local policy.

A bounded 120-second player health/shield assist was used during this inspection.
Trial B earned no award. The game/server were stopped before deploying C.
The initial C emulator launch missed the container's Qt plugin environment and
exited before boot; rerunning the standard controller with the existing plugin
path restored the custom build. No emulator source/config changes were needed.

## 2026-10-06 — Candidate C acceptance and final checks

Passing server SHA-256:
`4283718e353446e102ab655bd58aaab184807ce17334e45564e68916dd81e259`.
The final modified production files were hashed against the remote build tree.
Hashes, native objective/terminal records, and the durable reward receipt are in
`captures/rpcs3/analysis/20261005-patrol-diversity/native-c.json`.

The same character accepted Verbal Space Program at frame481 and deployed Ghost
at the authored ship with an ordinary Square hold (frame661). Ten seconds later,
frame692 published objective106 phase4/completed1. The game displayed MISSION
COMPLETE / VERBAL SPACE PROGRAM and +10 Vanguard. Frames706/707 reset the
objective and restored terminal generation2. One persistent activity receipt
awarded progression slot17 amount10 for `patrol/4da5232f/complete`.

There was no health or super assist in C. Travel used only the existing measured,
guarded player relocation routes. Ambient enemies killed the player after the
completed mission; a relocation attempt correctly failed at actor lookup before
writing anything. After ordinary respawn, fresh identity/physics checks allowed
the terminal route. Real input accepted the same beacon again at frame1054, and
NavMode abandonment at1095 cleared the scan and restored generation3 offers.
A read-only DB query afterward still showed exactly one patrol reward receipt.
No enemies, objective counters, or sensor authority were changed in memory.

The cold-login Director script succeeds after dismissing **both** the Venus and
Mars destination announcements. Missing the second popup explains the earlier
Set Destination miss; it was not a server launch failure.

Final validation: full `go test ./...`, pinned staticcheck v0.8.1, all292 Python
unit tests, clean gofmt/diff checks, deterministic catalog regeneration, and the
one-off authored-sensor/serialization check for all12 missions/57 terminals.
The temporary Go inspection/catalog tests were removed from the remote tree.
Native completion coverage in this pass is the Cosmodrome scan; the earlier
Cosmodrome combat proof is separate. Moon/Venus/Mars and the second Earth scan
have package/serializer checks, not claimed end-to-end playthroughs.

Owned emulator/server containers and trace mirroring were stopped. The test
server binary, start script, client configuration and launch script were restored
from their preflight backups; all four SHA-256 checks matched. The bounded
health helpers had exited. No commits or pushes were made in this pass.
