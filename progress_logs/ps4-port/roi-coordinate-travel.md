# Orbis same-map coordinate travel, build 56578

In a disposable normal Wretched Eye on Forgotten Pass (Current 24), the Hunter
walked to a floor point at (90.750702, 443.652069, −0.851728). The installed
map 817da445 references spawn table 817da456. All nine consecutive rows had a
unique exact match in the client. A one-shot change to the three XYZ fields of
group a3c482dc, followed by the ordinary same-slice load, inserted a new player
body at (90.750702, 443.652069, −0.841728). Ready and Goal idle returned.
Frames 779 and 787 showed withdrawal and re-entry, and frame 782 carried the
client purge. Both ends of the 1.46-second trip reported the same activity
instance, objective `approach` and revision 300. Full placement readback after
restoration matched the original table. The Hunter subsequently walked and
fired. A later read-only position sample was (89.883873, 442.679077, −0.608832).

A second admission to travel remained unavailable on that live session after
the first landing. The server reported Current 24, Goal idle and no pending
load but offered no groups. The first hop establishes physical arbitrary
placement. It leaves repeated admission and downstream objective verification
open. The original isolated trial on a7950x is
`d1-ps4-wretched-nvidia-20261202/coordinate-travel.wc6dkK`. The
`hop-a3-b.jsonl` journal covers preparation through restoration. The packaged
helper independently found the same table at 0x3857e1fd0 on the same live
client. That address is specific to this session.

[Static spawn source](roi-strike-route-preflight.json) ·
[Reusable helper](../../tools/ps4/coordinate_travel.py) ·
[Original named-group loads](roi-authored-travel-lab.md)

On a separate Director admission the packaged tool also placed the Hunter at
(86.668541, 447.151062, −0.854949) for a requested Z of −0.864949. The player
walked to (85.612892, 447.772766, −0.722579) and fired. A third admission
completed a physical round trip between that floor and the initial insertion.
The pre-fix server still lost the new map observation on that trip.

The native withdrawal has two independent variations. First, a client C20
abdication causes the server to publish a membership with ordinal −1 while
the old map index and hash still identify the departing scene. Second, C15 can
advertise the destination and withdraw Current on different frames. The
Wretched Eye trace `coordinate-diag2-traces/connection-001.bap.jsonl` shows
the target at frame 274, withdrawal with omitted Requested at 278, and the
new Current at 293. A whole-written load, the exact source's entity release,
the destination advertisement after that write, the purge acknowledgement and
arrival together identify a new player-manager observation. The lab regression
also exercises an absent advertisement, a superseding one and a pre-write
advertisement.

The corrected server produced four consecutive native readmissions in one
Wretched Eye activity. Each produced a fresh player body, all candidate
placements were restored, and all landings matched requested XY exactly and
settled 1 cm above the measured Z.

| Hop | Distance | Time from prepared journal to landing | Fresh map observation |
| --- | ---: | ---: | ---: |
| Insertion to walked floor | 9.86 m | 2.76 s | 2 |
| Return to insertion | 9.86 m | 3.52 s | 3 |
| Insertion to the bridge combat area | 85.01 m | 1.38 s | 4 |
| After combat and ordinary respawn, return using the current group | 4.49 m | 1.39 s | 5 |

The long-hop coordinates came from an [earlier native traversal](roi-strike-native-opening-play.json).
A Splicer Vandal killed the Hunter at the bridge; the HUD named the attacker
and its Shock Rifle. Ordinary Square respawned the Hunter. The last hop used
group a3c482dc both before and after travel, with an independently measured
destination different from the package placement. The activity remained in
`approach`. A same-scene hop thus also works when the server offers only the
currently selected group. This Wretched Eye trial exercised combat and death
after landing. It did not cross a strike objective boundary.

The [compact coordinate and timing receipts](roi-coordinate-travel.json) retain the journal hashes.
The trial journals are `sparse-out.jsonl`, `sparse-back.jsonl`,
`sparse-bridge-cluster.jsonl`, and `sparse-same-respawn-return.jsonl` in
the isolated directory above. The Guardian Down and respawn screenshots are
`trial/sparse-long-fight.png` and `trial/sparse-long-respawn.png`. No coordinate
travel socket is enabled in production builds.

The raid worker subsequently used the same helper during a legitimately earned
Foundry retreat in normal Wrath of the Machine. Its placement journal
`coordinate-r4-foundry-hop.jsonl` recorded 148.408 metres in 2.631 seconds,
with a new observation (2), restored placements, and an actual pose of
(537.955872, −271.874542, 35.447693). The target had Z 35.437695. This skipped
the recorded Foundry climb and left the normal approach to the load boundary
ahead of the player.

After rebinding the Titan's new body, an ordinary walk over the final six
metres produced Requested 192 at frame 725 and Current 192 at frame 762. The
next native Ready/Started and completed load advanced the raid to Nest (epoch
5, revision 10, no pending effects), preserving one kill and 13 deaths. This
is a real objective and map change after coordinate travel. The hop itself
left Foundry retreat intact.

In the Nest, the client acknowledged load group 7892b07e but physically
spawned at (813.038, −52.653, 72.990), exactly one centimetre above the
daff91c5 row in that same 817eb374 placement table. The helper reported the
miss and restored the table. Repeating the normal 7892b07e request with
`--fallback-group daff91c5` redirected both possible physical groups and
restored both. The Titan landed at (796, −154, 101.931114), one centimetre
above the target. Normal walking from that landing activated upper monitor
223 and advanced the raid to `nest-boss`, epoch 6, revision 17.
