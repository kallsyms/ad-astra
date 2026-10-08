# Cosmodrome beacon mission

Start in the Steppes in Earth Patrol. Find and activate a blinking green Patrol
beacon, then complete its displayed objective using normal controller actions.
The supervisor checks server progress and rewards independently.

The authored Steppes beacon origins are approximately (-38.86, -650.09, 9.32),
(-33.28, -759.11, 4.88), and (82.25, -634.00, 4.46). These are object positions,
not safe teleport destinations. Follow the visible terrain. Open Ghost with
Select to find mission markers, close it with Circle before moving, approach
until the interaction prompt appears, and hold Square to accept.

After acceptance, read the objective. For a kill-enemies mission, find ordinary
ambient enemies in the Steppes, aim and shoot them with the primary weapon.
This is the PS3 control layout: R1 fires, L1 aims, R2 melees, L2 throws a
grenade. Use the driver's `aim_fire` alias for aimed primary shots and `super`
for L2+R2 when ready. Square reloads. R2 alone does not shoot.
Use cover and reload. Check the objective progress after each combat burst.
If no enemies remain nearby, explore along traversable roads toward Mothyards;
do not shoot random scenery or claim progress from an empty room. If the player
dies, use the normal respawn prompt. Do not return to Orbit or accept errors.

Use short camera turns and bounded movement, looking at the screenshot after
each action. Right-stick Y=-1 looks up and Y=+1 looks down. Keep the horizon
visible. Use purposeful L3 sprint and occasional normal jumps on clear routes.
Do not press against walls repeatedly. Stop after the mission-complete banner
and report the exact visible reward/progress; also stop if blocked by a missing
interaction prompt, error, or inability to find enemies.

If the supervisor enables pause-while-thinking, the RPCS3 PAUSED overlay is
automatically cleared before actions. Do not press Start to clear it; Start
opens the character menu.

For the supervisor's reset check, accept another mission after completion.
In NavMode, hold Triangle while the label is **Abandon Objective**, then verify
**Patrols Available** returns. Close NavMode and accept the same beacon again.
Do not hold Triangle when its label is **Go To Orbit** unless leaving is intended.
Check the server's owned cancellation and controller generation, and verify that
abandonment adds no reward receipt.
