# A Hero's Return203 bounded cinematic audit — 2026-10-22

No mission production change is warranted by this audit. The existing adapter
owns the installed ending film, waits for admitted native readiness, and retires
only after its owned movie feedback. Film audio remains inside F6; no parallel
F5 sequence, F11 controller, soundtrack decode, fitted duration or forced next
destination was added. `notes/heroes-return.md` now corrects its stale claim that
the ending was still pending.

This is the coordinator's bounded cinematic follow-up after the39-mission pass,
not another full Black Garden run. It reuses the qualified source packet,
October14 native ending, normal-admission controls, and the accepted Black
Garden report. No emulator, new video download, RPCS3 action, gameplay assist,
commit or push occurred. No shared lease was used.

## Complete source and ownership

The installed successor is203 / `cine_end`, hash `55173a82`, category
`4d78882e`, selector `0882f5dca80510ae90e2eb04`; it is not CityArrival or a Tower
alias. Scenario `80c3e004` / `cinematic_trv` has literal primary/world checksums
`a3198561` / `d56dca6e`. The current source fixture embeds all57 complete raw
resources, independently rehashed by [verify_evidence.py](verify_evidence.py).
All five normalized scene identity sets match the independent source fixture:

| Slice | State hash | Applicable sensors | Movie |
| --- | --- | ---: | --- |
| 0 | `44cc2544` | 21 | none |
| 8 | `8b000da4` | 21 | none |
| 16 | `304efaa6` | 21 | none |
| 17 | `721afe96` | 22 | `5c6751f4:F6:0` |
| 24 | `cb9f9003` | 21 | none |

The21 common globals are16 F12 players plus one each F15/F16/F17/F34/F39.
Only17 adds the placed movie
`cine_123a_end_phase.cine_123a_end._cinematic`. Source object `80c3e018` joins
placed wrapper `80c3e019` to config `80c3e01b`, runtime `80802286`, authority
`8080254d`. Its literal phase ordinal0/hash `721afe96` is separate from scenario
hash `f2749b24`. The unplaced same-name source object grants no second film.

The raw catalogue summary has27 declared slots/22 descriptors across three
objects, including two F6, two F59 and two F60 declarations. This is a different
scope from the22 unique applicable runtime sensor identities above; no raw
declaration was silently counted as another placed controller. There is no
applicable F1/F2 population, F5, F11 or F40 in any of the five complete slices.
There is consequently no supported spawn/wave or parallel VO/music policy to
add to this auxiliary film activity.

## Retained native evidence

[evidence-verification.json](evidence-verification.json) checks all29 hashed
artifact/reference entries in the original ending receipt, its157 safe inner
records, and the independent review's input identities. Current tools strictly
frame all904 S05 records and decode both C12 event envelopes. Full typed movie,
player and lifetime interpretation remains attributed to the retained
[independent native review](../../../captures/ps3/analysis/20261014-black-garden-native-completion/ending203/independent-ending-native-review.json),
not a new schema re-decode. The read-only
[original trace check](original-trace-verification.json) independently verifies
all157 safe rows against the995-row original: line hash, direction, connection,
timestamp, payload hash, envelope size and exact inner body.

| Original frame | Observed boundary |
| ---: | --- |
| 583 | Actual203 Current17; entry ordinal17 |
| 608 | Player content2 Ready, not Started |
| 611 | Fresh content2 Ready/Started |
| 658 | Source phase0/hash `721afe96`, map2, movie Playing |
| 659 | Owned `5c6751f4:F6:0` Started2120, serial1375559617 |
| 811 | Same owned movie Retired734, newer serial1375559618 |
| 812 | Movie authority Retired |
| 813 | Terminal lifetime8/index1/Empty/map−1 |
| 818/823/827 | Natural C20/C0e/C1a departure |

The120.85 seconds between native Started and Retired are an observation, never
a server timer. The retained images show the Tower ending film and later
Orbit; the separate original menu input/response supports liveness. The
ending journal is `filmRetired=true`, `phase=postgame`, `completed=false`, with
zero pending effects and no awards. Completed Black Garden201 revision9053,
its original assisted-combat limits, and once-only XP/history/rewards remain
separately preserved by the original reward review. The ending itself used
ordinary UI without replaying combat, completion or awards.

This evidence is the October14 custom-server/RPCS3 trial, not hardware retail
ground truth or a new native run. Its boot receipt names
`EBOOT.1.24.signon8443.signedmanifest.elf`; the corresponding bootstrap patch
provenance is
[this manifest](../../patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
The audit does not independently establish an ELF hash from that boot receipt.

## Current path and meaningful controls

The current adapter supplies only a cold Idle movie in slice17. Normal leased
C03 admission, actual Current17, separate content2 Ready/Started and the settled
load gate activation. Unrelated predecessor readiness cannot grant the movie.
The terminal effect requires the owned retirement, correct scene and postgame
state. No gameplay completion, checkpoint, reward, combat input or forced
successor belongs to203.

[focused-test-summary.json](focused-test-summary.json) and the full
[JSON test log](focused-tests.jsonl.gz) contain14 passing top-level tests,
18 cases including subtests, with zero failures. These are existing controls
run against this audit's exact source; no implementation-mirroring test was
added for a no-change result.

- Hero's six tests check full source coverage/raw hashes, real requested
  resource identity, all five cold slices, strict terminal prerequisites,
  normal leased admission, owned feedback and whole-write retirement retry.
- Hero rejects another owner/sensor, stale serials, duplicate retirement,
  Ready-only playback and unearned terminal publication. Its failed-write
  test preserves the original payload/context until ordinary traffic retries.
- Six shared movie tests cover old-scene readiness, foreign scene feedback,
  partial load/activation prefixes, retained native retirement, strict unknown
  definitions and the replacement identity fence. These do not claim actual
  fully readmitted Hero replacement coverage.
- Two native-result tests preserve the original frozen quest decision and
  event body across failed writes/transport replacement; Hero itself grants no
  quest result or reward.

The earlier normal203 source review also retains two precise compiling semantic
controls. Its then-pending-native limit is superseded only by the later ending
capture above; that historical review was not rewritten.

## Exact tree and limits

[tested-source-receipt.json](tested-source-receipt.json) pins18 relevant files;
all13 intake files matched the isolated tested tree. The complete2,487-file
source manifest is retained in
[tested-full-source-manifest.json.gz](tested-full-source-manifest.json.gz).
The base was released `integration-25/source`, with the accepted
ResumeActorCommands quartet overlaid together; only two of those files differed
from the base. No moving mission or collector WIP was imported.

The coordinator separately owns the active-film replacement circular-wait fix.
This audit tested `story_generation.go` hash `c43e9800…`, while current shared
source is `4714c99c…`. [source-variance.json](source-variance.json) records both
complete hashes. The final coherent integration must cover that released
successor dependency; no duplicate Hero patch or replacement test is claimed
here. There is no other relevant source variance at closure.

Default Empty spawn remains reconstructed. Opaque config words
`99e41606` / `01000000` establish no exact duration or successor. Current17,
the exact film, terminal lifetime8 and natural Orbit departure were observed
in the prior native trial, but are not universal retail-callback proof.
The asset-owned audio was not separately waveform-graded. This audit makes no
new full-suite, CI, native reconnect or soundtrack-parity claim; root owns the
final coherent validation.
