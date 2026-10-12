# 2026-10-09 static strike landing reconstruction

Offline traversal support inspected verified package geometry and native player
spawn rows for the Sunless Cell, Undying Mind and Will of Crota trials. No
emulator control, live memory write, mission edit or trigger synthesis was
performed by this lane.

`tools/package_havok_convex.py` now decodes the exact installed PS3 32-bit,
big-endian `hk_2012.2.0-r1` packfile profile. It validates serialized sections,
local fixups, vertex extents and AABB agreement before deriving convex hull
faces. The face plane and polygon come from vertices; an AABB top is never used
as a floor. Unsupported shape classes, body transforms, filters, animation,
activation and loaded map residency remain separate evidence. Seven synthetic
fixture/invariant tests cover the transposed vertex layout, bounds rejection,
wrong profile rejection, box support, slopes and steep-face exclusion.

Sunless physical entity `812768ad`, component `812768f5` definition `8080081d`,
references Havok resource `81276987` at absolute field1120. Its 88 serialized
convex hulls yield inner and outer radial support bands around each Rune.
The exact hulls, full placement quaternions, source hashes, edge clearance and
four default-pose candidates are retained in
`captures/rpcs3/analysis/20261008-strike-trials/sunless-static-collision-landings.json`.
These coordinates are scoped to Current136/map17 and the authored pose.

The west outer write applied once, then the unchanged settling guard rejected
native XY motion. The measured Z19.585989 agrees closely with the decoded
surface-plus-radius Z19.586511. Neutral controller observations subsequently
showed the ring carrying the player clockwise around the west Rune at
approximately 1.4m/s. This qualifies loaded moving support, not a stationary
landing pass. The driver retained
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-west-outer-unverified.json`
and did not retry or bypass the guard. No continuous route from an outer hull
to the inner ring or central console has been established. The two compressed
mesh shapes remain outside the convex reader's scope; missing central convex
faces do not prove absence of central collision.

Exact authored landing references for Undying Current200/map25, its boss
Current88/map11, and Will Current72/map9 are retained in
`captures/rpcs3/analysis/20261008-strike-trials/authored-landing-candidates.json`.

## Native Undying platform qualification and east Rune counterpart

The driver reached fresh loaded Current200 and tried the decoded major
candidate. An earlier guard rejection under native Hobgoblin flinch occurred
before a position/view write journal; fresh settled guards then allowed exactly
one relocation to `(-436.822906,-729.177063,-176.969345)`. Independent read showed
camera4, standing eyeheight, zero velocity and preserved owner318472203/body845552128.
Ordinary forward/back0.2s each subsequently settled at
`(-436.814423,-729.044128,-177.049622)`. The screenshot shows flat stone floor,
steps and nearby live Vex. Compact hashes/poses/physics identity are retained in
the terrain candidate report. This establishes near-point native support in
Current200; no kill, completion or crossCurrent collision claim is made.

The counterpart central Rune pedestal was reproduced with descriptor
`8129b05e`, model row176 and its full authored matrix. Selecting the same
triangle11/16/17 at index offset78 gives candidate
`(521.944974,466.660589,21.063350)`, edge clearance2.14455m, and same-model
standing-band geometry10.909m away. This lies1.75m from the east logical Rune;
its separate console geometry and fullscene obstruction remain unresolved.
The west pedestal report now retains this east counterpart with source bytes,
transform, hash and strict24-tag/seven-block verification. Both central Rune
points remain unattempted; Current136/map17 and unchanged guards are required.
The Undying map25 top group `14d6e821` row176 passed an unchanged guarded trial,
but nearby native movement met collision pockets and did not establish access
to the majors. A later map25-floor write while Current88 was loaded applied
once, failed settling and left the player falling. The driver recovered
ordinarily and added loaded-Current guards. World coordinates alone therefore
cannot qualify a landing in another Current. Current88 boss and Current72
indoor candidates in this report remain authored references awaiting native
validation.

Undying upper terrain block20 `80d2eff5` spans the major encounter's XY region,
but its render buffers are not collision proof. Aggregate `80d2f097` points to
custom `d6000012` resource `80d2f16c`, which is not a Havok packfile. The Asylum
base aggregate `8129b089` uses the same resource family. Both are retained only
in ignored remote extraction state; no supporting triangles have yet been
qualified from this format. All package extractions used strict block SHA1
verification and a separate cache/output directory on a3950x.

## Central pedestal render candidate and additional native landings

The Asylum base static model supplies a separate central pedestal. Table
`8129af8a` placement22560 points through descriptor `8129b05d` to model
`8129b0aa` row175, mesh `8129b147`. Its instance matrix translates to
`(336.413147,465.700317,16.901428)`, independently of the rotating-ring entity.
Five render mesh parts use BE signed16 XYZ, normalized by32767, then the model's
scale/shift and full instance matrix. The decoded model minimum/maximum Z agree
with its authored bounds within0.001m. These are render vertices, not decoded
collision primitives.

Mesh0 is a flat disc about12m wide at Z20.963350, matching the driver's visible
stationary central pedestal. Triangle vertices11/16/17 provide a centroid
`(337.712679,464.740046)` with2.14455m XY edge margin. The proposed guarded root
adds0.10m above that render plane, yielding Z21.063350. Within this model, the
nearest rendered triangle intersecting the standing-body band Z21.12..23.2 is
10.909m away in XY; other scene objects and collision remain unproved. Exact
source hashes, transform, quantizer and triangle are retained in
`captures/rpcs3/analysis/20261008-strike-trials/sunless-pedestal-render-candidate.json`.
The trial's pre-write camera guard detected Orbit after the idle watchdog,
therefore no central write occurred. The driver will relaunch before one
unchanged guarded candidate trial.

Will of Crota Current72 authored arena row608 settled exactly with zero velocity
and ordinary movement reached the upper balcony. Lower arena row368 later
settled exactly at `(-616.200684,-333.799835,73.480057)` with standing eyeheight
offset1.65; its screenshot exposes the lower arena and actual Fallen. These
qualify landing support and encounter approach, not combat completion. The
authored candidate report now distinguishes both native passes.

The opaque aggregate search was timeboxed. Actual runtime registration resolves
template `80aad89e` through component `80aad8a0`, runtime `80801a4a` GUID
`f6269680`, class object `01bc57f0`, global `018eef90`, and native registration
`0096b400` to method array `01361f20`. Its two OPDs resolve to return1/no-op
callbacks; this does not reveal the aggregate decoder. Type-descriptor
serialization offsets were not misused as code entries. All shared Ghidra
invocations were read-only/noanalysis, no program changes were saved, and the
lease was released.

## Undying block20 render support

The bounded terrain pass resolved map25 table `80d2efd6` placement288, identity
transform, initializer `80801c37` at616 (`trbk`, block20), to `80d2eff5`.
Position header `80d3654e` selects raw `80d36803`; index header `80d36550`
selects raw `80d36805`. Strict verification of these five tags checked four
package blocks with no SHA1 issues. The signed16 XY/height-carry quantizer
reproduces all six authored world bounds exactly; restarted BE uint16 strips
contain31362 nondegenerate index triangles.

Primary triangle8817/8822/8422 at index-buffer end offset106478 has nearly
vertical normal Z0.999995 and1.25102m XY centroid clearance. Its centroid is
`(-436.822917,-729.177083,-177.106649)`. Three render detail surfaces at that XY
span only60mm, with highest Z-177.069339; candidate root adds0.10m to that height,
Z-176.969339. Same-terrain geometry intersecting floor+0.2..+2.2m is at least
2.47847m away in XY. Other scene objects and collision remain unresolved.
The driver has a Current200-only plan; no native trial has occurred yet.

New `tools/package_terrain_render.py` validates the constrained mode3 profile,
source bounds, tile offsets, height carries and strip index bounds. Root review
identified unrestricted overlap-max as unsafe for stacked geometry; the final
reader anchors to its selected upward triangle and reconciles only upward
support within an explicit0.10m height tolerance. Ceilings, upper bridges and
steep surfaces remain overlap/obstruction evidence and cannot silently promote
the candidate to a different level. Eleven terrain fixture tests plus seven
Havok tests pass, including stacked ceiling/bridge and steep-overlap behavior.
The real-package query was repeated after this correction and retained the
same primary candidate. Compact source bytes, SHA256, qualification rule and
validation limits are in
`captures/rpcs3/analysis/20261008-strike-trials/undying-terrain-render-candidates.json`.

## Reusable static model reader

At the Dreadnaught driver's request, new `tools/package_static_render.py`
packages the already-decoded descriptor/instance/model path. It reuses
`package_sensor_catalog` array validation, constrains position/index headers,
applies mesh quantization and the full instance matrix, and retains exact
source vertex/index bytes with hashes. Root review requested finite/ordered
authored bounds checks; these were added along with behavioral height-scope and
ceiling-obstruction tests. `--z-range` prevents a pedestal query from selecting
deep shaft geometry at the same XY. Candidate height remains on its selected
surface, and geometry in the standing band remains an obstruction.

The bounded real-package query `--descriptor 8129b05d --near 337.712679 464.740046
--z-range 20 23 --minimum-clearance 1` exactly reproduces the previously reported
Rune candidate and triangle. Verification of its24 source tags checked seven
package blocks with no issues. The durable pedestal report now includes the
reader command, all source hashes and selected raw vertex/index bytes. Seven
static model tests, eleven terrain tests and seven Havok tests pass (25 total).
The driver received the read-only helper; no new native landing was inferred.

## Founts device origins and additional authored approaches

The logical Founts device definitions now have an exact physical placement
join. `8127e498` definition448 schema `8080297b`, bytes at+48/+4c, contains
identifier `820e60322ada08a8`. This exactly repeats at placement+70/+74 in
map0 table `8128e018` row160, template `81296770`, pose
`(281.379456,232.328247,9.878325)`, initializer named
`door_tower_device_group`. The logical identity is `92fe2532:22:0`.
`92fe2532:22:1` config `8127e499` has `7ef535c305cad03e`, exactly repeating in
the same table row32/template `8128e02e` at
`(143.253357,232.081482,1.182979)`. These are identifier/placement joins;
rendered door extents and collision are not inferred from origins. Offset
suffixes in this paragraph are hexadecimal.

The driver accepted base map0 spawn table `8128e03b` row32, group `dcb8a988`,
at `(294.199738,230.775925,9.996222)`. Its unchanged receipt reports applied,
exact root, playable camera4, zero camera velocity and preserved ownership.
Ordinary west movement then reached the actual tower gate around283.88/235.67.
This qualifies the eastern spawn, not Wizard access. West-side authored group
`1d69d139` row176 at `(234.342621,222.700455,5.060890)` is the next bounded
candidate; its authored lower height must not be replaced with floating Wizard
coordinates. The exact joins, five source hashes, strict verification of three
blocks, selected raw placement bytes and compact native receipt are in
`captures/rpcs3/analysis/20261008-strike-trials/founts-device-origin-joins.json`.

The shared authored report now retains all22 Founts/map0 spawn rows and all19
Will Jovian/map10 rows. Jovian's default row512 is
`(-805,-394.5,60.400002)`; a separate lower approach group `e0b4093b` is near
`(-727,-495,52.353607)`, and upper groups are at Z70.5/74.5. These exact source
rows were sent to the Earth driver with Current80 residency required and no
native acceptance claim. The retained artifact is
`captures/rpcs3/analysis/20261008-strike-trials/authored-landing-candidates.json`.
