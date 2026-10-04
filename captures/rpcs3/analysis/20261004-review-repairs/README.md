# October 4 review repair acceptance

The repair plan and implementation history are in
[the repair log](../../../../progress_logs/2026-10-04-review-fixes.md).
This directory preserves compact evidence from the native regression trials.
It does not claim complete retail behavior or coverage of every mission.

The final [source manifest](source-manifest.json) has SHA256
`e338af625be199e04e6c70f74e2e74c10126819423360cc0068f4566a1dc89bc`.
The final server binary has SHA256
`859858274ded4c2a7b70c351aad81621cf1d7e33d01aedfec3ad0e1af9d5c4f6`.
[Static validation](static-validation.json) records passing complete SQLite and
PostgreSQL 17 Go suites, CI-pinned staticcheck, and both production builds.
All 1,325 source-manifest files still matched after the native trials.
The [tools/UI checks](tools-ui-validation.json) passed 290 Python tests
(six skipped), 11 Node tests and the browser integration. Their tested source
manifest is retained; the final candidate has identical tools, UI and dependencies.

| Native check | Evidence and bounds |
| --- | --- |
| Two-client Tower travel | [Shared crossings](shared-crossing/README.md): host and guest Plaza/Hangar roundtrips, vendors and reciprocal named avatars; independent ownership/epoch checks and a retained negative control. |
| Deferred reservation release | [Departure/rejoin](reservation-rejoin/README.md): early release is deferred until departure, the slot becomes reusable, and the guest rejoins with reciprocal visibility. The attempted UDP fault paused RPCS3; graceful packet-loss handling is not established. |
| Guardian lifecycle | [Guardian combat](guardian-combat/README.md): actual death, ordinary respawn, fresh encounter observations, nine kills, ship reward/results, City cinematics and automatic playable Tower arrival. |
| Solo strike checkpoint | [Devils' Lair](lair-checkpoint/README.md): real kill/death, automatic refinery reset with shared Tower enabled, retained stats, second Ghost interaction and ten fresh enemy identities. This is not a repeat of full strike completion. |
| Warmind interruption | [Warmind](warmind-interruption/README.md): earned first-room door survives death; unfinished cleanup does not earn clears or reinforcements; ordinary respawn requires fresh observations. This is a targeted infiltration regression. |

Tower trials pin their earlier candidate separately; subsequent changes were
the combat attribution repair. Guardian, Lair and Warmind use the final candidate.
Each proof records actual source, fixture, executable patch, assistance and
limitations. Screenshots are correlated with native wire decoding and persisted
state, rather than treated as sufficient acceptance by themselves.

Travel used guarded measured player relocations and ordinary boundary inputs.
Combat used actual controller attacks, with bounded player vitality and camera
assistance where recorded. Normal health/shield limits were restored before the
deliberate death tests. No enemy health, mission sensor or progression writes
were used to manufacture an accepted result.

[Cleanup](cleanup.json) confirms that owned trial containers were stopped, the
original six environment files and all 533 tools restored by hash, and the
temporary PostgreSQL container/volume removed. Unrelated workloads were left
alone. Bulk traces, disposable databases and intermediate screenshots remain
ignored local/remote run evidence; this directory contains selected redacted
wire rows and small derived artifacts.
