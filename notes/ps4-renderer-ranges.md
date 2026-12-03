# Renderer descriptor range investigation

Two ordinary Walls navigation runs on accepted private shadPS4 binary
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79`
terminated on the GPU communication thread at `MemoryManager::ClampRangeSize`,
with guest addresses`0x92` and`0x492`. Neither was an OOM. The unchanged guest
executable and gameplay state are separate from these host-renderer failures.
The compact redacted source receipt is
`progress_logs/ps4-port/roi-walls-renderer-crashes.json`.

At upstream base`11557f2eb60b3b00712c8887c30852de7615d6df`, the method returns
requests smaller than1GiB directly. Larger requests assert the starting address
is within the VMA bounds, then clamp to the remaining contiguous mapped span.
The observed addresses establish that the large path was entered; the old log
does not contain the request size or distinguish vertex, index and shader-buffer
callers. See the [upstream source](https://github.com/shadps4-emu/shadPS4/blob/11557f2eb60b3b00712c8887c30852de7615d6df/src/core/memory.cpp).
No invalid-range fallback or assertion suppression is justified by that log.

A separate, concrete producer error is independently reproduced in
`ConstructSharpFetch`: its contiguous-offset optimization ignores whether every
word is a load. An immediate first word defaults to offset0, so following loads
from locations1,2,3 can cause `SingleLoad` promotion. `Fetch` then copies flat
words0–3, replacing the intended immediate word0 with unrelated flat word0.
A synthetic intended null descriptor consequently acquires base`0x92` when that
flat word is`0x92`. Partial-width inputs can likewise copy words that the source
did not provide. These are source-level descriptor-preservation failures;
native attribution to the Walls crashes remains pending.

`patches/shadps4/sharp-fetch-full-load-mask.patch` requires all N descriptor words
to be loads before this promotion. Mixed descriptors retain their existing
immediate/load composition. It also increments shader metadata version6→7:
`InfoPersistent` serializes buffer descriptors, so cached old metadata could
otherwise bypass the corrected constructor. The patch contains no title,
shader or observed-address special case and does not change the range assertion,
buffer binding, game executable, SDK ownership or server state.

The separate `patches/shadps4/clamp-range-observer.patch` adds only diagnostic
logging for large low-address requests and includes size in the existing
assertion message. It records caller category, already fetched descriptor
words, actual initialized load mask/immediate provenance, flat-buffer length
and relevant index operands. It leaves the failure intact. No credentials or
entitlement buffers are logged. The v2 observer supersedes the first
diagnostic whose single-load log normalized its mask rather than retaining the
original mask; no native v1 result is used as evidence. Its binary remains
private and is not the comparison baseline.

All builds live independently on epyc2 under`~/d1-ps4-lab/roi-renderer-clamp/`:

| Binary | SHA256 | Meaning |
| --- | --- | --- |
| `shadps4.range-observer-v2` | `6a952039b3ac86bafee173319e317b2115d7ecdc20abed76074ff188df152bfa` | Accepted behavior plus diagnostics |
| `shadps4.sharp-load-mask` | `0a801cb8f20d326b16581647b928511c78ee4bac00d1d2d1a280a89974b2b511` | Same diagnostics plus the full-mask/cache fix |

Both build, formatting and patch-application checks passed. Ten actual-function
range controls pass for baseline and observer; the source fetch/constructor
harness reproduces two baseline errors and passes eight controls with the fix.
These are bounded CPU/source tests, not native graphics acceptance. The current
Walls profile has pipeline cache disabled, so its immediate comparison rebuilds
descriptors without a cache/config change. Campaign owns the native comparison
and all controls. Restore the accepted binary mount to roll back; original
accepted sources/binary, other services and profile/game/provider/server files
were not changed.

The current cold Map14 trial continues on the accepted binary without a new
range failure. Neither candidate has native acceptance yet; they remain ready
for an operator-owned diagnostic comparison if the blocker recurs.

Cyclone reproduced address `0x492` on the corrected descriptor build with
pipeline caching disabled. The fragment shader's V# came from four consecutive
shader resource table entries (flat offsets 24–27, load mask `0xf`, no
post-op). This instance already satisfies the corrected fetch rule. The
new shader permutation immediately precedes the draw. The SRT observer
records the source addresses of the copied words and compares the cached and
fresh permutation metadata. See the
[Cyclone build and crash record](../progress_logs/ps4-port/roi-wretched-cyclone-renderer-build.md).

Reproduction commands and hashes are retained in
`progress_logs/ps4-port/roi-walls-renderer-controls.json`,
`roi-walls-renderer-observer.json` and`roi-walls-renderer-sharp-fix.json`.
No emulator or game binary is tracked.

The V4 Iron Tomb Warrens trace identifies two CE dumps to the same shader
resource table. Submission 319366 published a buffer descriptor at offset
`0x40`. Submission 319368 overwrote it with sampler words before the paired
DCB from 319366 ran. Its draw read the later words. Original and copied PM4
fingerprints matched for both submissions. The
[command trace and controls](../progress_logs/ps4-port/roi-renderer-ce-de-scheduling.md)
record those joins and the stock Liverpool scheduler's deterministic
same-address reproduction.

The candidate in `patches/shadps4/ce-de-constant-publication.patch`
tries the older graphics coroutine before advancing the global CE FIFO and
gives graphics a turn after each CE increment. The controls confirm that a
blocked draw still receives a publication from a later, CCB-only submission.
Native activity trials establish gameplay coverage for this candidate.
