# Restoration163 — second combined reconstruction pass

This pass moves the existing music release from full mission completion to
Riksis's qualified terminal. Original5133 clears Riksis; original5141 stops
cue1 while supporting combat continues until5315. Completion and rewards retain
their existing full supporting-group gate. No enemies, VO, timers, client
patches or music choices are added. No RPCS3, commit or push.

The [four initial questions](hypotheses.json) cover missing network voice11,
music ending, possible population omissions and network presentation eligibility.
The only new production correction is the independently supported music ending.
The immutable intake remains the accepted strike final source; Guardian's
subsequent patch was not carried into this isolated source.

## Original-source discriminator and correction

The [original context export](original-context.json.gz) retains complete input
and output packets, raw hashes, record identities and nested decoded senses.
The [original-source exporter](original-context-export.go.txt) selects capture
coordinates independently of candidate policy. Its source is unchanged
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.

The independent original5141 S05 record is `0de80b0d:5:1`:
marker255, arguments`[15]`, null source and StartTick`-1`. Earlier music choices
3→7→15 retain activation2044; the stop explicitly clears that sample. The new
test decodes original5141 directly, without copying it into production or
replacing the oracle. Original5133's current-life Archon report supplies the
boundary, using the existing registered native-generation/active→clear collector.

The script emits one named `restoration_archon_music_stop` after the qualified
`archon_2` clear. Its durable flag prevents repeated endings; committed retry
clears that attempt's flag. The root granted the exact shared edit in
`story_effect_commands.go`: relocate only the existing cue1 stop from
`objective.complete/restoration_fallen` to this named effect. All other effects
and the final completion gate are preserved. Native secondary Switch, delayed
Stop and State release remain client-owned; no server fade/stinger timer exists.

The new tests use actual registered Restoration scripts, the production input
adapter, projection and successful selected writers. Complete original C06
messages4090–4132 establish the bounded current Riksis life; original5133 then
releases music while support proof is deliberately withheld. This is a bounded
input episode, not a full continuous replay. Controls verify:

- An original terminal before current generation/active evidence does not stop.
- Active/arrival input and independent support clears do not stop music.
- Riksis's terminal releases exactly once while a reopened support8 keeps
  phase`archon_combat`; it does not grant completion or rewards.
- A real failed selected write leaves the effect pending. A later duplicate
  native input drains the frozen release. Refresh and retained constructor
  preserve the stopped state.
- An exact baseline overlay for the old script/effect file fails the same
  positive case with music still active. Original packet bytes and assertions
  stay unchanged. [Control source](old-policy-control.py) restores exact bytes
  in `finally`; [control output](old-policy-context-tests.jsonl.gz) retains the
  expected failure and independent original-context export pass.

## New viewing and the rejected alternatives

Reused all prior installed extraction, complete recordings and audio matches
from [the prior Restoration report](../../2026-10-22-story-av-pass/restoration/README.md).
No full-mission media download, extraction or fingerprint scan was repeated.
New viewing includes134 half-second samples: A940–951.5, B473–492.5,
A270–287.5 and C100–116.5. [Coverage and hashes](viewing-coverage.json) pin
the recordings/frames. Labels are seek-grid times with about±0.25s sampling
uncertainty; no video/server clock registration is implied. Full new sheets and
frames remain under
`a3950x:/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/restoration/`.

[B](https://www.youtube.com/watch?v=3p0SfIg7M8I) shows Riksis falling around
475–476s, continued Vandal fire/combat about481.5–488.5s, then Mission End around
489s. This independently distinguishes boss death from remaining combat.
[A](https://www.youtube.com/watch?v=fW_Tv15wsK8) shows the boss death animation
around944–946s followed rapidly by Mission Complete around946.5–947s; its short
gap alone would not discriminate these anchors. B is an older2014 recording;
neither clip pins this installed build's difficulty or every hidden allocation.
The original PS3 capture owns exact numeric ordering.

Dense A/C network context corroborates the missing return line before departure.
The [raw configuration join](config-prerequisites.json), using the already
reviewed F5 native contract, adds a useful negative: voice10/11 have no native
prerequisite references, both mode0. Coarming11 cannot be justified by an
inactive-10 predicate. Voice15 instead has F58:23, and voice16 F58:24; both use
mode2. Their separate native spatial predicates explain why identical server
activation is not identical native eligibility. They do not prove audible
onset, a FIFO or complete late-playback seeking. The original15/16 co-publication
and their authored action windows are retained.

Voice11 still has a positive original3304 output and distributed waveform support
in A, but the complete network input bracket supplies no new qualified sequence
completion event. The unrelated thorium pickup and retained-target echoes remain
competing/insufficient inputs. No6.027-second server continuation or simultaneous
new speech was fitted. The existing empirical ship-scan stages remain explicit.

Fresh guides corroborate the gameplay distinction: the
[Prima walkthrough](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/restoration)
separates defeating Riksis from clearing remaining Fallen, and the
[Gamer Guides route](https://www.gamerguides.com/destiny/guide/walkthrough/earth/restoration)
corroborates the preceding initial-room wave. Guides do not establish music
authority identities or precise timings.

## Complete population/presentation accounting

The prior closure retains440 scoped F1 rows,385 unique squads and379 unique
definitions with all4465 extracted tags block-verified. Categories remain six
used groups,26 ambient context,114 public-event/patrol variants,226 other-route
contexts and13 unresolved candidates. Candidate tiers and placement alternatives
remain alternatives, rather than extra requested enemies.

This pass independently scans every original positive F2 authority in the
Restoration window: [the complete positive census](positive-fixed-actor-census.json)
finds exactly Riksis3 and supports5/7/9. Each support has its original initial
enable and two already implemented refill enables. There is no additional
positive fixed actor hidden behind an F1 parent with zero demand. The two
source-positive shared ambush groups30/46 remain under the already accepted
shared public scheduler, not a new mission/network trigger. The other11 unresolved
private alternatives have no positive captured demand. No speculative group was
enabled.

The broad source catalogue still includes518F5 and noF6/F11/F40; all20 primary
mission F5 controllers remain inventoried. Native alternatives, empty actions,
music masks1/2/4/8 and client eligibility/State semantics remain unchanged.
No film or local-performance soundtrack was duplicated.

## Validation and exact handoff

All Go commands used a coordinator build lease, warm
`GOCACHE=/home/nickgregory/.cache/go-build`, private Restoration `GOTMPDIR` and
`GOMAXPROCS=2`:

```sh
go test -json ./v2/internal/game ./v2/internal/bap \
  -run 'TestRestoration|TestEarthMoonRetailRestoration|TestEarthMoonRetailStartupSeparatesLandingPresentation/restoration|TestStoryGenerated|TestStoryEffect' \
  -count=1
go build -o /tmp/d1-mission-second-pass-20261023/restoration/d1-v2-server ./v2/cmd/d1-v2-server
```

The [final cohort](final-focused-tests.jsonl) passes85 tests/subtests,36 top-level,
including both new music tests. The plain production server build passes with
empty stderr. Formatting is clean; no-index whitespace review emits no diagnostics
(exit1 denotes the expected changed tree). `git apply --check` passes against
the shared Mac intake. Full Go/staticcheck/CI belong to root's coherent integration.

[Complete selected-writer F5 output](actual-writer-output.json.gz) retains both
the original network case and new ending case. The frozen network audio ledger,
coverage and evaluator remain unchanged. [Same-scope feedback](frozen-audio-feedback.json.gz)
matches [the prior-runtime comparison](before-frozen-audio-feedback.json.gz):
three compatible VO, three unresolved-role music observations, one missing VO,
six outside coverage and992 unscored identities. Adding the already existing
boss warning to broader runtime coverage increased compatibility by one; that
[broader result](broader-coverage-audio-feedback.json.gz) is retained as a coverage
artifact and is not counted as a reconstruction improvement. The music release
repair is established by the fixed original S05/input boundary.

Two initial fixture mistakes are preserved: a premature scan break assumed
global frame ordering in a connection-grouped source, and a stop assertion
incorrectly expected the earlier active sample2044 instead of original`-1`.
Both were corrected from the unchanged original data before accepting the
candidate; production admission and the original oracle were not weakened.

[Source pins](source-pins.json), [exact patch](source.patch) and the
[five-file bundle](changed-files.tar.gz) reconstruct the tested source over the
immutable strike baseline. Full-manifest overlay verification matches all3,822
files. The report-only exporter is excluded from final source. No whole-repo
archive was created; owned scratch/media/evidence remain pending root review.
Remaining limits are native audibility, physical timing, cold-server/reconnect
parity beyond retained existing contracts, multiplayer and unobserved variants.

Reusable lesson: a correct final music vector can still belong to the wrong
gameplay event. Preserve independently earned boss and remaining-support
boundaries, and compare releases separately from aggregate audio coverage.
