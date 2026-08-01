# 2026-07-01 RCB copy-path rule-out (character preview, Exo Titan)

Differential test proving only VK_EXT_attachment_feedback_loop_layout renders the
D1 character preview correctly. Copy-based sampling (Strict Rendering Mode) and
every compression/layout workaround fail even on native NVIDIA.

| shot | config | result |
|---|---|---|
| nvidia-loopson-CORRECT-baseline.png | NVIDIA, loops-on, strict-off | CORRECT |
| nvidia-loopsoff-strict-t0.png | NVIDIA, D1_DISABLE_FBO_LOOPS=1, strict-on | RED |
| mac-strict-t0.png | MoltenVK (no loops), strict-on | RED |

NVIDIA loops-off/strict-off (RED) captured earlier under a7950x fixloops shots.
Conclusion + mechanism in progress_logs/2026-06-13-rpcs3-graphics.md
(2026-07-01 "later 3") and notes/rpcs3-graphics.md.
