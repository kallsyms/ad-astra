# Earned strike travel checkpoints

Four reconstructed strike scripts interrupt on an owned solo death after an
encounter finishes but before its native Current scene changes. Their policies
previously rejected that travel phase, and their retry handlers did not restore
the earned exit after a fresh scene constructor. The repaired intervals are:

| Strike | Still-owned Current / scene | Earned completion | Restored travel |
| --- | --- | --- | --- |
| Shield Brothers | 96 / hold | Corroborated fixed Goliath death | Deck objective, open deck door, retired tank adds |
| Winter's Run | 48 / dock | Opening clear, Ghost interaction, three completed defense waves | Travel objective, open exit, inactive terminal |
| Will of Crota | 72 / terrestrial | All indoor and outdoor defense stages | Jovian objective, disabled lasers, both earned doors open |
| Fallen S.A.B.E.R. | 120 / warsat | Qualified native capture ownership transfer | Shore Ghost objective; earned Scan restores the open hatch and bunker travel |
| Fallen S.A.B.E.R. | 128 / bunker | Defense, destroyed coolant, accepted charge deposit | Arena objective, earned exits open, coolant/carry and holder authority inactive |

An unfinished encounter retains its previous reset boundary: Shield restarts
the tank, Winter restarts the dock opening, Will restarts the indoor defense,
and SABER restarts the Ghost capture or bunker defense. Completed travel
restores completion effects without admitting those encounters again. Retry
must match the current scene and its next epoch. Actual next-scene admission
transfers checkpoint ownership; an old source retry cannot rewind it.

SABER capture completion is independent of its maximum countdown. Current
feedback must match the published receiver generation, request/reset revisions,
authored filter and selected player team, and show a nonlocal owner followed by
a local owner in the same scene, observation and connection lifetime. Fraction
100% alone and timer expiry cannot earn the travel checkpoint. The retained
205-second occupied maximum, all-player pause behavior, three-wave thresholds
and fresh-Ghost retry after expiry remain reconstruction policy; the initial
retail maximum and authored failure sequence are not established. Retail capture
100% with 0:53 remaining is retained in
`captures/rpcs3/analysis/20261015-saber-hud-fix/retail-independent-deadline.json`.

The completed flags are earned by the production gates. These changes
preserve the implementation's completion and re-entry policy; precise retail
checkpoint timing and native retry delivery remain unproved. They add no
Director checkpoint persistence or new checkpoint scene. A policy rejection
returns no armed checkpoint; it does not by itself prove a connection close or
that native ordinary respawn is impossible.

The other authored strikes were inspected for the same transition. Undying
Mind, Nexus, Dust Palace, Cerberus Vae III, Summoning Pits, Blighted Chalice,
Echo Chamber and Devils' Lair limit interruption to their active combat gates,
so their completed travel exclusions do not establish this mismatch. Shadow
Thief's boarding phase already belongs to its Warrens policy. Sunless Cell's
earned Asylum interval was repaired separately, with its native failure and
independent behavior tests retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/`.

The new production-script tests reach each completion, decode an independent
real player-death fixture, then exercise actual policy lookup, scene generation,
both lifecycle modes, Reset, retry and sensor authority projection. They cover
unfinished resets, foreign/nonconsecutive retries, retained statistics and next
scene ownership. This is static validation rather than native acceptance.
Exact source scope, full BAP/game checks, pinned staticcheck and failing
pre-fix controls are retained in
`captures/ps3/analysis/20261009-strike-earned-checkpoints/`.
