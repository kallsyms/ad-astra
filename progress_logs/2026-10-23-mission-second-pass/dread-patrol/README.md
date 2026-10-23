# Dread Patrol 234: retained scouting progress and owned survey audio

This pass corrects scouting's reset policy and adds the installed survey
entry/exit occurrence. Accepted empty occupancy now retains settled scouting
time; the next accepted positive uses the remaining duration. Source-owned F5
`2fe3797f:5:9` starts and releases with that same qualified occupancy, preserving
its native delay, looping layer and secondary event. Seven mission-owned files
change, plus one exactly leased current-truth note.

Normal Quest `7c3c011b`, type `6b5d0665`, scenario `812700e8` remains the scope.
No RPCS3, gameplay memory operation, Ghidra session, commit or push occurred.

## Questions and discriminators

Four content questions were recorded before implementation in
[hypotheses](hypotheses.json).

| Question | New evidence | Decision |
| --- | --- | --- |
| Is the ten-second continuous/reset scout policy consistent with the footage? | New half-second primary HUD context holds37% from262.5–265.5s while the player moves to collect the Calcified Fragment, then resumes41% at266s and reaches100% at272.5s. Independent uninterrupted fill is compatible with10s. | Reject resetting earned progress on empty occupancy. Keep the existing total-duration default; do not infer an exact native timer. |
| Can an omitted scout/attract/alarm controller gain a qualified occurrence? | Fresh raw reads find one exact F58:76 prerequisite and mode2 on scout F5:9. Its bank owns entry actions, a delayed looping layer and secondary stop. | Use the existing admitted F28 scout positive/empty boundary for the complete survey occurrence. Attract and Cabal alarm contexts remain unresolved. |
| Do source trim paths discriminate supported F11 choices? | Exact supported intro/race/hunt reference intervals reach only their respective existing active branches. Silent hunt baseline and victory do not reach the qualified combat reference. | Corroborate existing music choices. No better callback, new mask or native State producer is recovered. |
| Does denser hunt context contradict current staging or completion? | Both Champion terminal contexts precede completion; Ninja still has a red-bar Taken attacking during Mission Complete. Source boss initializer+10 agrees across authored tiers. | Preserve current consumed-quota plus independent Champion terminal policy. Quota exhaustion is not an all-visible-adds-dead condition; no new count or kill gate. |

The [HUD crop](scout-retained-progress-hud.jpg) makes the retained percentage
independently reviewable. Its [source hashes/crop recipe](scout-retained-progress-hud.json)
and [full frame review](frame-review.json) retain the surrounding movement and
collection context. The prior description of *continuous* scouting was too
strong: the [September 18 firsthand guide](https://blog.rebosoku.com/archives/Destiny_q_tower_vanguardhand1.html)
says to wait on the high ground and does not require enemy kills; it does not
establish a reset on leaving. Its multiple-race-failure auto-advance claim stays
unimplemented and uncorroborated. The
[Ishtar transcript](https://www.ishtar-collective.net/transcripts/dread-patrol)
corroborates dialogue order, not the survey loop's occurrence or an exact timer.

## Source-owned survey occurrence

[Raw F5 audit](f5-raw-audit.json) rechecks all 12 non-null scoped configurations
using the recovered native offsets: count `+4c`, relative pointer `+50`, mode
byte `+54`. Only `8127ccaa` has a prerequisite: raw reference
`2fe3797f3a00004c`, the same F58:76 volume used by scout F28:47. It has mode2.
The other two scoped F5 incoming slots remain null placeholders, as retained in
the prior complete census. No new extraction of an unchanged whole source graph
was performed.

[Bank audit](survey-bank-audit.json) and the independent
[source fixture](../../../v2/internal/bap/testdata/dread-patrol-survey-source.json)
pin config/descriptor/bank hashes and exact bytes. Descriptor `8165744e` selects
bank `81657463`, primary Event `9ecf5f2a`, secondary `ce2bb202`. Its bank/fileID
resolves to `survey_position_entered`; that is not asserted to be the primary
Event's semantic name. Four primary Play actions include a layer whose two
sounds retain Loop properties. Its Play has native 500ms delay and transition;
the secondary Stop targets that same layer and retains the authored exit audio.
This is not a finite one-shot cue or a server-side timer/FIFO.

The existing collector still requires selected ownership, admitted player,
current scene/load, exact accepted retained F28 record, current challenge and
that monitor's committed publication. Duplicate/out-of-order or unaccepted
records cannot restart the loop or earn time. Same-marker refresh retains
playback age. Accepted empty, completion, admitted departure, legacy accepted
interruption and committed retry release it; modern wipe/cancellation retains
living occupancy and the handle. Retained observer replacement and persisted
`OpenDefinition` reopening preserve the owned occurrence without inventing a
fresh arrival.

Only settled, admitted intervals contribute to durable `scoutElapsed`. Unknown
trailing time across observation loss is discarded. Old snapshots lacking the
new counter conservatively start from zero. Re-arm already inside can use the
existing fresh positive echo; another physical crossing is not required. Total
10,000ms remains a reconstructed default, not a video-fitted native constant.
No new phase, generic timer framework, actor allocation or kill prerequisite is
introduced; the existing mission deadline scheduler remains responsible.

One failed-writer assertion was corrected during review. The ordinary adapter
first drains an earlier earned start, then the Dread wrapper admits the incoming
empty F28 and publishes255. Calling that earlier publication a start *after*
acceptance was inaccurate. [Actual writer order](failed-write-order.json)
retains this limit and proves final stopped authority with no later restart.
The native F58 prerequisite independently gates the earlier start while outside.
No shared ingress was reordered and no ordinary-error exception was added.

## Coverage and preserved boundaries

[Frame manifests](frame-manifests.json.gz) pin 291 reviewed/extracted stills at 291
distinct positions in six bounded windows: scout, arena and Champion contexts
in each existing full recording. Some positions overlap prior sparse sampling.
Bulk images/contacts remain under
`/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/dread-patrol/`.
This is contact-sheet still review, not continuous real-time watching/listening.
The primary original is 640×360; enlarged exports add no source resolution.

Both qualified launch-week videos and their complete PCM/matcher ledgers were
reused in place. No unchanged complete mission was downloaded, decoded or
fingerprinted again. Exact PS3 1.24 platform/patch equality remains unproven;
possible additional Guardian participation in the primary remains a population
qualification. A visible red-bar survivor does not identify a particular F1
allocation or establish the exact number of omitted adds.

The prior complete census remains: 1,200 unique controllers; 383 F1 and 36 F2;
19 selected population controllers (17 hunt,2 minimal opposing scout groups),
400 individually unresolved population candidates; 14 F5 and 3 F11, no F6/F40.
All 35 scoped object tables and the remaining graph-depth limit `816e62fe` retain
their previous provenance. These are controller counts, not enemy totals.
No unresolved ambient/summoned/transport group became positive demand.

Race target 100, blue 30, gold 25 and decay 2.25/s; six/six/five hunt squad stages,
nine blights, source boss combatant `08c75240`, native quota semantics, quest
credit, rewards and once-only completion remain unchanged. The stale10/1 race
defaults embedded in the older source-contract artifact are not restored.

[Music branch audit](music-branch-audit.json) joins the immutable supported
reference intervals to bank-local clip trims: intro `151663957`, race
`523054196`, hunt combat `166662502`. These corroborate existing active choices
and reject confusing hunt silent/victory branches with combat. Native
State `556e3739`, exact original callbacks and weak secondary-recording music
identities remain unresolved. Native clip/playlist/State behavior stays client-owned.

## Actual checks, controls and handoff

[Initial checks](checks.json) verified the exclusive `cp -a` baseline copy and
plain build. All compiler runs used granted lanes, `GOMAXPROCS=2`, the shared
warm cache and the exclusive Go temp directory. [Final checks](final-checks.json):

- **47 top-level  / 118 total** focused passes across Dread, relevant music,
  deadline and primary-trigger checks. [Complete log](final-focused-tests.log.gz).
- **4 top-level  / 29 total** independent quest/reward preservation passes.
  [Complete log](quest-tests.log.gz).
- Plain production server build: **pass**.

The final live-scout VM extension is an explicit
[test-only successor](test-only-successor.json): the updated existing scout
lifecycle test separately passes
[actual persisted reopening](live-vm-successor-check.json),
[complete log](live-vm-successor-tests.log.gz). Production bytes and the
nonasserting control/export driver are identical to the full focused/build run.
The before/after test hashes and unchanged driver function hash are retained;
no unchanged broad suite rerun is claimed for that final test-only extension.

The [frozen controls](scout-controls.json) use the same actual registered script,
accepted native-shaped F28 inputs, projector and successful selected writer.
The constructed3.7s/6.3s split illustrates37% using the existing duration default;
its synthetic clock is not registered to video. All export processes exit 0;
the independent behavioral goals distinguish the variants:

| Frozen source/control | Total qualified scout time completes | Survey starts |
| --- | --- | --- |
| Immutable production before | No | No |
| Old-reset-only control | No | Yes |
| Omitted-survey-only control | Yes | No |
| Final candidate | Yes | Yes |

Each [complete output](final-scout.json) retains positive→empty→positive,
duplicate/out-of-order inputs, the too-early timer negative and successful
`0 → 255 → 0 → 255` survey publications. Original control outputs and logs remain
separate. Candidate production bytes were restored exactly after every mutation.
Initial fixture mistakes (unpublished constructor monitor0, external Go test
package and malformed synthetic death fields) and the first null-array control
reader error remain in the chronological logs; admission/oracles were not
weakened to make those attempts pass.

The [whole-route writer](runtime.json), [complete commands](commands.json) and
[comparison](runtime-comparison.json) preserve all previous emissions/gameplay
checks, adding one survey start. Whole-route beacon/combat boundaries retain
their declared current-generation scope; they are not a complete original retail
trace. [Unchanged audio evaluation](final-evaluation.json) remains 14 compatible
voice observations, 3 ungraded F11 and 368 unresolved identities. The newly added
survey occurrence has no new acoustic grade. No rendered progress/audio or new
native gameplay completion is claimed.

[Final source delta](final-source-delta.json) and
[complete final pins](source-final.json.gz) verify the seven-file overlay over
all 3,820 baseline files, yielding 3,823 final files. Exact changed files remain
in the NAS `assets/dread-patrol/changed-files/` bundle;
[mission patch](mission.patch) is sufficient to reconstruct them. The leased
[note patch](notes-population.patch) has separate [intake/final pins](note-pins.json).
No full repository archive was made. [Handoff](handoff.json) hashes the compact
report and verifies the local tested-file overlay. Source, Go temp, binary and
NAS evidence remain intact pending coordinator review.
