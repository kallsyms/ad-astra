# Fallen S.A.B.E.R. sound-feedback repair — October 22

The ordinary strike now issues its missing boss-introduction controller once,
after the two existing guard-squad prerequisites release S.A.B.E.R.-2. Existing
arrival, Warsat-access, completion, music and quest behavior is preserved.
This is a source-qualified reconstruction of the release boundary, not recovered
retail server logic or audible gameplay acceptance.

The change adds one script call and its exact capability. The coordinator
integrated the [shared map/source proposal](shared-presentation-patch.json)
serially. Permanent tests use the registered strike, existing checkpoint and
actor helpers, real SQLite reopen, production effect projection and constructor
clock binding. They emit compact `t.Log` JSON; no environment flag or report-file
write was added to permanent tests.

## Source and whole-flow review

Primary [M9zwPTjPjtg](https://www.youtube.com/watch?v=M9zwPTjPjtg) is an untrimmed
1,236-second TTK-era recording. Its exact console and patch remain unverified.
The independent [B-twAd6IgXw](https://www.youtube.com/watch?v=B-twAd6IgXw) recording
is 966 seconds and advertises Xbox One; it is corroboration rather than proof
of identical PS3 timing. The [intake](../inventory.json) pins media and metadata
hashes, source clocks and variant qualifications.

The full primary was reviewed coarsely at 30-second intervals from 0 through
1230: insertion/travel, Warsat defense, completed defense and shore scan, bunker
fight/coolant, arc corridor and charge, traversal, servitors, boss, completion
and Activity Rewards. The primary includes deaths/retry context. This sampling
does not establish continuous visibility, exact producer timing or whole-video
listening. The complete audio scans search all 75 verified waveform references
in both recordings; absent fingerprints remain unknown.

The [controller review](controller-review.json) records a decision for all
45 non-null primary F5 controllers. The catalogue fallback was also checked:
the two boss-intro media below have only one F5 controller candidate in the
selected full catalogue. The
[2015 guide](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
corroborates defense → bunker/coolant → charge → boss ordering, without numeric
controller identities. The
[D1 transcript](https://www.destinypedia.com/Fallen_S.A.B.E.R.) supplies qualitative
dialogue context; its D2 material and alternative selection do not define policy.

## Actionable audio evidence

| Reference | Primary support | Secondary support | Installed source |
|---|---|---|---|
| WEM 780527962 | 22 landmarks, 975.56–979.30 s | 8 landmarks, 635.79–639.52 s | Rasputin action, descriptor `80cc2ee5` |
| WEM 192537653 | Not accepted | 16 landmarks, 648.72–651.81 s | Ghost action, descriptor `80cc2ee6` |

Both join uniquely to controller `43d0e587:5:38`, `cds_rel_030_30`, configuration
`80cc2e59`, sequence `80cc2e90`. The independently visible Ghost subtitle at
650 seconds in B corroborates the media identity. The focused
[primary frames](visual-boss-a.jpg) and [secondary frames](visual-boss-b.jpg)
show the servitor/Draw Out Attackers stage preceding the boss objective and
named Shank. First visibility is not actor creation. Exact frame hashes and
source times remain in [A context](video-context-a.json) and
[B context](video-context-b.json).

The sequence owns two authored dialogue actions: the second has a five-second
internal delay. No server timer was added. Distributed fingerprint support is
not audible onset; the different observed dialogue gaps can include native
speech eligibility/queue deferral and cannot be fitted as server delays.
Primary/secondary Wwise event reachability remains unresolved even though the
descriptor/media/controller identities are verified.

The existing earned guard release is the implemented producer boundary. An
earlier armed sequence, an additional native prerequisite or a different original
phase signal remains possible. An original retail F5/input capture is needed to
distinguish those alternatives. This strike has no independent retail F5 boundary
in the current capture audit.

## Actual feedback and checks

The original HEAD script was run as a negative control using the same capability,
production projection and new earned-intro assertion. It fails that assertion and its complete
script path projects only the original three narrative controllers. The final
script projects four. The [before receipt](audio-before-receipt.json) explicitly
labels the expected failure; its [Go event log](audio-before.jsonl.gz) preserves
the failed assertion and actual runtime output.

With five explicitly reviewed audio occurrences, the trusted-scope evaluator
reports two possible emitted bindings before and five after; 706 other
observations remain unscored. The three newly possible occurrences belong to
the added intro. These are possible controller bindings with unresolved event
roles, not synthesized audio, a calibrated accuracy score or a timing match.
Compare [before feedback](audio-feedback-before.json.gz),
[final feedback](audio-feedback-final.json.gz), [runtime before](runtime-before.json)
and [runtime after](runtime-after.json). The external
[coverage](trusted-controller-coverage.json), [review decisions](audio-reviews.json)
and [sound ledger](audio-ledger.json.gz) retain the scope and uncertainty.

Final remote checks passed **126 tests and subcases** across the game and BAP
packages, selecting `TestFallenSaber|TestOrdinaryStrikeArrivals`. The
[receipt](audio-final-receipt.json) and [Go event log](audio-final.jsonl.gz)
record the command and results. New behavioral checks establish:

- Partial guard clearance, stale authority generation and zero demand do not
  release the intro; actual nonempty guard projection also emits no future VO.
- Both current guard prerequisites release one intro after boss demand.
- SQLite VM reopen, observation restart and a checkpoint retry following a
  synthetic successful outbox drain preserve
  one-shot intent, while the existing boss encounter can restart normally.
- Actual cold constructor application leaves the opted-in controller stopped.
- The Sleeper quest reaches its boss without the ordinary narrative.
- The registered full script reaches Results through existing native-shaped
  capture, scanner, carry, squad and fixed-actor helpers, then projects its four
  retained narrative commands through the real effect adapter.

An initial test inspected the pre-binding stop command's zero clock instead of
the applied constructor's `-1` clock. Correcting the test to use
`Mission.InitializeScene` fixed that fixture mistake; production clock behavior
was unchanged. JavaScript syntax, Go formatting and diff checks also pass.

## Preserved limits and files

No new producer was invented for incoming-Warsat aliases, progress reminders,
bunker/coolant alternatives, arc hints, music, loading speech or expanded outros.
Several share media or nested alternatives; content alone does not choose their
controller or activation prerequisite. In particular, absent support for the
short existing Warsat-access line does not justify moving/removing its producer.
Completion alternatives and playback before Results remain unaccepted. No
existing music restoration or native-owned effects were changed.

Production files owned here are `v2/internal/game/scripts/fallen_saber.js` and
`v2/internal/game/fallen_saber_definition.go`; the new behavioral tests and source
record are `v2/internal/bap/fallen_saber_audio_presentation_test.go` and
`v2/internal/bap/testdata/strike-audio/fallen-saber.json`. Shared map/fixture edits
belong to the coordinator. Bulk source/cache/build state remains under the
authorized host's `/tmp/d1-strike-audio-repair-20261022-fallen-saber` and the shared
intake/audio roots. No RPCS3, commit, push, deployment or audio-parity claim.
