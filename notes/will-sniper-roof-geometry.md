# Will upper-sniper collision geometry

The final outdoor Will sniper has a recovered upper collision vertex face, but
the first guarded relocation failed its unchanged settle tolerance. This is an
offline geometry finding, not an accepted landing or combat pass.

The compact source bytes, package block provenance, native instance transform
and failed-hop receipt are in
`captures/ps3/analysis/20261009-strike-landings/will-sniper-upper-support.json`.
Its validator reproduces three convex primitives and 40 packed vertices without
the game resources. Optional `--tags` checks the preserved spans against verified
extractions.

## Exact source join

Current 72 corresponds to destination map 9 (`80ce06c7`); resource 0 is
`80ce06dc`. Its table entry 15 is `80ce06d6`. Placement 32 has identity rotation
and translation; initializer `808005f8` selects `80ce06e5` (`8080091f`). That
descriptor references the HK2012 static compound `80ce0750` and its shape asset
array. Compound instance 6299, data-relative offset 403248, imports `i475`.
Shape asset index 475, descriptor byte 4572, is `80ce0a94`.

The single-section `0x11` record stream contains three local convex vertex sets
with 16/8/16 vertices. BE32 positions use 11/11/10 bits, normalized over the
serialized local bounds. All six decoded endpoints equal those bounds. The
instance's serialized `hkQsTransform` supplies translation, quaternion rotation
and scale. This recovered stream profile is implemented narrowly in
`tools/package_havok_local_convex.py`; it does not decode general compressed
meshes or the runtime convex margin.

Primitive 2 has a horizontal upper vertex face at Z95.88437819480896. Point
XY(−644,−281) has 0.927137698m clearance from its face edges. The same face
contains XY(−641,−278), clearance 0.927137912m, farther from the last reported
sniper capsule range. These points come from hull vertices and a supporting
plane; a bounding-box top was not used as a floor.

## Native trial limit

Earth's sole controller requested (−644,−281,95.98). The write returned; the
same owned actor and physics body were reacquired at
(−643.99987793,−280.99993896,95.64784241), head Z97.29784393 and camera
velocity Z0.01029968. The journal is `unverified`: the root was 0.33215759m below
the requested height, so the strict settle check rejected it. No retry, floor
pass, ordinary-movement pass or real attack from this support was recorded.
Earth reported native owned death moments later; its cause and the subsequent
reconnect/anteater sequence are being diagnosed separately.

The player root was 0.23653579m below the decoded upper vertex face. Runtime
convex erosion/margins, the active supporting piece and the player-root origin
remain unresolved; this observation does not authorize a numerical height
correction. Authored map membership also does not prove active layers or full
vertical clearance. Any future trial must retain the exact Current, ownership,
physics, posture and settling guards and must first resolve the failed receipt.

## Other branches

The nearby supported `808008b4` root `80ce0741` contains low clutter: rows6/28
use mesh `80ce83c4`, with maximumZ84.0162/83.7485. The other three roots and
the global descriptor `80ce0740` are empty. They do not provide the upper roof.

The `80801b40` path is table `80ce06d4` → initializer `80801a70` →
`80ce074f` → header `80ce08f6` → raw `80ce095e`:820 records of 28 bytes.
The group references are material resources. Nearby rows 380/381/489/493 and
their bounds do not independently establish a roof surface. Packed transforms
on this branch remain unsupported; the recovered support above uses the native
static-compound transform instead.

## Southern ground candidate and ray limit

The bounded follow-up
`captures/ps3/analysis/20261009-strike-landings/will-sniper-southern-support-and-ray-query.json`
recovers a separate standard-convex ground face from compound instance 739,
import `i146`, shape `80ce8e70`. Its center is
`(-649.158035,-299.174062,81.451424)`, projected edge clearance 0.58169 m and
normal Z0.990922. The existing face+0.1 candidate convention would request
root Z81.551424; this is a diagnostic request, with no accepted native landing
or root-height correction. Earth's ordinary southward approach stopped before
this face, so the geometry does not establish a walkable connection.

The nearby pipe, instance 3208 / `80ce8eba`, has an exact projected distance of
0.63267 m from that XY within the standing band. Other decoded clutter is
farther away; the overlapping mixed landscape remains unresolved. This limited
screen does not certify standing clearance or active player collision layers.

The earlier quoted diagonal stripe came from primitive 2's upper face. The
other recovered upper hulls also obstruct shots. Against all three hulls,
nominal standing and 3 m lift head rays from the southern point still intersect.
A sampled 6.85 m player-root lift, muzzle height 1.4–1.65 m and target head 1.6 m
above nominal root `(-645,-282,95.804)` clears those three hulls. It does not
prove the minimum required lift, full map sightline, current target head
position or native hit acceptance. The earlier failed roof hop remains
unqualified and is not retried by this proposal.
