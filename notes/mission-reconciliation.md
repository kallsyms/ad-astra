# Mission statistics and postgame rewards

Hardware source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
The accompanying LOG identifies Dark Within launch at 16:44:04, followed by
another mission around 16:52:43. The 63 kills / 6 precision / 2 deaths result
belongs to that following mission (The Warmind), not Dark Within.

## Capture results

`tools/analyze_mission_reconciliation.py` selects explicit time windows and
activity connections. Durable summaries are under
`captures/ps3/analysis/20260912-mission-reconciliation/`.

| Mission | Activity connections | Kill reports | Precision reports | Death reports |
| --- | --- | ---: | ---: | ---: |
| Dark Within | 9–12 | 39 | 11 | 0 |
| Following Warmind mission | 13–16 | 63 | 6 | 2 |

C08 inner12 carries individual incidents during gameplay. The kill family is
606/1484/1893; 1948 and 3053 accompany precision kills. Death reports contain
606/1662/2184 in this capture; native Guardian deaths can instead carry2185.
The shared typed combat decoder now requires an owned victim for terminal1662,
and an owned attacker for kills;2184 is not a required death discriminator.
See [combat attribution](combat-checkpoint-protocol.md#october4-owned-death-attribution).
Companion incident tags are not additional kills. Dark Within's
kills mostly have tag1910 where the July bounty trial had3044; requiring3044
would silently discard most mission kills. Some companion tags correlate with victim classes (see XP policy below); damage
and arbitrary incident arguments remain undecoded.

Authoritative S09 inner05 sensor `4786c0e0:15:0` uses schema808008d0. Its first
field is a count-limited player array80804377, whose entries808006e0 include:
optional identity, a mandatory bool, sparse statistics, and optional rewards.
Statistics use count-limited sparse real32 array80804635 (capacity64; observed
count23). Player index0 stat0 is kills, stat18 precision kills, stat4 precision
fraction. Stats20 and22 both increment on the two solo death incidents; their
separate meanings beyond that correlation remain unresolved. Another real32
array8080440c (capacity24; observed count20) carries activity totals.

The per-player Rewards vector selects displayed item art on the refreshed solo
Activity Rewards page. A controlled two-snapshot → present-empty → same-two
trial removed and restored the glove/rifle icons while the player row and
statistics stayed fixed. Only Rewards and ordinary same-world clock ticks
changed in the full native scoreboard records. Corresponding Playing/Results
re-entry bodies matched, and all values in the 14 checked inventory, character,
quest and award tables remained unchanged. The empty view retained faint cube
placeholders and a dim footer; this does not assign a loading-state meaning.
The witness uses existing owned items and qualifies the refreshed-page envelope;
hot updates, other item counts and multiplayer slots remain separate. See
[the scoped result](../progress_logs/2026-10-26-visual-semantics/presentation/P04-rewards003-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/presentation/rewards-root-independent-review003.json).

`ActivityScoreboardPlayer.ClearRewards` is a source publication hint for that
optional vector. With nil Rewards, false omits the field and true publishes a
present empty vector; a nonnil Rewards vector wins. The native schema has no
additional ClearRewards Boolean.

Stat10 is primary-weapon kills and stat11 is their fraction of total kills.
Owned valid kill incidents carrying tag2396 reconcile exactly with the native
Restoration/Dark Within/Warmind totals20/28/27. Restoration Q's visible detailed
summary independently labels this counter. All four story scripts persist this
counter with their existing idempotent combat reports. Other weapon categories
remain unimplemented; an old instance without this counter is not backfilled
from its total kills. See
`progress_logs/2026-09-18-mission-primary-statistics.md`.

The two featured Mission Summary panels are selected from authored statistic
groups, so that page does not always expose Primary Weapon Kills or Revives.
Native `003a4ba8` selects one row from each of groups 1 and 2, weighting each
eligible row by 0.1 plus 1 for a nonzero statistic on the matching local player.
`00c082d0` supplies the selector seed from F16 authority `+4c4`, currently named
`Unknown4C4`; this establishes one use and does not justify a global rename.
Changing a count from 6 to 3 preserves that weight. A qualified current
Restoration Summary with 23 authored rows and seed 0 shows Primary Weapon
Kills **6 → 3 → 6** when only statistic 10 changes; ordinary clock ticks also
advance. The disclosed HUD-only baseline zeros competing statistic 4 and holds
the other statistics, descriptor rows, local player and category eligibility
fixed. This verifies the labeled count without an earned-kill claim. Slot 11
and 20 are group 255 in this definition, outside featured groups 1/2; their
ratio/Revives consumers remain unqualified. The earlier setup showed Precision
Kill Ratio and Orbs and sent no primary treatment. See the
[bounded source review](../progress_logs/2026-10-26-visual-semantics/presentation/P05-summary-selector-source-review001.json)
and [reviewed count contrast](../progress_logs/2026-10-26-visual-semantics/presentation/P05-primary002-result.json).

Examples: frame47521 (16:50:03) has 29 kills. Dark Within's final stats delta
51370 has accumulated39 kills and11 precision kills. Warmind's final accumulated
counters are63 and6; death incidents56828 and57576 are followed by both death
counters becoming1 and2. This establishes an ongoing server statistics stream,
not merely a single end-of-mission submission.

## XP and inventory

Main selected-character progression slot3 changes during combat, e.g. frame45965
at16:46:34.953 has [35,6185,6185], about169ms after the first Dark Within kill
report45959. Later selected updates include46570,47566,48639 and51408. These are
sparse/coalesced snapshots; their spacing does not imply XP only accrues at those
moments. For Dark Within, the policy2942→15,1286→20,2633→35,1899→55,
2620→200 reproduces all five captured progression snapshots exactly:935combatXP
plus3500completionXP produces4435. Tag2547→20 also fits the observed Dreg
interval. This is a capture-matching policy for this mission, not a validated
universal difficulty/level formula. Unknown or ambiguous classes award no XP.
The server now persists each supported combat award and sends a minimal
progression delta. Live X produced seven separate15XP receipts before mission
completion, advancing slot3 from[500,21950,30569] to[605,22055,30674] and
slot5 from[90266,21950,30569] to[90371,22055,30674].
Warmind has a separate +3700 update at60772 after its final kill reports,
confirming a completion-time award without establishing its individual components.

Frame51408 (16:51:14.355) sends selected activity status3 and creates:

- Duke Mk.21: runtime60000019d593af0b, compact kind87ee, public hash592fb552.
- Gatewatch Type2: runtime60000019d5a3ea3b, compact kind80e5, public hashddeb93f1.

Selected references install **pending reward** slots164 and163. The same packet
gives slot3 XP [4435,10585,10585]. After Continue, request0068 at frame54776
(16:52:09.102) is followed by frame54781 (16:52:09.146): the same Gatewatch/Duke
IDs move into normal chest/primary slots65/95 and pending slots163/164 clear to
kind7fff/key0. Item creation before results is therefore distinct from delivery
into usable gear inventory after Continue. Request00cd is a generic summary
request and must not trigger delivery.

Restoration independently matches: frame5341 stages items60000019d5b19eee/ef
in163/164; after request5707, response5713 moves them to55/103 and clears163/164.
The capture LOG explicitly notes rewards shown at16:37:28 and received after
continuing, at16:38:18. Derived membership evidence:
`captures/ps3/analysis/20260912-mission-reconciliation/reward-delivery-timing.json`.
Restoration5713 has an unresolved198-bit tail in the full selected decoder;
the membership prefix is decoded before that tail.

Frame51696 (16:51:18.654) sends a2658-bit family15 record. Player0's reward array
808042fd has capacity4/count2. Each entry is a type34 optional schema handle,
selecting808019a8. That contains an80801732 item snapshot and additional fields;
the runtime IDs and compact item kinds match the two pending item records.
Thus reward tiles are sent as typed item data in activity sensor state, separately
from the investment resource rows. The capture does not establish retail RNG or
the private server's internal persistence timing; it does establish the later
transfer into normal inventory membership. Earlier analysis conflated creation
with delivery and was incorrect about availability before Continue.

## Implementation / validation status

The schema decoder now handles the two sparse real32 arrays and the counted
array of type34 dynamic values. Regression tests consume exactly489 bits for
frame47521 and2658 bits for51696, with only zero byte padding afterward.
Selected root0.6.5 is a single bool, not the formerly inferred dynamic schema;
fixing it makes frame51408 consume4739 bits plus5 zero pad bits.

Dark Within uses the shared JavaScript activity runtime for objective state and
supported combat counters. Client trigger14 at the west stairs activates the
final encounter. An owned primary-role Wizard kill with tags2620/402 completes
the objective. Companion kills arriving during the30-second countdown still
count; combat reports after the postgame transition cannot change final totals.
Every live statistics projection replaces all23 owned player counters. This
also clears inherited counters when a later capture-backed bubble scene resets
the sensor. Supported values include primary-weapon kills and their fraction;
additional weapon categories remain zero until their mappings are established.

The generic database award transaction persists an immutable receipt together
with inventory and progression changes; retries reuse the stored decision.
The completion adapter grants3500XP to progression slots3/5 and the observed
starter pair exactly once. This is an explicit fixed reward policy, not retail
loot RNG. Rewards initially use pending selected slots163/164 and DB container
`inventory`, with a durable `activity_pending_rewards` marker. The pending marker
blocks equip, transfer and deletion. Reward tiles use those same item snapshots.
On the postgame0068 return, an atomic transaction moves the existing items to
`backpack`, relocates membership to a free slot in the appropriate gear bucket,
and removes the pending markers. The wire delta clears the pending slots.
Completion retries cannot restage delivered items; repeated return requests do
not duplicate items or XP. A reconnect recovers pending awards through0068.
Live gameplay/countdown0068 and summary00cd do not deliver rewards.

Allocation considers both projected capture membership and DB references. A full
gear bucket leaves the award pending; automatic postmaster overflow is not yet
implemented. The delivery adapter currently supports the demo's primary/chest
buckets. Combat awards use separate idempotent receipts and minimal progression
deltas. Focused transaction/dispatcher tests and `go test ./...` pass for this
timing correction; a new live emulator playthrough has not been run.

Live AC completed the mission with1 kill/0 precision/0 deaths in1:52, awarding
200combatXP plus3500completionXP. AD completed with7/0/0 and both reward tiles;
its subsequent Continue input returned to orbit. Those earlier runs made reward inventory accessible from
the results screen before Continue; that was the timing bug corrected above. The final fresh-emulator replay completed with1/0/0 in1:55, granting3700XP,
and automatically reviewed all three results pages before returning to orbit.
Its uninterrupted video is183.6seconds. Durable state, award receipts and UI
verification are in
`captures/rpcs3/analysis/20260912-mission-reconciliation/final-results.json`.

Clock-only family15 records advance10Hz from gameplay start. The family17 timer
uses the outgoing S05 stream clock, which capture-backed encounter activations
can advance beyond elapsed wall time. Sampling the timer against that live clock
produced a visible30-second Mission Complete countdown. Family16 index3 changes
from decoded6 to7 to present results; timer0 alone leaves the client in-world.
Opaque encounter/script control rows remain capture-backed. Captured family15
and17 records are stripped so reference stats, rewards and clocks cannot
overwrite generated live state.

In the disclosed nonterminal Results fixture, Summary TIME 15:16, 18:05 and
18:56 matches the latest F15 clock-only values 9169, 10852 and 11369 in its
retained 100 ms world. Full statistic records are stale elapsed anchors by
screenshot time. Native `003a543c` converts the reference into Summary model
`+40e4`; only Playing adds a current-clock delta, while Results uses the
received elapsed reference. This is scoped observational consistency: the
final authored property binding and independent clock causality remain open.
The fixture continued ordinary elapsed updates and does not establish an
earned terminal duration or freeze policy. See the
[independent review](../progress_logs/2026-10-26-visual-semantics/presentation/summary-clock-root-independent-review001.json).

### Gameplay loadout schema correction

Token `30d274d2` is schema `808017fd` (static descriptor `01161efc`,
root `01161f3c`), not character-card `80801954`/token `7d473c17`.
The shared identity prefix had hidden this error. Native intro frame1201
decodes fully with the corrected schema: field3.6 is the twenty-entry
`808045d9` gameplay equipment array (`8080183c` records), with weapon
slots6/7/8. Inventory field5 also has twenty equipment keys, but updating
it alone did not change the held machine gun in U. Generated page0
overrides stayed connected in W but did not change the held machine gun. The
unknown equipment metadata and possible world-loadout path remain unresolved.
The corrected P0 level projection did visibly set level40; it is diagnostic
assistance, not invulnerability or proof of increased weapon damage. The completed demo uses a real controller-driven Titan super to kill Gotra;
rocket equipment behavior remains unresolved.

### Diagnostic player vitality

`tools/rpcs3_vitality_assist.py` discovers the unique current-player component
with definition80a6a11f/schema80aabd40. In the supported1.24 executable,
offsets20/24 contain82.5 shield limits and98/9c contain85 health limits. The100x probe persisted and the HUD reflected8250/8500 after a damage event,
but later runs still died under fire. This is a diagnostic maximum-vitality
change, not proven invulnerability. HUD globals01ab6b30/01ab6b3c remain
observation-only; earlier writes to those did not prevent death. The helper
requires exact executable/player ownership, baseline values and a new receipt,
and supports matching-lifetime restoration. Restart/respawn may replace the
component. Proof: `captures/rpcs3/analysis/20260912-mission-reconciliation/x-vitality-probe.json`.

### West-stair trigger, confirmed in Y

The next objective marker is not the trigger volume. Runtime trigger
`ff4a0c1a:29:14` has definition tag`80cb88e1`, whose package name is
`cosmo_m1_phase00_dome_a.obj_m1_o1c._player_trigger`. It references
`ff4a0c1a:58:30`, a condition in loaded resource`80cc3a80`.
The matching `_trigger_volume` has bounds approximately
[-637.735,-582.016,50.770] to[-621.662,-568.167,59.770].
The measured playable stair landing is[-629.7003,-575.1000,54.8963].
Y relocating into that volume emitted genuine client14 and51 and advanced
shared state to combat. Teleports directly to the office marker had skipped it;
neither a kill-count gate nor a missing controller25 response was needed for
this transition. The extra native objective initialization packet retained in
this pass is not established as the cause of the fix.

Proof and minimal derived geometry:
`captures/rpcs3/analysis/20260912-mission-reconciliation/y-west-stair-trigger.json`.
`tools/input_examples/routes/dark_within_wizard_approach.json` includes this
landing and checks signal14. The complete route was replayed successfully in AC and AD. It has eight static
hops followed by a dynamic ninth hop beside the current Gotra position. The
read-only target helper validates the live entity generation, owner and
definition80cd0476; only the player is moved. A real L2+R2 super kills the boss.
Do not track extracted game package rows.


## Postgame controller transition

Native frame53386 sends more than a zero timer: family16 index3, schema808008a3,
changes root.0 from decoded6 (countdown) to7 (results). Objective completion
frame51261 has decoded3. These records consume all407bits through the static
schema decoder. See `captures/ps3/analysis/20260912-mission-reconciliation/postgame-controller.json`.
The server now projects this captured control transition and filters captured
family15 statistics and family17 clocks so live values remain authoritative.
The initial Y implementation sent timer0 alone, leaving the client in-world;
this correction was verified with the countdown and results pages in AC/AD.


### Unresolved quest counters at mission completion

An owned multi-objective quest without persisted starting counters remains
unresolved. In particular, Warmind cannot infer the other Dark Within objective
of step98b7. `ErrMissionQuestBaseline` now logs that prerequisite and permits the
already committed mission reward/countdown/results to proceed. It does not
create quest counters, a quest decision receipt, a successor or the separate
500XP claim. Other quest ownership, definition, database and transport errors
still fail completion delivery.

After a trusted full baseline is explicitly established, an explicit retry of
that same mission completion can credit the quest once, including after Continue
has delivered the mission's items. Reconnect currently recovers pending loot,
not abandoned quest advancement: a new launch receives a new instance ID, and
0068 does not scan old mission receipts for unprocessed quest credit. This is
not automatic reconnect recovery or permission to infer historical counters.


## Results owner replacement (October 4)

The countdown deadline is the durable award receipt's completion time plus the
existing30-second policy. The live activity retains that deadline after its
completion command drains. A replacement primary of the same admitted activity
rearms against the remaining time; it does not start another30-second wait.
Generation checks keep old callbacks from clearing the new owner's timer.
The stable `results-countdown` event and durable outbox preserve exactly-once
state transition and retryable publication. Behavior tests cover replacement
before and after the old callback, retired activities, persistence failures and
failed publication. This is same-activity recovery, not server-restart selection
rediscovery or proof of general cooperative results.


## Current unlocked40 Earth replay (October10)

Normal Restoration163 and The Dark Within165 completed through once-only rewards
and settledOrbit on the unchanged shared d51272e3 server with both LLVM modes.
Dark Within used actual Ghost/13/47/14/Gotra evidence, four owned kills and no
NPC health/ammo writes. Capped nativeXP346000 and absent owned story quests remain
separate from mission credit receipts. Its uncertain route-hop4 write was not
repeated; fresh actor/physics qualification preceded continuation. The Results
OCR failed after actual Continue; a later independent Orbit/camera9/queue audit
verified exit. See
[the accepted current40 proof](../captures/rpcs3/analysis/20261010-story-dark-within-native-review/final-independent-review.json)
and the Earth rollout log for assisted-route and recovery scope. No private
mission restoration overlay or new server behavior was introduced.

## Authored loot pickup admission (October11)

Controller ownership and reporting socket are separate facts. An authored
primary-owned controller may explicitly opt into `ReportRole=2`, but that does
not copy its authority into the public world service. The adapter must bind the
actual authenticated world C03 through `WorldSceneRole`, then confirm the same
activity, account, character and current scene on both streams. Public-world
readiness uses its committed publication and initialized active scene; the
primary also requires its current native player Ready/Started and playing
lifetime. A manually populated socket or readiness fixture does not validate
this registration-to-input path.

For Family35, `PickupToken` is the exact source definition+50 copied through the
spawned drop's consume callback into the `80800cb6` Target. Last Array's actual
world report2474 carries class2863, target `da728072`, Map0 and the selected
player in both header and actor. Its complete74-byte payload consumes588bits
with four zero padding bits. The actor's raw25-bit reference and loot
`Unknown0C` remain unassigned; the controller has no sensed native generation.
This scoped report does not acquire collectible1504 inventory rewards or a
universal numeric event name.

The primary loot authority must be enabled and committed. Pending publication,
loads, withdrawn peers, foreign identities and wrong targets/maps cannot grant
recovery. An identified rejected occurrence keeps the same serial identity
after publication retry or observation restart, preventing that duplicate from
borrowing later eligibility. An unseen delayed unique report in an otherwise
identical allocation remains indistinguishable on this wire. Mission policy
counts only trusted distinct pickups; kills and disappearing markers do not
substitute for them. New console/drop missions should preflight these source,
authority, reporter-binding and fresh-readiness facts before native launch.

See the [producer contract](../captures/ps3/analysis/20261011-last-array-drop-pickup-producer/source-contract.json)
and [normal composition review](../captures/rpcs3/analysis/20261011-authored-loot-pickup-spawn-composition/independent-review.json)
for the exact source chain, complete captured admission test, negative contexts
and old-dispatch semantic control. A fresh normal Last Array trial accepted two
distinct world reports with exact target `da728072` and Map0, advancing recovery
from0 to2 while retaining their serials. See the
[first credited pickup](../captures/rpcs3/analysis/20261011-last-array-first-credited-pickup-native/independent-review.json)
and [second pickup](../captures/rpcs3/analysis/20261011-last-array-first-credited-pickup-native/second-independent-review.json).
Its initial public cohorts cleared without refill; candidate alternatives did
not guarantee three eligible drop producers. The
[actual population review](../captures/rpcs3/analysis/20261011-last-array-public-recovery-population/independent-review.json)
records that finite demand without changing the ambient population policy.

The normal recovery policy now requests a finite regular-Vandal cohort from
the declared public dome7 controller. Its explicit `RetainWorld` command keeps
that authority in the same authenticated public-world lifetime across socket
replacement. Cache adoption requires a successful whole write and a current
source, scene and ownership claim; a failed or stale publication cannot replace
the cached demand. The cohort is separate from ambient clearing and refill.
Reconnect preserves its generation and exhaustion; a validated interrupted
personal respawn can restart only the remaining supply. Quota three is a
reconstructed supply policy, and only real distinct pickups earn recovery.
See the [normal source/build receipt](../captures/rpcs3/analysis/20261011-last-array-recovery-world-composition/receipt.json)
for captured admission tests, replacement/failed-write checks and semantic
controls. The exact-earned two-pickup continuation has now reached native
Current0, Ready-only before Started, and world dome7 generation1 demand[1],
retaining both earned serials and quota1. The
[fresh admission review](../captures/rpcs3/analysis/20261011-last-array-earned-two-native-admission/independent-review.json)
pins that allocation. The fresh regular Vandal then produced a new owned
world pickup with target `da728072`, Map0 and serial `1354288182`, advancing
recovery from2 to3 while preserving both earlier serials. The following
primary publication disabled the loot sensor, and the world publication
retired dome7 with generation2 demand[0]. See the
[third pickup review](../captures/rpcs3/analysis/20261011-last-array-third-credited-pickup-native/independent-review.json).
Ordinary interior passage then reached native Array72, followed by a complete
Ready9/Started player report. The saved mission retains all three pickup
serials and projects generation1 station cohorts. Actual rifle attacks and a
close Fist cleared both required station cohorts27/30, each with native quota
consumption[2,1], advancing to `terminal` at revision1189 with11 kills/0 deaths.
An actual held Square then emitted the owned `2805` interaction for token
`4cbca57b`; current F4:68 feedback and revision1225 confirm `terminalComplete`
and defense wave1. All three waves then received generation1 demand[3]/[1]
and returned their complete native quotas before cleanup, advancing to
`finish` at revision1734 with23 kills/0 deaths. The final object69 is enabled,
object68 is disabled, and the player/filter authorize token `3c97d375`.
Two distinct held inputs produced no interaction report; ordinary movement
and input clocks remain responsive. The source-bound finish trigger23 emitted
an owned `2665` on the pre-defense console approach, while its only authority
publication enabled it at Array admission. It was not rearmed for the finish
phase. The second-button requirement was reconstructed and is not established
by the retail return-to-console instructions. The accepted normal correction
keeps this exact trigger disabled through
station and defense, then enables it only in `finish`; both deployment objects
and player tokens are disabled/cleared. Cold construction replaces its
baseline state before initialization because commands are first-wins. A fresh
current-owned approach occurrence is required. The cold fixture rejects the
old event before Started, but a later replay exposed a separate shared receipt
identity issue: after fresh Started, the same recorded serial could acquire a
new epoch-sensitive event ID. The original cold-fixture cross-reentry
stale-rejection claim is withdrawn; no old event is imported into the live
continuation. The
[normal occurrence correction](../captures/rpcs3/analysis/20261011-authored-trigger-occurrence-identity/receipt.json)
passes the old-body-after-Started and encoded new-serial controls. Its
[independent review](../captures/rpcs3/analysis/20261011-authored-trigger-occurrence-identity/independent-source-review.json)
accepts the instance/revision-scoped legacy receipt compatibility without
changing admission guards. The fresh native continuation then emitted owned
primary2665 frame1174 with a different serial, `1321712110`, and publication1175
disabled the trigger. This followed real Current72, Ready9-only, Started and
the enabled finish publication. The approach used a previously measured guarded
console floor and ordinary movement, with no Square or imported old report.
See the [fresh return review](../captures/rpcs3/analysis/20261011-last-array-fresh-finish-return-native/independent-review.json).
The [final native review](../captures/rpcs3/analysis/20261011-last-array-native-completion/independent-review.json)
accepts Results23 kills/4 precision/0 deaths, held Continue and settled Orbit40/300.
The final revision1744 preserves the original1734 events/1672 receipts and all
three pickup serials, adds exactly one1800XP award in slots3/5 with history46,
and has no item or quest award or pending effects. The level40 character's
capped native XP remains unchanged. The ending used the older private server
with a genuine new serial; the shared occurrence correction is separately
validated by captured controls. All owned helpers are closed, the five idle
timers independently match their originals, and the stopped trial has the
accepted normal server restored without private hooks. Player assistance and
the two earned continuations remain explicit limits on this gameplay pass.
See the
[normal finish build](../captures/rpcs3/analysis/20261011-last-array-finish-approach-composition/receipt.json)
and the
[exact-earned finish continuation](../captures/rpcs3/analysis/20261011-last-array-earned-finish-continuation/receipt.json),
which retains the three pickup serials, cleared defenses and saved23/0 counters
while requiring fresh Array72 Ready9-only and then Started before arming the
return trigger. The original pre-defense occurrence is a negative fixture
before admission, and its later replay is the shared duplicate counterexample.
See also the
[finish-trigger finding](../captures/rpcs3/analysis/20261011-last-array-finish-interaction-boundary/finish-trigger-addendum.json),
the
[three-wave review](../captures/rpcs3/analysis/20261011-last-array-three-defense-waves-native/independent-review.json),
the
[terminal review](../captures/rpcs3/analysis/20261011-last-array-terminal-native/independent-review.json),
the
[station clear review](../captures/rpcs3/analysis/20261011-last-array-station-clear-native/independent-review.json)
and the
[Array admission review](../captures/rpcs3/analysis/20261011-last-array-array-native-admission/independent-review.json).
The
[cached connection review](../captures/rpcs3/analysis/20261011-last-array-skywatch-array-connection/independent-source-qualification.json)
joins Skywatch's named exit to Terrestrial Complex72 and nearby resident
spawn704. Its relationship vectors provide bearings; they do not establish
walkable floor or landing support.

World's Grave now has a source-reviewed normal implementation and grounded
zero-owned39107 quest helper, composed onto this accepted Last Array finish
parent. Its Basic cage component remains enabled with zero motion arguments;
the earned channel2 motion commands apply only to the joined DeviceGroup doors.
The private Circle5 F35 sentinel fallback reaches the same typed pickup producer.
Actual primary report1937 now qualifies its selected subject/actor, Target
`9737bf52`, Map5 and serial `193eacea`; it follows Current40, Ready5-only,
Started and the enabled primary F35 publication. The following owned Kranox
terminal is corroborated by the latest live getter and newer retired-zero.
The explicit private primary F35 ingress is now source-reviewed and built,
while private world reporting remains refused. The original checkpoint remains
`keyEarned=false`. Accepted ordered offline replay of all814 original native
inputs reproduces that old snapshot and its receipts, then derives
`keyEarned=true`/`reach-grave` through the corrected handler while preserving3/1
statistics and46 unrelated tables. The two replay-derived route effects require
new delivery; an old ID cannot acknowledge a different command body. The fresh
continuation subsequently earned its native route, actual Ghost interaction,
three defense waves and final revision6433 with19 kills/2 deaths. Once-only
2000XP and owned39107 objective886 credit, Results and settled Orbit are
[independently accepted](../captures/rpcs3/analysis/20261011-worlds-grave-native-completion/independent-review.json).
All49 tables were audited, with36 unrelated tables unchanged and the original
1735 events/1724 receipts preserved. The original-input derivation and travel,
aim, player/super and inactivity assistance remain explicit; this is not an
uninterrupted unaided run. See the
[actual callback review](../captures/rpcs3/analysis/20261011-worlds-grave-native-key-callback/independent-review.json),
[primary ingress composition](../captures/rpcs3/analysis/20261011-worlds-grave-primary-pickup-composition/independent-review.json)
and [ordered replay review](../captures/rpcs3/analysis/20261011-worlds-grave-original-input-replay/independent-review.json),
alongside the
[normal source/build receipt](../captures/rpcs3/analysis/20261011-worlds-grave-normal-finish-composition/receipt.json).

Ishtar Collective provides an independent core sample. One ordinary approach
produced world report13088 with class2863, Target `8c52c41d`, Map10 and the
selected character in both contexts; the complete payload again consumes588
bits plus four zero padding bits. That Target matches installed controller
`80fec241` definition+50. The Vex Mind Core notification is visible, while the
original scaffold correctly remains `coreRecovered=false`. The minimal normal
policy child now binds this primary controller to its authenticated world
reporter and releases Campus travel only from a trusted current pickup. A fresh
normal trial then accepted world report1985/serial `3f42b9bc`, stored that serial
and set `coreRecovered=true`; the following primary publication disabled the
loot controller. Ordinary Cliffs travel then reached native Waking224, and
two previously measured resident224 approaches followed by ordinary corridor
movement reached Campus168. The complete player report has Ready21 and
Started, while the mission retains the core serial and projects generation1
Fallen cohorts in `clear_site`. See the
[Campus arrival review](../captures/ps3/analysis/20261011-ishtar-collective-cliffs-campus-native/independent-review.json).
Actual combat then cleared all three required Campus cohorts at generation1,
advancing to `analyze` with8 kills/0 deaths. The emitted Analyze object/filter
and primary player token agree on `6f75442b`. The nearby cage is enabled with
no dynamic motion argument; its exact template also serves both successful
Stranger consoles. This does not establish a missing opening command or
identify the observed blocker. Retail entrance landmarks then led through the
ordinary west doorway to the console bank. A real held Square emitted the
owned `2805` interaction for `6f75442b`, with current F4:20 feedback and
revision1359 confirming `analyzed=true` and defense wave1. No cage state was
changed. All six required generation1 defense quotas then cleared. The final
quota report30664 preceded the enabled return-trigger publication30666; the
first owned `2665` return30669 followed about0.43 seconds after the clear while
the player was already inside the research room. No second Square was used.
The mission completed once, awarded3000 XP to each existing progression3/5
and completion history64, reached Results22/5/0, then returned to Orbit by
ordinary Continue. The final immutable49-table comparison preserves prior
mission history, equipment, talents and quests. Active39134 was absent, so
this run provides no quest-credit evidence. Original player limits and idle
duration were restored, with no active assistance remaining. See the
[completion review](../captures/rpcs3/analysis/20261011-ishtar-collective-completion-native/independent-review.json),
the
[Analyze review](../captures/rpcs3/analysis/20261011-ishtar-collective-analyze-native/independent-review.json)
and the
[Campus clear/access review](../captures/ps3/analysis/20261011-ishtar-collective-campus-clear-analyze-access/independent-review.json).
See the
[native source/body review](../captures/rpcs3/analysis/20261011-ishtar-collective-first-core-pickup-native/independent-review.json)
and [six-leaf policy build](../captures/rpcs3/analysis/20261011-ishtar-collective-pickup-policy-composition/receipt.json),
followed by the
[fresh credited core review](../captures/rpcs3/analysis/20261011-ishtar-collective-first-credited-core-native/independent-review.json).

The Archive now has a source-reviewed normal186 implementation on the accepted
trigger-occurrence parent. Its reconstructed startup is Current24/default,
with declared connections24→160→64→120→0→208; relationship vectors and authored
spawns do not establish standing support. Hall and Vault authority remains
primary, and the five phase-derived interactions retain their exact F4/F33
and player-token relations. The joined Hall DeviceGroup door uses typed
channel2 motion, while cold initialization omits token-only updates without
State. Four fixed actor categories have zero dynamic demand; the remaining
finite defense groups and door endpoint polarity are explicit reconstructions.
Normal186 registration, destination metrics, formatting, pinned staticcheck
and the coherent server build pass with the full parent unchanged. Fresh normal
Director launch then reported Current24/state0, followed by complete Ready3-only
and Started player batches. The named Level12 Easy card, first-person arrival
and initial zero-progress state are preserved in the
[native admission review](../captures/rpcs3/analysis/20261011-archive-native-admission/independent-review.json).
The first normal route reached Current160,64 and120 without Hall credit. A later
client/server restart uses ordinary Director launch and creates a new instance
at24: normal selection only reuses the same live session's activity, not a stored
route checkpoint. The stopped route11/Current120 row is historical evidence,
and the next run is a normal replay using measured resident floors and original
guards. See the
[setup and naming review](../captures/rpcs3/analysis/20261011-archive-normal2-preparation/independent-release.json).
The normal replay then earned Current24→160→64→120→Hall0 under fresh admission.
Four measured resident-floor relocations passed their original guards; ordinary
crossings supplied the later Current transitions. Ready3-only then Started,
and the later Hall Ready0/Started batch, fully decode with no refusals. The
six-hour inactivity setting is applied and independently read back, with
ClockReady0 and unavailable idle ages retained as limits. See the
[opening-to-Hall review](../captures/rpcs3/analysis/20261011-archive-normal2-opening-hall-native/independent-review.json).
Hall combat and Access now have a
[native partial review](../captures/rpcs3/analysis/20261011-archive-hall-access-vault-native/independent-review.json):
ten actual owned kills clear all seven generation1 groups and the fixed Captain
through its current-life terminal proof. Actual held Square at Access precedes
the owned interaction and ordinary passage to Current208/Ready26/Started.
Vault Deploy then succeeds, followed by a real death, checkpoint retry, Hall
respawn and Vault reentry. The
[independent reentry findings](../captures/rpcs3/analysis/20261011-archive-vault-deploy-respawn-native/independent-findings.json)
separate two issues: the phase3/map26 checkpoint has no named spawn override,
while reentry successfully republishes all six finite generation2 wave demands.
Complete C06 sensing stops before that publication although primary and main
transport continue. The scoped named Vault checkpoint correction now has an
[accepted normal build](../captures/rpcs3/analysis/20261011-archive-vault-checkpoint-spawn-composition/independent-build-review.json).
Its serving override requires the actual Vault scene and earned Ghost deployment;
it does not establish a cure for the separate sensing failure. The
[exact earned continuation](../captures/rpcs3/analysis/20261011-archive-earned-vault-continuation/independent-review.json)
preserves the original5058 snapshot and admits a fresh named Vault scene through
normal Current208, Ready26-only and Started gates. Earned Hall,
Access and Deploy credit is preserved. Fresh named admission now has an
[accepted first-wave partial](../captures/rpcs3/analysis/20261011-archive-fresh-vault-wave1-native/independent-review.json):
Current208/load0 precedes Ready26-only, Started and all six generation1 demands.
Six separately decoded owned kills and six quota terminals advance the preserved
snapshot to repair-1 with16 kills/2 deaths and no award. This establishes fresh
sensing recovery. The subsequent
[actual retry review](../captures/rpcs3/analysis/20261011-archive-repair1-controlled-vault-retry-native/independent-review.json)
closes Repair1 and two natural checkpoint retries: normal Initial and Playing
publications both name Vault208/spawn1f90ea43, preserve earned Hall/access/deploy,
first-wave and repair progress, and republish all nine remaining generation1
cohorts. Fresh sensing and a separately decoded owned kill follow. These personal
checkpoint reloads retain Ready and Started, rather than repeating the initial
Ready-only gate. The original baseline restoration belongs to the old owner;
the separate baseline read and planned west step occurred after the first
respawn. The [second-wave and Repair2 review](../captures/rpcs3/analysis/20261011-archive-wave2-repair2-native/independent-review.json)
then accepts twelve owned kills, nine quota terminals and the actual Repair2
callback, preserving28/4 and both repairs. The
[final defense boundary](../captures/rpcs3/analysis/20261011-archive-final-defense-extract-boundary/independent-review.json)
accepts22 further owned kills, the two fixed Vandals and final servitor terminal,
all four defenses and the immutable50/4 Extract checkpoint. The mixed final
squad's fulfilled[0,1,1] demand does not establish its fixed servitor's death;
that requires the separate owned terminal and newer retired-zero getter.
Extract's enabled F4:34, F33:38 and selected-player token agree on8d15fbde,
but three actual holds produce no2805. Primary polls, later S05 and local
movement continue while C06/C12 feedback stops after the final kill. The cause
remains unassigned. An
[exact Extract-only continuation](../captures/rpcs3/analysis/20261011-archive-earned-extract-continuation/independent-review.json)
preserves revision11537 and all earned combat/repairs. Fresh admission then
earns the [actual Extract callback](../captures/rpcs3/analysis/20261011-archive-extract-pending-completion-native/receipt.json)
and completed50/4 state. Its pending completion exposes a concrete policy Kind
mismatch: the registered/runtime kind is `the-archive`, while its XP3000 row
said `archive`. The [accepted normal correction](../captures/rpcs3/analysis/20261011-archive-reward-kind-completion-composition/independent-build-review.json)
changes that Kind and reasserts saved pre-drain statistics through the normal
owned publisher after resource admission. A failed statistics write retains
the exact pending command without an award; retry preserves its original time
and once-only XP/history. All eleven completing registered Story reward kinds
match; Exclusion Zone's dormant policy belongs to a non-completing legacy Mars
catalog. Exact pending recovery now preserves the original completion ID/time,
retires the effect once and records XP3000/history67 with saved50/10/4 statistics
at postgame revision11589. The
[native publication-order findings](../captures/rpcs3/analysis/20261011-archive-pending-award-presentation-native/independent-presentation-order-findings.json)
decode Results before Ready-only277 and Started310; later cold startup replaces
it with Initial/Ready/Playing, and the visible client remains first-person.
A [normal leased reconnect regression](../captures/rpcs3/analysis/20261011-completed-player-readmission-composition/receipt.json)
also reproduces a final Playing overwrite after Results on the retained core.
The normal correction fences destination startup for completed player
readmission, while unfinished admission and failed-write retry still pass.
[presentation-only release](../captures/rpcs3/analysis/20261011-archive-earned-results-presentation/independent-review.json)
uses the immutable once-awarded snapshot, fresh native readiness and the
existing completed-status/Results writers without another game event or award.
The [final independent native review](../captures/rpcs3/analysis/20261011-archive-completion-native/independent-review.json)
accepts actual Current208/load0, Ready26-only then Started, selected-character
Activated completion status, displayed Results50/10/4 and ordinary Continue to
settled Orbit40/300. The original completion ID/time, one XP3000/history67 award,
postgame revision11589 and all game/investment history remain exact. Assistance
and earned continuations are explicit; no uninterrupted unaided route or
Archival Files quest/item reward parity is claimed.
See the
[source review](../captures/ps3/analysis/20261011-archive-policy/independent-source-review.json)
and [normal composition review](../captures/rpcs3/analysis/20261011-archive-normal-occurrence-composition/independent-review.json).

Fist of Crota now has a source-reviewed normal204 implementation on the Archive
parent. All22 declared scene constructors and the authenticated
C03→heartbeat→Current16→Ready-only2→Started path pass. The startup, finite
cohort grouping, sword response and Sardon add thresholds retain their explicit
reconstruction limits. Sardon completion requires the exact current-life owned
terminal proof. Required objects have no qualified door motion command; the
implementation adds none. Destination is the existing `cosmodrome` value while
the installed catalog PackageName remains `cosmo`. The normal-only4000XP policy
uses the historical guide fallback; it adds no item or unowned quest credit.
Source, semantic controls, formatting, pinned staticcheck and the server build
are closed in the
[normal composition review](../captures/rpcs3/analysis/20261011-fist-of-crota-normal-composition/independent-review.json).
The fresh ordinary204 Director selector and primary Current16/state0 then
preceded complete Ready2-only and Started batches. The Level10 Easy card,
playable Blast and zero personal kill/death state close only the
[native admission boundary](../captures/rpcs3/analysis/20261011-fist-of-crota-native-admission/independent-review.json).
The cached next connection16→152 is source-name42→41/map19, with three associated
direction points and resident16 player candidates. These establish bearings,
not floors or activation planes. Ordinary travel then earned Current152,
Ready19-only and Started without a hop. Three real rifle attacks cleared the
generation1 ritual cohort. Disclosed positive Blade BODY preconditioning was
followed by a real Super attack, owned terminal and newer retired-zero in the
same admitted lifetime. Native Square then picked up the sword, and an actual
R1 swing is visible; no sword kill is claimed.
See the
[bounded connection proof](../captures/ps3/analysis/20261011-fist-of-crota-blast-refinery-source/receipt.json),
[Refinery admission](../captures/rpcs3/analysis/20261011-fist-of-crota-native-refinery/independent-review.json)
and [ritual/Blade/sword partial](../captures/rpcs3/analysis/20261011-fist-of-crota-ritual-blade-native/independent-review.json).
Ordinary tunnel travel later reported Current120 and a complete selected
Ready15/Started player batch. This closes only the
[Grottos admission](../captures/rpcs3/analysis/20261011-fist-of-crota-native-grottos/independent-admission.json);
the preceding resident152 relocation retained its height-settle refusal.
Sardon and the full assisted mission end state now have an
[accepted native completion review](../captures/rpcs3/analysis/20261011-fist-of-crota-native-completion/independent-review.json).
Disclosed strictly positive BODY assistance precedes actual rifle input; the
owned Sardon terminal lies between the latest nonretired observation and newer
retired-zero. Results, normal departure and settled Orbit are independently
checked. The immutable final database preserves all old mission instances and
awards, adds exactly one4000XP/history118 receipt and has no pending effects,
item reward or unowned quest credit. Player baseline restoration uses the
supported helper's internal exact four-word readback; separate independent
player verification is not claimed. All five inactivity words have a separate
readback after restoration. Dark Burden expiry and jump behavior remain
unvalidated; completion does not establish every reconstructed retail behavior.

The next coherent normal parent also closes a current-world capability scope
defect. `WorldSceneRole` previously returned Role2 from a source binding before
checking that the core selected this mission and its exact world catalog. The
unchanged foreign-selection negative exposed that defect. Both source-owner
and incident-reporter paths now require selected mission/catalog consistency;
valid169 authenticated world projection remains positive. The registered184
expectation in Restoration was a separate stale test assertion. The same parent
includes the accepted Cayde earned-climb F32:21 checkpoint HUD projection,
without changing trigger dependencies or credit. See the
[shared source review](../captures/rpcs3/analysis/20261011-world-scene-selection-cayde-checkpoint-composition/independent-source-review.json)
and [coherent build review](../captures/rpcs3/analysis/20261011-world-scene-selection-checkpoint-composition/independent-review.json).
All peer source bytes and input authentication, ownership, epoch and readiness
fences remain intact. Separate173 and238 exact-earned continuation children use
this normal parent; their native milestones remain separate validation work.

Cayde's Stash reached earned completion and Results, then its automatic exit
exposed two separate handoff gaps. Successful C0e retired the selected core;
the following native C24 acknowledgement of the final membership revision was
incorrectly refused. The source-reviewed departure receipt accepts only that
successful leave's acknowledgement under unchanged owner, selection, generation
and token. It cannot restore admission or accept gameplay. The subsequent
automatic main selection requests installed node226 Hangar Stakes, category
`833234ad` and activity `0f0a84cb`. Its exact resource registration and owned
single-film lifecycle now pass focused source/admission/retirement checks, and
the coherent normal format, pinned staticcheck and server build pass. Activation
waits for normal scene-ready reconciliation after committed Started. The initial
load/default spawn and single-film lifetime ordinals remain native candidates;
the adapter emits no completion or award and forces no next destination.
Completed Cayde rewards remain once-only. The
[restored Results departure](../captures/ps3/analysis/20261011-cayde-stash-completed-exit-continuation/native-results-to-orbit/independent-review.json)
now reaches settled Orbit with the original two awards unchanged; that trial
does not request Hangar. The
[completed-status source finding](../captures/rpcs3/analysis/20261011-cayde-completed-successor-presentation-source/findings.json)
identifies the normal selected activity's Activated edge as a separate
whole-write resource publication omitted by Results-only restoration. A scoped
private restoration presents that already-earned status without replaying
completion, quest or reward events. The
[final native successor review](../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/independent-review.json)
now closes that path: normal Continue requests226, its owned movie reports
Started then Retired, the terminal lifetime releases it and the client reaches
Orbit. The all49-table audit preserves original events, other earned instances,
two awards, quest/history/items and XP. Observer, cinematic and transport
bookkeeping changes are recorded. The two fixes address separate boundaries: post-leave membership
acknowledgement and the omitted completed-status presentation. No forced
selection or repeated combat, completion or credit was required; Hangar does
not count as another completed campaign mission. See the
[departure source review](../captures/rpcs3/analysis/20261011-selected-account-departure-acknowledgement/independent-source-review.json)
and [actual failed-exit chronology](../captures/ps3/analysis/20261011-cayde-stash-native-completion/results-successor-failed-exit-chronology.json),
alongside the [Hangar source review](../captures/ps3/analysis/20261011-hangar-stakes-cinematic-source/independent-source-review.json)
and [normal composition](../captures/rpcs3/analysis/20261011-cayde-results-hangar-normal-composition/receipt.json).

Siege of the Warmind now has an accepted ordinary206 implementation on the
Archive checkpoint parent. Alias207 remains excluded. All22 cold constructors,
authenticated Current56/Ready7-only then Started, finite objective ordering,
six typed device projections and whole-write failure/retry behavior pass their
focused checks. Four Thrall demand vectors now match the installed two-category
widths; their amounts and portal grouping remain explicit reconstructions.
Repeated Watchers use owned cohort quotas. Unique Might completion requires the
current-life owned terminal and a newer retired-zero observation. Startup56 is
Steppes, an extra approach before Mothyards48 and the guide's Shore route;
startup/default placement, door polarity and Omnigul retreat threshold remain
native boundaries. The normal4000XP policy is a historical Level25 fallback,
distinct from installed MissionLevel12, and grants no item or unowned quest.
See the [finite source review](../captures/rpcs3/analysis/20261011-siege-warmind-normal-composition/independent-source-review.json)
and [coherent normal build](../captures/rpcs3/analysis/20261011-siege-warmind-normal-composition/independent-build-review.json).
The [stopped installation release](../captures/rpcs3/analysis/20261011-siege-warmind-normal-preparation/independent-release.json)
checks exact binary/source/launcher pins and the byte-equal49-table accepted204
clone. The [fresh native admission](../captures/rpcs3/analysis/20261011-siege-warmind-native-admission/independent-review.json)
now confirms primary/world Current56/load0, full Ready7-only and Started.
The [public travel review](../captures/rpcs3/analysis/20261011-siege-warmind-native-admission/independent-shore-review.json)
also confirms primary Current48/state3 then Current88/state2. Those transitions
retain Ready and Started together; they do not repeat the opening Ready-only
cycle. An [actual input cycle and applied inactivity extension](../captures/rpcs3/analysis/20261011-siege-warmind-native-assists/independent-review.json)
are checked separately. Their final restoration is included in the accepted
completion review below; `ClockReady0` leaves input ages unavailable.

The [cached Shore-to-bunker relation](../captures/ps3/analysis/20261011-siege-shore-bunker-source-connection/receipt.json)
joins source group `8d1b5700` to map18/Current144 through the exact four-row named
relation array. Its geometry points supply bearings, not floors. The matching
authored resident Shore spawn row944 passes one
[guarded native settling diagnostic](../captures/rpcs3/analysis/20261011-siege-shore-row944-native/independent-review.json)
at its exact position with unchanged ownership and stationary camera4 physics.
Ordinary descent now earns [Bunker144 admission](../captures/rpcs3/analysis/20261011-siege-warmind-native-admission/independent-bunker-review.json).
The Current report omits its optional state; the complete player batch has
Ready and Started at ordinal18, without a new Ready-only or load0 claim.
The [owned approach and gate passage](../captures/rpcs3/analysis/20261011-siege-bunker-gate-native/independent-review.json)
binds actual2665 to F29:12/serial1143466275 and dispatcher revision17. Its
outgoing effect disables the trigger and advances only the joined door's
channel2 motion to target1/revision2. The visible open diamond aperture and
ordinary1.2s forward passage corroborate that physical endpoint. A further
ordinary tunnel earns [Vault136 admission](../captures/rpcs3/analysis/20261011-siege-vault-admission-native/independent-review.json):
primary Current136/state2 precedes complete Ready+Started ordinal17. Later
unsupported optional Current tails are excluded, with no new Ready-only/load0
claim. The retained raw hall F1 simple values2/3/4 and allocated member lists
do not independently establish per-member life or kill credit.

The [assisted native completion review](../captures/rpcs3/analysis/20261011-siege-warmind-native-completion/independent-review.json)
now closes actual hall/control, console approach, Omnigul retreat, all three
waves, Might, Results and Orbit. The later safe window retains all30 current
cohort retirements and31 owned kills across the third death and final waves;
quota totals are kept separate from personal credit. Might's positive BODY
preconditioning leaves a live generation1 getter before the real four-second
rifle burst, an owned terminal inside that input interval, then a newer
generation1 retired-zero getter. Its later generation2 getter earns no credit.
Nine positive enemy BODY journals, player scaling/refresh, Striker refills and
the six-hour inactivity extension are disclosed. Omnigul's assisted threshold
crossing is a retreat before another attack, not a kill.

Actual Results show60 kills/11 precision/3 deaths; ordinary Continue reaches
Orbit. The immutable49-table audit preserves all six prior instances and78
awards and adds exactly one4000XP/history108 receipt, with no item or quest
provisioning and no pending command. Player limits return to65/65/85/85; the
five inactivity words are independently restored after the Orbit transition.
Helpers are closed and the healthy session remains in Orbit. This validates
the reconstructed mission under disclosed assistance; exact retail population,
reward amount and unowned quest parity remain outside the claim.

The Dreadnaught now has an
[accepted normal272 composition](../captures/rpcs3/analysis/20261011-the-dreadnaught-normal-composition/independent-build-review.json)
on this Siege parent:20 owner rows and three central fixture rows, with48 unique
positive fixture cases and two meaningful controls. Authentic leased startup
tests exercise cinematic129, native-style Ready-only/Started, movie retirement
and the new playable128 admission before landing populations. Installed source
and checks ground the three shield-core joins and exact F22 channel0 consumer;
finite amounts, startup/default placement and motion polarity remain explicit
reconstructions or native boundaries. The
[stopped setup release](../captures/ps3/analysis/20261011-the-dreadnaught-starting-setup/independent-release.json)
preserves the accepted238 database except seven legitimate zero-only quest
setup tables and admits the exact owned38916 objective672. Existing history936
value3 is a starting fact, not new completion. The
[native intro/landing partial](../captures/ps3/analysis/20261011-the-dreadnaught-source/native-intro-and-landing/independent-review.json)
accepts natural movie retirement and fresh128 arrival; its landing batch retains
Ready and Started together. Later shield-core combat, mission credit and exit
remain pending. No inferred XP or item reward was added for272.

Sword of Crota now has an [accepted ordinary175 composition](../captures/rpcs3/analysis/20261011-sword-crota-normal-composition/independent-build-review.json)
on the canonical Archive completion parent. Its exact16 mission/helper code
rows and two source fixtures preserve13 declared scenes, distinct public
Banuk/private relic scopes and three distinct Prince terminals. The
[RecoveryOnly carry declaration](../captures/rpcs3/analysis/20261011-authored-carry-recovery-only/independent-source-review.json)
requires one declared primary F4 pickup and forbids holder/deposit declarations;
its false default and existing recovery ingress/whole-write fences remain
unchanged. The normal `dd37b121` activity has an explicit XP2000-only historical
guide fallback, separate from heroic176 and with no inferred item reward.
Central actual-launch/DB award tests verify once-only XP/history and Continue;
reverting only that XP row reaches the normal DB path and fails the expected
progression. Registered destination metrics retain Moon.

The [native175 final review](../captures/rpcs3/analysis/20261012-sword-crota-native-completion/independent-review.json)
accepts assisted core completion: actual Banuk, private intro, selected-parent
Sword pickup and three distinct current-generation Prince terminals followed
by newer retired BODY0. First Prince uses the claimed Sword; the later two
follow actual player Striker input after a guarded refill. Results13/0/1 and
one2000XP mission receipt plus a separate owned39081/selector859 credit are
verified. The quest was absent in the original173 baseline and received a
reviewed zero-value setup before this trial. All49 tables/schema and the four
prior instances/events/receipts/six awards match the frozen comparison.

Ordinary Continue remains unvalidated. The idle threshold contraction at
1791786302.081 precedes C20 at6302.238, C0e at6302.269 and complete Current−1
at6302.270; the client displays “Still There?” before its dismissed healthy
Orbit40/light284. Player limits65/65/85/85 are restored with independent
readback and no assist writer remains. ClockReady0 supplies no age safety:
future teardown must stop the game before threshold contraction, or preserve
guarded restoration refusal afterward. This exit limitation remains explicit
in the acceptance ledger; no175 replay is required.
