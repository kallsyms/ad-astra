# Build 56578 measured controller routes

2026-12-01, private `ps4` checkout and authorized epyc2 lab. The campaign
operator retained the Walls controller. The route tool reused the build
56578 owned-player reader and the existing selected-account authority
decoder. It checked the activity connection against the emulator's live TCP
descriptor and used the existing focused Sway window. All movement was through
ordinary keyboard-mapped controller input.

## The Walls Come Down landing

The earlier fresh Walls run measured `(232.13155, -917.48242, 5.99748)` and
`(235.36310, -916.66504, 6.07846)` on the same loaded landing floor after a
completed 1.2-second W hold. This established a safe test surface for another
bounded capture. The observed starting movement direction depends on the
current trial's view and ground.

In the later ordinary Walls launch, client C15 frame 284 reported Current
slice and ordinal 88, hash `e2277a66`, after S04 admission frame 234. The live
body `5dfac05c` started at `(232.13155, -917.48242, 5.99748)`. The campaign
operator exercised the tool using the earlier floor target. The same body and
Current survived all four completed W pulses.

| Hold (ms) | Released X | Released Y | Released Z | Horizontal target distance |
| ---: | ---: | ---: | ---: | ---: |
| 650 | 233.50557 | −916.65631 | 6.01806 | 1.858 |
| 534 | 234.19977 | −916.24005 | 6.03000 | 1.239 |
| 356 | 234.81487 | −915.92035 | 6.02975 | 0.925 |
| 266 | 235.08839 | −915.77875 | 6.02464 | 0.928 |

The observed bearing drifted from the earlier leg. The route rejected the
fourth position as outside the measured corridor. The test demonstrated
awaited release, actual displacement and a guarded stop. The directly
observed poses supply the [Walls route](../../tools/ps4/routes/walls-entrance.json).
The operator continued the mission from the live position. A second input trial
against the updated endpoint remains open.

Six focused tests passed locally and on epyc2. The regressions cover native
Current, pending requests and withdrawal, exact TCP descriptor ownership,
exclusive controller locking, pulse contraction, the final pulse budget and
wrong-direction stops.

## Foundry floor calibration

The raid operator independently ran the [Foundry floor leg](../../tools/ps4/routes/foundry-flat.json)
under Current slice and ordinal 168, hash `811c9dc5`. Native client frame 149
reported Current after the admission in frame 100. The same body `50fac059`
started at `(446.08661, -201.29887, 4.71904)`. Eleven completed W pulses
reached `(453.68750, -209.43753, 4.63010)`, within 0.600 horizontal units of
the earlier measured goal `(453.71735, -210.03632, 4.64872)`. The helper emitted
`reached` and `complete` and exited 0. The trial used the operator's bounded
maximum-vitality assist. No beacon contact was part of the calibration. The
private route receipt SHA-256 is
`946abc4e47b92cf0d52cc0711b6bc40f44d677952c1733097ca9b200e078d0ae`.

## Emulator pad observation

The copybuf64 renderer build ID is `bce4e1c4da487da7142838331b9622b28e8d4fcf`.
Compiled `scePadRead` resolves its current handle to an `Input::GameController`
instance. `ReadStates` returns the current state for single-sample reads, and
`ProcessStates` copies the six axis fields into `OrbisPadData` when the pad is
connected and the ImGui input interception counter is zero. The
[observer](../../tools/ps4/pad_observe.py) uses the owned process and guest
body checks, opens memory read-only, and checks the exact executable mapping,
build ID and instructions before resolving that pad. The Walls trial's
connected handle 2 was in slot 0 and reported neutral left and right
`[128, 128]`, triggers `[0, 0]`, and no interception on body `2bfac165`.

A 15-second passive review of the same body captured 746 samples during
ordinary navigation by its controller owner. On release, left `[0, 255]`
passed through `[50, 205]` and returned to `[128, 128]`. A later press ramped
from `[73, 182]` to `[0, 255]`. The right stick remained `[128, 128]`, triggers
remained `[0, 0]`, and interception stayed false throughout. The private
journal SHA-256 is
`47e6e7cd195c4bc5023464bfb938e6831a516b41520c9ab322f8ba2b61fcef92`.

Wretched Eye's operator independently used the observer on a planned D hold.
The left stick rose `[168, 128]` → `[246, 128]` → `[255, 128]` across three
20 ms observations. It remained at full travel until release and returned to
neutral through the expected intermediate values. The right stick remained
neutral. The transitions agree with the emulator's 33 ms smoothing time.

The Foundry operator requested a longer hold on already measured timed legs.
`max_hold_ms` now opts in to holds of up to 2000 ms on legs of at most 12
horizontal units. The original 650 ms default and all guard checks remain.
Eight route tests passed locally and on epyc2. The extended-hold checks cover
the requested cap, tightening near the goal and the measured distance bound.

## Native camera heading

The [read-only observer](../../tools/ps4/camera_observe.py) re-resolved the
installed build 56578 `observer globals` allocation and native controller-zero
accessor. The pose copier reads eye XYZ and the forward/up basis from that
observer. The helper checks the exact guest instructions, occupied controller
slot and its player-table datum serial, owned player life and a stable
orthogonal basis near the live body.

The Walls operator sampled the blue-catwalk pose on body `2bfac165` before
and after one completed ordinary 100 ms J look pulse. The position remained
exactly `(386.9130249, -796.0476685, 13.1588326)`. Yaw moved from `97.42631°`
to `109.36958°`, a `+11.94326°` rotation, while pitch stayed within `0.00003°`
of `−11.11025°`. The eye was `0.83999` units above the body in both samples.
A deliberately different expected body was rejected. The source eye height
was retained as measured. An ordinary B150 pulse produced the same values.
The same guest observer path also passed on the settled Wretched baseline
body `2efac010` before the renderer comparison.

Private before and after receipt SHA-256 values are
`3ae224b35d91277b234727d4bbe59d4574249b00dc7fb0697f32cae1f5e873dd` and
`170feffb2648d38ca7b1368e7cfdc736c845e65412b8767fecd3da0a88d084a5`.

## Persistent Wayland keyboard

The [session helper](../../tools/ps4/wayland_keyboard.c) opens one standard
Wayland virtual keyboard and installs its XKB map once. It waits the qualified
700 ms before accepting its first pulse. Each bounded pulse sends explicit
key-up, waits for the compositor to acknowledge the event stream, and settles
for 120 ms before the host proceeds. The Python route adapter checks the
existing controller lease, focused client, owned activity and body across
each call. The helper closes the session after a missed acknowledgement.

An isolated headless Sway surface used the accepted emulator build's SDL3
library. W and X arrived together, X was released after 101 ms, and W after
501 ms. V, J, L, A, S and D all produced the expected SDL down/up pairs over
the same device. A 500 ms hold acknowledged in 620 ms. Closing an actual
`docker exec -i` command pipe during a separate long hold delivered both
key-up events and the helper exited in 15 ms. No emulator or game was loaded
in either isolated test.

The raid operator separately tested the session on native Foundry Current168,
body `48faca4a`, before arming the collection timer. A W750 command with the
X prefix acknowledged release and moved the same body from
`(456.874, -214.651, 4.751)` to `(458.268, -216.148, 4.784)`. The passive
399-sample emulator receipt shows left stick `[128, 0]` returning to neutral
`[128, 128]` with the right stick and triggers neutral throughout. The session
exited cleanly. This measured floor leg was outside the beacon contacts. The
private native pad receipt SHA-256 is
`bda784fc37eff12ead204e84e4710f6933a2c847c7f34989d2d2528c585509ed`.
Ten route tests passed locally and on epyc2.
