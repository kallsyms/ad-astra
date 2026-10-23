# The Coming War 232 — fresh second offline pass

No production change is warranted by this bounded pass. It adds one focused
actual-ingress regression for the existing Syrok music boundary, preserves the
accepted population/VO/music policy, and makes two content gaps more precise:
the interior Knight is visible but its source placement is ambiguous; the reveal
speech lacks a recovered producer/variant and safe serialization boundary.

The four questions were written before implementation in
[hypotheses.json](hypotheses.json). The prior
[combined report](../../2026-10-22-story-av-pass/coming-war/README.md) remains
intact. This report distinguishes new observation from corroboration; it claims
no new audible or native gameplay acceptance.

| Question | New discriminator and outcome |
| --- | --- |
| Reveal Eris 6/Oryx 7 versus alternate 8 and F40 | Raw source recheck confirms 6/7/8 have zero prerequisites, mode 0 and separate actions, with durations 1.916/8.691/5.739 seconds. Controllers 6/7 have zero action delay; 8 owns a 0.15-second action delay. F40 visage 65 binds ordinary F1:24; chimera 66 binds Syrok F2:6. Dense secondary frames separate Eris 171–173 from Oryx 174–181. These observations do not recover the performance task/audio dispatch, 7/8 eligibility or a safe independent producer. Coarming 6/7 on one event has no proven serialization. Retain the gap. |
| Omitted interior population | Primary 402s clearly labels a Taken Knight during the retreat. Current escape demands contain two Phalanxes and three Psions. Two concrete ordinary Knight groups remain: `hall_anchor_squad01` at 275.03,-802.06,74.22 and 02 at 267.67,-782.75,74.22. The footage lacks a measured camera/world transform that uniquely chooses one; the secondary edit at 206s removes the interior combat. Do not turn one sighting into two source allocations. Extra Phalanx group identity/count also remains ambiguous. |
| Lower reaction → upper whispers → name | Both dense routes preserve that order. Raw F5:2/4/5 require their distinct authored F58:19/21/22. Keep the existing best-effort F29:55→67→mission27 anchors and premature-ceiling negative. Mode2 prerequisites retain activation age; they supply no new speech queue. |
| Does an untouched Syrok getter select boss music? | The actual C06/registered-runtime/selected-writer check rejects full 15, foreign-generation 8 and retired-positive 8 while retaining mask 16; a current live intermediate 8 earns 32 once. The deliberately permissive raw-positive mutation fails at full 15. The existing production witness is corroborated. |

[source-review.json](source-review.json) rehashes eight exact installed config
payloads against the qualified binding inventory. It preserves the F5 raw header,
mode, duration and prerequisite rows, and the F40 declared bound-resource pairs.
Those pairs are actor/squad ownership facts, not proof of speech ownership.
The existing read-only
[native F5 contract](../../2026-10-22-story-av-pass/eye-of-a-gate-lord/native-f5/contract.json)
supplies prerequisite/age semantics. No new Ghidra session occurred.

All 187 new sampled frame files, covering 180 unique recording/second pairs, were
visually reviewed in six contact sheets. The
[review ledger](dense-review.json) records the individual windows, observations,
edits, limits and prior evidence hashes; the
[frame manifest](dense-review-frame-manifest.json) pins every JPEG and source
video. Full recordings/audio/matches were reused in place; no unchanged whole
mission was downloaded, extracted or fingerprinted again. New frames/contact
sheets stay under the assigned NAS media directory.

The primary [Shacknews recording](https://www.youtube.com/watch?v=tonza33IBEU)
is 2015-09-15 with the normal level 25 card; platform remains unidentified. The
secondary [Ishtar recording](https://www.youtube.com/watch?v=v4HAQII9hbk)
identifies PS4/SHAREfactory and contains edits. The retained source is PS3 1.24.
The rechecked [Prima walkthrough](https://primagames.com/news/destiny-taken-king-coming-war-story-mission)
corroborates interior Taken combat and retreat, while the
[Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-coming-war)
corroborates reveal and evacuation narrative order. Neither supplies quotas,
wire identities or the missing callback.

Complete scoped inventory remains 71 groups, 59 F1/12 F2: 16 used, 19 ambient or
performance candidates and 36 unresolved. Presentation remains 37 F5, 5 F6, 1 F11 and
14 F40. The source catalogs and population policy are unchanged; the prior complete
inventories remain the disposition record. Candidate alternatives are not counts.
The ordinary 232 selection, distinct 231 film, landing/outro ownership, Syrok and
both arena quotas, outdoor source-volume staging, panel, checkpoints, rewards
and quest credit retain their accepted implementation. No additional completion
gate or fitted timer was introduced.

The [new test](../../../v2/internal/bap/coming_war_second_pass_test.go)
uses the existing independent native F2 encoder and actual published Syrok
generation. Its generated C06 bodies enter normal feedback and registered
activity input; its F5/F11 observations come from successful serialized selected
writer output. It also sends the valid lower/upper/name/reveal route inputs
without artificial driver delays. This is a minimally spaced contract path;
its zero elapsed test clock is not physical traversal or audible timing.
[Complete writer output](final-writer.json) and generated C06 bodies remain
reviewable. The [control log](permissive-getter-control.log) retains the precise
expected failure, without changing production admission or the fixed oracle.

The [frozen comparison](fixed-oracle-receipt.json) finds intake, final and the
prior accepted registered route exports structurally identical: 16 presentation
emissions and 17 population emissions. Unchanged frozen ledger/coverage feedback
is 22 compatible, 1 missing and 777 unresolved. The missing supported observation
remains secondary OryxF5:7. F11 is outside this F5 evaluator's grading contract;
these counts do not establish music branch playback or timing. Both versioned
[intake](intake-feedback.json.gz) and [final](final-feedback.json.gz) feedback
are retained.

Validation used the exclusive a3950x source and a root-granted build lane,
`GOMAXPROCS=2`, the shared warm cache and owned Go temp directory. The final
[receipt](check-receipt.json) records the expected mutation failure, restored
focused pass and plain server build. The exact focused command was:

```sh
GOMAXPROCS=2 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-mission-second-pass-20261023/coming-war/go-tmp \
go test ./v2/internal/bap ./v2/internal/game -run ComingWar -count=1 -v
```

It passes 22 top-level tests in both the intake and restored final run. The plain
production server build passes; its binary SHA256 is
`04222ff8eb8c94950bcbf5e21d100f57ca12cb5b5e00ab0a181126d62a594412`.
[The final focused log](focused-final.log) retains every selected case and the
complete runtime/writer export. Formatting and scoped whitespace checks pass.
Root owns combined-tree validation.

[Source delta](source-delta.json) compares every immutable-seed file and finds
exactly one addition, the owned regression, with zero modified/removed files.
[Scoped pins](final-source-pins.json) identify 21 mission/dependency files.
[The exact patch](owned-test.patch) and the local new file match the tested
overlay; no full repository archive was made. The immutable source is
`a3950x:/tmp/d1-strike-second-pass-20261022/integration-final/source` and owned
scratch is `/tmp/d1-mission-second-pass-20261023/coming-war/source`. The build
lane is released; owned scratch/evidence is retained for root review.

This pass used no RPCS3, memory writes, client patches, account changes, commit
or push. Earlier assisted completion is inherited with its existing limits.
The useful new lesson is to retain the concrete missing discriminator: a second
recording with a combat edit cannot corroborate the omitted cohort, and adjacent
visible speaker changes cannot create a native speech serialization contract.
