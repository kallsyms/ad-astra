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

October4 source regressions now cover managed host and guest bubble crossings:
room membership retains other participants' references, the moving stream's
current scene advances, and destination initialization waits for source purge
when required. Crossing snapshots preserve activity-wide player/cinematic
registries; failed writes do not mark the destination initialized. These are
protocol/state regressions complemented by the bounded native trial below. Tower observations
now use the common C06 decoder, validate complete batches against authored
scene ownership, and authorize all player slots before committing any state.

Native crossing validation subsequently exposed two distinct missing invariants.
A guest alone in Hangar loaded its scene but lacked Amanda because its sensor
map still named the Plaza host and its local authority bit remained disabled.
Map authority now belongs to one loaded resident per map, retaining that owner
while it remains resident. Transfers revoke the previous simulator before
granting the replacement; Requested overlap does not displace a current
resident. Source release/reacquisition uses this room ledger so a returning
stream cannot steal another resident's authority. Domain authority stays with
the world host.

The original host crossing also triggered native `incorrect epoch sequence`:
its private S17 advanced only its own entity epoch, then the room-wide S18
skipped an epoch on the guest. Native S2a dispatch `0092f034` calls `008e5738`,
which advances exactly one byte epoch without claiming or purging entities.
Shared claims now send S2a to other peers before S17 to the claimant. A single
room counter covers claims, purge acknowledgements, and departure/recovery
barriers; later fragments use its current epoch. Native S2a/S18 require exactly
current+1 with byte wrap; S17 accepts current or current+1. Behavioral regressions
cover these rules across interleaved senders and wraparound.

October4 native acceptance now confirms both repairs for two clients. The host
and guest each completed Plaza24 → Hangar16 → Plaza24 while the other remained
in Plaza. Every leg reached state2 and a sixty-second loaded dwell; Amanda and
Rahool rendered with their names on both clients. After both roundtrips, each
client still displayed the other named avatar. The independent room verifier
passed seven loaded-scene checks, four private crossing claims and native epoch
rules through epoch7 on both streams. Its compact negative control still detects
the original absent Hangar simulator and skipped epochs. See
[crossing proof](../captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/proof.json)
and [offline verifier](../captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/README.md).
The exact Tower source/binary are pinned there; later combat changes were not
running in this trial. Guarded player relocation assisted measured travel and
inspection poses; ordinary controller input crossed each boundary. Original
solo-oracle and OCR failures remain disclosed separately from direct visual and
shared-room verification. This proves the two-client Hangar roundtrip and NPC
visibility, not vendor transactions or arbitrary shared destinations.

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
The request can precede TCP departure: an unresponsive peer can disappear from
the host's native transport while its BAP connection remains open. C0d carries
the observed membership generation and revision followed by the hardware ID
(native `00274154` copies membership+4, membership+0, then eight identity bytes).
The server defers that validated release for the exact reservation/admission
lifetime without evicting its connected stream. After real departure it emits
the separate invalidation, authority-reset query, and reusable-slot release.
Replacement identities or newer admission revisions invalidate deferred/stale
requests; the strict C03 reservation identity check remains in force.
October4 native acceptance now exercises this early ordering: host C0d arrived
while the paused guest still had established main/activity TCP streams and
connected/reserved masks3/3. After standard guest stop, separate invalidation,
S1b query and reusable-slot rows removed the reservation without another C0d.
A fresh host reservation admitted the restarted guest at epoch10; both native
clients again rendered one another with names while the original host stream
survived. See [early-release/rejoin proof](../captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/proof.json).
The attempted UDP-loss probe hit an RPCS3 EPERM socket-error failure, so fresh
guest BAP after C0d was not demonstrated; explicit TCP/server admission evidence
establishes the narrower early-ordering claim. This is not graceful packet-loss
acceptance. The unique fault rule was removed before guest restart.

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
shared crossings beyond the two-client Plaza/Hangar roundtrip, vendor
transactions, complete public-profile update subscriptions, and graceful
in-game host departures are not established. Migration and rejoining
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

## Native host fallback and provisional offers

A public Director offer does not establish a native peer connection. Complete
C03 records distinguish a self-host profile (`Unknown00=3`, profile HardwareID
equal to its own required identity) from a connected guest (`Unknown00=2`, profile
HardwareID equal to the existing host). The simultaneous P27/130 clients each
declared their own host, although the server had advertised one to the other.
The server previously forced a connected profile and produced a two-member BAP
room while the native GAME roster contained only self. Independent October4
guest/rejoin captures and the successful P27/127 guest retain the connected form.
See the [profile contract and evidence](../progress_logs/2026-10-26-visual-semantics/infrastructure/tower-native-fallback130/native-profile-contract001.json).

The correction preserves an explicit self-host fallback in a separate room
before any guest reservation/admission is published. Existing admitted, pending
or wire-reserved lifetimes cannot be moved. Both public and direct new guests
must identify the admitted native host, and retain their received sparse profile;
repeated C03 retains its original profile even after the room owner changes.
The accompanying observed UnknownAC values are not treated as a general enum.
The normal005 paired runtime retained each simultaneous self-host in its own
one-player room (masks 1/1/1). A subsequent ordinary observer rejoin supplied the
native guest profile naming the subject host; both streams then received equal
two-player membership (masks 3/3/3), with the remote avatar visible. See the
[parallel wire review](../progress_logs/2026-10-26-visual-semantics/infrastructure/tower-native-fallback130/parallel-runtime-review011.json)
and [sequential wire review](../progress_logs/2026-10-26-visual-semantics/infrastructure/tower-native-fallback130/sequential-runtime-review013.json).
New public discovery candidates now require a live admitted host world, completed
bootstrap/scoreboard, and nonnegative retained Current. Already-bound polls keep
their original generation. This separately
[tested eligibility policy](../progress_logs/2026-10-26-visual-semantics/infrastructure/tower-native-fallback130/public-host-policy014.json)
uses server lifecycle evidence; it is not a decoded retail peer-ready flag and
does not establish simultaneous shared-mesh success. Direct-fireteam admission
is unchanged.
