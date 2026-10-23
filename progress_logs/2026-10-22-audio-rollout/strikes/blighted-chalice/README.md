# Blighted Chalice sound-feedback repair — October 22

Ordinary Director **335** gains two missing speech controllers: the travel
exchange on the earned Hall of Wisdom approach and the warning when the earned
blight gate opens onto the final acolyte room. The registered runtime now emits
five narrative controllers instead of three. Sound feedback improves from
**seven compatible / five missing observations** to **12 compatible / zero
missing**. These are compatible source-controller outputs, not audible native
playback or proof of exact retail timing.

Both anchors are explicitly reconstructed from reviewed recording context and
existing qualified progression. No original retail F5 capture or exact native
trigger volume was recovered. No fixed timer, music mask, native State, wave
criterion, quest credit or reward policy was invented or changed. Existing
runes, shrine and completion cues remain.

## Scope and lifecycle

`BlightedChaliceDirectorDefinition` grants the two new cues only to registered
node335. Nodes87,327,336 retain their previous active producers. This matters
because the primary's exact selector/platform is unknown and the secondary is
explicitly a quest run. The shared catalogue now knows both controller identities
for cold stopped construction; that does not grant another alias an active
producer. Registration, matchmaking, Heroic reward and At the Gates eligibility
checks remain unchanged.

Only the **third newly qualified Husk deposit** arms both pending narrative
intents. Wisdom admission consumes the travel intent; first Shrine admission
retires an unplayed travel intent. A current-generation bound-dead entrance
blight consumes the warning intent. Streaming absence, stale generations and
old epochs cannot start the warning. Both intents and the existing once-only
presentation journal survive reopen and retry. Old gate-complete/later Malok
snapshots without the fields gain neither historical cue on reentry.

Changed production files are the strike script, game definition and BAP
definition. Two focused test files cover earned boundaries, retained reopen,
skipped approach, legacy late state, alias capability isolation and production
effect/wire projection. The coordinator integrated the two complete package
rows from [shared-map-entries.json](shared-map-entries.json) into the shared map
and independent fixture. This worker did not edit those shared files.

## Whole-recording and source review

Primary [wxIokoKtOTI](https://www.youtube.com/watch?v=wxIokoKtOTI) shows the full
TTK/April Update activity, level40 characters and English subtitles; it does not
film the exact quest/Director selection or establish platform/build. Secondary
[gRMuv8Ikcfw](https://www.youtube.com/watch?v=gRMuv8Ikcfw) has an explicit quest
title and the At the Gates return-to-Variks tracker at 644s. It corroborates
dialogue and route, without supplying ordinary335 quest/reward policy.

All 26 primary and 22 secondary frames at 30-second intervals plus 27 precise
contexts were inspected: **75 frames**, not continuous playback. The
[frame manifest](frame-manifest.json) retains remote paths and hashes.
[reviews.json](reviews.json) records qualifications, observations and every
review decision. Bulk recordings and contact sheets remain ignored/remote.

| Activity portion | Primary reviewed context | Comparison / resulting behavior |
| --- | --- | --- |
| Flight and opening | Flight briefing0–30s, Pits60s, locked exit90s | Loading narration and native music ownership remain unresolved; no duplicate landing cue added. |
| Runes and Husks | Matching Ghost subtitle94/96s; three-wave/Husk/deposit route through270s; Circle of Bones300s | Existing native mixed runes controller1 stays. All three current deposits still earn the hunt; no change to population or Husk policy. |
| Travel | Eris subtitle355–366s crossing Circle of Bones→Hall of Wisdom; Ghost response369s | Missing mixed controller7 starts once on the earned Wisdom admission. Exact original arming boundary remains unknown. |
| Shrine approach | Eris/Ghost/Eris subtitles484/489/492/496s during Clear a Path | Existing mixed controller8 stays; its native alternative branch owns the whole exchange. |
| Blight gate / acolytes | Closed gate540s; Shadow Touched and warning subtitle561s; acolyte objective566–570s | Missing controller6 starts on the qualified entrance-blight death that opens the acolyte approach. This coarse earned anchor is not claimed as an original F29 trigger. |
| Malok | Boss objective600s; combat/deaths through720s | Existing attack progression, blight refresh, actor authority and death-witness policy remain. |
| Ending | Ghost subtitle730/733s, Eris739/750s, completion and sphere teardown750s | Existing mixed controller9 stays. No parallel individual ending calls, fitted delay or new sphere-effect producer. |

[Destinypedia](https://www.destinypedia.com/Blighted_Chalice) and the
[D1 wiki mechanics account](https://destinygamewiki.com/wiki/Blighted_Chalice)
were consulted for qualitative route and dialogue alternatives: Husk locks,
travel, blight approach, acolytes and Malok. Later revisions, quest/Heroic
selection and rewards are not transferred into the ordinary policy.

The immutable focused package bundle has seven non-null controllers/roots,
28 descriptor banks and 23 media identities, with five byte-identical stream
aliases preserved. Primary-registry enumeration also retains three null F5
roots. [source-summary.json](source-summary.json) independently extracts object
`80d579da`, its 13 slots and 11 configs after compressed-block verification.
The registry contains ten F5 slots, native `music` F11 and wormway/reactor F55
references; it declares no F29/F58 volume here. Other mission/inherited objects
can still own triggers. No global music policy follows from this bounded table.

[bank-review.json](bank-review.json) independently reads raw version89 HIRC
event→Play action→Sound→sourceID paths: **31 controller/event/media links across
28 banks**. Primary and alternate event IDs remain distinct even when their
media bytes agree. Only those independently verified start paths gain role
qualification in [qualified-bundle.json.gz](qualified-bundle.json.gz). Frozen
source bundles, matcher peaks and alias normalization remain unchanged.

The new source bindings are:

| Cue | Exact source identity | Positive evidence |
| --- | --- | --- |
| `hunt` | `0234f6c3:5:7`, `mix_kng_030_010_30`, config`80d58079`, root`80d58084` | Unique media`2c195f60`: primary44 landmarks across11.61s, null3, matching subtitle; secondary14 landmarks across10.33s, null2. Primary Ghost response`2762d06c`: five landmarks plus exact subtitle. |
| `blight-warning` | `0234f6c3:5:6`, `mns_kng_030_070_seq`, config`80d58078`, root`80d58083` | Unique media`0c8d0798`: primary73 landmarks across7.52s, null3, exact subtitle; secondary88 landmarks across7.52s, null6, matching room/speaker context. Primary/alternate descriptor aliases preserve the same waveform. |

Full-catalogue enumeration leaves no additional producer for either distinctive
new passage. Controller7 also contains speech shared with controller4; the
repair chooses7 from its unique matched branch, not the shared line or its
name. Both new parameter tables are empty. Native mixed-branch selection,
authored subevent delays and playback stay client-owned; the server sends no
invented allowed mask. Landmark support intervals are not audible onsets or
server activation times.

## Executed runtime and feedback

[full-mission-runtime_test.go.txt](full-mission-runtime_test.go.txt) is an offline
driver copied into the owned remote scratch. It opens the **actual registered
node335 definition**, dispatches reconstructed admitted inputs and calls
production `blightedChaliceEffects` for real commands. It does not simulate a
parallel mission. JSON is collected from the `CHALICE_AUDIO_RUNTIME` verbose
test prefix; no report-path environment flag is added.

[final-runtime.json](final-runtime.json) passes 12 traversal checks and emits
controllers **1→7→8→6→9**, at opening clearance, earned Wisdom entry, Shrine
entry, bound-dead blight and qualified Malok death respectively. All five have
empty argument vectors. The focused game cohort passes eight top-level tests /
25 total pass lines; the BAP cohort passes 17 top-level / 66 total, including
independent source/cold construction with 71 shared bindings. The exact fixture
hash is in [source-fixture-receipt.json](source-fixture-receipt.json).

[audio-ledger.json.gz](audio-ledger.json.gz) keeps all 190 raw peak observations,
including 178 unresolved/rejected identities. Its 12 explicitly supported
observations remain immutable across feedback runs:

| Actual runtime | Compatible observations | Missing compatible output |
| --- | ---: | ---: |
| Baseline, three existing controllers | 7 | 5 |
| Final guarded ordinary335, five controllers | 12 | 0 |
| Scratch-only removal of the new travel call | 9 | 3 |

The [final feedback](final-feedback.json.gz) grades controller compatibility
only. The [control feedback](removed-hunt-feedback.json.gz) detects the three
missing travel observations while all 12 gameplay checks still pass.
[control-receipt.json](control-receipt.json) proves exact source restoration;
the shared/local production script was never changed for that control.
Other-alias and historical-state negatives are exercised separately by the new
focused tests.

[hypotheses.json](hypotheses.json) retains causal alternatives and discriminators;
[analysis.md](analysis.md) records executed commands and failure boundaries;
[validation.json](validation.json) retains file hashes and counts. No RPCS3,
audible playback, original retail packet replay or server/video clock
registration ran. The coarse anchor uncertainty, unobserved native branches,
loading/music ownership and sphere teardown remain explicit gaps. The
coordinator owns the final combined-tree test/staticcheck pass.
