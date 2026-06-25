# RPCS3 Graphics Corruption

This note tracks the current model for Destiny 1 Tower graphics corruption in
the local custom RPCS3 build. Chronological run details live in
`progress_logs/2026-06-13-rpcs3-graphics.md`.

## Current Kept State

- Use the custom RPCS3 build under `.d1/rpcs3-src`, not stock RPCS3.
- Keep WCB and RCB enabled.
- Keep `Read Depth Buffer`, `Write Depth Buffer`, and `Force High Precision Z`
  enabled for Tower graphics work.
- Kept local RPCS3 rendering fixes/diagnostics include:
  - scoped same-format blit-destination reuse for the `0x341bf000` and
    `0x3442f000` ranges,
  - fragment NaN/Inf output sanitization,
  - the four-hash `_builtin_div` guard for `0x21f3d8a3f3e4553a`,
    `0xa8c1594860c3ad64`, `0xbd1f89fe333d205`, and
    `0x9c293da6b59f2dd3`,
  - `D1 low tower draw diag` with ten texture slots.
- VERIFIED haze fix (2026-06-24): the `0x5c7612497184214a` tonemap white-point
  floor (`max(_fetch_constant(22).xxxx, vec4(1.0))`) plus `5c761` in the
  `_builtin_div` guard. Confirmed at a live stable Tower: the heavy blue Plaza fog
  is removed and colours are mostly natural with no whole-scene rainbow. Residual
  HDR specular sparkle on the floor and some centre bloom remain (separate
  specular issue, not the fog). Evidence:
  `captures/rpcs3/graphics/20260624-whitepoint-haze-fix-VERIFIED/`.
- Plaza verification is now possible via the brute-force harness
  `.d1/runlogs/graphics-tower-20260624-verify/retry_plaza.sh`, which retries
  launches until the client sustains the stable `kind=0x06` branch and then
  captures. Use it to verify any future Tower-Plaza shader change.
- VERIFIED fly-in ship fix (2026-06-24): the launch/fly-in tonemap shaders divide
  scene colour by an auto-exposure scalar (`colour / x.wwww.x`); in dark space
  that scalar is ~0 (const-upload-as-0 bug) and the ship explodes into a
  per-channel rainbow. The fix floors that denominator
  (`_builtin_div(h0, h2.wwww.x)` -> `(h0 / max(h2.wwww.x, 1.0))`) for
  `8714d7725ea698d3`, `3b032b00c4ad4c3b`, `2f538bac6cf31304`,
  `17ea0189433a5c6a`, `9dde82a2048b9f6`. No-op when luma is high, so the orbit
  ship and lit Tower are unchanged. Confirmed: ship renders as a dark silhouette
  with engine glows; Tower haze fix still intact. Evidence:
  `captures/rpcs3/graphics/20260624-flyin-ship-tonemap-floor-FIXED/`.

These make the Tower Plaza recognizable, but they do not fix all corruption.

## Current Broken Symptoms

- The **orbit** ship at Set Destination is essentially fine. The multicolored
  "rainbow speckle" on the hull is the Destiny **cursor reticle**, not corruption;
  the two-hash orbit guard (`21f3`, `a8c159`) is holding for the static orbit.
- The **fly-in/travel** ship rainbow (after pressing Launch) is now FIXED (see
  Current Kept State - tonemap exposure-denominator floor). The black band below
  the ship was mostly legit dark space. Before/after:
  `captures/rpcs3/graphics/20260624-flyin-ship-tonemap-floor-FIXED/`.
- Tower Plaza heavy blue-gray fog is now FIXED (white-point floor on `5c761`).
  Before: `captures/.../20260624-current-build-baseline/03-tower-plaza-foggy-fulldesktop.png`;
  after: `captures/.../20260624-whitepoint-haze-fix-VERIFIED/`.
- Remaining (minor, separate): a localized specular sparkle on the Plaza floor
  and some centre bloom.
- Blind per-shader output zeroing has repeatedly failed to isolate the problem
  and often destroys load-bearing composite passes.

## Blocker: Plaza launch stability

Tower-Plaza shader changes cannot currently be visually verified because the
Tower world `baboon`/`porpoise`'s within ~1s of the Plaza rendering on almost
every run. The 2026-06-24 baseline run was the only one to hold the Tower for
minutes (RSX tower diag through `0:08:55`); it completed the launch flow with a
clean `status: ok`. Every later run had the marginal `select_titan_launch_tower`
step-32 "failure" (cursor at the LAUNCH similarity threshold, launch fired but
degraded) and baboon'd in seconds. Warm vs cold shader cache made no difference.
Fixing this clean-launch / activity-branch race is the prerequisite for Plaza
graphics iteration. `5c761` is confirmed to draw before the baboon, so the path
does reach Plaza; it just does not hold.

## Active Lead (haze root cause localized)

The Plaza haze is produced by `0x5c7612497184214a`, the fullscreen fog +
material/tonemap combine that writes FP16 `1024x624` to `0xceb60000`. On
2026-06-24 a blanket `_builtin_div` guard on this one shader was evaluated at a
live Plaza for the first time (verified frame
`captures/rpcs3/graphics/20260624-5c761-divguard-haze-removed-lighting-broke/5c761-blanket-divguard-plaza.png`):

- It **removes the haze** (Tower structures/buildings/trees become clearly
  visible instead of uniform blue-gray fog),
- but **breaks the colours into magenta/green/rainbow** (worst on the floor),
  because the same shader also does the material/tonemap combine.

So fog and lighting are intertwined inside `5c761` and a blanket div->0 guard is
not the fix. The lighting break is the luminance-normalize divide on the
`h2 / h1.wwww.x` line, where
`h1.w = max(dot(h2.xyz, _fetch_constant(20).xyz), _fetch_constant(22).xxxx)` -
a Reinhard-style `color / max(luma, whitepoint)`. The leading hypothesis is that
`_fetch_constant(22)` (the white-point floor) uploads as 0 in RPCS3 but is
nonzero on RSX, so the denominator is pervasively 0 and the unguarded
Inf/NaN is what RSX-correct lighting relies on. The other `5c761` divides are
bounded or only Inf at the horizon, so `743` is the pervasive blowup.

Applied fix (in the current build, NOT yet visually verified at Plaza): add
`5c761` to `d1_should_guard_screen_space_div` (bounds its fog divides) AND floor
the tonemap white-point - rewrite the generated GLSL
`max(h1.xxxx, _fetch_constant(22).xxxx)` to
`max(h1.xxxx, max(_fetch_constant(22).xxxx, vec4(1.0)))`. This bounds the
`h2 / max(luma, const22)` tonemap divide without zeroing it (zeroing is what
produced the rainbow), so it should remove the haze and keep colours. ~10 launch
attempts could not hold a Plaza long enough to confirm it (world-session baboon,
see Blocker). If a verified Plaza later shows rainbow, decode/adjust `const22`.
An alternative `except-743` variant (guard fog divides, keep the `743` divide
raw) is documented in the 2026-06-24 progress-log entries.

## Next Useful Work

1. Fix Plaza launch stability (see Blocker) so a clean control holds the Tower
   for >30s. Until then, Tower-Plaza shader changes cannot be visually judged.
2. Decode `5c761` `_fetch_constant(22)` / `_fetch_constant(20)` from the live
   fragment constant buffer or `.fp`. If `const22` is 0, supply/floor the correct
   white-point so the `h2 / h1.w` tonemap divide is bounded WITHOUT zeroing it
   (zeroing is what produced the rainbow); that should remove haze and keep
   colours.
3. Once Plaza is stable, evaluate the ready `except-743` candidate.
4. Independently (no Plaza needed), identify and guard the fly-in fullscreen
   atmosphere/ship shaders behind the travel black-band/rainbow; the orbit
   `21f3`/`a8c159` guard does not cover them.

The detailed evidence is in the 2026-06-24 addenda of
`progress_logs/2026-06-13-rpcs3-graphics.md`.
