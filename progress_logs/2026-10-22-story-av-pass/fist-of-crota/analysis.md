# Executed runtime and evidence commands

All Go execution used a3950x and the isolated source
`/tmp/d1-story-av-20261022/fist-of-crota/source`, derived from immutable
`/tmp/d1-story-av-seed-20261022`. No local Mac build/media or RPCS3 was used.

Intake and focused iterations used `go test ./v2/internal/game
./v2/internal/bap -run TestFistOfCrota -count=1 -v` with `GOMAXPROCS=4`.
The original intake passed13 top-level/47 total cases. The final executed check
after the reviewed recovery API was:

```sh
GOMAXPROCS=4 \
GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/fist-of-crota/go-tmp \
go -C /tmp/d1-story-av-20261022/fist-of-crota/source test \
  ./v2/internal/game ./v2/internal/bap -run TestFistOfCrota -count=1 -v
```

Result:24 top-level/69 total cases pass. `final-recovery-focused.log.gz` contains
the actual selected-writer runtime export. The full route reaches Results; its
output exactly equals the prior successful normal-route runtime. Completion XP
and native source-sword regressions remain separate from presentation grading.

`run-controls.py` executed the same registered runtime and fixed assertions
against immutable intake JavaScript, removed-music JavaScript, early-warning
JavaScript and the final pre-recovery candidate. All four complete the ordinary
Results driver. The three controls fail their intended assertions. The complete
23/68 pre-recovery snapshot remains archived and separately receipted. A later
live-Acolyte Resume regression failed before the shared fix and passes in the
final24/69 cohort. Do not overwrite the archived control outputs during a rerun;
use another owned scratch/output namespace.

Audio extraction/verifier/decoder commands and source hashes are preserved in
`audio-{receipt,integrity,decode,payload-inventory}.json.gz`. Both complete PCM
queries ran the existing `audio_landmark_match.py` with audfprint density60,
retaining raw peaks and shuffled controls. The narrative bundle has7 sequences,
7 verified banks and20 decoded reference WAVs. The broader fallback inventory
is kept separate from those source-qualified mission bindings.

The patched shared `wwise_music_semantics.py` ran with Bonzo bank `80cc0604.bnk`,
patched BE89 XML `banks-be-fixed.xml`, and the exact mission controller bundle.
`audit-voice-paths.py` then checked four direct voice primary paths and Bonzo
child/source IDs at raw bank offsets. Source bank hashes are mandatory. Current
shared tool differs from the tested copied tool only by `format_version:1→2`;
the descriptor/bank qualification, tree and event code is identical. This
variance is explicit in the final receipt.

The final immutable evidence build used the durable bundle, both full match
reports, `reviews.json` and `native-argument-semantics.json`:

```sh
python3 tools/encounter_audio_evidence.py build \
  --bundle mission-bundle-durable.json \
  --matches MpdMuswhCN4=MpdMuswhCN4-matches.json \
  --matches zEhQK8G1PeE=zEhQK8G1PeE-matches.json \
  --reviews reviews.json --semantics native-argument-semantics.json \
  --out audio-ledger-final-v2.json
```

Each actual runtime then ran `encounter_audio_evidence.py evaluate --ledger
audio-ledger-final-v2.json --candidate runtime-<variant>.json --coverage
trusted-coverage.json --out evaluation-<variant>.json`; final recovery used a
new output `evaluation-final-recovery.json`. The before/removal/misorder/final
and recovery feedback artifacts are preserved. Eight qualified voice
compatibilities remain; one music binding remains ungraded for action/selection,
and191 other candidates remain unresolved. There is no video-clock registration
or audible-playback score.
