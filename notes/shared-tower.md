# Shared Tower instances

October3 generated-state native acceptance now covers two distinct authenticated
clients with mutual named rendered avatars, guest departure/rejoin, loaded-guest
host migration and original-host rejoin. The same survivor stream remained
playable through migration; final native views were ready with entity sending
enabled. Both clients and their restarted games used effective PPU/SPU LLVM.
The live allocation/recovery audit confirms disjoint new grants and claims that
exclude reported survivor ownership. No memory assists or new client patches
were used. See `captures/rpcs3/analysis/20261003-native-shared-tower/proof.json`
and `progress_logs/2026-10-03-shared-tower-native-parity.md` for exact source,
fixture, screenshots and restoration hashes. This closes the bounded Plaza
publication/rejoin path; it does not add shared crossing or vendor-loop scope.

The opt-in v2 `-shared-tower` path admits authenticated profiles to one Tower.
Signed RPCN sessions bind main/activity streams by verified account, including
clients behind the same NAT. See `notes/server-auth-and-storage.md`.
For offline research, `-insecure-local-auth` enables the legacy harness:
`-local-account-bindings` maps distinct client source IPs to DB accounts; this
is test routing, not an authentication mechanism. `tools/clone_local_account.py`
creates a second local profile with distinct parent, character and item keys.
Set each explicitly bound account's display name to its RPCN username. Identity
lookups can ask for friends before self; they never establish the caller's name.
See `tools/README.md` for flags, bindings and the two-client launch harness.
Cloned configurations must have distinct emulator network identities: use
`rpcs3ctl.py network --derive-mac-from-psid false` when both copies share a
PSID, then restart RPCS3. Different RPCN accounts alone do not prevent that
MAC collision.

The server retains one instance generation with a world host, members, their
activity streams, merged membership and sensor state, and disjoint entity-ID
allocations. Director responses advertise the actual host's observed STUN
endpoint. The host reserves a peer using C0c, then the guest's C03 joins that
reservation. Guest initialization uses the live identity and world state.
C15 authority deltas and player-sensor records are merged per participant and
broadcast; profile lookup/public pages resolve the other account rather than
projecting it onto self. Private inventory subscriptions remain separate.

S0b's final three 20-bit fields are membership masks, not counters. The third
controls entity replication **to** the corresponding peer. Native code
`1dabd0` reads that bit; `91ffa4` invokes `92ce90` to enable view+0x66, the
entity codec's send gate. `8ebe44`, `8ec1a8`, and `8ec460` require it before
sending queued entities. Clearing the bit destroys an established view.
The server latches it when an admitted client requests/has a bubble, and clears
it on departure. A reservation alone does not enable it. The exact retail
policy for all activity types is not established.

The initial implementation incorrectly derived that third mask only from
bubble owners. Both peers authenticated and exchanged UDP, but only the guest
sent entities: the host saw the guest while the guest lacked host/NPC entities.
Changing the host's mask from 1 to 3 enabled entity records and rendered the
host on the guest. `tools/rpcs3_replication_views.py` exposes this gate and
pending counts without modifying memory.

Guest departure preserves shared dispatch even with one survivor. Previously,
`len(streams)>1` sent the remaining session back through the solo handler,
which rejected its nonzero selector and stopped answering C0f keepalives.
The prior 22.66-second Weasel matches that missing response interval.
The shared handler now remains latched after admission; the selector-2
regression test covers the last-survivor case. Live verification retained the
same host activity connection for over 140 seconds with 55 keepalives, completed
authority reconciliation, and responsive controller movement after guest loss.
See `captures/rpcs3/20260913-continuity/guest-departure.json`.
Slow solo bootstrap also keeps answering generated keepalives throughout loading.

Shared admission owns the instance's stream/slot membership; a guest does not
also own a solo selected-account core. Known advisory C23 `connectivity_failure`,
C2c `report_lag_switch`, C2d `connection_quality_report` and C30
`refresh_inspirations` must remain with that shared owner. Reports retain the
existing solo policy: actual transport/departure owns peer lifetime and client
quality metrics do not change authority; their complete telemetry semantics
are not established. C30 validates its four-byte body and the server currently
owns no inspirations. Falling through to solo admission checks disconnected an
admitted guest on C2d and then C2c during September26 generated-state acceptance.
The routing regression test also rejects departed streams and malformed C30.

Each guest's newly committed local scene needs a stream-start initialization
even when the shared host is already loaded. A pre-load snapshot does not open
the manager created by native001de590;001df644 requires its +614 stream gate.
The first committed C15 initializes that guest only; identity-only and duplicate
updates do not restart its scene or the host. A rejoined stream has a fresh
lifetime. Behavioral tests cover retained host observations and both player
identities. Fresh generated-state testing reached playable cameras, repeated
C2c/C2d reports, native phase5/high_ready views and mutual named-avatar visibility
on a3950x. Evidence is under
`captures/rpcs3/analysis/20260926-generated-bootstrap/`; guest departure/rejoin and loaded-survivor migration followed by original-host
rejoin also passed on the same server. Rejoins used current epochs3 and6 after
the respective native purge acknowledgements; fresh entity grants were disjoint.

World-host loss now selects the lowest-slot loaded survivor, retaining its
activity connection and slot. If none is loaded, the existing retirement policy
closes every parallel stream and lets the next admission create a new world.
Migration increments the membership generation, changes the world owner and
successor role, transfers bubble/sensor authority, then reconciles entities.
Final live verification on the same server build/process: a guest left and
rejoined the surviving host, then the original host left and the returned
guest took authority in slot 1. The promoted host retained activity TCP
connection 5, camera 0 and controller movement beyond 263 seconds with 105
keepalives. It retained 50 of 703 abandoned allocated entities and purged 653.
The original player then rejoined in slot 0 at epoch 6. Both native replication
views reached phase 5/high_ready with entity sending enabled, and both named
avatars were visible. Late callbacks remain scoped to their departed member.
Evidence: `captures/rpcs3/20260913-continuity/verification.json` and
`final-guest-sees-promoted.png` / `final-promoted-sees-guest.png` there.

Departure first invalidates the complete authority record, including peer
revision sentinels and current/requested references. A separate reservation
release restores empty-slot defaults, matching retail frames 2084/2086.
The server retains the departed reservation until the world host sends C0d.
Native 275690 caches reservations by MAC; 2758a8 only removes an entry after
C0d was sent and the reserved bit disappears. Eagerly clearing that bit leaves
a stale cache entry that suppresses future C0c requests. The C0d-driven path
is verified live: C0d arrived 31.73 seconds after guest termination, the
native cache dropped the departed MAC, and the same guest rejoined with
mutual avatar visibility at epoch 3. See
`captures/rpcs3/20260913-continuity/guest-rejoin.json`. New admissions also
inherit the current entity epoch in S04 (`80800a58.root.7`, wire bit `0xbf2`).
A stale epoch-zero join could reach the Tower while both peers repeatedly
reinitialized replication without rendering one another. Hardware joins at
0x6b/0x7b followed by S2a 0x6c/0x7c establish this field; the live promoted-host
rejoin at epoch 3 verifies its effect.

The September 11 keyed capture contains an actual world-host change on Tower
connection 2: S0b frame 15889 changes Groups 2 to 3, world Owner from the remote
slot 5 to local slot 0, and the local identity role 2 to 3. S2a advances the
replication epoch before membership withdrawal; S1b/C1c resets authority and
S1d/C1e/C1f obtains surviving ownership. S17 claims are disjoint from C1f;
C1a asks to purge the subset that cannot be retained, acknowledged with S18.
The same activity TCP connection continues. Minimal hardware rows and codec
regressions are in `captures/ps3/analysis/20260913-continuity/` and
`tower_retail_recovery_test.go`. The server uses its instance allocation mask
minus reported surviving ownership for the new claim. Allocations remain
reserved until retirement to avoid stale P2P ID reuse.

Hardware anchors are `captures/ps3/traffic/20260911-214510` (occupied Tower
connection1 and solo connection4) and `20260728-122404` (reservation). Small
extracts live in `captures/ps3/analysis/20260913-multiplayer/`. The native
bdDTLS decoder authenticated/decrypted2850/2850 packets in the occupied-Tower
window and2512/2512 local packets. That proves transport decoding, not correct
entity application by itself. Session keys and bulk local traces stay ignored.

Limitations: this is a shared Tower prototype; arbitrary activity matchmaking,
shared bubble crossings, complete public-profile update subscriptions, and
graceful in-game host departures are not established. Migration and rejoining
are verified with two clients and emulator termination; larger survivor sets
are covered only by focused authority-union tests. Most gameplay/investment behavior
continues to use existing solo paths. Do not generalize the local IP binding
mechanism into production identity handling.

Run history: `progress_logs/2026-09-13-shared-tower.md` and
`progress_logs/2026-09-13-tower-continuity.md`.

Earlier reset-policy verification on September 13 (superseded by migration above): both custom RPCS3 instances on
A3950X joined one v2 server, with named avatars, controller movement and emotes
visible in both directions. No diagnostic ELF or memory writes were used.
Stopping the host closed the other three streams immediately. The guest
recovered through the error/title UI without restarting its emulator, created
a fresh Tower, and accepted the original player; mutual visibility worked
again with the roles reversed. Evidence:
`captures/rpcs3/20260913-shared-tower/verification.json` and paired screenshots.
The local side-by-side video is linked from the progress log; bulk movies are
not tracked. This supersedes the earlier one-way-visibility result.

## Generated admission scoreboard ownership

The room retains the host's typed initial scoreboard independently of its current
host session. Guests receive a new stream start and reset publication projected
to the room's connected character set. Duplicate C03 does not allocate again or
restart that stream. Later scene resets and host promotion preserve retained
statistics/reference; projection keeps existing membership-slot order. Tower
currently has no supported scoring producer beyond initialization. Historical
retail counters/order are not synthesized. Missing typed room initialization
rejects guest admission rather than inventing a scoreboard.

Two independent occupied retail runs (June16 and September11) establish the
initial stream/roster shape. City and story layouts were checked separately;
see [cross-destination audit](../captures/rpcs3/analysis/20260927-offline-destination-admission/README.md).
The optional Unknown4460 block remains absent in fresh state because its required
scalar lifecycle is unresolved; a guest service token is not a world reference.
