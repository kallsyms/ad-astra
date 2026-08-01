# MoltenVK attachment-feedback final verification

This directory preserves the final visual evidence from the 2026-07-26
MoltenVK/RPCS3 run.

- `orbit-final.png`: orbit after the deterministic character-select flow.
- `preview-rotated-t10.png`: character preview ten seconds after rotation.
- `preview-rotated-t70.png`: the same view after a further sixty-second hold.

The custom MoltenVK fork advertised
`VK_EXT_attachment_feedback_loop_layout` v2 and its feature probe returned
`extension=yes`, `feature=yes` on Apple M2. RPCS3 logged that it enabled the
extension and compiled all 18 known material hashes through the MoltenVK-only
`col1.w = 1.0` fallback.

The preview remains stable between t+10 and t+70 with no runaway body-wide
red/rainbow accumulation. It is still darker and more metallic than the
correct native NVIDIA/Vulkan reference; this is the previously documented Mac
workaround state, not full lighting parity.

Source patches:

- `patches/moltenvk/d1-attachment-feedback-loop-layout.patch`
- `patches/rpcs3/d1-preview-material-rainbow-fix.patch`
