# The Garden's Spire — second offline pass

No production change was selected. This pass independently re-read the source,
reviewed 57 new context frames from the retained second recording, and reran the
registered mission, successful selected writer and original Iron Line oracle.
All 72 full-route writer observations match the prior accepted export exactly.
The original replay feedback, including its audio qualification and unresolved
timing, is also exactly unchanged. No RPCS3, commit or push was performed.

The substantive inventory finding is **three capture-positive omitted F2
pilots**, despite their zero F1 quotas. Their complete task/route lifecycle is
still unresolved; enabling them alone would not reproduce the observed behavior.

## Questions and findings

The four falsifiable questions were written in [hypotheses.json](hypotheses.json)
before selecting any implementation. Their outcomes are:

- **Warning12 and mesa alarm3:** a fresh literal read of configs `80d0bb91`,
  `80d0bb92` and `80d0bb89` shows that scan11, warning12 and alarm3 each have
  exactly one prerequisite: `3d68033c:F55:52`, Mesa eligibility. All use mode 1;
  there is no F5 predecessor in these arrays. The later recovered native
  prerequisite semantics therefore do not supply the missing continuation.
  Original activation ticks remain scan 2125, alarm 2175, warning 2205 and
  invitation 2226. B338–357 shows scan subtitles followed by warning while the
  player departs the terminal and fights nearby Cabal. It does not identify a
  new callback. Coarming immediate scan/warning, using an earlier Mesa volume,
  assuming a dialogue FIFO, or fitting an eight-second timer remain rejected.
- **Bridge staging and pilots:** original F2 authority positively enables pilots
  `f305afe6:F2:32/34/36`, joined independently to source fixed members
  `sq_dropship__pilot`, `sq_dropship_c1__pilot` and
  `sq_dropship_c2__pilot`. Their F1 parents 31/33/35 have zero dynamic demand;
  that does not make the F2 lives absent. The existing reconstruction allocates
  the other 13 scoped fixed actors and omits these three. Pilot 32 starts with
  bridge A at frame 58455, retires at 58616, and bridge B starts at frame 58652. This
  orders the events without proving that pilot retirement releases bridge B.
  The intervening original inputs contain no unique C12 trigger.
- **Wave3 timing:** the unchanged 545-input replay exposes 404 F1 and eight F4
  evidence records, with no F2 actor evidence. It cannot discriminate an
  intervening actor terminal. Six demand vectors and all 12 compared orderings
  match, while wave 3 remains 3.947094 s early, miniboss 6.227089 s early and
  warning 20 remains 4.674903 s early. No residual becomes a server timer.
- **Music ownership:** the fresh complete source export retains 46 unique scoped
  F5 controllers, 35 F1 and 16 F2, with no scoped F6/F11/F40. Across the complete
  selected catalog there are 434 unique F5 and no F6/F11/F40. Intro is mode 0 with
  duration 2; warbase is mode 0 with duration 0. Neither has a prerequisite array.
  The original mask 1→3 policy and retained activation age remain supported
  within the previous limits. B770–800 was rechecked around conduit, Deploy and
  wake; these frames provide no new music-onset or audible-action claim.

The [source review](source-review.json.gz) retains exact config bytes/hashes,
the scoped controller roster and the six named F56 paths. The
[transport decode](transport-review.json) preserves the complete original raw
actor records alongside the existing lossless `tools/offline_actor_record.py`
decode. Enter paths 117/119/121 are `cps_colossus_enter`, `cps_boss_a_enter` and
`cps_boss_b_enter`; exit paths 118/120/122 are separately authored. Positive
pilots carry ordered reference/performance/argument commands, a later route
operation 0, and explicit retirement. The corresponding task progress,
retirement callback and any passenger involvement remain unjoined. The retained
actor output does not positively attach passenger squads. This is a concrete
source-positive omission, not a claim that a bare actor enable or a copied
capture command list is a sufficient reconstruction policy. The analogous
[Last Array transport limit](../../2026-10-22-story-av-pass/last-array/README.md)
was checked before rejecting that shortcut.

## Evidence and coverage

The original PS3 capture remains
`captures/ps3/traffic/20260730-222358/traffic.pcap`, SHA256
`e01a0b16e1514e08bcdc49bf2489ea6610de65557fa6676a0ce5e2476277428a`.
Original actor/input/reference fixtures in the
[prior report](../../2026-10-22-story-av-pass/gardens-spire/README.md) are reused
unchanged. This pass adds a new read and join of that evidence, not an
independent hardware capture. Verified installed resources come from the
existing qualified roster; the full re-export has no missing tags. The prior
source inventory, complete recordings, waveform ledgers and rejected spatial
claims remain intact.

The [new viewing manifest](viewing-manifest.json.gz) pins the unchanged full
recording B, [VCHnQnq8nRI](https://www.youtube.com/watch?v=VCHnQnq8nRI), and
each sampled frame. New review covers B338–357 at 1 s, B650–750 at 5 s and
B770–800 at 2 s: [tower/warning](context/warning.jpg),
[bridge](context/bridge.jpg) and [Eye](context/eye.jpg). Level 16 is visible;
platform, exact build and difficulty remain unverified. These are sampled frame
reviews, not continuous viewing, fresh audio listening, spawn counts or audible
onset measurements. Bridge camera gaps and ground-combat visibility cannot
identify a native ship task or establish a unique bridge-B release.

The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-gardens-spire)
was rechecked for narrative order, and the
[Gamer Guides walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough/mars/the-gardens-spire)
for gate waves, post-gate Phalanx and bridge/boss context. Its health percentages
are coarse guide descriptions, not grounds to replace the captured quantized
BODY anchors. Source controllers and original wire observations remain the
identity/count authority. Video seconds, capture microseconds/native ticks and
synthetic driver time are kept separate.

## Executed validation and handoff

The root-leased build lane used `GOMAXPROCS=2`, warm shared Go cache and the
exclusive Garden `go-tmp`; it was released after compilation. Exact commands
and outcomes are in [commands.json](commands.json). Both packages passed the
focused registered tests: 62 named cases/subcases across 25 top-level tests,
including the archive-only full-route exporter. A plain production server build
and the encounter-replay build both exited 0. The complete
[test/writer log](focused-tests.jsonl.gz) and [writer export](full-route.json.gz)
are retained.

The [comparison](comparison.json) separates unchanged writer output from the
shared baseline's two new empty availability bookkeeping maps and the
run-specific startup seed. All 72 writer observations are exactly equal to the
prior accepted export. The same frozen whole-route ledger gives the same 18
possible bindings, 239 identity-unresolved observations and one unknown coverage
observation; [current audio feedback](audio-feedback-unchanged.json.gz) supplies
no new audible-action, onset or causal credit.

The original-byte suite was rerun with its original audio ledger and five-key
coverage. Its [complete feedback](replay-feedback-with-audio.json.gz) equals
the prior accepted feedback exactly, and all 11 declared controls pass. The
[replay provenance](replay-provenance.json.gz),
[control receipt](replay-checks.json.gz) and complete
[baseline output](replay-baseline.json.gz) retain the limitations: imposed
wave2 cutoff, unresolved later callback, three matched/two missing/one different
F5 states and three extra changes. Null-resource 21 and getting-close 23 are still
missing within this bounded replay. No oracle or production guard was edited.

[Source pins](source-receipt.json.gz) compare all 3,626 baseline regular files
apart from generated `__pycache__`. The only tested-tree addition is the
unchanged archive exporter from the prior report, installed as
`gardens_spire_second_pass_export_test.go` (SHA256
`5dc39ea497b189c8a49d582cba56c773276e8f9d8d1046d6630421c51503b822`).
The [production patch](production.patch) is empty. There are no mission source
or shared-file changes to integrate; baseline plus that declared validation
fixture reproduces the tested tree. Scratch/source, binaries, complete replay
outputs and newly sampled media remain in the exclusive remote namespaces
listed in [handoff.json](handoff.json), awaiting root review and cleanup authority.

Physical staging, ship task execution, client audibility and the unresolved
warning/wave/music eligibility callbacks remain outside this offline pass. The
useful next discriminator is original current-life route/task progress joined
to the pilot command cursor and retirement, rather than another quota-only
comparison or a fitted wait. The main lesson is to inventory positive F2
authority independently of F1 counts before calling a population unobserved.
