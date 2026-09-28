# Mission application stages — September 27, 2026

Guardian, story and Lair now share an ordered S05 stage builder. Distinct sensor
keys share an application boundary; repeated keys and role changes create the
next boundary. This follows the native complete-chain decode/application model
documented in [the lifecycle RE](../../../../progress_logs/2026-09-27-spawn-lifecycle-re.md).
It is a general protocol correction under dynamic evaluation, not proof that
the missing troops are fixed.

[summary.json](summary.json) retains source hashes, explicit seed correspondence,
first-drop record hashes/headers, retained checkpoint differences, all 18 Lair
effect stage inventories, and check-log hashes. Bulk reports and raw audit output
remain on `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.

| Actual projector/handler exercise | Before → after S05 messages | Result |
| --- | --- | --- |
| May 28 Guardian, first 1,200 inputs | 1,334 → 1,193 | 208,545 ordered records compared; no unexplained field or final per-input sequence differences |
| July 30 Guardian, first 1,200 inputs | 1,335 → 1,192 | 206,284 ordered records compared; no unexplained field or final per-input sequence differences |
| Lair, 18 effects | 124 → 24 | Ordered record bytes unchanged; all refresh/re-entry bytes unchanged |
| Dark Within, 10 lifecycle milestones | See existing lifecycle report | Structural comparisons identical to the sparse-publication baseline |

The Guardian traces are two independent retail input runs, previously used in
earlier audits, not new holdouts. The Lair and Dark exercises reuse the documented
source corpus and current authored effects. Their independence/coverage limits
remain those in the [mission scene audit](../20260927-offline-mission-scenes/README.md)
and [Dark lifecycle audit](../20260927-offline-story-lifecycle/README.md).

At the first Divide drop, the unchanged preceding full refresh is followed by:

| Publication | Before body bits | After body bits |
| --- | --- | --- |
| Objective and route | 2,612 + 439 | 3,008 together |
| Cohort and squad demand | 235 + 202 | 394 together |

Record payloads remain objective 2,481 bits, route 308 bits, cohort 104 bits,
and demand 71 bits. The second stage contains actor `9243dffb:2:5` referencing
squad `9243dffb:1:14`, generation 1, and that squad's positive demand `[3, 1]`.
The repeated actor key separates route from cohort without an encounter-specific
timer, order table or generation change. The emitted bodies are not claimed
byte-identical to retail whole messages: retail also includes other player and
scoreboard records, and July differs in route grouping.

May first-drop stage headers end at sequences 3,920 and 3,922, July at 3,675 and
3,677, preserving the final old per-command sequence. Response contexts advance
once per actual S05 and therefore differ after earlier grouping. Full command
resolution/retained clocks remain unchanged. Repeated objective keys preserve
intermediate phases, and role switches remain barriers even when a role recurs.

## Raw differences and input correspondence

The fresh actual-handler fixture issues random owned service tokens. Production
sets `MissionSeed` from that token; generated squad seeds are FNV-1a over
big-endian token, registry, family, index and generation. This is an explicit
input difference, not a byte mask:

| Run | Before issued token | After issued token | Inputs with raw record differences |
| --- | --- | --- | --- |
| May 28 | `f445346dd4fed444` | `cd52e456aa5b9d7b` | 593 |
| July 30 | `e628b5f59969e713` | `b7e6a2c29f1fecfd` | 590 |

Independent native-descriptor decoding proves every differing record changes
only squad schema `8080071e` native `+48`, with matching `+44` generation, and
each value equals the seed independently derived from that run's issued token.
All 13 sensor/generation pairs per run and both concrete values are retained in
the summary. No other raw record difference is suppressed. Loaded and unloaded
Guardian actor/squad retained checkpoints are unchanged; the previous actor
initial transform and squad constructor/default omissions remain listed.

Dark Within's unresolved objective phase 2 → 3 trigger, `Unknown4C4`, constructor
omissions and reward-policy limits remain unchanged. Its result persistence and
duplicate checks exercise current policy, not independent retail award parity.

## Source and verification

Candidate: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-mission-stages`.
The exact dirty-tree snapshot contains 1,141 files. Manifest
`source-mission-stages-checked-manifest.json` SHA-256:
`0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c`.
Archive `source-mission-stages-checked.tar.gz` SHA-256:
`c80a274d122f538634dce625fa621ff6286b20716f6389e306c4fb4496aea76a`.
Every copied source file was verified against the manifest. Notes and evidence
are outside that build snapshot.

Full Go tests, staticcheck v0.8.1, focused protocol races, offlineaudit-tag
staticcheck, Go formatting and analyzer compilation passed. Meaningful new
regressions cover emitted dependency coherence, repeated-key intermediate phases,
role barriers, duplicate no-op, late-invalid-effect rollback, counter-exhaustion
rollback, unchanged reset retention and rejection of oversized dependent stages.
The cohort/demand regression fails on the prior singleton implementation with
four messages instead of two. No live runtime, RE instance or gameplay helper
was started in this stage. See the [stage log](../../../../progress_logs/2026-09-27-mission-application-stages.md)
for commands and baseline provenance.
