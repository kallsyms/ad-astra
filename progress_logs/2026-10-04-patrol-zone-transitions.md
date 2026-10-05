# October 4 Patrol zone-transition validation

Starting revision: `b7e0ac91937b620cf9dc118b78f198ce8dd054b6`.
The previous gameplay acceptance covered arrival/movement/departure on all four
planets, not inter-zone travel. This follow-up exercises actual resident-zone
changes and separates them from target preloads.

## Initial-state model

`destinationPackageScene` selects a normalized authored scene by map bubble and
state-array index. `encodeSensorInitial` sets the native constructor-reset bit
and adds only explicit typed authority. It leaves host observations absent.
This is generic initialization without a per-zone capture, not a synthesized
zero-filled body. The embedded public catalogs contain 22 Cosmodrome, 13 Moon,
27 Venus and 29 Mars slices. Authored presence is distinct from gameplay
activation: `newPublicScene` supplies retained bounded ambient populations,
objects, filters, sequences and monitors, while mission controllers own mission
policy. Existing authority wins on refresh/re-entry.

## Trial setup

Dedicated existing Docker containers on a3950x; disposable copy of the offline
`generated-destination:titan-light8` fixture (level40/light8), `-seed none`.
Custom RPCS3 `0.0.42-1-8c36f4a6`, LLVM PPU/SPU. EBOOT provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No enemy, progression or sensor mutations. Known Earth travel uses guarded
measured player relocation followed by ordinary controller boundary crossings.
Other routes are explored with the screenshot/controller Luna fast/low driver.

Server SHA256:
`8e75a09086c1ec0694be8ab32aa80ed9dbfa28b63d5d9675384da637a7f891f0`.
All495 tracked non-test server/shared-source/module files match the previously
built and tested remote source exactly. Bulk trial data stays ignored under
`.d1/runlogs/patrol-transitions-20261004`.

Validation is in progress; no new transition pass is claimed yet.

## Earth outward traversal

Observed primary Current56 frame261 -> Current48 frame549 -> Current88 frame943.
The generated target auxiliary streams also report these resident zones. The
measured route completed in107.8seconds with a30-second Shore dwell. Screenshots
show playable world/weapon HUD and rendered terrain. The first short crossing
input leaves the actor at its measured relocation point, so this leg is
assisted relocation acceptance, not a controller-only travel claim.

The shared `verify_mothyards_handoff.analyze` checks pass for both outward
crossings: three Current references, exact live release/claim masks, purge
reply/epoch, scene records and monotonic stream sequences. The older dedicated
`verify_shore_handoff` additionally assumes Restoration's slot6 owner restoration
and fails that activity-specific assertion on Patrol. Patrol publishes a primary
scene; the shared checker was run with primary scene publication required.
This does not justify weakening the older Restoration check.

Earth return exploration was stopped after364.9seconds/26visual decisions to
prioritize the remaining planets. It remained at Current88 without a transition
error (native stage36/latch-1), but the driver did not find the canyon return.
Its camera-direction mistake and subsequent terrain search are navigation
limitations, not return-crossing acceptance. No Earth round trip is claimed.
The same Luna conversation is retained for subsequent destinations in this game
session; no concurrent controllers are used.

Moon initially walked into the exterior map edge and died; ordinary Square
respawn restored the playable actor. The same Luna conversation resumed. A later
slice16 preload was withdrawn while the route circled a fence behind the
industrial complex. Neither counts as a crossing. A historical D1 navigation
map was consulted to correct the approach: [Archer's Line map in the Ether Chest
guide](https://www.reddit.com/r/DestinyTheGame/comments/36349w/guide_ether_chests_locations_found/).
This is a navigation reference, not protocol or safe-teleport evidence.

A one-off Go catalog sweep admitted an owned public world for each Patrol,
selected each authored slice as owned Current, generated initialization and
refreshes, and decoded their sensor records. All91 slices passed:
Cosmodrome22/1797records, Moon13/1065, Venus27/1443, Mars29/1509.
The temporary test was removed afterward. Output:
`captures/rpcs3/analysis/20261004-patrol-transitions/catalog-sweep.txt`.
This checks the generation path over authored content; it does not substitute
for native loading, active gameplay policy or visual transition acceptance.

Moon navigation addendum: a second southward exploration reached a Turn Back
volume and died without leaving Current8. Normal respawn again recovered.
The supervisor then followed the road under the broken accelerator using
bounded controller input, reaching approximately(-190,-468,10), with a clear
guardrail-marked roadway curving northeast. Earlier compass/map projections
were wrong and are not safe-route evidence. Requested48/hash527029127 persisted
on this approach; the new driver segment starts here. All player relocations
used measured points inside Current8; no destination or sensor state was forced.

## Moon round trip

Archer’s Line8 -> Anchor of Light48 -> Archer’s Line8 completed through
ordinary controller travel across both boundaries. Outward primary frame11432;
return frame13167 (auxiliary return frames13169/13171). Both location titles
were visually observed, with playable weapon HUD and movement after entry.
Outward release/claim/purge, scene publication and sequence checks all pass.
The return reuses the retained source host: primary5 and host6 publish scenes
and all3 report Current8; there is no new source7 claim or source7 scene.
The first-entry checker consequently does not establish return mask acceptance;
do not label its failed first-entry assumptions a full return-wire pass.
Native stage36/latch-1 and continued controller movement establish live return.
Compact evidence: `captures/rpcs3/analysis/20261004-patrol-transitions/moon.json`.

Luna’s resumed controller conversation later failed with `list_turns is not
supported yet`; the supervisor completed the route with the same bounded
controller tools. Local disk exhaustion interrupted a screenshot save and the
local mirror only. Regenerable Go build cache was cleared (one protected entry
remained); remote trace stayed intact, and the mirror was restored from it with
verified prefix before analysis. No server code change was required.

## Venus exploration (in progress)

The Patrol arrival HUD names The Shattered Coast while Current160 is owned;
this corrects the earlier Headlands label, without assuming a one-to-one mapping
between HUD geography and authored scene indices. Several streets and enclosed
courtyards were explored without a requested neighboring scene. Closed building
alcoves are not failed server handoffs. Three combat deaths recovered with the
ordinary respawn button. The first two occurred without assistance; a bounded
refresh-only helper did not prevent the third. The existing guarded combined
100x player vitality/refresh helper was then enabled, journaling under the trial
client volume. No enemy health, progression, sensors or scene identity was written.
Player relocation was limited to a measured arrival point inside Current160;
subsequent exploration used ordinary controller movement.

A [historical navigation guide](https://www.gosunoob.com/destiny/golden-chests-locations-guide/)
identifies the Academy route as a hole into a tunnel near the coast. This is a
navigation clue only, not protocol evidence or a safe relocation coordinate.

## Venus entry confirmed

The successful route follows the coast south past the winged statue, then turns
inland east at approximately(-645,-229,15), climbs the broad stairs through the
open entrance at(-599,-241,19), drops through the lobby floor near(-572,-236,16),
and follows the pipe tunnel north. Ordinary controller movement from
(-545,-180,11) northeast entered Ishtar Academy64 from Shattered Coast160 at
primary8 frame21692 / auxiliary9 frame21695, time1791178117.873. The native
Ishtar Academy title was observed. Further eastward movement reached
(-521,-171,11); stage36/latch-1 remained healthy55seconds after entry.

This is a two-connection transition retaining auxiliary9. Both Current64/hash
2082813518 references, live release/claim/purge masks, subsequent scene
publication and monotonic sequences pass. The first-public-entry checker’s
three-distinct-connections assumption fails and is retained explicitly in
`captures/rpcs3/analysis/20261004-patrol-transitions/venus.json`; it is not a
server handoff failure. No Venus return crossing was attempted.

The600second combined player assistance expired normally before entry;100x
limits remained for that player lifetime. The character returned through normal
NavMode to Orbit afterward. Bulk screenshots and write journals stay ignored.
The earlier supposed entrances were closed doors, and the early Requested24
probe was not the Academy route. The actual Academy preload was64.

## Mars entry confirmed and trial closed

Barrens144 -> The Hollows48 completed through ordinary controller movement.
Primary10 changed at frame28273 / time1791180830.404434, source11 at frame28283,
and target12 at frame28275, all with destination hash4148533945. The native
The Hollows title was observed. Subsequent movement advanced from
(667.234,-752.740,-62.087) to (673.575,-770.064,-59.628). The native sample
52 seconds after entry remained running at stage36, latch-1, with no latched
errors. The shared first-entry checker passes every check: all three Current
references, live release/claim masks, purge reply/epoch, generated scene records,
and monotonic sequences on all three streams. Compact evidence:
`captures/rpcs3/analysis/20261004-patrol-transitions/mars.json`.

Navigation consumed most of this trial. The western Cabal bunker, another closed
door northwest of the valley, and the outer dunes were unsuccessful detours;
none established a server transition failure. The successful path approached
the ruined building on the city side at approximately (624,-652,-21), entered
southwest, and followed its descending passage south, west, south, then east.
The final approach at (651.323,-733.625,-61.497), facing yaw5.406674, crossed
into48 with eight seconds of forward controller movement. The measured point
and crossing are recorded in `tools/input_examples/routes/mars_patrol_hollows_entry.json`;
the complete relocation shortcut has not been replayed separately.

Mars used one guarded relocation to an already measured valley point inside
Current144 after reaching the outer dunes. No health assistance was active;
the Venus vitality limits reset to normal65/85 on the Mars activity load.
No enemy, progression, sensor or zone identity was written. No Mars return
crossing was attempted. Historical navigation images from the guide linked
above helped identify the buried building; they were not protocol evidence.

No production source change was needed. This run establishes bounded live
crossings on all four planets plus a Moon round trip, and a static initialization
and refresh sweep of all91 authored Patrol slices. It does not establish every
boundary, full ambient combat policy, or complete retail event scheduling.

The owned RPCS3 process, both trial containers and the trace mirror were stopped.
No vitality/super or visual-driving helper remained active. The original server
binary, server start script, client configuration and client launch script were
restored with SHA256 verification against the preflight backups. The containers
were originally stopped and remain stopped. Bulk screenshots, raw traces,
disposable DB and assistance journals remain ignored; only compact non-secret
evidence and measured routes are tracked.
