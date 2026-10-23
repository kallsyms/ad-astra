# Shield Brothers second reconstruction pass

Status: offline focused acceptance passed; coordinator review pending.

This pass owns ordinary Director291 and checks equivalent ordinary aliases. The
new corrections preserve the accepted tank, brother and reward mechanics:

- Fresh ordinary Hold admission keeps the authored Find the Siege Team objective
  (F32:3, phase1, nav point60) until the source-qualified tank reveal F29:28.
  Reveal then publishes Destroy the Tank (F32:6, phase2, point39). Both reused
  full recordings show initial room combat before that visible objective.
  Hidden Goliath allocation is preserved: video visibility cannot determine its
  allocation time. Chaperone292 keeps its separately qualified objective policy.
- A committed Hold checkpoint already inserts at phase2. It restores that tank
  objective and, for291, publishes a complete F11 close vector `[0]` followed by
  tank selection `[16]`. Cancellation retains the old choice. Retry therefore
  does not depend on crossing an already-passed reveal volume. First arrival
  still requires the actual admitted reveal. Legacy snapshots without the new
  reveal field retain their already-published tank objective.
- Support F1 restoration uses existing `ResumeAllocation`, keeping living
  generations and seeds during ordinary return. Explicit reset/retirement still
  clears attempt demand. Counts, composition, fixed actors and mandatory gates
  are unchanged. The frozen intake demonstrably recreated living arena support.

## Independent review

The initial six questions are in [hypotheses](hypotheses.json). This review
covers 124 samples from the same two verified full recordings: 122 distinct
timestamp pairs, of which 92 are new versus the prior manifests. These include
16 quarter-second bridge-terminal frames; [review](video-review.json) distinguishes
reused coverage, new samples, platforms, uncertainty and exclusions. New sample
hashes are in [manifest](frame-manifest.json) and
[bridge supplement](bridge-terminal-frame-manifest.json). Bulk frames/videos
remain on the NAS. No full fingerprint sweep or duplicate asset extraction ran.

Bridge-clear `38817070.wav` remains a positively identified, unresolved cue.
Two-second sampling initially suggested a live Centurion during speech; denser
quarter-second review cannot separate its standing death animation from a live
actor. That proposed contradiction is withdrawn. Both recordings locate the
cue/alternative near the end of Deck combat, before exit. Named Baracus death,
whole-group clear and movement still compete. The unused authored
`sq_named_centurion` alone does not justify spawning another mandatory target or
binding its quota to this line. No new bridge-clear producer was invented.

The reinforcement review distinguishes retreat messages, still-visible brothers,
newly visible enemies and later joint combat. It supports the separate-to-joint
round order but cannot prove exact clear predicates or recurring joint quotas.
No unused mixed/enforcer/ammo source squad became a new gate or fitted timer.
The full 13-row F11 inventory and prior media hashes remain valid. Current
choices and unused 2/8/64/1024 retain their prior qualifications. The new
checkpoint anchor changes recovery only; no video clock was assigned to F11.

The [all-family census](scoped-controller-inventory.json) checks all states and
separates resource groups. Private source scope has 83 F1, three F2, 34 F5, zero F6,
one F11 and two F40 controllers. This agrees with the independent October 17
F1/F2 roster: all three private fixed actors already have producers. Zero-demand
fixed parents and shared group1 actors are separate. Local objective sequences
and two brother performance machines remain in the inventory; missing native
performance producers do not justify synthetic task statuses or duplicate audio.

## Validation

The exact frozen intake manifest is [intake hashes](intake-hashes.json), copied
from `a3950x:/tmp/d1-story-av-20261022/integration-final/source` into the exclusive
`/tmp/d1-strike-second-pass-20261022/shield-brothers/source`. The first intake test
had a wrong lifetime lookup; its corrected rerun uses the package-resolved
controller. Both runs remain preserved. The corrected source independently fails
at early phase2 tank objective and at a new support generation/seed after return;
its native partial quota was admitted before that return. These are behavioral
old-policy controls, not audio score comparisons.

The [validation receipt](validation.json) records 35 top-level/132 including
subtests in the candidate cohort; the final restored cohort passes 24/36. A plain
production server build passes. [Controls](controls.json) independently restore
the old support restart, old checkpoint-silent music, and swapped brother masks.
Each fails its intended invariant, then exact candidate bytes are restored. The
swapped masks still let the 27-step driver reach Results with all nine VO outputs;
the actual writer rejects the wrong 128/512 event. The
[intake-to-final patch](owned-intake-to-final.patch) isolates this pass from
substantial accepted uncommitted prior work.

The frozen VO oracle remains 16 compatible, one unknown and 484 unscored. F11
remains 19 unknown-semantics and 482 unscored. Event-specific assertions carry
selector validation; no generic score was changed to credit the candidate.
[Input hashes](evidence-input-hashes.json) freeze those ledgers/coverage.
[Source receipt](final-source-receipt.json) pins all seven changed/new files,
the full 3797-file manifest and the verified 28.6 MB NAS source archive. Local
files match those exact tested hashes. Scratch remains intact for root review.

Tests exercise actual registered logic, native-shaped trigger/quota ingress,
production projection and successful selected writes.
Other combat/scan events in the reused full driver are reconstructed contract
inputs. They are not original retail Shield packets or new native acceptance.

No RPCS3, Ghidra, commit or push ran. Audible playback, exact retail callbacks,
hidden allocation timing, native collision/door traversal and fresh-client F11
finite-segment playhead recovery remain outside this offline pass.
