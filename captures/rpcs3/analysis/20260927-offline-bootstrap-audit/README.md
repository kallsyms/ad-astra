# Offline bootstrap and resource audit, September 27

These reports cover nine independent hardware capture runs, not nine extracts
of the same run. `report.json` records every source path/hash, counts and four
bounded current-handler sequences; `before-report.json` records the two policy
differences and the duplicate publication before correction. Bulk diagnostic
JSONL stays in the ignored remote run workspace. Reproduction uses the tracked
retail files and `tools/audit_bootstrap_report.py`; see `tools/README.md`.

June 9 was withheld until the social policy fix was frozen. It was already a
migration input, so this is a stage holdout, not a previously unseen dataset.
It was subsequently used when validating the duplicate publication correction.

| Sites | Comparison | Result and limit |
| --- | --- | --- |
| R2 summary/profile | Current generated static fields against retail bytes | 44 summaries and 12 profiles match after the explicit dynamic substitutions below. Does not establish historical account reconstruction. |
| R2 completion | Current result/sequence encoding | 300 participation and 44 Director-preparation completions match after substituting the reference sequence. |
| R3 Director | Current selection builder from captured **client** request/token | All 38 responses across 15 activity pairs match after the social-category fix. Prior code differed on Reef in July 30 and July 31. Unsupported world launches remain unsupported. Reservation/peer branches are not covered by this comparison. |
| R4 preface | Typed decoding/re-encoding of independent bytes | All 73 responses match; fresh generated random padding intentionally differs. Existing actual preface/SignOn credential tests check fresh behavior. |
| R5 activity state | Typed decoding/re-encoding | All 21 IPv4 responses match across June 16 and June 9. This is codec evidence, not current endpoint or mode16 policy parity. |
| R6/R7 resources | Outer codec and complete child-schema extents/padding | All 2,662 packets round-trip; all 5,283 nonempty children decode with zero-only final padding. 94 empty runtime-item children remain tombstones. This **does not** establish generated-state or lifecycle parity. |
| R2/R3/R6 actual handlers | Four main request sequences through first Director selection | June 8, June 16, July 28 and June 9 execute without handler/write errors. Current fresh Titan DB; identity restored only from independent client C03. Proven duplicated investment publication corrected. Other differences below remain. |
| E3 SignOn | Actual HTTP credential to C19 authentication | Existing integration and focused race checks pass. Retail sealed credentials are intentionally replaced by fresh local bearers; no byte equality claim. |
| E4 manifest | Generated signed response against original HTTP object | Exactly 52,344 bytes, SHA256 `71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`. Normalized copy is the same sample, not independent evidence. |

The static comparisons substitute only summary `ServerTime` (payload bit102,
64 bits), profile `ServerTime` (bit262, 64 bits), profile `AccountKey` (bit68,
64 bits), and native completion `Sequence` (bit36, 32 bits). These values are
read from the reference solely to compare the remaining generated fields; they
are **not** used to seed a DB or claim that a handler chose the correct value.
No unknown policy scalar, presence bit or body length is normalized. Per-message
raw substitutions and first differing bit are retained in the remote JSONL.

The first unreconstructed state boundary is the initial investment account
page. Current fresh state emits fields 0/1/2/3/6/10; retail sends all 26. The
fresh profile lacks captured history, preferences, inventory and service state.
Absence versus explicit default cannot be treated as equal without native
consumer evidence. The report preserves presence, parent identity, flags,
sequence and child multiplicity; it does not copy expected rows into state.

Fresh Guardian selection previously emitted investment + world + investment.
Both investment pages used the same current state builder, with no intervening
mutation; the second merely omitted participation already initialized by the
first. It now sends investment + world, retaining the world baseline and first
participation. This is independently a redundant publication defect, not a claim
that the fresh Guardian account equals a historical Tower account.

Initial participation currently sends compact joinability before subscription
ACK, while these retail streams first send only investment participation.
Both later publish full compact/world pages after ACK. Director selection also
publishes current activity/clock resource deltas where the immediate retail
window has only its Director response. Subscription ownership and timing remain
open; no delay or missing-field policy was invented here.

Reference windows end at the next main client input. Multiple inputs may be
outstanding, and several share a TCP frame order; preserve frame index/context.
A response absent from that window is not a missing server response, and the
window does not establish an internal enqueue batch. Follow-on captured inputs
after the first difference are counterfactual, not proof of client acceptance.
No gameplay runtime was started. Shared/experimental peer modes, creation and
multi-character historical roster equivalence, complete R7 activation histories,
and all encounter/scene paths remain outside this bounded report.

The main diagnostic filters input to preface, generated bootstrap/selection/
participation/preparation, subscription and the first Director request. It does
not simulate omitted authentication/settings/service traffic or a full network
connection. The isolated Director-only helper is available for further activity
coverage; this stage's actual sequence evidence covers the four stated runs.
