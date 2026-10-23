# Commands, comparisons and boundaries

All behavior checks ran on a3950x in the owned
`/tmp/d1-story-av-20261022/last-rites/source` copy. Bulk outputs are under
`/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-rites`; full recordings and
frames are under the parallel `media/last-rites` path. Shared seed/source
directories and other workers' processes were not modified.

## Final focused command

```sh
cd /tmp/d1-story-av-20261022/last-rites/source
GOMAXPROCS=4 \
GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/last-rites/go-tmp \
go test -json ./v2/internal/bap ./v2/internal/game \
  -run 'LastRites|TTKPresentation|StoryResumeAllocation|MusicController' \
  -count=1 > /mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-rites/closure-tests-v8.jsonl
```

Result:202 cases,48 top-level tests, both packages pass. This final run follows
all controls and verifies their source restoration. v7 also passed202; no
production change occurred between them. Intake passed85 cases/31 top-level
tests. The first candidate passed158/35 before actual-writer tests were added.
Earlier failed build/test-capture/fixture expectations remain as separate logs.
The test capture advances its cloned cipher cursor even on a failed write,
matching production's seal-before-write behavior, but records no delivered
observation for that failure. This is a fixture correction, not changed earning
or publication semantics.

The actual C03 trial uses the existing normal admission helper, captured coffin
ACK cohort, production F4/F63/F29/F28 decoders, actual load/Ready/Started and
encrypted writer. It exports `D1_LAST_RITES_WRITER_JSON`; the fixed event driver
exports `D1_LAST_RITES_AV_JSON`. Driver clocks are synthetic and unregistered
to the recordings. `actual-writer-runtime.json.gz` records actual received
writer observations, without fabricating F11 markers or clocks.

The full positive reaches coffin16, the existing survival timer via181 seconds
of virtual time, fresh F28 extraction32, actual main completion/Results and a
new admitted Descent departure0. Virtual time accelerates an existing timer;
it is not a newly fitted retail delay. Current owned24 and32 remain resident
through Results. A separate scan test checks scanner authority while unrelated
output is frozen through the receiver plus already admitted collector; it does
not weaken the strict ordinary-error wrapper or claim failed delivery succeeded.

## Immutable audio comparison

The driver SHA is
`5e0401c51f7db12fe6feb43a5e73d0f71f82fa2807720d530b9662005c372af2`.
Frozen compressed ledger SHA is
`22e3cf3ae679ef2efef552e4e989a92e53e4ed1dd87c417235959e4cb99894c3`;
scorer SHA is
`cc2e126026e467c734e9ad88a1173d8c3fa167d27af9647626f8e1bba9e7c323`.
The unchanged `encounter_audio_evidence.evaluate(ledger,runtime,coverage)` call
was used for each distinct output. `before-after-control-receipt.json` pins
commands, log hashes and every expected failure. Coverage remains23 keys; the
full family census and producer inventory are broader than this audible subset.

375 raw observations retain344 candidates, six unmatched and25 reviewed
supported observations. Candidate/unmatched observations are not graded missing.
Deduplicating multiple descriptor paths within an observation yields22 F5
observations/11 distinct F5 identities and three ungraded F11 observations.
The candidate and actual writer each explain11 F5 observations across six
distinct supported identities. Ten active F5 identities are actually written;
four additional written identities lack positive fingerprints and are justified
independently by source/subtitle/event evidence. Counts do not prove onset,
causality, native queue priority or all words audible.

## Controls

All eight runs used the same driver, ledger, coverage and scorer, with unique
outputs. Counterfactual edits were confined to the owned remote source, then
restored exactly. The three successful drivers were intake repeat, candidate
repeat and eight-new-VO removal; their scores are2→11→2 compatible F5
observations out of22. Five deliberately invalid versions fail meaningful
independent assertions:

| Removal | Actual contradiction |
| --- | --- |
| F1 survivor retention | One patrol's quota replenishes another surviving generation |
| Music16 | Encrypted selected writer lacks the earned complete word |
| Observer deadline retention | Replacement restarts an already earned survival interval |
| F63 published-authority lookup | Prepared/unwritten scan incorrectly earns speech |
| F63 admitted-primary guard | Foreign/unready source incorrectly earns speech |

Final source equality after restoration is checked in the receipt. No scorer
threshold or observation decision was changed for a control.

## Source and media command families

The reused package tools select installed manifest revisions and verify compressed
blocks before tag extraction. `verify_package_tag_blocks.py` checked528 catalogue
sources; `tag_meta` extracted only owned config/descriptor/AI requests. Existing
package encounter graph/trigger-volume exporters supply49 source volumes and
scoped binding references. `package_audio_bundle.py`/preparation and the patched
v89 wwiser parse50 bank payloads; the separate raw bank verifier and actual BE
config tests qualify F11 arrays, descriptors and bank branches. The voice review
follows Event→Play→Sound→media at recorded offsets in the reached exact bank.
Broad same-Switch joins from unrelated controllers are not ownership evidence.

Recordings were acquired with the existing yt-dlp/ffmpeg tools, forced IPv4,
separate video/audio formats after preserved unavailable format18 attempts.
No account or credentials were used. The existing audfprint pipeline uses
density30, five peaks, distributed support of at least eight landmarks/four
half-second bins/one reference second, with shuffled-time nulls preserved.
Matching56 decoded payloads supplies50 qualified WAV references. Sample-zero
extrapolations remain separate from audible onset and server activation.

## Remaining boundaries and retrospective

The complete per-controller conflicts and77 group dispositions are in the two
inventories. A bounded AI extraction identifies performance interface requests
but not safe source actor task/routing activation. No raw-name-driven actor
fallback was promoted. Audio18/24, the native coffin/extraction acceptance and
all progression prerequisites are preserved. No native gameplay or audible
acceptance was rerun in this offline pass.

The initial restore policy conflated desired population with a fresh allocation;
an actual surviving-sibling writer assertion exposed it. An observer reset also
discarded an absolute earned deadline. Both are now controlled independently of
the audio score. Mode2 finite elapsed seek and independent voice queues explain
why some well-identified lines remain explicit gaps. Positive stem fingerprints
alone also alias music choices: the raw row32 clip trim, not a filename or row
ordinal, separates the survival16 evidence. These boundaries should remain
separate in subsequent mission reviews.
