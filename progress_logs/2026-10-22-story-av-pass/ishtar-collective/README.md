# Ishtar Collective ordinary 184 — combined offline pass

The candidate adds three earned VO cues and one retained defense music owner.
It preserves the physical core pickup, captured analysis input, three-wave
encounter, final-quota return-volume arming, completion and Results. Population
counts and alternative group choices are unchanged because the reviewed sources
do not establish a stronger exact selection.

Production changes are confined to the Ishtar script, definition and BAP
adapter. Root granted separate leases for three Ishtar-only additions to the
shared Venus/Mars presentation map and its independent source fixture; those
leases are closed. The new per-mission fixture is
`v2/internal/bap/testdata/ishtar-collective-av-source.json`. New tests are in
`v2/internal/bap/ishtar_collective_av_test.go`.

## Recordings and source coverage

`recordings.json` pins metadata, complete video/audio/PCM hashes and NAS paths:

| Source | Reviewed coverage | Limits |
| --- | --- | --- |
| [IGN Guides, kD7jqWRI-Bc](https://www.youtube.com/watch?v=kD7jqWRI-Bc), 974 s | Full-length 10 s frame survey, exact-seek 3 s defense review 620–791 s, complete PCM fingerprint scan | September 2014 retail; exact installed PS3 build/platform parity unproven; ends during mission-end countdown |
| [FanBoyPotion, 8VRhdFv_yHM](https://www.youtube.com/watch?v=8VRhdFv_yHM), 1538 s | Full-length 10 s survey, exact-seek 3 s defense review 1155–1338 s; ordinary Ishtar approximately 525–1490 s through rewards | Earlier Tower/Reef footage is outside mission scope; October 2014 retail, commentator and original voice revision |
| [Ishtar Collective, p-4IJJJUSXE](https://www.youtube.com/watch?v=p-4IJJJUSXE), 180 s | Complete PCM fingerprint identity corroboration, checked against its [transcript](https://www.ishtar-collective.net/transcripts/ishtar-collective) | Edited dialogue compilation recorded 2016; its time is not elapsed mission time |

The frame survey inspected 251 coarse frames and 120 exact-seek dense frames.
Coarse captions name 10 s bins, not precise seeks. Dense contacts were regenerated
with full image height so subtitles remain visible. Full media, PCM and frames
remain on a3950x under
`/mnt/nas/srv/tmp/d1-story-av-20261022/media/ishtar-collective/`.
No new bulk media or Go build was placed on the Mac.

The [Prima walkthrough](https://primagames.com/eguides/destiny-signature-series-strategy-guide/venus/ishtar-collective)
independently supports the Cyclops/core, Fallen site clearance, three Vex waves
and return-to-Ghost structure. Its harder-difficulty additions do not establish
ordinary counts. Full transcript/guide text is not copied into this report.

## Installed evidence and resulting policy

The verified manifest-selected packages and reusable exports are listed in
`../shared-inventory/reusable-remote-paths.json`. Original Ishtar source tags are
reused in place from
`a3950x:/home/nickgregory/d1-story-ishtar-static-20261011-venus/tags`.
New source graph, package extraction, banks and WAVs are on NAS under
`assets/ishtar-collective/`. The extractor was copied into owned scratch before
use. All requested compressed blocks passed verification; 18 banks and 40 streams
were extracted, all 40 decoded, with zero patched-wwiser skips/errors.

The complete catalogue inventory has 315 F5 controllers and no F6/F11/F40.
The mission narrative registry `7e8804eb` resolves 21 controllers and 21 sequences.
`narrative-bundle.json.gz` retains all scopes, hashes, descriptors, subtitle
digests and media bindings without full text. Fourteen voice media have verified
primary Event→Play→Sound→source-ID paths in `voice-primary-event-paths.json`.
A bounded catalogue probe resolves 298 F5 controllers/42 sequences and finds no
additional exact-tag users for these 40 decoded references; 113 other streams
remain undecoded. This does not prove global waveform uniqueness.

| Earned boundary | Controller | Candidate behavior |
| --- | --- | --- |
| Complete required Fallen site cohort | `7e8804eb:5:10`, s030 | New one-shot central-terminal VO; partial/stale clearance cannot emit it |
| Actual analysis interaction | `:5:11`, s040 | Existing capture-backed VO retained; duplicate analysis stays suppressed |
| Complete first required Vex cohort | `:5:13`, s060 | New one-shot network VO as wave two starts; B subtitles1239–1245 s corroborate |
| Complete second required Vex cohort | `:5:14`, s065 | New one-shot warp VO as wave three starts; B subtitles1317–1323 s corroborate |
| Earned active defense | `:5:19`, cue1 | Publish complete allowed mask 12, retain activation age across refresh/replacement |
| Complete final required cohort | `:5:19` | Native stopped marker 255; keep previous selection and native ending/tail |
| Owned return-volume report | `:5:16`, s080 | Existing ending VO/completion preserved; no invented second interaction |

The core-pickup s024 also remains unchanged. Restore/retry calls reassert the
encounter and music without announcing newly added wave speech. Legacy progressed
snapshots lacking the new cue flags therefore do not acquire historical lines.

Music belongs specifically to descriptor `80fe13f9`, bank `81656ce1`, SHA256
`6c2d71531f46a6488a4124406e2b87e11e647ee2e1992eb423f3bbd1e2abc602`.
The refreshed qualifier reports five direct descriptor/bank joins and zero
unscoped joins. Its configured bits 1/2/4/8/16 all name the exact Campus
`7e8804eb:55:30` bubble predicate, map 21. Positive defense stems occur in both
choices 4 and 8; mask 12 is a bounded allowed set, not a wave/health escalation.
Native eligibility and highest surviving bit still choose the branch. Strongest
support is A 737–924 s, later than the scan around 659 s. Starting at earned defense
is an inferred, lower-confidence policy; no delay was fitted to that recording.

Own secondary event `6b2fdeca` selects Switch `a26a34dd=2f056c5d`, schedules
Stop of music object `20562516` after 20000 ms, and sets State
`d72f1b3f=37798a64`. The server sends release rather than running a 20 s timer.
`music-verified-qualified.json.gz` and `music-branch-media.json` preserve these
bank paths and remaining unresolved nodes; publication does not prove native
audible acceptance, State eligibility or transition timing.

`population-inventory.json.gz` categorizes all 466 scoped F1/F2 configuration
rows: 25 used rows, 8 unused fourth-wave rows, 433 unresolved shared/public/alternate
rows. Every row retains its source scopes and available candidate placements.
Some rows are multiple configurations of the same controller. Shared prefab
presence does not prove ordinary activation. The Campus alternatives reuse
templates and demand regions; footage cannot uniquely resolve unused variations
or finite native demand. Existing selectors/attachments and ordinary counts
therefore remain qualified reconstruction. No fourth wave or blanket catalogue
activation was added.

## Actual behavior, feedback and controls

`validation.json` pins the exact five owned changed/new source hashes and the
remote test log. The final command was:

```
GOMAXPROCS=4 go test ./v2/internal/game ./v2/internal/bap \
  -run 'TestIshtarCollective|TestVenusMarsRetailIshtar|TestVenusMarsPresentationUsesInstalledControllersThroughActivityEffects' \
  -count=1 -json
```

103 cases pass, including seven new AV test functions and legacy wave 2/3
subcases. Checks exercise the registered script, real effects/projector and
selected writer: fresh site/analysis/wave outputs, partial/stale/wrong-scene and
generation rejection, duplicate suppression, final quota withholding, native
release, retained age, reconnect, actual primary replacement, accepted wipe/retry,
explicit no-wipe, cold stopped state, and historical wave restoration. The
hardware-derived analysis regression still passes. The 19-step contract driver
reaches Results before, after and in both intentional controls; it is not native
gameplay or reward-account-service validation.

The immutable converter/evaluator consumed the same ledger for every candidate.
`audio-ledger-final.json.gz` preserves 1048 raw observations: 18 reviewed supported,
1027 candidates and 3 unmatched. Sixteen distinct supported media identities include
shared music stems; no unmatched peak was removed. Final results are in
`feedback-final-summary.json` and the four `*-final-evaluation.json.gz` files:

| Candidate | Compatible voice observations | Missing supported voice outputs | Earned wave-three placement |
| --- | --- | --- | --- |
| Intake | 3 | 8 | Missing |
| Final | 6 | 5 | Pass |
| Actual-runtime s065 removal | 5 | 6 | Missing |
| Actual-runtime s065 moved to wave two | 6 | 5 | Fail |

The generic evaluator correctly leaves seven music observations at possible
bindings with unresolved action role. It does not identify the gameplay cause or
grade unregistered clocks. The separate source/event audit catches misordering
that identity-only output compatibility cannot. Older non-final intermediate
ledgers/receipts remain historical; use the explicitly named final artifacts.

Remaining supported voice gaps concern arrival/approach/travel lines without an
earned current adapter anchor. The scan-adjacent warning and near-completion
line remain unadded because independent speech priority/budget/order is unknown.
The finite intro music has only weak candidate evidence; the separate shared
outro descriptor has stub actions. Neither was guessed into a second owner.
Native music transition behavior during real wipe/reload and exact build parity
remain unvalidated. No RPCS3, live gameplay, commit or push was performed.

## 2026-10-22 review addendum

The [arrival/travel follow-up](followup.md) supersedes this initial candidate's
five supported voice gaps. Four additional earned anchors are implemented;
biology remains omitted for specific competing-trigger and geometry reasons.
Use `followup-validation.json`, `followup-feedback-summary.json` and
`followup-*-evaluation.json.gz` for the current source and behavior. The immutable
audio ledger and this first candidate's receipts remain preserved above.
