# Devils' Lair game contract

This is an explicit server mission policy, inferred from the July27/29 original
Destiny hardware captures and original D1 walkthroughs. It is not the recovered
retail script. The [original Destiny Gamer Guides walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-devils-lair)
and the [D1 Ludo walkthrough](https://www.ludo.guide/guide/destiny/walkthrough/earth/the-devils-lair)
corroborate the console, three barrier layers, Walker and Sepiks order; neither
establishes sensor predicates. Package scenario80cb80a8 identifies names.
The strike runtime has no packet bytes, reward grants, timers or NPC manipulation.
BAP must resolve names in its current activity/scene/registry/family/lifetime.

## Adapter input

All events require a durable unique game.Event.ID. Scope/ownership must be
validated before Dispatch, so a rejected role/event does not poison Seen.
A route event means gameplay-ready arrival, never preload/requested admission.

| Event | Data | Admission contract |
|---|---|---|
|activity.ready|none|Owned primary gameplay ready|
|strike.route.arrived|id=refinery/blast/lair, epoch|Expected route only, ready first, strictly newer lifetime|
|strike.interaction.completed|id=barrier, epoch|Owned complete interaction evidence on the bound console; raw UI prompt is insufficient|
|strike.squad.state|scene, epoch, name, sequence, state|Exact named squad sensedfield7 present, decoded complete batch, owned scene role; raw0..7 and positive uint32sequence|
|combat.report|kind=kill/death, primary?, precision?|Owned live combat only; admit deaths before same-batch cleanup observations|
|player.respawned|scene, epoch|Actual owned primary respawn in current lifetime; resumes observation only|
|strike.checkpoint.retry|scene, epoch|Proven checkpoint/scene replacement, strictly newer lifetime; not inferred from clear2|
|mission.countdown.elapsed|none|Existing server countdown path, never client-supplied completion|

Epoch is a positive server-owned safe integer, monotonic across scene changes
within an instance. It is NOT the wrapping raw C06 header byte. Persisted
`phase`, `scene`, `sceneEpoch`, `stage`, `interrupted` and `squads` are available
in snapshots. Retained instance state does not authorize binding an unrelated
live scene lifetime. Sequence watermarks persist for named squads even when
outside their active stage; subwave reuse resets witnesses, not watermarks.

`activity.ready` activates `devils_lair_reach_refinery`. Refinery arrival sets
phase `barrier` and activates `devils_lair_barrier`. Only completed console
interaction emits `devils_lair_defend_barrier` and stage1a. Native console
activation/mirroring remains adapter-owned; no raw interaction key is guessed.

## Named encounter stages

Each row emits `encounter.activate/devils_lair_refinery_<stage>`. Groups are
`4c63792c:1:<index>` in refinery scene map19/stateaa58dac2. Suffixes below use
`sq_objective_`. Counts are exact native desired vectors, NOT member archetypes.
Source frames refer to July27 primaryconn1 S05 packets.

|Stage|Named groups (index)|Native effects|Policy gate|
|---|---|---|---|
|1a|fallen01a(24),01b(25)|4168:both[5,0]|both fresh3/4→2|
|1b|fallen01c(26)|4474:[2,3,0]|fresh3/4→2|
|1c|fallen01d(27),01e(32)|4674/4681 routing; actor generation1 rows below|both fresh3/4→2|
|2a|fallen02b(38),02c(39)|5196:both[1,3,0]|both fresh3/4→2|
|2b|fallen02d(40),02e(41)|5496:both[1,3]|both fresh3/4→2|
|3a|hive01(46),02(47),fallen03a(42),03b(43)|6192:[4]/[1,2];6206:both[2,1]|all four fresh3/4→2|
|3b|hive03(48),04(49)|6483:[2]/[2,2]|both fresh3/4→2|
|3c|fallen01d(27),01e(32) reused|7019/7025/7029/7040 actor generation2|both NEW3/4→2|
|3d|fallen02d(40),02e(41) reused|7205:both[2,6]|both NEW3/4→2|
|3e|fallen03a(42),03b(43),03c(44)|7445:42/43[4,2];7485:44[0,2,2]|major44 fresh3/4→2 only|


Refinery, Walker and the four Lair guards accept either fresh state4, or a
same-report state3 with an explicitly positive sensed field3 population.
State4 is an independent activity witness and needs only a newer clear2.
The weaker state3 witness additionally needs an explicitly reported zero
population before clear2; sparse omissions retain the observation. Field3
counts matching AI references, not all living squad members. Reuse/death
invalidates the witness. G disproved unqualified3→2 at startup; X showed
Hive02 can complete4→2 without field3, and Z Lair checkpoint guards showed
3+positive→2+zero without4. See
`progress_logs/2026-09-20-refinery-independent-four.md` and
`progress_logs/2026-09-20-lair-guard-population-witness.md`.
Sepiks itself retains the strict4→2 gate.

Initial3145 groups27/32 both have[0,0,0,0]. The 1c/3c updates do not
supply positive desired counts. Eight fixed Shank actor slots are explicitly
enabled through family2 authority field0 generation1 then2, field3=true:

|Actors|Generation1 frame|Generation2 frame|
|---|---:|---:|
|28,30|4674|7019|
|34,36|4681|7040|
|29,31|4685|7029|
|33,35|4699|7025|

Native routing-only adjustments4390/4520/5342/5796/7344 may accompany the
adapter's authored effects; this script does not claim to reconstruct routing.
The native encounter overlaps some groups (for example26 starts while25 is
still active). This policy deliberately waits for prior-stage clears instead
of inventing delays. It therefore requires empirical validation and may pace
the strike differently. Native major44 clear8378 precedes counter3 at8391;
remaining42/43 need not clear before the native objective changes8412.

Finishing1c/2b/3e emits `objective.complete/devils_lair_refinery_wave_1/2/3`.
After3e, phase/objective become `reach_blast`/`devils_lair_reach_blast`.
The owned phase03 approach trigger (`3c3ec728:29:47`, incident2665) publishes
the Walker objective/controller phase4/map2 before Blast admission, matching
native8731→8735→8770. This is latched once per scene epoch; it does not change
the logical scene/phase or activate the Walker early. Waiting for arrival to
publish that controller caused a live admission dependency cycle in trialI.
Blast arrival emits objective+encounter `devils_lair_walker`, phase `walker`;
only `634863c2:1:3` named `sq_tank` with the above fresh presence→clear witness completes it. Lair arrival emits
guard objective `devils_lair_sepiks_guards` and its encounter, phase
`sepiks_guards`. Each of four authored Fallen guard squads must report the above fresh
presence→clear transition before the script publishes the distinct boss objective
`devils_lair_sepiks` (global family32 index34) and activates the boss. Only
`fe8501fa:1:3` named `sq_bossbattle_boss01` fresh4→2 completes it. Initial clear2
cannot complete either boss. Sepiks lowering its shield, guard activation and
support routing require adapter policy; no full native Sepiks fight/completion
was present in the original hardware captures. The generated solo path has
subsequently completed in-game, including results and rewards; see
`notes/devils-lair-runtime.md` for acceptance evidence and remaining retail-policy
limits.

## Interruption, durability and limits

Owned death suspends advancement immediately. Already proven clears can survive
an ordinary respawn; unfinished groups need a new presence→clear witness under the same scoped rules. New presence reopens a saved clear. While interrupted, every admitted sequence still advances its watermark,
but active/clear observations cannot create witnesses. Repeated event IDs are
runtime-idempotent. Explicit checkpoint retry invalidates all old-lifetime
observations and resets refinery to the console or a boss to its encounter.
This requires BAP to actually restore that checkpoint; it does not itself
restore actors, clocks or world state. A scene teardown without an earlier
admitted death/reset remains an adapter hazard, not an inferred victory.

Sepiks completion emits `objective.complete/devils_lair_sepiks` and
`activity.complete/devils-lair` once. The server countdown emits
`activity.results/devils-lair` once. Existing durable outbox delivery retries
commands with stable IDs; adapters must remain idempotent. Rewards, quest policy,
strike combat XP and party-wide versus per-player completion remain BAP/investment
responsibilities. The definition grants stats publication but no unverified XP.

## Walker arrival report stages

`strike.walker.report` carries `{scene:"blast", epoch, name, sequence, value}`.
BAP admits only the owned ready Blast role and the exact following bindings in
registry `634863c2`: `skiff_passenger` = family37/index21/schema8080228d
field0; `walker_dropship` = family2/index6/schema808005d9 field2;
`walker_tank` = family2/index4/schema808005d9 field2. These event names are
adapter aliases for authored `skiff_passenger`, `sq_dropship_tank__dropship`
and `sq_tank__tank`. `value` is the present raw scalar, not an inferred state.
Absent fields do not authorize an event. All seven gates are **inferred from
observed native ordering**, not recovered retail script predicates.

Blast arrival emits the native initial command list at8813. Subsequent ordered
reports emit `encounter.activate/devils_lair_walker_<suffix>`:

|Suffix|Report name/value|July27 C06 frame/sequence|S05 frame/body bytes|
|---|---|---|---|
|route_0|skiff_passenger/1|8817/1|8818/51|
|route_1|walker_dropship/2|8844/41|8845/51|
|release|walker_dropship/3|8869/57|8870/74|
|depart|skiff_passenger/2|8890/2|8895/88|
|depart_0|walker_dropship/5|8905/65|8906/51|
|depart_1|walker_dropship/6|8914/69|8929/51|
|support|walker_tank/9|9051/71|9054/146|

`walker.stage` and per-endpoint sequence watermarks persist with the existing
transactional outbox. A report advances at most one current stage. Future-stage
reports are not buffered; every admitted endpoint report updates its watermark,
including nonmatching values and reports while interrupted. Death suspends
advancement; an owned respawn requires a newer matching report to resume.
A proven new scene/checkpoint epoch resets the arrival state. These rules do
not claim automatic NPC checkpoint recovery or replay missed reports after death.

The native route74/75 references are family56 package paths. Initial8813
actor6's type38 list has key selectors0/9/3/3, values0/0/0/0; departure8895
has3/8/3/9, values0/0/0/0. The minimized fixtures retain these complete native
authorities, with no sensed payloads. the test-only `devils_lair_actor_fixture_decode_test.go` validates
bounded array sizes, selector codecs and exact extents. The manifest records
static ELF/patch provenance, the read-only live codec registry and seven full
C06 receipts used by decoder tests. The native gap8914→8929 is approximately
3.56seconds; this policy waits on its observed report, not a replay timer.
The live arrival path is validated, while exact retail pacing remains inferred. Native cleanup9042 is deliberately
unprojected: no reliable report predicate was established. Support9054 retains
its explicit tank→squad18/19 references and desired counts[2]/[2].

Scene initial8770 contains all23 authored `634863c2` local sensors. Two other
scene-specific records belong to other registries/family33 and are not missing
Walker locals. No defaults are synthesized to reach a supposed25-local count.
Walker defeat, the pre-admission route-to-Sepiks objective, guard/boss
activation and results have explicit adapter policies with solo end-to-end
validation. Lair door26 retains an inferred opening command without isolated
native confirmation. The adapter implements reconstructed Lair guard-entry
checkpoint recovery; retail checkpoint placement and shared-party wipes remain
unrecovered. Unknown projection commands fail explicitly rather than fabricate
completion.
