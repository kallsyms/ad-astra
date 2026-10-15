# Main story rollout — graceful harness pause

The user requested a graceful pause for a Codex harness restart. Workers finished their bounded work, preserved evidence and stopped their owned emulators, servers and assistance processes. No commit or push was performed. Preserve the existing dirty workspace.

Coverage remains **34/36**, including the previously accepted Guardian Rises run (**33/35** current replays). Only Queen's Ransom215 and Wolves' Gambit220 remain. Broader automatic quest chains and vendor/side-quest unlock work remains deferred until these mission validations finish.

## Resume points

- **Queen's Ransom215 / a7950x / owned109:** original earned revision654 preserves five lower clears, lift, ascent and assisted chasm progression; stats4 kills/1 precision/2 deaths/3 primary. Upper combat, Servitors, Skolas capture, rewards and ending remain unearned. Owned8 is stopped. Prepared9 is unlaunched on the unchanged reviewed private server743ae802; use only fresh runtime/trace/lifetime checks, not another unchanged build or database audit. Follow [the owner's restart handoff](../captures/rpcs3/analysis/20261014-queens-ransom-native-stall-recovery9/pause-handoff/README.md).
- **Wolves' Gambit220 / epyc2 / owned110:** revision20982 preserves all ten opening clears and13 kills/15 deaths. Four Oracles died in one real timed sequence, but the subsequent timeout correctly reset the partial result; no all-six credit exists. All six firing positions are prepared, including corrected positions for the two occluded targets. Owned110 containers and helpers are stopped. A client-only recovery reached character selection; ordinary mission Resume was not attempted. Follow [the owner's restart handoff](../captures/rpcs3/analysis/20261014-wolves-gambit-harness-pause/RESTART.md). Preserve the immutable earned20982 snapshot; do not replay opening combat or manufacture Oracle credit.

The accepted normal source is373d7d8a, server4adff0e8. Its [combined review](../captures/rpcs3/analysis/20261014-wolves-queens-canonical-shield-platform-normal-composition/independent-normal-review.json) covers shared cold/checkpoint scene initialization, the resolved scene map, Wolves generation allocation, earned Queen shield motion and ten authored timed-platform controllers. Private recovery hooks are isolated. Root's reviewer handoff is `.d1/strike-logic-review-harness-handoff-20261014.md`; the tracked reviews and owner handoffs provide durable evidence.

## Runtime blocker and next experiment

Both missions experienced native gameplay stalls: rendering/server output continued while client traffic and input clocks stopped. The Queen problem recurred shortly after upper-population activation; publication comparison found no repeated generation/reset churn. Bounded exact-build snapshots on both hosts found ordinary PPU HLE waits, including the main semaphore wait, and active SPU work. They did **not** establish a common held lock, LLVM bug or specific emulator defect.

See [Queen native-wait evidence](../captures/rpcs3/analysis/20261014-queens-ransom-native-wait-diagnostic/receipt.json), [Wolves stack evidence](../captures/rpcs3/analysis/20261014-wolves-gambit-stalled110-stack-snapshot/receipt.json), and [the diagnostic log](2026-10-14-queens-ransom-native-wait-diagnostic.md). All debuggers detached; no live-process investigation hold remains.

Resume unchanged settings with prompt, bounded gameplay input and combat after fresh ownership/physics qualification. Evidence freezing should run asynchronously, not park gameplay for minutes. If the stall recurs, the proposed targeted discriminator is the main PPU's actual held semaphore/native frame timeout and guest work producer. `sys_semaphore_wait` overwrites guest GPR3 with `CELL_OK` before sleeping: that register must not be misidentified as the semaphore ID. Avoid another broad stack dump or random settings sweep.

## Other lanes and host state

- Accepted201/Mars owned112 emulator and server stopped; installed private9663/config unchanged, accepted final database byte-identical and full trace preserved. See [Mars pause handoff](2026-10-14-mars-worker-harness-pause-handoff.md).
- Accepted211/Moon owned108 emulator and server stopped; accepted final evidence preserved. The emulator exited gracefully before Docker timed out the idle client-container init. See [owned108 handoff](../captures/ps3/analysis/20261014-owned108-harness-pause/restart-handoff.md).
- Accepted213 owned111 was already stopped and restored to its normal deployment before this pause.
- Old generated Go-cache archival is complete: about11.82GiB reclaimed while recent cache entries, metadata and toolchains stayed local. No cleanup job is running. See [verified archive receipt](../captures/ps3/analysis/20261014-go-cache-old48-headroom-archive/receipt.json).

On resume, retain the user's delegation policy: Sol6.1 xhigh owners drive the missions; root coordinates and reviews. Poll about every3–5 minutes and report meaningful progress. Earned-snapshot recovery and diagnostic player/travel/strictly-positive enemy-health assistance are authorized, with honest attribution and original identity/physics guards. Retry capacity failures; pause the newest worker only for repeated explicit rate-limit/429 failures. No such rate-limit failures were observed in this continuation.
