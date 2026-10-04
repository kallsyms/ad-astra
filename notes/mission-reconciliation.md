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

Stat10 is primary-weapon kills and stat11 is their fraction of total kills.
Owned valid kill incidents carrying tag2396 reconcile exactly with the native
Restoration/Dark Within/Warmind totals20/28/27. Restoration Q's visible detailed
summary independently labels this counter. All four story scripts persist this
counter with their existing idempotent combat reports. Other weapon categories
remain unimplemented; an old instance without this counter is not backfilled
from its total kills. See
`progress_logs/2026-09-18-mission-primary-statistics.md`.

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
