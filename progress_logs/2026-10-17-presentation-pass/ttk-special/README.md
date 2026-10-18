**TTK / special-story presentation pass — 2026-10-17**

All 11 assigned gameplay activities and six cinematic appendix activities were
reviewed for dialogue/subtitles, music/stingers/ambience, scripted
VFX/animation/environment and camera/cinematic handoffs. The resulting change
starts 30 installed authored sequences at earned events across all eight Taken
King campaign missions and Dread Patrol. These are sequences, not a count of
spoken lines or a claim of complete presentation parity.

[coverage.json](coverage.json) gives all 17 rows, the exact remaining gaps,
retail references and complete scoped binding-inventory review. The
[independent source fixture](../../../v2/internal/bap/testdata/ttk-presentation-source.json)
retains the 30 controller/config/root identities, config hashes and declared
scene scopes. The shared
[asset metadata](../assets/sequence-metadata.json.gz) follows roots through
components/events to audio and subtitle hashes without retaining full subtitle
text. The original
[72-group audit](../../2026-10-17-dialogue-darkness-audit/ttk-special-story/activities.json)
remains the review anchor.

[selected-asset-joins.json](selected-asset-joins.json) retains only the selected
30 roots' event/audio/subtitle hashes and offsets. Every selected root has at
least one resolved installed subtitle join; this does not establish every
alternate localization or native playback.

| Activity | Added earned cue groups | Presentation still unresolved |
| --- | --- | --- |
| Coming War 232 | Base entry, earned Syrok/arena clear and abort order | Alarm controls, reveal/light/actor choreography and reminders |
| Cayde's Stash 238 | Actual lift departure, accepted bridge-power scan, owned Echo death | Random elevator monologues, proximity/secret-room chatter and score |
| The Dreadnaught 272 | First, second and third qualified scanned-core destructions | Guiding light/platform/core effects, ship-arrival speech and dustoff contents/order |
| Enemy of My Enemy 251 | Accepted terminal, three distinct statue scans, Echo arrival and owned death | Ta'aun/rupture choreography, reminders, music and remaining route cues |
| Lost to Light 235 | Accepted crystal, three earned door approaches and actual exterior exit | Ambush/reminder cadence, transformation effects and Black Spindle branch |
| Promethean Code 274 | Control-room clear/codes instruction and accepted code download | Route cues, score and separate secret Voluspa branch |
| Last Rites 265 | Accepted essence extraction/exposure and actual final rescue callback | Deathsinger/score/incantation producers and precise VO/survival synchronization |
| Regicide 270 | Both independently qualified henchmen deaths and worthiness response | Route cues, Oryx AI/taunt alternatives, score and squelch |
| First Firewall 260 | None claimed | Three audio roots exist; exact music/light control meaning and event timing remain unqualified |
| Shadow Call 240 | None claimed | Three audio/subtitle-shaped events exist; exact English-bank IDs and event joins remain unresolved |
| Dread Patrol 234 | Three actual beacon interactions, qualified scout, earned race and final hunt completion | Generic patrol audio/attract/ping producers and additional ambience |
| Awoken 183 | Existing two-film policy retained | Audible playback/subtitles and internal film timing unobserved in this pass |
| Speaker 164 | Existing result-before-film policy retained | Same film acceptance limit |
| Key Awaits 192 | Existing film/retirement policy retained | Same film acceptance limit |
| A Hero's Return 203 | Existing ending film retained | Same film acceptance limit |
| Hangar Stakes 226 | Existing post-Cayde film retained | Same film acceptance limit |
| City Arrival 162 | Existing two-film camera policy retained | Same film acceptance limit |

The new gameplay paths use the durable `presentation/<id>` command and shared
typed F5 helper. Exact selected controllers begin stopped at marker 255; the
event changes the marker to 0 and the ordinary serving publisher binds its
native start clock. The asset retains its authored internal delays, alternative
lines and effects. Objective restoration, repeated/stale reports and retry do
not manufacture a new narrative event. This records once-per-instance intent,
not per-player heard history or a recovered global speech-priority policy.

The dedicated narrative declarations belong to playable state 0. Separate
movie states, including Dreadnaught 129 and Regicide 105, have no corresponding
declarations; their F6 assets own their presentation. A missing controller in a
source-declared playable scene remains an error. Existing actor, movie and
environment producers are preserved. Numbered sequence order alone was never
used to assign an event: the selected assets have actual event/audio/subtitle
joins matching their earned mission beat.

First Firewall's three roots dispatch audio resources `80cc3c96`, `80ac2a1f`
and `80cc3c97`; their names do not establish the exact score/control behavior.
Shadow Call has actual `808007aa` audio/subtitle-shaped events and audio
`80cc1f4f/50/51`, but bank `80a5e9f0` does not resolve their exact
`885eac0a/b13b4633/e46d1e9c` hashes. Missing localized text is not evidence of a
nonverbal cue or silence. Dread Patrol's two null incoming placeholders were not
started. Ordinary Promethean cues use the normal `020` branch; the secret `030`
branch and Lost to Light's Variks/Black Spindle branch remain separate.

Focused validation ran on `a3950x` in the lane's isolated source checkout.
The first retained failure caught an incomplete shared-helper overlay and a
real initializer mistake that addressed movie-only scenes. The corrected
fourth run passed `game` in 1.334s and `bap` in 6.642s with the selector
`Test(TTKPresentation|ComingWar|Cayde|TheDreadnaught|EnemyOfMyEnemy|LostToLight|PrometheanCode|LastRites|Regicide|DreadPatrol)`.
It includes every declared scene for all 30 source controllers, the actual
Enemy leased constructor/Current/Ready-only/Started/F63 input path, old/partial
scan refusal, clock-bound F5 activation and duplicate retention, and Enemy/Dread
retry/reentry/stale-event narrative controls. Two transient new-test compile
mistakes were fixed before that successful run. `gofmt` and the lane diff
whitespace check passed.

The final coherent shared wrapper rerun passed 518 tests/subtests (all selected
top-level tests and their subtests), with zero failures: `game` 1.501s and `bap`
8.305s. [checks.json](checks.json) pins the exact selector, explicit passing
controls and shared source hashes; [owned-source-hashes.json](owned-source-hashes.json)
pins all 35 lane source/test files. This includes the new crossing-age control
and all shared scope/outbox controls. The
[independent shared review](shared-review.md) records five resolved lifecycle
findings and their behavioral tests. Final whole-repository/race/database
validation remains with the coordinator.

The coordinator assigned native audio validation to the strike/Venus lanes;
this lane launched no emulator or server. No audible TTK line, subtitle rendering
or final line-versus-Results timing is claimed here. Final lines may still need
native timing qualification; no arbitrary completion delay was added. No
commit, push, historical-log rewrite or capture cleanup was performed.

The five new completion responses have authored durations of 19.838s (Enemy),
13.389s (Lost), 7.457s (Promethean), 15s (Last Rites) and 12.747s (Dread Patrol).
They precede `activity.complete` in the outbox. The shared ordinary Results
window is 30s from durable completion-award issue time, so delayed delivery or
sequence clock age can reduce audible time; there is no playback ACK. Coming
War's independent exfil film can supersede its earlier 8.515s abort cue. Cayde's
12.568s Echo response precedes cache completion and the separate Hangar film;
Dreadnaught's 1.518s final-core report precedes beacon/tank/dustoff. Regicide's
final camera, speech and score remain in its existing F6 asset.
