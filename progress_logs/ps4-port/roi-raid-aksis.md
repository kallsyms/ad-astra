# Aksis offline reconstruction, 2026-12-01

This lane owns `roi_raid_aksis_*` BAP/game tests and the two scoped source tools.
The raid owner retains shared policy, dispatch, clock, lifecycle and integration.
All package extraction, Capstone analysis and Go checks ran on the authorized
`epyc2` lab. No client/controller, account grant, game-server cache or live raid
was changed in this lane. The private branch was not pushed.

## Retail and installed source review

A contemporary [Bungie community guide](https://www.bungie.net/en/Forums/Post/220317360?page=0&path=1&sort=0)
describes three elemental cannon roles, matching Servitors, 2/3/7 containment
targets, the subsequent chest shot, changed empowerment and consumable safety
platforms. The [launch-era player guide](https://www.reddit.com/r/DestinyTheGame/comments/54azp6/spoilers_comprehensive_wrath_of_the_machine_guide/)
provides an independent role/sequence comparison. The
[encounter reference](https://www.destinypedia.com/Wrath_of_the_Machine#Perfection_Complex)
separates containment from the final boss. Guides establish intended mechanics,
not native event schemas, exact population demands or a recovered timer.

The [scoped source](roi-raid-aksis-source.json.gz) preserves 261 installed
controllers, six native gate schemas and their source hashes. Its compressed
SHA256 is `3ac29625354c0714fa9d0ab8fd059822c617b51cfbae69ccff9dd6e166e78c25`.
The two source object tables are `8179e133/c51f1499` and `8179e132/3b251237`.
Both are resident in map 9/slice 72. The final boss is F1:92/F2:93, member
`5cfe4c22`, template `8179e423`. Its native damage component `8179e498`
declares base vitality 105,000; that is source metadata, not a server health edit.

The population projector uses actual member alternatives and source AI rows.
Containment infantry's selector order1/4/7 differs from policy rows2/5/8.
Final arena infantry uses selectors 1/2/3 and rows 0/1/2. Shared elemental actors
belong to the final arena registry, whose actual lane rows 4/6/8 are used without
inventing a cross-registry route. One finite ordinary member per infantry
category, selected wave 0/1/2, three Captains/Servitors and deterministic elemental
rotation are disclosed reconstruction choices. Candidate alternatives are not
native spawn counts or evidence that retail randomness was recovered.

## Native effects and input work

Typed F24 holder/F33 filter publication targets the exact current boss. Native
descriptor-derived tests independently decode the wire shape and require null
withdrawal when a gate turns off. Boss policy rows 3..6 join four authored
`fas_interrupt` areas. Their geometric bounds do not prove supported player
floor or observed teleport behavior. The source's four safety objects are
initialized once; successful uses retire only the corresponding object. Rearm
preserves the boss, remaining platforms and earned usage state. Wipe retires
managed actors/objects instead of merely disabling a potentially live entity.

Historical parameters are encoded in declared command names because the mission
command capability does not accept an arbitrary amount field. Thus a delayed
`aksis-teleport-2`, `aksis-rearm-1` or refill retains its original meaning even
after policy advances. The shared projector reuses the original pending/applied
plan before recomputing effects. A failed native whole write retains the frozen
allocation and retry; gates do not replace boss vitality.

Captain/Servitor input uses actual C12 ordinary actor terminals and the central
committed F2 batch. The same member/combatant in multiple lanes is accepted only
when exactly one current controller is enabled/published. Full bound code 15,
wrong map/member/life and absent terminal reports do not authorize a kill. No
Captain kill synthesizes a cannon, and no unqualified Servitor terminal asserts
matching cannon use or produces a charge.

Review found that containment had no earned exit trigger and would otherwise
wait forever. The retail chest-shot step has a distinct installed damageable:
`o_boss_raycast`, F4:1 in `c51f1499`, config `8179e3e8`, placement template
`8179e3e9`, damage component `8179e448`, source vitality 1,000. Its object token
is empty; it cannot authorize a named C12 destruction event. The adapter now
requests actual bound feedback on a freshly published lifetime only after the
2/3/7 clear. Current positive-bound then explicit bound-dead reports emit the
shared `roi.containment.object.observed`/`roi.containment.boss-shot` contract.
The reducer requires the exact source, epoch, generation, sequence, time,
admission and join before entering `guard-boss`. Original SIVA-cloud trigger
`2abaeb83:29:258` remains an entry; neither that trigger nor merely clearing the
panels manufactures the chest shot.

The [native follow-up](roi-raid-aksis-input.json.gz) retains the chest identity,
weakspot source chain, effect identifier layout and bounded native methods.
It was regenerated from the qualified normalized ELF, whose load segments match
the original installed executable. The legacy executable is used only for a
complete typed-order join of `80802698`; legacy identifier offset `0x198` joins
native `0x28c`. Source effects include `charge_primed` hash `1470a6cb` and
`weakspot_interact` hash `96e0cd6e`; names alone supply no personal effect receipt.

The weakspot path is holder entity `8179e331` → binding `8179e424` → pattern
`8179e4f5` → entity `8179e6fd` → interactable `8179e78e`. Native runtime GUID
`578464e7` joins registry `019d4120`, BSS `028f8800`, GOT `019b2e40`, reflected
method table `019a4840`. Accepted-use method `003ec510` checks authority and
cooldown/count, invokes pattern `8179e9a0`, increments runtime `+0x2f8` and calls the
dirty-state helper. That proves a real interaction implementation. It does not
yet identify the accepted player's BAP event. The hard-ping prefab `8179e508`
contains `8179e597`, kind 26 Contact at file offset 10096 with zero target payloads
at `+0x1c0`. The independently recovered [contact consumer](roi-raid-contact-consumer.json)
bypasses that empty list. No named C12 fallback was introduced.

## Checks and native limits

The exact local source was synchronized to private
`roi-access-source/aksis-check`. Latest checks:

- `go test ./v2/internal/bap ./v2/internal/game -run TestROIRaid -count=1`:
  passed, BAP 6.614s / game 3.596s. This includes Aksis population/source identity,
  independently decoded gate schemas, failed frozen publication retry, historical
  commands, platform generation preservation, old-round charges/refill dedup,
  fixed-actor C12/F2 negatives, chest publication/lifetime controls and final-stand
  terminal/retirement/once-only award controls.
- Both Python tools compile and regenerate their compact artifacts against the
  actual private inputs. No raw executable or component payload is exported.
- Go formatting and `git diff --check` pass. Focused vet/staticcheck status is
  recorded in the subsequent addendum once the running check finishes.

The final-stand test uses an independent ordinary NPC terminal fixture retargeted
to exact source identities and the native F2 serializer. Carry, empowerment,
prior stun and damage-stage preconditions are explicit trusted policy scaffolding.
Its successful award/Results assertions are offline protocol evidence, not an
actual Orbis raid clear. A surviving 3/1 Servitor refill schedule, approximately 5%
final stand and ten-second deadline are reconstruction policy.

Physical cannon/charge creation, individual ownership and elemental charged
damage, projectile impact/consumption, empowerment, attributed held back-use,
continuous platform occupancy and Servitor arrival failure remain required.
An old native projectile's consumed state must eventually be reconciled even
when it earns no current-round node credit; no round change fabricates that
physical observation. The shared raid registration stays closed. No multiplayer
trial or current-life Aksis native damage/terminal/Results pass is claimed.

## Reproduction

Run the following with the existing private source/encounter exports and native
descriptor JSON. Repeat `--tags` for additional extracts; conflicting revisions
are rejected. All input/output locations below are private operator paths.

```sh
python3 tools/ps4/roi_raid_aksis_contract.py \
  --source /private/raid-source.json.gz \
  --encounter /private/raid-encounter.json.gz \
  --native-fields /private/schema-fields.json \
  --tags /private/raid-tags --tags /private/aksis-tags \
  --output /private/aksis-source.json.gz
uv run --with capstone python tools/ps4/roi_raid_aksis_input_contract.py \
  --native-image /private/56578.elf --legacy-elf /private/legacy.elf \
  --tags /private/raid-tags --tags /private/aksis-tags \
  --output /private/aksis-input.json.gz
```

The source reconstruction revealed three useful review checks: retain historical
parameters across delayed publication; collect an unfiltered F2 receipt batch
once before distributing it to actor handlers; require the real post-containment
chest shot rather than an absent exit or reused entry trigger. A suggestive
pattern name was insufficient for the weakspot input and remained unqualified.

## Subsequent empowerment source and publication integration

The scoped native input artifact was extended to version2, compressed SHA256
`f820fd04fd8ad97645b8892c8e10884356b024ae389d5b991ea5d571f8b67ca2`.
It now retains the source player-reference filter callback and independent wire
descriptor closure as well as the complete boost attachment chain. Regenerating
this version requires adding `--network-fields /private/schema-fields.json` to
the input-tool invocation above. The earlier staticcheck run found one ST1005
in the separate Orbis reference projection; its owner corrected that file.

The installed `ho_boost_applier` F24:55 → entity `8179e319` → component
`8179e39c` → pattern `8179e472` has a literal authored path ending in
`guard/guardian_boost/guardian_boost.pattern.tft`. Its action attaches entity
`8179e54a`; effect `8179e5de` has identifier `d22e9530`, independently the
FNV1 preimage `guardian_boost`. The outer applier's `043df850` is distinct.

Native source schema `808005f2` has GUID `f30429f2`, class registration
`019318b0`, BSS `0269ca00`, GOT `0191a610`. Initializer `001258d0` retains
that class through its dispatch-table row and selects callback `00125e10`.
The callback resolves the allocated player reference and obtains its unit via
`00129580`; unresolved references select nothing. Include0 inserts that exact
entity, while Exclude1 removes it. This directly qualifies the existing typed
player-reference predicate on 56578, independently of PS3 serialization.

The raid owner prepares immutable three-player assignments during the Captain
phase and after eligible stuns. Each revision retains life, admission and
participant, with deterministic rotation disclosed as selection policy. The BAP
receiver resolves those exact native lives and requires the same target's F12
binding to be published in the source recipient's own core. It publishes only
the actual F33:201 filter and F24:55 holder. PostDelivery repeats those checks
for every admitted recipient and commits ownership only after the entire shared
outbox succeeds. Failed/partial transport cannot grant empowerment. A still-
prepared target loss cancels the intent and enters explicit recovery; source
holder withdrawal accompanies opening/wipe/density/final stand.

The new four-recipient serving test failed the third writer, confirmed zero
empowerment, retried the original publication and committed exactly the three
prepared owners. Source missing/wrong player bindings, stale source scene,
replacement admission, death and departure all reject. Independent descriptor
walking consumes the actual filter/holder serialization exactly, and a cancelled
intent returns no publication or credit. The latest focused cohort
`TestROIRaid(Aksis|Empowerment)` passed BAP4.719s/game4.515s. The raid owner is
running the broader shared/race/staticcheck cohort. No native HUD or back-use
acceptance is claimed by these tests.

## Native F58 source geometry follow-up

The flat controller scanner did not publish individual F58 records because
`80800937` contains a `8080067a` volume-array descriptor. The read-only
`tools/ps4/trigger_volumes.py` now ports those records using complete matched
typed layouts: old/native67a64/104 bytes,82a240/288,9371524/2448. Native array
count/pointer are definition+40/+48; references are record+c/+10, map+14. Fixed
float transforms and bounds are anchored before independently joined typed
fields, rather than copying PS3 absolute offsets. Native declared names/keys,
unit quaternions, positive scales and all vertices against their source AABBs
are checked. The [eight scoped volumes](roi-raid-monitor-volumes.json.gz) retain
both full layouts and source hashes.

Config `8179ee60` contains Foundry station volumes124/125/126. Their bounds
enclose physical F4 station indices1/0/2 respectively: the source labels are
not an interchangeable numeric station index. That distinction was shared with
the raid owner before physical deposit/device implementation.

Config `8179e294` contains Aksis `tv_charge`279 and `tv_buff`292–294. The charge
volume spans the broad arena, while the three buff volumes are separate regions.
The cannon monitor's volume210 extends only from approximatelyz−322.9 to−271.9,
below the ordinary boss floor. It must not be repurposed as a main-arena personal
cannon-carry probe. These exports establish geometry, not source floor or live
occupancy. Individual carried-effect probes still require a real source effect
identifier, exact one-player filtering and current report/revision proof.

## Cold empowerment publication follow-up

Review with the catalog owner found that an ordinary admitted roster's F12 can
exist only in the generated baseline. Treating that baseline as an earlier
publication would be incorrect; refusing it unconditionally would also block a
cold native assignment. The shared player-probe helper now prepares an unchanged
merged F12 with its source roster/admission guard and explicit reference
preservation. Each Aksis recipient prepends any required F12s to the same frozen
filter/holder plan, retains the three original bindings and the exact stable
publication ID, and guards both dependent boost writes with all three bindings.
The post-delivery callback requires the original successful receipt for every
binding on every recipient. It never turns a newly generated pending baseline
into evidence of a completed write.

The four-recipient failure/retry test now starts with all roster memberships but
no committed F12 authorities. First and second recipients commit their exact
cold player bindings; the third writer fails, retaining the command and granting
no empowerment. The unchanged retry publishes all recipients before committing
exactly the prepared three owners; duplicate delivery is inert. Focused BAP
empowerment tests pass in 0.429s. The initial fixture lacked the ordinary nonzero
resource join generation and was corrected rather than weakening the source
guard. Source-missing-roster, wrong retained binding, stale scene, replacement,
death and departure remain negative controls.

Shared raid policy supports four distinct refuge-pillar survivals followed by
the fifth damage cycle. The bounded empowerment publication names therefore
extend through revision 15. This extends the same prepared-life/publication
contract; it does not add a density or completion shortcut.

## Autonomous cannon and charge source follow-up

The [carry source export](roi-raid-aksis-carry-source.json.gz) retains 25 resource
hashes and complete old/native field-order joins for damage-response entity
creation, carry children and effect identifiers. Three Captain body responses
create their actual arc/solar/void cannon entities `8179e54b/c/d`. Their carry
components all attach `817a9ba7` and the same two generic effect identifiers,
`b2cbc023` and `472afb76`. Neither effect alone proves an elemental cannon.

The three Servitor templates share damage component `8179e486`. Its body
response creates `8179e54e`; its actual carry component `817ec384` attaches
`817ec390` with effects `4d0ea064` and `244e6500`. No released replacement entity
is authored. These are native autonomous creation chains, not managed pickup
receipts. In particular, the fixed `o_relic_grenade` prototype cannot be assumed
to represent all three simultaneous autonomous drop lifetimes.

The source-only exporter ran successfully against the installed dependencies:

```sh
python3 tools/ps4/roi_raid_aksis_carry_contract.py \
  --native-image PRIVATE_56578_ELF --legacy-elf PRIVATE_PS3_ELF \
  --tags PRIVATE_EXTRACTS --tags PRIVATE_RAID_EXTRACTS \
  --output roi-raid-aksis-carry-source.json.gz
```

The compressed artifact is 4,721 bytes, SHA-256
`fd97d92b64d208dd7b20c0a657cf17375825dd884637cc709a3be2e9deff0d6a`.
The tool also passed Python compilation. This establishes no BAP acquisition,
matching charged damage, impact or consumption producer. A future genuine
throw must retain exact owner/life/allocation/projectile provenance until its
actual impact; merely losing a carry parent cannot distinguish an in-flight
projectile from a reusable dropped charge.

## Native attached-effect predicate follow-up

The source-only carry export now has a separate
[version 2 artifact](roi-raid-aksis-carry-source-v2.json.gz), preserving the
earlier version above. It adds the real native interface adapter `80aace4b`
(`8080058a`, 256 bytes). Its header declares interface `808027dc`; eight method
rows map to concrete `8080255d` ordinals 5–12. The effect source's view at
definition +`210` declares that concrete type, stores the adapter at +`280`,
and stores the actual effect ID at +`28c`.

Native filter callback `004083d0` enumerates attached implementing components
and invokes `00353f60`, interface method 1. The adapter maps it to concrete
method 6: native class GUID `740b9b9a`, registration `019d6c10`, method table
`019a9ff0`, implementation `005ceb40`. That implementation resolves the
definition view, loads ID +`7c`, compares the caller's supplied identifier and
returns equality. It performs no separate active-Boolean check. Native
initialization of the same table and bounded disassembly are retained in the
artifact, alongside the installed predicate's independent two-bit/bias-1
operation and 32-bit identifier wire descriptor.

The version-2 exporter requires `--network-fields PRIVATE_SCHEMA_FIELDS` and
another `--tags PRIVATE_INTERFACE_ADAPTER_EXTRACTS` in the reproduction command.
It passed actual installed-source regeneration and Python compilation. The
artifact is 7,552 bytes, SHA-256
`0a7a52b9a4c9e9930aa9515064bb2b0111db05cb703e419ddac8813e340e86c9`.

This is attached matching effect, not active gameplay permission. Ordered filter
operations also matter: including a matched-effect set and then including a
target player unions the sets. A future individual monitor must prove the
complete current source roster, exclude every other occupied F12 and respect
the eight-predicate capacity. Six raid participants require at most six such
predicates. Unknown/noncurrent occupied slots or incomplete ownership must
refuse the probe rather than truncate it. No voltage identifier, native pickup,
throw or impact is inferred from this common consumer.

`TestROIRaidAksisAttachedEffectPredicateMatchesNativeWire` passes in 0.257s.
It decodes both actual operations and the installed carried-charge identifier
using the independent native widths/bias, then walks a complete F33 authority
through the installed descriptor graph. The first compile caught an explicit
integer-width conversion missing in the test; that fixture decoding conversion
was corrected without changing production serialization.

Geometry qualification correction: the earlier description of volume 210 as
"below the ordinary boss floor" was too strong. Neither this lane nor the raid
owner has accepted native Aksis footing or a map-9 landing. Its exported
z−322.9..−271.9 bounds are source facts; static actor/start candidates do not
establish a floor. No personal carry probe may assume those bounds cover a
current player. It must independently qualify live position, source transform
and volume membership. The underlying volume artifact is unchanged.

## Accepted back-use context follow-up

The [version-3 input artifact](roi-raid-aksis-input-v3.json.gz) adds the exact
native context construction and rebind path, preserving version 2. Source
`8080286a` registers through GOT `019b2cd8`/GUID `8080cff2`; handler vtable
`01936520` evaluates through `0103fb30` to `003e1ab0`. The accepted pattern
`8179e9a0` has selectors `0/0/0`, selecting the original context actor08 for
both child targets and context. `003e1740` builds that owner context, while
`00111680` separately appends the accepted-use parameter to the input targets.
The nested rebind therefore does not preserve that appended target as its
effect owner.

Its attached entity `8179eb2e` contains effect `8179eb96`, identifier
`7f9ff50e`. This is an owner-context source effect, not a personal Guardian
stun receipt. The independent `guardian_boost` ID remains `d22e9530`; neither
the new effect nor the hard-ping name supplies an owned BAP interaction.
The actual source export and Python compilation pass. The compressed artifact
is 13,406 bytes, SHA-256
`58bfc4bb72562b14af5769dc2981bbadfa2f8c980b673cd4be114bb99c56854b`.

## Empowerment reattachment and personal query preparation

The earned `aksis-stun` projection now withdraws the prior boost filter and
holder before the next immutable assignment. A real serving-writer regression
uses the same ordered three target lives in both revisions and confirms an
actual empty/null write followed by a new attachment write. This prevents a
previous identical target set from standing in for native reattachment.
The focused cohort passed in 0.456 seconds and five race-enabled repetitions
passed in 8.278 seconds. These are projection checks, not physical stun evidence.

The separate `roi_raid_aksis_effect_probe.go` helper prepares a personal attached
effect query from the complete current source F12 roster. It includes the
qualified effect set then excludes every other occupied source player. Every
occupied slot must have a unique current admitted living identity; more than
six refuses rather than truncating. The frozen guard also rejects a newly
occupied slot. Cold F12 authorities use the shared ordinary whole-write helper,
and all original receipts are required before the query can qualify.

The six-person fixture initially exposed a test-setup issue: its connected mask
was hard-coded to the first four participants. The fixture now computes that
mask from its explicit party size. A first compile also caught Go's restriction
on slicing a returned array value; the production helper now stores the array
before taking its bounded slice. Neither correction weakens a native guard.

This is filter/publication preparation only. No sampler is automatically armed,
no zero count supplies a release, and no attached generic cannon effect supplies
an element, allocation, throw or impact. The actual installed monitor volume,
physical membership, fresh challenge and committed positive report remain
required by an eventual physical observer.

The personal filter and empowerment cohort passed in 0.628 seconds; five
race-enabled repetitions passed in 10.667 seconds. The full `TestROIRaid`
cohort passed BAP in 7.656 seconds and game in 6.191 seconds; BAP `go vet`
also passed. No monitor or policy capability was added by this helper.

## Cannon barrel resource qualification

[The compact source export](roi-raid-aksis-projectile-source.json.gz) closes
the previously untyped weapon-to-projectile candidate references. Each actual
dropped cannon contains its own real weapon component, whose source metadata
`80aacb58` names `barrel`, offset 3,712, schema `808022bd`. Complete native
registered fields identify ordinals 43/45 as resource fields at +`948`/+`958`.
Both point to the same element-specific entity in that variant: Arc `817a9a6e`,
Solar `817a84f2`, Void `817a854c`.

Native getters `006fdb40` and `006fdcd0` first try the runtime resource override,
then resolve the source resource and load the same +`948`/+`958` fields. The
artifact retains exact source hashes, named metadata, complete typed field
table and bounded getter disassembly. It is 4,772 bytes, SHA-256
`bca69b4f4fafecc67ac00703412c0ea81d20c19ceffa3cbd1595e03d612602dd`.
Actual regeneration and Python compilation passed.

Reproduce with `tools/ps4/roi_raid_aksis_projectile_contract.py --native-image
PRIVATE_NATIVE_ELF --tags PRIVATE_COMPONENT_AND_METADATA_TAGS --output
OUTPUT.json.gz`. Repeated `--tags` directories merge extracted resources and
must provide both component definitions and `80800000` named metadata.
The two resource fields' separate gameplay roles remain unresolved. Neither
this join nor the generic carry effects identify a BAP shot, charge duration,
matching-element kill, projectile allocation, impact or consumption.

## Accepted-use property notifications

The [version-4 input artifact](roi-raid-aksis-input-v4.json.gz) preserves version
3 and adds the actual post-use property references. Native `003ec510`, after
incrementing runtime accepted-use count, passes source definition references
+`2d8` and +`2f0` through `0030cc10`. Both reference the original component
definition; installed adapters `80ab07bc` and `80ab07bd` implement float-property
interface `80800539` with concrete `8080211f` methods 4 and 5.

The exact native table binds these to `003ec830` (remaining uses) and `003ec8b0`
(normalized cooldown). The notification dispatch continues through `00314140`
and `003141f0`; no BAP or F4 report producer is established by that path. The
back component's source count limit −1 makes remaining uses return 0, and its
source cooldown 0 makes normalized cooldown return 0. The raw accepted-use
counter is therefore not observable through these two property values. Siege's
distinct count-limit-1 socket can change its remaining-uses value 1→0, but still
needs an independently qualified report route; the Siege worker was notified.

The exporter now requires the actual property-adapter extracts, supplied by an
additional `--tags PRIVATE_PROPERTY_ADAPTERS` directory. The output is SHA-256
`7949588a3d5e08b6d85982207588ffef2a441b5d9396a270547c77e306e31d5b`.
Actual source regeneration passes. An initial exporter run caught a local
loop-variable collision with the earlier effect-field ordinal; the property
ordinal now has its own name. No gameplay observation was manufactured.

The final personal-filter guard follow-up also rejects a changed scene epoch
and an admitted participant omitted from the source membership roster. Its
source-identifier regression checks all five allowed IDs against installed
carry/boost artifacts and excludes the owner-context marker. Focused tests
passed in 0.435 seconds and race-enabled five repetitions in 6.638 seconds.

## Autonomous charge contact payload

A bounded audit of the already-extracted event definitions found a nonempty
contact payload on the world charge itself, not its held child. The real charge
entity `8179e54e` lists component `817ec387` twice at source indices 12 and 14;
an eventual lifetime observer must not assume a unique runtime instance merely
from that shared component tag. Its action at source offset 4,432 is kind 26,
with one `8080238e` target-payload row. Row +`50` points to subtype `80803207`,
whose +`08` resource reference names entity `817ec392`.

The [version-3 carry artifact](roi-raid-aksis-carry-source-v3.json.gz) retains the
exact source arrays, full typed payload layouts and registration join: subtype
GUID `ecc0a162`, class registration `019e2500`, GOT `019b4548`, runtime class
`0290f6c0`. Native `00518840` takes that subtype's branch at `00518ceb`, loads
its resource and reaches entity creation `00519130`. The created entity contains
effect component `817ec3a0`, identifier `19bb19ee`; this is not one of the five
qualified personal carry/boost identifiers. The focused source test forbids
promoting it to personal pickup evidence.

The artifact preserves the earlier carry versions and is SHA-256
`27933c4991d50b488e89a6cf6b460a7a4ed8c4659ca8dc093d88145a92e5fd87`.
Regeneration requires `--tags PRIVATE_WORLD_CHARGE_CONTACT_TAGS` in addition to
the preceding inputs. The private extracted payloads remain on epyc2.

This closes a physical contact source chain, not its eligibility or telemetry.
No source allocation, throw/release identity, BAP impact or consumption receipt
is inferred. A separate exhaust-vent damage investigation found rule mask bit 4,
whose dictionary label is `19d25b82` (`explosive`). Its actual mask consumer and
any SIVA-only restriction are not qualified, so generic vent bound death is not
used as a shortcut for charge/node credit.

## 2026-12-01: personal pillar query and serving guards

The [pillar source export](roi-raid-aksis-pillar-source.json.gz) joins the four
actual balcony F29 references to F58 volumes 211/220/229/238 and the installed
F28 `pm_charge`196 to volume279. All four entire transformed pillar polygons
and vertical extents are inside279. These are authored volume bounds, not safe
floor or observed player landing points. Native volume predicate callback
`00126390`, selected by the exact class registration/initializer, removes the
current candidates whose cached membership equals its `Inside` flag when the
operation is Exclude. Exact F12 inclusion followed by Exclude/Inside=false thus
retains only that target inside the chosen pillar.

The F28 runtime's reflected getter `00129a00` intersects its source-volume mask
with its filter mask and writes Any/All/count plus the authority identifier echo.
Its five-row method table and native sensed/authority descriptors are retained.
An F29 entry is insufficient: the trigger latches entry, and its incident tail
is a source hash rather than a later exit/challenge receipt.

[Version 2](roi-raid-aksis-pillar-source-v2.json.gz), SHA-256
`2108483aadd81132bc6d40a2552275b08f5cfa718aa5fd270c51f1931a7e94e4`,
adds all202 controller configurations in registry `3b251237`. The only explicit
packed references to F33:163/200 in this closure are their own declarations.
This does not recover original script control. Runtime query guards still refuse
any currently published holder targeting borrowed163; gameplay filter200 is
preserved. Actual source regeneration and Python compilation passed.

`roi_raid_aksis_pillar.go` now serializes singleton F28 queries through the one
actual simulator that owns both the global filter and map9 monitor. Split owners
cannot publish or consume them. A common transient sampler allocates monotonic
challenges across simulator handoff, while restoration leases retain each
simulator's own prior authority. Current target admission/life, source join/load,
complete ready roster, exact filter/monitor whole write, post-write sequence
floor, committed F28 record, challenge echo and count0/1 are all required. A
partial-write reply cannot become evidence merely because a retry later finishes.

The query rotates living targets and keeps each positive candidate. A negative
reply clears safety and tries the next unused pillar for that player on its next
turn. Timeout is one second; a source-readiness retry is100ms. The sample's
receipt-time freshness is frozen as max(500ms,250ms×(N+1)), capped1750ms for at
most six people, and additionally capped by the original density deadline. This
cadence is a disclosed server policy, not native effect expiry. Raid policy owns
acceptance and expiry; no query publication grants survival by itself.

The ordinary optional cold F12 is part of the same frozen publication. Cancelling
an entirely unwritten query preserves its original absence, rather than promoting
a generated baseline to an explicit publication. A written F12 or a distinct
later authority survives retirement. Cleanup retries its frozen native plan and
preserves a later gameplay replacement. The production PostDelivery hook refuses
nested runtime drains before taking Snapshot; outer activity drain performs the
query and empowerment acknowledgement after the runtime lock is released.

Focused real-writer tests cover these boundaries, six-person cadence, split and
transferred ownership, cancelled cold queries, frozen cleanup retry and later
replacement. Offline policy preconditions explicitly scaffold prior cannon,
impact, stun and density mechanics. No native pillar occupancy or density survival
has been observed. The new query does not resolve held cannon ownership, charged
matching-element damage, throw/projectile provenance or attributed back use.

## 2026-12-01: bounded Foundry attached-effect follow-up

After the raid worker observed a genuine physical beacon contact and native
Voltage Rising presentation, a narrow source trace followed beacon `8179eea1`
component `8179eeea`. Its complete native `8080244b` field5 is a resource at
+`68`, pointing to real pattern `8179ef1f`. The tagged nested conditional/action
tree contains three actual `80802388` attachment actions: offsets `858`/`c78`
attach entity `8179ef6d`, and `b98` attaches `8179ef6e`. Their effect components
`8179f009` and `8179f00b` use the already-qualified identifier interface and
contain IDs `d158ccd5` and `34cbebfd` respectively.

[The compact source artifact](roi-raid-foundry-attached-source.json.gz), SHA-256
`d081e0cda7f482257902a83c9ce015891836b3231e719742b2578575be10f25e`,
preserves this conditional structure, native typed field tables and source
hashes. The numeric effect field at +`294` is0 versus99; it is **not** named
stack capacity without its consumer. The conditional tests, activation/expiry
and exact recipient remain unqualified. The existing native attached-ID
predicate tests attachment rather than a separate active state, so an old effect
at a zero timer must not authorize a new pickup. No production allowlist or
Voltage credit was added. One unrelated leaf action has no independently decoded
native field table and is recorded explicitly as such; no semantics are inferred
from its prefix. The exporter actually regenerated and compiled successfully.

The [separate pillar validation record](roi-raid-aksis-pillar-validation.json)
freezes the new serving/source file hashes. Final focused BAP checks passed in
0.870s and BAP vet passed. Five race-enabled repetitions of the same production
files, including sequence-floor and registered density-drain tests, passed in
18.299s; a subsequent test-only timer cleanup was checked by the focused cohort.
This supplements the earlier offline validation record without changing its
historical hashes. Shared expiry/scheduler integration is owned and tested by
the raid worker separately.

The raid worker then independently synchronized the exact stable production
hashes and completed shared integration: all `TestROIRaid` tests passed
(BAP8.665s/game6.947s), the native beacon/room/pillar/refuge subset passed five
race-enabled repetitions (BAP17.538s/game67.501s), and workflow-pinned staticcheck
passed for BAP/game. Those checks include the shared current tuple, frozen
receipt expiry, density cutoff and scheduler hooks. These remain offline serving
and reducer tests rather than actual Aksis gameplay acceptance.

A follow-up fixed-actor audit first found that the three Captain templates and
three Servitor templates each share a base AI interface; that alone appeared
ambiguous. The coordinator supplied the preserved producer's actual precedence:
`80801333` initializer native+28 overrides interface+8 unless it is the sentinel.
Every existing Captain/Servitor tier has an explicit +28 override matching the
current per-element C12 matcher. The mismatch suspicion was withdrawn without a
production change. The source regression now selects that initializer field
explicitly instead of trusting the coincident candidate choice name; it passes
in0.249s. See `notes/fixed-actor-combat-identity.md` and the campaign's complete
native/legacy typed joins for the producer contract.

## 2026-12-01: projectile labels and query negative controls

[Projectile source version2](roi-raid-aksis-projectile-source-v2.json.gz),
SHA-256 `5ccf1501c29eec2328fe2329a53ef91b4292da5bfa7a742899484be297add0b5`,
adds the exact native `808020ac` field12 at +`128` (a hexadecimal offset) as a
resource reference. The Arc/Solar/Void components select damage-impulse assets
`817a9a90`/`8166a1fb`/`817a855e`, each using named metadata `80aacba2`.
That metadata explicitly places damage type at +`b8` and labels at +`c0`.
Their numeric types are2/1/3 and their three `80800365` rows resolve to source
hashes `b79bb03c`, `bcc56192`, `02bb5344` in dictionary `80aacb82`, at indices
3/206/94. This is a label join, not an attributed C12 cannon attack.

The complete native dictionary contains225 distinct entries and12 contiguous
selector ranges after14 independent flags. Its seven-byte compact form consumes
exactly56 bits and has no legacy padding bit. The exporter preserves every hash,
range, metadata field and selected native field with source checksums. Existing
shared shotgun behavior was not changed. Reproduce the new source-only export
with the projectile tool's `--damage-labels` flag; the original invocation still
emits the preserved version1 contract.

[Foundry attached-source version2](roi-raid-foundry-attached-source-v2.json.gz),
SHA-256 `bc75e792917bf090acf14ab1dcf9f7e5399572eaf7820350f14707166323b6af`,
adds native runtime `80802a9e` class and method-table joins. The source component's
methods `003f0e40`/`003f0f70` resolve input entities and add/remove exact handles
in its64-target array at runtime+`30`. Updater `003f0b10` builds the configured
pattern context from those handles. This establishes an internal target
lifecycle, but that method table has no `GetSense` hash `12d35ead`; it supplies
no attributed BAP contact report. The attached child's actual `80802c02`
countdown source has float15.0 at +`64`, name `80798c69`, numeric word5 at +`68`
and expiry pattern `8179f0be`. Activation, stack semantics and ownership remain
unqualified.

A possible volume-free F24 query was independently rejected. Holder runtime
`80800510` resolves to method table `01917530`; getter `00122f50` produces the
`8080048a` sense. Its Boolean is the result of resolving the definition's own
registry/slot reference through `002d74e0`/`002d7500`. The source field at +`40`
is that controller reference, not the prefab resource at +`68`. Its signed32
value is authority Unknown04 copied from runtime+`1b4` to+`210` by `00122d60`/
`00122db0`. Neither field reports how many filtered players match. This closes a
negative control without adding another observation capability.

Both actual source regenerations, Python compilation and diff review passed.
No controller, service, profile, cache or native code mutation occurred in this
follow-up. Private extracted resources and full function diagnostics remain on
epyc2; the tracked artifacts contain compact source facts, hashes and bounded
consumer disassembly.

## 2026-12-01: Foundry four-stack and station criterion consumers

[Attached source version3](roi-raid-foundry-attached-source-v3.json.gz),
SHA-256 `4b06a06be977f70ec3cd721eca38f575bb0fd46fe89ce27be1350933a1a5e9a7`,
closes the exact integer-property callback. `8179f00d` owns `fragment_stacks`;
its single inclusive `[4,4]` row selects `8179f0bd`. Native setter `003e74c0`
compares both bounds and dispatches that pattern at `003e770c`. The pattern
attaches charged entity `8179f18a` / `charge_buff` `22ea417b` and removes
`buff_fragment` `34cbebfd`. Its constant999-second modifier lifetime is distinct
from the entity's retained15-second countdown. Expiry attaches a different
`charge_buff_flag` identifier `e2fbb5ec`. Earlier speculation that timer expiry
itself created the ready state was withdrawn before any policy change.

Native `233a` now joins its factory to actual attached-ID consumer `003f2330`;
generic `00117770` independently qualifies the criterion inversion bit. Native
`2906` joins its target loop to local identifier event `299f`, source adapter
`80aacb9d` and `255d` receiver method13 / `005ce7b0`, including the matching-ID
compare and group-removal call. This cleanup path is distinct from the raid
worker's separate `2761` incident investigation.

[Station source version4](roi-raid-foundry-attached-source-v4.json.gz),
SHA-256 `88b7d59003d3b1d0eeb311484102a599ee1c47c103adbb921699fa3ff076e049`,
adds actual unmanaged station `8179ee80` / interactable `8179ee99`. Its criterion
at **hexadecimal file offset `0x744`** requires positive `22ea417b`. Inherited
native method `003c5550` checks that criterion against the candidate player at
`003c5721`; flag `0x10` can skip it. The ordinary UI caller's flags therefore
remain a boundary. Actual activation `003ec510` checks authority/cooldown/count
but does not repeat the criterion. Accepted pattern `8179eeef` directly cleans
the charged effect, then emits named action `06fbb745`, without target rebinding.
No source-based personal beacon or deposit credit was added.

[Actual-source validation](roi-raid-foundry-attached-validation.json.gz),
SHA-256 `ccbc38ec419ccaf9ffb37dce1492d8f0e47bd96c592aea3dbbb5d03ae6f0b01b`,
passed the original source and rejected all eight independent mutations:
lower/upper stack threshold, charged identifier, charged lifetime, countdown
target, expiry identifier, station inversion and station identifier. The tool's
new `--conditions`, `--station` and `--validate` flags reproduce these passes.
Original version1 and version2 invocations remain supported. Source extraction
and regeneration stayed on epyc2; only compact derived artifacts were copied.

## 2026-12-01: distinct native expiry-punishment dependency

[Source version5](roi-raid-foundry-attached-source-v5.json.gz), SHA-256
`591b455b6ce4865677dcfeb041b44c62795d88b6377c6d95c062779d870262d9`,
extends the previous source passes without altering their preserved artifacts.
Expiry flag component `8179f1f4` has lifetime bytecode `34003e00` with constant−1.
Holder `9248431d:24:77` / config `8179ee73` attaches entity `8179ee96` on map21.
Its actual event `8179eedf` has kind24 `80802402` action at hexadecimal `0xf20`,
selecting resource `8179eeed`. That resource is an authored `damage_impulse`
using named metadata `80aacba2`; its description prefix numerically contains
400000/400000 and its damage type is2. The export deliberately does not name
an independently unqualified amount subfield.

Native event registration at `00515f50` selects handler `00516160` for kind24.
The latter constructs native damage through `004ffd80` and applies it through
`004f3420` to its context entity. F33:88's config `8179ee5a` contains no expiry
identifier or recovered filter assignment. Publishing IncludeEffect(`e2fbb5ec`)
with actual holder77 would therefore be a disclosed reconstructed policy join,
with ordinary current-body, phase and wipe withdrawal. The raid worker owns
that separate experiment. No server-timer death or deposit credit was added.

[Eleven actual-source controls](roi-raid-foundry-punishment-validation.json.gz),
SHA-256 `ee8501c3fc8d2376aa891c29a35244cb046e76b600dfdda8385f1391533d2f92`,
add changed expiry lifetime, punishment entity and authored damage type to the
eight earlier negatives. Actual regeneration and all eleven rejections passed;
Python compilation and whitespace review passed. Reproduce with the same tool's
`--punishment`, or `--punishment --validate`, with the documented private closure.

## 2026-12-01: actual Aksis accepted-use player producer

The raid worker's independent `2761` factory/manager qualification prompted a
review of the already-preserved back pattern `8179e9a0`. Its first two direct
actions, **before** the marker rebind, are `2761` identifiers `8039f200` and
`95863f88`. The installed catalogue independently joins them to native1932
(selector3/player) and2290 (selector0/non-player). The prior empty hard-ping
contact list remains an accurate negative; it is simply not the only producer.

[Named source version2](roi-raid-named-incident-source-v2.json.gz), SHA-256
`facbd38f88f6e6ad685ca4bf50f68242103736188a214dcd64e109a774fa18bd`,
preserves the previous five station/socket IDs and adds these two distinct
selectors, source action order, actual interactable-to-pattern link and its
native attached-ID alternatives. Only1932 extends the player decoder's allowlist.
2290 is explicitly rejected there. Original source version1 remains preserved.

New serving file `roi_raid_aksis_back.go` consumes the normalized real player
payload before generic combat decoding. It requires matching header/player,
current admitted life, the actual empowerment revision, no held item, no pending
teleport publication, exact published F24:101/F33:151 boss target and F24:55/
F33:201 personal boost with explicit source F12 authorities. The positively
observed boss generation must still be live. The receipt ID includes epoch,
native admission/join and serial and deliberately excludes the changing teleport
position, so an old C12 cannot authorize a subsequent stun.

The native back criterion is separately OR(`charge_normal_mode`, `charge_primed`),
whose FNV1 IDs are `124ad08d` and `1470a6cb`; the actual source effect on holder54
entity `8179e318` is `charge_primed`, constant−1 lifetime. This is distinct from
`guardian_boost` (`d22e9530`) and `guardian_boost_applier` (`043df850`). The
original target/phase assignment of holder54 has not been recovered; no speculative
mode/charge grant was added. The real1932 endpoint and ordinary native UI
eligibility remain separate acceptance boundaries.

The focused native named-player/back cohort passed remotely in1.351s. Its prior
combat/carry/charge impacts are explicitly trusted prerequisite fixtures; the
tests own encoded native back payloads, real party boost/back-gate publication,
and subsequent stun. A first fixture run correctly refused the unrelated
unimplemented cannon-release command; only those disclosed prior release
commands are now fixture-acknowledged. A replay test also caught the expected
roster reshuffle: it now uses the one genuinely empowered player common to both
revisions, so replay rejection cannot be explained merely by lost empowerment.
Further failed-write/retired-boss and race checks follow in the next addendum.

## 2026-12-01: staged normal-mode priming assignment

The coordinator authorized a bounded reconstruction after independent
corroboration. A firsthand [normal-mode Bungie walkthrough](https://www.bungie.net/en/Forums/Post/215691462)
from17October2016 places three empowered Guardians before the first teleport
and rechecks after the first two stuns. The [September2016 firsthand guide](https://www.reddit.com/r/DestinyTheGame/comments/54azp6/spoilers_comprehensive_wrath_of_the_machine_guide/)
also requires an empowered player for each back slam and subsequent reassignment.
These sources differ on the precise initial Captain boundary; the existing
Captain-phase scheduling remains disclosed reconstruction.

An installed second consumer corroborates the effect's gameplay role: the
three `boss.o_boost_object[0..2]` placements (F4:111..113) share template
`8179e3c5`, whose interactable `8179e42a` requires positive `charge_primed`
`1470a6cb`. The actual back accepts that ID or the distinct normal-mode marker.
[Input source version5](roi-raid-aksis-input-v5.json.gz), SHA-256
`985784385117fdcd8753cd37053997cbbbc5e7ca6987d94e77fc2ffb32d3fbfe`,
preserves holder54's real entity-to-effect linkage and this independent plate
criterion. Its original script target assignment remains unrecovered.

The [scoped policy record](roi-raid-aksis-priming-policy.json) distinguishes
source operands, retail behavior and the reconstruction. Priming holder54/
filter200 now uses exactly the same frozen three source F12 lives as native
boost holder55/filter201. Both must finish every recipient's whole publication
before assignment ownership commits. No alternative normal-mode flag, blanket
party permission, platform permission or client-check change was introduced.

Both pairs withdraw on earned stun, density, opening/reset, final stand and
wipe. A published lost/replaced life is removed from both while surviving
original owners remain. The guard-boss lost-player receiver returns actual
native cleanup commands; its durable marker cannot acknowledge a partial write.
Its frozen guard retains the original assignment revision and all historical
life tuples, including the removed owner. A separate removal-only reconciliation
handles changed native admissions. It intersects existing references and cannot
select a new player or regrant a cold/reconnected life. An obsolete pending
maintenance plan retires before a newer durable command, avoiding a publication
deadlock and preserving the ordinary frozen outbox retry.

The focused paired-effect/back/lifecycle cohort passed remotely in5.034s.
It includes actual failed-third-recipient removal, untouched historical
assignment, C03 replacement, another lost life during a failed cleanup, and
durable loss replacing side maintenance. The new pair's source exporters compile
in memory without local cache writes. Full raid/race/static checks are running
against a refreshed private source copy. Native empowered-positive and
non-empowered-negative back interactions remain unverified and are required
before claiming actual Aksis gameplay parity.

The final coherent private-source run passes the complete `TestROIRaid` BAP
cohort in13.357s. Five race-enabled repetitions of the named-player, back,
paired-effect and lifecycle suite pass in139.511s. Workflow-pinned staticcheck
v0.8.1 passes for BAP using Go1.26.11. JSON, memory-only Python compilation and
`git diff --check` also pass. An earlier full check in the old private clone
failed two Vosik room tests because newer shared publication/deadline hooks
were missing there; synchronizing the small shared source dependencies resolved
that without weakening any room proof or changing the Vosik implementation.

[The exact validation snapshot](roi-raid-aksis-back-priming-validation.json)
records owned and shared context hashes, commands and acceptance limits.
No client controller, service, platform grant or game binary was changed in
this offline stage. The raid worker receives the stable source files; actual
native empowered-positive/non-empowered-negative acceptance remains required.

## 2026-12-01: shared charge local-clock negative

After the Aksis handoff, the catalogue worker transferred the bounded `287b`
factory lane. Actual charge interaction `817ec38f` selects `817ec397`. Its
single `287b` action targets identifier `b5bf3043` with optional state13 and no
float override. The native factory registration `019cf3b0` / GOT `019b2d70`
resolves vtable `01936340`, wrapper `0103f990` and executor `003e41f0`. That
executor emits local `8080267b`, rather than using the named-incident manager.

The matching source receiver is countdown component `817ec38b`, duration20.
Adapter `8165e3d0` selects runtime `80802a8a` method4 at table `019a4aa0`, native
`003f0230`. It compares the identifier, optionally updates a scalar, and copies
state13 through `0010b370` into the local clock flags. The exact state semantics
remain numeric. The source's raw binding-key bytes `cf da fd 69` normalize to
little-endian `69fddacf`; early exporter assertions rejected an incorrectly
transcribed numeric key before producing an artifact.

[Carry source version4](roi-raid-aksis-carry-source-v4.json.gz), SHA-256
`bcc47268f404887a9874dd80b8a35f4cc1adc28f6ce2cd23ebdf2ba45a1ff192`,
adds this bounded source/native trace under `--clock-control`, preserving the
default version3 output. [Four actual-source controls](roi-raid-aksis-carry-clock-validation.json)
reject changed state, countdown ID, duration and receiver ordinal. Regeneration
passed. No possession, allocated object identity, player, throw or impact was
inferred. The coordinator then assigned the bounded Foundry station probe;
this timer trace remains a negative source handoff.

## 2026-12-02 UTC: native hit classification transport

After the bounded Foundry station handoff, the coordinator reassigned common
cannon/charge allocation and charged impact. Existing autonomous source drops
were retained: Captain/Servitor death does not become a synthetic pickup, and
the single out-of-map F4 relic prototype is not relabeled as every native drop.

The native hit's compact classification now joins the actual C12 publisher.
`00511300` reads hit+`28` through inverse `00316940`/`00317e50` into32 bytes.
The hit-bearing branch of `00534e80` at `00535410` copies those bytes from
stack−`3e0` to context+`2e4` (context base stack−`370`). Dispatch `00535e76`
retains that context. Publisher `01045b70`, at `01045c89`/`01045c98`, compresses
context+`2e4` into native incident+`4b` through `003168e0`/`00317ba0`.
Hit+`26` separately reaches context+`2c0` and incident+`40`. Its semantic name
is still withheld. The script damage-impulse specification's import into this
hit is a remaining boundary.

`tools/ps4/roi_raid_aksis_projectile_contract.py --hit-producer` exports
[version3](roi-raid-aksis-projectile-source-v3.json.gz), preserving the default
version1 and `--damage-labels` version2 modes. Exact instruction checks retain
the native branch, copies and codec. [Seven source controls](roi-raid-aksis-projectile-hit-validation.json)
mutate actual instruction bytes in a read-only validation overlay, and all
reject; no mutated image is executed. Reproduction uses the prior private
projectile dependencies and exact supplied executable.

The separate `orbis_combat_attack.go` decoder checks native dictionary80aacb82:
225 hashes,14 flags,12 ranges,56 bits and no padding. It leaves PS3 classification
unchanged and is not yet wired to progression. Actual anonymized native King
reports exercise the full ordinary Orbis incident translation and combat
decoder before classification. Report1649, temporally associated with the one
Golden Gun cast, contains indices3/149/182/183/206/217; mixed-attack report1838
contains9/149/182/183. Two cannon source labels overlap the Golden-associated
report; the third,94, does not. This is an explicit negative against a two-label
cannon shortcut, not proof that a three-label match uniquely identifies one.

No actual cannon allocation, charged hit, charge possession, throw, in-flight
projectile or impact/consumption report has been accepted. Shared policy keeps
those gates closed. The native Foundry four-contact/107 and expiry experiment
are separate evidence supplied by the raid controller.

The same source pass found the actual native84-byte damage-rule consumer
`004f4cf0`: independent inclusion/exclusion type gates and inclusion/exclusion
label-overlap gates, skipped by bytes+`48..4b`. Overlap helper `003167a0`
ANDs all eight32-bit words and negates the empty-set test. `005157a0` evaluates
rules in source order, returning the first passing rule's scale, otherwise the
section default. This replaces no server behavior.

`--damage-rules` emits [version4](roi-raid-aksis-projectile-source-v4.json.gz),
joining that consumer to actual shared Servitor component `8179e486`. Section
`9d34d4bd` has numeric kind3/default0 and one rule accepting types1/2/3 plus
label3, scale1, both exclusion gates skipped. It therefore supplies no
independent matching-element or charge-duration proof. [Eight instruction/data
controls](roi-raid-aksis-projectile-rule-validation.json) reject changed native
gate/branch/stride/overlap polarity and source type/label/skip/scale bytes.
The optional modes preserve versions1–3. Metadata80aac4e7 is an additional
private source dependency.

Focused Go checks passed in the private remote copy: native attack/report and
legacy shotgun controls, then the same cohort under race detection count5
(5.337s). Pinned staticcheckv0.8.1 for BAP passed using Go1.26.11. AST, artifact
hashes, scoped formatting and diff review passed. Exact artifact/file hashes
are in [the validation record](roi-raid-aksis-attack-validation.json).

A complementary F4 pass rejects a tempting allocation shortcut. The exact
`808007d9` typed field0 is the reference at+`c`. Creation `00124e10` first builds
the authored placement context, resolves the optional reference through
`00109880` into context+`20`, and calls `0032e080` → `0032dbf0`. The latter calls
allocator `0006e750`, initializes a fresh entity record, and copies the context's
separate +`80` instance identity to entity+`a0`. Binding the one out-of-map
`o_relic_grenade` prototype through Source is therefore not an existing-drop
adoption mechanism in this creation branch.

The reusable checker is `tools/ps4/roi_raid_managed_object_contract.py`, with
[native source](roi-raid-managed-object-source.json.gz) and [five rejected
instruction mutations](roi-raid-managed-object-validation.json). It does not
generalize the other F4 selection/update branches or change the projector.

The next bounded dependency pass extracted all seven actual vent templates
`8179e401/403/405/407/409/40b/40d` and their component closure on the private
host. `roi_raid_aksis_impact_contract.py` exports each distinct damage component,
base15600, dead-object incident data0, complete section rules and responses.
Every vent's `e1c5a72c` section has default0 and one type4-only/scale1 rule,
skipping the label gates. Its zero-vitality response uses `80802461` then
`80802291` with entity references. This is a source gate, not a player-attributed
impact or proof that ordinary disappearance is death.

The previously qualified charge contact creates `817ec392`; that entity's
event component `817ec3a1` has a typed one-shot `80802045`, raw kind18. Native
registration `004cb7f0` installs start `004cb8a0`, which reaches indirect
dispatch `00353640`; update `004cbad0` reaches the same dispatcher. The raw
selector remains numeric. Its receiver and actual role are still unresolved,
so this is not called damage, detonation, a BAP receipt or charge consumption.
Immediate vent response entities also contain event/effect/status components;
no named incident producer is inferred from them.

[The source](roi-raid-aksis-impact-source.json.gz) and [five rejected
controls](roi-raid-aksis-impact-validation.json) retain exact hashes and offsets.
The controls change a vent type mask, vitality, dead-object data, contact action
kind and native indirect dispatch. No trial service/controller or gameplay
projection changed during this source pass.

## 2026-12-02 UTC: bound dictionary and retained terminal attack

The dictionary's global producer is now independently joined. The pointer at
GOT `0191a910` is the class object for schema `808006ba` (registry `01927450`,
GUID `12f25aea`, storage `0269f640`), rather than a tag ID. Callback `00318180`
passes that class to global lookup `00340000`; `000e8bd0` compares actual type
identity and native ancestry. The returned resource handle populates cache
`02689938`, which the hit compact codec reads through `00318050`.

The installed `tag_meta --same-reference80aacb82` query independently reports
exactly one808006ba entry, `80aacb82` in `ps4_globals_0156_5.pkg`. The native
type index has no derived classes. `--package-class-report` emits
[version5](roi-raid-aksis-projectile-source-v5.json.gz), embedding the public
metadata query plus checked selector/type-comparison code. [Seven controls](roi-raid-aksis-projectile-dictionary-validation.json)
reject ambiguity, wrong tag/package, duplicate entry, wrong GUID/GOT selection
or comparison field. Default/optional versions1–4 regenerate with semantically
identical decoded JSON. No protected key, license or gameplay observation is
part of this report.

The raid worker owns the shared reducer extension; this lane supplies
`roi_raid_aksis_attack.go` and the narrow C12 input call. The optional v1
`nativeAttack` freezes exact raw bytes and numeric context40, current actor
generation and its producing round, original serial/receipt time, scene epoch
and reporting C03 admission/join. Its `attackerCharacter` comes only from the
actual attacker field. `attackerCurrent` exists only after that actual key
resolves to its own current authenticated, living native admission; there is no
reporter fallback. Invalid selectors preserve raw data with `compactValid=false`.

The shared JS whitelists matching raw bounds/source/generation/round/serial/time
into `terminalWitness.nativeAttack`. Later F2 retirement retains that original
evidence. This closes a loss of useful native evidence before the actual cannon
allocation/charged-hit producer is resolved. It grants no `cannonTerminal`,
element, charge, pickup or impact permission.

The serving regression adapts only actor identity/map/serial of the already
anonymized King capture, preserving its actual attack bytes. It is explicitly an
offline Aksis fixture, not an observed Aksis cannon hit. Additional negatives
cover missing/NPC/foreign/expired attacker, missing C03/join, wrong generation,
missing actor round, malformed selectors and frozen evidence after life/round
changes. Existing actor-terminal negatives still pass.

Full scoped Aksis/native/legacy tests pass BAP9.248s/game3.895s. The focused
race cohort count5 passes BAP14.056s/game7.438s. Staticcheck first caught an
unused initial state variable in a test; that declaration was corrected, the
final focused cohort passed0.332s and staticcheckv0.8.1 BAP/game exited0 under
Go1.26.11. Production and exact shared-source hashes are retained in
[the validation record](roi-raid-aksis-attack-validation.json). No native Aksis
allocation, thrown charge or actual impact was accepted during this increment.
