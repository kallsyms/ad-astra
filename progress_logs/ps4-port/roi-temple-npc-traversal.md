# 2026-12-02 Temple NPC walking handoff

Access owns the live Temple session and all controller/guest operations. This
worker performed source-only collision queries and route compression, touching
no services, DB, game assets or guest memory. The handoff began with native feet
`(-170.8427,-32.6850,0.43373)` at the third brazier, body `6cfacd73`.

The compact [source proof](roi-temple-npc-traversal-source.json) retains full
precision endpoints, each leg's clearance/profile results, supporting instance
and shape IDs, source hashes and the limits below. Private mesh/grid outputs
remain on epyc2 under `roi-route-tools/wretched-geom.9HePBn` and
`roi-campaign/temple-return`; no bulk mesh was copied locally.

## Corrected source coverage

The qualified source chain is root `81822018` → map `818220fe` → resource
`81822118` → placement table `8182210d` → shape descriptor `8182213e` → Havok
blob `818222df`. The layer-zero placement has identity rotation/translation.
Current Torch3 feet match its upright static support at z`0.433484`.

The existing `entry-Temple.npz` crop stopped at y`-90`, while Tyra is at
y`-95.915`. A query outside that crop initially exposed only a larger lower
face at z`8.371`. That was explicitly withdrawn before route use. The mesh was
decoded again offline over `[-188,-114,-29]..[-52,10,18]`, retaining 939,160
triangles. The extended mesh resolves Tyra's actual upright support at
`(-161.442,-95.915,9.5669)`, instance 9554/shape `81823d36`. The lower face is
not the selected walking floor.

The existing decoder still omits repeated instances of asset `818222f5`, whose
decoded bounds differ by about 0.006m from the declared bounds. No invariant
was weakened to admit it. Every delivered leg's expanded body AABB avoids the
reported omitted-instance bounds. Dynamic props/NPC collision and native
physics are outside this static proof.

## Torch3 to Tyra

Fourteen straight source legs pass the requested checks: lengths 2–10m,
absolute endpoint height change below 2m, rays at heights 0.45/1.35m on the
centerline and both ±0.30m sides, and upward floor support sampled at spacing
at most 0.25m. The maximum floor deviation from each linear leg profile is
below 0.5m. No source jump trajectory or automatic jump is required by these
checks. Rounded display coordinates follow; use the JSON's full precision.

| Endpoint | Feet XYZ |
| ---: | --- |
| start | `-170.8427, -32.6850, 0.43373` |
| 1 | `-169, -37, 0.433` |
| 2 | `-161, -43, 1.070` |
| 3 | `-155, -47, 1.575` |
| 4 | `-155, -52, 3.047` |
| 5 | `-157, -55, 3.812` |
| 6 | `-157, -64, 4.130` |
| 7 | `-159, -69, 6.065` |
| 8 | `-159, -72, 6.063` |
| 9 | `-157, -76, 7.695` |
| 10 | `-154, -79, 9.265` |
| 11 | `-159, -84, 9.578` |
| 12 | `-158, -90, 9.683` |
| 13 | `-158, -92, 9.619` |
| 14 | `-160, -94, 9.551` |

The final approach is about 2.40m horizontally from Tyra's supplied NPC
position `(-161.442,-95.915,9.570)`. It deliberately stops before the next
candidate `(-161,-94)`, where a side-support check failed. NPC position is
retained separately from floor/route endpoints.

Access reported the first six legs native-positive with ordinary guarded
walking and no jump. The first five actual endpoints were
`(-169.43,-36.65,0.433)`, `(-161.58,-42.85,0.885)`,
`(-155.49,-47.09,1.581)`, `(-154.37,-52.02,2.909)` and
`(-156.889,-55.197,3.827)`. These are controller-owner reports, not observations
made by this source worker.

The seventh leg was rejected **before walking** because the measured start
z`4.03` to goal z`6.065` exceeds the existing 2m endpoint guard by 0.035m. This
is not a native physical obstruction. Access split that leg at the original
source grid point `(-157,-67,5.1733847)` before `(-159,-69,6.0648)`, preserving
the guard. The unsplit source leg remains in the proof as a source-only result.
Later traversal, NPC use and any additional splits require their own native
receipt.

## Tyra approach to Shiro

This route begins at the expected source Tyra approach, **not a freshly
measured native start**. Rebind it to the actual owned feet and retain the
ordinary stop-on-failure controller guards before use. Eighteen legs pass the
same side/height/floor checks. Seventeen are 2–10m; the marked flat 1m corner
requires an explicit manual turn/short move. It was not smoothed across, and no
jump trajectory is qualified there.

| Endpoint | Feet XYZ |
| ---: | --- |
| start | `-160, -94, 9.551` |
| 1 | `-154, -88, 9.596` |
| 2 | `-154, -79, 9.265` |
| 3 | `-155, -75, 7.573` |
| 4 | `-158, -71, 6.064` |
| 5 | `-159, -69, 6.065` |
| 6 | `-157, -64, 4.130` |
| 7 | `-157, -58, 3.799` |
| 8 | `-156, -54, 3.808` |
| 9 | `-153, -50, 1.864` |
| 10 | `-148, -43, 0.489` |
| 11 — manual 1m corner | `-147, -43, 0.436` |
| 12 | `-141, -48, 0.340` |
| 13 | `-137, -51, 0.432` |
| 14 | `-132.5, -52, 0.415` |
| 15 | `-130.5, -53, -0.710` |
| 16 | `-121, -53, -2.531` |
| 17 | `-112, -54, -3.830` |
| 18 | `-103, -56, -4.322` |

The initial direct curb crossing near `(-131,-52)` failed the floor-profile
check. A separate 0.5m grid search retained a qualified detour toward y`-53`;
the resulting compressed legs 14–16 pass the original limit. The final source
approach is about 1.91m horizontally from Shiro's supplied NPC position
`(-101.108,-55.742,-4.419)`. This handoff establishes no native Shiro traversal
or interaction.

The offline helpers reused `nav.Scene`, `walk.Search` and the qualified Temple
static decoder. Compression rejects obstructed side rays, missing upward
support, overhead obstruction, excessive floor/profile deviation and overlap
with omitted-shape bounds. It does not turn an NPC/objective marker into a
landing point. Source endpoint limits remain subordinate to the controller's
checks against the **actual** next starting feet, as the seventh-leg split
demonstrated.

## Addendum: native stair deflection and main-deck connector

Access subsequently reported that the seventh-leg source split passed
natively. Original leg 9, from `(-159,-72)` toward `(-157,-76)`, was deflected
southeast along the actual main stairs and exceeded the route corridor. A
fresh center goal `(-156,-77)` also deflected to native
`(-154.80,-75.99,7.888)`, with the player alive. Static side rays and floor
profiles therefore do **not** establish capsule traversal through that stair
section. Remaining original legs retain source-candidate status; no guard was
weakened or corridor failure relabeled as acceptance.

Following the previously native-positive Saladin deck route instead, Access
reached current feet `(-143.0676,-84.0586,8.6489)`, map 1 / Current 8. A roughly
1m goal-alignment drift stopped route-follow there; Access did not report a
physical failure at that stop. Static upright support at that measured XY is
z`8.6184`, close to the reported feet.

A limited fine-grid search first found a nearby curb but could not compress
that particular path under the requested checks. A broader search over first
goals then found this three-leg walking connector, using the same original
limits throughout:

| Leg | Goal feet XYZ | Horizontal length | Max floor/profile error |
| ---: | --- | ---: | ---: |
| 1 | `-144.5, -86.5, 9.577734` | 2.831m | 0.380m |
| 2 | `-154, -88, 9.596092` | 9.618m | 0.351m |
| 3 | `-160, -94, 9.551232` | 8.485m | 0.021m |

The first leg starts at the exact newly reported deck feet. All three are
2–10m, have absolute endpoint height changes below 2m, clear center/±0.30m
side rays at 0.45/1.35m, floor samples no farther apart than 0.25m with profile
error below 0.5m, and no overlap with reported omitted-shape bounds. The final
leg reverses the previously qualified first Shiro-source leg. Full precision
and support identities are appended to the JSON as
`native_deck_to_tyra_approach`.

This corrects the initial **limited-search** inability to find a qualifying
automatic-walking connector. It establishes a new source candidate, not a
native walking pass. Access independently considered a bounded ordinary jump
toward `(-146,-86,9.578)` before receiving this result; no jump or controller
operation was performed by this worker, and this note claims no outcome for
that proposed experiment.

## Addendum: native final approach obstruction and east detour

Access reported native upper-balcony travel to
`(-153.694,-88.181,9.596)` and then a physical stop at
`(-158.132,-91.707,9.614)` on the final straight approach. Another bounded
300ms forward input moved approximately 0.18m sideways without advancing. No
Approach prompt appeared at roughly 5.35m. Tyra remained actually bound at
`(-161.4867,-95.8710,9.5706)`, NPC F1:26/entity `67fb841f`.

The original straight line was rechecked at seven body heights—0.25, 0.45,
0.70, 0.90, 1.10, 1.35 and 1.60m—and remained clear in the static mesh.
Consequently this is not a statically identified table/prop collision. The
observed native obstruction is absent from, or filtered differently than,
this static reconstruction. Additional ray heights do not turn the original
line into a native pass.

This short east/south detour passes the expanded source checks:

| Leg | Goal feet XYZ | Horizontal length | Max floor/profile error |
| ---: | --- | ---: | ---: |
| 1 | `-156.5, -95, 9.561858` | 3.675m | 0.0427m |
| 2 | `-159, -96.5, 9.561897` | 2.915m | 0.0123m |

The exact start is the newly reported stopped feet above. Both legs have
center/±0.30m rays clear at all seven heights, upward floor samples no farther
apart than 0.25m, endpoint height changes below 0.053m and no reported omitted
shape overlap. The endpoint is 2.565m horizontally from actual Tyra. The
alternative west goals `(-163,-91)` and `(-164,-94.5)` have no matching upward
support near z9.57 and were rejected.

The full proof is appended as `native_tyra_east_detour` in the JSON. It is a
source candidate around the reported stop, not a claim that the unmodeled
native obstacle has been bypassed. Native passage and the actual NPC prompt/use
remain Access's acceptance boundaries.

## 2026-12-02 addendum: exact dynamic tomb doors and read-only baseline

The east candidate also failed native passage. Access observed successive
positions `(-157.375,-92.231)`, `(-156.628,-92.762)` and
`(-155.886,-93.292)` sliding along `y + 0.7x ≈ -202.40`. Further arbitrary
static detours were stopped. The source compound used above omits dynamic
world entities; additional clear rays cannot qualify their collision.

The complete 137-slot Temple catalogue declares exactly three F22 devices.
The native full 64-bit identity join resolves both tomb doors to world table
`81823ba1`, independently of their names or spatial proximity:

| F22 slot | Source name | Full world identity | Template | World position |
| ---: | --- | --- | --- | --- |
| 58 | `d_tomb_door_l` | `95332c7e10895b62` | `81823bb3` | `-154.767181,-94.891342,9.572743` |
| 59 | `d_tomb_door_r` | `4895be47836147a4` | `81823bb2` | `-159.325546,-91.699539,9.572743` |
| 60 | `d_iron_tower_gate` | `fe3f558555494174` | `81813f04` | `-66.399750,-18.847761,-7.335478` |

Both tomb-door centers satisfy `y + 0.7x ≈ -203.228`. Their plane matches the
native barrier orientation, with the stopped player approximately 0.68m in
front of it. Both entities have nine components; ordinal 3 is the same source
`81823cd4`, definition `808025e3` at view 2120 and runtime `808028ef` at view
144. Neither tomb-door template contains an ordinary interaction component
`8080298a` or `80802b43`.

Native build 56578 constructor `005d0e00` initializes physical channel-0 current
`+2b8` and target `+2c4` to 0, with applied/immediate counters initially -1.
First enable can restore a retained named device-group position; newly
allocated groups also default to 0. The source initializer is `808028fa` with
an empty group string, and neither tomb-door placement overrides component 3.
The source motion identifier at definition `+490` hashes to `open`. Its
threshold is 0.5, but its threshold-selector enable byte is 0. Neither the
identifier nor the numeric default establishes endpoint direction.

F4:20 `iron_door_1_interactable` is a separate entity `81813489` at
`(-64.244347,-16.954857,-6.424773)`. Its authored F4 feedback byte is 1.
Interaction `81813560` has empty availability flags, zero intrinsic criteria,
mode 0 and an empty named-use incident. Two writable external expression
inputs, `270bacaf` and `29b60592`, are bound to this interaction. Their runtime
producers and meanings are unresolved. No binding from F4:20 to the Tyra tomb
door pair was established. In particular, these intrinsic fields do not
establish that account ownership is irrelevant: higher-level account checks
and external inputs remain separate unresolved boundaries. No feature/DLC
grants, caches or native checks were changed.

Access then supplied an independent native **read-only** baseline. Both exact
world identities passed source tag/schema/view, current object owner/self
handle and five code-span fingerprint guards. Each had current 0, target 0,
applied revision 0, immediate revision -1, initialized 1 and group index -1.
The private receipt hash is
`51bddcc9e9c1b12a2179e9849cd82033fb96b68771a597e7e84f8e025154bbde`.
This records the physical barrier at numeric 0 in the observed scene; it does
not qualify endpoint 1, physical passage after motion, or eligibility to move
either door. The read-only observer performed no method invocation or write.

The reproducible offline exporter is
`tools/ps4/roi_iron_temple_door_contract.py`; its compact normalized result is
`progress_logs/ps4-port/roi-iron-temple-door-source.json`. It reuses the
qualified F22 consumer exporter, joins the entire world placement closure,
records bounded native initialization instructions and separates the optional
native receipt from static proof. Eight meaningful mutations reject changed
target identity, world template, authored motion, threshold selection, F4
feedback, intrinsic availability, accepted-use identifier and constructor
default. The source audit establishes no automatic proximity opener, native
local pattern action, original server projection, purchase/account criterion,
or completed-Lighting dependency. Those gaps must not be replaced by a guessed
open value or a quest-only eligibility rule.

Reproduce with the exact installed extracts and normalized image on the
approved remote host; no raw assets or executable are needed locally:

```sh
PYTHONPATH=tools/ps4:tools python3 tools/ps4/roi_iron_temple_door_contract.py \
  --source <iron-temple-source.json.gz> \
  --tags <social-tags> --tags <campaign-tags> \
  --tags <world-placement-closure> --tags <door-component-tags> \
  --image <normalized-build56578-image> \
  --wire-descriptors <schema-fields.json> \
  --native-baseline <independent-read-only-receipt.json> \
  --validate --output <normalized-contract.json>
```
