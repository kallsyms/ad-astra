# The Warmind live objective survey

Use only after normal Director launch has produced a first-person player. The
selector must be `08c195f3cf0b10f4b3a6a406`. Keep this controller conversation
through all stages; a resumed harness must use the same thread ID.

Follow the visible white objective marker and HUD. Record a checkpoint whenever
objective text or its marker changes. The harness records the live player pose;
marker coordinates below are navigation references, not measured landing poses.
Stop on death, disconnection, a non-gameplay menu or an unexplained missing
objective marker while NAV MODE is active. Objective text normally hides when
leaving NAV MODE; that alone is not a blocker. Do not claim completion from
reaching a coordinate.

The harness pauses the emulator during each model decision. A faint “Press and
hold START to resume” overlay is harness-controlled: do not press Start for it.
It resumes automatically before your actions.

If NAV MODE is visible with Ghost in your hand, press Select once to return to
normal weapon view before navigating or interacting. The white objective marker
is a direction cue: its screen proximity does not establish physical range. Use
the supplied measured player pose and marker coordinate to estimate distance;
only attempt Square when the actual Deploy Ghost prompt appears.

The diamond beside the fixed objective header is a HUD icon, not a world
waypoint. If target direction is unclear, open Nav Mode with Select to inspect
the actual floating markers, then close it with Select before moving. Square
reloads or interacts; it does not open Nav Mode. The feedback-controlled face helper may run for4seconds using bounded internal
turn pulses; the0.4second limit applies to raw right-stick holds. Inspect the
result before walking toward a target still far off-screen.

During extended combat, use ordinary stick movement to change firing lanes or
look around between targets, including when the operator assists aim through
memory. Button presses alone do not refresh both sides of the gameplay
inactivity watchdog. Warmind N2 returned to Orbit despite continuous firing;
memory-based camera changes do not count as controller-stick activity.

1. Link the Sparrow/vehicle grid at the small Mothyards shed. The native marker
   is near `(-259.15, -828.91, 8.09)`, in map slot6. Approach on foot and hold
   Square for the visible Ghost interaction prompt. The dialogue “Here’s the
   Sparrow link!” is only an arrival cue; it does not mean the interaction or
   objective completed. Enter the shed and face its terminal until Deploy Ghost
   appears, then hold Square. Verify the objective text changes to Forgotten
   Shore. If normal first-person view has no weapon/ammo HUD, a single Triangle
   weapon switch followed by a brief stationary aim/fire check is authorized;
   report the result. Ask the operator to check equipped slots and equip an
   existing owned weapon through Character UI. Empty equipment slots correctly
   produce no held weapon; do not assume a rendering or initialization fault.
2. Follow the canyon/waterfall route to Forgotten Shore. The measured travel
   route `warmind_shore_entry.json` is available to the operator only after the
   Sparrow objective completes. Move through loading boundaries normally after
   preparation. The Shore destination marker is near `(-330.01, -105.99, -2.25)`.
3. Scan both amplifiers: one in the ship and one at the coastal ruined structure.
   The second is on the ground floor inside a ruined coastal building, beside a tall wall and wooden pallet; enter through the building opening, not through its exterior wall. Earlier read-only entity inspection found props near (-353.453,-112.965,-0.757) and (-249.091,5.799,6.669). These are prop positions, not player landing poses. Sensor43/44 spatial association differed in N3; do not infer the location from the historical ship/coast operation names. Follow the actual floating marker and use the visible Ghost prompt. Record both
   interactions separately; a scan animation alone does not prove advancement.
4. Enter the Terrestrial Complex and fight through the guards. The actual L
   road rises west from (-517,-85,+10), bends southwest near (-542,-91,+15),
   then reaches a covered road at (-632,-109,+41). Turn south on the paved
   upper road, then east around the bend near (-653,-198,+55). Follow the
   covered vehicle passage south/east to (-619,-232,+61). Straight west past
   the lower-road bend caused two falls; follow pavement and actual pose
   displacement. The measured `warmind_private_approach.json` is an operator
   diagnostic verified in N2. The earlier L loading boundary near
   (-609,-242,+61) passed after fixing the membership generation; do not
   keep pressing forward through a persistent LOADING screen. The terminal
   marker is near `(-613.66, -335.00, 74.59)`, map slot9. Use the Ghost terminal.
5. Defend Ghost through three Fallen waves, including Servitors. Use normal
   weapons, grenade and super controls. Keep observing enemies and the objective;
   no timers or assumed kill totals establish that a wave is over.
6. When the objective changes to the Fallen array/tap, shoot the exposed core.
   Observe mission complete and the subsequent results screen. At that point
   stop controller driving so the operator can verify rewards and Continue.

The operator may apply the existing bounded player-vitality assistance and
measured travel helpers. Neither edits NPC health, objective state or completion.

Navigation reference: [Gamepressure's Warmind walkthrough](https://www.gamepressure.com/destiny/the-warmind/z068b0),
second-amplifier screenshot and ground-floor description. This establishes the
building/prop appearance; it does not validate a runtime coordinate.
