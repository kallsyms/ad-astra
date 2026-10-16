# Offline mission regression fault model

October 16, 2026. This extends the [strike retrospective and its story
follow-ups](../progress_logs/2026-10-10-strike-rollout-retrospective.md), rather
than recounting its trials. It maps demonstrated failures to checks against the
current implementation, including the October 15 HUD/death repairs and October
16 campaign fireteam repair. This review performs no emulator or gameplay work.
Historical acceptance retains its original build, assistance and limitations;
passing an offline check adds no native acceptance.

Primary durable anchors are the tracked notes, append-only logs, source and
testdata linked here. Several October 10–14 capture reviews and the story
acceptance JSON exist locally but were already untracked at this review's
baseline; those links are **locally available corroboration**, not a promise
that a clean checkout contains them. This review does not promote or stage
those prior artifacts. The newer October 15–16 capture links below are tracked.

The scope is the **14 implemented ordinary strikes** in the [strike
ledger](strike-rollout-status.md) and **36 distinct main-story missions** in the
[authoritative acceptance ledger](../captures/ps3/analysis/20261010-story-rollout-inventory/current-acceptance.json):
35 accepted level-40 replays plus the carried initial-only Guardian proof.
Difficulty aliases, cinematics and expanded quest/NPC chains do not increase
those gameplay counts. Some rows in the [story notes](story-rollout-status.md)
retain the initial October 10 implementation labels; they are not current open
mission counts. The regression input/dependency inventory is maintained
separately; this document supplies the fault model and coverage boundaries.

## What the histories establish

The recurring reasoning error was treating one stage as proof of its dependent
stage: a mission binding as complete constructor coverage, an enabled squad as
allocated actors, a terminal quota as personal kills, a boss death as a pickup,
a queued command as published authority, or saved completion as a working
Results/successor exit. Source and fixture checks can catch those errors before
travel. They cannot establish collision support, visibility, muzzle contact,
exact retail schedules or advancing native threads.

Use independent expected inputs: raw declared scene/resource groups, fixed
descriptor spans, qualified captured inner bodies and producer/native consumer
contracts. A generated catalog compared with itself, an effect name injected
directly into the script, or readiness seeded in a helper does not test whether
the client can produce the prerequisite. Keep the [static reconstruction
workflow](static-encounter-reconstruction.md) and [native semantic
boundaries](encounter-native-semantics.md) attached to every constraint.

The examples below are evidence-backed cases, not a new recurrence census.
Several symptoms can share one defect; an unknown native cause is not counted
as another implementation failure.

| Category | Examples | Offline disposition |
| --- | --- | --- |
| Implementation defect | Missing declared registrations/generations; wrong physical channel; stale source publication; wrong reward Kind; lost received identity; omitted traversal producer or personal death. | Reproduce through the responsible source/handler/runtime/projector boundary, then retain a discriminating negative control. |
| Navigation or test-order error | Wrong console side or unloaded bubble; marker treated as floor; Nav before occupancy; serial button calls captioned simultaneous. | Check source ownership and actual input order; do not relax mission policy to satisfy the attempted route. |
| Tooling or evidence error | Wrong stdout parser, reused output path, post-write uncertainty, incomplete trace preservation, expired helper/auth or duplicate writers. | Validate the wrapper/recording contract separately. These do not establish a failed native mechanic. |
| Unresolved or unvalidated boundary | Winter/fireteam stalls, exact retail motion, unsupported geometry, unaided carry, native wipe/reentry parity. | Preserve the narrow observation and current limit; do not label a proposed cause as a regression. |

## Prioritized fault-model/check matrix

Priorities describe the earliest useful offline check. Each sequence should use
the actual adapter/decoder/projector when that is the boundary being tested.
Mutations are negative controls, not production fallback behavior.

**Status:** every named Go regression in the matrix was already present at the inspected
baseline. The retrospective matrix adds documentation; the accompanying new
[offline pass](offline-mission-regression.md) records its separately implemented
tooling and controls. The matrix identifies what each
existing check establishes and where broader coverage is still unverified;
proposed cross-mission exploration and constraint reports belong to the other
offline lanes. It does not call an unsearched case absent.

| Priority / boundary | Demonstrated failure and prerequisite | Concrete offline sequence and invariant | Already-present coverage and its limit |
| --- | --- | --- | --- |
| P0: complete source registration | Cerberus omitted 23 declared dependencies; Scourge 188 cropped 52 of 92 initial registrations while retaining its quest-binding subset. | Independently enumerate declared scenes, applicable globals, raw resource groups and role ownership; compare both normalized catalog and cold wire union. Omit one required registration as a failing control. Retaining a resource must not activate it. | [Scourge registration tests](../v2/internal/bap/scourge_of_winter_registration_test.go), especially `TestScourgeOfWinterGeneratedCatalogRetainsEveryInstalledScene`, `TestScourgeOfWinterSceneConstructorPublishesSourceRegistrations` and the write-retry/replacement case, use [independent raw fixtures](../v2/internal/bap/testdata/scourge-of-winter-required-cold-registration.json.gz). This full-source comparison is concrete for Scourge; do not infer all-catalog coverage from it. |
| P0: real cold admission | Echo/Chalice initially enabled fixed actors without the required generation. Conveniently initialized story fixtures concealed missing Current/Ready/Started prerequisites. Dreadnaught has separate intro and playable player domains. | Main selection → live lease → C03 → ordinary refresh/heartbeat → Current/load → Ready-only → successful Ready publication → Started. Assert zero future gameplay demand until the fresh playable Started; retire an intro and repeat with reset player serials. Repeat with failed whole write and replacement. | [Dreadnaught startup](../v2/internal/bap/the_dreadnaught_startup_test.go), `TestTheDreadnaughtNormalIntroWaitsForFreshPlayableStarted`, exercises real leased handlers. [Actor generation tests](../v2/internal/bap/authored_strike_actor_generation_test.go) cover cold native lifecycle and omission/epoch controls. [Cinematic bridge tests](../v2/internal/bap/mission_cinematic_test.go) cover Current-before-load-commit and failed activation prefixes. No single case covers every adapter. |
| P0: sparse F1 generation and finite demand | Nexus rejected a fresh seed/low sequence against old highwater; Sunless lost received generation around sparse feedback. A rejected same-key/sequence record could win downstream selection. | Receive current generation, then sparse quota deltas; interleave old/high-sequence, fresh/low-sequence, duplicate and same-batch colliding records. Preserve each admitted position and consumed quota across respawn/reentry. Omission is not a newly received quota or generation. | [Squad generation](../v2/internal/bap/authored_strike_squad_generation_test.go), [cohort chronology](../v2/internal/bap/squad_sense_cohort_test.go), and `TestSquadSenseCohortIdenticalKeySequenceConsumesOnlyAdmittedPosition` in [collision tests](../v2/internal/bap/squad_sense_collision_test.go). Alternatives are not population counts; these checks do not prove allocation or player kill attribution. |
| P0: fixed-actor terminal proof | Shield tank, Shadow Walker and Cerberus Goliath needed qualified destruction without widening personal kill credit. An intermediate-damage requirement would reject a normal first one-shot kill. | First terminal before any other actor takes damage; alternatively receive all terminals before retirements. Require each bound current-life terminal and each later explicit retired-zero getter; reject zero-before-terminal, missing member, foreign producer and stale generation. Keep NPC destruction out of personal statistics. | [Captured actor lifecycle](../v2/internal/bap/authored_strike_actor_lifecycle_test.go), [narrow vehicle cases](../v2/internal/bap/authored_strike_vehicle_destruction_test.go), [game consumers](../v2/internal/game/authored_strike_destruction_consumer_test.go), and `TestAuthoredActorCohortCapturedOneShotOrdering` / `TestAuthoredActorCohortRequiresEveryExplicitRetiredZero` in [cohort tests](../v2/internal/bap/authored_strike_actor_cohort_test.go). No arbitrary destruction class or synthetic pickup is accepted. |
| P0: actual reporting service and occurrence | World's Grave private-primary pickup routing was separate from public-world routing; Last Array required three genuine pickup occurrences. Trigger serial refusal must survive reconnect. | Feed the complete F35 callback through authenticated Input with enabled producer, selected owner, target and unique serial. Duplicate it before/after reopen, reuse a rejected serial after reentry, then supply a legitimate new serial. F1 clear/F2 death alone must leave pickup progress unchanged. | [Primary pickup tests](../v2/internal/bap/authored_strike_primary_pickup_test.go), notably authenticated admission and public-primary refusal; [trigger occurrence tests](../v2/internal/bap/authored_strike_primary_trigger_occurrence_test.go). These bind known service topologies; exporter identity alone does not prove an unknown producer's route. |
| P0: serving publication and scene supersession | S.A.B.E.R. and Chalice republished obsolete source demand after new Current. State-only inspection missed merged DeviceTargets/PlayerTokens. | Generate commands → actual serving projector → fail a whole write → retry exactly the frozen authority → commit → cross into new Current. Assert old source demand retires only at its committed boundary; reject late source attempts to steal target ownership. Inspect State, device targets, tokens and wire output together. | [S.A.B.E.R. captured handoff](../v2/internal/bap/saber_mine_scene_handoff_test.go), [Chalice captured handoff](../v2/internal/bap/chalice_source_scene_handoff_test.go), [command publication](../v2/internal/bap/mission_command_publication_test.go), and [Archive token tests](../v2/internal/bap/the_archive_tokens_test.go). A successful command write does not prove physical passage. |
| P0: source-feasible mandatory gates | Pits used the wrong physical channel; Shadow had a circular Chase-entry prerequisite and competing physical aliases. Queen's shield/beam/platform and Dreadnaught highlight prerequisites were omitted or conflated. | Build the prerequisite graph from declared controller/template/group/placement and producer links. Require acyclic mandatory entry; exact family/channel; cold State; earned scene/phase; valid alias relation including orientation/group. Mutate a channel, alias, prerequisite or source map and require a clear failure. | [Pits physical channel](../v2/internal/bap/summoning_pits_test.go), [Shadow independent aliases](../v2/internal/bap/shadow_thief_doors_test.go), [Queen shield](../v2/internal/bap/queens_ransom_shield_motion_test.go), [lift/beam](../v2/internal/bap/queens_ransom_lift_power_test.go), [timed platforms](../v2/internal/bap/queens_ransom_timed_blocks_test.go), [Dreadnaught traversal](../v2/internal/bap/the_dreadnaught_traversal_test.go). F22 channel 0 and F4 channel 2 differ. Endpoint polarity, collision and passage remain native boundaries. |
| P1: checkpoint and recovery | Sunless checkpoint interval, Archive named Vault spawn, Cayde omitted objective/foreign-scene spawn, and Wolves cold generation differed from first admission. | Earn part of a phase, leave/reopen/reset, then admit with fresh Current/Ready/Started. Preserve completed demand, withdraw future triggers, restore only current-scene named spawn/gates/objective, seed fresh unresolved lifetimes and retry failed publication unchanged. Reject a second party member from the solo-only reset path. | [Sunless checkpoint](../v2/internal/bap/sunless_cell_checkpoint_test.go), [Archive spawn](../v2/internal/bap/the_archive_spawn_test.go), [Cayde spawn](../v2/internal/bap/cayde_stash_spawn_test.go) / [objective](../v2/internal/bap/cayde_stash_checkpoint_objective_test.go), and `TestWolvesGambitCheckpointWholeWriteThenReceivedSeedAndFreshSparseTerminal` in [Wolves tests](../v2/internal/bap/wolves_gambit_test.go). [Solo reset guard](../v2/internal/bap/mission_checkpoint_hooks_test.go) is not cooperative checkpoint parity. |
| P1: completed re-admission and Results | Replacement startup Playing overwrote earned Results; delayed delivery must not restart the original countdown. | Complete and persist; replace the player stream; perform the real player handshake. Assert Results remains terminal, restored scoreboard precedes award/Results, original countdown deadline survives delayed/failed writes, and unfinished admission still retries. | `TestNormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission` and unfinished control in [readmission tests](../v2/internal/bap/activity_completed_readmission_test.go); [Results publication](../v2/internal/bap/mission_results_publication_test.go) and countdown/replacement cases in [completion tests](../v2/internal/bap/mission_completion_test.go). Presentation checks do not earn the mission. |
| P1: canonical completion, rewards and successors | Archive reward Kind `archive` disagreed with runtime `the-archive`; Black Garden lacked own follow-on 203; saved Results did not replace the successful main completed-status receipt. | Cross-check registered hash/kind/runtime/reward/history/quest identity; run pending drain with a failed statistics write, preserving command ID/time; retry and assert once-only personal awards. With no owned quest, grant no quest credit. Require whole main completion receipt before Activated successor; retire owned cinematic normally. | [Completion tests](../v2/internal/bap/mission_completion_test.go), [completion receipt tests](../v2/internal/bap/activity_completion_publication_test.go), [Hero Return 203](../v2/internal/bap/hero_return_test.go), [mission quest transactions](../v2/internal/db/mission_quests_test.go). Reward fixtures explicitly prepare prior service state; they do not cover authentic startup. Loot amounts labelled preservation/historical fallback remain policy, not recovered retail tables. |
| P1: campaign fireteam admission and ownership | Host C0c reservation was rejected with honeydew; accounts had separate runtimes. Native guest primary/auxiliary C03 can precede outer service selection. Player slots, replication roles and overlapping world managers differ. | Replay observed synthetic-identity C03/C0c order; reservation alone cannot admit the guest. Require that guest's authenticated lease/C03; test bare primary and auxiliary order, stale/foreign/occupied reservations and atomic batch refusal. Cross staggered scenes, fail/rebase membership writes, replace one player and depart one participant. | [Reservation/admission](../v2/internal/bap/mission_group_test.go), [bare primary lease](../v2/internal/bap/mission_peer_service_lease_test.go), [bare auxiliary lease](../v2/internal/bap/mission_peer_world_lease_test.go), [shared world](../v2/internal/bap/mission_group_world_test.go), [membership writer](../v2/internal/bap/mission_group_membership_wire_test.go), [epoch writer](../v2/internal/bap/mission_group_epoch_wire_test.go), [own-player feedback](../v2/internal/bap/mission_group_player_publication_test.go). Current policy applies to generated campaign missions; it does not enable strike/raid co-op. |
| P1: private participant effects and cleanup | A shared encounter still needs personal kills, XP, quest/reward/Results delivery and departure receipts. Deferred release must not revoke a newer admission. | Two authenticated characters share required encounter progress but retain their original recipients/serial namespaces. Retry awards and replace/depart one socket; assert unique per-character receipts, no foreign inventory/statistics, and live leader/reservation remains. Complete idle cleanup cannot create authority. | [Participant rewards](../v2/internal/bap/mission_participant_rewards_test.go), [participant statistics](../v2/internal/game/mission_participant_statistics_test.go), [deferred reservation release](../v2/internal/bap/mission_group_reservation_release_test.go), [departed fireteam controls](../v2/internal/bap/selected_account_departure_fireteam_test.go). Cooperative wipe/reconnect parity and the native host Results stall remain unproved. |
| P1: progress and HUD producer semantics | S.A.B.E.R.'s clock could finish without native capture; correct progress used wrong text. Wolves needed authored Oracle heading plus Completed/Required counts. A count-change animation can delay the screenshot. | Pin installed objective category/text/widget mode independently; reset pre-Ghost capture; cross occupancy and feed current-generation native owner transition; assert capture terminal and independent maximum countdown produce distinct outcomes. Verify final publication clock, pause/resume and invalid samples. For Oracles, deduplicate known earned identities and retire/reset counters. | [S.A.B.E.R. HUD](../v2/internal/bap/fallen_saber_hud_test.go), [capture ingress](../v2/internal/bap/authored_strike_capture_test.go), [adapted native integration](../v2/internal/bap/fallen_saber_capture_integration_test.go), [Wolves HUD](../v2/internal/bap/wolves_gambit_hud_test.go). The capture fixture changes only the address of accepted same-receiver feedback; it is explicitly not native S.A.B.E.R. completion. Exact F32 timing/visual rounding remains separate. |
| P1: ambient death statistics | Garden's Spire/Black Garden historical Results omitted public-area owned deaths. A mission death effect and a statistics observation are distinct. | Admit ambient service, receive genuine owned death, retry on another socket, respawn before/after primary input and fail statistic publication. Persist one death and publish correct F15 slots without triggering an unadmitted private wipe or duplicate receipt. | [Real ingress death tests](../v2/internal/bap/mission_death_input_test.go), especially `TestMissionDeathNativeAmbientDispatchPersistsAndDeduplicatesAcrossSockets`; [script statistics](../v2/internal/game/mission_death_statistics_test.go). A targeted native Barrens death verifies the repair; historical whole-mission Results are not replayed by these tests. |

Two already-present shared fixes also deserve preservation although the native
counterexamples came from Sleeper special missions, outside this main-story
roster. [Checkpoint coalescing](../v2/internal/bap/checkpoint_arm_coalescing_test.go)
uses `TestCheckpointArmCoalescesTimeoutAndDeathInBothOrders` and frozen-countdown
controls: a timeout and its ensuing death retain one genuinely armed live reset,
its original owner, serial and pending write; bare/completed/invalid ownership
must still permit a new reset. [Objective timer
presentation](../v2/internal/bap/objective_timer_presentation_test.go) distinguishes
F32 `ShowTimer` from the timer core itself and retains paused samples under
sparse updates. Other timer families are not implicitly opted into that request.
These are present mechanism checks, not new main-story or strike acceptance.

## Strike history retained in the model

Each strike retains its individual ordinary core acceptance and optional limits
in the [strike ledger](strike-rollout-status.md). This table names the most
useful regression boundary; a blank defect history is not filled by speculation.

| Strike | Boundary retained / exact source checks |
| --- | --- |
| Devils' Lair | Known isolated solo checkpoint roster; [checkpoint guard](../v2/internal/bap/mission_checkpoint_hooks_test.go), [reward/completion](../v2/internal/bap/devils_lair_completion_test.go). No new rollout defect is inferred; Sepiks teleport cadence remains unimplemented. |
| Will of Crota | Public AI/target retention, ordinary auxiliary departure and checkpoint axes; [policy](../v2/internal/bap/will_of_crota_test.go), [checkpoint](../v2/internal/bap/will_of_crota_checkpoint_test.go), [world departure](../v2/internal/bap/story_world_departure_test.go). Third-round full allocation remains unproved. |
| Fallen S.A.B.E.R. | Exact Ghost/use/filter, cold/sparse lifetime, source handoff, typed coolant destruction; [captured handoff](../v2/internal/bap/saber_mine_scene_handoff_test.go), [capture integration](../v2/internal/bap/fallen_saber_capture_integration_test.go). October 10 core acceptance does not close the later capture-to-bunker native gap. |
| Summoning Pits | Earned physical gate channel and activation retention; [gate regression](../v2/internal/bap/summoning_pits_test.go). Quota consumption alone is not personal kills. |
| Shadow Thief | Walker destruction, Chase prerequisite and canonical physical aliases; [doors](../v2/internal/bap/shadow_thief_doors_test.go), [vehicle destruction](../v2/internal/bap/authored_strike_vehicle_destruction_test.go). |
| Blighted Chalice | First generation, quest credit, required upper routing and obsolete source; [actor admission](../v2/internal/bap/blighted_chalice_actor_admission_test.go), [captured source handoff](../v2/internal/bap/chalice_source_scene_handoff_test.go). Upper 8/6 routing remains disclosed reconstruction. |
| Nexus | Fresh generation/sequence and same-batch admitted-record identity; [cohort](../v2/internal/bap/squad_sense_cohort_test.go), [collision](../v2/internal/bap/squad_sense_collision_test.go). Manual Results exit remains unverified. |
| Winter's Run | Fixed actor identity/filtered Ghost/checkpoint, then fresh terminal-retirement; [checkpoint](../v2/internal/bap/winters_run_checkpoint_test.go), [actor lifecycle](../v2/internal/bap/authored_strike_actor_lifecycle_test.go). Original rendering/gameplay stall cause remains unknown. |
| Echo Chamber | First boss generation, finite remover, sparse paired endpoints and retained own revisions; [boss lifetime](../v2/internal/bap/echo_chamber_boss_lifetime_test.go), [finite remover](../v2/internal/bap/echo_chamber_remover_test.go), [walls](../v2/internal/bap/echo_chamber_walls_test.go). Full ordinary carry/swept safety and exact retail timing remain unproved. |
| Dust Palace | Exact front-side Ghost ACK and earned doors across a real Cortex wipe; [policy](../v2/internal/bap/dust_palace_test.go). Wrong-side navigation was not a missing interaction implementation. |
| Cerberus Vae III | Complete declared globals and narrow Goliath terminal; [dependency fixture](../v2/internal/bap/cerberus_scene_dependencies_test.go), [recorded Goliath input](../v2/internal/bap/cerberus_goliath_native_terminal_test.go), [vehicle lifecycle](../v2/internal/bap/authored_strike_vehicle_destruction_test.go). Local corroboration: [independent dependency review](../captures/ps3/analysis/20261010-cerberus-dependencies/review.json). |
| Undying Mind | Installed fixed-actor identity, typed lethal event/getter order without ordinary personal kill; [Cyclops terminal](../v2/internal/bap/authored_strike_cyclops_terminal_test.go), [identity](../v2/internal/bap/venus_actor_identity_test.go). |
| Sunless Cell | Sparse generation, pending eligible sword quota and earned Asylum checkpoint; [wardens](../v2/internal/bap/sunless_cell_wardens_test.go), [checkpoint](../v2/internal/bap/sunless_cell_checkpoint_test.go). Empty point-sampled roster did not establish missing actors. |
| Shield Brothers | NPC-attributed tank destruction versus personal credit; joint original boss lifetimes and later retirement; [vehicle tests](../v2/internal/bap/authored_strike_vehicle_destruction_test.go), [checkpoint](../v2/internal/bap/shield_brothers_checkpoint_test.go), [game consumers](../v2/internal/game/authored_strike_destruction_consumer_test.go). |

Already-present [Moon/Mars alias checks](../v2/internal/bap/moon_mars_strike_variants_test.go),
[Dreadnaught variant checks](../v2/internal/bap/dreadnaught_strike_variant_test.go),
[Venus variant checks](../v2/internal/bap/venus_strike_variant_test.go) and
[Taken Winter aliases](../v2/internal/bap/winters_run_taken_test.go) preserve
launch/checkpoint/completion identity and policy differences. The strike ledger
records 70 installed aliases. These source checks do not turn ordinary Director
native evidence into native completion of every Heroic/Nightfall/quest/playlist
alias or establish unrecovered loot tables.

## Main-story scope and additional failures

The groups below account for all 36 gameplay missions without treating reused
missions or endings as additional activities. Per-mission acceptance, provenance
and assistance come from the [machine ledger](../captures/ps3/analysis/20261010-story-rollout-inventory/current-acceptance.json),
not from this offline review.

| Group | Missions | Regression emphasis |
| --- | --- | --- |
| Earth base (5) | A Guardian Rises, Restoration, The Dark Within, The Warmind, The Last Array | Fresh character/City/Tower handoff; true scans and destruction; three independent pickup occurrences; public/private service ownership. Current Dark Within fireteam repair adds shared-runtime and personal delivery checks. |
| Moon base (5) | The Dark Beyond, The World's Grave, The Sword of Crota, Chamber of Night, Shrine of Oryx | Intro/playable reset, real private-primary key pickup, named spawn, actor cohort, nonrewarding film and bare core terminal correlated with its later bound removal. |
| Venus base (5) | A Stranger's Call, Ishtar Collective, The Archive, Scourge of Winter, Eye of a Gate Lord | Correct scenario identity/routes, constructor completeness, checkpoint objective/spawn/tokens, canonical completion kind and own automatic 192 cinematic. |
| Mars base (5) | Exclusion Zone, The Buried City, The Garden's Spire, A Rising Tide, The Black Garden | Public/private monitor distinction, real Atrium gate passage, finite source rosters, ambient death accounting and own automatic 203 ending. |
| The Dark Below (3) | Fist of Crota, Siege of the Warmind, The Wakening | Cold admission, finite category counts, quota versus personal kill, ordinary one-shot/sequential fixed-actor ordering and native retirement. |
| House of Wolves (5) | A Kell Rising, The Silent Fang, The Ruling House, Wolves' Gambit, Queen's Ransom | Received sparse retirement identity, correct source-map cold initialization, phase-scoped public gates, genuine six-Oracle window, Captain observer routing and shield/beam/timed platform prerequisites. |
| The Taken King (8) | The Coming War, Cayde's Stash, The Dreadnaught, Enemy of My Enemy, Lost to Light, The Promethean Code, Last Rites, Regicide | Correct physical panel, current-scene spawn/objective, lift occupancy, Ghost highlights, real owned deposits, coffin eligibility, published extraction, exact canonical map ordinals and outro retirement. |

The highest-value story counterexamples extend the original retrospective:

Tracked historical anchors are the [existing story follow-ups](../progress_logs/2026-10-10-strike-rollout-retrospective.md#2026-10-11-story-fixture-follow-ups),
[Archive retrospective](../progress_logs/2026-10-11-archive-rollout-retrospective.md),
[Scourge completion history](../progress_logs/2026-10-12-scourge-winter-completion.md),
[Wolves history](../progress_logs/2026-10-13-wolves-gambit.md),
[Queen source history](../progress_logs/2026-10-13-queens-ransom-source.md),
[Regicide history](../progress_logs/2026-10-13-regicide.md), and
[Black Garden history](../progress_logs/2026-10-13-black-garden.md).
The earlier capture-review links in the bullets are locally available
corroboration under the provenance limit above.

- **Scourge complete registration:** the [independent raw/native pending
  finding](../captures/ps3/analysis/20261011-scourge-winter-initial-slice-coverage/independent-findings.json)
  isolated the missing 52 rows; the [corrected natural admission
  review](../captures/rpcs3/analysis/20261012-scourge-winter-corrected-native-admission/independent-review.json)
  then observed Ready-only and Started. Mission bindings and constructor
  registrations need separate inventories; retaining every controller does not
  authorize activating every controller.
- **Archive completion and checkpoint:** [canonical reward-kind
  correction](../captures/rpcs3/analysis/20261011-archive-reward-kind-completion-composition/independent-source-review.json)
  and [named Vault spawn
  correction](../captures/rpcs3/analysis/20261011-archive-vault-checkpoint-spawn-policy/independent-source-review.json)
  were separate implementation defects. Neither establishes the cause of the
  earlier sensing silence. Completion tests intentionally preserve the actual
  launch hash so a wrong Kind reaches the normal DB guard.
- **Cayde spawn/objective/lift:** [spawn scene-scope
  correction](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/independent-review.json),
  [checkpoint objective
  correction](../captures/ps3/analysis/20261011-cayde-stash-checkpoint-objective/independent-source-review.json)
  and [first-lift source/native
  review](../captures/ps3/analysis/20261011-cayde-stash-first-lift/independent-review.json)
  require current scene, explicit F32 restoration, whole-write monitor authority
  and matched lower/top occupancy. An omitted F32 does not prove it controls F29.
- **Wolves cold lifetime and ordinary input:** [normal initializer/map
  composition](../captures/rpcs3/analysis/20261014-wolves-queens-canonical-shield-platform-normal-composition/independent-normal-review.json)
  and [final original-input
  derivation](../captures/rpcs3/analysis/20261014-wolves-gambit-native-completion/independent-final-review.json)
  preserve cold-generation identity, the received F2 identity and Captain
  observer route. [Cold-generation input tests](../v2/internal/bap/wolves_gambit_actor_generation_test.go)
  and checkpoint tests reach these paths; domain kill injection alone misses them.
- **Queen's required traversal:** the same [normal
  composition](../captures/rpcs3/analysis/20261014-wolves-queens-canonical-shield-platform-normal-composition/independent-normal-review.json)
  adds the earned Juncture shield channel and ten authored Terminus platforms,
  while [lift-power tests](../v2/internal/bap/queens_ransom_lift_power_test.go)
  bind actual own ACK to shield/beam. This repairs source prerequisites without
  certifying ordinary platform traversal or selecting a universal open endpoint.
- **Regicide map and load domains:** [canonical scene/F12
  correction](../captures/ps3/analysis/20261013-regicide-coffin-departure-normal-composition/independent-normal-review.json)
  binds population and restored lifetimes to `regicideSpec().Scenes`; [Regicide
  tests](../v2/internal/bap/regicide_test.go) include all twenty cold constructors,
  fresh authenticated Current/Ready/Started and earned load-zero whole-write
  retry. Reusing another activity's ordinal aliases is not a valid source join.
- **Last Rites producer prerequisites:** [coffin eligibility
  correction](../captures/ps3/analysis/20261013-regicide-coffin-departure-normal-composition/independent-normal-review.json)
  is distinct from the real coffin ACK and fresh extraction publication. [Startup
  tests](../v2/internal/bap/last_rites_startup_test.go), [objective
  tests](../v2/internal/bap/last_rites_objective_test.go), and [game
  policy](../v2/internal/game/last_rites_test.go) keep count versus echo and 180-second
  survival separate. The timer/endpoint policy remains reconstruction.
- **Automatic endings and status receipts:** [Black Garden's actual own 203
  ending](../captures/ps3/analysis/20261014-black-garden-native-completion/independent-final-review.json)
  and [Cayde's automatic Hangar
  exit](../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/independent-review.json)
  show why an earned snapshot is insufficient. The exact successful main status
  receipt must activate the successor, then its owned Started/Retired lifecycle
  and departure must settle. The same distinction applies to Gate Lord's 192.

The [HUD audit](hud-presentation-audit.md), [native death
receipt](../captures/rpcs3/analysis/20261015-mission-death-accounting/native-receipt.json),
and [fireteam notes](friends-and-fireteams.md) qualify the recent shared repairs.
The [native launch-order fixture](../captures/rpcs3/analysis/20261016-fireteam-launch-order/README.md)
has synthetic identities and preserves observed request shape/order; it is not
an authenticated retail exchange. The [live candidate 13
trial](../captures/rpcs3/analysis/20261016-fireteam-candidate13-native/README.md)
and [earned postgame continuation](../captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/README.md)
are separate evidence: both reach Results/shared Orbit only in the continuation.
The host's eight-seconds-before-Results stall cause remains unknown.

## Navigation, tools and hypotheses stay separate

The histories do not support turning every failed route into a mission defect.
Dust's wrong console side, S.A.B.E.R.'s named exit/future marker, foreign unloaded
bubble hops, absolute-point/direction mistakes and Dreadnaught Nav before positive
occupancy were navigation or test-order errors. Source map connections,
transforms and producer ordering can reject some candidates offline. A marker,
enemy, authored spawn, bounding-box top, convex record or firing area still does
not prove a supported landing or clear muzzle line.

Serialized jump/fire inputs, mislabeled buttons, stdout parsed as the wrong
type, reused exclusive outputs, post-write verification refusal, overlapping
writers and assist/auth deadlines are tooling/diagnostic failures. Test their
argv/framing/journal contracts independently. Retain uncertain writes as
uncertain; a later natural settlement is separate evidence. No offline regression
may claim a native completion from simulated input, written counters or sensors.

Winter's original stall, the fireteam host Results stall, Echo's uninterrupted
carry/swept route and exact retail motion, several native wipe/reentry paths,
S.A.B.E.R.'s later native capture-to-bunker boundary and exact retail countdown
remain unresolved or separately unvalidated. Rendering and PINE running do not
settle any of these. Likewise, unobserved optional mechanics and difficulty
variants are coverage limits, not newly discovered regressions.

## Coverage interpretation

Read a green test according to its entry point. [Mission completion
tests](../v2/internal/bap/mission_completion_test.go) deliberately prepare preceding
service state; they verify pending drain, awards, statistics and output, not the
whole preceding native mission. [Offline scene
audit](../v2/internal/bap/offline_mission_scene_audit_test.go) inspects generated
scenes and explicit effects. [Offline Dark Within lifecycle
audit](../v2/internal/bap/offline_story_lifecycle_audit_test.go) explicitly dispatches
domain events, so it tests runtime/outbox persistence and projector composition,
not the client producer gates. The real-input checks named in the matrix must
remain alongside those useful lower-level checks.

Use an omission or stale/foreign/failed-delivery control for each meaningful
boundary, and verify the exact selected subtests ran. Offline exploration should
report unreachable required prerequisites, cycles and unsupported producer
contracts as findings; it must not relax the runtime to make the path pass.
Authoritative full-source coverage and independent feasibility constraints are
complementary to automatic real-logic sequence exploration. None alone proves
retail parity or replaces the retained historical native evidence.

The [new constraints report](offline-mission-constraints.md) documents six models
and fourteen actions, including eight wildcard lifecycle templates and six local
actions across five missions. Whole-route feasibility remains unknown for all
fifty activities; twelve strikes and thirty-three story missions have no new
activity-specific action model. The new evaluator binds each evidence source to
the exact fact keys it supports: `TestKnownSourceCannotQualifyUnprovedGeometry`
in [constraint tests](../v2/internal/missionconstraints/model_test.go) prevents a
known timed-platform source from qualifying floor support. Supplied observation
values and current-occurrence freshness remain the supervising adapter's
responsibility; an accepted evidence path does not authenticate arbitrary values.

A common [per-mission input/dependency inventory](offline-mission-inventory.md)
and [automatically generated real-logic sequences](offline-mission-exploration.md)
are the other explicit outputs of this offline pass; the older domain-event
walker does not supply them. General trial-manifest,
CLI and deadline supervision tooling remains proposed in the older retrospective;
no such live-trial tool is implemented here.
