# 2026-10-09 ordinary story-world departure

Will's ordinary neighboring preload failed after an auxiliary had sent `C0e`
about seventy minutes earlier. A fresh service's full `C15` failed with
"story world replacement does not match admitted ownership"; the primary's next
owner-bearing reference failed with "world peer owner has no live auxiliary
lease". Earth retained the sanitized independent chronology at
`captures/rpcs3/analysis/20261009-earth-native-recovery/ordinary-preload-boundary.json`.
The chronology does not expose the old in-memory core.

Source inspection and the actual admission/leave regression found that successful
ordinary leave cleared the core but kept its activity role. The narrow fix settles
publication, then atomically detaches only the exact departed auxiliary role and
lease. Fresh admission uses the existing authenticated service and authored scene
selection. Unexpected EOF and checkpoint reload use their existing paths.

Independent review caught an additional obligation: mission effects retain frozen
owners and receipts separately from selected-account coordinator output. Detaching
such an owner would strand the effect plan. The corrected path drains those
effects through `deliverStoryPlan`, preserves the owner on failure, and checks
again for newly prepared obligations before retirement. Failed-write and canceled
waiter/late-success regressions exercise real authored controller restart plans.

The first full relevant draft failed the existing unbound public-manager
same-socket leave/readmission test. That manager has no story role to detach, so
its original open service lease behavior was restored. An explicit contrast test
now covers it alongside bound auxiliary departure. The failed draft and earlier
test-setup failures remain in the isolated remote metadata rather than being
presented as successful validation.

The coherent parent was the accepted destruction-consumer source manifest
`eb83a2406fd34e27e22b33c627a054f527f957ce86b25bb32378f10781fc6180`.
The final six-leaf overlay is
`8f85e3b37b35bb8cc957b6878f2f33fe250aa8210574193f8fdbecba01b61352`;
source manifest
`b632c0cd4c418a3193d7fd48f8f0900549445fe8ea0bfca8b24c252172ba8a97`
contains 5,862 verified files. Validation runs on an isolated a3950x copy at
nice15/ionice3, Go1.26.3, GOMAXPROCS4 and `-p2`; no active native tree is changed.

The old-code control substitutes only the original leave hook. Both open and
closed departed-role regressions fail because the stale role remains; frozen
effects also fail to settle. The unbound public-manager test still passes. The
final failed-effect control has a ten-second bound for absent old-code output.

Durable exact manifests, checks, build hash and control outcome are retained in
`captures/rpcs3/analysis/20261009-story-world-departure/`. The current behavior note
is `notes/story-world-departure.md`. Those documentation/receipt additions follow
the immutable source capture. No commit, push, emulator control or native recovery
claim is made by this validation lane.
