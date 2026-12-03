# 2026-12-02 UTC — Wretched Eye Cyclone entry

The normal solo strike continued on the existing NVIDIA trial after the
Captain terminal. Server build `2d73c51c`, client PID3039272 and start ticks
439114500, Hunter body `23fac014`, and native admission frame198 remained
bound throughout the bunker exit. The game was already in `travel-silos` with
nodes A/B/C, 11 kills, 23 deaths and zero awards.

The bunker remained mostly black. The controller used installed Map4 geometry,
read-only camera/position samples, and ordinary movement and jumps. The helper
that was active at handoff reached its time limit. A new 600-second helper
verified and refilled only the first current meter of the same owned player.
The super was naturally ready during the exit and was not cast. No player
position, enemy, mission, statistic or award was written.

| Route boundary | Observed player position |
| --- | --- |
| Captain room | (107.297, 155.470, −1.487) |
| Before lower approach lip | (72.989, 148.795, −0.980) |
| After ordinary double jump | (70.229, 148.026, −0.176) |
| East of central obstruction | (53.106, 153.820, −0.224) |
| South detour | (45.568, 136.459, 0.524), (43.463, 134.934, 0.522), (38.332, 138.685, 0.562) |
| West side of obstruction | (33.626, 155.148, −0.209) |
| Descent to native crossing | (29.442, 170.450, −2.917), (27.949, 177.579, −2.850) |
| In Cyclone | (23.417, 179.268, −2.979) |

Client authority frame2278 reported native Current128 / ordinal128 /
`9ba40e76`, with the previous Bunker slice32 still requested. The same
client and body remained live; the server persisted `silos/silo-nodes`.
Revision775 retained actual A/B/C retirements, the earned Captain boundary,
11 kills, 23 deaths, and zero pending rewards, awards or Results records.
All three uncredited D/E/F nodes reported initial live receipts on that
admission.

The client exited133 at 13:05:51.122515 UTC. Docker reported no OOM and the
last console error was `GpuComm memory.cpp:111 ClampRangeSize`, invalid address
`0x492`, after new graphics pipeline creation. The same address was observed
on a separate Walls run. The owned player-only helper subsequently failed
its guest image guard as the process exited. D/E/F had no earned retirements.
[Renderer range investigation](../../notes/ps4-renderer-ranges.md)

The native hot SQLite backup passed `quick_check`. Private trial evidence is
in the NVIDIA Wretched directory under `state/cyclone-earned-1796216748071643269`,
`state/traces-innerdoor-001` and the `runs/wretched/cyclone-*` input journals.
The backup database SHA-256 is
`9f8fd1e5b53c7d33374f51791a0829e7d33dd77aa9d56e548ef053fc38d142a5`.
Its exact instance JSON SHA-256 is
`79b3c5f3f0937d71ff24a8f82a758f39254362e121160607d641383561e437b0`.

The isolated recovery build uses the normal activity identity, copied earned
database, same authenticated owner, and authored Map16 insertion. Startup
requires fresh native scene and node-life observations. The focused real
selected-account adapter test passed and verified unchanged progress, rejection
of the wrong owner, and unchanged award counts. Its server binary SHA-256 is
`1276891888aa09a78030f329dfe0e04d871022d9faed5c789be6466d70aac4f0`.
The original server and crashed emulator containers are preserved. The recovery
server uses a separate SQLite copy and fresh traces. Its cloned client profile
keeps the original pipeline cache disabled. D/E/F combat, the Ogre and
Kovik encounter, Results, reward delivery and orbit remain future milestones.
