# October14 Scattered Pack physical loot producer

The mandatory House of Wolves step39118 was previously reachable but had no
qualified runtime producer. Source objective`89ae48ae`, selector899, target100
is Shiplinks collected on Venus Patrol. It must not be implemented as100 kills.

The bounded pass recovered the generic retail loot mechanism: hardware ordinary
combat incident5133 (`606/1484/1893`, owned attacker) has source serial`23f8fe13`
and character`200000000ef35ec8`. Selected update5136 then allocates two drop
slots with the same source nonce and allocation IDs6/7. Real generated`0259`
requests5346/5354 consume those exact nonces; selected updates5347/5355 clear
the corresponding records. This is an independent generic loot proof involving
other retail items, not a Shiplink capture. A separate Family35 event in the
same transport frame has a different serial and is excluded.

Canonical1.24 ELF`c0961b92…` has provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only normalized native exports qualify selected field10's64-record array,
the allocation counter, nonce copying, local death-position ring, physical
bauble creation and pickup request construction. The20-byte counter leaf at
`00c43b78` returns the previous selected counter and increments it. Request
`80801757` encodes category4bits, source serial32biased, character64 and allocation
ID32biased; the complete generated payload is19bytes including token/padding.
Only category5's observed use is relied on. Nativecategories3/5 can create loot,
but their universal semantic names remain unknown.

The package pass verifies Shiplink kinds`8c35/8c36/8c37`, all sharing gameplay
definition`80a5fe0e` and loot visual61. Its`80ace942` visual identity is a resource
name hash resolved by the native dictionary, not a missing package tag. The
declared012f_4 exports verify without block issues. The exact gameplay boot-root
caller and actual Scattered variant remain bounded uncertainties.

Retained Kell/Archive actor proofs close ordinary Vandal combatant`f0b819f4`
through the actual entity/component/AI-interface provider. Venus public state
uses the same normal entity`80ff58cb`. Unknown Vandal overrides and Wanted/chest
branches remain unsupported. Year2 quest guides specify Venus Patrol Vandals;
June2015 Prima's older GoneToGround guide gives4Shiplinks/drop, independently
corroborated by an October1,2015 player report after TTK. No broader old-drop
eligibility is inferred from the old guide.

Root approved a deterministic qualifying Vandal→physical4Shiplink drop as an
explicit preservation policy while retail RNG remains unknown. The handoff
chooses canonical`8c35`, binds the allocation to the original owned incomplete
quest and admitted activity lifetime, and credits only real once-only pickup.
The item describes a world allocation, with no invented persistent inventory
reward. Capacity exhaustion rejects safely instead of silently using the native
oldest-slot eviction. New/re-acquired quests cannot receive stale drop credit.

Durable evidence and regenerating assertions:
`captures/ps3/analysis/20261014-scattered-pack-loot-producer/`.
Policy/compiler ownership is story_review, BAP selected-drop projection and
pickup handling is wolves_resume, and atomic DB allocation/pickup is
queens_resume. No runtime controls, game writes or server DB mutations occurred
in this research lane. Ghidra lease was released before the talent-node pass.
Actual native drop rendering, controller pickup and quest advancement still
require the targeted implementation trial.

A separate finite lookup qualified runtime434 from the already exported time
table, allowing the nine final subclass reward sales to retain their exact
native chronological prerequisite. Its independent artifact is
`captures/ps3/analysis/20261014-taken-king-quest-progression-research/subclass-reward-time434.json`;
previous frozen quest priority payloads were unchanged.

## Completion follow-up

The initial frozen payload receipt remains unchanged. A separate `followup/`
artifact closes the generated0259 completion tail: current native schema
`808017ab` at`011b194c` requires common result`80801796` and full loot
nonce`808018ff`. All nine June16 retail0259 replies decode result0, a native
unshifted family version, and an all-zero nonce with four zero padding bits.
This is a nonce rather than an inventory item key. The related-build type dump
independently names method`loot_pickup_item`, WSIndex601 (`0259`), with the same
primitive request/response shape. Current complex handles come from the1.24
ELF; later-build handles are not reused.

`followup/0259-completion-contract.json` retains exact current descriptors,
the nine replies, typed field widths/biases and the semantic-source limits.
`followup/vandal-kill-fixture.json` is an actual ordinary Vandal kill at
June16 frame4028/context340, with the exact native victim`f0b819f4`. It is a
combat fixture, not a claim that the captured activity was Venus Patrol.

The shared common-response audit confirms that the second argument of
`NewGeneratedStatus` is sequence, so passing1 cannot signal application denial
and also sets a padding bit. Native common result encoding has an explicit
four-bit error field biased1, then a signed32 family version and zero padding.
A census of22 retained hardware capture files finds839 generated replies, all
success. Specific D1 failure enum meanings are therefore not hardware-qualified;
the related-build declaration's second failure entry is only corroboration for
numeric nonzero1. The bounded submit/queue exports did not close further native
failure mapping and are not cited as doing so. The typed encoder must keep
error/result and sequence separate. No live runtime was touched.

The subsequent workspace reconciliation confirmed that Wolves had already added
the correct typed25-byte success builder and both hardware completion tests.
The remaining source defect was only the pickup rejection closure: it still
used the nine-byte historical success builder with sequence1. Root assigned a
narrow correction of `loot_pickup.go`, `loot_pickup_test.go` and that closure in
`quest_loot.go`. Rejection now emits a full25-byte response with explicit
reconstructed non-success result1, zero family version and the required zero
nonce. The success wrapper and physical drop allocation logic are unchanged.
The result-aware builder shares the separately owned common completion-header
writer. The new handler regression checks malformed requests and unavailable
ownership/store, matching response context, a nonzero result, a full zero nonce
and zero padding. Queens owns the final source freeze and focused test/build
execution; source formatting and diff checks pass locally.

Local focused validation passed after the shared helper arrived:
`GOMAXPROCS=2 go test -p1 ./v2/internal/bap -run
'^(TestNativeLootPickup|TestQuestLootRejectedPickup|TestQuestLootDelta)' -count=1`
on Go1.26.4/darwin-arm64. This covers independent native request/completion and
selected-slot fixtures, sparse create/clear projection, and the new rejection
handler invariant. Queens separately owns exact final-tree remote/static/build
validation; this local pass does not claim that broader gate.

### Native Venus Patrol trial and auxiliary stream correction

The isolated a3950x client108 trial used final server08a568, custom RPCS3
be149, and EBOOT81d from
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The accepted Kell source DB was left untouched. A disposable clone was normalized
against the native01f8 selected character2000000011f35ec8, with exactly one active
Scattered Pack39118 at zero, the current definition version, coherent parent
stage700, and the existing level40/Venus Director baseline. This is an explicit
starting fixture and does not prove acquisition of the quest.

Ordinary Director input launched Venus Patrol2045385030. Gameplay movement,
enemy movement and controller gunfire were live. A measured Academy approach
entered Current64; the finite Luna fast/low visual passage attempt did not find
a clear Fallen view. Ordinary Ghost/Orbit/Venus input returned to the known
Patrol spawn without restarting the emulator or changing the fixture. Bounded
camera assistance and actual L1/R1 gunfire killed the canonical west-side Vandal.
No enemy-health, objective-counter, mission-sensor or kill injection was used.

The actual native kill is frame2381/context70 on connection4, the authenticated
current-world service, with source victimf0b819f4 and player2000000011f35ec8.
Both the primary and auxiliary reported Current160. Nevertheless, no pending
loot, combat fact receipt or quest credit was created. These exact observations
are frozen in
`captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/receipt.json`
with the kill and both Current reports. The owned PID4401/start356801352 and
server were stopped normally, and the disposable DB was backed up before repair.

The source cause was `questCombatEvidence` requiring the reporting socket to be
primary. Native Patrol combat arrives on the current-world auxiliary; only the
primary owns the Ready/Started handshake and world lifetime used by0259 pickup.
The correction validates the reporting service's exact current admitted role,
token, account, character, selection, catalog and scene, then joins it to the
validated primary's same account, character and exact Current. Allocation uses
the primary C03/MissionSeed/content lifetime. Target streams, replaced or closed
services, foreign identities, different scenes (including another scene in the
same ordinal), pending loads and unready primary worlds remain ineligible.

The new regression retains the actual captured kill unchanged. Production
Patrol input allocates one physical quantity4 Shiplink and leaves the objective
at zero; normal0259 handling then credits four once. The test also refuses an
old world's allocation after the primary lifetime changes, checks duplicate
kill/pickup behavior and verifies no persistent material item is created.
The combined focused BAP tests passed locally in1.530s. Reviewer owns the
combined remote staticcheck and normal corrected binary build. Physical native
drop/pickup validation remains pending and requires a new actual kill; the
rejected earlier kill will not be replayed for credit.

### Actual ambient dispatch boundary, October 14

The fresh 45e7 native retry produced two canonical Venus Vandal kills at client
frames2501/2504. Scattered Pack remained zero, with zero source facts, allocations
or pickups. The sole selected quest definition, version, parent stage and current
native character were independently checked; no fixture adjustment was needed.

A read-only replay of the complete actual C03/C15/C06-through-C12 client journal
against a copy of the native preboot DB identified the exact discarded boundary.
The Venus current-world service is authenticated, published, initialized and in
Current160, but intentionally has no authored mission socket: restorationSocket0
and activitynil. `handleGeneratedStory` returned before recording a quest combat
fact. The earlier role2 unit fixture did not exercise this production boundary.

The corrected observer keeps that ambient manager unbound. It requires the
current C03 service lease, token, generation and associated main; actual source
account/character, initialized current world and matching primary Current; and
the primary's real Ready/Started sensor, C03 admission identity, MissionSeed and
content lifetime. It freezes the allocation or original EMPTY decision through
the existing DB transaction. It grants no objective credit on the kill.

The normal fulljournal regression passes through ordinary selected-account
handlers and publication write receipts, retaining the ambient role0 state. Two
actual canonical Vandal reports allocate two physical four-Shiplink drops;
ordinary0259 consumes one allocation into four credit once. Foreign account,
stale generation, uninitialized/withdrawn source, mismatched Current and a closed
primary commit no source fact. Acquiring the quest after a kill cannot turn its
sealed EMPTY decision into later loot. Source/input pins and the explicit pending
native limitation are in
`captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/ambient-dispatch-contract.json`.
The failed native client was22873/start357078814 with unchanged custom RPCS3
be149 and ELF81d; patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
A fresh actual kill and physical pickup on the corrected normal build are still
required before calling native workflow6 passed.

### First actual allocation and pending sparse-delivery retry, October 14

Normal combined build609e60f7 admitted the unchanged owned character into Venus
Patrol Current160. A guarded hop to the floor measured during the previous
session, followed by ordinary walking/jumping to the blue-wall platform and a
controller Super, produced a fresh canonical Vandal kill (frame674,
serial4277ef38). Player vitality/Super assists were bounded; no enemy health or
quest counter was written. This time the combat transaction committed one real
four-Shiplink allocation (id1) against the original Scattered Pack key, with
zero direct objective credit.

The client then showed Pony before a pickup. Exact ordering is kill674,
allocation/inventory S7b675, client Director leave678 and00ab681, C0e691/693,
then C1a694. The Results-only C1a rejection is therefore secondary cleanup and
was not relaxed. Independent source-schema decoding found the whole S7b and
field10 structurally clean; the earlier76-byte API item root is distinct from
the already qualified156-byte physical gameplay definition80a5fe0e, so no kind
change is justified.

The independent initial-versus-update comparison found an unrelated historical
Early Days tombstone60000019d757a51a in S7b675, absent from the accepted current
login. Pure combat allocations now publish only current selected field10 through
the same owned investment parent and source-qualified nonce/lifetime. Combined
quest/acquisition changes and actual0259 retain normal quest publication. The
full connection regression includes the exact retained historical receipt and
asserts only-field10/no-tombstone allocation messages. Independent hardware
create-slot/counter and clear-field bits match the encoder. This is a causal
retry, not proof that the historical deletion caused the disconnect.

Pins and limits are in
`captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/loot-only-delivery-contract.json`;
the independent decode/departure reviews and safe initial resource are beside it.
The actual allocation and failed client52097/start357414573 were preserved and
stopped. The error already unloaded native loot globals; the old death nonce is
not being rebound into a new world. A fresh actual kill and physical pickup on
the narrowed normal build remain required. Native workflow6 is still pending.

### Real physical pickup accepted, October 15

Normal build `87c2f024` (full SHA256 in the receipt) passed the combined focused
checks, formatting, staticcheck0.8.1 and normal build. The isolated client108
trial retained its explicit Scattered Pack zero starting fixture, current
level40/Venus baseline, custom RPCS3be149 and EBOOT81d. Patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No quest counters, mission sensors, enemy health or kill reports were injected.
Bounded player vitality and Striker Super assistance and guarded travel to a
previously measured floor are recorded separately.

A fresh actual canonical Venus Vandal kill at frame534 (serial6862f5bf) created
allocation2, slot0, four Shiplinks8c35/category5. Pure allocation S7b535 contained
only selected field10. The physical gray drop marker was visible behind the blue
wall. An ordinary controller Lift jump crossed the wall lip and caused native
proximity pickup before the next controller action. Request1290/context168 was
the actual19-byte0259, followed by mutation1291 and the required typed25-byte
success1292 with zero nonce.

The original Scattered Pack39118 key6f53ca7150de903c now has objective2309900462
values[4,0,0,0,0,0,0,0], revision2. Its current world allocation is consumed and
slot0 is disabled; no Shiplink inventory item was created. All45 mutation
children independently decode with zero padding. The unrelated historical
tombstone60000019d757a51a is absent. The native tooltip explicitly shows
**Fallen Shiplinks 4/100**, and ordinary menu input remains responsive without a
disconnect. This closes native workflow6 for one real physical pickup and four
credit; it does not claim quest acquisition or the full100 collection. Four per
eligible Vandal is the declared preservation policy; retail drop RNG is unknown.
The successful combined publication correction does not isolate an individual
earlier tombstone as the proven Pony cause.

Compact evidence, independent reviews, assists and exact pins are in
`captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/native4-receipt.json`
(SHA2566b323ca435e3384392639a54e3245de72dfed892d9ef86ac2330f32ba61c8688).
The adjacent native4-real-kill-drop-pickup.jsonl retains the actual kill, sparse
allocation, pickup, mutation and completion; native4-scattered-pack-4-of-100.png
retains the visible outcome. Old failed allocation1 remains unconsumed evidence.

Owned native67429/start357688164, server, visual controller, bounded helpers and
trace mirror are stopped, with pad cleared. The earned SQLite backup remains
private on a3950x at
`/home/nickgregory/d1-scattered-pack-native1-20261014-native/metadata/native4-earned-four-shiplinks.sqlite`
(48,336,896 bytes, SHA2565ced4bb7b19a06a1fe44bf5e71906d9c45b09dacea136572f0ef440554fe3f46).
The accepted Kell original and all other workers' profiles/processes were
untouched. Teardown metadata is included in the receipt.
