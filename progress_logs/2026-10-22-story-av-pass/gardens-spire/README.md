# Garden's Spire ordinary 197 — combined story pass

The serving reconstruction now uses the captured Iron Line counts and earned
gate action, stages ordinary warbase demand through source-owned volumes, and
projects the mission's supported opening/travel/wave/Eye/ending presentation.
This is an offline implementation. No RPCS3, commit or push was used.

The [tested source receipt](tested-source-receipt-reviewed.json) pins ten changed/new
mission files and the actual tested shared dependencies. All ten owned hashes
match the local tree. The private build used
`a3950x:/tmp/d1-story-av-20261022/gardens-spire/source`, copied from the immutable
story seed; no shared source was edited. Root's combined integration checks the
coherent current shared tree separately.

## Sources and scope

Prior [spatial matching](../../2026-10-21-squad-spatial-matching/README.md),
[spawn/camera evidence](../../2026-10-21-spawn-camera/README.md) and
[second-recording analysis](../../2026-10-21-spire-second-video/README.md) remain
independent context: P/Q candidate areas are retained, the proposed door-plane
identification was rejected, and B does not independently show the third-wave
portal crossing. No map point is relabelled as a safe floor or fitted spawn timer.

The [event ledger](event-ledger.json) covers insertion, Rubicon, mesa/tower,
Iron Line, gate, bridge, ascent, Eye, Primus, claim and Results. Recording A is
[6z7JGuC9hj8](https://www.youtube.com/watch?v=6z7JGuC9hj8), reconstructed from
the existing twelve overlapping source clips and prior complete Sol observations.
Recording B is [VCHnQnq8nRI](https://www.youtube.com/watch?v=VCHnQnq8nRI).
Both have ordinary mission appearance; upload dates do not establish client
revision, platform or difficulty. B shows level 16, hides third-wave entry behind
inventory, and finishes gameplay around 885 s; later Tower/menu material is excluded.

Actual source frames were reviewed across the full route and densely around B's
ambush, gate, bridge, boss and claim. The compact
[A sheet](context/spire-context-full-a.jpg),
[B sheet](context/spire-context-full-b.jpg),
[early B detail](context/spire-context-dense-b-1.jpg) and
[late B detail](context/spire-context-dense-b-2.jpg) retain separate manifests
with original video times, clip-local seek offsets and image hashes. These are
sampled frame reviews, not a new continuous video annotation or listening benchmark.
Bulk clips, PCM and frames remain on NAS under
`/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/gardens-spire/`.

The [Destinypedia transcript](https://www.destinypedia.com/The_Garden%27s_Spire)
and [walkthrough](https://portforward.com/games/walkthroughs/Destiny/The-Gardens-Spire.htm)
support broad narrative/route order. Controller identities and counts come from
installed packages and original hardware traffic, not the guides. The source
[inventory](source-inventory.json) classifies all 35 scoped squad groups and 46
presentation controllers. The full selected catalog includes 434 F5 and 415 F1
controllers across mission/shared/public scopes, and no F6/F11/F40. Shared/public
prefabs are not all mission combat.

Original output evidence is preserved in
[narrative anchors](retail-narrative-anchors.json.gz),
[local sequence outputs](local-sequence-reference.json.gz),
[warbase demand](warbase-output-reference.json.gz),
[fixed actor authority](warbase-actor-reference.json.gz) and
[decoded original inputs](warbase-input-reference.json.gz).
The original pcap and corrected decode hashes are pinned by these fixtures.
Frame/capture time, native ticks, video seconds and contract-driver time remain
distinct. Original outputs establish identity/order/counts; they do not by
themselves establish the upstream callback.

## Implemented behavior

- Original Playing arms intro 0 and locate 6 together at native tick 316; landing 4
  follows at 341. The owning S02 independently establishes100 ms ticks. The existing
  durable startup policy uses those 25 ticks and actual Ready/Started, preserving
  the sequence's own later audible delay. Arrival subtitles do not start it again.
- Iron Line wave2b is `[1,3]`, wave3b `[1,1,2]`. Three earned ambushes and the
  four fixed first-wave actors expose the gate. The owned gate action releases
  miniboss `[1]` and backup `[1,1]`; their later retirement cannot block travel.
  Cleared and surviving optional demand persists independently on replacement cores.
- Original scoped C12 volumes `f305afe6:F29:49/48/53/50` now stage bridge-close,
  upper defenders, the next legionaries and the preboss cohort. Normal vectors are
  bridge_b_a/b_b `[3]`, lastline `[2,2]`, top_a `[1]`, preboss1 `[3]`, preboss2
  `[1,1,2]` and bridge_b_c `[1,1,1,1]`. Only the two captured normal preboss
  groups gate the Eye, together with the actual ascent passage.
- Boss intro remains `[2,2]` plus its fixed Primus allocation; both later waves
  are `[3,1]`. Reinforcement `[2]` follows fresh body 4 instead of arriving at wake.
  Existing 11/6 health anchors remain best-effort policy: original A/B requests
  occur later, and those unexplained latencies are not claimed as recovered.
- Source-qualified native coarming and earned milestones now supply mesa9/10,
  invitation13, trap14, waves43/44/45, warning20, getting-close23, bridge25/26,
  ascent 28, conduit29 and final 34. Existing scan11/wake30 remain. Original captured
  controller identity resolves final 34 versus the shared-media alternative 37.
- Four local warbase controllers37–40 now accompany the first bridge release,
  the first fresh matching nonzero Primus generation after a newly earned wake,
  and boss waves A/B. Their original context references are F44:112–115. The roar follows wake VO; the
  generation anchor is best-effort and does not prove a bound damage getter or
  reproduce the original delayed initial boss allocation. Their native names
  and shared resource remain intact, with activity-durable one-shot keys scoped
  separately from the identically named Iron Line announcement. A retained
  snapshot with no earned roar arming field cannot infer historical playback
  from its Primus phase; withheld/zero/duplicate generation controls are explicit.
- Eye availability starts warbase music mask 1; actual wake updates 1→3 while
  retaining activation age and precedes wake VO in the actual selected writer.
  Qualified Primus death sends marker255 with retained argument 7; the native
  secondary event owns the ending Switch and 30 s Stop. Claim supplies ascent 2 and
  final 34. Ascent's bank has zero-action stubs, so it receives no audible credit.
  A qualified pending wipe retains audio and opening retirement state; cancellation
  keeps activation age. Only committed retry (or accepted legacy immediate
  interruption) publishes Stop; retry then starts a new occurrence at a later
  application boundary. Qualified departure stops live music; ordinary
  reopen/replacement retains the earned policy.

Unobserved authored groups remain catalogued as unresolved alternatives. Their
absence from this ordinary run is not proof they are never eligible. The precise
later fixed bridgeB release remains unresolved; both non-gating fixed cohorts
retain a conservative close-volume policy. Preboss:50 and trench:54 precede the
same original demand; choosing:50 is a supported phase anchor, not unique causal
attribution. Intro retirement before warbase music is explicit lifecycle policy;
the original F5 intro remains armed in captured refreshes. Positive mesa alarm3
and null-resource21 also remain explicit unresolved producers in the inventory.
The original narrative-only anchor export omitted the local warbase namespace;
the new full source cross-check recovers those four additional positive cues.

## Actual runtime and feedback

The permanent tests execute registered JavaScript, the production adapter,
actual projector and selected writer. Original startup C06 and warbase C12
bytes are exercised directly. Other complete-route inputs are declared admitted
scene/cohort/actor contracts; they do not run physics or become a retail replay.
The [archive-only exporter](export-full-route.go.txt) exercises each tree's issued
demand and reaches Results in both intake and current implementations. It is
separate from the permanent independent count/timing assertions.

The [before](reviewed-final-full-route-before.json.gz) and [after](reviewed-final-full-route-after.json.gz)
exports contain 4→72 non-refresh publications and 3→26 distinct active controller
identities. Repeated retained music publications are not counted as new audible
starts. [Normalized before](reviewed-final-runtime-before.json.gz) and
[after](reviewed-final-runtime-after.json.gz) inputs preserve real writer keys, markers,
arguments and native headers, with synthetic driver time explicitly separate. The
[archived normalization](derive-reviewed-feedback.py.txt) retains the raw log
hash and exact controller context source while adding no recording clock.

Audio identity, runtime presence, audible action compatibility and causality are
separate. The unchanged reviewed seven-occurrence source cohort yields 4→7
**possible bindings** in the current evaluator, using the same trusted five-key
coverage: [before](reviewed-final-feedback-fixed-before.json.gz),
[after](reviewed-final-feedback-fixed-after.json.gz). The
[separate whole-route ledger](audio-ledger-whole-route.json.gz) adds twelve
explicit subtitle/frame-plus-landmark reviews to those seven, retaining all 258
raw/null/unmatched candidates and controller ambiguities. Its before/after
result is 6→18 possible bindings among 19 supported asset occurrences:
[before](reviewed-final-feedback-whole-route-before.json.gz),
[after](reviewed-final-feedback-whole-route-after.json.gz).

Every media event role remains unresolved in the frozen package bundle. Thus
none of these possible bindings earns audible-action, onset, temporal-success
or causal-predicate credit. The remaining reviewed warning 12 has a concrete sequencing conflict, detailed
in the [source bracket](warning-sequencing-gap.json). Scan11 is immediate 4.797 s
Ghost audio; warning12 is a separate immediate 3.307 s Ghost event. Retail starts
scan11 at native tick 2125, mesa alarm3 at 2175, warning12 at 2205, then invitation13
at 2226. The bracket has 63 original C06 and no C12 incident. Warning12 points to
Mesa bubble eligibility F55:52; the two Mesa narrative volumes46/47 belong to
earlier 9/10, with no recovered distinct s09 volume or F29/35 continuation. Coarming12 at
tower would overlap independent immediate same-speaker lines and omit the
observed alarm/spacing. The native queue is not proven FIFO, and the scan
duration alone supplies no alarm-plus-three-second continuation. It remains
unimplemented; no eight-second replay fit is introduced. Music's conditional State556e3739 and native inner
eligibility remain unjoined. Source masks are allowed sets, not exact ordinal
selection claims. The [summary](reviewed-final-feedback-summary.json) preserves these dimensions.

## Verification and remaining gaps

The exact final run passed 62 permanent tests/subtests plus the archive export.
It includes original native startup timing, actual owned C12 staging, foreign
scene/subject rejection, duplicates, unissued quota rejection, actual serialized
counts, finite startup retry suppression, retained music age/order, wipe,
reopen, departure/re-entry and genuinely new-primary restoration. The original
retail wake regression still passes. Six isolated mutations fail meaningfully:
25→24 startup ticks, captured bridge count3→2, removal of live music projection, wrong local context points, and removal of
the earned roar guard, and premature retirement on a pending wipe proposal.
See [test/export log](validation/reviewed-final-tests-and-export.jsonl.gz) and
[control receipt](reviewed-final-removal-controls.json).

The default 545-input Iron Line replay and 101-observation oracle are unchanged,
including its original audio ledger and five-key coverage. Intake has 4 matching
vectors, 2 differing and an unobserved request; current has 6/6 matching vectors,
preserves all 12 pairwise orderings and passes 11/11 declared controls. See
[before feedback](validation/replay-before-feedback.json.gz),
[after feedback](validation/replay-reviewed-final-after-feedback.json.gz),
[controls](validation/replay-reviewed-final-after-checks.json.gz) and
[provenance](validation/replay-reviewed-final-after-provenance.json.gz).

Wave3 remains 3.947094 s early and miniboss 6.227089 s early. Warning20 is 4.674903 s
early. Wave2 is restored at an imposed cutoff, not independently onset-validated.
F5 comparison is 3 matched states, 2 missing changes, 1 differing state and 3 extra
changes. The missing states are null-resource21 and getting-close23 within this
bounded input coverage; the latter is exercised separately at the chosen admitted
warbase scene. The alarm comparator pairs its cutoff-active state to the later
expected stop; its later actual stop remains visible. No oracle adjustment hides
these findings. This replay covers Iron Line only; it is not a full-mission
native or video-timing pass. Rewards/quest/client audibility and physical spawn
visibility remain outside this offline validation.

Development history is retained alongside the `source-final-*` artifacts. The
earlier 22-controller run, later canceled cold NAS-cache attempt and actor-fixture
readiness failure are not the final acceptance run. The actor fixture now
explicitly supplies its already-admitted Garden player/clock boundary so the
new finite cue exercises production guards; no production readiness guard or
native actor decoder was weakened. Final builds use the root-approved warm
`GOCACHE=/home/nickgregory/.cache/go-build` and task-owned local
`GOTMPDIR=/tmp/d1-story-av-20261022/gardens-spire/go-tmp`.

Final review correction: the former wipe handler retired music on a cancellable
proposal. The reviewed handler retains live authority while interrupted, emits
a separate typed `music-stop` only for accepted legacy immediate interruption
or committed retry, then restores the earned live command. Actual writer tests
cover intro, pre-wake mask1 and post-wake mask3; stale targets/cancellation,
shared observation-target retirement, same-age cancel and separate stop/start
headers are explicit. Prior source-final receipts remain the pre-review history;
the reviewed receipt/logs linked above supersede them.

Accepted-source cleanup addendum: the exact reviewed scratch was archived to the NAS and every one of 3,986 regular archive members was read back and hash-verified before removing only its regenerable `source/` and `go-tmp/`. The archive SHA256 is `215d826a88d8e6cc0f7540ea25975d5775645c3ca28be4047746a63e5227b0d7`; media, source evidence, validation suites/logs and intake remain. The full [restoration and cleanup receipt](cleanup-receipt.json.gz) records each file.
