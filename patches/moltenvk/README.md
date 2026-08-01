# MoltenVK Patches

`d1-attachment-feedback-loop-layout.patch` adds experimental macOS 26 support
for `VK_EXT_attachment_feedback_loop_layout` to MoltenVK. It was developed and
tested against MoltenVK commit
`458870543b9bcf6b0edd6f90aaa776707b310d96`.

Apply it from a checkout at that commit:

```sh
git apply /path/to/d1/patches/moltenvk/d1-attachment-feedback-loop-layout.patch
```

The patch advertises the extension and feature only on macOS 26 or newer,
accepts the feedback-loop image usage, maps it to Metal shader-read usage, and
translates feedback barriers to Metal render-target or queue-stage barriers.
Apple tile GPUs restart the Metal render pass at the dependency because Metal
does not expose Vulkan's same-pass attachment feedback semantics.

The extension probe passes on the Apple M2 and RPCS3 enables the extension, but
the Destiny character preview still corrupts without RPCS3's scoped shader
fallback. Use this fork together with
`patches/rpcs3/d1-preview-material-rainbow-fix.patch`.
