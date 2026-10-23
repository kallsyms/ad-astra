# Garden's Spire music-state semantics, October 22

The 24-byte gap in PS3 bank `80d00ac7` is closed. It was a big-endian error in
wwiser's decision-tree heuristic, rather than missing bank data. Raw indexed
records now join the three authored `seq_music_warbase` choices to their Wwise
Switch paths and media. This is offline metadata evidence; no RPCS3, client
modification, playback pass or mission implementation change was performed.

The machine interface is [native-argument-semantics.json](native-argument-semantics.json).
It keeps the separate State prerequisite and native eligibility unresolved.
The detailed [verified bank export](warbase-verified.json.gz) contains raw tree
records, source field offsets, transitions, playlists, segments and tracks.

## Exact branch and parameter join

Controller `3d68033c:5:1`, entity `80d00a66`, uses config `80d0bb87`, SHA256
`6a1a9a3f5c4463501d5a2b1b8b17fdffff566c254cfa776121684721ab768cd5`.
Its parameter 0 name `a26a34dd` equals the bank's Switch group ID exactly.
The authored choices join without reversing or inventing hash names:

| Allowed bit | Value hash | Music container | Playlist segments, in order | Media |
| --- | --- | --- | --- | --- |
| 1 | `4c66e1f7` | `161acc40` | `301ddf76`, `2bc9f134` | `10571ed5` in both segments |
| 2 | `419c2c76` | `0e45ae71` | `3a71f52c`, `12af8f1e`, `2badbbdb` | `0ba4d3f9`, then `01ec359d` with loop count 3, then a shorter `01ec359d` region |
| 4 | `2f056c5d` | `2534fad1` | `2a56b220`, `297b7cff` | `1b350b9b`, then a 1000 ms segment with no tracks |

Every explicit branch also requires **State group `556e3739`, value
`2ca33bdb`**. Its producer is not recovered here. The authored default Switch
key 0 with State `b29c8bf8` leads to container `006af392`, a 1000 ms segment
without tracks. That path does not establish mask-0, reset or mute behavior.

The native findings already retained in the
[assets report](../../2026-10-17-presentation-pass/assets/README.md) establish
argument masks at `00c8ead4`, condition filtering through `00c8e708`, highest
remaining set-bit selection at `000cdf98`, and named updates through
`00c8d7e0` / `005f93f8`. All three choices reference `3d68033c:55:54`;
that predicate's inner eligibility remains unresolved. Thus argument 3 admits
choices 0 and 1; it is not music-state ordinal 3. A matched stream cannot
recover the complete original allowed mask or prove that all conditions held.

An absent bit excludes a **new selection from that update**. It does not alone
contradict an audible occurrence: prior state, queued transitions, playlist
progression and shared assets can carry music past an argument change.
In particular, both matched `0ba4d3f9` and `01ec359d` belong to one choice's
playlist; their succession does not require a second server activation.

## Parser defect and independent proof

Bank version 89 is big-endian. The tree is 108 bytes at offsets 4637–4744,
with nine 12-byte records. Nonterminal payloads contain consecutive uint16
child index/count fields; terminals contain one uint32 audio-node ID.

At offset 4677 the bytes `00 07 00 01` mean index 7, count 1. The pinned
wwiser parser instead extracted low-halfword index 1, high-halfword count 7
from `peek32()`. Its range heuristic then tested `4673 + 7*12 > 4745` and
misclassified the branch as audio ID 458753. Index 8/count 1 at offset 4689
similarly became false ID 524289. Both real leaf records were skipped:

| Record | Offset | State key | Actual audio container |
| --- | ---: | --- | --- |
| 7 | 4721 | `2ca33bdb` | `0e45ae71` |
| 8 | 4733 | `2ca33bdb` | `161acc40` |

[wwiser-be-tree.patch](wwiser-be-tree.patch) changes only the endian-dependent
halfword extraction in recursive and diagnostic linear parsing. Apply it to
wwiser revision `08e937b649bc7007c234bbd59e34a41d5eef3b38`. The little-endian
branch retains its original extraction. No bank bytes were changed.

[`tools/wwise_music_semantics.py`](../../../tools/wwise_music_semantics.py)
independently scans raw BKHD/HIRC ranges and follows explicit child indices to
the declared depth, without wwiser's ID/child heuristic. It verifies every raw
tree record against the corrected XML, rejects skipped/error XML, and exports
the controller-choice joins. This bounded verifier refuses mixed-depth or
partially reachable trees rather than guessing their union layout.

Seven focused unit tests cover the original 108-byte metadata fixture,
equivalent little-endian records, valid terminal IDs that resemble child
pairs, invalid/cyclic/unreachable spans, stale XML and raw HIRC bounds.
[verify_wwiser_patch.py](verify_wwiser_patch.py) additionally exercises the
actual pinned parser: the original big-endian tree, its equivalent
little-endian tree, six terminal-ID controls and two early-terminal controls.
All ten controls pass; [parser-controls.json](parser-controls.json) retains
their field output. The original six-bank comparison has **no field changes
outside this tree**, and no remaining skips or errors:
[six-bank-regression.json](six-bank-regression.json).

This fixes the demonstrated endian defect, not every possible decision-tree
heuristic. In particular, ambiguous early terminals whose numeric halves both
resemble valid child spans remain outside the proof. The unplayed outer switch
object `086de5b1` has depth 0 and unresolved audio ID 65536. Event `14177eb1`
directly plays inner switch `0694dfb0`, whose four raw terminal IDs all resolve
to installed HIRC objects. The outer sentinel is retained as unresolved and
does not enter the three choice mappings.

## Client-authored timing limits

The inner switch's transition table includes an immediate generic rule with a
3000 ms source fade/offset, a start-to-`161acc40` rule with a 10000 ms Exp1
destination fade, and an any-to-`2534fad1` rule synchronized to
`NextUserMarker` with a 50 ms source fade. More specific paths from short segment
`2badbbdb` or container `161acc40` to `2534fad1` use `ExitMarker` and jump to
playlist item `2c0a1d00`, the silent segment entry. Playlist transitions also
retain their authored marker timing. These fields are local music-engine
behavior, not recovered mission-script timers or a measured audible schedule.

Event `14177eb1` plays `0694dfb0` and sets a different State group,
`d72f1b3f=6277173e`. The descriptor's secondary event `72f2182b` sets
`a26a34dd=2f056c5d`, includes a stop action with authored `DelayTime=30000`,
and sets `d72f1b3f=37798a64`. This does not supply the missing
`556e3739` producer, and native use of that secondary descriptor field remains
untraced. No server delay should be fitted to these bank-owned fields.

## Provenance and reproduction

The original payload is 5136 bytes, SHA256
`2460a3b2d1a71c2ca0a769c181d422c45bc53df75056250841bc77c23431ca7d`.
It is bank tag `80d00ac7`, package reference `6056215c`, type 0/subtype 14.
The prior [integrity receipt](../../2026-10-21-audio-matching/integrity.json)
and [payload inventory](../../2026-10-21-audio-matching/payload-inventory.json)
retain the verified extraction and manifest provenance. The full-controller
join remains in [the mission bundle](../assets/gardens-spire-mission.json.gz)
and the prior
[parameter inventory](../../2026-10-17-presentation-pass/assets/controller-parameter-joins.json).
Native findings use the analyzed ELF and tracked patch manifest named by the
assets report; no new executable patch was made.

```sh
git -C /scratch/wwiser apply /repo/progress_logs/2026-10-22-audio-rollout/music-semantics/wwiser-be-tree.patch
python3 /scratch/wwiser/wwiser.py /scratch/banks/80d00ac7.bnk -d xml -dn /scratch/warbase-fixed
python3 tools/wwise_music_semantics.py \
  --bank /scratch/banks/80d00ac7.bnk \
  --xml /scratch/warbase-fixed.xml \
  --controller-bundle progress_logs/2026-10-22-audio-rollout/assets/gardens-spire-mission.json.gz \
  --output /scratch/warbase-verified.json
python3 -m unittest tools.tests.test_wwise_music_semantics
python3 progress_logs/2026-10-22-audio-rollout/music-semantics/verify_wwiser_patch.py \
  --wwiser /scratch/wwiser --bank /scratch/banks/80d00ac7.bnk
```

Bulk working state stayed in the isolated remote directory
`/tmp/d1-music-bank-semantics-20261022`; the original extraction was not modified.
