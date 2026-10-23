# Shrine of Oryx 179 — second offline reconstruction pass

Production is unchanged. This pass corrects the evidence qualification for
predeployment reactor music and adds a focused regression for the distinct boss
and machine ending boundaries. The final suite passes **218 cases / 54 top-level
tests**, and the plain server build passes. No RPCS3, commit or push occurred.
Status: offline complete, pending root review.

Only ordinary `dd37b123/648999f4`, scenario `80d4c068`, is covered. Existing
Frigoris, required chamber clear, actual Ghost deployment, Sardok and qualified
core terminal/newer removal gates remain. Optional approach and boss supports
remain independent of completion. The [prior report](../../2026-10-22-story-av-pass/shrine-oryx/README.md)
and its original audio/capture oracles are unchanged.

## Questions and new evidence

[hypotheses.json](hypotheses.json) freezes four content questions before the new
regression. [evidence-review.json](evidence-review.json) records fresh source and
recording observations, alternatives and limits.

| Question | Outcome |
| --- | --- |
| Does branch 4-before-Deploy have the claimed independent music support? | The prior claim was too strong: early reference-zero offsets were treated as if they located positive playback. Positive landmarks occur after deployment. Retain the accepted best-effort producer, with weaker timing evidence. |
| Should boss death and machine destruction share their ending owner? | No. Both recordings, the transcript and original core inputs distinguish the boundaries. Existing production passes the new native-input/writer regression. |
| Does Sardok's source F40 recover a separate intro task producer? | No. The actor reference is exact; task, status, arguments and callback remain unjoined. No guessed task or acknowledgement added. |
| Can omitted VO5 use a qualified skiff/route producer? | B independently shows VO4 then VO5, but does not join an installed-version transport callback. Coarming at the existing VO4 event would lose their separation. The gap remains explicit. |

The [new frame receipt](reviewed-frames.json.gz) pins 187 samples across seven
bounded windows, with exact contact sheets inspected at original resolution.
Primary predeployment and both boss-to-machine windows discriminate event order;
secondary approach windows separately show the two Fallen lines. The primary
menu pause is retained as a viewing gap. This is sampled review, not continuous
full-frame playback. Existing full recordings and matches were reused; no
redownload, whole-mission extraction or fingerprint rescan occurred.

[ReaperMAN's primary recording](https://www.youtube.com/watch?v=Gwww5vD_K5Q) is
2015 TTK solo with level 33 UI and a menu pause; platform/build/difficulty are
unproven. [ZackGamer's secondary recording](https://www.youtube.com/watch?v=NMT2H8rwUnQ)
is 2014 pre-TTK solo with different Ghost voice. It corroborates choreography
and shared music, not identical installed 1.24 callbacks. Original full-media
hashes and zero-offset clocks remain in the pinned prior `recordings.json`.
There is no native/server/video clock registration.

The refreshed [Prima guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/shrine-of-oryx)
supports the route and ordinary bosses; its Heroic substitutions remain separate.
Its boss-completes wording is an overbroad summary compared with the later
machine objective in both recordings. The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/shrine-of-oryx),
recorded March 2, 2015, explicitly separates boss death, the destruction instruction,
Shrine destruction and ending speech. Narrative order is not native timing.

## Music evidence correction

[music-clock-correction.json](music-clock-correction.json) retains the exact raw
peaks, hashes and supported ledger rows. In primary A, the Deploy prompt is
visible at 1204 and deployed Ghost/VO12 follow near 1208–1209. The supported
`40000539.wav` landmarks are **1244.06–1257.22**, during boss combat. A raw peak
with reference-zero offset 1187.79 has positive landmarks 1227.24–1232.03; the
peak with offset 1203.61 has landmarks 1227.20–1257.27. These are extrapolated
media-zero intercepts, not observed onsets or server activations.

The original positive identity therefore does **not** independently establish
branch 4 playback during the preceding Ghost-prompt wait. It also does not prove
that music was absent then or contradict the accepted producer. Mask 2 at chamber
admission and best-effort mask 4 at earned chamber clear are preserved, including
activation age, native eligibility/State limits and alternatives. No timer, mask
or independent ledger decision was fitted to compensate for this correction.

The native secondary remains at qualified Sardok death: its own Switch ending,
authored 20s targeted release and State reset are preserved. VO13 belongs to the
boss-to-machine instruction; VO14/outro and completion belong to the qualified
core terminal/newer removal. Source actions and complete writer records support
these distinct owners without claiming audible native execution.

## Other content and remaining producers

[inventory-reconciliation.json](inventory-reconciliation.json) preserves all 133
F1 and 16 F2 identities. The 71 normal-route F1 rows remain 34 used, 35 unused
siblings and 2 unresolved dropships; other 62 keep their separate scopes. Normal
F2 has five used and two unresolved pilot/deployment identities, with nine
outside that scope. Candidate alternatives and placements remain distinct from
positive demand, live population and earned deaths. Optional survivors do not
become new boss or core gates.

The complete producer census remains38 F5 and one F40, no F6/F11. The F40 raw
[source receipt](performance-source.json) independently confirms
`879f48fa:F40:54` config `80d4cf36` binds Sardok `F2:27` at descriptor+0x44.
That reference does not supply a task hash, status predicate, argument vector or
activation/acknowledgement policy. Arrival animation alone cannot choose its
server producer.

The [source prerequisite recheck](approach-sequence-prerequisites.json) finds
VO4 mode 2/F58:18 and VO5 mode 1/Gatehouse F55:22. Secondary B shows VO4 around
134–140 and the distinct invasion line around 154–156. The installed VO5
[actions](selected-sequence-source.json.gz) are real, but a bubble reference is
not a recovered transport callback. The existing VO4 producer competes with a
same-event addition, and mode 2 preserves original age rather than guaranteeing
a queued full line. No speculative transport population or speech FIFO was added.

## Runtime verification

The sole code-tree addition is [the new focused test](../../../v2/internal/bap/shrine_oryx_second_pass_test.go).
It uses the registered script/projector, native Sardok terminal/getters and the
immutable original core birth/terminal/removal through ordinary selected ingress.
The declared travel/chamber/Ghost prelude retains its typed decoder-boundary
premises. Sardok's terminal framing is the independent Crota fixture rebound to
source identities; core bytes are the original accepted October 13 custom-server
native capture. Neither is relabeled as new retail hardware gameplay evidence.

[Complete successful F5 writer records](ending-writer-comparison.json) are
retained at four boundaries: Ghost prompt, Sardok death, core terminal before
removal, and newer removal. Reactor secondary and VO13 are present after boss
death while ending 14/outro 2 stay cold. A bare terminal alone does not complete;
the newer original removal earns ending 14/outro 2 and settles completion.

The meaningful control moves only the existing finite finished presentation to
Sardok death, retaining its identities and actual machine completion gate. The
new test fails four early ending assertions. The frozen aggregate audio evaluator
still gives **13 compatible / zero missing**, showing why total coverage cannot
establish the right event. Mutation bytes were restored before final checks.

The [baseline](baseline-audio-evaluation.json.gz) and
[restored final](final-audio-evaluation.json.gz) each retain 13 compatible,
zero missing and 283 weak observations under the same trusted ledger/coverage.
[Full runtime comparison](runtime-comparison.json) proves both new executions
exactly equal the prior accepted `after.json`: all 22 step IDs/indices/phases and
347 F5 emissions, arguments and ticks. The [wrong-ending control](control-wrong-ending-audio-evaluation.json.gz)
keeps the aggregate count despite its misplaced event. No original oracle or
comparison code was weakened. Complete typed core inputs are used; no scalar-only
F1 absence claim or consumption-as-death inference is introduced.

[validation.json](validation.json) records exact commands and limits. The restored
suite covers source constructors, native routes/actors/core, optional survivors,
checkpoint/reentry, presentation and once-only rewards. All 218 cases / 54 top-level
pass, plus the plain production build. Integration owns full-repository checks.

## Handoff

[Source pins](final-source-pins.json), [exact test patch](changes.patch) and the
[1.7 KB changed-file bundle](changed-files.tar.gz) reproduce all 3,821 tested files
over the 3,820-file immutable seed. Production is byte-identical to that seed;
only the new test differs. The exact leased current note has a separate
[documentation patch](docs.patch) and [pins](docs-pins.json), qualifying the music
evidence while preserving historical native scope. [Artifact pins](artifact-pins.json)
cover this handoff.

No emulator, server or assist was started. The build lane is released; owned
source/temp/binary remain for root review. Exact retail populations, VO5/transport
and F40 producers, native music State/eligibility and physical audible timing
remain qualified gaps.

Lesson: use positive landmark intervals to locate evidence in a recording, and
check the actual writer at each distinct content boundary. A plausible
reference-zero offset and a passing aggregate audio count can both hide a wrong
causal conclusion.
