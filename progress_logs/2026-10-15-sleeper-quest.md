# Sleeper Simulant quest implementation — 2026-10-15

## Scope and plan

Implement the complete PS3 1.24 acquisition chain, including its unmarked relic
steps, rather than only the final journal quest. Preserve existing quest,
inventory, receipt, and mission abstractions.

- [ ] Qualify relic drops and Gunsmith turn-ins from installed definitions.
- [ ] Implement The First Firewall and its Curious Transceiver reward.
- [ ] Implement the four native transceiver grids and submission operations.
- [ ] Implement Shadow Call, including its deadline, failure/retry, and core.
- [ ] Implement core component acquisition, repair operations, and turn-in.
- [ ] Implement patrol Warsat events and destination-specific participation credit.
- [ ] Connect the next-reset Gunsmith offer, special S.A.B.E.R. frame, and weapon.
- [ ] Test ownership, replay, incorrect codes, missing components, and failures.
- [ ] Validate the native UI, timed mission, Warsats, and final reward in RPCS3.

## Initial findings

Retail references:

- <https://www.destinypedia.com/Sleeper_Simulant>
- <https://www.destinygamewiki.com/wiki/IKELOS_Fusion_Core>
- <https://www.bungie.net/en/Forums/Post/160598978>

The introductory DVALIN relics are random PvE drops, not a prescribed series of
strike completions. Guides differ in how narrowly they describe eligible enemy
ranks; the exact drop filter and probability still require qualification. Four
relic turn-ins precede The First Firewall. The final strike is the specific
Sleeper version of Fallen S.A.B.E.R. Patrol Warsat component credit must be
kept separate from that strike's opening Warsat encounter.

Existing code already credits the exact S.A.B.E.R. quest activity
`0x31a01db8` to raw quest kind 39031 and advances to 39032. Banshee's existing
sale consumes frame kind 37374 and grants weapon kind 37842. This does not
prove that the frame is currently granted or that the preceding material flow
exists. The final public manifest's name for 39031 is misleading; the installed
objective/Director join takes precedence.

Installed item identities:

| Item | Raw kind(s) | Native grid indices |
| --- | --- | --- |
| DVALIN inventory relics | 37353, 37355, 37357, 37359 | none |
| DVALIN corresponding auxiliary items | 37354, 37356, 37358, 37360 | none |
| Transceiver code stages | 37361–37364 | 899–902 |
| Broadcasting transceiver | 37365 | none |
| IKELOS Fusion Core | 37366 | 903 |
| Core repair components | 37367–37371 | none |
| Reassembled core representations | 37372–37373 | none |
| Sleeper weapon frame | 37374 | none |

The current grid tags are `80a63372` through `80a63376`. An older local table
instead pointed to `80a62c07` through `80a62c0b`; those references are invalid
for the current view and were rejected before use. The current table matches
the SHA256 recorded in `v2/internal/investment/talent_grids.json`.
Current grids and associated item definitions were extracted from the declared
investment0131 patch1–4 view on a3950x, with compressed-block verification. Working extracts
remain ignored pending a compact durable source contract. The recovered final
public manifest supplies UI node coordinates; its node indices are not ordered
left to right. Server code currently supports only qualified subclass upgrades,
so accepting relic operations requires an explicit extension.

No Sleeper gameplay pass has been claimed. epyc2 remains unavailable for GPU
work. Preserve the prior fireteam trial's unrelated uncommitted changes.

## Relic talent implementation

`tools/package_relic_talent_policies.py` checks the exact talent-table and grid
hashes, joins public UI coordinates to native node indices, and checks mutual
exclusion against the native set hashes. It exports source predicates and a
limited runtime policy for the five inspected Sleeper grids. Evidence lives in
`v2/testdata/research/ps3/analysis/20261015-sleeper/relic-grids.json`.

All four solutions decoded from the selected nodes' passive perks match the
published codes in a separate one-off comparison. The native solutions are:

- Grid899: nodes11,7,8,13,2,6,1,17,16.
- Grid900: nodes11,7,8,13,2,6,9,16.
- Grid901: nodes11,7,0,5,10,6,1,12,19,18.
- Grid902: nodes11,7,8,5,10,6,9,16.

Submission is node4 for all four stages. Each source activation record names
the next inventory kind. Core reactivation is node2, yielding37372; its five
other nodes require character-history flags5094–5098. These are earned history,
not a check of level or an invented item-XP requirement. Their event producers
remain to be implemented.

Read-only Ghidra analysis of `00c54a24` and normalized `00c5d0ac` confirms that
activation requires every expression in the `808016e4` prerequisite array.
The normalized inspection discards its register-save-trampoline edits and does
not patch the ELF. Ordinary unnormalized decompilation of `00c5d0ac` stopped at
that trampoline and was not used as behavioral evidence.

The DB uses its existing character lock, native talent request identity, item
allocator, grant/reference rebuilding and receipt table. Wrong submissions
remain rejected on replay even after the puzzle is corrected. Successful
submission retires the precise owned source and grants a fresh successor in
one transaction. BAP publishes retirement and current inventory together.

Focused investment, DB and BAP tests passed on a3950x, including all four code
stages, changing a correct choice to a wrong one, correcting it, rejected and
successful request retries, core repair history, and existing subclass upgrade
and Sleeper strike-credit behavior. The server binary built successfully.
Native UI acceptance and the remaining gameplay chain are still pending.

## Native transceiver acceptance and mission extraction

The isolated a7950x trial used a prepared stage-one transceiver, not a claimed
playthrough of its prerequisites. Native controller input selected the first
code, corrected a wrong digit with the UI's Swap operation, and submitted it.
The original37361 identity retired and one37362 successor appeared, with the
native item notification. This qualifies stage-one UI acceptance; all four
codes and core repair remain covered separately by behavioral DB tests.

Swap sends generated token0322, whereas initial selection uses0321. The shared
handler now distinguishes their semantics and acknowledges the matching token.
A switch cannot submit/transform an item. Safe request payloads and their
qualification are recorded in
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-transceiver-inputs.json`.
The current objective catalog also includes the eleven installed relic rows;
Broadcasting's incomplete flag3540 is required by the Shadow Call Director node.

Both mission scenarios were extracted from verified registered package blocks:
First Firewall80cb8281/node260/activity3bf1dac0 and Shadow Call80cb8483/node240/
activitydd6fb356. Their typed dependency exports resolve at the current graph
traversal depth; that is not a claim that every referenced resource is decoded.
First Firewall's core registryc2348fd9 declares the four fixed Knight waves
with9/8/10/8 actors and boss sq_minions_e0. Shadow Call's45b25feb declares the
spire floor triggers, chest object and wizard populations. Activation policies,
retries, timer behavior and completion rewards still require implementation.

Read-only normalized Ghidra inspection of0021f284 confirms the AI initializer's
+10/+14 hashes fall back to the base AI interface+4/+8, with +18/+1c inheriting
the previous resolved value when empty. This avoids treating a component's own
resource handle as a combat identity. Firewall ordinary Hive and Taken Knight
interfaces supply cfff7271/40a14fb4 and932e9cf2/dcc6145d respectively; Kandorak's
placement overrides the first identity with17d9beff. Shared actor identities
require current-generation death evidence, not attribution by kill name alone.

The Sleeper emulator and its server were stopped after the native puzzle check.
Bulk screenshots and working package exports remain ignored. No complete
Sleeper quest or mission gameplay pass is claimed.

## Continued implementation: mission policy and earned inventory decisions

The special S.A.B.E.R.2094613315 credit now grants exactly one37374 frame in
its existing automatic39031→39032 transaction. A backend test exercises the
actual Banshee25/event9/action0/sale244 handoff, consuming that frame and
receiving37842 at native creation level49 (public Attack290). Both completion
and vendor retries retain their original receipts. This is a backend pass,
not a new native S.A.B.E.R./Banshee gameplay pass.

First Firewall now has a registered generated adapter and authored mission
script: bunker approach, terminal approach, source9/8/10/8 Knight formations,
then current-life witnessed Kandorak death. Static tests reject wrong-wave
reports and quantized zero without death, and exercise defense restart. Its
transceiver reward requires earned4803 availability and excludes already-owned
later relics. Shadow Call's core consumes the owned broadcasting37365; Archive
completion while holding37366 grants37367 and history5094. Tests confirm old
completion decisions cannot gain eligibility when the relic is acquired later.

Shadow Call has an initial generated adapter, source chest binding, three-Wizard
final population, and one durable four-minute deadline covering ascent and
combat. The placed chest is native collectible1504, targetb2033053 from component
80cc1edd, rather than a2805 device interaction. A generic authored collectible
binding checks ownership, current controller, target and object-origin position.
The shared objective timer now samples at final wire publication, like existing
object timers. Deadline expiry requests ordinary owned checkpoint recovery;
reconnect does not restart the clock or inherit prior-allocation Wizard kills.
Targeted mission/projection/deadline tests passed before the latest generation
and recovery retry refinements; rerun those before claiming them validated.
Native spawn, population, timer UI and timeout recovery remain unvalidated.
The selected gantry group4fbe0667 comes from source player table80cda349; its
use as Shadow Call's exact retail entry is reconstructed and awaits gameplay.
Ambient population counts/routes are preservation choices, not recovered retail
server script. The final three-Wizard count comes from the retail guide.

DVALIN turn-ins use native vendor25 tuples16/0/240,1/0/241,2/0/242,3/0/243,
completion history334..337, and200 Gunsmith reputation each. Four actual hand-ins
enable4803. Reassembled core37372 uses4/0/245 and338; its receipt records the
next09:00UTC daily reset before5080 enables the existing final-quest offer.
Native-request receipts and permanent hand-in receipts prevent duplicate rep
and consumption, including new request aliases. Targeted backend tests passed
for ownership/retry,800 total rep, all-four gating, and exact reset boundaries.
The native NPC UI/turn-in behavior has not yet been exercised for these additions.

Random DVALIN eligibility is reconstructed as personal PvE enemy kills on Earth,
Moon, Venus and Mars, including patrol/story/strike activities, in order
FR002/FR001/FR004/FR003 with one held at a time. Guides disagree about a
Major-only restriction; no rank meaning is invented for undecoded combat bytes.
A documented1% preservation roll is keyed to the native source lifetime/serial;
this is not a recovered Bungie drop rate. Original EMPTY/award decisions and
canonical source receipts prevent replay/other-service aliases from rolling
again or granting the next relic after a turn-in. The backend test exercised
two actual production draws and the hand-in between them. No native drop pass.

Schedule RE resolved previously source-less3407: installed80a5e214 has monthly
status2/1 transitions and a final permanent status2 at1465290000 (2016-06-07
09:00UTC), with no subsequent disabling row. The modern preservation server
advertises that final availability through the same service schedule mechanism
as raids.435 is the already-qualified Taken King availability schedule.
Compact source rows and hashes are retained in
`v2/testdata/research/ps3/analysis/20261015-sleeper/director-schedule.json`;
Shadow chest/boss/spawn evidence is in adjacent`shadow-call-contract.json`.

Additional references:
- <https://www.gamesradar.com/how-get-sleeper-simulant-destiny/>
- <https://destinygamewiki.com/wiki/The_Sleeper_Stirs>
- <https://www.bungie.net/en/Forums/Post/155779663>
- <https://help.bungie.net/hc/en-us/articles/360049201951-Legacy-Support-for-Destiny-1-Activities>

Still unfinished: native heavy-weapon dismantling/component credit, patrol
Warsat event runtime and planet-specific core credit, comprehensive integration
checks, and native validation of both missions and the complete acquisition flow.

### Integration follow-up and parallel ownership

The first full DB/game/BAP/investment run exposed a previously narrow native
kill-credit replay bug: decoding persisted `Event.Data` through `map[string]any`
rounded 64-bit character identities. The delivery check now decodes the original
evidence as raw JSON into its typed structure. Broadening DVALIN eligibility
also required checking the selected activity against its registered destination
and kind. The ambient connection regression now measures the two relevant
combat decisions relative to the earlier captured traffic, excluding unrelated
relic receipts. The independent native Kranox, ambient connection, and Hive
admission regressions pass, followed by all four complete packages (DB21s,
game20s, BAP108s, investment cached).

First Firewall now blocks a second transceiver after core hand-in flag338, even
before the following reset sets5080.

The initial native dismantle probe did not produce an item request. The owned
client stopped reacting to bounded menu input while PINE still reported running.
A detached read-only RSP sample found PPU8 at00616654 in the previously documented
presentation wait; this does not establish its cause or qualify0194 as dismantle.
The client alone was restarted, preserving the earned transceiver state and DB.

User approved parallel Sol workers. Inventory owns the a7950x Sleeper trial and
relic/vendor/dismantle implementation; mission worker owns First Firewall and
Shadow Call and an isolated a3950x trial; Warsat worker owns patrol event source
reconstruction and runtime, with epyc2 newly authorized for GPU use again. Root
coordinates shared builds, interfaces, regression checks and review. Prepared
quest-stage prerequisites remain explicitly separate from earned gameplay.


## Inventory worker continuation: native dismantle and second code

Native Square Dismantle on the unequipped Gjallarhorn was observed as0192,
not0194: its bit-packed request identifies60000019e757b332/kind34853/count1.
The old server rejected it through the bounty-only path. A subsequent bounded
stick/Circle action returned to orbit, so this observation was not taken from
the earlier graphics-fence stall. The sanitized request and exact owned item
are retained in
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-dismantle-input.json`.
Generated0194 remains unobserved and its semantic is not invented.

The native0192 handler now dispatches exact installed weapon definitions into
a shared transactional dismantle operation. It checks current ownership,
kind/hash/bucket, carried location, unlocked state and stack1. Original source
and request receipts preserve rejection/success across native retries and new
context aliases. Normal salvage and optional Heavy Power Coupling37368/history
5095 participate in the same delete/grant transaction; a dismantle preceding
core acquisition cannot retroactively earn credit. Source-qualified salvage is
versioned `d1-weapon-minimum-salvage-v1`, an explicit minimum with unrecovered
ordinary yields listed in `notes/account-inventory.md` and
`notes/investment-policy.md`, not a full retail-economy parity claim.

A common component helper now awards exact37367..37371/5094..5098 pairs only
while original37366 is owned. Archive uses the same helper. The patrol Warsat
DB API accepts only its exact owned planet patrol and a canonical event ID;
it retains an empty decision when ineligible. A frozen terminal clock and the
core's creation clock also prevent a delayed first DB retry from observing a
later-acquired core. BAP remains responsible for successful event/participant
qualification; this DB API does not authorize a strike Warsat as patrol credit.

The second transceiver code was submitted through native UI after its eight
selected nodes were independently checked in the DB:2,6,7,8,9,11,13,16.
The native submission retired37362/key60000021f00091f2, granted37363/key
60000021f00091f3 and displayed its item notification. The run still began with
an explicitly prepared stage-one transceiver, not earned mission prerequisites.
Stages three and four have not yet been submitted natively. Pixel-hover cursor
colors and perspective shifts invalidated constant-duration navigation; one
bounded ring-edge detector fix succeeded and was retained only as ignored trial
tooling. No further mission-gameplay claim follows from these inventory checks.

## Coordinated build handoff, 2026-10-15

The shared build includes the temporary component bucket/FIFO correction, the
retired dismantle identity guard, final vendor retry/reconnect regression,
Warsat publication lifecycle and complete AI objective serialization, and the
mission worker's corrected activity metadata. All four complete packages passed:
DB22.261s, game20.263s, BAP110.425s, investment0.549s, followed by the server build.
The disposable build receipt pins binary SHA256
`f98d516512a022d649c6e649fc4fd0f055348ec3e39c6abf6832e93175cff5a4`
and source-manifest SHA256
`7880733367db2534defec7219c1ba292637fc6eca120ed9a69d0d30f5d5965fa`.
All three native workers received this immutable build. Passing these checks
establishes static integration, not native mission/event completion.

## Mission worker: admission negative control and hardware effective rank

The isolated a3950x mission trial uses RPCN `RPCS3_3c8hMRy3CA`, its own
client/server containers and the consistent inventory-worker backup. Its
level40/Light300 Titan has prepared native history1077/runtime4803 (four DVALIN
hand-ins); this is a disclosed prerequisite fixture. Only its existing prepared
relic was removed. No First Firewall/Shadow Call mission progress was injected.
The signed RPCN numeric identity was rebound in this private DB. The original
fixture's malformed native item creation levels remain disclosed separately:
its native Gjallarhorn Attack700 is not evidence of correctly projected gear.

Build `f98d516512a022d649c6e649fc4fd0f055348ec3e39c6abf6832e93175cff5a4`
(MissionLevel41) is a native admission negative control. With both LLVM
recompilers, the custom PINE/GDB emulator and the existing signed-manifest ELF
([patch manifest](patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json)),
First Firewall appears as Level41 Quest/recommended Light260/Impossible.
Selecting it reports “Players are not high enough level to play this activity”
and leaves Launch red. No world admission or gameplay assist followed.

An independent native-descriptor reader compared world child30d274d2,
808017fd.root3/80801855.fields0..3 across the tracked hardware captures.
All50 distinct full tuples distinguish fractional ordinary level from a second
rank: for example level40/Light260.56 sends rank46, level40/Light335 sends53.5;
level18.645/Light98.587 sends19.6. Every tuple fits max(fractional ordinary
level, integerLight/5 through200; 20+integerLight/10 above200). Truncation of
captured nonnegative Light fits the samples. Exact source rounding and the
200/201 crossover consumer remain unqualified; the boundary is explicitly a
reconstruction rather than a captured case. Twelve independent raw-bit samples,
source/frame/context and child hashes are retained in
`v2/testdata/research/ps3/analysis/20261015-sleeper/character-effective-rank.json`.
The trial's actual outgoing world record instead sent40/40/40/300.

The shared projection now separates these values in initial selected-world
metadata, character roster and sparse XP updates. Equipment changes reload the
current character and call the same metadata helper, avoiding a reconnect-only
fix. Tests preserve the existing native sparse low-Light XP body, compare raw
hardware rank bits, cover the reconstructed199/200/201 boundary and fractional
level maximum, and ensure an XP update cannot regress a Light-derived rank.
Static integration and the native positive comparison are still pending at this
entry. The same stopped trial DB is retained without gear/progression changes.

## Inventory worker: native heavy repair and reactivation

The sealed160500 binary accepted native Square dismantle of the original
unequipped Gjallarhorn. The weapon disappeared and ordinary minimum salvage
was1WeaponPart plus2ExoticShards: its independently backed-up grid303,
progression216 and13000XP exceed the source-qualified12636 threshold.
Heavy Power Coupling37368 was awarded in the same mutation, using installed
temporary bucket2422292810/native slot209. The native Heavy repair node4
then became selectable, turned blue and persisted across a client restart.
Before any fixture history, Earth remained red and Reactivate was absent.
The baseline weapon's native Attack700 remains a malformed fixture value;
this check establishes the action/reward path, not gear-value fidelity.

A consistent native-heavy-earned.sqlite backup preserves that boundary. The
subsequent isolated UI branch explicitly prepared only Archive/Earth/Moon/Mars
histories5094/5096/5097/5098, preserving the actually earned Heavy history5095
and selected node4. Native selections1,0,5,3 then enabled Reactivate2. Native
submission retired original37366/key60000021f00091f4 and granted37372/key
60000021f00091fc with the Reassembled IKELOS Fusion Core notification. The
sanitized requests and preparation limits are retained in
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-core-reactivation.json`.
This does not count as Archive or patrol Warsat gameplay. Four DVALIN items
were also explicitly granted for the next isolated Gunsmith UI checks.

## Inventory worker: native relic/core vendor hand-in

A deterministic Tower launch and qualified Rahool hop preceded one Luna
fast/low visual approach to the Gunsmith. Banshee-44 and Square Approach
were visibly confirmed. The measured safe floor and view are retained in
`tools/input_examples/routes/tower_gunsmith.json`; the survey instructions are
in its sibling Markdown route. Native Square opened Dark Age Relics.
Cross required a three-second hold; shorter taps did not submit a request.

Native0388 accepted all four prepared DVALIN items through installed25/1/0/241,
25/2/0/242,25/3/0/243 and25/16/0/240, visibly awarding200 Gunsmith reputation
each. Histories334..337 and4803 persisted. The core used25/4/0/245;37372
was retired,338 set, and its original receipt recorded claimed time
1792082636723 with next-reset availability1792141200000. After all dialogs,
the ordinary Gunsmith inventory displayed no Sleeper quest offer; scalar793
/source72 stayed0 and5080/source1221 was absent. The five inputs were gone.
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-relic-turn-ins.json`
retains sanitized requests, original receipts and preparation limits.

A consistent native-vendor-returned.sqlite backup preserves the actual hand-in
and future deadline. The authorized next isolated branch then changed only
that receipt's clocks to claimed1792054799000/available1792054800000, matching
the preceding daily-reset boundary. This is an explicitly prepared reset-clock
fixture, not an observed overnight wait. The owned client/server were stopped
and the effective-rank corrected sealed162526 binary deployed, SHA256
49eb5593ffc29319e9b51eb4da61bdf388526f5b9991c359d231991e87ef784a.

Before-reset raw-history clarification: independently decoding the preserved
base64 native_history vector shows source slot1221/runtime5080 is1, not0.
It is unearned because the required value is3; no legacy true override was
present. The earlier wording “absent” referred to earned availability, not an
absent/zero raw entry. After the reset-clock fixture and reconnect it is3.
Independent Gunsmith progression readback is slot27=[800,800,800] after four
turn-ins; the pre-hand-in backup had no stored slot27 row.

## Inventory worker: native reset offer and final reward

After the disclosed reset-clock fixture, reconnect reconciled5080/source1221
to3 while scalar793/source72 stayed0. A fresh guarded Gunsmith route replay
passed. Banshee displayed The Sleeper Stirs New Quest; native Accept Quest
25/35/0/-1 granted39031/key60000021f00091fd, set scalar793 to100 and displayed
New Step. A consistent native-reset-accepted.sqlite backup preserves this.

The separately authorized final UI fixture replaced only that active39031
with39032/key60000021f00091fe and frame37374/key60000021f00091ff. It did not
write a strike terminal, kill, objective counter or gameplay source receipt.
After reconnect, Banshee displayed Quest Complete. The actual reward tooltip
showed Sleeper Simulant290Attack and the frame price1/1. Held Cross submitted
25/9/0/244, retired both prepared inputs and granted exactly one37842/key
60000021f0009200 with stored native creation level49. The native notification
displayed Sleeper Simulant. Scalar793 became-1 and the installed completion
flag1991/source450 became3. Condition-only5978/source1577 stayed baseline1;
no unrecovered setter was invented.

Reopening Banshee in the same session showed ordinary inventory without the
reward. A fresh client restart still displayed the same Sleeper290Attack in
Heavy inventory; the DB contained exactly one unchanged weapon and neither
39032 nor its frame. Consistent native-final-reward-earned.sqlite and
native-final-reward-reconnected.sqlite backups retain these boundaries.
`v2/testdata/research/ps3/analysis/20261015-sleeper/native-reset-and-final-reward.json`
pins the native requests, prepared clocks/inputs, retirement and final state.
This is actual final vendor acceptance from a prepared stage, not uninterrupted
quest-chain or S.A.B.E.R. gameplay proof. Static production frame credit and
wrong/missing material, request-alias and reopened-store tests passed in the
sealed build.

Local disk pressure interrupted one screenshot command before any controller
input. All existing trial PNGs were archived to the owned a795 trial; SHA256
comparison preceded deletion of redundant local copies, freeing about102MB.
Compact tracked JSON and local scripts/traces remained. Only the owned client
was restarted for the final reconnect. The optional last branch restores the
preserved native second-code snapshot for a bounded codes3/4 attempt.

## Inventory worker: all four native codes and closure

The bounded continuation restored code2-native-earned.sqlite with the actual
second-code successor37363/key60000021f00091f3. A ring detector that handles
both large and hover cursors completed the remaining inputs. Each native
selection was followed by an independent DB check of the exact accumulated
node set; any mismatch would have stopped before submission. Code3 selected
[0,1,5,6,7,10,11,12,18,19], then retired37363 and granted37364/key
60000021f00091f4. Code4 selected[5,6,7,8,9,10,11,16], then retired37364 and
granted broadcasting37365/key60000021f00091f5. The client returned normally
to orbit. Consistent code3-native-earned.sqlite and code4-native-earned.sqlite
backups retain these boundaries. All four native codes are now accepted.

`v2/testdata/research/ps3/analysis/20261015-sleeper/native-transceiver-inputs.json`
now retains exact stages2/3/4 requests and the earlier stage1 selection/Swap
frames. The exact original first-submit frame was not retained/re-extracted;
its accepted successor and original observation remain the qualification.
No missing packet was fabricated. This original quest began with a prepared
first transceiver. The restored code branch and later prepared core/final
branches are separate DB timelines, despite overlapping runtime key ranges;
no history was stitched together to claim uninterrupted quest-chain gameplay.

Inventory scope now has native acceptance for all codes; ordinary weapon
dismantle with exact retirement, installed minimum salvage and Heavy component;
Heavy repair and reconnect persistence; prepared remaining component repairs
and core reactivation; all four DVALIN hand-ins and800 total Gunsmith rep; core
hand-in and pre-reset offer absence; prepared-clock post-reset offer/acceptance;
and prepared final-stage/frame handoff,290Attack weapon and reconnect once-only
state. Natural DVALIN drops, remaining component gameplay and an uninterrupted
full acquisition chain are not claimed by this lane. Ordinary salvage remains
the named minimum rather than full retail economy parity. A retained temporary
component notice can reappear on later publications/reconnect: no0196 request
was emitted, and quick generic-handler inspection found no qualified expiry
producer. This lifecycle gap is documented without invented semantics or
quest-specific deletion.

Owned inventory trial teardown verified: RPCS3 PID89365 stopped, PINE reports
not running with no process/tracked PID, server container is exited, and the
sole trace follower was stopped. No inventory-trial health/super assistants or
shader markers were enabled. The client container remains available for the
already assigned workers; no new trial was started. Final trial media were
archived to the owned host and every local PNG matched SHA256 before deletion.
The compact JSON artifacts, Gunsmith route validation and git diff --check
passed. No Go source changed after the sealed four-package integration/build
validation; this closing pass adds native evidence and documentation. No commit
or staging was performed.
The unchanged-Go statement above applies to this inventory lane only; other
workers continue their independently owned mission/Warsat source changes and
root coordinates exact-tree integration checks for those changes.


## Mission worker: required triggers and allocation negatives

The known First Firewall route now includes both mandatory owned objective
triggers869be095:29:9 (bunker aperture) and:10 (console), separately from bubble
arrival. The saved route passed in85.07s on the effective-rank build and87.15s
on sealed173533. The first exploratory arrival at the vault had skipped the
bunker objective; its empty room was not encounter progress. A later inactive
return to orbit is retained as a failed trial. Analog travel and supers alone
do not prove native watchdog activity. Subsequent runs use purposeful digital
inputs plus the existing guarded, bounded inactivity helper.

Neither population candidate produced a native combat pass. First, positive
F1 demand with disabled F2 resources left zero native squad members. Second,
F2-enabled/zero-dynamic-demand reached nine generation2 actor getters, but all
were immediately retired/body0/shield0 and the read-only all-unit scan remained
empty, including after ordinary retreat. No hit, lethal report, solved cohort,
mission completion or transceiver reward occurred. The compact receipt is
`captures/rpcs3/analysis/20261015-sleeper-firewall-allocation/negative-receipt.json`.
The second run's consistent earned-trigger SQLite snapshot was preserved;
no progress was injected to create it. Inactivity helper restoration completed
before stopping the owned game/server. This allocation-only run used no
health/super/ammo assistance. Its original prepared level40/Light300 gear
fixture still has malformed native creation levels300/displayed Gjallarhorn
Attack700, a separate disclosed fixture limitation.

Source inspection then established the missing placement dependency. All36
minion/boss squads have no direct placement points or regions, while the same
successful Cayde fixed-actor structure has an explicit direct point. Fourteen
separate source F1 providers spawner00..08/10..14 each own one80801465 region.
Native0020e7b8 reads squad authority+0x50;00247530 resolves that reference and
uses the other squad's placement definition. The Go field is named
PlacementSource, retaining its historical JSON keyUnknown50 and wire position.
Independent provider bytes, package verification and bounded typed/indirect
reference searches are retained in the two first-firewall-placement fixtures.
The original minion-to-provider assignment was not recovered within that
bounded search. Matching numeric suffixes, including C's10..14 split, is an
explicit preservation policy; Kandorak's reused slot00 remains reconstructed.
A primary2015 Qbeezy gameplay frame confirms fighting on the lower circular
arena, but does not establish the boss's initial provider. Native allocation,
real deaths and all rewards remain pending for the placement-source build.

## Mission worker: First Firewall native completion

Sealed180850 server SHA25644ae5cd6212b6399064500f1e1fcf0457afa5f4e4010f6ffcb5cd4ac297e6ee2
completed a fresh First Firewall instance after the ordinary required bunker
and console crossings. External PlacementSource publication produced the
actual nine first-wave Knights, including the installed Hive/Taken mixture.
All four formations then completed at9/17/27/35 total kills. Read-only persisted
native-normalized events independently validate all eight cohorts, current
generation ordered live/retired-zero getters and35 globally unique owned kill
serials. These are group proofs; no individual kill-to-squad alias assignment
is inferred from indistinguishable Knights.

Kandorak appeared with the native nameplate and unit definition80cc19be.
Generation6 damage progressed BODY14→12→11→9→4→0, followed by an owned terminal
and retired getter. Close approaches could be displaced by its stomp between
the distance read and a later Super cast; those casts were not counted as
damage. Sustained actual heavy fire finished the boss. The completion
transaction granted37361/key60000021f00091f3 exactly once, with37 kills and zero
deaths overall. Native Activity Rewards and Mission Summary displayed37/0;
ordinary Triangle hold4s returned the connected client to orbit. The retained
transceiver and sole award remained unchanged after that exit.

Compact proof, results/summary/orbit images, build/client provenance, starting
fixture and assistance limits are retained under
`captures/rpcs3/analysis/20261015-sleeper-firewall-completion/`.
`tools/input_examples/routes/first_firewall_lower_arena_floor.json` preserves
the shared measured north-ring floor now validated in this mission. One earlier
hop attempt rejected a fresh physics lookup before writing; independent reads
confirmed the original owner/body and unchanged position. A later guarded
attempt passed. No failed or uncertain write was blindly replayed.

This trial used measured travel hops, bounded owned-player vitality, Striker
Super and reserve-ammunition assistance, camera aiming and actual controller
attacks. The bounded inactivity helper restored its original900000ms value.
No enemy health, mission sensor or completion counter was written. Prepared
DVALIN history/level40/Light300 and malformed native creation-level gear remain
disclosed fixture limitations. Native gameplay validates this preservation
implementation, not the unrecovered retail minion/provider assignment or exact
boss-add count. A consistent stopped-source backup was hash-verified on the
owned NAS; all owned helpers, game and server were stopped before switching to
the independent native-code4 Broadcast branch for Shadow Call.

## Mission worker: Shadow Call first timed trial and restart failure

The separate native-code4 branch retained37365/key60000021f00091f5, earned by
the inventory worker's four native codes from a prepared original transceiver.
Only its private RPCN account binding changed for the mission trial; no Shadow
progress was supplied. Sealed180850 admitted Shadow Call at the source gantry.
The deadline began at19:20:17.964UTC, with232s remaining at the first stable
owned-player observation. The lower measured climb hop passed. The upper hop
applied its exact floor but failed immediate camera settling; independent
same-process/player/body reads confirmed its position and settled view before
new actions. It was never replayed. Ordinary movement and Square opened the
source chest, and three native Hallowed Wizards used template80cc1ede.

One real Wizard terminal serial7d80d4e4 was accepted in generation3. The original
deadline remained unchanged through the chest and combat, then expired while
two Wizards remained. The native client displayed The Darkness Consumed You /
Restarting From Last Checkpoint. The server retained the broadcasting item and
granted no core or completion award. The ordinary restart then stalled; this
failed trial is not a Shadow gameplay pass. Owned assistance stopped on the
nonplayable lifetime rather than following a replacement player.

The compact raw checkpoint schema fixture is
`v2/testdata/research/rpcs3/analysis/20261015-sleeper-shadow-checkpoint/native-first-reload.json`.
It preserves the observed C11 unload/load, fresh F12 index5 readiness, C15 reset
and transition phases, release masks and the native death caused by the wipe.
The source named player already resolves to index5, and no stale high-sequence
F12 occurs after arming. A native death following the timeout invokes the shared
checkpoint arm path with another event identity; the active operation could be
replaced and then rearmed by the timeout scheduler. The new adapter regression
is checking that competing-trigger sequence before a production correction.

The captured adapter baseline localized the restart failure: reload inputs alone
passed, while adding the actual owned death from native frame722 replaced the
armed operation (step1→0, serial1→3, sensor epoch1→2). With only
`checkpoint_session.go` changed, the exact same raw fixture passed both cases
in1.482s and retained fresh readiness through C15 Extra4/step6. The correction
coalesces a genuinely armed, still-live checkpoint under its original operation
identity, pinned to the same primary selected core and admission generation.
Bare default state, completed reset, invalidated solo/scene context and replaced
admission still arm a new reset. Focused trigger-order, frozen-publication and
lifecycle boundary tests then passed in2.065s. Native recovery remains pending
at this point in the chronology.

The failed native trial's compact no-award and retained-Broadcast evidence is
`captures/rpcs3/analysis/20261015-sleeper-shadow-checkpoint/failed-receipt.json`.
The stopped-source SQLite backup passed quick_check and NAS SHA256 verification
(e7c55185581aa1575e05bc8900bc344c9d6c24334e5c78fecc7b61cae0084bf6).
Its seven private trace files were copied with independent hash verification
before the next server launch. Only owned client/server processes were stopped;
the active private database still retains the broadcasting item and failed
instance history for the next fresh mission launch.

## Mission worker: Shadow Call recovered native completion

Sealed200429 server SHA256
f6e10c80d9f45d4b897cc6385da79ccb5b52966683c326e675553e4818bbca55
passed the full SQLite Go suite and checkpoint-focused regressions before this
trial. The same private Broadcasting37365 branch launched a fresh Shadow Call.
The first deadline20:15:59.722UTC expired without chest progress or kills.
Its actual forced wipe caused one native owned death. The corrected checkpoint
then returned the same instance in sceneEpoch2, with checkpointRequired=false
and interrupted=false. At20:16:09.598 the new deadline20:20:09.249 had239.651s
remaining. The actual replacement player469467775 differed from original
player1509654528; fresh assists pinned that new lifetime.

Both measured guarded climb hops passed in26.05s. Native Square opened the
source chest at20:17:11.921. Three installed Wizard units80cc1ede appeared,
with distinct owned handles1190887426,352026628 and133923490. Actual heavy fire
produced distinct serials02458e1f/02458e21/02458e22 in authority generation2.
The native F1 getter then reported cleared=true/completedGeneration2 and
consumedByTemplate[3]. The sole completion transaction at20:18:42.871 retained
86.378s of the fresh clock, retired Broadcasting key60000021f00091f5, and granted
IKELOS Fusion Core37366/key60000021f00091f6. No pending reward remained.

Native Activity Rewards showed3 kills and the single deliberate timeout death.
Shadow Call Mission Summary showed6:40; ordinary Triangle hold4s returned
settled connected orbit. The same core and sole award remained afterward.
Compact native events, clock transitions, wire timer samples, results and orbit
images are retained in
`captures/rpcs3/analysis/20261015-sleeper-shadow-completion/`.
The reusable route is `tools/input_examples/routes/shadow_call_spire_climb.json`.
The original code4 prerequisite branch still started from a prepared original
transceiver, and its prepared creation-level300/displayed Attack700 gear is
malformed. This is an independent Shadow branch, not an uninterrupted earned
Firewall-to-Shadow run or a retail gear-balance demonstration.

The trial used bounded fixed100x owned-player vitality/damage refresh, owned
reserve ammunition and guarded camera aiming; there was no Shadow Super assist.
Native reloads, heavy fire, ordinary chest movement and Square drove progression.
All possible camera writes returned applied receipts before expected target
retirement was reconciled; no uncertain write was retried. No enemy health,
mission sensor, progression counter or completion state was written. Both
assistants stopped by SIGINT, followed by the owned emulator, server and trace
follower. A stopped-source consistent SQLite backup passed quick_check and NAS
SHA25678c73c28449eede0f8b1a3b024efc936a677ba5d5d48a8af67bae3d7b48db870.
The230 local bulk PNG copies were independently hash-verified against their
private NAS archive before removal, reclaiming156,643,290 local bytes; compact
tracked evidence remains.

Timer presentation was checked proportionally after completion. Actual S05
frame663 published683d842a:F32idx3 Phase3/running/max2400/remaining2400 at
sampleTick2850. Chest frame815 published elapsed626/remaining1774/sample3476,
retaining the same deadline through combat. The source catalog names that
objective and the common lifetime timer, with no separately named mission race
HUD binding. Existing native descriptors establish the+0x10 shared80800ab3 core,
while presentation fields remain semantically unknown. One bounded read-only
Ghidra descriptor-xref query failed opening the program with ENOSPC before its
script ran; no project changes or retry followed. Numeric race countdown was
not observed in normal HUD or NAV images. The visible MISSION END countdown is
separate evidence. Authoritative timeout/recovery is validated; retail numeric
race HUD parity remains unverified, with no speculative field edits or new run.
