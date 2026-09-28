# Observe a destination's first playable objective

The supervisor supplies the destination and expected first objective. Start only
after the opening cinematic has finished and the character is in the world.

Read the visible objective and look for its HUD marker. Use short camera turns
and a few steps near the spawn to confirm ordinary movement. Stay in the initial
area; do not start combat, cross a bubble boundary, open the Director, or leave
the activity. Do not skip or infer an objective from the location name alone.

Report `done` when the world, held weapon, expected objective and marker are
visible and ordinary movement responds. Describe the observed text and marker.
If the objective or marker is absent, make one bounded camera sweep and report
`blocked`; the supervisor checks native state and server traces separately.
