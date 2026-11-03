# Camera controls — native receipt, 2026-10-26

The diagnostic camera input angles have a native A/B/revert witness in the
isolated epyc2 row-3 Tower trial. This result concerns the local diagnostic
helper; it does not establish a server-published camera or FOV field.

Semantic IDs are `ENV.TOOL.actor_snapshot.angles`
(`sym_3bae5ccba27ae455e5434032`) and `ENV.TOOL.pose_snapshot.forward`
(`sym_8a608c9abd9766ade54fa364`). The complete individual measurements are in
`camera-controls-measurements.json`; file hashes and original remote evidence
paths are in `camera-evidence-hashes.json`.

| Controlled input | Original | Treatment | Opposite | Reverted |
| --- | --- | --- | --- | --- |
| Yaw, radians | 1.5472544431686401 | +0.5 | -0.5 | Original |
| Pitch, radians | 0 | +0.25 | -0.25 | 0 |

All six writes returned `applied` through the unchanged guarded
`tools/rpcs3ctl.py memory actor --physics-component auto` helper. They retained
PID170/start1072606428, the supported executable UUID, following-camera mode0,
full player owner1073446921, and root
`[-0.35986384749412537,-39.13939666748047,-1.3117955923080444]`.
The actual input address was `0x3068f588`; each journal records the two exact
float32 writes, before/after actor/physics/camera values, ownership checks and
successful readback. No position or clock field was written.

Independent trigonometric evaluation of each requested angle predicts
`(cos(yaw)*cos(pitch), sin(yaw)*cos(pitch), -sin(pitch))`. Euclidean error against
the actual native output forward vector was at most `7.166e-7`. Positive yaw
rotated the view left around the stationary Guardian, while the opposite yaw
rotated right. Positive pitch visibly looked down at the stairs; negative pitch
looked up at the tower and sky. Both reversions restored the original framing.
The original screenshots were reviewed together in
`rpcn34-baseline/shots/camera-controls-review.jpg` on the owned NAS evidence
root. Rendering, native actor ownership and the mathematical output agree.

Before intervention, four untouched samples over30 seconds retained the exact
camera output position, forward and up vectors. Their screenshots preserve
ordinary animation/lighting drift independently of the angle controls.

| Separate observation | Measurement / limit |
| --- | --- |
| World/bubble | Fresh native Current24 on the activity stream; same Tower lifetime during controls. |
| Actor root | Constant position above; same actor, physics body and owner in each write journal. |
| Received S01 timestamp | Not sampled during each angle intervention; subsequent narrow receiver observation is separate evidence. |
| Activity-relative clock | Native cached-clock ready flag0; current TLS fallback clock is unavailable through this PINE probe. No wall-clock substitution. |
| Baseline | Frozen source digest `c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659`; original server SHA `dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f`; RPCN34 custom runtime SHA `fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a`. |

This receipt does not promote world XYZ, quaternion, velocity, FOV, camera mode2
or mode4, clock units, or sky timing to visually verified. Those remain separate
cases. Brightness4 and Language-Based subtitles were held fixed.
