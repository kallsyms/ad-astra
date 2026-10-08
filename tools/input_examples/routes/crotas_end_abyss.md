# Crota’s End: second lamp to exit plate

Begin at the measured second-lamp approach. Continue WEST to the third lamp
near(-84,-215,-964), then follow the lamps through the maze to the final plate
near(-11,-439,-929). These are landmarks, not teleport coordinates. Use ordinary
controller travel on visible solid ground. Record safe stationary approaches
with measured position and view. Stop at plate activation, death, disconnection,
or a failure needing server investigation.

From(-43,-219), the third lamp is WEST, not east. The lit objects east of this
position lead BACK toward earlier lamps. Face toward(-1,0) to inspect the route
west. The feedback-controlled `face` action can run for up to four seconds;
the short-pulse limit applies to open-loop right-stick actions, not `face`.
If the face receipt says reached=false, repeat the turn before walking.
Do not reinterpret screen-right as world east: calculate direction from pose.

The direct approach near(-70,-217) fell into a pit on a previous run. Survey
around its SOUTH edge on visible ground. Previously measured ground includes
(-65.98,-222.71,-964.32); this does not establish every point on a straight line
between it and the current position. Find a visible route around rocks and pits.
Never move into unseen ground or assume a dark region is solid.

After the FIFTH lamp, the southward path contains a pit. The previous route
from (-150.5,-306.8,-961.3) toward south fell to (-147.6,-312.7,-970.4).
That point is not a safe western rim. Survey farther around the hole on
clearly visible ground; do not repeat that crossing. If the image is black,
look down or bring out Ghost to inspect it, and clear nearby attackers with
a charged super. Do not use a movement "probe" into unseen ground. When a
lamp is still active, let darkness clear to zero before attempting a jump.

Keep the ground visible. Negative camera pitch with forward.z positive means
the view points UP, often from damage flinch. Right-stick positive Y looks down.
Use short bounded turns; use two-to-four-second movement when the next stretch
of ground is visible. At a corner or pit, shorten movement and survey again.

Thrall replenish. Keep travelling; do not wait to clear the entire area. Shoot
or melee visible blockers while moving through a safe gap. R1 fires, R2 melees,
L2 throws a grenade, Square reloads, Cross jumps. If the supervisor confirms a
charged Striker super, simultaneous L2+R2 casts Fist of Havoc to clear nearby
attackers. Do not assume super assistance is active without that confirmation.
Weight of Darkness can prevent sprint/double jump. A close green clawed shape
with a red crosshair is an enemy, not a rock. Health assistance does not prevent
flinch, pits or every lethal burst.

Do not spend repeated turns standing still correcting damage flinch: the
surrounding Thrall will keep striking. If one correction does not restore the
view, use actual melee (R2), grenade (L2), or aim/fire at the attackers to open
space, then move along visible ground. Red directional wedges and the red
screen border indicate incoming attacks, not a wall or a map hazard. Prefer
three- or four-second travel on clearly visible ground to repeated tiny steps.
If repeated melee and strafing remain blocked by enemies on visible solid
ground, try an ordinary Cross jump with forward movement to get out of the
cluster. Do not jump across an unseen pit. Square reloads an empty magazine;
Triangle switches weapons when its reserve is empty.

The live trial also shows melee lunges turning the player toward nearby Thrall,
sometimes reversing the intended travel direction. Do not hold R2 through
every travel segment. After fighting, face the next lamp and use ordinary left
stick travel (or Cross plus movement on visible solid ground). If firing is
needed, reload or switch weapons first. Judge progress by actual displacement,
not by the direction chosen before a melee lunge.

Open Ghost briefly with Select when useful, then close with Circle. Report
objective text, darkness stacks, lamp color changes and actual interactions.
A lamp arrival or empty room is not encounter completion. The supervisor owns
all traces, server changes and memory inspection/writes.

The pause-while-thinking overlay is expected. The helper resumes before each
action; do not press START to dismiss it. Only one controller may run.

After the third lamp, use these package landmarks to distinguish the NEXT light
from one behind you. These are approximate object positions, not safe travel
segments; inspect the ground and route between them. The expected maze order is:

At the FOURTH lamp, attempts to go south from x=-136..-140 stop around
y=-242 despite sustained movement. Treat this as an obstruction, not successful
southward travel. The lamp itself is further WEST at x=-145. Inspect the WEST
side of the lamp/rock formation for a southward route; the repeated east/north
detours have not escaped this corner. Do not repeat the same blocked south
input from x=-138.

- Third: (-84,-215,-964).
- Fourth: (-145,-240,-965), mostly west and a little south of the third.
- Fifth: (-144,-297,-964), south of the fourth.
- Sixth: (-144,-350,-949), further south and up the slope.
- Seventh: (-150,-425,-950), continue south.
- Eighth: (-60,-425,-949), east.
- Ninth: (-60,-360,-948), north.
- Tenth: (-84,-296,-950), north and slightly west.
- Eleventh: (-25,-285,-952), east.
- Twelfth: (11,-330,-951), southeast.
- Thirteenth: (65,-305,-948), northeast.
- Fourteenth: (61,-393,-928), south and up the next slope.
- Fifteenth: (5,-360,-930), northwest.
- Sixteenth: (-10,-418,-928), south.
- Exit plate: (-11,-439,-929), south of the last lamp.

When the super meter is visibly full, use the confirmed `super` control to clear a close Thrall cluster before correcting view and traveling. A single melee may leave the other attackers blocking travel.

Leave a lamp after darkness clears sufficiently or it becomes orange. Do not
stand until it explodes. Record the approach and continue to the NEXT landmark;
stop only at the final plate or an actual failure.

Camera height falls during flinch, bob and steep downward aiming. Compare the independent actor head height, visible posture and recent input before deciding the Titan is crouched. Do not repeatedly toggle Circle based on camera height. Dismiss Ghost with Select; Circle can accidentally crouch after incoming damage has already dismissed Nav. Do not repeatedly push the same blocked line.

After the SIXTH lamp, the direct south line at x=-145..-150 falls into a
pit near y=-368. The ordinary controller route in candidate W first went
WEST around the rock obstruction to x=-159 near y=-353, then south and west
to(-164,-363). Continuing south at x=-164 passed the pit and reached
(-164,-375.7,-949.8). The measured approach is in
`crotas_end_sixth_lamp_pit_exit.json`; guarded replay is not yet validated.
Do not force south against the rock at(-155,-353), or loop between that point
and(-153,-354). Ordinary westward strafing to x=-159 escaped that obstruction.
The 2015 Blake Robinson map suggests following the outer boundary here:
https://www.bungie.net/en-us/Forums/Post/94848075
Map features are navigation hints, not safe teleport coordinates.

During longer travel, use a purposeful button action at least every five decisions: check the objective with Select (and close it with Select), reload after firing, or change weapons. Stick-only walking triggered the native inactivity return to orbit in candidate W even while the character was moving. Do not disable that game behavior. Track the last button action explicitly in memory.

Between lamps TEN and ELEVEN, the W trial fell into a pit after northeast travel from(-56.48,-290.44,-950.56). Do not repeat that diagonal. Inspect a route around the south edge on visible solid ground. The tenth-lamp approach is preserved in `crotas_end_tenth_lamp.json`; the intermediate point does not establish a safe continuation.

The wider SOUTH bypass from measured(-40.61,-307.32,-946.12) has reached y=-325 and then east through(-3.08,-324.84,-949.20) by ordinary movement. The narrow north/west rim attempts repeatedly failed. East from(-40,-307) enters a second hole near(-33,-307); do not turn east until below that cluster and the floor is visibly continuous. This is a partial route toward lamp12, not a completed crossing. Use actual supers when Thrall surround the player: surviving damage does not prevent enemy shove into a pit.
