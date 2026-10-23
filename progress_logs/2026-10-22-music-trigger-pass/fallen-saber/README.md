# FALLEN SABER music reconstruction — 2026-10-22

Ordinary node285 now retains cue2 during earned Warsat defense and the actually
carried Arc Hall charge, then cue1 after the arena guard pair admits SABER.
Both stop on actual owned departure, interruption and completion. Sleeper286
keeps its previous policy. This is a lower-confidence event reconstruction under
the [music contract](../worker-contract.md); gameplay and VO are unchanged.

The complete source review and installed bindings reuse the
[earlier report](../../2026-10-22-audio-rollout/strikes/fallen-saber/README.md).
A is M9zwPTjPjtg (1235.998s), B is B-twAd6IgXw (966.484s), independent source
clocks. [A frames](context-a.json) and [B frames](context-b.json) cover the
Warsat, bunker, carried charge, entry guards, boss and ending. Sparse music
fingerprints remain candidate identities; the evidence does not establish
retail callback timing or an exact controller choice.

| Command and inferred event | Source context | Confidence and strongest alternative |
| --- | --- | --- |
| cue2, no arguments: earned Warsat defense | B23623922 supports201.387–211.534 during visible Warsat combat180–230. | Low. Cue1 may instead provide continuous battle music; shared stems/global State make weak peaks nondiscriminating. |
| cue2: actual Arc Hall carry; stop on accepted drop/deposit | A23623922 supports824.169–873.883 and7214639 supports885.702–897.358 across charge/breach/bunker; B269514356 supports505.684–506.172 during carried corridor500–520. | Low-medium event inference, weak command identity. A larger continuous bunker policy or room entry remains plausible. Existing accepted carrier/Arc Hall guards determine activation; an unparented live object is insufficient. |
| cue1: both intro servitors cleared and boss admitted | B18130396 supports721.862–722.977 and89072754 supports743.549–745.662 during the boss650 onward. A boss appears about990. | Low-medium. Cue2 could be late intensity rather than the earlier controller; no unexported choice is invented. |
| stop/release | Accepted interruption, owned travel, carry drop/deposit and qualified terminal death. | Cleanup follows existing state. No ending-media/stinger or exact audible transition credit. |

B35793218 at935.416–952.970 is outside the strike (orbit/Tower visible by900),
and is excluded. Weak intro evidence (one landmark) does not justify forcing
cue_intro; loading/native overlap remains possible. Empty ascent and unresolved
Russian-named controllers are inventoried gaps, not speculative new starts.

The source-linked commands are F5 `43d0e587:5:0` and`:5:1`, with empty authored
parameter tables, so neither receives argument bits. Shared Sunless-bank raw
verification is preserved as [cue1](cue1-native-verified.json) and
[cue2](cue2-native-verified.json): e7 primary5914cf71 plays01fd2283 and e8
primary72912f72 plays36685d4d; both set music-active State. Their secondaries
set Switcha26a34dd=2f056c5d, queue native Stop20000ms and reset State.
The e8 release switch has a null tree branch; cleanup is not asserted to play
a tail. State556e3739 eligibility and exact native callback remain qualified.
The outer unresolved node is bypassed by the direct Play targets. Wwise owns
its native delay; no server timer was added. Inactive-controller stop precedes
active Play so the shared State reset cannot follow the new start.

The real registered driver completes Warsat→Ghost hatch→coolant→carry→guard
pair→SABER→Results. It checks withheld/stale carrier authority, observer reset,
accepted drop/pickup, delayed guards and terminal cleanup. Production tests also
exercise VM reopen, a genuinely different admitted primary core, selected
writer receipts and retained StartTick; accepted interruption stop followed by
matching cancellation or same-epoch respawn starts afresh, while cancellation
before stop delivery preserves age. Stale/foreign resumes do not restart music.
Cold constructors stop the two ordinary controllers. Existing frozen hatch
publication assertions retain their original group and compare the entire
failed/retried batch, including music, byte for byte.

[Final tests](final-resume-tests.jsonl.gz) pass129 tests/subcases. The
[old-source control](final-control-tests.jsonl.gz) fails both music assertions
while its full gameplay evidence driver still completes. Earlier diagnostic
runs remain archived: the first found a missing selected-parent field in the
synthetic input and an older exact batch-size assertion; later writer checks
exposed reused test publication IDs, corrected to unique IDs. These were test
setup issues, not hidden production failures. [Validation](validation.json)
records all retained results. The [patch](production-diff.patch) and
[source receipt](source-receipt.json) pin the reviewed tree. Scratch:
`a3950x:/tmp/d1-music-trigger-20261022-fallen-saber`.

The same reviewed ledger and separate [trusted coverage](trusted-controller-coverage.json)
are used for [before](runtime-before.json) and [after](runtime-after.json).
Audio feedback stays5 possible VO bindings and706 identity-unresolved
observations ([before](feedback-before.json.gz), [after](feedback-after.json.gz)).
The two new music commands earn executable policy coverage, not stronger music
identity or audible accuracy. No synthetic driver time is assigned to a video
clock. No RPCS3, commit or push.


2026-10-22 Family11 replacement addendum: the [new source/native review](f11/README.md) supersedes the provisional F5 command ownership and carrier-only music lifetime above. Ordinary285 now uses sole F11 controller43d0e587:11:45, with145 focused cases passing; the historical run and its claims remain unchanged.
