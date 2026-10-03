# Authority release lifecycle and supported mission policy

This stage replaces the duplicated 100 ms Tower/private release debounce and
reviews checkpoint timing plus reconstructed Warmind/Lair mission gates. It
preserves the shared staged S05 mission publisher and prior account/transport
changes. No gameplay, emulator, FTP, commit or push was performed.

## Source and scope

Started from a0a5019 plus the completed correctness/account and strict transport
lanes. Exact baseline: 1,147 files, manifest
`057b9f6b3469b9810d4cc9ff3d1e6beb8434f3cc952c5e597f48bb1af6cfc79a`,
verified in the owned remote checkout
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-release-lifecycle`.
All builds and bulk capture work ran there. Local edits preserve the existing
dirty tree. The root's orchestration/checklist logs were not edited.

## Evidence and resulting release contract

Native `0091f914` calls the `00275e88` abdication producer, then independently
calls `008e8278` for removed resource-map abandonment. The abdication producer
accepts a null/empty mask. No aggregate count or final-fragment flag was found.
The incoming S17 path is `00e2eb90 → 0012f2a8 → 002fcd3c → 0092bc74`, queuing
activity event 0x14; `0092bd4c → 0092ee4c → 008e674c` consumes it. `008e674c`
traverses only set bits and accepts the current epoch or the next byte epoch.
`0092ee4c` also has a missing-local-client purge fallback. Claims need not all
be purged: native local entity handling and fallback are distinct paths.

The independent hardware comparisons are durable at
`captures/ps3/analysis/20260927-release-lifecycle/`:

| Run and frames | Observed result |
| --- | --- |
| June 16 16:19, 1094/1096 → 1099 | Source 3: 43 + 6 entity bits, retail claim 49. |
| Same run, 1399 → 1402 | Source 2: 39 bits; no abandonment. |
| July 30, 4371/4373/4376 → 4381 | Source 3: 34 + 52 + 2 bits. Two separate abandonment fragments. |
| July 30, 4932 → 4935 → 4940 | Source 12: claim 14, purge only 13. |
| July 30, 5381/5383/5385 → 5390/5392 | Distinct source-12/source-13 unions of 1 and 23 bits; separately purged at 5398/5400. |
| June 16 16:19 Moon, 86039/86040/86043 | Current 9 precedes empty source-1 abdication and S05 owner withdrawal; no simultaneous S0b withdrawal. |
| June 16 17:22 Moon, 360/364/365 | Empty source-1 abdication precedes first Current; the already-owned map still withdraws. |

Complete source-mask hashes, capture hashes and purge intersections are in the
JSON reports. Six complete 1,536-byte source unions match retail claims. These
are independent runs, not newly held-out captures. The mask report computes
incremental deltas independently; actual emitted-handler coverage comes from
the captured Tower two-lap test and the new behavior regressions.

Tower and private travel now share one synchronous prepare/send/commit path.
The source byte is named `SourceMapSlot`. Map authority, membership withdrawal
and entity claims have separate state. Empty abdication withdraws an explicitly
owned map through S05 and preserves Current, including before first Current.
A later entity-bearing fragment can perform the nonempty matching-current S0b
handoff once, using retained source ownership evidence. Standalone abandonment
cannot borrow an unrelated Current. Source owners awaiting reacquisition are a
set, not a single overwritten slot.

Per-source processed masks survive late fragments and ordinary owner
reacquisition. A return to a map after leaving it begins a new source lifetime;
low packed-index bits select a slice, so same-map slice changes do not. An
operation before first Current survives that first entry. An explicit checkpoint
scene rebuild clears old entity-release bookkeeping once when its new sensor
epoch is installed. Other new-stream/retirement paths already construct/reset
the wire; the bounded caller search found no other in-place reset requiring a
new policy. Payloads contain no source generation, so arbitrary application
replay from a prior visit after a new visit is not distinguishable from a fresh
request. This limitation is documented rather than hidden by a timer.

Scene readiness uses matching participation in the withdrawn source's first
claim plus committed Current. A purge must intersect that first claim; an
unrelated purge cannot clear it, and full-mask equality is not required.
Additional masks do not reopen an acknowledged barrier. S17 uses the live
authority epoch after intervening S18 acknowledgements, including byte wrap.

Preparation clones per-source state. Wire counters are reserved while locked;
release/membership ownership is committed only after successful write. Response
observation for this path happens after delivery. Errors propagate to the normal
connection loop, which closes an uncertain partial stream. A failed delivery
therefore cannot mark a mask or membership action successfully published. No
release timer can survive account retirement.

An initial full-test failure exposed a test queue assumption in Moon's scene
recommit test. Independent retail evidence showed that its matching empty
abdication legitimately emits a separate S05 map withdrawal. The test now
consumes and checks that response, while keeping the existing stream-start,
statistics and re-entry assertions. Review then caught the distinction between
map and membership withdrawal; the final implementation and tests reflect both
independent Moon orderings, rather than declaring one unsupported.

## Countdown and reconstructed gates

`game.DevilsLairSoloWipeCountdown` owns the supported four-second solo countdown.
The scheduler and emitted timer derive from this one duration using the native
100 ms sensor clock. All three duration-dependent timer values now change
consistently: remaining ticks and the opaque ±630720000 offsets. July 27 frame
9774 advertises 40 ticks; frame 9794 starts reload about 3.81 seconds later. This
is visible gameplay policy, not a protocol-ready delay. Load/player/authority
reports still drive actual readiness. The separate one-second initial,
30-second maximum delivery retry backoff remains operational policy.

Warmind's pipe-room, room-02 and defense-wave gates and Lair's conservative
Refinery stages remain supported game-script policy. Authored names, squad
composition, routing and native states are recovered; the full retail server
predicate graph is unavailable in the client data. Sepiks's named
`sepiksReinforcementHealthThresholds` owns raw thresholds 10 and 6 and determines
the number of supported rounds. No thresholds, delays or completion gates were
invented or removed to make the comments look cleaner. Current notes identify
exactly which decisions remain local policy and retain prior actual-combat
provenance.

## Validation and provenance

Final source snapshot: 1,148 files,
`source-release-checked-manifest.json` SHA-256
`71fa11f716354acccda202cf4feaa56eb37bb2c08a1ca3bac3bb7ebacbe98a56`.
The archive and checkout above contain the exact dirty/untracked source; every
manifest file was hash-verified. Formatting of all manifested Go files passes.
Focused tests pass for the release handlers, initial scene commit, Tower
transitions and all checkpoint scenes. New regressions cover empty/late
fragments, separate map/membership actions, first abandonment, disjoint source
purges, partial matching purge, same-map slices, revisits, epoch wrap and failed
publication. The existing real checkpoint-session test additionally verifies
that scene reconstruction discards old source entity identities.

Native analysis used only the task-owned read-only Ghidra project copy on
`a7950x`, image `netbugz/ghidra-mcp:7.0.0`. ELF SHA-256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
All 20 project files were rehashed unchanged. Owned containers are removed;
unrelated Ghidra containers are preserved. Initial attempts with the project
owner identity encountered existing index-file permissions; the successful
read-only container used the original project owner name without changing host
permissions. No binary, secret or project database was added to tracked files.

The changed release scheduling is not yet dynamically validated. A bounded
next acceptance should exercise a Tower out-and-back crossing and a Moon initial
load, checking source ownership, Current, populated destination and continued
traffic. It need not repeat mission completion or the prior enemy-spawn trial.
Final full-check results are appended below when complete.

### Final queue-order review and delivery receipt

Final review identified a real synchronization gap: generated Lair control
released `activity.mu` between checkpoint interception and ordinary entity
release. A post-write epoch guard alone could not prevent an old claim being
queued after a new scene reset. Release control now keeps the existing activity
lock through prepare/queue/write/commit. It acquires `bubbleMu` before that lock
and calls an explicit already-locked private handler. The first draft's reverse
order was rejected because admission already takes `bubbleMu → resourcePublishMu`
and other mission work takes `resourcePublishMu → activity.mu`. The final order
does not close that cycle. Checkpoint timer/delivery/projector paths do not take
bubble/resource-publication locks while holding the activity lock. Tower room
observation uses a distinct room lock and releases it before bubble publication.

The actual strike-control route is exercised with a paused writer in both
claim-first and reset-first orderings. The second operation cannot enter the
queue before the first completes. A new-scene claim uses its live authority
epoch; an old delivered claim cannot replace the new scene's ownership. A
prepared claim already retired before enqueue becomes a silent no-op. These
checks replace the weaker initial synthetic post-write epoch mutation check.
The existing checkpoint session regression verifies the explicit same-scene
rebuild resets source entity identities, while a same-map authored slice change
preserves them.

This supersedes the preliminary source snapshot above. Final exact delivery is
1,148 files, still in `check-release-lifecycle` on the same remote base:

| Artifact | SHA-256 |
| --- | --- |
| `source-release-queue-checked-manifest.json` | `3d715faf63d984b434bb3004049ac43ff27f7c2666e9528972959bd1401ab014` |
| `source-release-queue-checked.tar.gz` | `8e09a3bd1745d9b66f337537bb341c2c6f2865fb4f06b9bbd041229157226b32` |
| `release-queue-checked-go.log` | `6b8bf0887c7ca7d66de2fbd62c89d4b787f06a8da791390c35abc7c81584753b` |
| `release-queue-checked-staticcheck.log` | `c874d151f98fc794aad587ac2f7ee751e4f7120de5cf894660a848966d27f9b5` |

`go test ./...` and pinned `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`
pass. Tests use Go 1.26.3; the version-qualified staticcheck command selects
Go 1.26.8. Every manifested Go file passes gofmt; repository `git diff --check`
passes. Unchanged PostgreSQL/UI checks were not repeated for this protocol/game
policy stage. Focused race results follow below. Only three redundant task-owned
local source archives were removed after verifying their remote SHA-256 matches,
recovering 15,179,095 bytes; all manifests, remote baselines and final archives
remain. No unrelated local or remote state was removed.

Final focused races pass for BAP and game, including release lifecycle,
initial-scene commit, Tower transitions, checkpoint, Warmind/Sepiks policy,
staged mission/Guardian effects and strike cases:

```sh
go test -race ./v2/internal/bap ./v2/internal/game \
  -run 'Test(EntityAuthority|InitialSceneCommitStartsStreamOnce|TowerBubble|TowerDestinationCommit|SelectedAccountCore|Devils.*Checkpoint|.*Warmind|.*Sepiks|MissionPublication|GuardianEffect|.*Strike)' \
  -count=1
```

`release-queue-checked-race.log` SHA-256:
`7d02b6a70ff51704f34621d2b9aa86197ead428ccb91eee73fc616241cccbad3`.
BAP completed in 68.040 seconds and game in 24.838 seconds. The final local and
remote source trees were rechecked against all 1,148 manifest entries after
validation; no mismatches. No additional production edits followed. This stage
is complete with the explicit no-new-gameplay boundary above.
