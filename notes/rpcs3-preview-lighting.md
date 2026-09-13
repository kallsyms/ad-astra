# Character-preview lighting

The September 13 investigation found a shared RSX stencil problem in addition
to the separately fixed character-atlas readback corruption. The additional Mac darkness came from a deferred depth copy described with
the wrong numeric format. Both are now corrected in the live inventory view.

## Shared stencil failure

Destiny issues stencil-only light-volume draws with fragment-program register
1 (local-memory offset zero), no color writes, and shader control 0x03000000.
The bytes at that program address are not valid microcode. The custom decoder's
invalid-program fallback emits discard, incorrectly suppressing the stencil
pass. In the Linux reference, events 819/830/869 use that fallback. At pixel
(500,180), stencil should change from 0x24 to 0x34 before light event 850;
instead, bit 0x10 stays clear and the light is rejected.

Replacing only OpKill with OpReturn in the captured fallback shader restores
the lighting. The implementation avoids decoding an unobservable program:
when all active color writes, depth export, KIL, alpha testing/coverage, and
texture alpha kill are disabled, it supplies an empty fragment program while
preserving fixed-function depth/stencil operations. Changes to eligibility
invalidate fragment program state. A fresh Linux inventory run with this
implementation restores the lighting without an invalid-program override.

Separately, valid KIL instructions must honor shader-control bit 0x80.
The physical PS3 runs the rest of a valid shader when this bit is clear,
including color and stencil writes. Legacy RPCS3 previously discarded anyway.
The decoder now gates KIL on that bit. The interpreter already selects its
WITH_KIL variant from the same bit.

The asset-free `tools/rsx_stencil_repro/` version 7 checks six combinations of
valid shaders, KIL control, and color-write state. Corrected Linux matches the
physical PS3 byte-for-byte; original Linux fails three measurements. The
no-output optimization also passes the six cases. Earlier null-program
experiments are not part of the checked-in test; one depth-write variant hung
hardware and required a restart.

Patches:

- `patches/rpcs3/rsx-honor-fragment-kill-control.diff`
- `patches/rpcs3/rsx-depth-stencil-no-fragment-outputs.diff`

Both apply to clean RPCS3 commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd` (use
`git apply --ignore-whitespace` where baseline files have CRLF endings).
Live verification used the existing custom builds, including their prior
atlas fixes. Evidence is under
`captures/rpcs3/analysis/20260913-preview-darkness/`.

## Deferred depth-copy format mismatch on Mac

The source and bound depth target are the same render target at `0xcf400000`.
It contains normalized native floating depth near 0.0162 at the sampled point.
The deferred framebuffer-feedback copy requests format `0x90` (integer D24),
while the source is floating D24. The typeless transfer correctly packs guest
D24F bits and exposes those bits as normalized integer D24, around 0.91.
This is an intentional representation change, not stale depth data.

`process_framebuffer_resource_fast` selected the source's `format_class`
whenever `force_convert` was false, even if a feedback copy was required.
The allocated image uses `attr2.gcm_format`, so its descriptor wrongly called
an integer-depth copy floating depth. `get_current_fragment_program` then set
DEPTH_FLOAT, and the lighting shader reconstructed the packed bits using the
wrong numeric interpretation. The decoded position fell outside the light's
range, producing zero distance attenuation. Constant-output and shadow probes
ruled out raster rejection and shadowing.

The correction classifies the deferred copy from `attr2.gcm_format` regardless
of why the copy was requested. Direct views still describe their source.
Linux used a direct view in this comparison; the Mac feedback path needed a
copy, exposing the mismatch. The change belongs in shared RSX texture-cache
metadata, not MoltenVK shader compilation.

Patch: `patches/rpcs3/rsx-describe-copied-depth-format.diff`. It applies to the
same upstream commit as the shared stencil patches. The live custom Mac build
also retains the previous normalized-depth readback correction, which makes
the typeless transfer restore the guest D24F bits correctly.

Same-process A/B/A validation: destination-format metadata gives a properly
lit preview; restoring only the old source-format metadata makes it dark;
re-enabling the correction restores illumination. Eight seconds were allowed
between toggles, with no controller movement. Images and provenance are under
`captures/rpcs3/analysis/20260913-preview-darkness/`. The corrected Mac view
visually matches the corrected Linux view; these are separate live frames,
not a claim of pixel-identical output.

Experimental shader-side normalization and depth-copy barriers were removed.
Neither was the correction for this copied-image path. A fresh headless run of the final build, with the diagnostic toggle removed,
passed initial inventory, right/left rotation, and a further 30-second idle.
Fresh native screenshots remained correctly lit and free of the prior atlas
rainbow; PINE reported running. This verifies the observed preview defect,
not every possible scene or historical intermittent artifact.
