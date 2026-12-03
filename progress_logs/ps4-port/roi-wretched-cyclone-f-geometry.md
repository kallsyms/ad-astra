# Cyclone node F static geometry, 2026-12-02 UTC

The native F attempt left the upper shelf at approximately
`(49.359,328.768,−29.676)`. A northward 850 ms input reached
`(49.506,331.893,−29.954)` before Architect death 24. The earned D and E
results were retained separately. The installed Cyclone mesh shows that
at x49.5 the lower floor narrows and disappears past approximately y333.25.
At x51.25 and farther east there is floor through y341. This is consistent
with overshooting the taper on the first attempt. The native cause of death
was unresolved at the time of the static check.

From the same upper position, an approximately 45° heading from +X toward
+Y reaches the lip near `(50.137,329.546,−29.677)`. A constant-speed
fall model using 2.75, 3.65 and 4.65 units/s with gravity 9.8 landed at
`(53.025,332.434,−39.799)`, `(53.828,333.237,−39.677)` and
`(54.839,334.248,−39.677)`. All three samples have an uninterrupted
eight-point floor and headroom ring at radius 0.95 and clear swept torso,
head and lateral rays on the modeled fall. This is still a drop of about
10 units. Native momentum, collision-layer selection, hazard volumes,
and survival were outside the static model.

The upper component had no clear ray to F across 1,734 ground samples or
the tested elevated eye heights. The lower component has an early firing
patch around `(53.750,361.250,−39.678)`, with five clear target-offset rays
and a full 0.85-radius floor ring. At an eye height of 1.63, the static aim
toward `(74.700,375.636,−39.349)` is yaw 34.48° from +X toward +Y and pitch
−2.93°, at about 25.4 units. Dense swept floor checks from the landing
reached `(54.750,350.250,−40.530)` at lateral radius 0.43 and
`(55.000,350.500,−40.555)` at radius 0.32. The earlier sampled
centerline bends west through x50 at y347.5–352.5 and x48.75 at
y353.75–360. An end-to-end wide corridor through that bend remains
unverified. The smaller local jump sweep did not find a clear arc across
the pinch.

The source mesh SHA-256 is
`18deadfd90843dbef51a57075328947cf70ca7bd5179909831300dce4ae25341`.
The private scripts, exact samples and landing receipt are under
`epyc2:~/d1-ps4-lab/roi-titan-preflight/cyclone-f`. The landing receipt
`f-east-landing-physics.json` has SHA-256
`13d2818c66450bbdcd5d0a33adf022d963d6c904defb01096aa9513ee2f23609`.

## 2026-12-02 15:20 UTC authored preboss insertion review

Family 22 slot 109 `d_door_omega_3` targets full placement identity
`b065e92b9fea2d4b` through definition `817a50c8`. Cyclone world root
`817e272c` joins that identity through container `817e2741` to placement
table `817e2731` at offset 26256. Door template `817e2753` has origin
`(32.443985,359.918823,−39.764381)` and yaw −165°. Its physical component
`817e283f` references Havok resource `817e290a`. The two convex leaves
have local X thickness −0.306 to +0.306, Y extents −4.95 to −0.028 and
+0.008 to +4.93, and height 0.10 to 7.99.

The first authored `7acdeca3` preboss point
`(31.120018,363.978729,−39.709587)` transforms to
`(+0.228,−4.264,+0.055)` in Omega 3's authored local frame, horizontally
inside the bounds of the first leaf. The F firing patch transforms to
`(−20.925,+4.229,+0.086)`. It is on the opposite side of the door's
thin axis. This point fails the same-side criterion for a segmented
insertion. The review retains the authored transform and shape and leaves
the runtime motion endpoint unverified. No segmented insertion was used.

The shape's SHA-256 is
`522d90041a4ff79058ccdfd08f9fcc34f7afb8a3ceda4fc4614b281f47ce6726`.
The complete placement and shape receipt `barrier-physical.json` is under
`epyc2:~/d1-ps4-lab/roi-titan-preflight/cyclone-barrier` at SHA-256
`2bab71d614cea2fa6387a3ceb43b6a4e693eaff679da3d84f5c3dda0d73d3792`.
