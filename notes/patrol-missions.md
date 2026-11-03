# Patrol beacon missions

Beacon missions are separate from free-roam admission and ambient encounters.
The July 30 hardware capture contains a complete Cosmodrome VIP patrol:
`captures/ps3/traffic/20260730-222358/LOG`, with its decrypted BAP export,
primary connection 10. Acceptance is world connection 11 client frame 19776;
completion is primary server frame 26240. Interaction delivery and objective
ownership therefore cross selected-account streams.

## Authored and native layout

The primary scenario owns `patrol_terminal*._terminal` family 4 controllers.
These are distinct from ambient `patrol_beacons[]` object controllers. The
package exporter `tools/package_patrol_terminals.py` recovers 57 terminals across
the four original patrol planets (15 in the Cosmodrome). Their config class 8080092e stores an interaction
token at descriptor+0x34 and placements at +0x44. Tokens and object positions
match the hardware acceptance independently of runtime keys.

Terminal authority contains dynamic arguments 80802140 (filter), 80802ba1
(Patrol interaction state), and 8080279a (object fields). Native 80802ba1 has a
boolean, sensor reference, biased 5-bit enum, hash, signed 32-bit value and two
floats.
The boolean changes with offer availability. A scoped isolated contrast at an
unused Steppes terminal verifies that Available hides and restores its nearby
marker and distance label. **Get Mission** stays visible throughout; acceptance
was not exercised. The same-value control, complete original-wire restoration
and fixed player/source brackets are recorded in
[the Available result](../progress_logs/2026-10-26-visual-semantics/actors/patrol-available-result004.json).
This does not establish interaction-enable semantics or used-terminal rearming.
Other members retain native-offset unknown names until their consumers are understood. The signed 32-bit value varies
between offered terminals; its retail category mapping is unresolved.

Event 2805 uses native 80802f35: incident header, player identity, authored
interaction token, object position and one unresolved word. The position is
not a player-location report; the captured interaction origin is 0.2 units above
the authored terminal origin. Ownership requires both subject and player
identities to match the admitted character.

The primary `cosmo_patrol_controller._meta_objective` is registry 0ec11855,
family 32 slot 12. Phase 3 advertises six waypoint markers. Accepting a mission
clears those markers, blocks other offers, and activates the mission-specific
player objective. Retail then disables the terminal controllers. Re-enabling
through the shared object lifecycle advances their generation, which is needed
to rearm a used interaction; changing availability alone is insufficient. The captured VIP objective is slot 61; its dedicated Breach
squads are distinct from ambient squads. A terminal kill increments progress;
phase 4 displays completion, followed by phase 0/reset and restored offers.

## Implemented policy and limits

The shared lifecycle now serves three authored missions on each original patrol
planet. Package-localized title hashes were checked independently of the web
lists; the client supplies the retail objective text.

| Destination | Combat | Scan assignment | Scan assignment |
| --- | --- | --- | --- |
| Cosmodrome | Cosmodrome Cordon | Verbal Space Program (Steppes) | History of Flight (Mothyards) |
| Moon | Surface Sanction | The Accelerator (Archer's Line) | Will it Blow? (Archer's Line) |
| Venus | Gonna Need More Bullets | Backup Power (Shattered Coast) | Kilowatt Hours (Shattered Coast) |
| Mars | Don't Stop Until They Drop | Caballistic (Barrens) | I Don't Get It (Barrens) |

`content/patrol_missions.json` contains 57 authored beacons and the objective,
Ghost object/filter, navigation, interaction-token and placement bindings.
`tools/package_patrol_missions.py` exports them from registered game packages.
The three terminal indices distribute these missions deterministically, giving
all three choices in each planet's starting zone. This is local offer policy,
not a recovered retail lottery. The Reef is a social destination.

Combat uses a local ten-kill goal. Scans activate the common authored Ghost
object and its interaction filter, advertise the authored target, and require
an owned event2805 matching its token/location while the authored object is
active. These primary Patrol objects do not emit the object C06 observed for
world-stream story scans. Merely reaching the waypoint or reporting a kill cannot
complete a scan. Analysis then takes a local ten seconds. Cancellation disables
the scan object and removes its objective and interaction authorization. The
four-second completion display remains local policy.

Publication uses retained typed authority and shared ordered retries. The
ordinary Patrol award is 10 Vanguard reputation, backed by durable activity
receipts and the existing progression projection. Retail XP/scaling and bonus
rewards are not reconstructed. Active missions survive transport replacement
and zone travel within their launch, but are not durable restart checkpoints.

Fireteam synchronization is not implemented. Each character has a separate
`activityInstance`; its four sockets are that character's scenario/world
streams, not fireteam members. Acceptance, scan timers, kill counters,
abandonment, publications and completion rewards are scoped to that instance.
There is no fireteam-wide patrol owner or cross-counting path. The ownership
check on incoming kills should remain: an authenticated member's valid event
must advance a shared mission, rather than accepting arbitrary foreign reports
on another character's stream. Generated Patrol peer admission also remains
account-isolated. The October 6 two-client trial stopped earlier at a shared
Tower reservation rejection and provides no in-game shared-patrol proof. See
`progress_logs/2026-10-06-patrol-fireteam.md`.

The prior assisted Cosmodrome Cordon trial completed ten real kills across
Steppes/Mothyards, displayed Mission Complete and +10 Vanguard, persisted one
award and accepted a new mission at 0%.

The expanded catalog's Cosmodrome Verbal Space Program scan passed native
Ghost interaction, Mission Complete/+10 Vanguard, beacon reuse and abandonment
with exactly one persistent award. Travel used guarded measured relocation;
no health or super assist was used in that final trial. All 12 definitions and
57 beacons passed package/serializer checks; the other assignments have not each
been completed in-game. See
[the scan proof](../captures/rpcs3/analysis/20261005-patrol-diversity/native-c.json).
VIP target spawning, surveys, enemy-drop collection, races,
retail offer rotation and additional destinations remain unreconstructed.

NavMode abandonment uses event 121: the shared incident header followed by the
primary scenario service token. The client reports it on the world stream.
The server checks character, scenario and serial ownership, clears the objective
and restores offers without a reward. Native schemas 80800587 and 80800735 both
fit this 163-bit layout; their event binding remains unresolved.
The initial beacon-lifecycle RPCS3 trial accepted and abandoned twice at the same Steppes beacon,
with generations 1 → 2 → 3 and no additional reward. Compact native evidence is
under `captures/rpcs3/analysis/20261005-patrol/`.

Historical destination lists aid navigation, not protocol inference:
[Cosmodrome](https://www.destinygamewiki.com/wiki/Patrol_Cosmodrome_Missions),
[Moon](https://www.destinygamewiki.com/wiki/Patrol_The_Moon_Missions),
[Venus](https://www.destinygamewiki.com/wiki/Patrol_Venus_Missions),
[Mars](https://www.destinygamewiki.com/wiki/Patrol_the_Buried_City_Missions).

Examples from those historical lists (these are objective locations, not a
fixed assignment to a particular beacon):

| Destination | General combat | Location-specific example |
| --- | --- | --- |
| Cosmodrome | Sweep and Clear | Fight the Good Fight: Vandal target in the Breach |
| Moon | Surface Sanction | Bury the Wizard: Wizard target in the Gatehouse |
| Venus | Shoot To Kill | A Fallen Bird: ship scan in Ishtar Commons |
| Mars | That Has To Hurt | Caballistic: munitions analysis in the Barrens |

See `progress_logs/2026-10-05-patrol-missions.md` for reverse-engineering
provenance, capture frame references, and live validation results.
