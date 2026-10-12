# 2026-10-09: Echo first boss lifetime preflight

The Echo shield-command review found a separate first-admission blocker before
the next native trial. The Tracker constructor retained a disabled boss with no
generation, and every `boss` effect called `echoChamberBoss(false)`. Actual
adapter publication therefore enabled the actor without allocating the
generation required by `actorVitalityData` and the exact fixed-actor terminal
resolver. The first isolated regression failed with an enabled boss and a nil
generation; no native Echo boss packet or gameplay success is claimed.

The dedicated `boss_summon` effect now calls the existing actor lifetime helper
with `Restart=true` only after an accepted summoning capacitor delivery.
Ordinary Tracker reentry keeps the existing `boss` continuation, and later
combat deliveries do not restart the actor. The real script and adapter test
checks first generation, typed native getter admission, exact combatant/member
terminal binding, duplicate delivery, combat continuation, ordinary reentry,
checkpoint Reset/retry, fresh allocation and old-scene rejection. Its typed
getter fields are constructed from the understood wire contract; they are not
a captured Restorative Mind terminal sequence.

This six-leaf freeze also includes the shielded initial-summon policy and window
test corrections prepared by the Venus owner. That policy selects the
[2015 Prima sequence](https://primagames.com/news/destiny-taken-king-echo-chamber-strike-find-relics-beat-restorative-mind).
[Twinfinite instead describes a brief initial opening](https://twinfinite.net/general/destiny-ttk-how-to-unlock-and-beat-echo-chamber-strike/).
The selected policy remains reconstruction, and the separate priority99 holder
can mask a natural intrinsic opening. Holder-blocked attacks cannot resolve
the disagreement. The first authored arena charge remains enabled independently
of the closed window.

The exact source is `11e5afdc13c84704ae69a28a3528c9cf18c4eb2d0b105527e4d32b5a6ec1a895`
on the accepted `191077` checkpoint parent, with six source/test leaves and
5864 verified files. Durable receipts are
`captures/rpcs3/analysis/20261009-echo-boss-lifetime/`.
Focused checks passed 60 test/subtest events; full BAP/game checks passed 3243
events (47.455s/17.845s). Pinned staticcheck0.8.1 and formatting passed, and
all source hashes were verified again afterward. The same final regression
with only the three prior lifetime production leaves restored fails at the
nil-generation check; every other file, including the test, is unchanged.

No binary was built from this baseline. The Venus owner received the immutable
source for a separate, explicitly diagnostic later-deposit command overlay.
The supported `ActorHashCommand{9d6e81b6}` plus empty value808007b3 path is
documented in `notes/echo-shield-ai-scheduling.md`; native command execution,
intrinsic removal, real damage, retirement and reapplication remain pending.
No raw queue, graph, phase, clock, sensor or vitality write belongs to this fix.

The bounded sibling search found a similar unallocated-generation concern in
Chalice's introduction and Malok first-admission effects. That owner received
the finding and reusable adapter test shape for separate validation. Other
searched fixed first-admission helpers explicitly request a new lifetime.

## Later diagnostic publication review

The Venus owner built a separate ignored four-leaf fork that emits the recovered
hash9d6e81b6/empty808007b3 command only after an accepted combat capacitor
delivery. Actual adapter tests cover command revision1→2 with actor generation1,
same effect-ID replay, duplicate/stale delivery, expiry/reentry retention,
checkpoint Reset and completion before projection. The isolated diagnostic
source `9b314d73` passed full BAP/game (31.712s/19.335s), pinned staticcheck and
build; its original binary `1a5ea801` remains separately recorded.

Before native launch, the owner copied the exact separately accepted combat
admission statistics overlay into a new source. All nine combined source leaves
and the Linux binary were independently hash-checked; the source manifest delta
contains only those five accepted statistics files. The final diagnostic source
is `d77dfacd3c68f29728c3dddc9b63a76a6926a3618ca99273653cdf23eba891d7`
(5868 files), with binary
`16df52fa0524e89a5ea4787a28b954e3cf6f301926c442fbf6293f11740ce2ba`.
Combined focused checks passed (BAP1.197s/game0.267s), pinned staticcheck0.8.1
across `./...` and Linux build passed, and the owner verified the full manifest
before and after. The original full affected-package checks and accepted
statistics full checks remain accurately scoped to their own source freezes.
Durable receipts and independent review are under
`captures/rpcs3/analysis/20261009-echo-remover-diagnostic/`.

This accepts an isolated publication experiment, not native shield execution or
a permanent policy. Complete output delivery and retained revision do not prove
AI admission, intrinsic removal, actual damage, retirement or reapplication.
Successful damage after the combined deposit/command would not alone prove the
unmodified holder-only baseline was invulnerable or that the command is
necessary. Already-prepared failed-send plans retain their exact retry bytes;
later gameplay state does not retroactively cancel them.
