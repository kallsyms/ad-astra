# The Dark Within: paired Darkness recovery survey

This is a bounded visual-driver task, not a measured reverse route or a mission
completion route. The supervisor controls the other client and supplies the
current case through the steering file. Follow that case only. Use screenshots
and the exposed bounded controller actions; no shell, files, memory writes or
synthetic mission reports. Keep one conversation for this emulator session and
resume its thread after interruptions.

The supervisor forms the pair through the native Tower Game roster before
launching this task. For these two non-friend RPCN accounts, the intended
leader must set **Fireteam Privacy → Public** in the native roster first:
Friends Only leaves the peer's Join Fireteam action disabled. Select the
leader's actual Game row, confirm Join Fireteam, verify both fireteam members,
then use the leader's normal group return to Orbit. Account labels do not
establish the leader or logical slot; verify the new admission. This privacy
setting is a native setup prerequisite, not a server restriction bypass.

Admit the first client to actual Tower Current24 before the second client
selects Tower. Simultaneous arrivals have repeatedly shown only self in the
native Game roster, despite shared server membership. One ordinary sequential
Tower reentry restored the peer row in the paired trials. This is the preferred
setup order; the cause of that native presentation behavior is not established.

The prepared character can show two destination-reveal notifications in Orbit:
Venus, then Mars. Dismiss each visible notification before moving to Set
Destination. The paired24 retry initially treated the second notification as a
settled Orbit screen, which made a timing-only cursor sequence miss its target.
This was a UI-state mismatch, not evidence of changed cursor geometry.

On the peer menu, verify that **Join Fireteam** itself is highlighted before
pressing Cross, then verify the **Joining a New Fireteam** confirmation. Invite
to Fireteam opens a separate native RPCN overlay; it is not an intermediate
Join screen. The paired24 mistaken Invite selection was followed by a guest
disconnect and failed front-end reconnect, preserved separately from gameplay.

For the established group Tower-to-Orbit flow, the actual native leader opens
Ghost Nav Mode with Select, waits for that mode to settle, then holds Triangle
for **eight seconds**. The accepted recipe is recorded in
`progress_logs/2026-10-16-fireteam-native-repair.md` (candidate9 group Orbit).
Do not substitute a generic three-second hold. Verify both ships and the
guest's Waiting for Fireteam Leader state before selecting the mission.
After closing a roster/menu, verify the visible Nav Mode and Go to Orbit action
before the hold; an immediate Select during the menu fade did not enter that
mode in paired24.

The bounded setup recipes use the existing script parser, with a screenshot
review between stages:

| Starting state | Recipe or action | Required next gate |
| --- | --- | --- |
| Visible Venus reveal, Mars still queued | [paired_orbit_reveals_open_director_headless.d1script](../paired_orbit_reveals_open_director_headless.d1script) | Settled Solar System with centered cursor |
| Settled Tower Roster, centered cursor, self first and target leader second in Game | [paired_tower_game_peer_join_hover_headless.d1script](../paired_tower_game_peer_join_hover_headless.d1script) | Join Fireteam highlighted; then separate actual Joining a New Fireteam confirmation |
| Both actual fireteam rosters verified | Close menu; wait1second; Select0.2seconds; wait2seconds | Visible Nav Mode / Go to Orbit on the actual leader |
| Visible leader Nav Mode | Triangle8seconds | Both ships; guest Waiting for Fireteam Leader |
| Settled Solar System, centered cursor | [paired_solar_dark_within_hover_headless.d1script](../paired_solar_dark_within_hover_headless.d1script) | The Dark Within / Level3 / Easy tooltip before Cross |
| Selected activity launch panel, cursor centered | Left stick x=1,y=0.45 for1.35seconds | Launch visibly highlighted before Cross |

These batches consolidate observed inputs; their individual end gates remain
mandatory, and parser-only validation is not a new native pass. Do not run a
batch from a different starting screen or repeat it unchanged after a failed
gate. Capture with `rpcs3ctl.py screenshot <new-path> --full-screen` on the
dedicated Linux display; supply `--full-screen` to YAML `flow` as well.

At a settled Orbit with a centered cursor, the measured Set Destination stroke
is left stick x=-1,y=0.45 for1.35seconds. Inspect the highlight before Cross if
the cursor was retained from another screen. For the Public privacy menu, the
paired24 successful modal selection was x=-1,y=-0.45 for0.55seconds from its
centered cursor, followed by Cross; verify the resulting Public label. Opening
Roster from a settled world used Start, wait1second, L1, wait0.2seconds, L1,
wait0.5seconds. An immediate shoulder input during the initial menu fade can be
ignored.

The supervisor may first replay the qualified
[Steppes-to-Ghost route](dark_within_graphics_check.json). Its forward56→48→64
travel and closed-Ghost floor are measured. Reverse64→48 remains unqualified:
explore visible corridors and ordinary doorway movement, never assume a reverse
teleport floor. Existing corridor and first-room descriptions are navigation
hints, not proof that a straight line is traversable.

Before any first-room relocation, verify that actual Ghost interaction opens
the physical door and that ordinary movement can pass through it. A supported
landing beyond a closed door does not establish encounter admission. Stop if
the Ghost keeps scanning without opening the door.

For a requested death, stop attacking and allow real enemy damage. Stop and
report Guardian Down; never select another activity or claim resurrection from
rendering alone. For a surviving-peer case, stay in the lower Hive rooms, attack
only a visible early Thrall or designated nonterminal enemy when requested,
and stop after the requested small amount of progress. Do not pursue or kill
the final Wizard, clear the whole encounter, use a super or spend rewards.

For a teammate revive, locate the actual owned teammate's visible revive marker
and approach through visible floor. Hold Square only when the revive prompt is
present. After any resurrection, use short movement and report the observed
position/HUD; the supervisor separately verifies native reports and mission
state. An off icon or a driver's done response is not recovery evidence.

Use movement probes no longer than4seconds and camera holds no longer than
0.4seconds. After two blocked probes, turn and inspect another opening. R1 fires,
L1 aims, Square reloads or performs a prompted interaction, Cross jumps, and R2
melees. Release between attacks. Do not open menus or leave the activity unless
the supervisor explicitly assigns that action. Stop on disconnect, loading,
or an unreadable repeated obstruction, and preserve concise route breadcrumbs.
