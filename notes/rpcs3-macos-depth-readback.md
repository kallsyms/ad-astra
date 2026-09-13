# Mac Tower fog: normalized depth readback

The September 13 headless Mac run reproduced the Tower disappearing behind
white rectangles and blue-grey fog. The verified cause is RPCS3's handling of
normalized depth on the MoltenVK path. Restoring the guest depth range before
D24F packing removes this artifact. It does not resolve every Mac material
artifact: colored chest speckling remains in the character preview.

A subsequent fresh Linux/Mac inventory comparison confirmed that the Mac chest
rainbow remains after rotating away/back and eight further rotation sweeps.
Linux lacks that pattern. Neither run reproduced the older whole-body drift
toward red during the sequence; do not claim that historical temporal issue is
fixed from this negative result. See the
[preview comparison](../captures/rpcs3/analysis/20260913-macos-preview/README.md).

## Pipeline comparison

Compared live Tower spawn on Apple M2/MoltenVK with live Tower spawn on
a7950x/NVIDIA Vulkan. Linux was captured with RenderDoc; Mac intermediate
textures were read through the custom renderer, with guest-memory samples
through PINE/LLDB. Both used the same spawn and view direction, but separate
sessions and frames, so this is a stage/semantic comparison, not a pixel-exact
frame comparison.

| Stage | Linux | Mac before correction | Mac after correction |
| --- | --- | --- | --- |
| Native geometry depth | Large guest-range floats, up to about `7.79e32` in the captured frame | Varied normalized floats in `[0,1]` | Still normalized, as required by this backend |
| Derived distance input to lighting | Median `11.30`, p90 `79.71` | Median and p90 approximately `56005` | Median `10.93`, p90 `79.07` |
| Lighting/fog output | Visible plaza | White rectangles and blue-grey obstruction | Visible plaza |

Linux's main lighting draw is RenderDoc event **10541**. Its R32F distance
input is resource 271662 (input 01). The corresponding Mac input is guest
texture slot 2, address **`0x341bf000`**, dimensions **1024 × 624**. Guest
memory contains big-endian float32; native texture dumps contain little-endian
float32. Native Linux D32S8 dump texels occupy eight bytes: inspect the depth
float in each texel, not the stencil bytes as a second depth sample.

The pre-fix full Mac distance buffer contained only three distinct values near
the far-plane distance `56005`. The source geometry depth was varied, locating
the divergence between geometry depth and the derived lighting input. The
corrected input contained 103,759 distinct values in the sampled frame.

## Why the code was wrong

Native Linux supports `VK_EXT_depth_range_unrestricted`. The Mac backend used
here does not. RPCS3's existing local fallback applies an inverse viewport
transform, storing normalized depth in its native D32 target. This loses the
guest representation unless the scale/bias are restored at readback.

The custom source already retained the depth-write range on render targets and
could reconstruct depth in the compute gather:

```text
guest_depth = fma(normalized_depth, scale, bias)
packed_d24f = f32_to_d24f(floatBitsToUint(guest_depth))
```

Tower's observed scale was about `1.03846e34`, with zero bias. However, the
generic `vk::copy_image_to_buffer` path used by typeless copies/blits did not
recover this metadata from the source render target. It packed normalized
depth bits directly. Destiny's subsequent depth decoding then produced the
nearly constant far-plane distance consumed by lighting/fog.

A first attempt to pass the range only from framebuffer DMA did not fix the
scene: the destination texture section in this path is DMA context, even though
the source image is a render target. The correction belongs at the shared
image-to-buffer boundary, based on the **source image**.

## Implementation and validation

`vk::copy_image_to_buffer` now copies its requested options, checks whether a
D24F source is a `render_target`, and fills any missing transform from that
target. Explicit caller options take precedence. Reconstruction happens before
the existing D24F packing. Native unrestricted-depth backends retain their
existing behavior because their render targets do not enable this transform.

The consolidated implementation is preserved in
[`macos-normalized-depth-readback.diff`](../patches/rpcs3/macos-normalized-depth-readback.diff).
It includes the prior local inverse-viewport/metadata/compute plumbing needed
by the new common-path hook. It applies to RPCS3 commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`; it is not a dump of the heavily
modified custom source. Apply-check passed against clean baseline files. Live
build/testing used the existing custom tree, not a standalone clean-tree build
of that consolidated patch.

The isolated new hook is also available as
[`macos-depth-readback-source-hook.diff`](../patches/rpcs3/macos-depth-readback-source-hook.diff),
relative to the pre-task custom source with those prerequisites already present.

Same-process verification disabled only the new source-metadata hook, waited
for the distance buffer to change, and captured the fog. Re-enabling it restored
both plausible distances and the visible plaza without moving the character.
The temporary disable gate and new dump instrumentation were removed after
this test. A run without GPU dump probes remained stable for over ten minutes,
including Tower dwell, a camera turn, and opening the character menu.

After cleanup and rebuilding, a fresh headless process again loaded the Tower,
retained correct distances, and passed screenshot checks at 5, 30, and 65 seconds.

No Destiny shader microcode workaround or replacement MoltenVK driver was
enabled for this result. Prior graphics experiments remain in the custom tree;
the isolated off/on result establishes the effect of this particular fix.
This validates the observed single-sample D24F path, not all MSAA, mixed-range,
or scaled helper-image cases. The separate preview speckling is still visible.

Screenshots, distance samples, and provenance:
[`captures/rpcs3/analysis/20260913-macos-depth-readback/`](../captures/rpcs3/analysis/20260913-macos-depth-readback/README.md).
Run history: [`2026-09-13-macos-tower-pipeline.md`](../progress_logs/2026-09-13-macos-tower-pipeline.md).

The Vulkan depth-range restriction is documented in
[VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html)
and [VK_EXT_depth_range_unrestricted](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_range_unrestricted.html).
