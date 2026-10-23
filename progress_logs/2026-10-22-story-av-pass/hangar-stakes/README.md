# Hangar Stakes 226: cinematic ownership and replacement admission

The installed single film and its historical normal automatic retirement remain
source-qualified. This audit found and repaired two shared player-readmission
faults through actual selected-account handlers and whole-write publication.
No RPCS3, new gameplay trial, soundtrack decode, client patch, commit or push ran
in this pass.

## Source and film ownership

Node 226 is `0f0a84cb/833234ad`, `cine_hangar:scenario_client`, scenario 80c3e15f.
The full selected catalogue has 22 unique controllers across 106 placement
occurrences: one F6, 16 F12, and one each F15/F16/F17/F34/F39. There are no
standalone F1/F2/F5/F11/F40 producers. Map 2/state 1 owns
`0329a724:6:0`, `cine_175_hng_phase.cine_175_hng._cinematic`.
The movie owns its actors, spoken audio and score internally. Adding independent
speech/music or combat producers would duplicate a native owner.

The unchanged independent source fixture contains nine complete raw resources;
its hash and catalogue join pass the existing installed-source test. See
[source-controller-census.json](source-controller-census.json) and
[source-and-native-review.json](source-and-native-review.json) for the complete
census, exact pins and evidence boundaries.

The existing independently reviewed [automatic post-Cayde native evidence](../../../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/README.md)
qualifies initial Current 17/load 0, F12 ContentOrdinal 2, F6 Playing 529,
owned Started 530/Retired 658, retired authority 659 and terminal lifetime 660
(phase 8/ordinal 1/empty phase/map −1), followed by natural Orbit. Its original
Cayde awards/history remain unchanged and Hangar grants no separate award.
This is historical custom-server native acceptance, not original retail input
or a fresh gameplay validation. The adapter comment now cites that completed
qualification instead of its obsolete initial uncertainty.

## Reproduced failures and bounded corrections

A normal repeated leased C03 retains the active typed film under a new primary
core. Existing movie recovery requires that replacement's successful player
Started acknowledgement. Generated-story input called movie recovery before
player admission, so the movie returned pending indefinitely despite fresh
Current/load/Ready/Started input and additional keepalives. A report-only
counterfactual used the unchanged admission helper and actual writer first;
the identical retained film then progressed and retired. Repeating with the
historical exact Current tuple (Ordinal 17/Index 17/Kind 0, separately from
F12 ContentOrdinal 2) reproduced the same result.

The fix runs existing retained player admission first only for an active,
uncompleted film whose primary core changed and already declares player
readmission. Exact selection, character, publication, native readiness,
load, typed movie and feedback-owner checks remain in their existing consumers.
Ordinary startup and completed-film ordering remain intact.

A second genuine replacement exposed another fault: globally constant
`admission.player-ready/started` delivery IDs caused the activity's applied map
to suppress the new F12 acknowledgement while marking its new core Started.
Each core now lazily owns a private UUID acknowledgement occurrence. Ready and
Started stages use that token; same-core retries retain it and a new core gets a
fresh one even with the same service token and selection generation. It is
non-wire delivery identity and is not copied during mission retention. Frozen
plans are neither cleared nor reconstructed.

The new [actual serving tests](../../../v2/internal/bap/mission_cinematic_readmission_test.go)
cover two successive real C03 replacements for Hangar and the second Awoken
film, witnessing each successful F12 Started record; Ready-only, foreign
Current/player ordinal, mismatched published movie, foreign owner/sensor and
duplicate retirement controls; failed whole-write/frozen retry; completed-film
restore without replay; and a failed admission acknowledgement followed by
another C03. In that last case the existing normal deferred publication hook
rehomes and writes the old frozen plan after constructor publication, without
granting the new manager Started or film ownership. Fresh native readiness
then earns its distinct acknowledgement and retires the retained film.

## Validation and limits

Final source is pinned in [final-owned-source-hashes.json](final-owned-source-hashes.json).
The isolated source comes from released integration 25 plus the explicit four
owned/leased files. The final selected cohort passes 49 test cases / 31 top-level
tests, including original captured cinematic-to-playable input, installed
source/registration, player reconnect, single/two-film and native result tests.
Two removal controls independently reject the new repeated-C03 positives when
the admission pre-pass or per-core delivery occurrence is removed. A plain
server build and source immutability verification are recorded in
[validation.json](validation.json). Raw JSON test logs and the report-only
counterfactual are retained alongside the receipt; the latter is excluded from
compiled source.

These controls prove server admission, authority publication and policy
progression. They do not prove native movie playhead continuity or frame-exact
soundtrack playback after reconnect. The historical native cold/retirement/Orbit
qualification is unchanged. No cue, enemy, reward, successor or timing policy was
invented.

Earlier diagnostic logs remain history: v1 reused a test Session ID on the second
replacement and was corrected before the second-ACK claim; v4 initially expected
the recovered plan at C03 before constructor publication, then v5 exercised the
normal heartbeat/Current/load prerequisite. Neither failed premise prompted a
production guard change.
