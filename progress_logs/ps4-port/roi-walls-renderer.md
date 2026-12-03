# 2026-12-02 UTC: isolated Walls renderer range investigation

Parent assigned the two reproducible ordinary-view exit139/non-OOM failures
while campaign retained the controller. Both accepted9a5b client failures were
at `GpuComm memory.cpp:111 ClampRangeSize`:05:30UTC base`0x92`, and05:39UTC
base`0x492`. The last visible positions differ and neither attempt used assists.
Original full consoles remain private; the durable receipt contains only
selected renderer/assertion lines. The last compiled shader/pipeline is kept
as proximity evidence, not mistaken for the faulting caller.

I copied the accepted source and cached build independently into
`~/d1-ps4-lab/roi-renderer-clamp/`. No shared or active emulator build, service,
game, profile or provider was changed. Original accepted binary SHA remains
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79`.
The accepted AppContent, vector-class, texture and command-buffer changes remain
byte-identical in the new builds.

The original source retains the upstream large-range assertion. Without a core
or caller/size operands, the two old assertions cannot identify which of its
three renderer callers supplied the request. I built a separate observation
patch preserving the assertion and return algorithm. The v1 log normalized a
SingleLoad mask, which would obscure the producer hypothesis below; I requested
a hold and built v2 retaining the actual source mask and
initialized immediate/offset fields. Its exact patch and provenance are tracked;
the old private v1 binary is not the A/B baseline.

Source inspection found a concrete optimization error in `ConstructSharpFetch`:
mixed immediate/load inputs can pass offset-contiguity and become a full memory
copy. The actual source function/Fetch harness reproduces replacement of an
intended immediate zero with unrelated flat word`0x92`, plus a partial-width
copy error. A minimal all-N-load-mask guard passes all eight word-preservation
and invalid-input controls. This is not an observed native descriptor or a
claim that the exact Walls crash has already been attributed.

The fix-only patch also increments shader metadata6→7 because buffer descriptors
are serialized in `InfoPersistent`. The existing loader rejects the older
version before deserializing that metadata. Current Walls cache configuration
is false, independently inspected without modification. No broad renderer,
invalid-address fallback, null substitution, assertion bypass, title/shader
special case or guest patch was added.

Builds used the cached `d1-ps4-lab:build` container with networking disabled and
only the independent `/src` and`/build` mounts. The source/fixture controls, two
complete builds, clang-format18 dry-run and patch-application checks passed.
Test harnesses remain outside the upstream source tree. No binary is tracked.

Runnable handoffs to campaign/parent:

- Observer v2:`roi-renderer-clamp/shadps4.range-observer-v2`,
  SHA`6a952039b3ac86bafee173319e317b2115d7ecdc20abed76074ff188df152bfa`.
- Same observer plus fix:`roi-renderer-clamp/shadps4.sharp-load-mask`,
  SHA`0a801cb8f20d326b16581647b928511c78ee4bac00d1d2d1a280a89974b2b511`.
- Restore the accepted9a5b binary mount to roll back. No other state change is
  required. Campaign controls the clean native comparison and preserves earned
  progression independently.

Tracked artifacts are `patches/shadps4/clamp-range-observer.patch`,
`patches/shadps4/sharp-fetch-full-load-mask.patch`, the four compact
`roi-walls-renderer-{crashes,controls,observer,sharp-fix}.json` receipts, and
`notes/ps4-renderer-ranges.md`. Native caller/mask evidence and actual crash-free
yard traversal remain pending at this source/build handoff.

Campaign later confirmed the cold Map14 trial remains on accepted9a5b under the
parent's instruction to keep that build unless the renderer blocker recurs.
No new ClampRangeSize failure had occurred there, and neither v2 nor the fix had
been used natively. Actual Golden Gun/F1 combat receipts in that accepted run
remain separate from this renderer source investigation. No restart or extra
renderer trial was requested or initiated by this lane.
