# Visual verification of named gameplay semantics

October 26, 2026. User requested an exhaustive inventory of named fields and enum
values with visible gameplay effects, followed by parallel visual verification
using Dockerized servers and custom RPCS3 clients on the previously approved
hosts. This is a new audit of current main; the separate `script-verification`
worktree and its uncommitted work remain untouched.

## Work sequence

1. Freeze the exact serving source and enumerate production declarations,
   schemas and script names, with per-file coverage and explicit exclusions.
2. Review semantic scope, enum cases and proven aliases; propose controlled
   visible experiments. Inventory individual content IDs separately.
3. Prepare five isolated trials and verify baseline connectivity/rendering.
4. Exercise each accepted field/value with a qualified control and reverted
   baseline, retaining visual evidence plus actual packet/state provenance.
5. Independently review findings, correct proven naming/documentation mistakes,
   validate changes and publish per-symbol results and remaining limits.

[Coordination and trial ownership](coordination.json) names the five domain
workers and shared infrastructure owner. [Existing main changes](initial-main-changes.json)
are preserved. Credentials and bulk media must never appear in tracked evidence.

A source name, successful serializer test, packet delivery or scene load is not
visual verification. A no-effect result is inconclusive without a qualified
client context and visible sensitivity. Shared results require demonstrated
common encoding and semantics. Explicit unknowns are not assigned guessed names.

The Go census contains 8,599 production declarations (6,528 fields, 939 constants,
1,118 types and 14 aliases), with tests tracked separately and no parse errors.
These counts are the review universe, not the number of visually meaningful
controls. Every declaration has a review assignment; exclusions and aliases
require an explicit reason. Script/schema/native-export supplements are reviewed
separately.

Core domain inventories have been accepted for isolated trials while the complete
review ledger is reconciled. The initial RPCN protocol mismatch was repaired
through a minimal, source-qualified custom-runtime backport. The identity canary
passed authentication, SignOn, BAP, character rendering and native input; the
qualified runtime has been deployed to all five isolated clients. Each worker
must still qualify its own scene. A successful launch or readable label does not
by itself verify a field’s causal effect. See the
[canary receipt](identity/canary-receipt.json).

- [Identity and appearance](identity/README.md)
- [Equipment and investment](equipment/README.md)
- [World and environment](environment/README.md)
- [Actors, combat and devices](actors/inventory.json)
- [HUD, presentation and social state](presentation/inventory.md)
- [Go source coverage](inventory/go-file-coverage.json)
- [Explicit ownership of the initially unassigned tail](inventory/tail-review-assignments.jsonl)


## Reviewed results so far

The audit is ongoing. A source inventory row or successful client launch is not a
completed visual check. The machine-readable [master queue](inventory/master-cases.jsonl)
keeps eligible semantic claims separate from unknowns, bookkeeping and content
IDs. [Independent result reviews](inventory/root-result-reviews.jsonl) retain the
accepted scene and limits instead of promoting every alias automatically.

- [Helmet mode](identity/helmet-mode/README.md): native setting and roster
  geometry changed bare head → helmet → bare head, with only the two expected
  preference bits changing. The enum is renamed `HelmetOffInNonCombat` to match
  the retail UI; the numeric value is unchanged. In-world combat/social behavior
  remains a separate witness.
- [Camera angles and forward vector](environment/camera-native-review.md):
  guarded yaw/pitch changes, opposite directions and restoration agree with the
  visible scene and independently computed direction vectors. This qualifies the
  diagnostic helper fields in following-camera mode, not a server FOV control.
- [Legacy destination preferences](environment/projection-claim-review.md):
  source-consumer review found that these stored values no longer select a native
  orbit background or activity adapter. Comments and API explanations were
  corrected; this is a source finding, not a visual success.

The shared preview has a rendering limitation affecting some head/weapon
materials. Geometry and readable UI results are qualified independently; affected
palette comparisons remain pending. A bounded A/B/A comparison with the existing copied-depth-format correction
showed no improvement, so the original runtime was restored and the variant was
not deployed. A clean native character-creation view provides another scene for
appearance checks; fixture-dependent rendering remains under investigation.

### Further reviewed results

- [Primary equip and item lock](equipment/runtime-semantic-cases.json): native
  primary selection and same-item padlock changes qualified with reversible
  contrasts. Tooltip names/types are observational associations; individual item
  statistics and material fields remain separate checks.
- [Objective phase](presentation/P01-phase-first-result.json): values 3 and 0
  show and hide the opening objective panel in Restoration. Other phase meanings
  remain open.
- [Countdown display](presentation/P02-show-timer-result.json): an explicit
  `ShowTimer` true/false/true contrast changes countdown/heading/countdown, with
  only one actual objective-record bit changing. The timer core remained fixed.
  Omitted optional values retain client state and cannot be called a reset.

Inactive local media/logs were hash-verified on NAS before removal to recover
working space. See infrastructure archive receipts; active trials, source,
credentials, captures and conversation history were excluded. Bulk trial media
continues to stay remote.

Compact full-frame [visual review sheets](inventory/visual-review/README.md)
preserve representative accepted comparisons in the repository. Their manifest
records source hashes and transformations; bulk originals remain on NAS. The
frozen timer baseline overwrite is recorded explicitly, with an independently
reviewed alternative pre-change frame.

Additional independently reviewed controls now distinguish native item base
level, quality and equip-required level, using a single Khvostov and restoration
to baseline. The first two change derived Attack; the third changes the level
requirement and actual equip availability. No equality between these fields and
stored `PowerLevel`, displayed Attack, or character Light is implied.

Native creation/roster evidence also joins Hunter/Human/Male and
Warlock/Awoken/Female labels to their actual encoded values. These are
observational name/code correspondences, separate from individual appearance
leaves and downstream class mechanics.

The seeded Titan/Exo baseline completes the eight playable class/race/gender
name/code correspondences with the two native creations above. This does not
cover the separate equipment-eligibility sentinel `ClassAny`.

Equipment provenance correction: the requested unquoted YAML audio value `Null`
was parsed as null; runtime logs show effective Cubeb. The effective setting was
held across accepted comparisons. No disabled-audio or audio-recovery cause is
claimed. Worker result addenda preserve this distinction.

[Method addendum](method-addendum.md) records the evidence and tooling pitfalls
encountered during this audit, including the limits of their current diagnosis.

### Additional reviewed comparisons

- In the Striker talent editor, changing only current talent XP through
  3210 → 4999 → 5000 → 3210 makes Lift's Select prompt appear at 5000 and
  disappear on restoration. This establishes that availability display;
  native purchase and in-world Lift behavior are separate checks.
- In Restoration's opening NavMode, waypoint kind 9 → 0 → 9 removes and
  restores the white world marker while preserving the objective text.
  Other marker kinds, targets and coordinates remain separate controls.
- Ordinary Tower travel joins client loaded-map feedback 3 → 2 → 3 to the
  visible Plaza → Hangar → Plaza scenes. This is an observational association,
  not a controlled server-field change. The concurrent membership revision
  increments alone do not establish that field's meaning.

These results, their original-image hashes and independent native-field review
are recorded in `inventory/root-result-reviews.jsonl`. The sensor analyzer's
record digest hashes right-aligned integer bytes; its `payload_hex` is instead
left-aligned for bit parsing. They are different representations of the same
length-delimited record, not interchangeable byte hashes.

Further reviewed cases now include:

- Native Lift purchase changes the talent's acquired state and menu display.
  This is separate from the earlier XP availability check and does not yet
  establish in-world Lift behavior.
- A Weapon Parts stack displays 2 → 5 → 2 after consistent count publication.
  Native weapon dismantling removes the selected weapon and displays its
  salvage toast. The recorded salvage policy is a preservation minimum, not a
  recovered retail yield table.
- A fresh squad allocation generation recreates five actors with new handles
  after retirement. The actors visibly move and attack; retirement still does
  not establish death or kill credit.
- The Devil's Lair HUD shows independent changes to completed and required
  mesh counts. These prepared display controls do not claim earned objective
  progress or an opened encounter gate.
- A compatible Human roster fixture gives a reversible darker/lighter/darker
  skin comparison, with only the native skin selector changing. Other palette
  and appearance fields retain their own cases.
- The same clean roster now qualifies face shape, hairstyle, marking selection,
  lip colour, hair-colour channel 0, and marking colour. A larger facial marking
  supplied the sensitive colour comparison after a smaller one was too subtle.
  Human feature selection, eye colour and hair-colour channels 1 and 2 remain
  inconclusive in this context.
- Objective timer rate 2 accelerates the displayed countdown, rate 0 exposes
  its unchanged stored remaining value, and restoring rate 1 returns the aged
  countdown. These controls hold the sample reference fixed; rate 0 is not a
  pause-at-the-last-displayed-value operation.

See [interim findings](review-findings.md) for corrections and separate behavior
gaps discovered by this work. A reused launcher lost the Guardian-002 raw trace;
its surviving phase screenshots have not been accepted as controlled semantic
verification. Fresh trials now refuse existing trace directories.

The [supplement review status](inventory/supplement-review-summary.json) records
the remaining JavaScript, JSON and diagnostic-tool source review explicitly.
Complete assignment of the Go declarations does not mean these supplementary
consumer relationships, or their visible effects, have been verified.

### Further root review (October 26, evening)

- Fixed ordinary level and Light with world effective rank 40 → 50 → 40 changes
  the First Firewall difficulty label from Impossible → Hard → Impossible.
  The gear restriction remains visible throughout. This verifies the difficulty
  descriptor, not launch admission or the reconstructed Light-to-rank formula.
- Historical SABER hatch evidence qualifies its family-22 channel-0 target:
  endpoint 0 retracts the leaf and permits ordinary walking; endpoint 1 lowers
  the blocking panel. Original images, original S05 records, current encoder and
  native-consumer provenance were checked. This is a content-specific historical
  comparison, not a new same-session reversal or a universal open/closed enum.
- Six further source-only review groups cover the complete waypoint analysis
  tool and HUD-vitals inspector. The four named vitals cache values remain
  separate pending visual cases; read-only inspection does not verify their
  names or authoritative gameplay effects.

The shared Tower trial is being prepared for remote-player and social labels.
Each client retains a separate controller owner and RPCN identity; the preceding
isolated trials are closed and preserved before shared-state setup.

The user's scope reply explicitly confirms **fields and enums**, with individual
content IDs inventoried separately. Representative content qualifies the shared
selector; it does not require a visual trial for every named asset.

Further reviewed results:

- Primary weapon discovery history source 615 reversibly unlocks the prepared
  Hunter's primary slot. The same comparison permits the character preview to
  render. That downstream observation is not a separate renderer-toggle claim.
- Fresh Guardian-003 original footage and wire qualify the observed cinematic
  play/retire sequence and lifetime cinematic/playable phases. Other phases,
  skip causality and the lost Guardian-002 controls remain unverified.
- Tower F40 command-generation and command-omission controls have exact wire
  evidence but remain inconclusive: native graph acceptance and the binding to
  the rendered NPC are not established.
- Historical native talent purchases and Shiplink pickup remain narrowly
  observational joint cases. Their several changing fields are not separately
  proved, and later input/ownership changes do not inherit a current gameplay
  pass from those older trials.
- Native shader equip changes the same Titan armor to Chatterwhite and restores
  its original palette with Default Shader. The selected key and world equipment
  table agree. The palette association is observational; independent instance
  dye controls remain inconclusive in this menu.
- Shader discovery source 609, at fixed level 20 and inventory, reversibly
  enables the drawer. The full native selected-character body changes at only
  one bit and restores exactly.
- Account Glimmer balance 50 → 73 → 50 changes the native inventory counter.
  Only reference 308's count changes in the full account body, which restores
  exactly. This prepared balance control does not test earning or spending.
- A fresh SABER hatch trial confirms family-22 channel 0's target, revision and
  immediate controls. Targets 0, 0.5 and 1 select visible intermediate positions;
  equal/lower revisions are ignored and newer revisions apply. Matched opening
  trials distinguish interpolation from an immediate endpoint change. The
  original physical endpoint is restored at a newer revision. Family-4 controls,
  other channels, universal endpoint polarity and revision wrap remain separate.

Further independent reviews qualify these additional associations:

- Switching the prepared currency entry between Glimmer and Legendary Marks
  at a fixed value of 50 moves the visible balance between those two counters
  and restores it. This tests currency selection, not earning either currency.
- Native emblem equip changes both the character header and the player's own
  roster emblem, then restores them. The world and participation display fields
  agree, but their individual effects were not isolated and peer rendering is
  still a separate case.
- The Khvostov definition's `ClassAny` restriction permits native equip on
  Titan, Hunter and Warlock. This is an item-definition sentinel, not a fourth
  playable character class or an emitted character-identity value.
- The native Exo creator's spiked **Head Feature** and its orange colour encode
  through `HairIndex` and `HairColor[0]`. The codec comments now include Exo head
  attachments. `FeatureIndex` and `FeatureColor` retain their public-export
  names with explicitly unresolved native visual roles. The creator endpoint
  is observational: both attachment and colour changed before submission.

The shared Tower setup has now shown both separate accounts in the same native
instance, with distinct player authority records and mutually rendered Guardians.
Those observations qualify the fixture; they do not yet verify display-name or
team-field changes. All qualification originals were preserved before preparing
the next private diagnostic build.

Later independent reviews add these narrowly scoped results:

- Native ship equip, named Preview and refreshed Orbit establish Arcadia →
  Kestrel → Arcadia. Actual character reselection was needed for the measured
  Orbit model to update; inventory stayed fixed across those reselections.
  Arrangement and palette values remain joint definition associations.
- Weapon/armor category and Auto Rifle/Scout Rifle subtype metadata agree with
  representative native tooltips. Uncommon, Rare, Legendary and Exotic labels
  agree with the named tier constants and green, blue, purple and gold headers.
  This does not validate dismantle rewards or every asset in those categories.
- Stored Level 2 → 17 → 2 and representative levels 1, 39 and 40 agree with the
  character-roster label. Stored Light 8 → 42 → 8 independently changes the
  yellow roster value. Derived native floats are not separately proved by
  those correlated publications.
- Stored `Character.Power` 8 → 123 → 8 leaves the full roster card unchanged,
  while the same observer responds to Light. Independent source review finds
  only DB scan assignments and storage/JSON exposure for this field; native
  writers read `Character.Light`. This excludes that current storage mirror
  from additional native trials without implying anything about item power.
- Stored Grimoire score 120 → 1234 → 120 changes the native inline score and
  **GRIMOIRE SCORE** tooltip. Only the corresponding score leaf changes in each
  full selected/world body, and both bodies restore exactly. Earned-score policy
  and the individual publication routes remain separate.

Vehicle discovery now has a held-inventory causal witness: source613 native3/1/3 changes the Sparrow drawer to a locked no-vehicles message and back while both owned vehicles remain unchanged. Root reviewed original screenshots and decoded the full selected bodies; only the one history bit changes and the full body restores. This does not qualify acquisition or summoning. See `equipment/eq-vehicle-discovery-002-result.json`.

Independent cache contrasts qualify `CharacterDisplay.LevelFraction` in the world record: it moves the Orbit and LEVEL progress bars with XP and numeric level held. The selected-record copy did not move those same bars in a separate controlled contrast. Both native bodies restore exactly; this does not imply that the selected copy is unused by every view. See `identity/fraction-world/receipt.json` and `identity/fraction-selected/receipt.json`.
### October 27 review continuation

The selected scope remains named fields and enum values. Individual content IDs
are inventoried separately; representative assets qualify shared selectors without
requiring a trial for every catalog entry. Source-only forwarding relationships
retain their conversion and consumer limits and do not become visual successes.

- Ghost selection switches Generalist → Crimson → Generalist through actual
  native equip requests. The named menu views show white → red → white shells.
  The installed Crimson pattern is 137; public metadata 149 is bypassed. Pattern
  and palette co-vary, so their separate visual effects remain unproved.
- Emote selection switches I Don't Know → Point → I Don't Know. Matching native
  preview controls show shrug → point → shrug, and the complete world equipment
  body restores. The class-neutral arrangement indices are associated with those
  gestures; independent arrangement causality and in-world playback are separate.
- Original roster, selection, change-character and creation exchanges bind the
  account and character identities to their visible menu contexts. This reuses
  existing original evidence and does not claim arbitrary-key causality or a
  general test of ownership policy.
- The paired Tower name and team contrasts remain inconclusive for the observed
  surfaces. Successful packet delivery does not qualify their visual meanings.

Exact scopes, original evidence hashes and independent packet reviews remain in
`inventory/root-result-reviews.jsonl`. The inventory and live trials are ongoing;
source-review counts are not a visual completion percentage.

Additional reviewed observations on October 27:

- Each armor slot, Sparrow Horn, Special weapon and Heavy weapon now has a
  reversible native equip witness. Selected equipment keys and full world bodies
  return exactly to their prepared baselines. The weapon changes also project
  the selected weapon's statistics; those values are covariates, not independent
  demonstrations of firing, damage or stat scaling. Horn audio was disabled.
- A cold fixed-actor `Enabled` change permits the selected Shank's allocation.
  Setting it false after allocation retains the same actor, which remains visible
  and firing in this qualified route. The field's comment now distinguishes
  allocation permission from a universal visibility or retirement switch.
- Native sensed `PlayerSensorState.Level` is 53.5 in an existing Level 40,
  Light 335 context, matching the world effective-rank value, and 40 in the
  Level 40, Light 1 context. The comment records this correspondence. The
  downstream effect of the sensed field remains unresolved; no formula or
  authoritative initializer was changed.
- A cinematic Phase 2 to 3 update during the Guardian introduction did not
  immediately stop the observed movie. This bounded inconclusive result does
  not establish what Phase 3 does or supersede the separate playback witness.

Independent original-trace and screenshot review confirms four scoreboard
contrasts after identical results-page re-entry: Kills 8 → 12 → 8 (slot 0),
Deaths 1 → 4 → 1 (slot 22), Precision Kills 2 → 5 → 2 (slot 18), and Precision
Kill Ratio 25% → 50% → 25% (slot 4). The ratio follows its supplied float with
the displayed kills and precision counts held at 8 and 2. Only the selected
statistic and normal advancing clock ticks differ in each native publication.

The earlier already-open page retained its displayed counters after a valid
publication; re-entry is a meaningful qualification condition. Slot 20 did not
change this page's Deaths label, and the two primary-weapon statistics had no
qualified visible widgets here. Their meanings remain unverified. Neither packet
delivery alone nor prepared results state constitutes earned mission completion.

Further independent reviews on October 27:

- An installed talent roll on Unwilling Soul-09 changes RED DOT-OES to
  RED DOT-ORS and back. The acquired node and item stay fixed; the native item
  resource changes only the selected roll, and its complete body restores.
  Original screenshots show the corresponding sight and description. This
  verifies the roll selector for this node, not numerical combat statistics or
  every talent grid.
- Cold admission to Crota checkpoint 4 with the Council, Hall, then Council
  spawn-group hashes places the player at the corresponding authored points.
  The final Council position and orientation exactly match the first run.
  Independent native decoding across loading phases 0, 1 and 3 finds only the
  group-hash difference; map, phase index and spawn slice remain fixed. A weekly
  reset required a disclosed metadata-only fixture rebase for the final run.
  This is a prepared checkpoint fixture, not an earned raid-completion claim.
- The separately indexed native-resource exports now have their own source
  adjudication ledger, `inventory/root-native-resource-adjudications.jsonl`.
  The initial 44 decisions retain real authored controls and eight individually
  named modes, distinguish computed aliases and dispatch containers, and leave
  two offset-labelled result flags unresolved. These decisions establish source
  associations only; they are not visual successes or Go declaration coverage.

The subsequent native Vault trial verifies the four existing selectors for
Primary weapon and Chest Armor Store/Take, and the constants now name those
bucket contexts. The same item instances and counts return to the backpack;
reference ordering and source metadata change normally. A Special weapon Store
request uses distinct selector `0x9a83`, which the current handler rejects. This
is a real unsupported transfer route, not a successful generic weapon test.

The fixed-Shank ordinary restart trial independently verifies Generation 1 → 2:
the old visible actor is replaced by a different native actor/entity identity,
which approaches and appears in the same view. Enabled remains true and seven
peer controllers remain unbound at generation 1. The original authority record
has no reset, sensed body, route, command or passenger change; the normal F15
co-publication remains a disclosed covariate. Player vitality assistance and the
prepared encounter fixture do not constitute earned mission progress.

Source review also corrected an offline conditional-pattern decoder: native
`005dd100` passes definition `+4` to `00c0d92c`, whose operator is a signed byte
at list `+4`, rather than a big-endian word. The exporter now reads that byte.
A retained original-tag test changes only mode 0 to 1 and checks `all` → `any`
without changing the parsed children. The neighboring bytes remain unresolved.
This correction is source-qualified, not a new visual acceptance.

A retained Essential Elements trial independently verifies the ordered objective
value vector: values 1/0 → 2/50 appear as Materials Gathered 1/10 → 2/10 and
Arc Ability Kills 0% → 10%. The later values-only publication works with the
transmitted selector array unset. This is historical raw-projection evidence;
it does not validate current persistence or earned resource collection, and the
broader purpose of the transmitted selector array remains unresolved. The native
lookup instead joins installed objective definitions and their value selectors.

The Council side-shield trial verifies channel 2's endpoint appearance for that
device: target 1 → 0 → 1 removes and restores the shimmering doorway panes,
while a newer revision with target 1 held leaves them present. Original wire
records, same-owner native state, fixed player/camera brackets, and all four
comparison images were independently checked. Collision and other channels
remain unverified; broad renderer artifacts are not attributed to this field.

An authored legal Human face/feature combination now verifies
`Appearance.FeatureColor[2]`: 2385 → 2386 → 2385 changes the eyebrow region from
pale to darker reddish and back in the roster. The original 891-byte card changes
only two bits inside that selector and restores exactly. This scoped observation
does not justify renaming the field globally to eyebrow color or promoting the
other feature channels; earlier invalid-variant trials remain inconclusive.

Fresh roster avatars also verify a per-instance equipment dye Color: the same
Scoutmail upper chest plate changes dark → white → dark with channel 0 held and
palette selector 567 → 3805 → 567. Default Shader stays equipped. Independent
decoding finds only that Color changed in the 950-byte roster card, with an exact
final restoration. This does not promote the held Channel or MaterialVariant,
or earlier insensitive menu/world observations.

A Restoration sequence trial now ties the normal fresh Marker 0/start-tick
operation to Ghost's speaking indicator, caption pixels, and recorded sound
matching the same cue. An identical marker refresh retains the exact native
start tick and record bytes. This does not isolate marker and tick effects from
each other. Marker 255 does not immediately remove the sampled caption/speaker;
matching acoustic material recurs later, with child-playback attribution still
unresolved. Source/Arguments and separate music controls remain unverified.

The Moon Warsat recipient-mask trial verifies a narrower HUD effect: clearing
the participating GROUP 0 bit removes its countdown/count rows and changes the
active panel to an optional-event prompt. Native eligibility restores to 1;
the first restored screenshot still shows the joining transition, so full visual
A/B/A is unproven. Only the mask and ordinary advancing timer samples differ on
the wire. ProgressSource and ObjectiveCount remain distinct unverified inputs.

The Lair Refinery living-player trial verifies `RespawnRestricted` against the
skull beside the shield bar: true/false/true/false/ordinary-policy true shows,
hides, and restores it. Independent decoding finds only the F34 Boolean changing;
the complete F16 lifetime and other F34 fields stay fixed. Original images and
same-owner native brackets agree. Death, revive, wipe, and respawn-timer behavior
are outside this result.


### Continued review: roots 179–182

The Lair console now has a qualified Player-filter operation contrast: keeping
its original hash predicate fixed, Include → Remove → Include makes the native
**Deploy Ghost** prompt appear, disappear and return. This establishes the two
operation values in that recipient; it does not cover every filter predicate.
See [root179](identity/filter-operation-root-independent-review002.json).

For the authored Moon Warsat waypoint in display mode 3, setting MapBubble to a
different map shows the center shield marker; matching the current map hides it;
restoring the different map brings it back. The earlier mode-0 experiment remains
inconclusive. See [root180](presentation/waypoint-map-mode3-root-independent-review006.json).

Raw primary Attack 5 → 100 → 5 causes ordinary white hit damage 21 → 66 → 21
against the same qualified level-8 Shank type with the held Marshal loadout.
Both native Body storage and visible hit numbers agree. Saved item Power stayed
2, so this does not establish that database field's meaning, a general damage
formula, or other stat indexes. See [root181](equipment/world-attack-root-independent-review001.json).

Native Striker → Defender → Striker selection changes equipment slot 0 in both
selected and World publications and the equipped subclass name/icon. The other
19 slots stay fixed. Ability-pattern and perk publications change as companions,
but their gameplay effects were not tested. Defender's installed Level 15 check
uses account-history milestone 1212, separately from current character level;
that prerequisite was explicitly prepared in the disposable fixture, not earned.
See [root182](identity/subclass-slot-root-independent-review003.json).

These are scoped results, not a claim that the whole inventory is visually
verified. The source-role reconciliation is complete, while distinct unresolved
consumers and insensitive trials remain listed in the infrastructure report.


[Root183](equipment/results-quantity-root-independent-review001.json) verifies the
outer Results reward quantity: the same Weapon Parts card displays 2 → 3 → 2,
with the embedded item state and owned inventory stack of 3 held fixed. All 101
original F15 records were independently decoded; the complete reward row restores,
while ordinary clock samples advance separately. This is display semantics in a
prepared HUD fixture, not proof of reward delivery or earned mission completion.


[Root184](actors/capture-reset013-root-independent-review.json) qualifies the Moon
Warsat reset controls. Changing `HoldReset` alone at the same reset revision
retains the prior applied state. An incremented `ResetRevision` latches the
Boolean: true resets and holds progress, while false releases it. Original
images show the progress label disappear during the hold and return with
advancing progress after release. This combines separately preserved controls
from trial011 with the complete release trial013; it does not claim lower or
wrapping revision behavior, independent sensed-field control, or event completion.

[Root185](equipment/world-grenade-pattern-root-independent-review001.json) verifies
the World grenade selector in a prepared Striker: 32 → 23 → 32 produces ordinary
Flashbang → Pulse → Flashbang throws. Complete World bodies differ only in that
selector and restore exactly; received and materialized native values agree.
The separate item-only control remains inconclusive for gameplay. This does not
promote the held talent catalog, all ability slots, or damage/balance semantics.

[Root186](actors/patrol-available004-root-independent-review.json) verifies a
scoped patrol `Available` effect: false hides the nearby patrol diamond and
distance label; true restores them. The same-true control retains the marker.
“Get Mission” stays visible, so this does not establish interaction disablement
or mission-acceptance behavior. All six original target packets were decoded;
the measured changes affect only that Boolean and restore the full record.

[Root187](equipment/talent-nodes-root-independent-review001.json) isolates one
Striker editor node byte: `Nodes[16]` 1 → 0 → 1 exposes and removes the Pulse
Grenade “Swap” prompt while full selected-character and World bodies remain
identical. This verifies that editor effect, not acquisition semantics. The
prepared A states contain two same-set nonzero nodes; their retail legality is
unresolved, and no purchase, switch or gameplay effect is claimed.

[Root188](actors/warmind-array-root-independent-review001.json) adds a historical
observation for `HasLiveEntity`: the Warmind Array core destruction accompanies
true → false client feedback, preceding server withdrawal. The core collapses
while its casing stays visible. Exact original packets and retained images were
reviewed; this is neither a universal death predicate nor a writable visibility
control, and the image timestamps are not exact native sample brackets.

[Root189](environment/countdown6-root-independent-review002.json) verifies
`ActivityLifetimeCountdown` (6) in Restoration: with a disclosed fixed positive
timer, Phase3 →6 →3 shows then removes the completion/Mission End display.
Ordinary jumps establish responsiveness before and after. The wire changes only
Phase during measurement; timer timing, earned completion, rewards and rendering
quality remain outside the result.

Root review190 independently confirms [own roster cached stat0 Light](equipment/roster-light-stat0-root-independent-review001.json): the sole native value1→42→1 changes both yellow Light labels while level/effective rank/floatLight and other card bytes stay held. All177 sealed originals were rehashed, complete native cards decoded, three originals viewed and held closed-DB rows compared. This is a native supporting consumer with no invented Go field association; remote and World Light remain separate.

Root review191 confirms [the prepared HardWipe timer forward display](presentation/P03-wipe-timer-root-independent-review003.json): sole Remaining20→10 changes Waiting to Revive0:02→0:01. Native/cache restoration20/2 succeeds, but originalA2 is black; no full visual reversal is claimed. Root checked26 originals, decoded30 fullF16/F34 records and checked actual write/image brackets. Running/Rate/30s setup, death-camera settling and all holder/policy limits remain explicit. Row4 is returned for identity’s pair.

Root review192 records [remote Light adaptive rehover](identity/remote-light006/runtime004-root-independent-review.json) as inconclusive: exact remote tooltip remains8 through outgoing8→42→8 and actual dismissal/rehover/tabredraw with no superseding publication. Root rehashed91 originals, viewed correct-name images and decoded all compact/Join records. The optional cache reader refused an unsupported descriptor without retaining its raw words; application/final widget binding remains unproved. Existing ownP3 Light scopes are preserved. Pair stopped/restored.

Root review193 confirms [PlayerSensorReferenceFilterPredicate.Player](actors/player-reference-root-independent-review001.json) at the Lair console: held Exclude1 plus canonicalnull→ownedF12:5→null causes Deploy Ghost present→absent→restored. Root rehashed207 originals, decoded11completeF33 records, checked23heldnative/pose observations and originalcleanup. Null is a no-match lookup, not wildcard; no new Operation, multiplayer or interaction-completion claim.

Root review194 observes [the ordinary Cryptarch Sale113 transaction](equipment/cryptarch-sale-root-independent-review001.json): visible1/1Decode, actualrequest/vendor17/sale113, exact engram tombstone and uniqueAgemaType1 grant/tooltip. Root verified107 originals, complete nativeitem/selected bodies and before/afterSQLite rows. One prepared engram, ordinaryserver, no independent selector-mutation, loot-probability or toast/video claim.

Root review195 reuses the same ordinaryCryptarch trial for [VendorPurchaseRequest.Vendor17](equipment/cryptarch-vendor-root-independent-review001.json): original019 identifies MasterRahool, original021 shows his Decode panel, and the exactrequest/committedreceipt carries17. This is an additional named-field observational association, not another runtime experiment or independentselector contrast. Other vendor values/NPCmapping remain unqualified.


### Grouped current outcomes through226

Recent reviews now distinguish item and reference presentation, talent curve/grid selection, roster appearance/stat0 and World weapon behavior, without promoting their held catalog or DB aliases. The latest six-result batch qualifies holder Filter/Targets and effect Identifier only for the native Shielded label, lifetime MapBubble for the living restriction skull, and observational MatchedCount/CheckpointOrdinal associations. Other recipients, values, damage immunity and earned progression remain separate. See the [current scoped outcomes and limits](infrastructure/next-consumer-priorities-226.md).

The remote Light and Emblem attempts remain inconclusive in their tested views and preserve the earlier own-roster Light and world-emblem association. Timer191 retains forward-only visual scope with native/cache restoration; Position209 is X-only. OwnerTeam currently has source/full-packet evidence but lacks a timed visible completion bracket. ENV203, ClanName/Tag, LastArray Enabled and the next effect Operation work remain pending; source/build readiness is not visual acceptance. No overall completion percentage is inferred.


### Grouped current outcomes through231

The latest batch distinguishes the shared ClanName array’s reversible own-Orbit clan line from ClanTag’s unqualified visible recipient. HeroReturn203 qualifies a joint Phase/Unknown08 terminal input plus ordinary Playing/Stopping/Retired enum associations; it does not isolate either input or promote Unknown08. Effect predicate Operation is qualified only for the fixed-identifier Shielded label. Earlier phase-only, remote Light and Emblem limits remain intact.

LastArray remains pending after a setup/liveness-only life with zero field requests. The next named-field plan uses ordinary supported pickup, Banshee choice and Warsat scenes where their exact positive gates can be qualified; Tag and Rahool progression still need concrete widget bindings. See [current scopes](infrastructure/next-consumer-priorities-231.md) and [next session plan](infrastructure/next-runtime-batches-after231001.md). Review totals and organization groups are not a global field-completion percentage.

### Grouped current outcomes through235

Four new observations distinguish activity203’s ordinary film-postgame and
scene-transition feedback from unverified Ready/Reset meanings, LastArray’s
enabled loot/drop/pickup association from strict causal disablement, and the
local Banshee ChoiceHash policy from the client’s vendor tuple. Loot recovery
uses a replacement cohort; the prepared Titan quest is not earned progression.
ClanTag, other readers/values and OwnerTeam’s timed terminal visual remain open.
See [current scopes and assignments](infrastructure/next-consumer-priorities-235.md).
The ENV evidence-key correction removes stale warnings without another result;
Light192 and Emblem210 still preserve their earlier positive scopes.

### Grouped current outcomes through238

The earned LastArray finish now qualifies Trigger Enabled as a member of the
ordinary Enabled+stamped ActivationTick arm contract: actual contact and a fresh
native report lead to Mission End and Activity Rewards. It does not isolate the
Boolean or verify Tick units. Two observational reuses add local SaleIndex249/113
and the Guardian GoalPhase load-handshake association, with no new runtime.
Moon/OwnerTeam and Passive277 retry outcomes remain pending. The ordinary
subclass-switch implementation is source/build work, not a visual field result;
its new declarations are [recorded separately](infrastructure/post-frozen-source-declarations-238.json)
from the frozen audit. See [current238 scopes](infrastructure/next-consumer-priorities-238.md).

### Grouped current outcomes through240

The Moon Warsat eligibility reference now has a held-contact Linked1→0→1
witness with exact authority restoration. The carried Armamentarium tooltip
also joins the installed selected-property PassivePerks list to its active
description; no equipped grenade-capacity effect is claimed. OwnerTeam and the
ordinary subclass-switch qualification remain pending. See [240 scopes and
limits](infrastructure/next-consumer-priorities-240.md); the frozen source census
and six separately recorded postfrozen occurrences remain unchanged.

### Grouped current outcomes through244

Ordinary Flashbang/Pulse selection now links the installed ability-pattern
source and selected node/step/ability triples to the visible chosen grenade and
normal World build. The native Swap token also establishes the derived server
request mode; none is an isolated catalogue/triple/Boolean intervention. Existing
shader originals qualify the held Scoutmail default-palette supplier without
instance or locked overrides. The reached-B restart, cochanges and prior
inconclusive item-only result remain explicit. See [244 scopes](infrastructure/next-consumer-priorities-244.md).
OwnerTeam, reset and Channel remain separate pending work; source counting and
root runtime assignments are preserved.

### Grouped current outcomes through248

A genuine Refinery wipe now associates both client reset feedback and the
distinct native-consumed server load control with checkpoint reconstruction and
a newly owned, responsive player. These ordinary observations do not establish
isolated phase causes, numeric display meanings or Ready fallback application.
Moon OwnerTeam deadline failure and the exact DB dye-routing/restoration trial
remain inconclusive; the latter did not show a reliable material-region reversal
and leaves prior Color/default-dye results intact. See [248 scopes](infrastructure/next-consumer-priorities-248.md).
Count staging and queued OwnerTeam preparation are pending work; the frozen
source universe and previous immutable checkpoints remain preserved.

### Grouped current outcomes through249

Ordinary solo Moon capture now associates native OwnerTeam transfer to the actual
owned guardian team with blue100 transmission and subsequent event-HUD withdrawal.
This is observational completion ownership, without a gold/success banner, direct
HUD dependency or isolated sensed setter. The earlier005 deadline failure remains
inconclusive. [249 scopes](infrastructure/next-consumer-priorities-249.md) preserve
all sibling and earlier positive limits. Count002 closed without treatment;
Defend fixture and ObjectTimer preparation are offline, not new field results.

### Grouped current outcomes through250

The authored Category1 Moon Warsat HUD now has an ObjectiveCount1/Bronze Tier
observation joined to complete wire/native application and the exact typed
row/text-bank path. Values0/2/3 remain source-only, B/A2 show no positive tier
reversal, and no generic quantity meaning or global rename follows. See
[250 scopes](infrastructure/next-consumer-priorities-250.md). Count and Rahool
clients are closed; ENV retains its healthy client during private Timer predicate
preparation, with no Timer field writes or accepted result. Frozen source IDs,
prior inconclusive attempts and all earlier positive limits remain preserved.

### Grouped current outcomes through251

Prepared Crota timer Enabled now has a partial observational expiry/onset
association: acknowledged false-to-true precedes world whiteout and pink/red
treatment. Source retirement prevents a post-B timer sample; B native fraction1,
A2, six-second decay, readable restoration and Timer cleanup remain unobserved.
No core Timer, Boolean enum, sibling or global behavior is promoted. All owned
runtime is closed. [251 scopes](infrastructure/next-consumer-priorities-251.md)
and the [distinct next-check shortlist](infrastructure/next-distinct-visible-checks-after251001.json)
keep three concrete missing qualification edges separate from runtime clearance.

### Grouped current outcomes through252

Privacy now has a bounded one-way causal1→0 retained Game-details witness:
the same selected host's Friends Only refusal/disabled Join becomes enabled,
with full host/public companions held. No A2 or exact enabled-image clock is
claimed; encoded enum rows, friend bypass, capacity/flags and aliases remain
unverified. Count250 and Enabled251 keep their partial scopes. All runtime is
closed. F39 has source-only bridge clearance and offline explicit-start fixture
planning only. [252 scopes](infrastructure/next-consumer-priorities-252.md)
and the [current remaining plans](infrastructure/next-distinct-visible-checks-after252001.json)
separate that planning from any new visual result or runtime assignment.

### Exact endpoint evidence reuse through254

Reviews253/254 explicitly qualify existing Privacy0/1 and TimerEnabledFalse/True
rows using their already reviewed field/value witnesses. This adds no experiment,
source ID, case or global enum meaning. Privacy retains its one-way guest-menu
scope; Timer retains partial expiry/onset with B native sample/A2/decay absent.
[254 scopes](infrastructure/next-consumer-priorities-254.md) track565pending cases
in356groups and distinguish F39 current work, PublicSlots preparation and the
outside338 InitialLoad source review. Checkpoint252 remains immutable.

### Batched retained coverage and witness bookkeeping through257

Review255 records twoexisting InitialLoad policyenumobservations outside338;
the parentfield remains supportingpolicy. Reviews256/257 link39completed
runtimewitnesses at their original23causal/16observational strengths, adding no
experiment or newsourcewitness. [257scopes](infrastructure/next-consumer-priorities-257.md)
retain524pendingcases/331groups,87positiveIDswithin338,and everyoriginal
failure/contextlimit. Eightdeferredbindingleads remain proposalwork, not results.

### Checkpoint263

Reviews258–263 are integrated: eight exact witness links, two inconclusive applied attempts (F39/PublicSlots), and two bounded causal join-menu contrasts. The fixed338-source register has90 positive IDs (46causal/44observational);512 pending cases form326 planning groups. The frozen8599 census and separate postfrozen declarations are unchanged. Current Go names SessionMemberSlots and JoinBlockedMatchmaking preserve historical JSON/source/case identity. All owned runtimes are closed. See [checkpoint263](infrastructure/checkpoint-refresh-263.json) and [current priorities](infrastructure/next-consumer-priorities-263.json).
