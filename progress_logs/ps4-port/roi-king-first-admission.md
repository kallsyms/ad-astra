# 2026-12-01 — King first-scene admission review

On build56578 with corrected provider-authorized offers and a disclosed ordinary
level40/Light300 equipment fixture, King passed native pre-activity video,
activity-host setup, `initial_slice_set_loading`, `physics_join` and `in_world`.
The controller owner observed the snowy landing scene and real ordinary
movement: W900ms changed position from approximately
`(-98.7358,-79.2260,0.4464)` to `(-103.2090,-78.4646,0.4849)`.
The HUD read “Capture Vostok Observatory.” This is scene/control acceptance,
not campaign combat or completion acceptance.

Read-only activity trace decoding independently confirms requested/current
slice9, normal withdrawal/reload, and the post-cinematic switch to slice8,
followed by client state5 and idle0. Those are the installed map1/state1 opening
and map1/state0 gameplay entries. The installed opening F6 is mission registry
`898e3eb8`, slot0, phase `ddde0f44`; the distinct ending F6 is state2. The common
registry `4786c0e0`, lifetime3 and players5..20 match the working Guardian intro
layout. There was no source-backed King startup correction to make.

The earlier Tower negative remains a different, unresolved admission path:
correct scenario entry was delivered and native Current24 settled, but no local
body/Ready/Started followed and the client timed out entering prologue filler.
Tower uses Idle initial load; King and the successful Guardian intro use the
explicit cinematic membership-load handshake. The Tower result did not justify
changing King's source indices or generic admission semantics.

The current default spawn hash `811c9dc5` remains an unresolved physical-start
boundary. The controller owner described upper-temple stairs rather than an
obvious gondola-base start, and weapon/ammunition presentation was still being
checked. Correct slice admission does not prove the named player insertion or
safe combat start. Campaign received this narrower follow-up: join installed
player-spawn groups or the actual cinematic-exit spawn producer before proposing
an override; do not infer a coordinate hop or different map from the screenshot.

The live prefix metadata, source scene identities, sanitized Current references
and accepted/remaining boundaries are in
[`roi-king-first-admission.json`](roi-king-first-admission.json). Its trace hash
identifies the bytes read at that moment, not a final closed run. Private bulk
media/traces remain in the controller-owned `roi-king-gameplay` trial. This
review made no server/game changes and used no controller or memory operations.
