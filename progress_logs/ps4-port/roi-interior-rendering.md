# 2026-12-02 UTC — PS4 interior rendering diagnosis

Both owned trials used the same copybuf64 shadPS4 0.21.0 build with RADV 25.2.8
and a headless Sway output. The active profiles had GPU buffer copies enabled.
HDR, FSR, fast shader math, and GPU readbacks were disabled. Wretched Eye's
operator verified the ordinary in-game brightness change from 4 to 7. The
interior remained dark.

## Frame observations

The central world crop uses 15–85% of frame width and 19–73% of frame height.
Each baseline capture is 1280×720. Percentages count pixels with all RGB
channels exactly zero. Wretched death views are close temporal comparisons
from the same area. Walls first- and third-person views at the blue catwalk
are from the same body position.

| Captured view | RGB zero | Median maximum channel |
| --- | ---: | ---: |
| Walls outdoor green panel | 47.92% | 3 |
| Walls interior stairs | 99.96% | 0 |
| Walls interior with Ghost open | 98.00% | 0 |
| Walls blue catwalk first-person | 97.95% | 0 |
| Walls blue catwalk third-person emote | 95.10% | 0 |
| Wretched lower interior live | 29.14% | 2 |
| Wretched lower deathcam | 0.00% | 171 |
| Wretched upper interior live | 94.03% | 0 |
| Wretched upper deathcam | 0.00% | 141 |
| Wretched third-person emote | 90.74% | 0 |

The live dark areas persist in emote views. A display adjustment can expand
the lower interior's existing dim pixels. Exact-zero areas contain no color
detail for such an adjustment to restore. Deathcam visibly displays scene
geometry and, in Wretched Eye, actors. The available frames establish a
rendering difference by game state, with lighting and post-processing still
to be separated.

## Source-qualified volume copy correction

Walls logged three instances and Wretched Eye one instance of
`Coercing copy 2D source layers 2 to 3D destination depth 32`. Foundry also
logged this promotion. The existing leading-slice texture cache patch
initializes the full destination volume and copies GPU-written leading data.
In this mixed-dimensional path, `SanitizeCopyLayers` increases the source
count to 32, and `Runtime::CopyImage` uses that count for both the source range
and copy depth. The source was allocated with two layers. Vulkan requires
the copied source layer range to fit the source allocation and the copied depth
to match the copied layer count. [Vulkan copy requirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage.html)

The [candidate patch](../../patches/shadps4/0004-volume-copy-leading-layer-bounds.patch)
changes `Runtime::CopyImage` for 2D-array to 3D copies. It uses the smaller of
the allocated source layer count and destination mip depth.
An isolated CPU lavapipe test initialized two green source layers and a red
32-slice destination. With the corrected transfer all 32,768 pixels matched
the two green and 30 red expected slices. The old region fails the source
layer-range check before submission.

The candidate compiled one replacement `vk_runtime.cpp` object with the
existing Release flags, then relinked it with the accepted build's other
objects. Both original source and build mounts were read-only during that
work. The accepted binary SHA-256 remained
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79`.
The candidate SHA-256 is
`ed0263147630d14e0f24e1cf73458a9078cc1fafaf080d5df1df5a47d0c9a1a6`,
ELF build ID `88203f29bc1495452cc7b5f44cfe6f53e9462647`. A matched native
interior A/B is needed to establish the candidate's effect on visibility.

## Native renderer comparison

The Wretched Eye operator booted the baseline and candidate against the same
prepared earned continuation, server and emulator settings. The cold camera
receipts show the same position, yaw and pitch, with eye positions within
3.5 mm. The central crop measured 17.23% exactly black on baseline and 14.75%
on candidate. Dark rock and weapon surfaces were still visible as black in
both observations. The later candidate interior view still contains large
black areas. The interior captures differ by 0.492 units of body position,
4.47° yaw and 1.70° pitch, with live combat exposure, so the interior pixel
percentages cannot be attributed to the patch alone. This comparison did not
establish a visibility recovery.

The separate original-renderer Walls trial then supplied a spatial control
in Current16. Ordinary standing movement carried the same body from
`(337.489, -795.937, 13.036)` to `(353.087, -796.206, 13.044)` while yaw
stayed at `−0.99506°` and pitch at zero. The first blue-catwalk frame has
14.14% exact-black world pixels and a median maximum channel of 160. The
second has 98.87% exact-black pixels and a median of zero. The spatial change
supports investigating the local lighting or visibility data. The specific
missing producer remains unidentified.
