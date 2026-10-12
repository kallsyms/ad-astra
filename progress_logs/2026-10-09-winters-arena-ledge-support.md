# Winter's Run arena ledge support — 2026-10-09

Parent assigned bounded package-only support for Venus's Current176/map22
reinforcement ledge near(-580,1050,12). Venus supplied the exact destination
map8100cc8b/resource0 8100cc9f join. No emulator controls, live writes, guard
changes or runtime geometry claims were made in this lane.

The collision branch joins table15/8100cc9a placement32/template80aad89a,
initializer808005f8 at164 +8, to descriptor8100ccaf. Descriptor+44 selects
compound8100cd5c; asset array+36 row14 selects8100d81f. Compound instance615
imports i14. The existing tools/package_havok_local_convex.py strict profile
accepts this944-byte shape, consumes two local-convex primitives and reproduces
all six authored bounds. Its selected face is centered at
(-586.519573043,1029.999999046,11.638383680), with2.446m XY edge clearance and
normalZ0.976577. The handed-off trial point adds an explicit0.10m initial
height offset; no collision-margin or player-root-origin correction was
inferred.

The closer face at(-591.5000005,1035.0042517,10.5298476) intersects the bounds
of compressed rock instance98/8100f8c8 in the standing band and was excluded.
For the selected face, a one-meter-radius bounds test over319 origin-scoped
compound instances/71 shape assets found no external intersection in
floor+0.2..2.2m. This is a bounded obstruction screen, not complete standing
clearance:488 other compound instances, other15 map resource layers, active
filters/residency, actor capsules and line of sight remain unqualified.
Unsupported compressed triangle topology was never substituted with an AABB
floor. The scoped regular-convex survey supplied only distant western faces.

Durable evidence:
`captures/ps3/analysis/20261009-strike-landings/winters-run-arena-ledge-support.json`
SHA256 ec3bd75f04825c3afd52515b1fc91f486e2bbe3deff63844cf05692d09e6ed70.
It retains the complete small shape, selected compound transform/import spans,
map/descriptor source bytes, seven-tag strict compressed-block extents and
scoped asset hashes. Extraction used manifest-gated tag_meta in new owned
scratch on a3950x, with nice15/ionice3, against immutable manifest-packages.
Scratch is ignored and is not the durable provenance anchor.

Validation reconstructed the source resources from fixture hex, checked five
exact join words, reran the unchanged strict local-convex reader, matched the
face and clearance exactly, and verified every retained compressed-block SHA1.
The artifact explicitly keeps attempted/floor/standing/combat qualification
false. Venus retains sole native trial ownership and was handed the loaded
Current176 constraint and unchanged strict-settle/no-retry limits.

## Second bounded query: lower reinforcements

Venus reported that the first south-ledge trial passed its unchanged identity,
physics and settled-height guards, settling near(-586.61334,1030.06738,11.69033).
Movement usability and LOS remained limited. The static fixture remains an
immutable record of its pre-trial qualification; native evidence is owned by
Venus and is separate from that source reconstruction.

Parent then requested support near the remaining lower units around
(-599,1044,1.63), with a Captain near(-603.3,1064.3,10.58) and an upper Vandal
near(-613,1063,9.46). The unchanged strict local-convex reader recovers a slab at
(-599.013761,1044.131700,1.724682), compound instance212/shape8100d81f. A trial
point inside that slab was conservatively excluded after reconstructed external
hulls intersected its standing band. This does not prove NPCs are inside active
collision or that ordinary low-angle attacks cannot work; Venus independently
reached lower west ground by real movement during the query.

The obstructing shape8100d2b7 has a narrowly reconstructable two-section local
convex record stream: every record is0x11; its202 records cover primitive ranges
0..114 and115..201 and consume1100 eight-byte vertex words. Odd vertex counts
round consumption to ceil(count/2) words. The entire stream, its repeated proxy
groups, and all six authored bounds validate. No compressed triangle topology
was decoded, no AABB supplied a floor, and no shared geometry tool changed.

Compound instance230/importi21/primitive20 has a horizontal28-vertex cap at
(-601.753019711,1044.243668446,7.048636675), with2.844856m edge clearance. This
cap reaches the transformed shape's global maximumZ. A0.75m-radius bounds
screen over the same319 instances/71 assets found no external intersection in
floor+0.2..2.2m. The same488 other compound instances,15 other map resource
layers, active collision filters/residency, actor capsules and LOS remain
unqualified. The handed-off one-trial point is
(-601.753020,1044.243668,7.148637), retaining Current176 and an explicit0.10m
initial trial offset, not a recovered margin/root correction. Venus continues
actual combat and owns whether a guarded trial is useful.

Durable second fixture:
`captures/ps3/analysis/20261009-strike-landings/winters-run-arena-lower-support.json`
SHA256 c0209b87b2562847d3de86505fab0fd0303a5915ea7d265134594999428d1ec0.
It retains the full small shape, exact compound transform/import spans,
map/descriptor source bytes, selected record/vertex bytes, and seven-tag strict
compressed-block extents. Independent reconstruction from the durable fixture
validated five join words,202 typed records,1100 words, all six bounds, the
28-vertex cap and exact global maximumZ. Attempted/floor/standing/combat flags
remain false for this second candidate. Diff formatting checks pass.
