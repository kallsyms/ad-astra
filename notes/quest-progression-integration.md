# Quest progression and NPC actions

The normal server uses a shared, typed catalog for ordered quest transitions,
first acquisition, native NPC actions and supported purchases. This extends the
older 13-chain reward catalog without replacing its earned receipts. The finite
inventory is `captures/ps3/analysis/20261014-quest-progression-integration/coverage.json`.
A declared transition is not proof that its gameplay objective has a producer.

## Sources and coverage

The installed PS3 1.24 kind table has 96 parents and 510 ordered steps. The
compiled preservation scope contains 76 campaign, class and installed side
parents with 430 steps. The other 20 are eight independent Crucible chains,
three Red Bull promotions, seven seasonal chains and two external/account
qualification chains. Their identities and dispositions remain in the coverage
inventory; they are not silently granted as campaign content.

Ordered parent/step identities, objective hashes and native vendor indices come
from manifest-declared packages through patch 4. The recovered official final
Bungie manifest corroborates public identities and descriptions. It does not
establish PS3 acquisition timing or native action semantics. Research and retail
sources are in:

- `captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/`
- `captures/ps3/analysis/20261014-taken-king-quest-progression-research/`
- `captures/ps3/analysis/20261014-quest-native-scalars/`

There are 220 explicit NPC turn-in steps and 210 objective-driven steps in the
compiled scope. NPC actions retain their exact native vendor/event/action/sale
indices and declared choices and prices. The separate `0x0385` purchase policy
for Variks's Elders' Sigil retains its 100 Glimmer price, level 40, account offer
and April 2016 time prerequisites. Its quest objective is credited only if the
step was owned in that purchase transaction. It does not replace the later
Variks conversation.

## Transactions and event ownership

`quest_reward_claims` records a step transition once per character, including
zero-reward transitions. The transaction validates the active item/reference,
objective baseline, exact definition/version, source prerequisites, costs and
class. It allocates successor and reward identities through the shared item
allocator, retires the old step and exhausted material stacks, applies declared
scoped effects and stores the final receipt together. Existing receipt JSON and
old runtime identities remain readable.

Acquisition is once per parent. A native request decision, including a valid
but ineligible action, remains fixed for that account/session/context identity.
A delayed retry cannot become eligible after another event changes prerequisites.
Ordinary policies never reacquire an abandoned or completed parent. The generic
repeatable policy requires a separately qualified binding and real request
identity; no unverified kiosk operation is enabled.

Bounty claims and activity awards freeze their original owned objective set,
including an empty set, inside the source transaction. A later acquisition
cannot replay old gameplay as new credit. Current level and equipment conditions
are different: they are checked against owned XP and the current equipped item.
Tutorial equip credit requires the exact item instance created by the preceding
claim. An unrelated item of the same category is insufficient.

Standalone cinematic results use prepare, whole native write, then commit. The
prepared result fixes the owned instance, actual activity hash, event identity,
payload digest and original quest keys. Only that frozen set receives credit
after successful publication. This preserves retry safety without inventing an
authored gameplay completion command or XP award.

Automatic reconciliation advances only already complete owned automatic steps.
It does not turn in NPC steps or fill gameplay counters. Restoration and the
Dark Within/Warmind transition retain their existing completion-context 500 XP
policy instead of letting a generic counter update claim that XP first.

Legacy inventories with multiple active children of one parent are quarantined
for automatic credit, transitions and scalar repair. Their items, references,
counters and earned receipts remain intact while unrelated quests and login
continue. Fresh mutations and advertised vendor eligibility share the same
conflict check. Existing successful receipt retries remain readable. A structured
warning identifies the conflicting keys once per session and parent; resolving
them requires an explicit migration, not selecting the largest ordinal or
trusting a possibly stale native scalar.

## Native offer state

The client evaluates its own installed vendor predicates. The server publishes
current inventory references, histories, XP, account offers and qualified scalar
stages. The inspection API shares the mutation eligibility evaluator, but is not
itself a native overhead-marker or offer implementation.

Parent `808019e0+8` identifies a character scalar. Ordered stages use the native
100, 200, ... values; terminal -1 is an explicit preservation policy supported
by captured Titan progression and repeated installed prerequisite expressions.
The adjacent `+0xa` runtime flag remains neutral: its completion/abandonment
meaning is not recovered and the server does not set it merely on completion.

Selected field 12 is a full 1024-entry signed vector, not a sparse update.
New server-created characters receive an explicit zero baseline and their owned
starter stage. Existing/imported characters with no trusted baseline retain
unknown scalar state. An earned transition may commit while its scalar overlay
is deferred; it must not fabricate a full zero vector for an imported character.

Runtime source scopes are explicit. Character history, account history and
account offers do not borrow each other's slots. Source8 rank flags are computed
from current owned progression XP, source11 class flags from selected class, and
source12 date flags from their exact native timestamps. They are predicates,
not persisted history writes. Unknown prerequisites remain unknown through NOT. A known true branch of OR can still authorize the exact declared offer; an unknown alternative is not converted to false or globally enabled.

Quest publication sends current state and explicit retirement tombstones.
Removals belong to the current transaction or its retained retry receipt;
character-only refreshes do not replay deletions from unrelated historical
claims. Current selected references publish membership. Pure combat loot
allocations publish only field10; actual pickups also publish current quest
objectives and the disabled physical slot.
Selected histories and qualified full scalar state use fields 11 and 12;
account history uses field 10 and known account offers use field 14.1. The
account-offer timestamp is omitted. The quest path does not replay a captured
character initialization or reset unrelated metadata.

Generated mutation failures use the native application's result field, separate
from transport status and the self-family version. The generic nonzero value 1
with version 0 is an explicit preservation policy; exact D1 failure enum labels
remain unrecovered. Successful completion bytes remain unchanged. Physical loot
completion retains its required full zero nonce on both success and failure.

## Tutorial cache policy

The captured Titan cache action creates Scoutmail directly, along with the next
quest step. It does not leave a package token requiring a later open operation.
The captured item is raw `80d3`, public hash `248874959`, quantity 1, item level 3,
required level 1 and quality level 5; the same action grants 50 Glimmer.

The Warlock walkthrough identifies Code Fire and 50 Glimmer, matching installed
raw `818f` / public `4068236668`. Hunter Tracker 1.0, raw `8017` / public
`3459525417`, is a documented class-appropriate common chest preservation
default. Hunter and Warlock item-state values follow the captured Titan template.
These defaults do not claim recovered random rolls or retail byte parity.
All three paths retain ordinary item initialization and the exact claimed-item
equip condition.

## Remaining boundaries

The coverage inventory separates a supported transition from an actual source
hook and first-acquisition producer. Ability/orb counts, fully upgraded subclass
requirements, patrol types, playlist/challenge conditions and several raid or
faction offers still need their own qualified factual producers. They are not
completed by unrelated kills or a generic mission award.

The first Vanguard introduction grants the full class Legend chain. Its final
level-30 turn-in grants the matching two-step level-40 chain, including when the
character already reached level 40; this matches Bungie hotfix 2.0.0.4. They are
not parallel initial grants. Legacy subclass Path acquisition uses an explicit
earned-availability preservation policy: the matching owned subclass must have
the source Super node's 10,000 item XP prerequisite. The captured Striker Path
grant precedes its observed Super purchase, so a purchased node is not required.
The first-grant threshold is a preservation policy using the native Super XP
threshold, not the complete purchase predicate or captured retail offer timing.
The separate grenade/jump purchase prerequisites do not prove when the Path
quest itself should first be offered.

The ordinary native `0x0321` operation purchases the source-qualified free
Super nodes and their actual grenade/jump prerequisite closure:30 deterministic
nodes across six grids. It validates the owned item, class, grid, progression,
item XP and acquired prerequisites, then persists the step and its ability
selection. A required node set accepts any acquired member, while explicit
prerequisite nodes must all be acquired. Striker's canonical sequence is
Flashbang15→Lift0→Fist of Havoc20; no prerequisite is automatically granted.
The original purchase extractor confused the property header with activation
eight bytes later and omitted the real required set. The corrected source is
`captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json`.
It does not grant a node from character level. Authorized positive mission, quest and bounty
base XP is mirrored 1:1 to all three counters of the current equipped subclass
in the original award transaction, with the chosen item and delta retained in
the receipt. That mirror is an explicit preservation policy grounded in captured
equipped-subclass XP changes; modifiers, weapon XP and unqualified reset behavior
are not reconstructed.

Native bounty XP replies publish the current subclass item and the guarded
current character world rank in the same complete write. A retained award retry
publishes current XP/rank, including later earned awards, without granting the
original award again. The native111 bounty check exposed the missing rank
publication; its subsequent relogin showed level4. The corrected native111 run
earned the zero-progress Striker Path, purchased Flashbang15, Lift0 and Fist20
through ordinary requests, and returned to Orbit. XP remained unchanged during
the three purchases; exactly three talent receipts were persisted. The independent
review is `captures/rpcs3/analysis/20261014-earned-subclass-xp-native111/independent-completion/acceptance-review.json`.

For Striker grid132, node15 is Flashbang Grenade, node0 is Lift and node20
is Fist of Havoc. The actual111 Flashbang request's biased byte `8f` decodes
to node15 and agrees with installed ordering. The frozen talent contract's
`firstGrenadeRequest` label for captured node0 is a historical semantic error;
that request is Lift. The compact correction is retained in
`captures/rpcs3/analysis/20261014-earned-subclass-xp-native111/independent-node-ordering/review.json`.
The later source correction identified the omitted grenade/jump prerequisites;
the successful native sequence follows those prerequisites without granting them
automatically.

Scattered Pack uses a physical world Shiplink allocation after a qualified Venus
Vandal kill. Only a real `0x0259` pickup credits the original owned quest; the kill
does not credit its counter. Allocation and pickup bind the original quest key,
definition/version, native death nonce and admitted activity lifetime. The drop
schedule, quantity 4 and canonical Shiplink variant are explicit preservation
defaults. No persistent Shiplink inventory reward or recovered retail RNG is
claimed.

The native87c2 trial created a visible physical drop from a real Vandal kill,
then accepted actual `0x0259` context168. The client displayed **Fallen Shiplinks
4/100**. Independent native schema decoding and persisted state agree on the
original39118 objective4, one pickup, consumed allocation2 and a disabled slot
with a zero nonce. Earlier allocation1 remains unconsumed. The current update
contains no historical quest tombstone. Evidence and fixture/assistance limits:
`captures/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/independent-native4-acceptance-review.json`.

Qualified personal kills may arrive on an authenticated current auxiliary or
ambient connection. In the actual Venus journal, the source was ambient role0
with no authored mission binding. The producer validates its current C03 lease,
owned character and initialized scene, then binds loot to the current primary
world lifetime. It does not substitute the ambient or auxiliary stream for that
primary lifetime. Full actual-dispatch tests cover allocation, pickup and
foreign/stale connection refusal.

The current source inventory has 73 acquisition policies plus the three class
starters, 61 objective bindings, one purchase policy, one physical loot policy
and30 free node-upgrade policies (six Supers and their24 prerequisite alternatives). Its 132 unqualified objective producers belong
to optional side encounters. All campaign steps have declared producers; native
and transaction acceptance remain separate from that declaration.

Native gameplay proof for the newly added standalone cinematic, prerequisite
mission and NPC offer paths is tracked separately from DB and protocol tests.
The previously accepted 36-mission combat rollout does not by itself certify
these new quest and vendor workflows.

Dread Patrol blue charge is now30 and decay2.25 percentage points per second,
calibrated from the retail HUD. The old10/1 reconstruction conflicts with two
independent observed decay intervals and the smoothed blue pickup. These values
are preservation policy: integer rounding, HUD interpolation and source timing
do not identify exact native setters. Gold25 remains an unqualified default;
the focused native route uses blue checkpoints. The installed F29/F24 bindings
establish trigger/holder identities without establishing those numbers. Source
observations, precision limits and the old-policy regression control are in
`captures/ps3/analysis/20261015-dread-patrol-race-policy-review/independent-review.json`.

## Disposable native fixture preflight

Before changing a fixture, resolve the actual provider-bound account and selected
character from that profile's last native `0x01f8` or a known accepted identity.
Seed labels and diagnostic accounts are not substitutes. Compare private
provider bindings without copying their values into durable evidence.

Use the existing DB helpers and integrity checks to confirm the finite starting
state before boot:

- Prefer a preserved working level40 account/character baseline when the workflow
  does not test leveling. Keep earned source snapshots immutable.
- Require one active child per parent, matching selected reference, item kind,
  objective definition/version and numeric counter baseline. Check imported
  completed-parent history and terminal receipts before inserting an earlier
  step; disclose any fixture-only removal or replacement.
- Keep intro JSON state and native history673 coherent. The normal post-intro
  state clears673; a leftover new-character true value can launch Guardian even
  when the JSON intro flags say otherwise.
- Match the current owned quest to its exact source scalar slot/stage while
  preserving the rest of a trusted1024-entry native vector. Do not initialize
  an imported unknown vector as allzero.
- Check the selected activity's actual Director prerequisites, account offers,
  rank, scenario and profile identity. A visible destination icon alone does
  not prove its activity is permitted or that its NPC offer is eligible.
- Record explicit inserted prerequisites and expected zero objectives separately
  from newly earned actions. Retain failed trials and review only the changed
  facts before a concrete retry.

The single seven-workflow checklist is
`captures/ps3/analysis/20261014-quest-progression-integration/native-validation.json`.
Offline source checks do not count as native workflow completion.
