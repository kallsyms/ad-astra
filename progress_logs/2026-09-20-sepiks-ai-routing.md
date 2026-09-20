# Sepiks authored AI routing — September 20, 2026

Read-only package analysis identifies a concrete **candidate** for squad
`fe8501fa:1:3` routing fields12/13: **(3,6)**. This selects the policy row linked
to `fa_bossbattle_boss01`. It does not recover retail combat, teleport, or
reinforcement timing. No runtime or live state changed; trial V continues with
its existing server until the boss can be observed.

The normalized receipt is [2026-09-20-sepiks-ai-routing.json](2026-09-20-sepiks-ai-routing.json).
It contains all25 hash slots, all21 policy rows, exact tag hashes and offsets,
and27 matching native Warmind updates. Raw extracted game files remain ignored.

## Package join

AI config `80cb93a5`, descriptor `0x8cc`, binds map21
`fe8501fa:3:1 obj_bossbattle_fallen`. Its hash array at `0x910` is class80800070,
stride4; policy array at `0x918` is class8080050b, stride28. Each policy's
+12 is a hash-slot index; its +16/+20 nested array is class8080057d,
**stride36**, with registry/packed reference at +28/+32. Multi-entry arrays
confirm this stride; zero padding after a singleton is not part of the row.

Firing-area config `80cb93a1` has19 class8080148c areas (array0x160, stride96)
and30 class80801330 sets (array0x168, stride16). Single-member set references
join to area-array indices. The seven boss-related joins are:

| Fields12/13 candidate | Policy offset | Set reference | Authored area |
| --- | --- | --- | --- |
| 2/0 | 0x9c0 | fe8501fa:42:96 | fa_bossbattle_retreat01 (41:60) |
| 3/6 | 0xa68 | fe8501fa:42:102 | fa_bossbattle_boss01 (41:59) |
| 5/1 | 0x9dc | fe8501fa:42:103 | fa_teleport01 (41:64) |
| 6/2 | 0x9f8 | fe8501fa:42:104 | fa_teleport02 (41:65) |
| 7/3 | 0xa14 | fe8501fa:42:105 | fa_teleport03 (41:66) |
| 8/4 | 0xa30 | fe8501fa:42:106 | fa_teleport04 (41:67) |
| 9/5 | 0xa4c | fe8501fa:42:111 | fa_teleport05 (41:68) |

Hash preimages `boss`, `reinforcements`, `reinf01/02`, `dropsquads`,
`dropsquad01/02`, `shanks01..04`, `anticheese` recompute exactly with repository
FNV1. These are candidate preimages, not proof of unique original strings.
The boss-area selector3 hash82903a2f remains unnamed; the area name above comes
from an actual package string, not a guessed hash label.

## Native cross-check and consumer boundary

Existing decoded June16 conn13 authority evidence is
`mission-initialization-20260917-evidence/warmind-initial-versus-effects.json`.
Warmind pipe AI80cb89b7 and guard AI80cb89bc use the same arrays. **All27 later
updates containing both fields and nonnegative field13 satisfy
`policy[field13].selector == field12`.** Examples:

- 58536: squad13 (7,4), squad15 (2,2), pipe AI.
- 58597: squad16 (6,3), pipe AI.
- 58883: squad20 (2,0), guard AI.
- 58887: squads22/24 (3,2), guard AI.

Rows with field13=-1 are explicitly excluded from this indexing assertion;
field12 can still name a non-leaf slot. Current generated Sepiks (0,0) does not
satisfy the corresponding row0 selector2. This is a meaningful authored-routing
difference, not proof that an unrouted boss cannot spawn or attack.

Prior bounded consumer proof is in
`2026-09-18-warmind-initial-squad-dependencies.md`: authority fields12/13
(+68/+6c) copy to runtime+348/+34c at20c978..20c98c. The field13 consumer
20c84c skips -1 and calls199b58 at20c8e0; 199b8c scales the index by8 into the
AI objective's squad-list heads (+120 relative offset, +130/+134 head).
This supports policy-row attachment. Field12's complete downstream behavior
and the retail controller's selection timing remain unresolved.

That existing static proof used ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No new ELF modification or live memory access was performed here.

Validation used `tools/package_sensor_catalog.py` checked relative-array/name
readers, tag SHA256s, reference bounds and all27 native pair assertions. The
existing a7950x tag_meta extractor uses `-v d1_ttk -p ps3` against the staged
patch-complete package directory. No Go build was needed. No guessed timer,
health threshold, teleport cycle or reinforcement activation is proposed.
