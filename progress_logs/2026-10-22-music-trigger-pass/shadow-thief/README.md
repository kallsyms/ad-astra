# Shadow Thief music policy — 2026-10-22

Adds the missing introduction and retained main-music policies to ordinary305.
The main controller allows masks3,5,40 and1032 at earned Warrens, first-Taniks,
Ketch and final-fight boundaries. Its native volume eligibility, Switch/State
tree, playlist transitions and fades remain client-owned. These are reconstructed
event policies from one recording, without fitted server delays. Existing VO,
encounters, objectives, retreat thresholds, rewards and variants are unchanged.

## Complete music review

Source4ts2kKx5A60 is uploader-labelled PS3, uploaded2016-07-22; exact build and
difficulty are unverified. No second usable recording exists in the acquired
corpus. AudioSHA256db120c62e0ba6fd386a3a3dc4eefca1c316b228d67a839d6aaa6583847e6ec10;
videoSHA25626cca995c572690a16de359178ddd07e42832ff62e7b36dbd0832a663e5c9b9f.
`music-context.json` and `music-dense-context.json` pin sampled frame times/hashes.
Frames establish visible event context; neither waveform alignment nor a first
matching landmark establishes an onset, native callback or elapsed-time policy.
No model audio-listening claim is made.

| Source passage and visible context | Controller/policy | Confidence and alternative |
| --- | --- | --- |
| Opening travel10–60s;67s media199476243 has9landmarks22.756–36.177 | Intro F5:0 marker0 on the first admitted launch;255 on departure. Never replay on return. | Strong media/controller identity, moderate entry anchor. Earlier loading/Playing boundary remains possible. |
| Temple title75s, Warrens add combat95–150s; weak bit2 support142–145 | Main F5:1 mask3=route1+conditional first-fight2 on Warrens entry | Moderate source/scene association, lower exact callback confidence. Starting only on a more precise engagement volume remains possible. |
| First Taniks visibly targeted155–181s;149s898547691 has20landmarks155.202–181.185 | Mask5=route1+heavy4 when the existing complete Warrens cohort earns its first Taniks | Strong phase/media association, moderate producer.193s499707020 also matches97–143 and155–176 with10/7landmarks; repeated/shared passages permit an earlier heavy policy, and do not independently recover the original mask. |
| Upper route200s; Ketch title210–215, Eye combat220–270; weak bit32 support239–240 | Mask40=unconditional transition8+on-Ketch32 after earned boarding and committed Ketch entry; retain through Walker/chase | Moderate authored spatial association, weaker direct waveform support. Short bit64 has7landmarks258.159–260.342 during continuing Eye combat, without a distinct sampled event boundary. A later Eye/retreat selection is unresolved. |
| Hunt corridor300s, Destroy Walker330s, Walker360–480; inventory gap520, later Vandals550 | Retain40; native route eligibility and playlist own progression | No independently supported Walker-specific mask change. Bit512 weak passages239–241/543–561 may indicate an additional chase policy; no unique producer recovered. |
| Final-room Kill Taniks objective565s, live fight570–605, death/aftermath610, complete615 | Mask1032=transition8+final1024 only after earned Walker, chase retreat and final-room witness;255 at qualified final terminal | Strong final media/phase evidence.456413333:37landmarks572.604–603.045;635435838:33/21landmarks571.791–610.545. Bit2048 media539757658 overlaps571.815–601.304 with21/13landmarks, so a further intensity/exit shift is plausible; no health threshold or ending bit is invented. |
| `music_outro`, F5:2 | No new activation | Shared bank80ac2625 contains only two zero-action Event stubs. A name alone does not establish audible ending playback; the main secondary owns the authored exit. |

The complete pre-change inventory had three installed music controllers and no
explicit music policy. All were reviewed, including unmatched/weak references;
no existing cue was removed for lack of a match. This recording contains no
identified movie-owned music path requiring duplication.

## Installed action and spatial joins

`bank-semantics.json` verifies main bank81656079 against raw bytes:72objects,
29explicit Switch/State tree nodes, source hash and authored controller/parameter
joins. `bank-event-paths.json`, `bank-fields.xml.gz` and
`main-bank-fields.xml.gz` preserve action identities and raw field offsets.

Intro descriptor816560f5 selects bank816560f7: primary8c68e4e4 plays its one-pass
playlist; secondaryf9f8a618 owns a70s delayed Stop and5s transition. Main
descriptor81656077 selects primarye73ff448: Play0ef83b33 and SetState
d72f1b3f=6277173e. Secondary4b28df94 selects exit Switcha26a34dd=2f056c5d,
delays Stop45s and **sets the same active State6277173e again**. Unlike some
other strikes, it does not reset that State to37798a64. The implementation uses
marker255 with the retained mask; it does not replace native delay/fade logic or
claim immediate audible silence.

Source config80d549e1 binds route choice1 to F58:71, first-fight2/4 to72,
on-Ketch32/64 to73, and final1024/2048 to83. Bit8 has no spatial predicate.
Full transforms and polygons remain in the preceding `trigger-source.json`.
These static volumes are absent from the packet sensor catalog; this pass does
not invent sensed F58 registrations. The highest eligible allowed bit wins.
Silent alternatives16/128/256 and unqualified high choices are not admitted
indiscriminately. Inner State556e3739=2ca33bdb and its producer remain native
prerequisites; allowed bits alone cannot prove audibility.

## Runtime and verification

Only four exclusive production/test files change: Shadow JS, definition,
strike BAP effect adapter and `shadow_thief_music_presentation_test.go`.
Actual registered runtime, projector, typed authority and selected writer check
withheld prerequisites, stale/duplicate reports,3→5→40→1032 retained age,
refresh, scene departure, late reports, confirmed wipe/owned respawn, cancelled
modern checkpoint, committed retry with separate stop/start publication stages,
intro-once behavior, and qualified terminal cleanup through normal completion.
The terminal fixture binds the actual ordinary305 launch hash and resource/player
admission; it does not bypass reward guards.

Persisted VM reopen plus an actual replacement primary core preserves final
music and age within the same in-memory activity. This support transfers existing
typed authority. VM reopen alone does not reconstruct authority after a cold
server restart or a fresh activity manager.

`old-script-control.log` freezes the preceding accepted script: new intro and
Warrens positive checks both fail for their absent output. The existing
`TestShadowThiefAudioFullRuntimeFeedback` supplies the same29-step before/after
ordinary traversal. Both complete with all five existing VO intents once;
music adds7F5updates, from5total to12. Its synthetic clocks remain unregistered.

Final feedback uses `audio-ledger-reviewed.json.gz`, the same160observations
and `coverage.json` for both candidates. Controller findings change from
4possible bindings plus10unknown-action observations to14possible bindings;
146identities remain unscored. Descriptor/action-role qualification remains
conservative: no compatible native dispatch or timing credit is claimed.
`native-argument-semantics.json` preserves necessary allowed-bit constraints;
excluded64/2048 choices remain explicit new-selection gaps, not evidence that
their recorded passages could never be retained or queued. The reviewed ledger includes the dense-context event addendum.

Final test counts, source hashes and classified fixture warnings are in
`validation.json`. Bulk media remains remote. No RPCS3, download, commit or push.
