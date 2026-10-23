# The Awoken183: bounded two-film audit

No production change is justified. The registered activity plays the two installed
Family6 films in phase order, requires independent admission for each manager,
and publishes its result after the second owned retirement. One new owned test
covers failed whole-write delivery between those films. Dialogue, subtitles,
score and the visible staged characters remain internal film content; no extra
F5/F11 producer, combat actor or soundtrack decoding was added. No RPCS3,
commit or push was used.

## Installed source and variants

Node183 is activity `9a7acc78`, cinematic type `4d78882e`, scenario `80c02004`,
destination `cinematic_queen`, checksums `14cda256/8a286828`. All62 installed
source files rehashed against the independent existing fixture. The durable
complete catalogue hash `ac7d71dc56793db7199025401eafb57540615bdc9b6703f8fd07a6a765f6909d`
matches that fixture, and all four object slot arrays were independently
rederived from the raw hash-verified tags.

All five authored scenario states are retained:0,1,8,16,17. Common infrastructure
has21 sensors; movie states1 and17 each add one F6 sensor. The repeated source
contexts declare F6, F59 film and F60 phase slots; those declarations do not
create six independent films. There are no F1/F2/F5/F11/F40 producers in this
closure and no combat wave or Darkness gate. Common F17 presence supplies no
new timer policy. `source-family-review.json` preserves full families/scopes.

The source phase array, not sorted scene order, establishes:

| Phase | Slice / map | Replicated controller | Film |
| --- | --- | --- | --- |
| 0 / `4b52a9be` | 17 / 2 | `4af77757:6:0` | Reef approach, `phase_cine_1.pf_115_rfr._cinematic` |
| 1 / `4b52a9bd` | 1 / 0 | `4af77757:6:1` | First Queen audience, `phase_cine_2.pf_116_cro._cinematic` |

Both use component `80802286` / authority `8080254d`. This is not A Key Awaits192
or an embedded StrangerCall library movie. No original retail `9a7acc78`
startup/result receipt is retained: initial insertion17, empty spawn hash and
standalone result timing remain source-backed reconstruction. Definitions do
not grant live Ready/Started.

## Qualified reference and historical acceptance

The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-awoken)
links [Destiny Lore Vault's reference](https://www.youtube.com/watch?v=BcCP4c4yZlo),
297s, uploaded2022-08-18. Twelve visual samples cover the opening ship shot,
Reef approach/escort30–90, court arrival105, Queen audience120–270 and fade296.
They establish the two-film context and order; they are not a continuous
acoustic review, fingerprint score or exact server clock. Media and frame hashes
stay on the NAS; `recording-review.json` records actual sampled coverage.

The separate October14 server-native acceptance showed first film/subtitles,
Queen/court film, actual Reef Orbit and incomplete Ishtar Collective successor.
Its owned sequence was F6:0 Started363→Retired458, F6:1 Started507→Retired769,
then one activity result771. The coherent level40 quest fixture and prerequisites
were not earned in that run; no assist or film skip was used. Tooltip Experience
was not an observed XP grant. This audit preserves that acceptance without
claiming a new native or rendered-audio pass.

## Actual writer boundary

The existing Awoken regression checks normal selected activity/leased C03,
Ready-only rejection, both exact film keys, independent second admission,
first-key rejection during film2, one final owned quest claim and duplicate
retirement. Existing generic cinematic tests cover captured Moon startup,
load/activation/retirement failure, replacement and result publication.

The new `awoken_av_test.go` acknowledges the first film's retirement, then fails
only the second scene's actual global/load burst after earlier writes succeed.
The first completion remains earned; the failed second load is not committed.
Ordinary input retries exact frozen bytes/context. Old-manager and Ready-only
reports cannot start film2. Its fresh manager then produces exactly one actual
successful-write F6:1 Playing record. Only its subsequent owned retirement
releases the result and postgame. No prepared row counts as successful output.

`final-focused.jsonl.gz` contains17 passing test/subtest events,16 leaf cases,
13 top-level tests and zero failures. Removing only the earned second-film
dispatch makes the new test fail at the missing actual scene write; the original
source is restored exactly. See `controls/receipt.json`. These checks establish
transport/runtime causality, not complete native audiovisual or multiplayer parity.

```sh
cd /tmp/d1-story-av-20261022/awoken/source
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
  GOTMPDIR=/tmp/d1-story-av-20261022/awoken/go-tmp \
  go test -json ./v2/internal/bap ./v2/internal/game \
  -run 'TestAwoken|TestMissionCinematic|TestNativeCinematicResult|TestScriptedDestinationCaptured' \
  -count=1 -v -timeout=120s
```

`source-hashes.json` pins20 source/dependency files on the released integration25
base, with five declared current-tree shared predecessor variances. Only
`awoken_av_test.go` is new owned source. Root owns coherent final-tree checks.
Archive and actual restore receipts close the source; `artifact-manifest.json`
freezes compact evidence. Later accepted cleanup receipts are separate supplements.
Bulk source/media stay under `/mnt/nas/srv/tmp/d1-story-av-20261022/{assets,media}/awoken/`.
