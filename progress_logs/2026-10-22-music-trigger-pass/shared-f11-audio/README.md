# Five mission F11 music paths — 2026-10-22

The five mission-owned F11 controllers have verified config→selector→audio
descriptor→bank tree→playlist/clip→streamed media joins. They were outside the
previous F5-only audio bundles. None of these five banks or63 unique decoded WAVs
has an exact hash alias in its activity's previous F5 mission bundle. This is
static ownership evidence; gameplay policy and native audible acceptance remain
separate.

| Ordinary activity | F11 controller | Config | Descriptor / bank | Choices | Active flags |
| --- | --- | --- | --- | --- | --- |
| Chalice335 | 0234f6c3:11:10 music | 80d5807c | 80d5808e / 80d58090 | 6 | 3f |
| Echo294 | de6a20d5:11:11 ms_music | 80feb059 | 80feb071 / 80feb073 | 6 | 3e |
| SABER285 | 43d0e587:11:45 music | 80cc2e60 | 80cc2eb8 / 80cc2eb9 | 10 | 3ff |
| Sunless288 | 822c64ec:11:16 ms_pandora | 81276ab2 | 81276ad2 / 81276ad4 | 10 | 3fe |
| Shield291 | d1edbe7a:11:18 ms_overlord | 812777f9 | 8127781f / 81277820 | 13 | 1fdf |

All have one configured parameter, hash a91a199e, with null exported choice
predicates. Each row has one descriptor plus Switch group4a467c68/value. The
second and third words are **not** primary/secondary event IDs: their exact group
and values match the played bank's decision tree. All rows of each controller
use the same descriptor resource. Native continuity compares that descriptor,
not a bank ID, bank hash or shared WAV hash.

The [compact runtime spec](controller-runtime-spec.json) provides exact source
hashes, row bits, choice hashes, predicates, group/values and native-initial [0].
The [branch map](branch-media-map.json.gz) retains each row's played tree, required
States, streamed media hashes, clip trims, playlist order/loops and actual
primary/secondary bank actions. [Raw config arrays](controller-configs.json.gz)
preserve offsets and initializer prefix words. The source config has no serialized
initial-state view; native constructor and vector meanings come from the separate
[shared native contract](../shared-f11-native/native-contract.json).

Native proof maps initializer8080307e +44 parameters, +4c rows, +54 active-row
flags, +58 State group and +5c active value. These offsets are relative to the
initializer at380, not derived view808031e2 at404. All five use d72f1b3f and active
6277173e; native inactive value is2ca33bdb. Echo row0, Sunless row0 and Shield row5
are inactive; every other listed row is active. Thus stream membership alone does
not establish global active-state policy. Complete [0] releases a handle; an empty
vector is unsafe. F11 handle close is distinct from selecting an authored ending
branch. The bank secondary events are reported without claiming that close is
identical to legacy F5 marker255 or that it has an imported fade/stop timer.

Block checks cover the five configs, ten new ordinary object aliases, their90
placed handles/configs, five audio descriptors and75 audio payloads. Every checked
compressed block matches. Corrected wwiser plus independent version89 big-endian
HIRC/tree validation passes all five banks with no skipped tree bytes. All63
unique streams decode. Ten negative controls reject altered config array counts
and altered played-tree object IDs. An initial arbitrary non-music ID mutation
was outside the exported music graph and was not a meaningful rejection target;
controls consequently target the actual played tree. See
[static-validation.json](static-validation.json), [integrity.json](integrity.json),
[audio-integrity.json](audio-integrity.json), [config-integrity.json](config-integrity.json),
and [decode.json.gz](decode.json.gz).

Bulk tags, banks, XML, media and WAVs stay on a3950x under
`/tmp/d1-shared-f11-audio-20261022`. Per-strike references are
`references/<kind>`. The five owners independently scan their existing recordings;
this lane does not serialize all their matching or acquire new videos. Exporter
recipes are archived as `.py.txt` for review; no shared extraction/parser code or
production music policy was changed by this static report.

Native-derived labels above use
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`, with the
exact ELF hash and assembly receipts pinned by the separate shared native
contract. Each bank also retains an unplayed outer switch leaf65536; actual Play
actions bypass it to the verified inner tree. This is not treated as complete
native playback or global-init/bus closure.
