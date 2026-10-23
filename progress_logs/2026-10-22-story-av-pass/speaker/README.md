# The Speaker164: bounded cinematic audit

No production change is justified. The current registered Speaker activity owns
one installed Family6 film, its result is intentionally published before playback,
and owned retirement reaches postgame. Dialogue, subtitles and score belong to
that film; adding separate F5/F11 cues would invent competing producers. This
pass adds only `speaker_av_test.go` for two previously uncovered actual-writer
failure boundaries. No emulator, soundtrack extraction, commit or push was used.

## Source and recording scope

Ordinary node164 is activity `d8b2ad53`, cinematic type `4d78882e`, scenario
`80c3e011` (`cinematic_trv`), checksums `a3198561/d56dca6e`. Initial slice8/map1
and movie slice1/map0 are distinct. The initial lifetime already names movie
phase `b2b6296f`; it is not derived from the insertion map. The source-qualified
film is `796b3b8c:6:0`, `cine_108_spk_phase.cine_108_spk._cinematic`, component
`80802286`, authority schema `8080254d`.

All57 installed source files rehashed against the independent existing fixture.
The old companion full-object JSON hash differs; both object slot arrays were
therefore independently rederived from those exact raw tags rather than granting
that companion hash any validation credit.
All five authored scenario states were enumerated:21 common sensors each, plus
one film sensor in state1. The complete object catalogue also retains F59 film
and F60 phase declarations in two contexts; these are not separate replicated
music or combat commands. There are no F1/F2 population, F5 sequence, F11 music
or F40 producers in this declared closure. Common F17 infrastructure does not
establish a gameplay timer. See `source-family-review.json` and
`source-integrity.json`; the immutable fixture remains
`v2/internal/bap/testdata/speaker-source-contract.json`.

The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-speaker)
links [Eruke's original D1 film](https://www.youtube.com/watch?v=6UILgSn6qFQ),
207s, uploaded2020-02-17. Visual samples every15s cover Director/orbit/fade0–30,
Tower/Speaker/Traveler context45–105, the conversation120–165 and its closing
Tower shots180–207. This confirms the authored film identity/context, not an
acoustic fingerprint, continuous audiovisual review or exact activation time.
Full media and frame hashes are retained on the NAS; `recording-review.json`
records actual sampled coverage. No soundtrack or extra audio banks were decoded.

## Original capture versus existing server-native acceptance

The original hardware June16 receipt is independently pinned in
`original-hardware-context.json`: activity result frame61603 precedes owned
Started61607, Ended61638 and Retired61643 for the exact F6 key. Its early
Ended/Retired sequence is not a natural full-film-duration measurement. Original
quest replacement is a source-qualified owned-step transition, not an XP/item
award or evidence that film retirement caused credit.

The October14 server-native acceptance separately showed the Speaker film and
subtitles, owned Started/Retired, actual Orbit and successor THE DARK BEYOND.
Its coherent level40 quest prerequisite was an explicit fixture, not earned in
that run. This audit preserves that historical acceptance; it adds no new native
or rendered-audio claim. The current typed Speaker ingress is not a byte-faithful
full original-session replay. Existing bounded original Moon startup regressions
exercise the shared transport bridge separately.

## Actual behavior and controls

The executed suite uses the registered selected activity, leased C03, ordinary
Current/load/player Ready/Started admission, durable runtime, projector and
actual selected writer. Entry readiness cannot admit the distinct film manager.
The unchanged Speaker test also checks the owned quest result, foreign retirement
and once-only terminal behavior. Existing generic cases cover load/activation/
retirement failure, same-ordinal construction, return admission, duplicate or
foreign feedback and replacement fences.

The new owned test fails specifically the before-playback result publication or
F6 Playing publication after earlier output succeeds. A failed result grants
zero quest claims. An activation failure retains the already committed one
result. Ordinary traffic retries the exact frozen bytes/context, publishes one
actual Playing record and leaves exactly one owned quest claim. Successful
observations contain no separate F1/F2/F5/F11/F40 owners; prepared/failed rows are
not counted as successful publications.

`final-focused-v2.jsonl.gz` has19 passing test/subtest events,17 leaf cases and
13 top-level tests; zero failures. Two isolated removal controls omit respectively
the before-playback result and the actual F6 Playing row. Both fail at the chosen
writer boundary, and exact shared source bytes are restored afterward. See
`controls/receipt.json`. These controls validate output causality, not audible
speech, native playback duration or complete online multiplayer behavior.

Reproduce on a3950x from the archived/restored source:

```sh
cd /tmp/d1-story-av-20261022/speaker/source
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
  GOTMPDIR=/tmp/d1-story-av-20261022/speaker/go-tmp \
  go test -json ./v2/internal/bap ./v2/internal/game \
  -run 'TestSpeaker|TestMissionCinematic|TestNativeCinematicResult|TestScriptedDestinationCaptured' \
  -count=1 -v -timeout=120s
```

`source-hashes.json` pins21 tested source/dependency files. Five declared shared
baseline variances remain relative to current integration; none is a Speaker
production edit or new workaround. Root owns coherent final-tree checks. The final source is
`source-archive-receipt-v2.json`, actually restored and checked by
`source-restore-verification-v2.json` (3,706 files); the earlier archive is retained.
These receipts and `artifact-manifest.json` close the evidence;
only later append-only cleanup receipts are outside that frozen manifest. NAS
media/assets live under `/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/speaker/`.
