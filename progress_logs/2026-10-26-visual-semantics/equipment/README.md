# Equipment and investment visual-semantics inventory

This is the equipment lane's source contract and trial queue. Individual native
results are recorded separately; source inventory alone is not acceptance.
The first qualified primary equip/reversion is recorded in
`eq-equip-primary-001-result.json`. The baseline is the coordinator's main-workspace
snapshot, including retained uncommitted work; the global declaration roster
and source hashes are owned by the infrastructure lane.

The source scope covers inventory membership, equipment and item definitions,
weapon inputs, talents and subclass nodes, cosmetics, stacks/currencies,
progression, quest prerequisites, vendor actions and rewards. Character
identity, body appearance and resulting character Level/Light/Power displays
are cross-linked to the identity lane. Physical loot allocation, pickup and
combat body/shield feedback are cross-linked to the actors lane. Generic HUD
and objective presentation belong to the presentation lane.

`assemble_inventory.py` joins each scoped production declaration to the global
Go AST roster. It preserves every declaration and alias, adds an explicit
scope/result, and produces `inventory.json` plus `source-review.json`. Definitions
that merely retain source/provenance, persistence receipts, diagnostics or
unsupported provider metadata are retained with an exclusion or unresolved
qualification. An unread declaration is never promoted to a semantic claim.

The supplement records independently named enum values, public JSON properties,
native vector members, equipment slots and catalog dimensions. Individual item,
quest, perk and unlock content identities remain a separate pending scope:
there are 6,489 API item rows, 1,117 talent grids, 4,233 native flag mappings and
152 native scalar mappings. These counts establish the distinction; they are
not a sampling argument or acceptance claim.

The first controlled groups are:

1. Membership, slot/order/count/lock state and carried/vault/postmaster locations.
2. Definition type/tier/class/required-level/unique-exotic eligibility.
3. Equipped key tables and model/pattern/arrangement/dye/shader projection.
4. Emblem, ship, vehicle, Ghost, emote and horn slot behaviors.
5. Raw equipped weapon vectors, Attack and client-defined ammo behavior.
6. Acquired talent steps, random-property rolls, XP and active ability/perk builds.
7. Quest counters/selectors, tracking, native values and scoped history predicates.
8. Vendor acquisition, purchase, turn-in, reward/currency costs and persistence.

Every individual field/enum value needs its own manipulation record within a
group, including preconditions, a negative/control condition, restoration and
both an independent screenshot and wire/persisted-state evidence. A common
serializer is a reason to reuse setup, not proof of a common visual meaning.

There is no mutable named native DamageType or Ammo field in the equipment
model. The public API emits `damageType=0` for fresh local items and may retain
imported provider metadata. Native element and magazine behavior derive from
item/talent definitions and raw native weapon inputs. The current raw stat
catalog contains 20 index codes; only Light=0 and Attack=11 have named Go
constants. Prior evidence that index23 changes the Khvostov magazine is a
separate historical observation. It does not name the other inputs or establish
their scales.

The reserved trial is `a7950x`, slotA/row2. The coordinator accepted the reviewed
core for initial trials. Infrastructure supplied its isolated Docker server,
custom RPCS3 profile, ports, RPCN identity and NAS relay path. Trial001 reached
the native title and remote-pad capabilities, then one Cross produced PSN
sign-in error `buffalo`: RPCN returned protocol 34 while this required custom
build expects 32. This blocks login before local game-server traffic and proves
no equipment field. The emulator and owned server were stopped. The small
receipt is `trial-001-startup-result.json`; bulk originals are at
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-001/`.
No local build, emulator or bulk media is used, and no other trial's processes
or credentials are touched. The shared custom-runtime repair is coordinated by
the root/infrastructure lanes; no stock-emulator or simulated-PSN substitution
was made.

The repaired custom RPCN34 runtime subsequently passed actual login and native
inventory actions. After a roster stall, a requested owned-client diagnostic
wrote unquoted Audio.Renderer Null and restarted RPCS3. The later exact loader
audit established that YAML null was rejected and effective audio remained
Cubeb. UI progression returned after restart; no audio explanation is supported.
The dated `audio-provenance-correction-2026-10-26.json` preserves original receipt
hashes and corrects the earlier assistance labels. The stable primary case
observed Marshal-A → Khvostov → Marshal-A at fixed Light1, with matching native
generated requests, selected/world slot6 publications, equipped icons, and full
investment restoration excluding update timestamps. Definition names/type,
required levels and displayed Attack are observational associations. Severe
preview bloom/geometry artifacts leave model/material appearance unresolved.
The lock comparison uses a separately hashed private source copy and preserves
the same disposable item instance. All remaining fields/enum values stay pending.

Three independent same-Khvostov scalar cases subsequently qualified native base
level1/2/1 → displayedAttack5/10/5, quality0/5/0 → Attack5/7/5, and required
level1/3/1 → native equip availability/rejection/success at characterLevel2.
Their exact input/native-field differences and full A2 restoration are recorded
in `eq-baselevel-001-result.json`, `eq-quality-001-result.json` and
`eq-required-001-result.json`. Other field values, scales and damage effects
remain unqualified. Current source comments distinguish these three inputs.

The individually indexed content selectors are at
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/content-selector-index.jsonl`.
There are 123,199 occurrences with exact JSON pointers and source hashes; the
small `content-selector-index.summary.json` records coverage. Unclassified
nonselector catalog properties remain in the global schema inventory.

Later scoped cases qualify the native Lift Select prompt at XP4999/5000 and its
reversion to XP3210, the ordinary Lift purchase/menu acquisition, and a same-stack
Weapon Parts count2/5/2 display. Each has a separate result file and exact source
IDs in runtime-semantic-cases.json. Root independently reviewed those scopes.
The purchase changes acquired and selected state together; gameplay Lift remains
pending. Native material Discard currently returns a rejection and is recorded as
an unsupported action in eq-material-discard-001-result.json.

The shared native0192 request is now named UseItemRequest with ItemKey; the
package-specific names were narrower than observed bounty/package, weapon and
material requests. Focused parser/bounty/dismantle checks passed remotely.
0192-rename-provenance.json preserves original AST IDs and ten exact new-ID
mappings. Generic material discard and native0196 Unlock remain unsupported;
this correction changes names and comments only.


Dated addendum — 2026-10-27 UTC: shader and discovery controls

`eq-shader-001-result.json` records ordinary native Chatterwhite equip and
Default Shader restoration at a prepared, fixed level 20. The same armor turns
white and returns to brown/green. Original native requests 1898 and 1956, their
success contexts and selected/world publications bind the exact shader keys.
The equipment table returns exactly; ordinary update timestamps and full versus
delta world publication fields are reported separately. The three definition
palette indices change together, so individual Color/Channel inputs are not
promoted by this result. The earlier instance Color attempt remains inconclusive.

`eq-shader-discovery-level20-002-result.json` isolates the shader discovery
consumer. Legacy source609 values 7/3/7 project native history 3/1/3. Actual
same-character reselection opens the shader drawer, locks it with the native
not-obtained message, then opens it again. Full selected bodies 1376/2027/2152
differ only at bit65962, and the final 12901-byte body equals the baseline.
Inventory and the settled level/quest prerequisites remain fixed. The earlier
level-2 pair also contains the disclosed shader grant/reference append and is
supporting context only. The independent primary-discovery case is cross-linked
to identity.fixture.primary_discovery; no history-domain generalization follows.

Preparing level20 advanced Early Days through the existing automatic policy,
including native_values[36]100→200. This was settled before measured controls
and remains disclosed. Final fixture cleanup will preserve closed originals and
restore the consistent pretrial disposable DB snapshot, rather than partially
resurrecting retired quest keys. The Chatterwhite tooltip independently requires
level20 despite saved RequiredLevel0, a potential API/native policy gap retained
without a behavior change.

The original proof images, read-only state snapshots, fixture receipts and frozen
traces are at the unique NAS snapshot equipment/trial-004/shader-block-001.
Ten original PNG hashes and both frozen trace hashes were checked after transfer.
A stale optional roster filename caused the first tar to exit2; the actual roster
directory was subsequently appended, and all required proof hashes matched.
`shader-block-001-transfer-receipt.json` records the transfer boundary.


Dated addendum — 2026-10-27 UTC: dye channel1 and Glimmer

The additional same-chest instance Color check at fixed level20 is preserved as
`eq-item-dye-channel1-002-result.json`. Native world field3.6 changes only the
held-channel1 Color568/3806/default and fully restores, but the Character preview
shows no clear material response, including after reopening. It is inconclusive;
no Color/Channel visual claim is promoted. Two missing-item-hash publication
requests were rejected before their operations; their receipts and the later
successful fresh-inspect/guarded restoration are explicit. Further palette work
needs a source-qualified renderer/peer context instead of more unchanged-menu
values.

`eq-glimmer-001-result.json` records the independent account balance50/73/50
control. Native Inventory counters match and account field6 reference308 Meta0
is the sole account-body change; the full A2 body equals A. Hash, character,
equipment/talents/profile and other balances are held. Ordinary same-item equip
publication timestamps are separate from the controlled currency value. This
qualifies the current native balance consumer, not a provider import flow or
currency earning/spending/cap policy. Original PNGs and frozen traces are in
unique NAS trial-004/dye-channel1-002 and trial-004/glimmer-001 snapshots.


Dated addendum — 2026-10-27 UTC: currency Hash selection

`eq-currency-hash-002-result.json` holds Value50 and changes only the account's
single currency hash Glimmer/Legendary Marks/Glimmer. The native projection
removes/populates shared slots308/310 with the corresponding compact definition
and count. Settled Inventory counters follow50/0,0/50,50/0, and the full account
body restores exactly. This is a joint public selector/definition/slot
association, not an independent raw public-hash wire field. The immediate B
popup precedes the settled counters and is retained as transition evidence.
The source-qualified fixture refuses a destination collision and restores the
original one-row Glimmer/absent-Marks state. The original Value fixture source
is preserved exactly; the Hash helper is a separate evidence file and uses the
same existing serving variant.


Dated addendum — 2026-10-27 UTC: emblem routes

`eq-emblem-001-result.json` records actual native selection of Rune of the
Disciple and Officer Crest reversion in slot 12. The red Officer icon and gray
header become yellow triangles on dark green, then return. The same artwork
changes and restores on the native roster. DB equipment and containers return;
three ordinary update timestamps remain different.

The world publication changes only the slot 12 key, its compact kind and
CharacterDisplay.Emblem. Its full body restores exactly. Participation has a
separate original producer witness: identical native C02be requests trigger
server self-member publications, whose sole difference is ParticipationMember.Emblem.
The full participation body also restores exactly. These two fields receive
separate observational associations, because the equipment/world selection
co-changes in the same trial. Neither association is independent scalar
causality. Broad selected and compact display routes, peers and other members
remain unverified. The carried Rune was a disclosed fixture grant before the
measured baseline; final consistent DB cleanup will remove it.


Dated addendum — 2026-10-27 UTC: ship preflight client stall

After the disclosed Kestrel grant, the Orbit client stopped responding before
any measured native ship equip. Four originals are byte-identical after Start,
bounded navigation and a focus-corrected Start control. PINE still reported
running; no pad helper remained. The equipment navigation flow ran after the
menu failed to open and is a failed control, not equipment proof. The owned
client log was copied remotely and only tracked RPCS3 PID 86389 was stopped.
The same binary/profile restarted as PID 152775 with effective Cubeb unchanged.
Native title and Join popup progressed; the next ship comparison needs a fresh
qualified session/baseline. No audio or idle-cause claim is supported.
`eq-ship-001-client-stall-result.json` records the boundary.


Dated addendum — 2026-10-27 UTC: ship selection and refresh condition

`eq-ship-002-result.json` records actual native Kestrel Equip and Arcadia
reversion after recovery. Equipment icons/tooltips and selected/world slot 9
follow the exact owned keys. Native Preview renders the named Kestrel asset.
Immediate Orbit retains the previous ship in each leg; actual same-character
reselection then shows Kestrel and restores Arcadia. B and A2 investment
snapshots each remain identical across their reselections. The observed refresh
boundary is explicit and is not assigned an internal cache cause.

Original character-roster cards carry the source-resolved arrangement indices
2321 and 2308. The full restored card equals the baseline; the world equipment
table also returns exactly. Kind, arrangement and a locked palette co-change,
so the model/arrangement association remains observational. Both definitions
resolve a classHash 0 Arrangements entry; the unused ArtArrangement scalar
fallback and held WeaponPattern 18 are not promoted. The native roster schema
was exported read-only from the exact active ELF because the pinned static
schema did not include the roster-card root. All bulk evidence remains remote.


Dated addendum — 2026-10-27 UTC: installed type and rarity associations

`eq-type-labels-001-result.json` binds native Auto Rifle, Scout Rifle and Chest Armor tooltips to five exact compact/public item definitions. A same-tier primary comparison separates the observed archetype labels. SUROS has gold presentation and public tier name Exotic, while the common examples have pale presentation. The native SUROS surfaces do not print the word Exotic. These are observational definition associations; there is no mutable type, subtype or tier wire scalar. The original Marshal tooltip is revisited, and the complete measured investment snapshots are identical. Two unearned carried grants are disclosed preparation and remain until consistent DB cleanup. External rarityNames rendering and dismantle policy are separate consumers.


Dated correction — 2026-10-27 UTC: faint Exotic text

The preceding type/rarity addendum incorrectly says the native SUROS surfaces do not print Exotic. Root review of original tooltip 356 and an original-pixel re-review confirm faint `Exotic` text at the right of the gold header. The reduced preview hid it. The original PNG and frozen first receipt remain unchanged; the current result includes this correction. The scoped observational rarity association includes both literal Exotic text and gold presentation.


Dated addendum — 2026-10-27 UTC: next headless baseline

After the completed type/rarity block, Circle and Start left an identical Scoutmail tooltip frame. PINE continued running, focus was correct and no flow helper remained. The bounded failed controls and owned log snapshot are recorded in `eq-type-labels-post-block-stall-001.json`. Only owned PID 152775 was stopped. At that stopped boundary the sole parsed configuration change was Audio.Renderer from YAML null to the explicit string `Null`. The new PID 174639 log verifies Backend: Null; binary, Vulkan and LLVM settings are held. This is disclosed assistance for the next fresh baseline, not evidence that Cubeb caused the stall or that audio works.


Dated addendum — 2026-10-27 UTC: three named rarity labels

`eq-rarity-labels-002-result.json` records green Uncommon Shingen-C, blue Rare Problem 78F and purple Legendary Unwilling Soul-09 tooltips, followed by an actual Shingen return control. Three disclosed carried grants precede the fixed baseline. Original frame 3933 binds their exact references and full runtime bodies; all three are Auto Rifles with base 1, required 0 and quality 0. The complete measured investment snapshots are identical. This qualifies observational naming associations for the three named Go tier constants, while their preservation dismantle policy remains a separate consumer. The new headless baseline uses verified Null audio with unchanged custom binary, Vulkan and LLVM settings.


Dated addendum — 2026-10-27 UTC: native vehicle selection

`eq-vehicle-selection-001-result.json` records actual native S-20 Nomad Equip and S-10 reversion in slot 10. Exact requests, publications and DB membership agree; the full selected equipped-key table and world equipment table restore. Named Preview changes white paint to blue-gray and back. Geometry appears shared, so the definition-derived result is a joint build/palette association, not a different-mesh or independent pattern claim. Tooltips show Speed 132 and 140 without proving actual riding speed. Two unearned grants, the initial S-10 equip and only the source613 discovery prerequisite were prepared before A and held; they are not earned acquisition or discovery-contrast proof. The open drawer briefly lost icons after publication and was reopened before each visible state.


Dated addendum — 2026-10-27 UTC: fixed vehicle discovery predicate

`eq-vehicle-discovery-002-result.json` varies only source613 legacy 7/3/7 with S-10 equipped and S-20 carried throughout. Full native frames4167/4538/4661 differ only at bit65974, encoding history 3/1/3; the restored 12901-byte body equals A exactly. The drawer becomes a padlock with a no-vehicles message, then returns. All four investment snapshots match and exact raw profile restoration is journaled separately. This is the specific vehicle discovery predicate, not earned acquisition, literal absence of owned vehicles, in-world summon proof or an all-history-domain pass.


Dated addendum — 2026-10-27 UTC: Ghost preflight boundary

After a disclosed carried Crimson grant, the next Character menu failed to open. Two bounded Start controls leave identical pixels, with correct focus, no dialog or pad helper and PINE still running. `eq-ghost-selection-001-preflight-result.json` preserves the boundary before any measured Ghost equip. The verified Null backend was active, so it did not prevent this occurrence; no cause is attributed to audio or the grant. An owned log and consistent DB backup remain on a7950x. Only the owned client restarted as PID 178433 with the prepared DB and working configuration unchanged. A fresh Ghost baseline still needs qualification.


Dated addendum — 2026-10-27 UTC: native Ghost selection and installed namespace

`eq-ghost-selection-002-result.json` records native Crimson selection and Generalist reversion in a fresh qualified Session, with exact preflight investment-state continuity. Icons and tooltips follow the selected Ghost; named Generalist Preview, Crimson Upgrade view and restored Generalist Preview show white/red/white shells. The selected and world equipment tables restore. Original native pattern 137 agrees with the installed Crimson join and bypasses public metadata 149; the namespaces remain distinct. Kind, pattern and palette co-vary, so the visual association is joint. No in-world Ghost deployment, scanning, perk effect or native interaction-context creation is claimed. The earlier preflight stall remains separate and unattributed.


Dated addendum — 2026-10-27 UTC: native emote selection and played Preview

`eq-emote-selection-001-result.json` records actual native Point selection and I Do Not Know reversion in slot 14 using existing owned items. The selected table and full world resource body restore exactly. Explicit classHash 0 entries provide arrangement indices 2706 and 3793; the scalar fallback is bypassed. The named Preview requires a separate native D-pad-left control. Three matching playback flows capture shrug, forward point and restored shrug at step 2, with later idle frames. This is a definition-derived arrangement/gesture association, separate from in-world D-pad execution or independent arrangement-scalar causality. No new grant or flag mutation occurs in the block.


### 2026-10-27: five armor slots and installed Titan labels

`eq-armor-routing-002-result.json` records five ordinary native Equip/reversion pairs: Helmet, Gauntlets, Chest Armor, Leg Armor and Titan Mark. Each pair changes only the matching selected equipment key and one world equipment record; the complete world body and selected equipped-key fragment restore exactly. Each consistent DB pair restores all recorded state except the two item update timestamps and one equipment update timestamp. Original requests, success contexts and all 57 bounded-action review PNGs are frozen on NAS under `equipment/trial-004/armor-routing-002`; hashes were checked and its 256 files made read-only.

The chest pair uses existing valid items before any new grant. Four valid common Titan alternates were then granted as disclosed preparation and held carried before the second baseline. The first malformed grant request was rejected by strict JSON decode before mutation; four separately named corrected requests each record the actual commit and completed inventory publication. The level-40 Spektar gauntlets were left untouched. No class, history, rank, currency or talent mutation occurred in this block.

The installed chest, gauntlet, leg and mark designs visibly change and return, with key, kind, arrangement and three default palette indices co-varying. This is a joint observational association. The held helmet mode shows the bare head throughout, so the helmet case qualifies its native drawer/icon/tooltip and selection route only. All ten exact definitions have ClassType 0; Titan wording and actual Titan equip support a scoped installed-label association, not a ClassType mutation or eligibility matrix.

After the completed block, a separate horn preflight failed to leave Character and subsequently stayed black after bounded Start/R1 inputs. PINE still reported running, game focus was correct, no dialog/helper remained, and effective audio was Null. This failure is outside the armor comparisons. No horn grant or equip occurred. Only owned PID 178433 was stopped after preserving its 64,323,959-byte log (SHA b6551f566dde39804906f657c2b4b80bf8123d733ca251585377783741e75ac6), unchanged config, stdout and a consistent DB backup on the owned host. No cause is assigned.


### 2026-10-27: native horn selection

`eq-horn-selection-001-result.json` records actual native Happy Horn to Basic Horn to Happy Horn selection in slot 15. Original requests 6607 and 6635 have exact success contexts; both complete selected equipped-key and world resource bodies restore. The sole world changes are key and raw kind. Native Sparrow Horn drawer icons, names and equipped tooltips independently agree. The single disclosed carried Basic Horn grant precedes A. DB A-to-A2 differs only at three update timestamps, and the raw progression profile hash remains the held 2fae7f81… value.

This is a menu-selection case. Audio is explicitly Null, and no sound or in-world Sparrow/horn playback is asserted. The initial navigation flow 583 was rejected by YAML parse before input because its JSON had a literal backslash-n suffix; fresh valid flow 584 executed normally. The earlier failed preflight and owned client restart remain separate.


### 2026-10-27: native Special and Heavy slot selection

`eq-weapon-slots-001-result.json` records actual Calcutta-LR1 to Preacher Mk. 11 to Calcutta-LR1 selection in Special slot 7, followed by Sargon-A to Baron RS/1 to Sargon-A in Heavy slot 8. Both pairs restore the full world equipment resource body and selected equipped-key fragment exactly; their read-only DB controls retain only three update timestamps. Tooltips independently identify Special Weapons and Heavy Weapons, plus the installed Sniper Rifle/Shotgun and Machine Gun/Rocket Launcher labels. No firing, ammo, attack/stat or mutable model-index proof is claimed.

Before each measured baseline, four valid starter grants and two source-qualified discovery prerequisites were disclosed, then actual same-Titan reselection published them. Only legacy overrides for source 616 and source 614 were added; their underlying native values remain 1. Initial normal Calcutta and Sargon equips establish valid pair baselines. These prepared changes remain after A/B/A and are not earned discoveries or fully restored original-empty-slot state. The source contract and exact compare-and-set journals preserve those limits.


### 2026-10-27: post-weapon-block liveness boundary

After freezing both weapon slot pairs, the attempted fresh-history-baseline navigation remained on the restored Calcutta tooltip. Four bounded Circle/Start/R1/R1 captures have identical PNG hash 51aaff8d…; the earlier settled original 640 differs and is not called identical. Correct focus, no dialog/helper and PINE running were independently checked. `eq-weapon-slots-post-block-stall-001-result.json` records the separate diagnostic. No new discovery-control mutation had begun. Only PID 182966 was stopped, with closed logs/config/stdout and consistent DB backup preserved on the owned host. The cause remains unresolved, and the server/prepared DB are retained.


#### Dated addendum: projected weapon-statistics covariate

Independent root review of the original weapon-slot publications also identified the projected Special statistics at world root 3 field 14 and Heavy statistics at root 3 field 15. They co-vary with normal item selection and restore exactly. The earlier equipment-only contract describes its selected table correctly; it is not a claim that the entire world body changes only those six equipment leaves. Exact additional encoded changes are preserved in `eq-weapon-slots-001-statistics-addendum.json`. No individual stat effect is promoted, and frozen original receipts remain unchanged.


### 2026-10-27: fixed-gear Heavy and Special discovery controls

`eq-heavy-discovery-002-result.json` records source 614 legacy 7/3/7, yielding native history 3/1/3. Full selected frames 7118/7239/7342 differ solely at body bit 65977 and restore exactly. Sargon-A drawer, white lock/no-Heavy-Weapon message and restored Sargon drawer are independently visible in original 657/671/685.

`eq-special-discovery-002-result.json` similarly records source 616. Frames 7342/7463/7591 differ solely at bit 65983 and fully restore. Calcutta drawer, white lock/no-Special-Weapon message and restored drawer are visible in original 686/700/719. Exact profile restoration committed before the final Change Character confirmation, which encountered native Porcupine. The same RPCS3 process recovered through native Dismiss/title/same-Titan selection on a new main stream. The stream boundary is explicit, and no history-field cause is inferred.

All six consistent investment snapshots are exactly equal at SHA 21ea84e8…; raw progression JSON is separately journaled and exactly restored. Prepared Calcutta/Sargon equipment and baseline true discovery state remain retained. These are two named-consumer controls, without earning, all-history, firing or individual-stat promotion. After healthy final original 719 and frozen native evidence, only owned PID 185778 was intentionally stopped for offline evidence/review work; closed logs/config/stdout remain on the owned host. No new failure was needed to stop.


### 2026-10-27 acquired sight roll control

Native Unwilling Soul-09 Upgrade showed RED DOT-OES, then RED DOT-ORS, then RED DOT-OES under the fixed acquired node 6 and exact Rolls[0] 0/1/0 control. Original runtime frames 7787/7922/8035 differ only at /4/4/0/0 (body bit 786); the full item body restores. Full selected/world bodies are identical across the three legs, and the complete inventory snapshot restores exactly. No stat, firing or all-grid effect is claimed. See `eq-talent-rolls-001-result.json` and its independent wire evidence. The healthy owned client was stopped at this boundary before packaging. Vault remains untouched.


### 2026-10-27 Tower Vault pretransfer recovery

Normal native Tower launch reached the owned player. Ordinary walking moved about 0.48 m. The unchanged guarded vault route passed through an owned local Docker transport and native Square opened VAULTS at 0/108. The first route attempt had failed at exclusive journal creation because `/run/shots` was absent; inspected source and unchanged pose establish no memory write. A fresh attempt after creating that directory passed. The Preacher tooltip was visible, but a native tutorial covered the action row. After opening Inventory and Silver details, Circle, Start and a bounded stick produced pixel-identical frames 808/809/810. Correct focus, no dialog/helper and PINE running were recorded. No transfer request or inventory change occurred; the snapshot still equals the earlier baseline. Owned PID 191076 was stopped and a fresh unchanged client restart began. This is a setup/recovery limit, not a Store/Take or tutorial-cause proof.


### 2026-10-27 Vault token correction before transfer

The exact shared parser uses `GeneratedTokenVaultTransfer = 0x0195`, with a 19-byte request. Earlier setup prose incorrectly said 0194. No transfer had occurred when this correction was made. `vault-token-correction-20261027.json` preserves the correction, and future original request joins must use 0195 and the unchanged four operation selectors.


### 2026-10-27 completed native Vault pairs and unsupported Special route

On the single unchanged recovery client, the original native requests confirmed Primary Khvostov Store/Take operations 9a82/9a98 and Chest Lightmail Store/Take operations 9a89/9a96. Each original key and quantity 1 returned to the Titan backpack. Actual native vault views, acquisition notifications and the restored carried Lightmail agree with original requests, pre-success inventory publications and DB snapshots. Reference slots remain 93/63; ordinary returned ItemOrder values are 57/58, sources become stored-inventory, and next_item_order advances to 59. These changes are preserved and are not described as full byte restoration. Equipment/talents remain held.

The initially chosen Special Preacher sent native Store operation 9a83 and received an explicit unmapped-selector failure. No inventory changed and no request bytes were substituted. This is a genuine unsupported Special-vault behavior finding, separate from the successful four declared selectors. Existing generic Weapon/Armor selector names are broader than the observed Primary/Chest contexts and will receive a naming-only correction after the evidence freeze. See `eq-vault-roundtrip-001-result.json` and its wire summary. The healthy owned client stopped after the refreshed native armor vault showed 0/108. NAS originals are immutable, with 318 files and 155 original PNGs verified.


### 2026-10-27 Vault selector naming correction

Root reviews 130–134 accepted the four actual native action values as causal and the joined direction/legal quantity 1 contract as observational. The live Special 9a83 rejection is retained as an unsupported behavior defect. `inventory_actions.go` now names all four observed constants explicitly for PrimaryWeapon/ChestArmor and explains that these are bucket contexts. Numeric values, switch direction, status and transfer behavior are unchanged. `vault-selector-rename-provenance.json` maps all five affected AST IDs, including the comment-shifted type. Remote gofmt and four focused existing parser/inventory/DB-transfer tests passed on a new independent exact overlay; the prior check source and serving binary were preserved.


### 2026-10-27 source review and final restoration

Root accepted all 202 source contracts in the final 85 grouped roles, including seven individually named internal policy enum values and 57 current source hashes. This closes the source-definition gaps without adding visual results. `source-gap-root-acceptance-20261027.json` preserves the accepted original contract hash and supersedes pending review metadata without rewriting the historical proposals. The separate 12-row legacy case-link resolution joins exact known consumers; vendor and quest method selectors have explicit source-only dispatch contracts, without a new transaction-policy gate.

Both owned containers are stopped. Closed original traces, raw SQLite files and a consistent final DB backup were preserved before restoring the complete original disposable DB at SHA 7080bb56… and original configuration at SHA d78e67d4…. No SQLite sidecars remain, and X11 timeout/cycle were restored to 600/600. The final visual lifetime used verified quoted Null audio; the current stopped baseline is restored to Cubeb. An initial cross-mount archive rename failed before DB/config replacement. The bounded recovery verified the originals, copied and hash-checked the sidecars before unlinking, then completed atomic replacements in their destination parent. `final-restoration-receipt.json` records that boundary. No audio-cause inference is made.


### 2026-10-27 historical quest counter and native reader review

The retained September 11 originals were independently archived and rehashed. Seven same-key control deltas fully decode through the current native ELF descriptors. Original frame 3688 writes all root.5 entries as −1 with root.6 values 1/0; frame 3735 changes only root.6 to 2/50. The original quest screenshots show 1/10 and 0%, then 2/10 and 10%. Frame 3974 resets the two values to zero, but no final post-reset screenshot is retained. `eq-quest-counters-history-20260911-001-result.json` proposes only this bounded historical counter-array result. It is not current-projector, persistence, harvest or earning validation. The old initial 155-byte item body is not fully consumed by the native reader; its separate selected-reference sibling fully decodes and binds the exact key, kind and slot 282.

Current static native reader `00c5c1bc` walks the installed definition's selector list at +0x28 and reads the matching positional counter at runtime item +0x88 (root.6). It does not read the transmitted vector at +0x78 (root.5). Infrastructure re-extracted the exact 312-byte Essential Elements row: objective-definition references at +0x10 are 377/378, while value selectors at +0x28 are 447/448. Approved comments and documentation now distinguish those namespaces; no values or behavior changed. The transmitted root.5 consumer remains unresolved. The native reader contract, bounded disassemblies, original-frame decode and reproducible read-only collector are under `re-quest-objectives-001/`.

Root review 136 accepted the scoped historical paired-counter result for RuntimeItemState.Objectives only. The producer, persistence, earning, initial full-body, final reset screenshot and root.5 limitations remain unchanged.


### 2026-10-27 world weapon stat reader boundary

`re-world-stats-001/source-review.json` binds native stat index 11 to the installed Attack/STAT_DAMAGE definition and index 0 to Light/STAT_LIGHT. The exact inner manager root is the explicit child at named wrapper +8, not the wrapper itself. Its raw +0x54 and +0x20c select the global stat mapping and 12-byte stat definition table. The corresponding getters return child raw +8 and raw +4 respectively; neither offset is assumed generically.

The Attack curve stores pairs in **output/input** order. An earlier progress message listed the raw pair order as 0→3, 1→5 and so on; that is not the evaluator direction. Native `0109dbd8` and linear interpolation `00bf2020` instead map raw Attack 5→internal 1, 100→20, 200→40, 335→53.5 and 700→80. Input at or below 3 yields zero. Array header offset 2096 is distinct from first pair offset 2112. These are static source calculations, not observed damage values.

A native path converts sixteen index/value records into a 64-word cache, applies the stat curve and stores the result in a per-weapon cache at +0x318. The bounded 25-window review also found a builder that copies a cached loadout and then rebuilds all three weapon stat vectors from item definitions. The exact served-world-to-owned-cache admission and precedence remain unresolved. Root stopped the proposed runtime control at that boundary. No damage formula, visible effect, global PowerLevel rename or unit conversion was inferred. Both owned containers remain stopped; the exact source hashes, native windows and unreleased contrast plan are retained beside the source review.


### 2026-10-27 fresh roster instance palette control

Root review 139 accepted `equipment.native.item.dye_color.roster` for ItemDye.Color and Item.Dyes. Three fresh native roster avatars show the same Scoutmail upper plate dark, white and dark under Color 567/3805/567, with channel 0 and Default Shader held. Each phase has its actual 00ce request at frame 10 and complete 950-byte 80801954 character card at frame 11. The sole card difference is Color at 4.6[3].0.5[0].0.1; the entire A2 card equals A. This establishes a native palette-table selector for the qualified roster material. The inline Color comment now states that meaning without changing line positions, numeric values or behavior.

The three isolated DB clones differ only in the intended item_visual_state Color input before boot. Closed native lifetimes also differ in login/activity/session-key/resource-sequence records; all other tables are held, and the visual rows restore. No new grant, shader selection, item equip, Orbit login or gameplay action occurs. The inherited level-20/history/gear preparation is disclosed. Both owned containers are stopped. The original DB stayed untouched, and original config, launcher and disabled stale fixture request are restored. NAS `equipment/trial-005/dye-roster-001` contains 87 hash-verified read-only files, including 31 original PNGs. Full native logs and DB clones remain on the owned host.

The prior Character-menu controls remain inconclusive. Channel is held here and receives no independent causal result; MaterialVariant, peer/world rendering and public/import routes remain separate. The next source review follows the native MaterialVariant byte's requirement-list reader rather than repeating palettes. See `eq-item-dye-roster-001-result.json`, its wire evidence, the dated root acceptance and restoration receipts.

#### Dated stat source addendum: outer minimum

The inverse curve's zero result is distinct from the final materialized value. The outer `00c50ca0` caller clamps its result to the float at `002dc6f4`, bits `38d1b717`, approximately 0.0001. Thus raw Attack 1/3 produce curve output zero and materialized output approximately 0.0001. The previously stated 100/200/335 examples remain 20/40/53.5. The exact constants and both stages are now explicit in the stat source receipt. This is another static qualification, without a gameplay formula or runtime result.


### 2026-10-27 material requirement selector source boundary

The separate RuntimeItemState.MaterialVariant byte has a concrete noncosmetic native reader. The talent constructor reads the installed grid count at +0x1a and chooses a value below that count, or zero when no random selection applies. The inventory check and a node-tooltip source reader use the byte to choose a signed 16-bit material requirement-set index. The requirement iterator then exposes item kinds, quantities and flags. A display-list candidate consumes those entries, but its final visible text and an independent legal variant control remain unqualified.

The manager +0x258 grid getter resolves inner-root +0x21c, tag 80a5e1ec. Its +0x25c requirement-set getter resolves inner-root +0x214, tag 80a5e207. Both native getters return their resolved child at raw +4. These are exact bindings, not inferred from adjacent fields. Infrastructure is extracting only these explicit tables and the already owned grid index 338 after its public hash matches 267493576. The public manifest's zero maximumRandomMaterialRequirements value does not establish the native legal range.

No new build, client, field mutation or purchase has occurred. A default-zero menu observation would provide only supporting association. A minimal private projection contrast will be proposed only if the exact installed bound and requirement list supply a legal, visibly distinguishable alternate. See `re-material-requirement-variant-001/source-binding-review.json` and its bounded native windows.


#### Dated material selector size correction

The original source-lead prose called the talent state 50 bytes. The native copy immediate at 00c5453c is hexadecimal 0x50, which is 80 bytes; the selector at +0x4e lies inside it. `source-binding-review.json` records the corrected size. The selector offset, requirement readers and pending visual scope are unchanged.


#### Dated material selector source outcome and staged control

The manifest-qualified talent table index 338 matches public hash 267493576 and selects grid 80a6323a. Its native count is 4. Independently decoded node 3 step 0 selects requirement sets 286/287/288/289: all retain Glimmer 750 and Weapon Parts 16, while the third cost is 8 Spinmetal, Relic Iron, Helium Filaments or Spirit Bloom. The public zero maximumRandomMaterialRequirements value is therefore not the native constructor bound. Infrastructure preserved and explicitly superseded its preliminary property-header/activation-boundary decoding error; the corrected v2 receipt and exact source bytes are linked from the independent equipment review.

A concrete 0/1/0 cost-panel plan and narrow private typed handler are staged for root source review before build. The handler reuses the existing private ticker, exact owned-item context and ordinary owned-resource writer, changes only the full runtime item's MaterialVariant member, and commits no item or talent state. It records successful whole-write completion separately from native visibility and blocks a baseline after uncertain publication. Its source tests pin the accepted original frame 7787 runtime body and expected sole field bit, plus invalid control inputs. Gofmt parsed the source-text artifacts; no compilation, launch or field mutation has occurred. The exact XP prerequisite is being qualified offline before any preparation.


### 2026-10-27 material requirement trial: source qualified, native A unqualified

Root approved the exact installed selector range, independently checked XP prerequisite and minimal private handler. Thirteen focused guard/codec tests passed and one separate 2-CPU build produced binary 6d088618…. A new stopped clone changed only the carried Unwilling XP[0] from 0 to 12138 before boot. The original DB remained untouched. No new item, node acquisition, purchase or earned progression is claimed.

The native client reached the owned Titan, Orbit, Character and the Unwilling tooltip. Its menu also returned to Orbit during navigation. The single bounded continuous flow supplies a sharper discriminator: original step 1 shows Character immediately after Start; original step 2 shows Orbit after the following 3-second wait, before another input and with the same flow pad client. Their file times differ by 3.765 seconds. Later sticks move the Orbit cursor and Triangle opens roster, so the intended Upgrade cost A is not established. The flow was interrupted and both owned processes stopped. No MaterialVariant request or runtime write occurred; only a read-only item inspection was submitted. The field effect remains unverified, not disproved.

The exact image interval contains one empty 0x00fa heartbeat and its 0x00fb/00c8 completion. No resource, roster or selected-account replacement appears. The accepted prior Roll menu interval receives the same heartbeat completions while staying open. A later 0x02be request follows the Orbit screenshot. This identifies no distinct server publication trigger, without proving guest button edges or a controller fix.

NAS trial-006/material-requirement-001 contains 138 independently hash-verified read-only files, including 54 original PNGs and the full frozen native trace. Closed DB and complete runtime logs remain on the owned host. Original DB, Cubeb profile, launcher and expired private request are restored. Root approved one separate existing-tool observer check of a configured 0.08-second Start pulse and 5-second wait. Its two offline set/get-journaling tests passed; no emulator or common controller helper is changed.


### 2026-10-27 material requirement selector: completed 0/1/0 control

The separate recovery case reached and held a readable native UPGRADE DAMAGE panel for the same carried Unwilling Soul-09. Before baseline, its isolated stopped DB clone changed only XP[0] to the source-qualified rank-4 threshold 12138. Node 3 remained unacquired. The original default A cost was readable before publication. No purchase was attempted.

The typed private handler then published MaterialVariant 0, 1 and 0. Original screenshots 904, 906 and 908 show Spinmetal 0/8, Relic Iron 0/8 and Spinmetal 0/8. Glimmer 50/750 and Weapon Parts 3/16 stay fixed. Each leg uses the same hover-away/back refresh. Independent exact-ELF and frozen-schema decoders join original frames 472/517/570 to contexts 231/253/279 and resource sequences 61/62/63. Their 155-byte bodies differ only at field /4/5, bit 851, and A2 restores the complete A body. The only other target publication is ordinary selection frame 70; there is no intervening overwrite. Seven ordinary 02be telemetry requests occur, with no purchase/equip/use method or other resource child during the measured block.

All item, talent, balance and other non-lifecycle tables are exactly held relative to the pre-A snapshot. Only activity_sessions and resource_sequences change. Whole-write receipts explicitly distinguish publication completion from item_database_commit=false. The private clone retains its disclosed XP prerequisite; this is not an earned progression or purchase result.

The earlier unsuccessful setup remains separately recorded. In the fresh recovery, the warning dialog was accepted with a mouse click, the physical X key bitmap was empty immediately before a configured 0.08-second Start pulse, and the standard observer recorded masks 0/16/0 followed by a stable Character screen after five seconds. The failed prior Return-release command is retained as an alternative cause. This combined recovery does not prove that pulse duration alone fixed the earlier menu behavior, and overlay readback does not prove guest button edges.

Both owned containers are stopped. The original global DB, config, server launcher, game launcher and expired request hashes are restored exactly. NAS trial-006/material-requirement-002 contains 141 independently hash-verified read-only files, including 46 original PNGs and the full 362368-byte frozen trace. Private DBs, profiles, binaries and full native logs remain only on the owned host. The scoped MaterialVariant field result and concise upgrade-material requirement comment are pending independent root review. See eq-material-requirement-variant-002-result.json and its wire evidence.


#### Dated root acceptance and readiness

Root review 148 independently accepted the scoped MaterialVariant cost selector after viewing all three original cost frames, checking the 141-file manifest, and decoding the original native full bodies and trace. The canonical result is updated. The approved field comment now says that MaterialVariant selects an installed talent-upgrade material-requirement set. It changes no value or behavior. Appearance, purchase, randomization and persistence effects remain outside the accepted claim.

Both owned containers remain stopped with the original setup restored. No new runtime is planned. The compact final readiness record retains three distinct native consumer gaps: world stat 11 admission/ownership and precedence before a final visible effect, independent ItemDye.Channel sensitivity, and transmitted quest root 5's native consumer. Existing accepted field witnesses and explicit unsupported native actions are linked without broad alias promotion or repeat policy/per-asset obligations. See final-readiness.json and remaining-native-consumers.json.


### 2026-10-27 ItemDye.Channel source follow-up and proposed control

A bounded nine-window review joins the native roster card layout to the gear palette cache. The roster builder copies the full loadout, including the six Channel/Color pairs per equipment record, into the assembled representation used by 0071f46c. The 0071efe8 reader compares Channel with configured ordinals and separately range-checks and resolves Color. Ordinals 0 and 1 select distinct cache destinations. All 2380 instruction bytes match the pristine and currently qualified boot ELF. No client, build, input or mutation occurred.

The exact default armor, default cloth and accepted white-armor palettes resolve to schema 80801af4 with the same fixed layout. Their names support only these authored assets. Channel is not passed into the palette lookup, and the exact reader does not compare it with a palette role. The unexplained raw +8 difference remains a final material-consumer limit. Native validity is separate from whether the catalog authors an identical hash on both channels. The public/import hash table and native resource-hash table are also distinct domains at the same indices; the Assets lookup uses the latter.

The proposed bounded control holds the accepted Color 3805 and moves the same Scoutmail instance override from Channel 0 to 1 and back across three fresh roster clients. It needs no new serving build. The production resolver restores Channel 0's default palette while overriding Channel 1, so two resolved Color leaves change and native Channel ordinals remain fixed. This would qualify the saved Channel routing input through a joint projection; it cannot be called a sole native Channel-byte mutation. First A must independently show the known white upper plate. No palette sweep, purchase or broader appearance claim is proposed. The stopped original baseline and MaterialVariant completion remain intact. See re-item-dye-channel-001/source-review.json and proposed-native-contrast.json; runtime awaits root plan review.


#### Dated Channel plan refinement: unique native permutation

Root suggested keeping Colors fixed and swapping the two existing Channel ordinals. The exact native reader searches by Channel, so a unique 0/1 permutation has no duplicate-channel or array-order ambiguity. The preferred proposed A/B/A2 therefore keeps palette indices 3805/567/569 in fixed pair positions and swaps only the first two Channel values 0/1. Both moved palette assets have the same 80801af4 type, fixed layout and raw +8 value. The default cloth asset is separately source-associated; its name does not assign a rendered region.

This would isolate two elements of the native Channel field. The current equipment binary does not provide a typed roster-permutation publisher. The proposal specifies one narrow private ordinary-00ce response adapter, explicit typed card construction and original full-card diff guards, with no DB mutation. It needs concrete source review and explicit build approval before any execution. The prior DB-routing plan remains a joint-projection fallback rather than an additional requested trial. Runtime and the restored original baseline remain stopped. See re-item-dye-channel-001/proposed-native-channel-permutation.json.


#### Dated native Channel adapter staging

The independent channel-roster-source now contains the concrete private adapter and five focused checks for review. The only serving-source changes are a narrow 00ce branch and explicit typed-control helpers in the existing roster/card writers; missing private requests retain ordinary behavior. Three prospective test fixtures pin the original accepted card, source DB records and independent native-field oracle. All eight changed/new files are enumerated in the stage receipt. Gofmt parsed the staged source; tests, compilation, build and runtime have not run.

The prepared A vector is (0,3805),(1,567),(2,569): its fixed setup deliberately replaces cloth default 568 with armor palette 567. B swaps only the first two Channel ordinals. All Colors, pair order/count and unique active ordinals remain fixed. Prospective full cards differ only at Channel bits 1677 and 1703 and restore exactly; these are source test expectations, not observed gameplay evidence. The actual known white upper plate in native A remains a required gate.

The adapter journals planned versus successful whole-response write separately, including actual session/context, and persists consumed case IDs to prevent replay across restarts. It performs no item/talent/visual DB mutation. The original stopped baseline, prior source/binaries and MaterialVariant acceptance are preserved. See re-item-dye-channel-001/adapter-review.json and private-overlay.patch.


### 2026-10-27 native Channel attempt 001: A sensitivity gate absent

Five private checks and four existing roster checks passed, and one isolated 2-CPU build produced binary 6417bd28…. Three identical DB clones were prepared without item, visual, talent or progression mutation. Only A was activated. Its actual ordinary 00ce response at frame 11 carried the exact 950-byte prepared card, with the intended native pairs (0,3805),(1,567),(2,569). The writer acknowledged completion separately from item_database_commit=false.

The original hovered Titan preview is clean, but its upper chest plate remains dark, including after one bounded three-second neutral settle. The required white A gate is absent. B and A2 were never activated, and no Channel permutation was sent. Both owned containers stopped and all original setup hashes were restored. Only four lifecycle/session tables changed in A; every other table stayed equal to the closed source, and both unused DBs are exactly held.

Independent ELF decoding compares the complete current roster against the accepted white case 867. The sole card difference is chest pair 1 Color 568 to 567; character key, kind/model, shader, appearance, all other gear and the account roster body match. The native account roster enumerates only the target Titan; its sole tile and hover identify the same Exo Male at level 20 / Light 1. No Log In or memory-level renderer-object identity is claimed.

Both original streams publish the same later account resource at frame 14, schema 80801803, with an identical full 9558-byte body. Neither contains selected/world/runtime-item children or another target-key occurrence outside 00ce. A different later item-palette publication is excluded in these streams, while internal material/cache precedence remains unresolved. No Channel meaning, palette-role cause or field disproof follows from the A-only setup outcome.

NAS trial-007/native-dye-channel-roster-001 contains 68 independently hash-verified read-only files, including ten original PNGs and the full closed trace. The revised source-only proposal retains the exact accepted white vector (0,3805),(1,568),(2,569), then swaps only the two Channel ordinals. It removes the extra palette replacement; no new source/binary mutation or runtime has occurred. See eq-native-dye-channel-roster-001-result.json and re-item-dye-channel-001/revised-white-baseline-plan-002.json.


### 2026-10-27 revised native Channel attempt 002: qualified inputs, inconclusive visible effect

Root approved the minimal revised adapter, nine focused checks and one isolated 2-CPU build. All checks passed. Three byte-identical disposable DB clones used the same new binary and qualified custom RPCS3/Vulkan/LLVM settings. The quoted Null audio prerequisite was held; every original native log reports Backend: Null. Phase B alone needed bounded recovery of its owned stale X99 lock/socket before boot. No keyboard press, game-memory assistance or emulator modification was used.

The revised A is the exact root-139 white card: pairs (0,3805),(1,568),(2,569). Only the first Color is prepared before A, replacing ordinary 567 with the accepted white 3805; the DB is unchanged. The original clean roster preview and standard Titan hover show the required white upper plate. B swaps only the first two Channel ordinals, keeping Colors, pair order, cardinality and all other card fields fixed. Its clean preview still shows a white upper plate. Fresh A2 restores the original vector and again shows the white plate. No clear visible Channel effect is demonstrated; no further palette sweep was attempted.

Independent exact-ELF decoding of each original 00ce response at frame 11 confirms sole Channel changes at body bits 1677 and 1703. The full 950-byte A2 card and every other roster child equal A. Each complete stream contains the same later account resource at frame 14, with an identical 9558-byte body; no selected/world/runtime equipment publication follows. Each leg has a separate planned/acknowledged whole-response receipt. Every non-lifecycle DB table is held. Only activity_sessions, login_sessions, login_session_keys and resource_sequences change.

Both owned containers are stopped. The original global DB, Cubeb config, both launchers and expired request are restored by exact hash, and the dedicated request/journal are sealed and removed. NAS trial-008/native-dye-channel-roster-002 contains 110 independently hash-verified read-only files, including 30 original PNGs and all three frozen traces. Private DBs, profiles, binaries and full runtime logs stay on the owned host. See eq-native-dye-channel-roster-002-result.json and re-item-dye-channel-001/native-channel-002-evidence.json.

This is a scoped inconclusive visual result, pending independent root review. The source-qualified Channel cache reader remains distinct from final renderer/cache admission and material sensitivity. The normal DB Channel resolver was not mutated. No unused-field, body-region, all-channel, menu/peer/gameplay or API claim follows. MaterialVariant root 148 remains complete; world stat 11 and quest root 5 were not expanded during this block.

Root review 153 independently accepted that scoped inconclusive classification after checking the original images, hashes, complete native cards and other-child controls. It does not promote Channel to a visible field result. No further Channel sweep is planned.


### 2026-10-27 ItemOrder two-cell control and restoration

Root approved a no-build control using the existing carried Khvostov 7G-02 and Trax Callum II. The first setup stalled before both target tooltips became readable; no B or A2 was activated. Its original controls and closed evidence are preserved as a setup limitation. The single unchanged recovery then qualified both names and drawer cells. Phase B changed only their two saved ItemOrder cells from 57/40 to 40/57. Fresh A2 restored 57/40. Khvostov and Trax visibly exchange their two drawer cells and return, while four sibling entries retain their cells. No equip, use, transfer, grant, stack touch, purchase or counter allocation occurs.

Independent exact-ELF decoding of the original complete selected bodies at frames 40, 64 and 44 finds only the two entry field-3 differences at reference slots 93 and 95. The entire A2 body equals A. Reference slots, keys, kinds, counts, flags, equipment and the independent NextItemOrder header 59 are held. The visible result is scoped to those existing instances and drawer; the global comparator formula, subtype/rarity precedence and header's separate visible allocation effect remain unresolved.

Sparse selected participation and clock publications differ normally, and compact activity Join field 4 varies. No later reference publication overwrites the measured pair. All other S7b child hash multisets match, but complete-stream equality is not claimed. The account login timestamp and four lifecycle tables change normally; all other semantic DB fields are held. A later neutral movement stalled only after both A tooltips were captured, so A has no unobscured neutral-grid control. Original unintended hovers and all controller limitations remain explicit; there is no input-mode, audio or stall-cause claim.

Both owned containers are stopped. The original global DB, Cubeb config, launchers and expired request are restored by exact hash. Immutable NAS trial-009/reference-item-order-002 contains 313 independently verified read-only files, including 123 original PNGs and all closed traces from the measured phases and initial failed setup. Databases, profiles, full logs and binaries remain private on the owned host; no local media was written. See eq-reference-item-order-002-result.json, re-reference-order-001/archive-verification-002.json and review-extraction-002.md. The scoped positive result awaits independent root review. No naming or serving-code change is made, and no new runtime is scheduled.

Root review 157 independently accepted the scoped ItemOrder effect after decoding all three complete selected bodies, every sparse selected update, compact activity non-Join fields and the other 46 child multisets. It also checked eight original image hashes and viewed the six named tooltips and two unobscured grids. The canonical case and current investment note now link that review. NextItemOrder remains a separate source-qualified allocation header, held at 59 in the accepted control; no visual header effect is promoted.

A subsequent read-only join reuses the accepted Vault originals. Prior selected frame 9383 has header 57; actual Khvostov Take 9443 publishes reference order 57 and header 58 at frame 9445 before success 9446. Prior selected frame 9548 has header 58; Lightmail Take 9622 publishes order 58 and header 59 at frame 9624 before success 9625. The current transaction's reference rebuild and allocator match those exact numbers. This is a source/native-wire allocation association, with the existing visible returned-membership context. No new transaction or independently controlled header effect is claimed. See re-reference-order-001/next-item-order-source-association-001.json and original-vault-allocation-join.json.

The next bounded quest-source check found a native paired-vector default writer. The item constructor resolves installed definition +0x28 and calls 00c5a0a0, which copies selectors to runtime +0x78 and default counters to +0x88. Both instruction windows match the pristine and qualified boot ELF. This is a writer boundary, not a recovered transmitted-root-5 journal reader. The qualified visible getter still uses installed selectors and runtime root 6. See re-quest-objectives-001/selector-default-writer-followup-002.json. No runtime, build, item mutation, additional counter contrast or Ghidra project change occurred.


### 2026-10-27 source association batch 001

Infrastructure assigned 53 exact remaining source fields covering typed talent upgrades, subclass XP awards, dismantle requests and salvage, Cryptarch sales, relic talents and turn-ins. The proposals trace actual production dispatch and current item/talent/reference/progression publication through 12 consumer groups and 29 hashed source files. Every assigned ID is present once, all declaring hashes match the assignment, and proposed shared runtime case IDs exist. These are source-only associations pending independent integration; they do not change native or root result statuses or create per-policy/per-asset trial obligations.

The review retains several explicit nonvisual boundaries. Cryptarch RewardProxyKind is loaded package provenance with no production behavior read and does not identify the granted equipment. Dismantle Glimmer and Marks remain reserved zero outputs. MinimumGridRank is source/load validation metadata, while the live Exotic branch compares Grid, Progression and MinimumXP. Relic SourceTag is provenance checked for length. Subclass XP Before and After are receipt snapshots; native publication reloads current persisted XP. Distinct relic switching, reset availability, Gunsmith progression and Cryptarch sale routes receive no visual promotion from shared serializers. See source-association-001-proposals.jsonl, source-association-001-evidence.json and source-association-001-summary.json. JSON/Python parsing, exact ID/source-hash checks and git diff --check passed. No runtime, build or serving-source change occurred.

Root's source review requested two explicit refinements. The relic catalog loader restricts its HistoryFlags to character history, while the DB helper still resolves and passes each exact returned Scope and SourceSlot rather than treating a runtime ID as a slot or assuming a general scope. SwitchOnly now targets its own existing pending source case for native 0322; it is not dropped or merged into the accepted Lift 0321 path. Target validation permits that own pending source case alongside the shared runtime cases. No dynamic/root status changes result from these corrections.

A further graph correction removes visual target aliases from eight non-forwarded fields: RewardProxyKind, SourceTag, MinimumGridRank, subclass receipt ItemKey/Before/After, and reserved zero Glimmer/Marks. Their exact supporting/provenance/receipt/dormant roles remain documented. The guarded currency branches lead to account balances, not material stack or dismantled-item identity. Group references now describe surrounding materialization context explicitly; each proposal row's own target list determines its source association. No metadata-only occurrence inherits a visual pass from that context.

Root accepted the corrected 53 source associations after checking all 29 source hashes and direct readers; the global source ledger reached 2181. The acceptance record is source-association-001-root-acceptance.json. This adds source coverage only, with no new native visual result.

A bounded continuation followed every direct executable-section branch to the native value-merging helper 00c5a0f4. Its four callers were inspected in five exact instruction windows, all 888 bytes matching the pristine and qualified boot ELF. The two item-counter merge loops again read selectors from the installed +0x28 list and values from runtime +0x88/root 6. The other callers supply a definition-derived constant or an argument/computed value. No transmitted root-5 reader or sensitive widget was recovered. Indirect calls and other helper families remain outside this check; no global absence or unused-field claim follows. See re-quest-objectives-001/selector-merge-reader-boundary-003.json. Runtime remains stopped, with no new counter contrast or broad quest-policy trial.


### 2026-10-27 unchanged World weapon-stat source canary

Root approved one read-only canary using the unchanged ordinary baseline server, the existing prepared level-20 Titan and equipped Marshal with saved PowerLevel 2. Stopped orchestration first refused launch because the owned X99 display was unavailable. After verifying the absent old Xvfb PID, preserving the old lock bytes, installing the existing launcher prerequisites only in the owned client, and proving actual Xvfb socket ownership, Python imports and runtime hashes, the full pre-game gate passed. The sole game launch used the custom RPCN34 runtime, Vulkan and LLVM PPU/SPU. The effective audio backend was the explicitly quoted Null setting; no audio or stall-cause claim follows.

The actual native descriptor reports codec 808017fd and stride 0x908. The distinct static registered-class word is 808017dc; the original exact codec guard remained unchanged. Orbit has no active player records, so the approved ordinary Tower admission branch was used. In Tower, the exact character key, equipped Primary key, pool index, generation, descriptor and readbacks passed. Original full World frame 66 contains stat 11 = 2 and fifteen other pairs; the entire vector equals the received native World and owned assembled Primary vectors. The only later matching World child, frame 421, contains field 2 and does not overwrite the loadout. The materialized Primary float at player +0x1b90 is 38d1b717, approximately 0.0001, with the matching item key and every sampled value held.

This is a source/runtime association, not a field-effect trial. The number agrees with the recovered inverse Attack curve and outer minimum, but one unchanged sample does not prove causal propagation, recomputation, rejection, universal precedence, tooltip Attack or damage scaling. No stat write, equip, purchase, grant, target action or damage cohort occurred. Both owned containers are stopped and all original global DB, config, launchers and expired-request hashes are restored. The exact item, complete talent JSON and character tuple remain held; native account preferences, login timestamp and lifecycle tables changed normally. SQLite backup row/schema equality is proved without assuming byte identity.

Immutable NAS trial-010/world-stat-source-001 contains 84 independently verified read-only files, including the full original trace, sampled source, original admission images, runtime log, source decoder and closure/restoration receipts. Private DBs remain on the owned host. See eq-world-stat-source-001-result.json and re-world-stats-002/original-stat-source-join.json.

A bounded source continuation identifies a concrete component-copy adapter, not only matching offsets: 004a4d58 resolves the item component and 002e9248 copies its materialized key, attributes and +0x318 float. The same component selector is read by 002e46d0, which converts the float to an integer after multiplying by 10000, and by callback 00305944, which adjusts output +0x18/+0x1c. Eight exact instruction windows, 2336 bytes, match the pristine and boot ELF. The current active-weapon source admission and the final output consumer remain unresolved; no damage formula or human callback name is inferred. Cached Ghidra metadata has missing functions and a save-helper truncation, so raw words are preserved as the authority. See re-world-stats-003/source-review.json. No new runtime or stat contrast is scheduled.

Dated namespace correction: the authoritative native GUID index identifies 808017fd as the actual type for token 30d274d2 and 808017dc as its parent/base. The earlier paragraph and initial namespace receipt called that parent word a registered class; that label is incorrect. The live descriptor and unchanged exact guard both use 808017fd. Original frozen artifacts remain intact, with the correction in re-world-stats-003/type-index-namespace-correction.json. The source accessor hashes likewise identify actual types 808023c2 and 80802887, both derived from 8080065b; parent words are not substituted for actual types or wire codecs.


### 2026-10-27 exact weapon method identity and nonjoining property correction

The configured Marshal component contains the exact method reference (80802207, 100) at runtime +0x844. Native initializer 00971450 binds that class to registry row 018c08f4, whose method table resolves index 100 to callback 00305944. Its neighboring method 99 copies the configured reference. The complete straight-line base-preservation segment and getter, 3836 instruction bytes, match the pristine and qualified boot ELF. This is an exact installed reference and native code identity, not proof that a shot selects the callback or that stat 11 has a visible damage effect.

A separate correction preserves the earlier source receipt while retracting its next-property join. Whole-entity lookup 00147340 and local component-property lookup 001fa21c are distinct. The Marshal whole-entity 9fb9b3cc export is a float4 expression component with method choices 4 through 10; it cannot establish the local caller's producer or select weapon method 100. The exact 1939b49e provider getter and max-two append writer remain qualified. The installed local context registers its own method 14, a separate route. See re-world-stats-004/method-property-nonjoin-correction.json and weapon-method-registration-source-receipt.json. No new runtime or source behavior change occurred.

The bounded method-14 continuation reaches an admitted script receiver and numeric handler selector 0x20. It does not select the weapon callback: the context dispatcher passes output in r5, while 00305944 takes its output pointer from r6. A separate existing method wrapper preserves r6 and has one direct caller using a record +0x64, but that producer is not joined to the installed weapon reference. Reading the context receiver alone would not close this gap, so no new client was started. Ten additional native windows match the pristine and boot ELF; see re-world-stats-004/context-delegation-source-boundary.json. The existing owned cache observation remains a source/runtime association only.


### 2026-10-27 owned Marshal base-method configuration and read-only sample

The precise generic r6-output reference lead was followed through its actual direct caller. Its constructor clears the relevant +8 branch and uses a separate client reference manager; that path does not establish the Marshal producer. The exact installed weapon root instead exports interface 95681843. Getter 99 returns the configured method 100 reference, and provider method 7 enumerates that interface into its distinct base list. The materialized item accessor returns component +0x20, keeping the key at component +0x38 and rating at component +0x338. Twenty-one instruction windows and thirteen bounded data windows match the pristine and qualified boot ELF. See re-world-stats-005/owned-base-method-source-join.json.

The approved unchanged Tower canary uses the same level-20 Titan, saved PowerLevel 2 Marshal and ordinary server binary. Original World frame 52 contains stat 11 = 2 and the full sixteen-entry vector; it equals both guarded native vectors, with no later loadout overwrite. The exact equipped component and provider base list hold the identical relocated method 100 reference. Player +0x1b90, item +0x338 and provider +0x68 all contain 38d1b717. Every ownership, type, generation and sampled readback guard holds. The weapon is stowed and provider cache mode is 3, so this is a configuration/cache association rather than callback execution or a visible Attack result. No shot, stat write, guest call, equip, grant, purchase or memory assistance occurred.

Initial orchestration refused before game launch because it incorrectly expected the Go executable at container PID 1. A targeted correction qualified Docker init and the exact owned Go PID, binary, DB and fresh trace arguments. The first screenshot also refused without explicit full-screen permission; later original frames qualify the actual native roster, notifications, Orbit and Tower admission. The custom RPCS3 runtime uses Vulkan and LLVM PPU/SPU; its original log confirms quoted Null audio. No input, audio or stall-cause conclusion follows.

Both containers are stopped and all five global baseline files are restored by exact hash. The source DB hash and held item, full talents and character tuple remain unchanged. The closed SQLite backup has equal rows/schema; normal preference, timestamp and lifecycle differences are disclosed. Immutable NAS trial-011/world-stat-provider-source-002 contains 67 independently verified read-only files. See eq-world-stat-provider-source-002-result.json and the original-provider-source-join and closure receipts. The next source boundary is the exact mode-3 inherited-output route and its final damage/UI consumer; no effect trial is scheduled.


### 2026-10-27 inherited output and installed rating-scaling continuation

The exact mode-3 route does not bypass the child weapon base list. Native 0044f93c passes the child provider and its destination through 0044f648 and 0044d7e4. Native 0044e090 first copies the upstream output, then applies upstream modifiers, the child context adjustment and the child base list through 00974318 with the correct r6 destination. The live selected method-100 reference is therefore source-reachable on this route. Actual callback execution during a shot remains unobserved.

The retained damage-interface receipt already binds global 018f1628 and GUID e52389ae to native interface 8080206f and concrete impulse handler 00436398. The handler copies the impulse description and reaches target-relative scaling through 00442210 and 0045d128. Native 0045c2a0 selects positive incoming description +0x1c before its fallback fields, applies conditional bounds, and 0045cb90 interpolates the installed scale arrays. Eighteen bounded windows, 7376 bytes, match the pristine and qualified boot ELF. Three cached Ghidra queries report no existing function; this is an analysis-cache limitation, not consumer absence. Raw instructions remain the authority.

A metadata-only lookup among the 20 manifest-registered global packages finds one exact ref-808024f4 resource, 80b1a005, in client_startup_globals package 018d. Only that 3920-byte payload was extracted; its five registered headers and one compressed block verify without issues. Its native fixed type size is 504 bytes, which is not the complete payload extent. The current initialized resource handle has not yet been sampled. The candidate supplies two 101-value scale arrays and a 1-to-2 classification section whose first bound is -10. Under that source path, incoming rating is capped to target rating +10. Raw Attack 100 and 200 may therefore become the same capped input against a low-level target.

The proposed raw pair 5/100/5 uses explicit installed inverse-curve points 1/20/1 and avoids that particular collapse. This is a source-supported sensitivity argument, not a complete damage formula or observed effect. The proposed ordinary Refinery Shank single-shot context requires current scaling/override checks, exact target ownership and rating, stable full initial Body, one-round ammo decrement, original readable damage/bar frames and independent sole-stat publication before any measured result. No enemy writes, generic fixture endpoint, new asset sweep, runtime or build occurred. See re-world-stats-006/inherited-output-and-scaling-source.json, installed-scaling-source.json and proposed-attack-sensitive-contrast.json.


### 2026-10-27 private Attack projection preparation and offline checks

Root reviewed the narrow typed producer delta: after ordinary weapon-vector assembly, it validates the fixed owner, Primary key, kind, saved PowerLevel, complete talents and baseline vectors, then changes only native Primary stat 11 to raw 5 or 100 for the explicit A/B/A2 request. Stored PowerLevel and item creation, required and quality inputs remain unchanged. The immutable per-server request is bounded and the builder journal is protected by a mutex. It records builder_output_only, never a sent/delivered acknowledgement; ordinary original writes and guarded received/cache reads remain independent future gates.

The first focused run rejected a false setup assumption: the source DB projects all three weapon tables despite the Tower sample materializing only Primary. Full ordinary reprojection already matched the original body. The revised helper validates the exact original Primary, Special and Heavy tables and still mutates only Primary stat 11. The failed run and exact guard correction are preserved; root reviewed the corrected helper. The complete test fixture now uses the actual 41 item/talent records and 127 progression slots exported read-only from the unchanged source DB.

All five private tests and both existing World-stat regressions pass. Independent pristine-ELF decoding of the complete 1616-byte outputs confirms that only Primary stat 11 differs from the original, as raw 5/100/5, with exact A2 restoration. All other original fields survive ordinary projection. One isolated 2-CPU build passed; binary SHA256 is 75f81863bbfd1d6af099532569b8f67c811b1e96e3083055fdfcbea380979347. The clean baseline source digest, exact delta, fixture provenance, all source hashes, logs and receipts are retained under re-world-stats-006 and native attack-probe-staging-001. The Go slot is released. No runtime, source delivery, stat effect or damage result follows from these offline checks. A runtime source/target preflight and an individually bound nonlethal one-round ordinary A hit remain mandatory before B.

October 27: the first Attack A setup closed with no shots or B. Original World stat 11 = 5 matches the assembled vector; exact-key materialized item/player/provider rating = 1.0. The corrected read-only scaling sample matches the installed asset and default overrides. This is source/cache evidence only. Gray Lair availability prevented combat calibration, while ordinary Tower admission worked. Originals are immutable and native/NAS hashes agree; see `re-world-stats-006/setup-A-result.json`. Root authorized one disclosed history 71 true preparation before fresh measured legs.

### 2026-10-28 scoped native Attack result

Root review 181 independently accepts the World Primary `NativeStat.Value`
control at installed Attack index 11. Raw values 5/100/5 produce ordinary white
single-round damage 21/66/21. Three same-owner delayed reads in each leg show
Body 0.8149844408/0.4155730605/0.8149844408 from full initial Body. The complete
World bodies differ only at that value, and A2 restores A exactly. The full
155-byte runtime item, complete talents and seven named inventory/currency
tables are held. See `eq-world-attack-native-001-result.json` and
`world-attack-root-independent-review001.json`.

The saved `PowerLevel` stays 2 and is not causally promoted. Index 11 is held
and source-qualified; its named Attack association is observational. No other
index, tooltip unit, universal formula, linear scaling, weapon or target is
claimed. The first A2 lifetime in `lair-baseline-005/phase-A2` is explicitly a
zero-shot motion-read refusal. The accepted A2 uses an identical fresh fixture
in `lair-baseline-006/phase-A2`; no health rewind or weakened guard occurred.

Both owned containers are stopped, the two active private requests are removed,
and all five original global files restore by exact hash. NAS
`equipment/trial-017/world-attack-cohort001` verifies all 743 listed files,
309,502,730 bytes, with zero mismatches; copied originals are read-only.
`re-world-stats-006/archive-verification001.json` records the full verification.
No further runtime is scheduled.


### 2026-10-28 Results outer Quantity control

The scoped owned-material trial visibly changes the Activity Rewards tile count
from 2 to 3 and back to 2. The same Weapon Parts instance retains inventory
stack 3 and selected-reference Meta0 3 throughout. Its complete embedded
155-byte RuntimeItemState and Kind remain fixed. Pristine native decoding of
all 101 original F15 records finds exactly the three nonempty reward
publications at frames 467, 862 and 922. Only outer Quantity differs inside
the reward row; the independent clock member advances. The restored reward
row equals A exactly. Formal root acceptance is pending; see
`eq-results-quantity-001-result.json`.

Trial 001 stopped before any Results or Quantity request because the actual
Restoration node had no tooltip. Trial 002 reused the previously qualified
own-account typed access helper for only source slots 42 and 527. All other
profile members and rows stayed fixed apart from the character update
timestamp. This is disclosed unearned access preparation. The first Results
A image was too early; later normal settlement showed readable count 2, and
ordinary L1/R1 demonstrated the Advancement and Activity Rewards pages.
Measured B and A2 use the same bounded page cycle and settlement.

The explicit empty-vector cleanup and captured Playing restoration were
acknowledged. Both owned containers are stopped and all five global baseline
hashes restore. The compact NAS bundle at
`equipment/trial-018/results-quantity001` independently verifies all 54 files
(3,919,300 bytes), manifest SHA256
`17a27c626945bd43b14386efb1be0b534b1b8d01e83655ddb1b544b470ff9377`.
There is no earned reward, delivered amount, inventory stack mutation, other
item/category/value or final native CUI getter identity claim.

Root review 183 now independently accepts only outer `missionRewardItem.Quantity`
for this scoped count display. It verified the 54 sealed files, all 101 native
F15 records, original images and held embedded state/reference. Canonical,
runtime and remaining-consumer links are saved; no further run is scheduled.

Root 183 canonical-link correction: this exact AST field already belongs to
`presentation::missionRewardItem.Quantity`; equipment is the executor. Current
owner/result/runtime/remaining links now target that existing field. The sealed
bundle keeps its original initial label and hash. See
`re-results-quantity-001/canonical-link-correction183.json`. No duplicate field
or additional visual pass is introduced.


### 2026-10-28 transmitted quest root 5 source boundary

The exact previously unresolved computed-value route is now bound: the caller
passes nested talent state, its Grid resolves installed expressions, and
00c5d5c8 evaluates them over a freshly zeroed flag/scalar context. It does not
consume the transmitted root 5 array. Current named Go occurrences initialize,
copy or encode/decode that array. The qualified journal/completion reader
continues to use installed selectors with received root 6 counters.

No separate visible root 5 consumer or transaction oracle is recovered. This
is a bounded source finding, without an unused-field claim or another runtime
proposal. The precise missing edge is a non-codec reader of received keyed-item
bytes +0x78 through +0x87. See
`re-quest-objectives-001/selector-computed-route-boundary-004.json`; all 31 source
artifacts verify on NAS (72,477 bytes). Both owned containers stayed stopped.


### 2026-10-28 selected grenade source and reviewed private control

The new bounded source pass separates selected ability triples from acquired
node counts and their derived World companion. The installed Striker choices
are node 15 / pattern 32 (Flashbang) and node 16 / pattern 23 (Pulse). The
earlier tentative Lightning label was corrected from the pinned manifest
before any runtime. The exact 38-entry native pattern table and loadout
materializer are now bound; the configured asset hashes differ, while the
other six row words are identical. See
`re-talent-gameplay-consumer001/source-review001.json`.

Root reviewed the narrow item-only 15/16/15 publication and the separately
labelled direct-World fallback. The private helper permits only explicit
`publish`, requires exact owner/item/grid/source hashes and blocks uncertain
whole writes. Ten focused tests pass after supplying the retained historical
fixture needed by the existing World regression. Pristine native decoding
finds a sole selected-node leaf in the complete item control or a sole pattern
leaf in the complete World fallback; each full A2 restores exactly. The
private build is `c6c432a1351fe1f4cc74086e5907d4482a640594d208cc20310fede12180d173`.

The next step is the authorized fresh fixture and actual grenade throws, with
XP/acquired nodes prepared before A, natural recharge and original HUD/video.
Both containers remain stopped at this entry. No gameplay field acceptance,
Nodes/XP/perk promotion or ability effect is inferred from these source and
codec checks.


### 2026-10-28 selected grenade trial closure

The owned Lair trial completed and is stopped. The item-only 15/16/15 control
changes one original 155-byte Striker publication, while the received World,
assembled and materialized grenade patterns remain 32 after both immediate and
settled checks. No B grenade was thrown on this route. This is a scoped
application observation, without an absent-consumer or generic precedence claim.

After exact item restoration, a separate World-only 32/23/32 control produces
ordinary Flashbang, Pulse and Flashbang throws. Each measured phase starts with
a full blue HUD icon, consumes it with one actual PS3 L2 pulse and retains
continuous video plus same-owner native brackets. The complete 1616-byte World
bodies differ in only the slot 0 pattern and restore exactly. The named catalog
`TalentStep.AbilityPatterns` supplies a source/name association; this gameplay
result belongs to supporting case `equipment.native.talent.world_grenade_pattern`.
It does not causally promote the held catalog, item Abilities, Nodes, XP or perks.
Independent root review is pending in `eq-selected-grenade-001-result.json`.

The initial read-only guard correctly refused the mistaken assembled offset
+0x1258; +0x840 plus +0x418 is +0xc58. Seven exact pristine instruction words
also verify the separate materialized +0x21dc copy. The first L1 pulse used the
wrong platform mapping and threw nothing; the existing PS3 route documentation
corrects the ordinary grenade button to L2. Both attempts remain setup-only.
Neither required a restart or a field-effect claim.

Normal selection at 09:51:57 created an unrelated Talk to Zavala quest before
all throws, advancing the inventory allocation header from 59 to 60 and
rewriting reference timestamps. Existing item/talent rows and reference semantic
cells remain held. The final character profile also differs at native_values[48]
(0 to 100). The preparation clone, measured publications and final DB are
therefore distinct; no blanket DB equality or earned progress is claimed.
The failed whole-table closure checks and exact settlement delta are retained.

All 291 closed files (160,346,606 bytes) independently rehash on NAS at
`equipment/trial-019/selected-grenade001`; the manifest SHA is
`00db33684442b0df1f1a1e3428a37eaf974db9f38168aa758595e7fa74d9a17e`.
Originals are read-only. Both owned containers are stopped, all five global
baseline hashes are restored, the active request is closed and source DBs are
unchanged. No further runtime is requested by this entry.


### 2026-10-28 root 185 grenade review

Root independently accepted only supporting case
`equipment.native.talent.world_grenade_pattern`, with no source IDs or invented
Go field. The catalog `TalentStep.AbilityPatterns` remains a source/name
association; item Abilities, acquired Nodes, XP and perks receive no causal
promotion. Root verified all 291 files, the three original videos, complete
native item/World controls and six current-owner brackets. Sparse frame 82
omits the build child; absence does not mean zero.

B at two seconds has transient green/purple/white renderer corruption that
obscures the launch animation. The later persistent Pulse field is readable.
This artifact is not intended retail appearance, and wall-clock video does not
establish pulse frequency or duration. Within each throw, pose reads match;
across phases, angles/quaternion are held while position settles by up to about
0.000437 metres. The ordinary admission quest/header/reference changes and final
profile delta remain explicitly disclosed. See
`world-grenade-pattern-root-independent-review001.json`.


### 2026-10-28 isolated Nodes editor control

The ordinary baseline server publishes the same Striker item with only
`Nodes[16]` changed from 1 to 0 and restored to 1 across fresh disposable
clients. Pulse Grenade has no action prompt in A, a green ring and `X Swap`
in B, then no action prompt again in A2. No node Cross, purchase, switch or
gameplay action occurred. Complete original item bodies differ only at bit
625 and restore exactly; full selected and World bodies match in all phases.
The initial editor stall is an excluded setup attempt; one identical fresh
A recovery succeeded.

This verifies the editor state in the disclosed prepared context, subject to
independent root review. It does not verify acquisition semantics. A and A2
contain both Flashbang and Pulse node bytes set to 1 while the stored ability
and World select Flashbang. Our current purchase code permits that state, but
this does not prove native legality. The native classifier explicitly consults
same-set siblings. The original plan's legal unselected-acquisition framing
is withdrawn; no production mutation policy or field name changes follow.

See `eq-talent-nodes-001-result.json` and
`re-talent-nodes-001/editor-source-review001.json`. All 287 trial files
(108,228,958 bytes) independently rehash on NAS at
`equipment/trial-020/talent-nodes001`, manifest SHA
`83dbc10597c25121f3261161a493e35267dbcd23b2066af3d6200234b1b86acc`.
Originals are read-only. Both owned containers are stopped and all five global
baseline inputs are restored.


### 2026-10-28 root 187 Nodes editor review

Root independently accepted the sole `Nodes[16]` editor effect after checking
all 287 sealed files, the three original Pulse tooltips, nine complete native
bodies and every target item row. The canonical is
`equipment::sym_0dfe23e5ae17686eb79763c3`; the scoped case is
`equipment.native.talent.nodes.pulse_editor_prompt`. Both-nonzero A/A2 legality
and the acquired-step interpretation remain unresolved. The existing source
comment and all purchase/switch behavior are unchanged. Follow-up is bounded
to the native same-set classifier and retained original action evidence. See
`talent-nodes-root-independent-review001.json`.


### 2026-10-28 native same-set source correction

Root independently decoded two retained hardware Striker switches from
`20260730-222358`: requests 45126/51732 and successful replies 45129/51736
join Nodes-only updates 45128/51735. The old alternative is cleared and the
new one set in both observed sets. The full item identity and installed node
sets match. This is source interpretation, without another visual ledger row
or a grenade-specific switch claim.

The approved `TalentState` comment now describes native step state, with
same-set clearing and separate sequential progress. The current subclass
SwitchOnly refusal and purchase sibling-retention risk remain explicit,
unfixed policy findings. See `talent-nodes-source-root-review002.json` and
`re-talent-nodes-001/same-set-policy-review002.json`. The 12-file retail source
bundle independently rehashes on NAS at `equipment/trial-020/talent-nodes-retail002`
with manifest SHA `71494989e2f1c3a51d195fa72111516cd456fc8f0e4fca1357b915e93cdd53f0`.
Both owned containers remain stopped.


### 2026-10-28 isolated own-roster stat0 value

A private typed roster control changes only the received cached stat 0 value
from 1 to 42 and back to 1. Both yellow Light labels on the ordinary Titan
roster show 1, 42 and 1; level 20 stays fixed. The three original 950-byte
cards differ at one value leaf, and every complete A2 resource child equals A.
DB Light remains 1, with character, item, talent, equipment, visual and currency
tables held. Ordinary login, activity-session and resource-sequence rows differ.
The avatar has rendering artifacts, but both numeric labels remain readable.

This is supporting native case `equipment.native.roster.stat0_value`, with no
source IDs. The P3 writer uses a local scalar derived from `c.Light`; it does
not instantiate `investment.NativeStat.Value`. The held `NativeStatLight = 0`
code is only a name/source association. Generic Index/Value, DB Light units,
World stats and combat receive no promotion. Independent root review is pending.

See `eq-roster-light-stat0-001-result.json`. All 177 closed files (57,736,090
bytes) independently rehash on NAS at `equipment/trial-021/roster-light-stat0-001`,
manifest SHA `1194a4fe09fbad9ae655dba3b09cb6c5591de7af16e0d3deb1977c18c67145e4`.
Originals are read-only. Both owned containers are stopped, all five global
baseline hashes are restored, and the private request is closed.


### 2026-10-28 root 190 own-roster review

Root independently accepted only `equipment.native.roster.stat0_value`, with
`source_ids=[]`. It rehashed all 177 originals, viewed the three primary PNGs,
decoded complete cards from each original trace, independently compared six
held DB tables and checked whole-write journals and cleanup. The received
stat 0 value is the sole card delta, and the complete A2 response equals A.
The held `NativeStatLight = 0` name remains a source association; generic stat
fields, World/remote consumers and DB units are unpromoted. See
`roster-light-stat0-root-independent-review001.json`. Runtime remains stopped.


### 2026-10-28 ordinary Cryptarch sale observation

A disclosed offline `Store.GrantItem` prepares one unlocked Leg Armor Engram
for the owned Titan. The normal server then serves the ordinary Rahool UI. Its
readable tooltip shows Encrypted Engram, cost 1/1 and X Decode. One actual Cross
sends native 0385 with Vendor 17 and Sale 113. The committed exchange consumes
key `60000019d457b346` and publishes the tombstone, new Agema Type 1 key
`60000019d457b347`, and its reference in slot 75. The Decode panel disappears;
the unique new Agema Type 1 tooltip is readable afterward. No equip or second
purchase occurred.

This is observational evidence for the exact ordinary sale route. The primary
named case is `equipment::sym_2c6bf0d1412ba199e3f08e1f`,
`VendorPurchaseRequest.Sale`. Held Vendor and catalog addresses/cost kind remain
source associations. There is no synthetic selector mutation, all-sale result,
retail roll-weight claim, earned input or independent item-stat result. The
short setup recording ended before Cross and supplies no action/toast evidence;
original pre/post panel and output tooltip frames provide the visual join.

The historical October 4 transaction was independently recovered through its
original request, full item/selected bodies, tombstone, DB receipt and matching
binary. Its readable UI originals were unlocated, which is why this fresh
ordinary visual observation was needed. See `eq-cryptarch-sale-001-result.json`.
All 107 closed files (57,087,416 bytes) independently rehash on NAS at
`equipment/trial-022/cryptarch-sale001`, manifest SHA
`7c26aa6d4f065da5fb807add9e4000204ce3348a22b9105775bae22c1ae34391`.
Originals are read-only. Both owned containers are stopped and all five global
baseline inputs are restored. Independent root review is pending.


### 2026-10-28 root 194 Sale review

Root independently accepted the observational Sale 113 association, only
`equipment::sym_2c6bf0d1412ba199e3f08e1f`. It rehashed all 107 originals,
viewed the eligible cost, removed Decode panel and unique output tooltip,
decoded the request/success and four complete native bodies, and queried the
source/before/final DBs. Exactly one item was removed and one added; every
other item row and the character/equipment/visual/currency tables were held.
The committed receipt and slot 75 replacement agree with the native records.

Held Vendor and CostKind remain supporting associations. RewardProxyKind,
selector causality, stat units, loot probabilities and action/toast video
evidence receive no promotion. See
`cryptarch-sale-root-independent-review001.json`. Runtime remains stopped and
all baseline inputs are restored.


### 2026-10-28 root 195 Vendor evidence reuse

Root independently viewed and hash-checked original client 019, which names
Master Rahool/Cryptarch beside the Square Approach action. That observed
interaction opens the same Decode panel, followed by the already reviewed
request 625 with Vendor 17. Root accepted only
`equipment::sym_99c8a30153dfd74bd55e9bd9` observationally. See
`eq-cryptarch-vendor-001-observation.json` and
`cryptarch-vendor-root-independent-review001.json`.

This is the same ordinary trial and sealed bundle, with no new experiment,
runtime or build. NPC GUID/table mapping, other vendor values and independent
selector causality remain unqualified. Cost/catalog fields and RewardProxyKind
are unchanged. The supplementary owner proposal is
`re-cryptarch-sale-001/vendor-and-visible-member-review002.json`; immutable
originals and Root194's Sale-only review are preserved.


### 2026-10-28 root 196 CostKind evidence reuse

Root independently checked the six source hashes and exact typed lookup,
owned input query, deletion and publication chain against the reviewed
originals. It accepted only `equipment::sym_967cbcf7243300f96c253c11`, the local
`CryptarchSale.CostKind = 0x87af` association with the displayed and consumed
Leg Armor Engram. This policy member is not a new `0385` wire operand.

See `eq-cryptarch-cost-kind-001-observation.json` and
`cryptarch-cost-kind-root-independent-review001.json`. This is the same sealed
trial, with no new runtime or build. Quantity, eligibility, other costs, proxy,
receipt fields, loot probabilities and unrelated stat units remain excluded.


### 2026-10-28 root 198 isolated roster arrangement art

Root accepted the single `equipmentRecord.arrangement` roster consumer:
197 → 780 → 197 changes the visible Scoutmail chest plate to the authored
Armamentarium cartridge strip and paired canisters, then restores it. The
owned Scoutmail key/kind, pattern, palettes and every other complete roster
card field stay fixed. All three original responses decode completely; A2
restores the full card and response payload. Six held DB tables remain equal.

See `eq-roster-arrangement-001-result.json` and
`roster-arrangement-root-independent-review001.json`. Root checked all 220
sealed originals on NAS and the three unmodified images. Existing head/weapon
artifacts are excluded. Public arrangement aliases/fallback, class predicates,
equip/abilities and gameplay/remote readers are not promoted. Both owned
containers are stopped and all five baseline inputs are restored.
