# The World's Grave completion and routing retrospective — October 11, 2026

Normal mission 173 reached actual Ghost deployment, all required defense
cohorts, automatic completion, once-only applicable rewards, Results and Orbit.
The [final native packet](../captures/rpcs3/analysis/20261011-worlds-grave-native-completion/receipt.json)
pins revision 6433, 19 kills, 2 deaths, 0 precision and 8 primary kills, with
pending zero. Independent final review is pending. The mission used the existing
unlocked level 40 Titan, light 284, on a3950x/network108. This is an assisted
chain with reviewed earned continuations and original-input replay; it is not
an uninterrupted retail difficulty run.

The most useful implementation decision was keeping the key producer separate
from Kranox's death. Source F35:9 is private primary authority, and its native
sentinel fallback emits a scoped callback without a physical key entity. The
public world reporting path correctly refused it. Actual primary frame 1937
arrived before Kranox's terminal report and established the missing service
boundary. The narrow shared primary handler was then tested through real
C03, heartbeat, Current and Ready-only → Started handlers. Replaying the original
complete inputs reproduced the old key-false checkpoint, then derived key-earned
state while preserving stats and 46 unrelated tables. No repeated Kranox kill or
assigned key state was needed. A command with the same identifier but different
body could not borrow an old acknowledgement; the two new route effects stayed
pending until fresh admission and normal delivery.

Typed source checks also prevented an unsupported gate command. The console
cage's component is Basic, while the two earned route/intro gates are
DeviceGroup components. Removing only the cage motion command preserved its
authored enabled state. The source review exercised every declared constructor,
private/public service scope and cold earned reentry. This should precede the
first native launch on future missions: names, zero arguments and a placement
origin do not establish a motion consumer or passable collider.

Routing consumed too much time after the legitimate key was earned. The exact
40 → 88 connection and all 30 resident spawns narrowed the exit region, but
three nearby authored spawns could not bypass a local column. Source vectors
were not ordered waypoints. A gold-arch retail match led into the wrong broad
chamber and was explicitly withdrawn. Repeated south-first contact, tiny
right-stick turns and north-ramp retracing collected little new information.
The driver also treated screen right as east after turning the camera south.
These were control and route-selection mistakes, not evidence of a mission gate
or missing bubble.

The successful route used the reverse side of the already supported approach:
north around the column, east, south, east into the rocky passage, south at the
farther east corner, then west through the southern doorway. Two ordinary
west-forward segments reached actual Grave Current 88. The
[measured JSON route](../tools/input_examples/routes/worlds_grave_circle_to_grave.json)
retains six supported Current 40 points and the ordinary final crossing.
Its complete guarded replay has not run. The earlier collision-face candidate
remains unjoined to the measured contact; later successful travel does not
validate that hypothesis. An authored connection spawn can face back into the
previous room. Inspect both the measured view and the continuous retail travel
before turning a source bearing into a path.

The console lesson was similarly concrete. One source-owned row 848 write
returned and then refused the original settlement guard. No retry followed.
Separate fullphysics established the natural floor at a different Z. Near the
real console, shorter Square holds under attack were unconfirmed; a closer
ordinary approach followed by a four-second hold visibly deployed Ghost and
started defense. Optional residents never became a prerequisite. All three
required waves subsequently exhausted their actual generation-one quotas:
[1,1,1], [2,1], then separate [1] and [1]. The last Knight's real rifle kill
completed the mission automatically. A named finish object or a prompt enabled
by policy was not used to invent another interaction.

A genuine Acolyte death occurred during wave two. The old-owner health restore
refused before creating a write journal; the first attack request after death
also refused before effects. Ordinary Square respawn produced a new owner with
baseline 65/65/85/85, so all player/component/physics guards were reacquired.
The return to the independently measured console floor passed original guards.
The new owner's bounded combined assistance stopped before the last kill;
original health restoration and independent baseline readback succeeded. The
Wizard aim helper stopped when its target lifecycle changed after the real
attack, and was not retried against that dead target. Actual native terminals
and quota consumption, rather than helper success status, establish combat.

The six-hour original inactivity helper remained applied during gameplay and
auto-ended on Orbit stage change, restoring 900000 ms. Three independent reads
through its original same-instance configuration guard passed. The normal
stage-36 probe correctly refused after Orbit; no input-clock age is claimed
from clock-ready zero. The resumed visual driver's 500-second limit initially
ended without input because that budget is cumulative from the original session
start. Increasing the cumulative budget preserved the same conversation; it
was not a gameplay stall. Future sessions should set a bounded budget covering
the whole session and track actual assist deadlines from the applied journal.

One mission award added 2,000 to slots 3 and 5. The separately owned raw `98c3`
objective, selector 886, advanced from zero to one and revision 1 to 2; history
slot 57 changed from 1 to 3. No item quantity, absent quest, successor or NPC
advance was inferred. The consistent 49-table backup preserves the original
1,735 events and receipts, other instances and prior Dark Beyond earnings.
Results showed 19 kills, 0 precision kills and 2 deaths; a four-second Triangle
hold returned to settled Orbit. No helper writers
remain; the compiled client/profile and strict server are intentionally retained.
No enemy preconditioning was used in 173.

For Sword 175, the next source checks are the exact normal alias and its own
initializer/phase chain, actual sword spawn and pickup distinct from encounter
credit, reporting versus authority service, relic lifetime after death/drop or
replacement, normal whole-write retry and cold reentry, required persistent
gates, and the source/retail final trigger. Reuse the existing shared primitives
and real handler fixture path; do not carry 173's callback, phase, gate or weapon
assumptions into the new mission.

### October 11 — independent closure

The [independent final review](../captures/rpcs3/analysis/20261011-worlds-grave-native-completion/independent-review.json)
(`4aca37f3ae6368df6e4d841ba2ef3f1cd3823aa613769b95cf0bea9c4c54eaf6`)
accepts the complete native schemas, actual owned Ghost hold, four current
cohorts, all 49 database tables and preserved prior history, once-only mission
and owned quest awards, Results and Orbit, and guarded health and inactivity
restoration. The source-spawn write refusal remains separate from natural
support and the later fresh-lifetime return. No additional gameplay occurred
for this review, and the healthy Orbit session remains available for Sword 175.
