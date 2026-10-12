# 2026-10-09: bounded Will upper-sniper geometry support

Owned offline package/geometry support only; Earth retained the sole epyc2
controller. No emulator controls, live writes, mission edits, commit or push
were performed by this lane.

The existing ground receipts and Earth's repeated canopy views ruled out the
known east, west and southern player spawn rows as useful firing positions.
The initial packed `80801b40` branch referenced materials and offered only
instance bounds. Its 28-byte transforms were not admitted as roof geometry.

The alternative standard static model table `80ce06c9` yielded 47 nonempty
descriptors and four `808008b4` roots. Three roots were empty; the nonempty root
contained low clutter, with nearby tops below 84.02. Baked Havok chunks near the
target stopped below 82.39. The upper architecture instead belonged to the
instanced static collision branch selected by table `80ce06d6`.

All extraction used the existing strict compressed-block verifier against
immutable manifest packages. The narrow durable source set covers eight tags
and seven verified blocks, with no issues. Additional scoped bubble descriptors and
nearby shape prototypes stayed in ignored scratch; no package dump or bulk mesh
export was promoted. Native Ghidra references were read-only/noanalysis and
discarded; the lease was returned to the combat reviewer.

The static compound's instance 6299 imported shape asset 475 (`80ce0a94`). Its
local primitive stream decoded 40 BE32 packed vertices across three convex
primitives and exactly matched the six serialized bounds. The full serialized
world transform yielded a supporting face at Z95.88437819480896. The interior
point XY(−644,−281) had0.927137698m edge clearance; XY(−641,−278) on the
same face reduced overlap with the reported moving sniper range. A candidate
rootZ95.98 was sent to Earth for one bounded guarded trial, with collision
margin, loaded layers and full vertical clearance left explicit.

The trial wrote once and failed verification. Its owned root became
(−643.99987793,−280.99993896,95.64784241), with head +1.65 and camera
velocity Z0.01029968. The 0.33215759m request delta exceeded the unchanged
settle tolerance. Earth did not retry and reported native owned death followed
by reconnect/anteater shortly afterwards. The cause remains with Earth and the
combat reviewer. No floor or combat pass was inferred, and the decoded vertex face
was not relabeled as the observed player-root floor. The cause and runtime
margin/origin convention remain separate work.

Durable artifacts:

- `notes/will-sniper-roof-geometry.md`
- `captures/ps3/analysis/20261009-strike-landings/will-sniper-upper-support.json`
- `captures/ps3/analysis/20261009-strike-landings/validate_will_roof_geometry.py`
- `tools/package_havok_local_convex.py`

Validation checks the primary byte spans, 40 vertices, authored endpoints,
serialized pose, supporting plane, face clearance, resource hashes and the
unchanged failed-receipt classification. The helper intentionally rejects
triangle sections, mixed compressed meshes and unsupported primitive records.
