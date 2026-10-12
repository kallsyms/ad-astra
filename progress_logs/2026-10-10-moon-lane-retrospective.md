# October 10: Moon lane retrospective input

This is the completed Moon lane's contribution to the requested rollout
retrospective. It covers Summoning Pits, Shadow Thief and Blighted Chalice.
The cross-strike synthesis remains a draft while the coordinator closes the
remaining work. It does not implement new tools or enlarge native parity claims.

The lane used the custom RPCS3 build, LLVM PPU/SPU and the
[signed-manifest patch provenance](patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
Positive enemy BODY assistance, player health/ammo/super, guarded travel and
bounded idle-duration assistance are disclosed in each final receipt. Actual
native attacks/interactions, exact current lifetimes and final delivery remain
the acceptance criteria.

## Implementation and static-analysis mistakes

| Finding | Concrete evidence and correction | Prevention |
| --- | --- | --- |
| Pits enabled an object but commanded the wrong physical motion channel | Delivered Family4 channel0 target1 left the rune bars solid. Native placement/device consumers proved channel2 is physical motion; Family22 has a distinct encoding. Corrected motion then allowed real crossing. [Chronology](2026-10-08-moon-strikes.md). | Keep logical activation and physical motion separate. Join exact device_group, controller type and native consumer before selecting an argument channel; verify actual pose/passage after delivery. |
| Shadow Walker's actual special terminal was outside the qualified destruction classes | Owned606/2279/950 followed prior live vitality and preceded retiredzero, but the server could not finish Walker. Narrow typed support retained fixed member, owned attacker, current generation/epochs and later retirement; statistics classification stayed unchanged. [Independent raw/source review](../captures/rpcs3/analysis/20261009-shadow-walker-review/review.json). | Collect the real C12 rather than guessing a generic kill class. Replay actual raw reports through production completion, with wrong class/member/generation/order and duplicate negatives. Unknown950 meaning remains unknown. |
| Chase door opening depended on a final-room trigger behind it | Actual approach triggers54/183 were distinct from final187. The earned chase-retreat effect needed to open the existing depot controller while retaining chase phase and actual187 for final admission. [Package/trigger review](../captures/rpcs3/analysis/20261009-shadow-depot-review/package-and-trigger-contract.json). | Review prerequisite graphs against physical access. Test earned door opening before the actual downstream trigger, rather than aliasing a nearby trigger to final entry. |
| Shadow's colocated wrappers competed for one authored gate | Full native owners were distinct, but controller templates had no independent door mesh. Exact template/pose/quaternion± equivalence and named device_group supported canonical depot30/40/44→40, exit29/35→35 and entrance31/36→31. The screen remained separate. [Review](../captures/rpcs3/analysis/20261010-shadow-physical-gates/review.json). | Inventory all same-class physical-controller placements before patching an open-three list. Compare named group and rotation equivalence, and keep one stable canonical lifetime through every phase/retry. |
| Chalice first-enable actor effects retained nil generation | Both intro and final summon used retained reentry behavior on initially disabled actors. Actual adapter tests required Restart on first earned admission. [Admission evidence](../captures/rpcs3/analysis/20261009-blighted-chalice-actor-admission/README.md). | Test first admission through script, adapter, encoded demand and native getter; distinguish first enable from retaining an existing lifetime. |
| Chalice's reconstructed required upper policy was legal but practically inaccessible | Upper0/upper1 used selector7/attachment5. Actor association, valid firing areas and policy-byte parity did not establish killability. Separate reviewed8/6 differentials preserved required count2 and earned history, admitted fresh transient cohorts, then required real new kills and Husk2/Husk3. [Upper0 review](../captures/rpcs3/analysis/20261010-chalice-upper-route-promotion/review.json), [upper1 review](../captures/rpcs3/analysis/20261010-chalice-upper1-route-promotion/review.json). | Qualify reconstructed mandatory cohorts with actual visibility/damage/kill before treating a valid authored placement as a working required gate. Preserve retail elite requirement; do not delete quota to solve access. These are firing policies, not proven impermeable confinement volumes or recovered retail selectors. |
| Chalice lacked the proper quest-completion binding | Setup made owned incomplete39320 available, but final Malok needed its own generic chalice.complete capability/policy. Actual final death now credited exactly that objective, without successor/stage advancement. [Quest review](../captures/ps3/analysis/20261009-chalice-quest-credit/review.json). | Audit owned quest objectives and mission completion commands together. Keep objective credit separate from setup, reward and questline advancement. |
| Cold earned-continuation tests warmed the core before the actual first refresh | Echo's recorded C03→0x11 order exposed the same private child risk before Chalice launch. Normal scene construction had to precede Resume; no Ready/current/visited state was seeded. [Qualified continuation](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/review.json). | Use the actual first message body/order and a genuinely cold core in tests; incidental heartbeat initialization can hide the omission. |
| Old source publication survived an actual scene handoff | After Current40 and its Lower snapshot, all259 old Pits records were emitted again. Exact captured-order and partial-write/frozen-retry regressions reproduced the accepted shared lifetime defect. [Composition review](../captures/rpcs3/analysis/20261010-chalice-scene-publication-composition/review.json). | Compare post-transition delivered authorities to actual Current/admission/occurrence fences. A proven publication defect does not prove the cause of every visible closed leaf. |

## Dynamic diagnosis and driver mistakes

| Mistake or unsupported inference | Outcome and guardrail |
| --- | --- |
| Turning an ordinary corridor into a long mesh/receiver investigation before a complete useful visual sweep | Shadow's railed south floor and ordinary route were real. Standard-render unknowns did not establish enclosure. Use a bounded level panorama and actual reachable movement first, then one sharply chosen source discriminator. Preserve failed hypotheses without repeating the same Lift/death. |
| Treating Requested56/104 and Readyfalse as failed server initialization | Successful transitions had the same preliminary membership shape; locals initialize at committed Current. No readiness widening was justified. [Shadow audit](../captures/rpcs3/analysis/20261009-shadow-admission-audit/review.json), [Chalice boundary review](../captures/ps3/analysis/20261010-chalice-circle-wisdom-boundary-review/refresh-and-pose-addendum.json). |
| Treating visible upper actors, valid routing, or association as a clear muzzle line | Centered shots and continuously tracked Lift views hit an actual wall/lip. Render absence/immunity was not established. Installed interface offsets required the loaded export and receiver adjustment, not serialized30 or the wrong component base. [Corrected boundary](../captures/rpcs3/analysis/20261010-chalice-interface-association/unit-receiver-and-metadata-boundary.json). Close an unchanged covered-view variant after a bounded negative. |
| Passing absolute target XY to a direction-taking face API | Two new ignored wrappers turned into wrong quadrants. Only their directional negatives were withdrawn. Fresh target-minus-current operands and reached yaw/pitch were recorded before movement; shared aiming was correct. [Correction history](2026-10-10-chalice-upper-route.md). Test a player far from the origin and use separately named point/direction arguments. |
| Letting Lift/combat leave the camera tilted into rock | An upward-looking close surface was not route obstruction. Require measured yaw/pitch plus a level ground-view screenshot before a traversal conclusion; relevel after combat/Lift. Ordinary camera input does not require relaxing memory-hop posture guards. |
| Closing an open branch because it initially headed away from untyped source vectors | Root corrected this inference. Actual ordinary adjacent-bubble exploration is allowed; foreign-bubble memory hops remain guarded. Coordinates give context, not corridor order or exit normals. |
| Matching orange ribs or a Hive leaf to retail without the full transition sequence | The same rubble leaf was visibly closed in retail. An east texture match requested96, whereas the correct40→104 corridor was about11.5m below the upper paving. A continuous retail segment plus actual source-space height/Requested traffic finally distinguished the lower path. [Visual comparison](../captures/ps3/analysis/20261010-chalice-fresh-navigation-review/retail-leaf-and-frontage-comparison.json). |
| Assuming a failed post-write check meant either a successful hop or no useful natural outcome | One source40 tuple and resident104 row608 failed during settling. Their journals remain FAILED/UNVERIFIED, with no retry. Later natural stationary floors independently qualified; ordinary movement then crossed104/72. [Circle→Hall](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-circle-to-wisdom/independent-navigation-review.json), [Hall→Shrine](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-wisdom-to-shrine/independent-navigation-review.json). Never relabel the original write. |
| Inferring scene ownership from80d77xxx asset prefixes, or a support face from conservative quad screens | Shared assets belonged to multiple actual map placements. Full map/primary/descriptor/compound transforms corrected ownership. All3-of4 quad faces were obstruction coverage, not recovered native triangle topology; that landing proposal was rejected before a write. Record source roles, actual class/profile and support topology separately. |
| Long investigations let native idle clocks expire | Chalice trial2 lost its earned21kills/Husk1 to ordinary inactivity. Teleports, camera memory writes and repeated firing do not refresh both categories. Later renewals required actual digital and analog feedback before conditional threshold restoration; no clock writes. Final mission-end movement0 refusal remained separate from all3 clock advancement. [Teardown](../captures/ps3/analysis/20261010-chalice-native-completion/owned-teardown.json). |
| Resuming a driver conversation with the old harness budget start | The first Hall resume did zero inputs and immediately exhausted its budget. The same game/thread resumed with a fresh bounded window; no game restart or duplicate controller followed. Separate conversation identity from each invocation's deadline. |
| Interpreting target-retirement exit1 as a failed attack | Actual lethal blight/worshiper attacks invalidated their current targets. Native death/quota/phase evidence showed success; attacks were not repeated. Distinguish pre-action refusal, uncertain write and expected post-death retirement. |

## Concrete tool follow-ups, not implemented here

1. An owned-trial supervisor should join controller exclusivity, exact helper
   starts/deadlines, authentication lifetime, ordinary input-clock feedback,
   pending write journals and conditional teardown. Existing primitives already
   provide these checks; reliable orchestration is the missing layer.
2. A source-to-runtime ledger should emit raw span/hash, schema namespace,
   serialized/loaded offsets, receiver adjustment, allocation extent and
   before/after identity guards. It should reject guessed component or arena
   substitutions and include signed PPC arithmetic checks.
3. A navigation receipt should require actual map, position, camera yaw/pitch,
   source-space height and a named visible opening/barrier. Cache rejected
   branches and failed writes so another driver does not unknowingly repeat
   them. Only qualified measured floors belong in deterministic routes.
4. A mission preflight should exercise cold first admission, required cohort
   count/routing/lifecycle, prerequisite-door order, physical gate aliases and
   quest/reward capabilities through production adapters and old-code controls.
5. A completion recorder should join actual damage and positive BODY journals,
   canonical terminal/getter ordering, persistent quest/rewards, Results/Orbit
   and complete teardown. Record ordinal versus native-offset and retained
   inner versus outer-payload hash scope explicitly.

The final Chalice evidence is
[the compact completion receipt](../captures/ps3/analysis/20261010-chalice-native-completion/native-completion-rewards-orbit.json).
It preserves58/0/12, both real Malok gates, quest credit, reward delivery and
settled Orbit. The [independent final review](../captures/ps3/analysis/20261010-chalice-native-completion/review.json)
accepts the original native bodies, stopped49-table backup and complete teardown. This closes the assisted ordinary core; optional encounters,
all variant modifiers, exhaustive checkpoints and retail schedule parity remain
separate limitations. No precise minutes-saved or per-error time totals are
invented from the long chronological logs.
