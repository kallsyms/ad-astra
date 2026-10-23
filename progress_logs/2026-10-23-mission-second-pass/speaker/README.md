# The Speaker164 — bounded fresh second pass

No production, test, fixture, shared-code or notes change is justified. Fresh
raw-source checks and denser recording boundaries retain the single installed
film as the server's AV owner. The existing before-playback result and owned
retirement policy remain unchanged. All29 focused test/subtest cases and the
plain server build pass; all3,820 tested source files exactly equal the immutable
seed.

This report supplements the preserved
[prior audit](../../2026-10-22-story-av-pass/speaker/README.md).
[questions.json](questions.json) records the four questions before this work.

| Question | Fresh discriminator | Result |
|---|---|---|
| Film versus separate soundtrack/speech owner | Rehash all57 retained raw files; reparse both raw object tables; compare all five authored states and the transcript-linked film. | One F6; no F1/F2/F5/F11/F40 in the declared closure. Nested F59/F60 declarations are not extra music commands. No duplicate cues. |
| Start/end and handoff | Review77 new1s samples on five contact pages from the existing complete recording. | Explicit THE SPEAKER launch; visible Tower film after loading. The recording ends after an Earth transition/fade and does not show responsive Orbit or a Director handoff. |
| Early result versus retirement/timer | Recheck original hardware event order and timestamps independently of the film's recording clock. | Result precedes Started; Started→Ended is only11.444s. This is an early ending, not a natural full-film-duration measurement or a timer specification. |
| Current real readmission/writers | Run unchanged Speaker failed-result/Playing writers and current shared repeated-C03 cases. | Both scopes pass. Shared readmission cases select Hangar/Awoken; they are not Speaker-specific playback-continuity proof. No concrete defect justified another lifecycle matrix. |

## Installed identity and source scope

Ordinary164 is `d8b2ad53`, type `4d78882e`, scenario `80c3e011`
(`cinematic_trv`), checksums `a3198561/d56dca6e`. Entry slice8/map1 and film
slice1/map0 remain distinct. The initial lifetime's movie phase is `b2b6296f`.
The sole film is `796b3b8c:6:0`,
`cine_108_spk_phase.cine_108_spk._cinematic`, with component80802286 and
authority schema8080254d.

[review-evidence.py.txt](review-evidence.py.txt) reuses existing typed tooling.
[source-recheck.json.gz](source-recheck.json.gz) verifies all57 raw files against
the unchanged independent fixture SHA256
`9a75398b0a916a62afd01f5d725ce81d32f371687cdc8864ea6ed55357014474`.
Both object tables,80c3e9b1 and80c3efc5, are reparsed from those exact raw bytes.
The historically mismatched companion JSON hash receives no validation credit.
The five states retain21 common sensors each and one additional film in state1.
F17 infrastructure is not a new timer producer. This declared cinematic closure
provides no enemy population or separate replicated speech/music owner; no
soundtrack extraction or acoustic fingerprint was performed.

## Recording boundaries and independent evidence

The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-speaker),
rechecked October23, still links
[Eruke's original D1 recording](https://www.youtube.com/watch?v=6UILgSn6qFQ),
uploaded2020-02-17. The retained207s WebM is unchanged, SHA256
`53183195be0a92a0019eb233b4c7f548e873dfa45837a08500ce31b18e293853`.
The conversation and Speaker/Tower context agree with the installed identity.
The transcript/reference pair is reused, not counted as two independent
performances or an installed-build/audio identity proof.

[viewing-coverage.json](viewing-coverage.json) pins all five viewed contact pages:
opening0–45 (45 frames), ending175–207 (32 frames), exclusive endpoints.

- Director2–4 names THE SPEAKER and shows Level2; character level4 is separate.
- Countdown5–8 and ship travel9–18 precede black/loading19–33. The first sampled
  Tower establishing shot is34, not a native F6 activation timestamp.
- Closing Speaker/Guardian shots175–183 and final Ghost subtitle181–184 lead to
  Tower views184–197. Earth/cloud views198–204 fade to black205–206 before cutoff.

This narrows the earlier broad closing-context description. No responsive Orbit
UI is shown, and the Earth transition's ownership inside/outside the film is
unresolved. No natural duration, exact onset/retirement tick, soundtrack identity
or continuous audiovisual viewing is inferred. No second film, playable combat
segment or extra server AV command was identified in these bounded contexts.

[original-and-native-context.json](original-and-native-context.json) keeps the
evidence clocks separate. The original June16 hardware receipt and its underlying
source hash are reverified: server result61603 precedes owned Started61607 by
0.357s, Ended61638 and Retired61643. The11.444s Started→Ended interval does not
identify the cause of early ending and cannot be fitted to the full reference.
Quest replacement/result ordering remains distinct from retirement causality.

The separately pinned
[October14 server-native review](../../../captures/rpcs3/analysis/20261014-quest-speaker-native-review/independent-speaker-acceptance-review.json)
accepted visible film/subtitles, owned Started/Retired, actual Orbit and current
successor THE DARK BEYOND. Its coherent level40 quest prerequisite was explicitly
prepared, not earned in that run. This pass neither repeats that run nor upgrades
its scope to native readmission/playhead continuity.

## Checks and exact handoff

The granted lane used `GOMAXPROCS=2`, shared warm cache and the owned `go-tmp`:

```text
go test -json ./v2/internal/bap ./v2/internal/game -run 'TestSpeaker|TestMissionCinematic|TestNativeCinematicResult|TestScriptedDestinationCaptured' -count=1 -v -timeout=120s
go build -o <owned>/d1-v2-server ./v2/cmd/d1-v2-server
```

[checks-status.json](checks-status.json) records29 passing cases /18 top-level
tests, no failures/skips, and build exit0. The build lane was released.
[writer-and-readmission-scope.json](writer-and-readmission-scope.json) separates
the five Speaker cases/three top-level tests from24 shared cases/15 top-level
tests. The Speaker tests use actual selected writers: failed result grants no
claim; failed Playing retains the committed result; ordinary retry writes the
same frozen bytes/context, publishes one Playing and leaves one owned claim.
Successful movie batches contain no competing F1/F2/F5/F11/F40 owner. No new raw
whole-wire export was added; the complete test log is retained.

Shared tests separately exercise repeated leased C03, Ready-only versus Started,
failed/pending acknowledgements, negative ownership/state and retirement. Their
Hangar/Awoken selection and constructed lifecycle inputs are explicit. Shared
original startup/retirement tests likewise retain their own activity scope.
No new implementation improvement is claimed, so no new mutation control was
introduced; the prior result/Playing omission controls remain historical proof.

No non-report files changed. [local-source-pins.json](local-source-pins.json)
rechecks the local Speaker implementation, tests and independent source fixture
against the tested seed. [bundle-overlay-proof.json](bundle-overlay-proof.json)
confirms all3,820 tested files exactly equal the immutable seed. The read-back
verified changed-file bundle is empty, SHA256
`4f79a782828c3ab3e72a4d80b75248204032f0e5d1531780bdf850023329c475`;
the seed alone reconstructs the tested implementation.

Exclusive scratch is `a3950x:/tmp/d1-mission-second-pass-20261023/speaker/`;
assets/media are the matching NAS namespaces under
`/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/`. Scratch/temp/binary remain
pending root acceptance; prior and new evidence/media remain preserved. No
RPCS3, commit, push, guessed timer or extra film soundtrack was used.
