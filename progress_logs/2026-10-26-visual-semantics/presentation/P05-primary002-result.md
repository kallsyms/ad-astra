# October 27: Primary Weapon Kills, second qualified context

Root review 168 accepted the original Mission Summary contrast:
**PRIMARY WEAPON KILLS 6 → 3 → 6**.
Only F15 player statistic 10 and ordinary same-world clock ticks differ in the
complete native records. The disclosed HUD-only baseline holds Kills 8,
Precision Kills 2, Deaths 1 and Orbs Generated 0. This does not claim earned
combat, mission completion, rewards or an inventory grant.

The compact evidence index is [P05-primary002-result.json](P05-primary002-result.json).
It joins connection 1 frames 1387, 2833 and 3200 to the exact writer receipts,
with native schema `808008d0` beginning after the two reset/authority bits.
Each record consumes all 1,662 bits. The exact world ID is
`6960170956103203765` (`60977e9ba685bbb5`); its ticks are 3839, 9477 and 10894.
Removing only statistic 10 and clock ticks produces the same complete native
tree hash in all three records. F16 Playing and Results records in the B and
A2 refreshes are respectively byte-identical. Actual F16 reset is 1; the
receipt's retained-state reconstruction uses reset 0. The original wire, not
that reconstruction, supplies the native evidence.

The bounded read-only definition lookup qualified asset `80aa3d87`, 23 rows
and seed 0 in the same owned actor/character context. The selected primary
row is group 1. The single offline-selected baseline zeros its competing
statistic 4; primary 6 and 3 remain nonzero and therefore keep the same
selection weight. All rows, seed, pointers, owner and other statistics held.
The preceding attempt's missing widget remains a prerequisite failure,
recorded separately in [P05-primary001-result.json](P05-primary001-result.json).

Each measured phase uses ordinary Playing → Results, waits for the actual
Rewards page to settle, then uses one standard R1 action and six seconds of
settlement to reach Summary. Earlier fixed-delay page actions reached
transitional or Rewards surfaces. Those originals remain preserved and are
excluded from the comparison. In particular, the first B frame was blank and
the first A2 frame showed a green artifact; the final original frames show
the actual Summary and readable primary count. The method relies on observed
page readiness, not a fixed loading delay or an assumed current tab.

[P05-primary002-wire-fixture-audit.json](P05-primary002-wire-fixture-audit.json)
records SQL EXCEPT equality in both directions for 14 item, talent, equipment,
reference, award, quest, reward, character, currency and history tables versus
the frozen reconciled fixture. Admission/lifetime bookkeeping is outside that
audit. No scoreboard statistic is persisted as earned combat by this trial.

The measured A2 capture/guard finished at 19:45:46 UTC. Native inactivity
returned the client to Orbit at 19:48:07. The later original-scoreboard cleanup
request timed out at the host, then its one late receipt explicitly rejected
the expired deadline. It was never retried; Playing cleanup was never sent.
Thus measured statistic restoration to 6 succeeded, while original full
scoreboard/Playing cleanup did not. Stopping the private runtime discarded
that transient scene. [P05-primary002-closure.json](P05-primary002-closure.json)
confirms the active request pointer was disabled, both native/server processes
stopped, the normal stopped endpoint reconnected, and original launcher/DB
hashes unchanged. The post-departure P12 qualification refused before any
component discovery; its target wrapper was not run.

Statistic 11 and 20 remain inconclusive. Their rows are group 255 in this
definition, so this group 1/2 featured-panel oracle cannot test them. That
source fact does not establish global absence of a ratio or Revives widget.
ObjectiveCount and the held health/shield maxima also retain their prior gaps.
