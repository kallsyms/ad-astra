# 2026-12-02 — Map 4 low-road entrance connector

The sole Hunter controller reported the native west-road position `(273.30,176.12,1.672)` and an east/northeast collision. The retained full installed mesh independently places support there at 1.663m. A later ordinary hop settled at `(271.3224,179.2899,1.7774)`, followed by a native position `(273.1324,182.6448,2.7426)`. These are controller-reported observations; this geometry worker sent no input or live changes.

The source screen finds a standing route from the latter position around the panel/prop obstruction. The exact twelve waypoints and eleven independent leg checks are in [`roi-plaguelands-bunker-low-road-source-route.json`](roi-plaguelands-bunker-low-road-source-route.json), SHA256 `64a7769c97d816f10321fcf165fd70986de23e258c7420ad0b12fae22bf4ee4f`.

The route is:

```text
(273.1324,182.6448,2.7426)
(274.5000,182.2500,2.7961)
(276.0000,185.2500,3.0635)
(280.0000,189.7500,3.9268)
(282.0000,189.7500,3.7076)
(288.7500,193.5000,4.6025)
(294.7500,198.7500,4.2193)
(302.2500,199.5000,4.6393)
(309.7500,197.2500,5.2930)
(311.2500,198.0000,5.9830)
(312.7500,198.0000,6.6467)
(312.7500,203.2500,6.9911)
```

All legs pass source rays at foot+0.40/0.80/1.20/1.58/1.70/1.80m, with center and ±0.30m side offsets. Support is sampled at intervals no longer than 0.20m; the maximum selected-floor versus interpolated-foot error is 0.335m. The two short ramp legs keep each endpoint rise below 1m. No jump is required by this selected static screen.

Two tempting shortcuts fail the same screen. Direct movement from the actual `(273.1324,182.6448,2.7426)` toward `(276,185.25)` clips source prop3333 near `(273.294,183.197,3.252)` at foot+0.40m. Going first to `(274.5,182.25)` clears it. A later shortcut `(285.75,192.75)` toward `(291,195)` clips prop4339; the selected path instead goes from `(282,189.75)` around its east side. These raw source instance ordinals identify static triangles; they are not runtime actor identities.

Waypoint 7, `(302.25,199.50,4.6393)`, is inside the exact entrance F29 bounds supplied by the controller. That bounds test is not a native crossing or progression receipt. The final waypoint approaches the originally requested `(313,204)` support without assuming a roof or marker is floor.

Inputs and bulk geometry remain remote: epyc2 `~/d1-ps4-lab/download-finish-tomb-route/coordinator-plague-bunker.npz`, with the unique source helper `temple-use-bunker-low-road.py` in that directory. The artifact pins the mesh SHA256 and qualification parameters. This is a sampled ray approximation, not a swept capsule or proof of runtime collision filters, moving props or actors. All candidate legs were sent directly to `/root/access`; the sole driver retains actual native body/scene, corridor, height and stop-on-stall checks. No native traversal acceptance is claimed by this source worker.

## 2026-12-02 addendum — earned entrance and first-generator viewpoint

The sole controller subsequently reported actual seventh-stage entry earned on this connector. This report is separate from the static source proof above. A later native stopping point `(309.2146,197.9037,5.25775)` differed from the planned ramp line. Exact adaptive sweeps hit low prop5072 near `(309.725,197.753,5.688)`; the source ceiling was about 16m, so a low overhead passage was not the static explanation. The short pivot to `(309.25,197.00,5.2877)` passed full standing clearance. The controller reported that this southward pivot made ordinary progress after a close genuine NPC died; actor pressure and view flinch were separate native confounds.

The old continuation's final step to `(313,204,7.1349)` hit another low prop5642, and several legs of the earlier left-standing path also hit low props under the stricter screen. A replacement avoids that corner and reaches supported viewpoint `(341.25,184.50,11.8482)`. All fourteen legs, with endpoint rises below 1.20m and floor error at most 0.387m, are preserved in [`roi-plaguelands-bunker-entry-gen1-source-route.json`](roi-plaguelands-bunker-entry-gen1-source-route.json), SHA256 `4b30e3e56674c7383344ce052baf85f55afd43a36e8fdb68137940feb6f0cf68`.

At that viewpoint all nine sampled static rays to the controller's source-bound first-generator origin `(371.4828,198.5612,17.415)` are clear: eye offsets 1.35/1.58/1.80m and target vertical offsets −0.20/0/+0.20m. This qualifies a static viewpoint and line of sight, not an actual target hit surface, damage report or retirement. The physical generator origin was never treated as a player landing. The controller retains all actual movement, jump and attack decisions.

## 2026-12-02 addendum — second-generator loft connector

The source replacement between generator viewpoints stays on the supporting loft at approximately 12m and avoids the previous large drops near `(368,233)`. It begins at the first viewpoint `(341.25,184.50,11.8482)` and follows:

```text
(346.50,189.75,12.0020)
(351.75,195.00,12.0018)
(354.75,201.00,12.0012)
(360.75,206.25,12.0009)
(367.50,208.50,12.0009)
(369.00,210.00,12.0013)
(368.25,217.50,12.0014)
(366.00,225.00,12.0009)
(366.00,227.00,12.0009)
```

All nine legs pass the same standing/head/side screen. Maximum sampled floor error is 0.137m. No jump or descent is required by the static screen. Exact points, source mesh hash and ray controls are in [`roi-plaguelands-bunker-gen1-gen2-source-route.json`](roi-plaguelands-bunker-gen1-gen2-source-route.json).

The final two metres are material. `(366,225,12.0009)` clears a center eye-height ray to the controller's second-generator origin `(363.1212,241.4809,8.4565)`, but several lower-eye/target-offset rays hit cover. It remains a transit point. At selected viewpoint `(366,227,12.0009)`, all nine eye-height/target-offset rays clear the static mesh. This remains a source-only firing viewpoint; the controller owns actual footing, current body/scene, aim, damage and terminal evidence.

## 2026-12-02 addendum — supported interior exit approach

The sole Hunter controller reported both generators genuinely destroyed and stage8 `reach-trenches` earned. The source continuation from `(366,227,12.0009)` returns along the loft, climbs the ramp at x372, loops around upper props via `(382.5,207,16.9001)`, and reaches `(405,232.5,16.4001)`. All 23 legs pass standing rays at six heights through 1.8m, center and ±0.30m sides; maximum sampled floor error is 0.444m. Exact points and checks are in [roi-plaguelands-bunker-gen2-exit-source-route.json](roi-plaguelands-bunker-gen2-exit-source-route.json), SHA256 `e9a6ebb9557956c87bcf5ab7762e3de6c9d6ec131b15bc81c056c4e884d6d0dc`.

This is only a supported interior approach. The outgoing trigger starts farther east at x411.956. This retained Map4 mesh has no floor at `(406.5,232.5)` or at the proposed `(417,232,17)` trigger center; the latter has only overhead faces near24.5m. No safe landing or continuous trigger crossing is claimed. A retained Trenches mesh was not found in the existing assist/route directories. The sole controller accepted this coverage limit and will qualify the frontier with ordinary guarded native observation.
