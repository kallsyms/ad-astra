# HUD presentation audit

October 15, 2026. This compares retail references, native screenshots, their
receipts and current source. The initial audit used historical evidence; targeted
follow-up checks are explicitly identified below. Historical screenshots qualify
their recorded builds. Mission completion does not establish HUD parity.

## Findings

| Area | Intended presentation and observed result | Assessment |
| --- | --- | --- |
| Shadow Call countdown | Retail shows teal M:SS beside the collapsed objective diamond. Our corrected screenshots show 3:46 then 3:28 in that location. | Visibility, placement and decrement accepted. Exact second-boundary formatting remains unqualified. |
| Patrol Warsat countdown and participant count | Corrected Moon screenshots show the countdown and Guardians Linked changing 0→1→0→1 during ordinary crossings. | Accepted for the tested solo site. Counts above one and other sites have source coverage, not equivalent visual acceptance. |
| Patrol Warsat capture percentage | Historical screenshots showed native progress leading the independent server clock. The repair holds native capture at zero until Ghost, then follows qualified native feedback and requires the native ownership terminal for success. | Targeted solo Moon reset, ordinary pause/resume, terminal and Orbit exit accepted. Server percentage uses the recovered coarse scalar codec; it is an estimate of the exact native ring value. Exact partial-progress restoration into a recreated entity remains unrecovered. |
| Fallen S.A.B.E.R. Warsat | Retail shows Defend the Warsat with a countdown, and capture at 100% while 0:53 remains before advancing to Open the Bunker. The first repair rendered a running/pausing clock but selected unrelated decryption text. The corrected source selects the installed private objective and uses native capture ownership transfer for success. | Corrected heading, countdown, pre-Ghost reset and ordinary pause/resume are accepted natively. The completion probe hit the reconstructed maximum at roughly 24–25 FPS; a second host remained at 19–20 FPS before combat, so live capture-terminal-to-bunker acceptance remains open. An offline integration test adapts only the address of accepted same-receiver capture feedback and verifies the real handler, persisted shore-scan phase and outgoing objective retirement/activation. Capture completion and maximum countdown are independent. The existing 205-second occupied maximum and recoverable retry remain explicitly reconstructed; exact retail initial limit, empty-ring pause and failure behavior are unqualified. |
| Last Rites survival | Retail shows Stay Alive without a numeric countdown, then naturally hides the heading. A targeted earned-state restoration entry now shows STAY ALIVE at 4–5 seconds and natural hiding at 28–29 seconds. | Accepted for the source-equivalent restoration-entry path, followed by ordinary Orbit exit. No production change needed. This is not a fresh coffin transition or a whole-current-build pass. |
| Wolves' Gambit Oracles | The repaired producer uses the installed Destroy the Oracles objective and Completed/Required counters. An earned-entry native check shows 0 of 6, then 1 of 6 after a real Oracle kill, followed by the natural round reset. | Heading and count accepted, with ordinary Orbit exit. The mode-1 widget has a count-change animation; an immediate screenshot can still show the prior count. No numeric round clock was added. Marker parity and all-six scheduling remain separate evidence boundaries. |
| Black Garden and Garden's Spire statistics | Historical Results omitted owned public-area deaths. The repaired shared ingress counts ambient observations once while retaining separately admitted mission death effects. | A genuine Garden's Spire Barrens death persisted one and published F15 death slots 20/22 as one about 4 ms later; real respawn and movement retained it. Both historical native fixtures and duplicate/retry/admission cases pass offline. No new full-mission Results replay is claimed. |
| Crota statistics | Saved Results shows Kills 0; the terminal receipt records a durable total of 18. Current completion code now reasserts saved stats before Results. | Confirmed historical discrepancy, followed by a stat-publication change. A new native screenshot is needed to establish whether that change repairs it; the October 8 image cannot establish that current code still fails. |
| Crota reward tiles | Results has two empty reward placeholders; Swordbreaker is visibly present in inventory and the receipt records it plus two Radiant Shards. Encounter rewards are separate from the mission-complete item vector. | Inventory delivery is proven. A retail requirement to repeat those encounter drops in the Results tiles is not established; empty tiles alone are not a confirmed parity defect. |
| Other countdown families | Saved Cerberus evidence shows Mission End / Seconds remaining: 27; Council shows Liturgy of Ruin 0:02 followed by the attributed death. | Both have visible evidence through their own mechanisms. Neither establishes F32 objective-timer behavior. |

## Evidence and remaining checks

Detailed references, screenshot observations, source locations and evidence
limits are recorded separately:

- [Shared HUD and Warsat audit](../progress_logs/2026-10-15-hud-audit-shared.md).
- [Warsat progress follow-up](../captures/rpcs3/analysis/20261015-warsat-progress/native-progress-positive.json).
- [Fallen S.A.B.E.R. initial audit](../progress_logs/2026-10-15-hud-audit-saber.md).
- [S.A.B.E.R. capture/deadline contract](../progress_logs/2026-10-15-saber-capture-deadline-contract.md).
- [S.A.B.E.R. targeted native work](../progress_logs/2026-10-15-saber-hud-native.md).
- [Corrected HUD and timeout evidence](../captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-epyc-timeout/native-timeout-negative.json).
- [Faster-host performance boundary and teardown](../captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-a795-performance/native-performance-negative.json).
- [Last Rites and Wolves' Gambit audit](../progress_logs/2026-10-15-hud-audit-story-timers.md).
- [Wolves targeted follow-up](../captures/rpcs3/analysis/20261015-mission-hud-fixes/wolves/receipt.json).
- [Last Rites targeted follow-up](../captures/rpcs3/analysis/20261015-last-rites-heading/receipt.json).
- [Crota and story Results audit](../progress_logs/2026-10-15-hud-audit-results.md).
- [Public-area death follow-up](../captures/rpcs3/analysis/20261015-mission-death-accounting/native-receipt.json).

For progress-source work, compare the qualified native receiver fraction,
visible percentage and server completion progress at the same time, including
an ordinary exit/reentry. A correct participant count does not qualify progress
rate or completion timing. For statistics, trace the original owned death and
the exact stat ID consumed by each Results column before changing rendering.
For Oracle objectives, qualify text, count updates and markers independently.

Remaining unnamed F32 fields, exact timer rounding, and unsupported timer
families are research or coverage limits, not demonstrated visual bugs. Use the
existing accepted gameplay as the starting point for short targeted checks;
there is no need to replay entire missions to inspect a label or timer.

Future visual acceptance should record the objective state, screenshot time,
server state, expected text/value and retail reference together. Inspect the
actual image: several files called countdown or survival contain Results or
respawn screens. Dismiss unrelated tutorial overlays where possible, and do
not confuse a naturally collapsed objective banner with a missing producer.
