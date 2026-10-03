# Tower arrival movement check

Start only after the supervisor verifies Tower Current24, a rendered player and
following camera. This is a short ordinary-controller responsiveness check,
not an activity-selection or vendor route.

1. Inspect the initial screenshot. If the player faces the open central stairs
   at Tower Plaza, move forward for two seconds, release, then wait one second.
2. Inspect the changed player/view. If the path remains clear, move forward for
   two more seconds and release. Do not sprint or cross a bubble boundary.
3. Finish after visible walking progress with the player still in the Tower.
   Do not open menus, interact with vendors, select an activity or send more
   movement after this short check.

Stop and report blocked if the player is not rendered, a movie/menu is active,
or the short path is obstructed. Use screenshots and bounded controller inputs
only; no memory or system tools.
