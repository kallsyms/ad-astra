# Shared HUD saved-evidence audit — October 15, 2026

This is a read-only audit of existing notes, source, receipts and actual saved
images. No server or emulator was started, no gameplay or memory operation was
performed, and no implementation, accepted state, commit or push was changed.
The audit owns only this log. Mission-specific S.A.B.E.R., Last Rites, Wolves'
Gambit, and Crota reward/results reviews are separate.

## Intended presentation and observed coverage

| Presentation | Intended/source contract | Actual saved image reviewed | Assessment |
| --- | --- | --- | --- |
| Shadow active F32 race | Independent 2015 retail frames show teal M:SS beside the collapsed objective diamond below the radar. The expanded banner at 9:35 has no digits. | `captures/rpcs3/analysis/20261015-hud-countdown-shadow/countdown-0.jpg` and `countdown-1.jpg` visibly show teal 3:46 and 3:28 in that location. | Countdown visibility, placement, M:SS shape and decrement are accepted for this producer. Exact formatter boundaries and pixel parity are not qualified. |
| Patrol Warsat F32 countdown | ShowTimer requests output; source category 1 also needs the actual reserved membership GROUP selected by PlayerMask. | `captures/rpcs3/analysis/20261015-hud-countdown-warsats/positive-deploy-a.jpg` shows 0:31; `positive-defend-b.jpg` shows 3:47 in the orange Defend the Warsat banner. The paired negative defense image has no banner digits despite visible Transmatting WARSAT activity. | The earlier hidden timer has a qualified repair. Receipt samples additionally establish 0:31→0:21 and 3:58→3:47 with original deadlines. Exact retail color/font parity of this entire banner was not independently compared here. |
| Warsat Guardians Linked | Installed authored text says Guardians Linked:. Native spawner ProgressSource supplies its effective participant-mask count to the dynamic widget argument. | Latest `positive-defend-zero-a.jpg`, `positive-defend-one-a.jpg`, `positive-defend-zero-b.jpg`, `positive-defend-one-b.jpg` visibly show 0→1→0→1; timers read 3:53→3:46→3:39→3:32. | Solo Moon owned-current 0/1 presentation is accepted. All thirteen site bindings have installed-source/static coverage; the other twelve and counts above one have no equivalent native visual acceptance. |
| Generic F32 ObjectiveCount +2c4 | A separately typed integer reaches widget +184 on identity, authored text-row or qualifying phase rebuild. It is not a universal progress or participant counter. | `publication-negative-defend-one-a.jpg` visibly remains Guardians Linked: 0 even though the paired negative receipt supplies F28 count 1 and F32 +2c4=1. Latest accepted frames keep +2c4=0. | The field's codec/native integer path is understood, but this is not a positive visible changing generic-count example. Changing +2c4 alone was falsified as the Warsat repair. |
| F17 mission-end lifecycle | Capture-backed F17 timer uses the activity launch/S05 clock, with F16 phase controlling the transition to results; it has a separate presentation path from F32. | `captures/rpcs3/analysis/20261010-cerberus-completion/mission-complete.png` visibly shows MISSION COMPLETE and MISSION END: / Seconds remaining: 27. | Visible mission-end text/countdown is established independently of the recent F32 change. This image alone does not establish every lifecycle boundary or exact retail typography. |
| Liturgy actor effect | Council invokes the authored native actor temper/effect chain; this is not an F32 objective publication. | `captures/rpcs3/analysis/20261007-crota-review/council-liturgy-countdown.png` shows a red debuff icon and Liturgy of Ruin 0:02 at lower left. `council-liturgy-death.png` attributes the following death to Ir Yût / Liturgy of Ruin. | Actual visible actor-effect countdown and lethal failure are accepted by the retained normal Council receipt. They do not qualify F32 gates or numeric formatting. |

The Shadow comparison uses the archived retail frames and provenance in
`captures/ps3/analysis/20261015-hud-countdown/retail-shadow-hud-presentation.json`.
The author identifies the walkthrough in the [October 2015 Bungie forum
guide](https://www.bungie.net/en/Forums/Post/160598978); the matching primary
gameplay frames are [9:38](https://www.youtube.com/watch?v=l-tl-z7CO3A&t=578)
and [9:50](https://www.youtube.com/watch?v=l-tl-z7CO3A&t=590). The saved 9:35 and
9:38 frames were visually inspected in this audit. Web access to the video
itself returned an error; the durable frame receipt preserves the original
source, extraction times and hashes. No exact intended Warsat or Liturgy
font/color/position claim is inferred from a text guide.

Relevant compact receipts are:

- `captures/rpcs3/analysis/20261015-hud-countdown-shadow/receipt.json`.
- `captures/rpcs3/analysis/20261015-hud-countdown-warsats/positive-observations.json`
  and `negative-observations.json`.
- `captures/rpcs3/analysis/20261015-warsat-linked-players/counter-native-positive.json`
  and `counter-publication-negative.json`.
- `captures/rpcs3/analysis/20261007-crota-review/council-liturgy-acceptance.json`.

The latest linked-player receipt pins server SHA256
`f22f1083e197b5ee407b3a809e4ea514b79333e31ceb42f118a2ad36976abe42` and client
patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Its ordinary crossings, fixed Phase 3 and ProgressSource `25211add:4:41`
establish count changes without a speculative phase/text-row toggle. Saved
guarded travel and a bounded player vitality assist are disclosed in that
receipt; no multiplayer or full-defense/reward replay is claimed.

## Concrete remaining discrepancy: capture-ring percentage

The linked-player acceptance does not establish that the separate native
Transmatting WARSAT progress display agrees with server completion policy.
The actual latest images and their bracketing receipt observations show:

| Saved sample | Screenshot capture interval, Unix seconds | Visible capture-ring number | Server observations surrounding the capture |
| --- | --- | --- | --- |
| `positive-defend-one-a.jpg` | 1792109817.866534–1792109819.104206 | 12 | Before 1792109817.865495: 7265 ms / 4%; after 1792109820.782575: 9273 ms / 5%. |
| `positive-defend-one-b.jpg` | 1792109831.474512–1792109832.621308 | 16 | Before 1792109831.473431: 14337 ms / 7%; after 1792109834.221015: 16371 ms / 9%. |

`public_events.go` computes the stored percentage as integer
`ProgressMillis * 100 / 180000`, using its explicitly reconstructed three-minute
occupancy policy. Both stored percentages match that arithmetic. These
screenshots are time-bracketed, so ordinary percentage rounding cannot explain
12 versus 4–5 or 16 versus 7–9. The native source callback independently derives
capture fraction from receiver remaining/configured time. This is a real
discrepancy between the visible native progress number and server completion
policy; it does not invalidate the accepted linked-player count or prove that
the new binding introduced the discrepancy. The earlier countdown-only image
already showed a circular 15 while its receipt bracketed server 6–7%.

The minimal next check is one short paired observation of the source receiver's
qualified remaining/configured capture-time values, the on-screen ring number,
and the server occupancy/progress snapshot, followed by an ordinary exit and
reentry. This would identify the progress variable and pause/rate contract
without replaying completed rewards. The evidence here does not select a new
retail duration or authorize substituting one of the two clocks blindly.

## Remaining coverage limits, not established defects

- F32 exact digit formatting is unresolved. Shadow samples support ceiling
  remaining seconds, but each image capture spans time; the formatter at
  1:00→0:59, the last positive second→0:00, pause, and expiry was not visually
  qualified. Native consumers/static regressions establish hidden, stopped,
  zero, sparse and checkpoint-reset behavior. One bounded boundary recording
  with timestamped samples would resolve the useful formatting question.
- Authority +0c is an authored 20-byte text-row index, not a revision counter.
  The Moon Warsat config has one row. An unrenamed field is not evidence of
  wrong text; toggling it to force refresh would change the authored selection.
- The adjacent +2c8 value reaches a separate typed float property, but its exact
  authored UI use is unresolved. No reviewed screenshot proves a missing
  float-based label; writing it would be speculative.
- The exact engine property string and complete spawner self-listener
  subscription remain static RE limits. The installed-source/native/screenshot
  count association is sufficient for the accepted solo 0/1 behavior.
- Dreadnaught deadflower race has the F32 schema but no current server countdown
  producer; it is uncovered content, not a failed Shadow/Warsat display check.
  Oversoul object timers, F34 wipe cores and world-controller countdown members
  likewise require their own consumer/visual checks. Sharing core 80800ab3 does
  not establish a common HUD request or format.
- Prepared-character Level Up overlays and horizontal/vertical rendering
  artifacts are visible in several reviewed images. They limit full-screen
  cosmetic comparisons. This audit does not attribute them to an unknown F32
  field or diagnose their cause.

Filenames were not used as proof of screen state: the reviewed Lair
`countdown.png` is a Guardian Down respawn screen, and Scourge
`countdown79.jpg` is an Activity Rewards screen. Neither was counted as a
mission-end countdown example. The explicit Cerberus image above is the
verified visible mission-end example.

Validation for this audit is visual inspection, receipt/source consistency and
documentation diff review. No unchanged-code test suite or emulator trial was
needed.
