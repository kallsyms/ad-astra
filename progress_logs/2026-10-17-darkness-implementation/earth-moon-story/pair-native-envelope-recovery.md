# Paired reset envelope and release correction — 2026-10-17

Candidate14c reached real paired enemy deaths and its reset countdown without
the earlier guest disconnect. Both clients then remained on Restarting with
restriction off. The frozen trace contains no Load3/Load4, no post-reset Playing
publication, and the corresponding database contains no checkpoint retry. The
two later `legacy.observation.restarted` events came from actual replacement
primary admissions after the stalled connections closed; they were not a
successful reset. Native controls and accounts were stopped by the driver.

The bounded fix is frozen in
[pair-native-envelope-source-manifest.json](pair-native-envelope-source-manifest.json)
(SHA256 `024cf2e607e146d0a5a7a85c1adc08f51c31ff9b6c83e20bf057d5981d573af2`),
against immutable candidate 15. It changes nine production files and six test or
fixture files. The exact isolated tree matches all 3,050 runtime files of root
candidate 16, not merely the changed leaves.

## Three independent barriers

1. Native C08 carries an opaque mutable sender bitmask in `UnknownHeader`.
   Host requests carry 2 and guest requests carry 1 throughout this reset. Five
   checkpoint/private-path guards incorrectly treated nonzero values as a
   foreign schema selector, bypassing the checkpoint controller or rejecting
   auxiliary release. Removing those checks preserves the actual selected
   account, service-token, core, generation, source, operation and body guards.
   The word keeps its existing raw name; its narrower peer-bit meaning is not
   claimed. The separate Tower guard is unchanged and remains a follow-up.
2. The original canonical simulator owes C20 authored-source abdication. The
   view-only guest actually sends C19 for 12 held actor bits and sends no C20.
   The role is frozen from receipt-qualified ownership immediately before
   reset; a later temporary simulator grant cannot retrofit a new obligation.
   `Seen19` and `Seen20` remain facts about received packets. A view's lack of
   C20 does not assert zero held actors: C19 is independently optional, and
   every matching contribution received before acquisition is merged and
   purged. Native producer evidence also permits no C19 when no entries are
   eligible; the server allocation bitmap is not treated as that eligibility
   count. Existing source/phase/Current/player gates remain mandatory.
3. Actual fresh epoch 1 F12 can precede a sparse Goal0 report: host frame 6665
   precedes 6679. The latter publishes another scene in the same load epoch.
   Unconditional scene invalidation discarded that one-shot F12 and left the
   controller waiting. The frozen delivery now records whether it starts a new
   native epoch. Only that first publication resets scene observations and
   checkpoint player proof. A later same-epoch echo preserves the already
   accepted own F12; admission replacement still retires the controller. The
   existing owned-life readiness condition also excludes raw
   `PlayerCore.Unknown0A`, without renaming it into a general native getter.

The independent native producer and original packet joins are in
[the TTK review](../ttk-special-story/pair14c-independent-review/review.json).
The original native partial result remains
[the driver receipt](../shared-party/native-candidate14c/receipt.json).

## Independent fixture and validation scope

The new fixture retains 26 complete C08 envelopes from frozen prefix SHA256
`82fadfdfff304803181ece25f9d539a89a5c784f88c00bc0a6108b188a7e329c`.
Only the eight-byte outer service token is zeroed and rebound to the test's
actual authenticated admission. Variant, kind, length, native header 2/1,
C15/C11 bodies, source release masks and the two own epoch 1 F12 bodies remain
unchanged. This is the bounded reset-control slice, not every unrelated sensed
record in the original trace. Initial admission uses the real two-primary
fixture and ordinary membership/owner publication; the current reference is
set to the captured hash before its ordinary Current/F12 admission. Existing
captured paired death inputs establish the test's interrupted precondition.

Three original C1a packets are retained as response-dependent evidence. They
acknowledge S17 claims emitted by the faulty ordinary crossing path. The fixed
owned reset path emits direct S18 instead, so the test does not replay those
acknowledgements against nonexistent claims or invent new S17 obligations.

The exact native controls now reach emitted Load3/Load4, one shared retry and
step 6, using their actual fresh player reports. The original stalled prefix has
no Extra0; the test therefore keeps restriction off and does not invent step 7,
completed native recovery, movement or rearm.

Final focused validation covers the captured ordering and both participant
orderings, no optional view report, actual delayed/duplicate C19, late old
abandonment after new acquisition, mandatory simulator C20, failed withdrawal
and later same-epoch scene writes without repeated inputs, old load epoch,
nonlive/wrong-map/foreign-player proofs, and foreign source/core/generation.
Three isolated controls restore each former behavior independently and fail
the same captured-order regression. The positive and race trees remain frozen.
Exact commands, hashes and results are recorded in the validation receipt.

No new native run or native recovery acceptance is claimed by this change.

## Integrated review follow-up — candidate 17

Root's complete candidate 16 suite found five older checkpoint test failures.
Three unit fixtures needed explicit first-new-epoch delivery metadata, safe
nonfatal replacement retirement expectations, or an actually old load-epoch
negative. Their original door refresh, clock, receipt, frozen-write, no-early-
retry and output checks remain. The scene-parameterized fixture now translates
only C11/F12 resource-map and own sensor binding to the tested policy, alongside
its existing C15 reference translation; all other native fields remain.

Independent review also found a real additional guard gap: C11 and F12 could
agree on a different map while the armed Current/Goal still named 64. The new
outer-handler regression changed only host C11/F12 to map 9, kept the actual
native envelope metadata and Current/Goal 64, and demonstrated an incorrect
shared retry on byte-identical candidate 16 production. The negative is retained,
including its failing log and independent source comparison.

The follow-up uses `checkpointSession.playerReady()` to require both existing
structural/liveness proof and the armed target's `Current.Index >> 3`. All three
session readiness consumers and the party readiness barrier use it. Auxiliary
whole acquisition remains independent of player readiness, allowing its
existing preload ordering. No unrelated authority or timeout guard changes.

The seven-leaf follow-up is frozen in
[checkpoint-player-target-source-manifest.json](checkpoint-player-target-source-manifest.json)
(SHA256 `c11240edee8c0c4126fdba3d28c9b06896d8f867f848097da650a1c6774da26f`),
against immutable candidate 16. Final focused checks passed seven top-level
tests and 20 pass rows in 3.676 seconds. Root owns the complete candidate 17 suite;
the lane owns the affected race run. Results and exact source joins are in the
separate target validation receipt. The auxiliary publication lost-wake tranche
is a separate follow-up and is not included in this source manifest.
