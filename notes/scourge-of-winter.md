# Scourge of Winter

Ordinary Venus node 188 is `caa57e4f`, Story type `648999f4`, installed level 14,
selector `08cffc95d50c10f4b3a6a406`. Heroic 189 is a separate selection. The
mission source, corrected normal build and initial native admission are
independently accepted; encounters and completion remain pending.
[Owner source review](../captures/ps3/analysis/20261011-scourge-winter-policy/independent-source-review.json),
[corrected build review](../captures/rpcs3/analysis/20261012-scourge-winter-source-registration-composition/independent-build-review.json).

Installed scenario `80fe0079` (`67321604…`) names `act_venus_m06_ketch`, registry
`21d6e12f`, primary checksum `d348edf4` and world checksum `e24950ec`. It has 27
authored states, with map holes 14 and 19. Its five phase rows identify the hunt,
infiltration, throne approach, Captain combat and outro phases. Header words do
not establish the initial insertion or spawn. Resident 24/default `2ea8fb98` is
an explicit reconstructed entry; actual Current/load/player readiness remains
required before mission input.

The first two ordinary launches committed Current 24 but emitted no native
Ready/Started report. The second wait exposed 92 loaded source descriptors and
52 pending registrations. The old generator retained only five mission
registries, removing exactly those 52 identities: 31 global Family5/29 rows and
21 local Family4 rows. Independent raw source parsing establishes 92 initial
descriptors plus two applicable private global timers, giving 94 cold authority
records. The corrected generator retains all 27 source scenes and 3425
descriptor occurrences, and selects mission bindings separately. Tests compare
raw requirements with generated scenes and actual constructor publication;
the old filtered catalog fails that invariant. Registration does not imply
activation, ambient rewards or a readiness override. On the corrected third
ordinary launch, actual Current 24/load 0 preceded complete native Ready3-only
and Started reports, followed by first-person Headlands. The initial pending
array was not reread during that successful admission, so the accepted result
is natural playability rather than a direct task-mask clearance measurement.
[Native admission](../captures/rpcs3/analysis/20261012-scourge-winter-corrected-native-admission/independent-review.json),
[raw requirement and native pending comparison](../captures/ps3/analysis/20261011-scourge-winter-initial-slice-coverage/independent-findings.json),
[source review](../captures/ps3/analysis/20261011-scourge-winter-initial-slice-coverage/independent-source-review.json).

The retail objective order is hideout → three Kell's Guard → dock → boarding →
interior/throne → Draksis. The historical guide gives a 3000 XP normal completion
bonus; the installed reward declaration names XP Bonus with value 0, so 3000 is a
documented preservation policy rather than a recovered native quantity. Guide
loot/hand-in statements do not supply an item grant or NPC-chain policy.
[Retail guide](https://www.gamerguides.com/destiny/guide/walkthrough/venus/scourge-of-winter),
[continuous walkthrough](https://www.youtube.com/watch?v=zuq3oQ0om5Q).

The normalized [source fixture](../v2/internal/bap/testdata/scourge-of-winter-source-contract.json)
retains exact category/tier templates, AI selector/attachment rows, fixed actor
initializers, named HUD transforms and the two placed door component joins.
Private encounter registries are `993ee7f8` (Winter's Lair/map 23), `3a9ab084`
(Cinders/map 6) and `74ad1531` (Ketch/map 11). Their Family1/2/3 authorities and
the private mission Family29 reporter remain on primary. Supporting quantities,
policy assignment and finite cohorts are reconstructed.

The fixed rifle Guard is member `73c6f53c`/combatant `328a1c34`; the two blade
Guards are distinct members `56ece29e` and `56ece29d` with combatant `328a1c35`.
Draksis is member `4dc4aacb`/combatant `0bbf93ea`. A category quota, default-zero
getter or stale kill report cannot replace a current allocated actor's death
witness. Earlier earned guards and local cohort clears survive ordinary retries
and observation rejoin; the remaining actor must qualify again.

Both mission doors use entity `80fe17a4`, component ordinal 5/runtime `808028ef`.
They therefore use Family4 motion channel 2. Cold constructors receive typed
closed state; earned serving changes merge the motion target into the existing
authority. Passage target 1 and native opening remain validation boundaries.
The mission's source-qualified progression gates are private spatial triggers,
so player interaction tokens are explicitly empty. HUD target maps do not
change the serving lifetime's actual admitted map.

[The exact 39114 quest declaration](../captures/ps3/analysis/20261011-scourge-winter-quest-declarations/binding.json)
names completion of ordinary 188: objective `8bfd3adf`, target 1, selector 895.
Only an already owned incomplete matching quest may be credited after actual
mission completion. Accepted Archive baseline 9026 contains no such owned item
or quest-progress row. No quest provisioning or successor is inferred.

For native routing, consult continuous retail travel before a long visual loop.
Named connection vectors indicate relationships and bearings; they are not an
ordered route, standing surface or landing proof. Reuse only source-qualified
resident candidates or actual measured floors under the original current
owner/body/physics guards, then use ordinary input through the boundary. Facing
an absolute point requires point-minus-current and a fresh reached-heading
check. Keep a supported multi-hour inactivity lifetime continuous until
controlled restoration; never contract it in-world with unknown clock ages.
