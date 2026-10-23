# Chamber of Night 177 — second offline reconstruction pass

The Witch objective now publishes the visible earned kill counter. Both retained
recordings show **1 of 3** and **2 of 3**, while the immutable baseline's actual
writer retains **0/0**. The correction initializes 0/3, updates only newly earned
distinct deaths, restores earned progress, and retains 3/3 when defense retires
the objective. A sparse progress update cannot reactivate a retired objective.
The final retained 3/3 is a consistency guarantee, not a newly observed retail
3/3 frame.

Only ordinary 177, `dd37b120/648999f4`, scenario `80d4c050`, is covered. Existing
combat gates, Witch destruction proof, Telthor terminal/quota ordering, narrow
recovery, population, VO, music, film, completion and reward policy are unchanged.
No RPCS3, commit or push occurred. Status: offline complete, pending root review.
The [prior report and its terminal-order addendum](../../2026-10-22-story-av-pass/chamber-night/README.md)
retain their original qualifications.

## Questions and evidence

[hypotheses.json](hypotheses.json) freezes four intake questions and the fifth
question discovered during new frame review, before implementing the correction.
[evidence-review.json](evidence-review.json) records outcomes and source limits.

| Question | Result |
| --- | --- |
| Does source/recording context contradict the Witch-clear defense music anchor? | No new contradiction. Both recordings switch to defense after the third Witch; the supported B defense landmarks follow. Exact activation and choices 2/4/8/16 remain unresolved. |
| Does Shard eligibility precede a provably living required support member? | No such member is identified at the sampled transition. Later red radar cannot classify optional approach survivors. Preserve current quota gating. |
| Is omitted VO11 a distinct second-scan line? | Yes: source identity plus B subtitles corroborate it separately. Its independent activation boundary remains missing; shared bubble prerequisites do not sequence speech. |
| Can captured empty startup F5:6 use an existing recovered callback? | No new callback. Source mode 0/null audio and captured +10-tick ordering do not justify a new timer. |
| Does the actual Witch counter reproduce visible intermediate progress? | Baseline fails at 0/0. Corrected native-input/registered-writer checks reach 0/3, 1/3, 2/3 and retained 3/3 without new combat credit. |

The [new frame receipt](reviewed-frames.json.gz) pins 176 deterministic samples
and eight exact contact sheets on NAS. Six initial windows cover both second
scans, Witch-to-defense transitions and Shard interactions; two denser windows
cover Telthor's terminal context. Every contact sheet was inspected at original
resolution. This is sampled review, not continuous frame-by-frame playback.
Original complete media and matches were reused; no redownload, whole-mission
extraction or fingerprint rescan occurred.

A is [LVnative's 2017 recording](https://www.youtube.com/watch?v=Ym7SR1xsF9k),
ordinary Director level 8/player 32, exact platform/build and editing unverified.
B is [Sir_Alan_Plays' 2016 TTK co-op recording](https://www.youtube.com/watch?v=WwoxRJd21mo),
mission 430–1310 only, exact platform/build/difficulty unverified. Their original
identities and clocks remain in the pinned prior `recordings.json`; media zero
is YouTube zero, rate 1, with no native/server clock registration.

The refreshed [Prima guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/chamber-of-night)
corroborates three Witches, subsequent defense, a Major Ogre and final Shard
Ghost; its Heroic substitutions remain separate. The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/chamber-of-night)
corroborates the short scan response before the deeper-Temple line. It is a
montage recorded January 25, 2016, not an elapsed gameplay clock.

## Content preserved and qualified gaps

[source-counter-binding.json](source-counter-binding.json) pins the independent
source contract, three distinct Witch identities and installed `916e81ae:F32:17`.
The existing numeric `Completed/Required` fields reconstruct the observed counter;
the original retail progress-arithmetic callback remains unrecovered.

[inventory-reconciliation.json](inventory-reconciliation.json) preserves the
complete 286-row scoped F1/F2 classification: 167 public rows, 91 unselected
alternatives, 15 ordinary approach producers and 13 retained ritual rows.
Serving scope remains 105 unique F1 and 14 F2, plus 47 F5 and one F6; no F11 or
F40. All prior source/category/placement qualifications remain. Candidates and
alternatives are not positive demand or a retail crowd census. The movie keeps
its own speech and the 16 objective sequence wrappers remain separately counted.

[sequence-prerequisites.json](sequence-prerequisites.json) records exact raw
config hashes and offsets. VO11/12 are mode 1 and both reference
`f385d0ca:F55:35`, the Hellmouth bubble reference. This is a concrete shared
condition, not an F5 predecessor or speech queue. B subtitles strengthen VO11's
identity without recovering the intermediate producer. The existing second-scan
producer already starts VO12; adding VO11 there would coarm two finite actions
with zero authored delay. Their shared condition does not sequence them. Fitting
the recorded gap remains unjustified. The frozen audio oracle was
not rewritten to promote the prior short fingerprint candidate.

Empty startup F5:6 remains a real captured state with no audio asset: mode 0,
duration 0.25, no prerequisites, null primary/alternate audio. The original July26
hardware identity and input/output bracket remain immutable in the prior report.
Its separate +10-tick start remains unresolved. Captured Playing+25 landing and
the previously reviewed helper-publication variance are unchanged.

The bounded strength score stays 2 at earned defense and 32 at the earned
Telthor cohort, retaining activation age. B's unique own 32 media remains in
living-Telthor context; shared 32/64 and retained earlier media do not identify a
new choice. Native predicates, native State, original quantities and some
VO/performance callbacks remain qualified gaps.

## Implementation and checks

Four mission files differ from the immutable seed: the Go projector, registered
JavaScript, its local command capability, and the new focused test. Existing
`clearedActors` facts supply the count; no new phase or durable journal field is
introduced. Each new qualified Witch death emits a progress-only F32 delta.
Objective restoration uses the same earned facts, and later objective retirement
preserves 3/3 rather than resetting it. No quota, terminal, recovery, lifetime or
reward predicate changes.

The new test uses actual selected/native ingress, the registered script and
projector, committed authority and a successful selected refresh writer.
[Complete counter records](objective-writer-comparison.json) retain two baseline
and 23 candidate F32 resources. Future disabled actors, foreign combatant/member,
foreign generations and duplicates cannot advance progress. Resume/VM reopening
with fresh Started retains 2/3; an explicitly retired objective remains retired.
Three earned deaths still enter the existing first defense and music 2 rather
than completing the mission.

The native terminal layout is the independent custom-server Crota fixture,
rebound counterfactually to Chamber source identities. It is not an original
retail Chamber kill packet or new physical gameplay evidence. Existing original
retail first-crack input and Telthor ordering/publication tests are unchanged.

| Trial | Result |
| --- | --- |
| Immutable production plus final new test | Both counter cases fail at 0/0; frozen runtime driver passes. |
| Corrected candidate | Both active and retired native counter cases pass. |
| Omit only the new progress effect | Both cases fail at the first earned count; initial 0/3 alone is insufficient. |
| Replace the sparse delta with phase 3 | Active passes; retired fails on reactivation. |
| Final restored focused suite | 220 cases / 41 top-level pass, zero failures. |
| Plain production server build | Pass on the same restored source. |

[validation.json](validation.json), [bounded controls](bounded-controls.json) and
[final commands](final-checks.json) record exact commands, hashes and logs. Earlier
fixture compilation and missing capability trials are retained separately and do
not count as acceptance. No old oracle or capture was changed.

The frozen runtime still has all 12 gameplay step identities/phase/wave and
ordered 328 F5 identities/arguments. [Full comparison](runtime-comparison.json)
finds all population bytes equal except independent random F1 SpawnSeeds, retained
verbatim in both ledgers. Three added counter publications advance the synthetic
writer clock by three ticks before defense; 13 later F5 records carry that offset.
This is explicitly unregistered to video, not a timing fit. Intro/landing ticks
and each run's retained music age remain intact. The unchanged trusted audio
ledger and coverage give **13 compatible / zero missing**, four unresolved action
roles and 243 weak observations [before](before-audio-evaluation.json.gz) and
[after](after-audio-evaluation.json.gz). These counts do not grade counter behavior
or audible timing.

## Handoff

[Source pins](final-source-pins.json), [exact code patch](changes.patch) and the
[12 KB changed-file bundle](changed-files.tar.gz) reproduce all 3,821 tested files
over the 3,820-file immutable seed. Only the four listed code/test files differ.
The leased current note has a separate [documentation patch](docs.patch) and
[pins](docs-pins.json); it preserves historical native and Telthor/recovery scope.
[artifact-pins.json](artifact-pins.json) pins the report artifacts.

No emulator, server or assist was started. The build lane is released; owned
source/temp/binary remain for root review. Physical display/audio, exact retail
population, VO11's intermediate producer and empty6's callback remain unvalidated.

Lesson: a complete combat gate can still omit independently visible intermediate
HUD progress. Verify the selected writer and preserve the objective phase when
adding earned counter updates; the final retired value is a separate consistency
claim from a visible final frame.
