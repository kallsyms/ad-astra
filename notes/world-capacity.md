# World population limits

September 15, 2026 audit found a missing limit: shared Tower admission used one
unbounded `Registry.tower`, while native peer reservations allowed all twenty
membership slots. Strikes already had a three-player queue and admission limit.

## Evidence and policy

| World | Population policy | Evidence |
| --- | ---: | --- |
| Tower | 16 | D1 manifest `maxPlayers=16`, joined to the PS3 Activity-node index |
| Reef / Vestian Outpost | 9 | D1 manifest `maxPlayers=9`, joined to PS3 nodes; [Destinypedia](https://www.destinypedia.com/Vestian_Outpost) also lists 9 |
| Public patrol bubbles | 9 | Conservative common patrol policy; TTK's public Dreadnaught Court of Oryx explicitly supports nine participants in [coverage of Bungie's September 2015 demonstration](https://www.playstationtrophies.org/news/news-17142-destiny-the-taken-king-court-of-oryx-details-shared-on-live-stream.html) |
| Unknown public world | 16 | User-requested fallback ceiling |
| Matched strike fireteam | 3 | Existing native strike admission and matchmaking; D1 manifest `maxPlayers=3` |

The patrol value is **not a decoded per-bubble package field** or proof that
every historical patrol region used the same population policy. It is separate
from the manifest's patrol `maxPlayers=3`, which describes fireteam size.
The public bubble may contain several fireteams. Do not use that field to cap
the total public population at three.

The package investigation joined 337 of 338 PS3 Activity nodes from tag
`0x80a60d9f` / reference `0x80801915` to `DestinyActivityDefinition`. The index
and relative-pointer layout are documented in `director-unlock-tables.md`.
Representative Tower, Reef, patrol and strike rows plus input hashes are saved
in [activity-limits.json](../captures/ps3/analysis/20260915-world-capacity/activity-limits.json).
Inspecting the first 128 bytes of those resolved nodes did not identify a
consistent direct `maxPlayers` word; no new package-field layout is claimed.
The capacity values above come from the manifest join and public references.

## Enforced paths and current scope

`tower_instance.go` now uses an ordered pool of Tower instances. Under the
registry lock, a new Director admission picks the oldest joinable room with
space or creates a room with the arriving player as its world host. The host
counts toward the limit. Admissions reserve space before P2P negotiation and
before an activity stream loads. Repeated discovery requests retain the same
room even if it has since filled up. A retired/unavailable world is not offered.
There is no population balancing.

`tower_shared_state.go` applies the same 16-player limit to native reservations
and guest slot admission. Reservation batches are atomic and duplicate
identities consume one slot. Twenty-entry wire arrays retain their native
layout; they do not define gameplay capacity.

Guest departure removes its Director membership, but a connected guest's
native slot continues counting until the host's C0d release clears it. This
preserves native reservation-cache teardown and avoids advertising recently
departed slots prematurely. Host migration preserves its room; retiring a room
removes only that room from the pool. Other worlds are unaffected. Existing
metrics count world pointers and therefore distinguish the overflow rooms.

Tower is currently the only public cross-account matchmaking pool. Experimental
Devils' Lair admission is bounded to its three-player strike group, including
the group's public Rocketyard stream. Other patrol, Reef, story and legacy
destination launches remain account-isolated; their parallel world streams
represent one player, not additional population. They consequently cannot
exceed the world ceiling today. The Reef/patrol policies are recorded in
`worldPlayerLimit` for future shared admission; this change does **not** claim
to enable nine-player public matchmaking in those destinations.

## Verification

`world_capacity_test.go` exercises the real Tower Director admission method:

- 33 players create rooms of 16, 16 and 1, with each guest receiving the correct
  host advertisement and retries preserving room membership.
- 81 concurrent admissions create six bounded rooms.
- Departures reuse the oldest available room; retiring one world and late
  disconnect callbacks do not retire another.
- Pending native releases count even alongside new, not-yet-connected Director
  admissions.
- Native reservations reject a seventeenth player, handle duplicates at
  capacity, reject oversized batches atomically and protect migrated host slots.

These are protocol-handler and race-detector tests, not a sixteen-emulator
live population trial. Existing Tower migration, disconnect and keepalive tests
are retained.
