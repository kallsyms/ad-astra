# Wrath of the Machine normal: offline contract, 2026-12-01

This work is on the private `ps4` branch. No push, emulator launch, live raid
clear, earned raid unlock, inventory reward or native checkpoint pass is claimed.
The complete normal-mode policy runs in the durable mission runtime. A production
BAP adapter currently qualifies travel/occupancy and boss vitality observations,
and projects the authored phase/objective authorities. The raid remains absent
from ordinary Director registration because several native mechanic consumers
and the encounter-effect projector are still unresolved. Unsupported effects
return an error and retain their durable command.

## Installed identities and source closure

The source is CUSA00219 01.33, build `56578.17.04.12.1251.evil`, installed on
the agreed `epyc2` lab. Extraction/build workspace: `~/d1-ps4-lab/roi-raid`.
The game and raw extracted assets stay ignored/remote. Durable normalized
evidence is:

- [Activity, phase, quest and reward identities](roi-raid-identities.json), with
  exact source offsets, resource hashes and public-definition row hashes.
- [Full scoped source catalog](roi-raid-source.json.gz): 50 object tables,
  6,145 declared slots, 2,334 bound descriptors, 25 scene states, 4,668 source
  resources, zero missing extraction dependencies. `entity_placements_decoded:
  false` is retained; this is not a decoded entity/pattern closure.
- [Normalized runtime catalog](../../v2/internal/bap/content/orbis56578_roi_raid_sensor_catalog.json.gz).
  All authored scene groups remain present. The five raid maps are not used
  as an excuse to discard declared global constructor dependencies.
- [Independent native field descriptors](../../v2/internal/bap/testdata/roi-raid-native-authority.json.gz),
  19 authoritative/observed schema rows and their typed descendants, including
  executable and descriptor-export hashes.

Normal public activity `260765522`, type `2043403989`, is native Director index
380. Its descriptor is active `80a63a73+0x22c78`; relative string field `+0x58`
names `raid_promise`. The named activity root `8179e001` joins scenario
`8179e00b` at `+0x40` and companion `8179e00a` at `+0x44`, from
`ps4_cosmo_plaguelands_activit_07cf_3.pkg`. The scenario's physical destination
name is separately `cosmo_plaguelands`; it is not the activity symbol. Private
checksum `b298315e`, public checksum `6f6109d6`, scenario hash `5784b393`,
scenario registry `2abaeb83`. All 25 states are resolved.

The scenario phase array at `+0x58` has ten `8080073f` rows beginning at
`+0xac0`, stride eight. Its second words are retained as unnamed flags (2/3),
not called checkpoint ordinals. Native scene/controller ownership gives:

| Phase | Map | Registry / principal source |
| --- | ---: | --- |
| `foundry_phase` | 21 | `9248431d`, object `8179eded`; Vosik F2:50 |
| `nest_phase` | 24 | `2abaeb83`, completion monitor F28:223 |
| `nest_boss_phase` | 24 | `9d51e118`, object `817a4544`; Vosik F2:10 |
| `nest_exit_phase` | 24 | `2abaeb83`, exit F29:229 |
| `horizon_cinematic_phase` | 23 | `89ee93a7`, cinematic F6:96 |
| `horizon_phase` | 23 | `89ee93a7`, object `8179f4d1` |
| `horizon_trench_phase` | 23 | `2abaeb83`, exit F29:241 |
| `guard_caves_phase` | 22 | `2abaeb83`, airlock monitor F28:244 |
| `guard_phase` | 9 | `c51f1499`, object `8179e133` |
| `guard_boss_phase` | 9 | `3b251237`, object `8179e132`; Aksis F2:93 |

Common object `817a4917`, registry `24c67333`, supplies scoreboard F15:0,
hard-wipe F34:1, timer F17:2, lifetime F16:3 and sixteen players at F12:4–19.
The actual activity definition says min party 1, max party/players 6, no
matchmaking, activity level 42. Retail's suggested 370 Light is a recommendation,
not a fabricated minimum-party or hard Light admission rule. Campaign/DLC
authorization must remain independent of this static content registration.

## Retail contract and reconstructed policy

Contemporary [normal-mode guide](https://destinygamewiki.com/wiki/Wrath_of_the_Machine)
and its linked encounter videos establish the ordered encounters, charge
mechanics, monitors, repair relays and empowerment. The
[May 2017 walkthrough](https://www.digitaltrends.com/gaming/destiny-wrath-of-machine-raid-guide/)
provides an independent comparison for role sharing and traversal. The
[Aksis walkthrough](https://www.destinypedia.com/Wrath_of_the_Machine#Perfection_Complex)
distinguishes containment from the actual final boss. Sources differ on carry
and damage timings; those disagreements are not silently assigned wire meaning.

The durable policy implements:

- Foundry: four personally held voltage stacks, a refreshed 15-second personal
  deadline, four full deposits into each of three spinners, Voltage Eater
  interference, separate physical SIVA-charge creation/carry/impact, shield
  depletion/recovery and retreat. The approximately 15% retreat threshold is
  server policy driven by an admitted positive native body getter. One runner
  can service multiple stations; no artificial six-player plate requirement.
- Vosik: three lane charges per sub-cycle, nine effective shield impacts,
  separately observed native shield depletion, fifteen normal monitors, four
  single-use clean rooms, up to two offered rooms, each player's actual room
  occupancy and closed-door protection. Killing Vosik is distinct from the
  opening retreat. Optional challenge rules and Heroic's six-charge/large-monitor
  changes are excluded.
- Siege Engine: two turrets before the core, an actual breach and wall crossing,
  three separately produced repair parts, exclusive carriers, native carry and
  exhaustion deadlines, matching installation sockets, Meksis before ramp access,
  repair expiry, all three installations and the final encounter-exit producer.
  Failed or absent native carry/release/installation evidence cannot advance it.
- Aksis containment: three elemental cannon roles, matching-element Servitor
  terminals, independently created SIVA pickups, thirty-second personal charge
  lockout after dropping a cannon, exact distinct target sets of 2/3/7 vents and
  failure on a live Servitor reaching its destination. Killing a captain or
  Servitor never itself creates a pickup or claims raid completion.
- Aksis finale: three normal shield charges, three distinct current empowered
  players, four teleport positions, native held interaction by the current
  empowered player, changed empowerment between stuns, three stuns per damage
  cycle, four consumable safety pillars and a final stand at approximately 5%
  admitted health. Its bounded ten-second final-stand deadline is explicitly
  reconstructed, not recovered retail timing. A separate qualified final boss
  terminal is required for once-only completion/results commands.

Player hands, voltage, lockout, exhaustion, empowerment and protection belong to
individual admitted lives. One object cannot have two carriers. Disconnect/death
withdraws ownership but does not manufacture a native dropped object; release
acknowledgement is required. Wipes invalidate scene epochs, observations and old
player lives while retaining the current earned phase. Runtime reloads preserve
deadlines and pending commands. Ordinary Director checkpoint ordinals/spawns
have not been recovered, so the candidate does not register a checkpoint policy.

## Native ownership and projection implemented

`roi_raid_input.go` uses actual decoded C12 F29 incidents for Foundry/Nest/
Nest-exit/Siege/Trench exits and committed C06 F28 reports for Nest/airlock
occupancy. It requires the exact primary stream, authenticated character/service
token, published and Started owned player, loaded source map, native load epoch,
settled scene and published enabled authority. Monitor reports additionally
require their own retained record/sequence, echoed current challenge and a
positive matched count; vacuous AllMatched never qualifies.

F29 producer receipts do not gain a new identity merely from a join/scene
revision. Combat exit producers stay disabled until earned. These reports do
not mark combat complete. C06 F2 boss vitality uses the shared committed native
generation proofs and current published enabled actor authority. First zero,
retirement, stale/unadmitted generation and full/default getters do not produce
damage or a terminal. Native four-bit quantization is decoded with its actual
endpoint/interior rule; the positive Foundry getter drives server retreat
without an invented `nativeRetreat` callback. Aksis's final stand is likewise
server-owned health policy.

The exact installed descriptors confirm existing carriers: F22 component
`80803087`, authority `80803217`, sense `80803167`; F32 authority `80802a1b`;
F5 authority `808029a1`. These schema names are not Orbis-only blockers. The
independent descriptor walker verifies bit extents for the production F32, F16,
F29, F28 and F22 writers. It does not prove any particular device's endpoint
polarity, interpolation, collision or visual execution.

## Quest and reward boundary

The installed parent quest is `2601139673`; `Metal and Flesh` step
`1385128313` has three separate one-count objectives: `158750103` (Slay the
Archpriest), `2520300583` (Repair the Siege Engine), `3096025290` (Slay Aksis).
The successor is `3672764486`, Speak with Shiro-4, objective `896435757`.
Its installed values award **two** actual SIVA Cache Keys, public hash
`3815757277`, native item index 6183. The separate material/display item
`3224304722`, index 6184, is not interchangeable. This agrees with the
[quest sequence](https://destinygamewiki.com/wiki/Wrath_of_the_Machine_(Quest))
on the hand-in and key type; quantity comes from installed metadata.

Normal activity completion flag is `3546642005`. The public reward row
`1772473720` is the descriptive Raid Set Gear entry, not a recovered concrete
drop roll. Boss reward chests and keyed SIVA caches are distinct; cache text
states once per week. No concrete random loot table, per-character weekly
policy, key consumption, quest hand-in transaction or actual inventory delivery
has been inferred or enabled here. Normal cache/loot execution and the three
separate quest credits still require investment integration after native earning.

## Validation and remaining work

Focused epyc2 checks pass for the exact candidate files:

```sh
GOMAXPROCS=4 go test ./v2/internal/game ./v2/internal/bap \
  -run '^TestROIRaid' -count=1 -timeout 60s
GOMAXPROCS=4 go test ./v2/internal/bap \
  -run '^(TestROIRaid|TestPackageSceneCatalogDiscovery|TestPackageSceneCatalogLoadsLazilyAndMatchesSensedSchemaIndex|TestActivityRegistryCatalogsAndChecksums)' \
  -count=1 -timeout 90s
```

Policy fixtures cover all five encounters, per-player exclusivity, simultaneous
competing carries, wrong-element/wrong-socket negatives, distinct target sets,
personal survival, current empowerment and failed whole-write/reopen outboxes.
BAP fixtures use actual `activityInstance.input` dispatch and production
projection. Trusted semantic prerequisite setup is explicitly labelled; it is
not native gameplay. The native F2 discriminator drives retreat from encoded
positive damage, with zero/default/retirement/generation controls.

The first broad game-package run found three missing *snapshot fixture files*
outside the implementation directories, not raid failures. They are recorded
for materialization and a targeted rerun; this log does not call that initial
run a passing full suite. Formatting and `git diff --check` pass. The coordinator
owns final coherent-tree validation. No push or emulator was attempted.

Still required before normal raid registration:

1. Follow native entity/component inheritance and placement arguments beyond the
   closed descriptor catalog. Resolve physical charge, cannon, repair-part,
   monitor-terminal, Servitor destination and player-filtered protection producers.
   The current semantic fixtures cannot substitute for those producers.
2. Complete every encounter-effect command in the production projector, with
   exact device/holder filters, channel polarity, AI routing/populations and
   server-owned cadence. Current unsupported effects intentionally retain outbox
   commands. Repair/breach, teleport, monitor/density timing and native final
   terminal qualification remain separate boundaries.
3. Wire shared readiness/reconnect/player-life and checkpoint policy for all
   participants, then actual reward/quest/cache transactions. Do not register a
   traversal-only adapter as a finished raid.
4. After the initial offline adapter is complete, reserve a deliberate
   multiplayer trial with one controller owner per client; verify real mechanic
   reports, all encounters, Results, actual rewards and the requested exit.

Retrospective: shared PS3 serializers already support several carriers that
initial schema-name inspection incorrectly treated as new. Exact native
descriptor comparison corrected that assumption. The production bridge tests
also caught a test fixture's absent writer waiting on a nil output channel;
bounded failed-write contexts now exercise the intended durable outbox. Avoid
introducing imagined native callbacks for server-owned health transitions.


## 2026-12-01 addendum: opening publication, recovery and original quest

The opening outbox now has an actual native projector. It publishes the three
station objects, Vosik's fixed allocation, three Voltage Eaters and a finite
support cohort of one member per authored category in each lane (twelve
ordinary adds). Counts and initial first-row routing are explicit preservation
policy. The candidate list does not supply those quantities. The source
[encounter export](roi-raid-encounter-source.json.gz) independently retains
1,205 controller rows, 136 entity definitions, candidate placements, AI policy
rows and firing-area geometry. Its separate runtime
[candidate catalog](../../v2/internal/bap/content/orbis56578_roi_raid_mission_candidates.json.gz)
feeds the existing production squad builder. The retreat command retargets the
same living boss cohort to the authored `obj_machine_leave` policy (selector1,
row0, area set132); it does not replace the boss. Opening publication tests run
the actual projector and transport, fail a whole write, verify byte-identical
retry and retain exactly the admitted fixed-actor generations.

Shared checkpoint policy now covers `nest-boss`, `horizon`, `guard` and
`guard-boss`, with their exact map/lifetime identities and common F34:1,
F16:3 and F12:4..19 controls. Four seconds is reconstructed recovery policy.
The ordinary server's admitted-party wipe qualification and native reload /
fresh-player barrier own recovery; a lone death and empty monitor cannot force
it. An actual pre-reset resurrection cancels an ordinary party wipe without
reconstructing the encounter. Mechanic failures retain their separate forced
recovery state. The open-air Foundry has no combat wipe policy. No Director
checkpoint ordinals or named checkpoint spawn groups are advertised. These
are offline generator/dispatch tests, not observed native reload gameplay.

Boss terminals now have a production C12/C06 translator. The installed
candidates independently name Vosik `31ef8182`, Aksis `fd294e14` and fixed member
`5cfe4c22`. A current published actor generation must first expose intermediate
bound vitality. An owned typed ordinary kill report in the exact current map
fences that observation; only a later same-generation retired-zero getter can
produce the terminal. First zero, full/default-only getter, wrong member/map,
zero before the terminal and mismatching generation do not qualify. This
reuses the existing captured ordinary terminal class as reconstruction. Its
encoded tests retarget an independent PS3 fixture and expressly do not claim
an Orbis terminal capture. No first-encounter terminal or raid completion is
inferred from Vosik's Foundry retreat.

The original quest now uses the existing DB participant and persisted-outbox
receipt transaction, with three distinct earned encounter credits. Vosik's
actual terminal gate emits only Slay the Archpriest; the repaired operational
Siege exit emits only Repair the Siege Engine; the final Aksis terminal emits
only Slay Aksis. No generic `activity-completed` binding fills them. Canonical
server kinds `a300..a302` remain separate from native8458..8460. The source
[quest catalog](../../v2/internal/investment/roi_raid_quest.json) joins runtime
scalar1468 to character source158, objective selectors1469..1472 and original
Shiro vendor120/event5/action0. Only after all three separately credited
objectives does the successor become owned. Its native `80801908` declaration
awards two actual keys3815757277, canonical `a10f`, native6183. DB regressions
cover separate objective values, replay, empty decisions followed by late
acquisition, excluded heroic/390 hashes, wrong NPC action and exact once-only
two-key delivery. Acquisition, random raid loot and weekly cache opening remain
unimplemented. Actual live investment delivery is not claimed.

### Bounded voltage source pass

[Native operands and complete typed metadata joins](roi-raid-foundry-operands.json)
retain station template8179ee9d, beacon8179eea1 and their exact interfaces.
Five registered classes have identical complete typed-field order by GUID
between the independent PS3 executable and this Orbis executable: event610,
expression8f6, channel883, binding54e and range757. The Orbis strides are88 for
entity bindings and112 for expression channels. The station has two triggers,
no sustained events and one kind31 one-shot. The beacon has seven triggers,
two sustained events and seven one-shots; two range triggers read event input0
with inclusive ranges [lowest finite float,0] and [1,highest finite float].
That input binds to read-only expression output1. All four expression channels
have empty VM bytecode and no constants; two writable-name and three native
getter-name entries remain separate. Naming a native getter does not establish
that an arbitrary server argument can set voltage.

The three F27 descriptors preserve sensor-shaped operands9248431d:F58:124..126.
The independent PS3 Echo object-monitor contract proves count-plus-identifier
reporting without carrier identities. Its old definition-class733 GUID
b85be051 has no registered match in the Orbis image, so the export explicitly
retains the +68 operands without promoting their native target semantics.
The shared schemas671/77e are supported; the unmatched definition/consumer
join is the gap, not the entire family. The beacon's kind26/808028a6 is the same
native event class used by the qualified Crota relic attack path. A local
contact action does not itself supply an owned pickup/deposit acknowledgement.

Three concrete joins remain before voltage can advance via ordinary gameplay:
(1) the Orbis monitor definition/consumer and current filter/count ownership,
(2) the event output / expression channel update and rearm behavior and
(3) the beacon contact's actual player-specific voltage report plus spinner
consumption/charge creation. The 30+10 authored beacon pool placements are
preserved but are not all activated at once as a substitute for that policy.
No generic interaction was applied: these station/beacon templates contain no
808028db interaction component. This evidence does not complete the first
encounter or justify ordinary raid registration.

### Reproduction on the approved private host

From `~/d1-ps4-lab/roi-raid`, using the extracted verified installation:

```sh
./tag_meta -v d1_roi -p ps4 --extract-dir tags \
  ../game/patch-01.33-CUSA00219/packages \
  8179e00b 8179ee9d 8179eea1 8179eee3 8179eee5 8179eee7 \
  8179ee79 8179ee7a 8179ee7b 80a65e5f 80a65e60 80a65e61 \
  80a5ffce 80a5ffbf 80a66252 80a66253 80a66254
python3 tools/ps4/roi_raid_foundry_contract.py tags roi-raid-foundry-operands.json \
  --native-image ../game/patch-01.33-CUSA00219/eboot.bin --legacy-elf legacy.elf
python3 tools/ps4/roi_raid_quest_contract.py \
  ../catalog/world_sql_content_39adcbfdc2021172e8ccf4720ca76023.content \
  ../catalog/ps4-item-index.csv tags roi-raid-quest.json
python3 tools/ps4/roi_strike_contract.py --source source.json.gz --tags tags \
  --registry 9248431d --registry 9d51e118 --registry 89ee93a7 \
  --registry c51f1499 --registry 3b251237 --registry 2abaeb83 \
  --registry 24c67333 --output encounter.json.gz \
  --candidates candidates.json.gz
```

The encounter exporter prints required closure tags with `--missing`; extract
those and repeat until empty before generating outputs. The current
`roi-strike` decoder supplies reusable native candidate and GUID metadata
readers; no raw executable or package bytes are committed. The normalized
Foundry artifact hashes both executables and every used resource.

The prior three missing game-test fixture files were materialized from the
exact source checkout; the three failing cases plus all raid tests then passed.
Subsequent focused game/BAP/DB raid tests also pass after the above additions.
The coordinator retains ownership of full coherent-tree validation and commit.


Final scoped checks after the terminal and recovery additions:

```sh
go test ./v2/internal/game ./v2/internal/bap ./v2/internal/db \
  -run '^TestROIRaid' -count=1 -timeout 90s
go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 \
  ./v2/internal/game ./v2/internal/bap ./v2/internal/db ./v2/internal/investment
python3 -m py_compile tools/ps4/roi_raid_quest_contract.py \
  tools/ps4/roi_raid_foundry_contract.py
```

All pass in the private `roi-raid` snapshot. The final fixture-only checkpoint
map-index correction was followed by its targeted game test (pass). Own Go
files are formatted and `git diff --check` passes. No emulator or server process
was started; no push was performed. The combined-tree checks and integration
commit remain the coordinator's responsibility.


## 2026-12-01 addendum: direct PS4 object-monitor producer

A further bounded pass followed the actual PS4 ELF relocations and reflected
method registration rather than inheriting the missing PS3 definition GUID.
No Ghidra instance was running; this used read-only Capstone and the verified
private executable. [The direct consumer artifact](roi-raid-monitor-consumer.json)
retains the source hash, exact installed bindings, relocations, method rows and
complete initialization/update/getter instruction spans. All addresses below
are ELF virtual offsets, with no emulator load base added.

The native SCE relocation table resolves four 24-byte method rows beginning at
`01917de0`: initialization `00127b40` (interface hash `67774671`), authority update
`00127c90` (4d7ddecb), getter `00127d00` (12d35ead) and shared teardown
`00116ad0` (3088896a). Registry initialization at00356562..0035658c stores the
runtime class key, method-table pointer and count 4 at `02694830`. Its class handle
is reached through GOT `0191a808 ->0269d980`. The authority and report handles use
GOT `0191a7f8 ->0269d920` and `0191a800 ->0269d940`. The exporter enumerates 25 concrete
handlers of the getter interface and verifies that00127d00 is the only handler
with the full F4/F55/F58 and count-increment fingerprint before its first return.

The actual updater copies an eight-byte authoritative filter to runtime+1ac
and its separate 32-bit identifier to +1b4. The getter loads the source definition
reference at +68/+6c, then branches explicitly on family 4, family 58 and family 55.
The installed Foundry descriptors8179ee79/7a/7b independently bind F27:89..91,
component808007cc, authority671, sense77e and references9248431d:F58:124..126.
The earlier +68 sensor-shaped operands are therefore corroborated by the direct
consumer's reference reads; the unmatched old definition GUID is no longer the
only available route to their semantics.

For the volume/entity branches,00128038 initializes runtime+1b8 to zero;
001280c7 calls the membership predicate00126a20;001280d0 increments the count
for a match. The unfiltered collection path increments the same count at
00128201. The returned report points at+1b8, and0012829c/001282a4 explicitly
copy authority+1b4 to report+1bc. This establishes a count plus echoed identifier,
with a 12-byte authority and 8-byte report. The instruction trace supplies no
individual player identity, voltage-stack value, consumed deposit, or spawned
charge acknowledgement.

One exact linkage remains bounded: the numeric dynamic runtime type-ID stored
at0269d980 has not been independently mapped back to package class808007cc.
The recorded method table, unique native getter fingerprint and exact installed
field contract identify this consumer structurally; they do not claim a live
F27 dispatch or a recovered native class GUID. Both old runtime and definition
GUID searches were refused, rather than silently substituted. The remaining
voltage implementation work is the event/expression rearm path and the
player-specific beacon-contact/deposit/charge producer, with that dynamic type
link still recorded for direct dispatch qualification. No raid registration or
mechanic progression was changed by this source pass.

Reproduce on the same approved host/workspace:

```sh
~/.local/bin/uv run --with capstone python tools/ps4/roi_raid_monitor_contract.py \
  --image ../game/patch-01.33-CUSA00219/eboot.bin --tags tags \
  --output roi-raid-monitor-consumer.json
```

The executable SHA256 is pinned by the extractor. Its relocation, registration,
source-binding and count/echo instruction assertions all pass. Python compilation
and `git diff --check` pass. No Go behavior changed, no emulator was started and
no push or commit was performed by this follow-up.

## 2026-12-01 resumed addendum: exact monitor registration and personal lives

The newly recovered complete native type index supersedes the earlier remaining
dynamic-class linkage limit. The index has marker808000e9 at file012b1124,
count14848 at012b1128 and 16-byte entries012b1130..012eb130. Each entry contains
a relative64-bit descriptor pointer followed by separate little-endian bank and
ordinal shorts. The shared strict reader now lives in
`tools/ps4/roi_strike_collectible_layout.py`; the monitor exporter imports it.
An old-build GUID search is insufficient because GUIDs can change while the
source schema ordinal and complete typed field order remain compatible.

The installed808007cc ordinal resolves via entry012c6a10 to descriptor0130a630,
native GUID5f57139b, runtime size448 and parent80800404. The native GUID registry
record at ELF RVA0192ac70 has that exact GUID at+8 and its SCE relative relocation
targets0269d980. That is the class handle used by the already retained monitor
method registration at01917de0 and registration initializer00356562. Definition
80800733 independently resolves via entry012e7920 to descriptor014aca88,
GUIDf0b15555 and size112. The refreshed independent
`roi-raid-monitor-consumer.json` records these joins. This closes the precise
numeric-class-to-consumer boundary left open above without inherited PS3 GUIDs.
The report still supplies only count and echoed identifier, so it cannot supply
personal voltage, a consumed deposit or a spawned charge acknowledgement.

The shared raid adapter now observes personal player lives from the real owned
primary admission. `roi_raid_player.go` requires a nonzero account/character and
the existing hashed C03 identity, exact settled map/load epoch, fresh ready and
started F12, live native room membership for a shared group and the common
checkpoint lifecycle's living decision. `roi.player.observed` is an internal
adapter event; clients do not supply personal life numbers. The durable reducer
allocates them and records the authenticated participant and native admission.
F12 repeats preserve the same life. A replacement C03 obtains a distinct life
only after readiness, and a qualified dead player remains unavailable until the
common lifecycle accepts its real resurrection evidence. The common lifecycle's
capture-derived semantics still require the planned Orbis native spot check.

The action-worker API is
`roiRaidCurrentPlayer(session,state) (characterHex,life,bool)`. It checks this
exact admitted C03 again and returns a zero-padded16-digit character key plus a
durable positive life. Shared input refreshes the snapshot after observation,
before encounter-specific callbacks. A native group departure clears only that
participant's personal voltage, protection, empowerment and hands. A loading
participant remains admitted; neither a missing monitor report nor departure
manufactures death or a party wipe. Qualified `combat.report` death clears the
matching authenticated participant even when ordinary publication fails before
the activity-specific input callback. Carried objects retain awaitingRelease;
death/departure never synthesize a drop or make the item available to a second
player. The actual native parent/release producer remains the carry worker's
boundary.

Ownership on resumption: raid worker owns Foundry and shared adapter/registration;
strike worker owns Siege Engine in `roi_raid_siege_*`; catalog worker owns Vosik
in `roi_raid_vosik*`; access worker owns both Aksis phases in `roi_raid_aksis*`.
Assists retains the only native controller/profile. No raid emulator or server
was started by this worker. The normal candidate remains unregistered until all
mandatory physical producers and projections can run; current source work and
trusted-policy fixtures are not a native raid completion.

Reproduction uses the approved private workspace `~/d1-ps4-lab/roi-raid` on epyc2:

```sh
~/.local/bin/uv run --with capstone python tools/ps4/roi_raid_monitor_contract.py \
  --image ../game/patch-01.33-CUSA00219/eboot.bin --tags tags \
  --output roi-raid-monitor-consumer.json
go test -race ./v2/internal/bap ./v2/internal/game \
  -run '^TestROIRaid' -count=5 -timeout 180s
```

The refreshed monitor exporter passes its source, class, relocation, unique
method and count/echo instruction assertions. The full focused raid race cohort
passes five times: BAP24.117s and game20.017s. The added native-roster regression
separately exercises admitted loading versus actual membership removal. Tests
also cover first readiness, missing native identity, dead/cold readiness,
duplicates, rejected F12-only resurrection, new C03 fencing, stale departure,
independent personal death/actions and unavailable carry after owner loss.

## 2026-12-01 resumed addendum: serving monitors, deadlines and encounter hooks

The exact native monitor now has a production path rather than only a reducer
fixture. `roi_raid_foundry_monitor.go` writes80800671's filter/reference plus
signed echoed identifier. The independent native network descriptors are retained
under `network` in `roi-raid-monitor-consumer.json`: roots80800671/8080077e and
their SensorReference descendant. They come from the qualified full descriptor
export SHA25650c1bc63f03c627e555c54d88559fe3e5bf644f5ad0eabe7b62949ee3c53372d.
The monitor exporter additionally preserves the complete straight-line RBX
lifetime from the class load00356378/0035637f to method registration00356562;
there is no intervening register replacement or call. An adjacent class load
after a method row is explicitly not treated as that row's class.

Opening publication now initializes of_station_zero/one/two F33:92..94 with
exactly the three source Voltage Eaters F2:56/58/66, then binds the corresponding
station F27:89..91 to those filters with the scene revision as its echoed
challenge. The native source monitors retain their installed F58:124..126
station targets. Players, ordinary shanks and unqualified filter members cannot
enter these counts. Input requires the actually published exact F33/F27 states,
the whole committed report, the current load epoch and challenge, a nonzero C03
identity and a count in the source cohort's0..3 range.

The guide-supported behavior is that Voltage Eaters approach and drain spinners;
see the contemporary [Prima walkthrough](https://primagames.com/news/destiny-rise-iron-how-beat-wrath-machine-vosik-voltage-rising-siva-charge).
The implemented amount is explicit reconstruction: one stored charge per new
filtered arrival after an empty-station witness. Repeated stationary reports do
not invent a retail drain cadence. A replacement reporting admission needs its
own empty witness and cannot drain an already occupied station again. This
aggregate source fact never becomes a personal voltage pickup or deposit.

Shared production wiring now invokes Vosik and Siege native input callbacks,
and Foundry/Vosik/Siege/Aksis projections before the unsupported-effect fallback.
The Vosik source helper is composed before the main reducer. All C06 handlers
commit their qualified observations before one shared outbox drain, using the
explicit Orbis decoder. Failed delivery from an earlier record therefore cannot
discard another committed record in the same batch. Projector retries consult
applied/pending whole-write plans before newer reducer state. Historical Aksis
positions, rounds and consumed pillars, plus Vosik monitor indices, are encoded
in declared effect names rather than recovered from later state. Siege parts
become eligible only after one accepted parts-captain terminal in repair; a
qualified bound death of an existing unconsumed part enters recovery.

Nonplayer monitor feedback has one simulator per global/map ownership domain,
as enforced by `ownsMissionGroupSensorFeedbackSnapshot`. Separate participants'
primary cores do not make aggregate F28 counts personal. The room worker's
accepted design serializes exact admitted F12-target probes on the source
simulator with a fresh echoed challenge. An aggregate nonempty room cannot
protect every player. Native room closure polarity and actual probe delivery
remain that worker's independent acceptance boundaries.

The prior roi.elapsed policy had no production wakeup. `roi_raid_deadline.go`
now selects the earliest stored voltage, monitor, density, repair, stun or final
stand deadline and uses the common mission timer/retry service. Input arms it
after committing even when the subsequent publication fails. Reopening retains
the original absolute expiry; inactive stages and interrupted/completed attempts
retire their timers. These are server decisions, not invented client phase
flags. Carry receipt plus the native10-second source countdown is a reconstructed
bound, not an expiry field transmitted by F4. Physical forced-death/expiry
effects remain unsupported until their consumers are qualified; timeout state
is not a claim that a living native player was killed.

The native player bridge also counts current connected participants rather than
all historical records. An actual departure frees a fireteam slot while keeping
its old life fenced; reconnecting cannot exceed six current participants. No
raid minimum-party substitution or solo replacement mechanic is introduced.

### Direct beacon contact consumer

`tools/ps4/roi_raid_contact_contract.py` and
`roi-raid-contact-consumer.json` retain the further direct Orbis pass. Runtime
8080079a resolves to native GUID2e2607d9 and class handle026ac5c0. Its13-method
registration at01919e30 reaches the generic event dispatcher. That dispatcher
selects the signed action kind from definition+1c and indexes88-byte rows at
02688220. Registration00515fe2..00516018 calls002fb9c0 with kind26, installing
start005168a0, update00517ab0 and teardown00517b60. Update advances elapsed and
calls due-contact processor005184c0; only a queued due target reaches00518840.

The installed beacon action is8179eee7+1200, class808028a6/kind26. Its native
definition has an empty target-payload list at+1c0/+1c8. The actual payload
dispatcher tests this count at005188bc and bypasses target dispatch when empty
at005188c4. This closes the direct action-registration route but does not prove
a personal pickup report. In particular the familiar contact-attack class does
not justify inventing damage, an attached voltage effect or a generic C12
receipt from its empty payloads. Its expression/event contact observation and
consumption/rearm path still need an actual personal producer. F27 station
occupancy is a separate fact and cannot replace it.

Reproduce the refreshed evidence with the same private executable and tags:

```sh
~/.local/bin/uv run --with capstone python tools/ps4/roi_raid_monitor_contract.py \
  --image ../game/patch-01.33-CUSA00219/eboot.bin --tags tags \
  --network-descriptors ../catalog/schema-fields.json \
  --output roi-raid-monitor-consumer.json
~/.local/bin/uv run --with capstone python tools/ps4/roi_raid_contact_contract.py \
  --image ../game/patch-01.33-CUSA00219/eboot.bin --tags tags \
  --output roi-raid-contact-consumer.json
```

Both source exporters pass their exact source/class/relocation/instruction
assertions. The focused BAP/game raid race cohort after the first combined
callbacks and F27 additions passes five times (BAP42.476s, game20.455s). A later
fake-clock test drives the actual native F2 ingress, a deliberately failed
whole-write transport and the scheduled monitor expiry without injecting an
elapsed event; it passes and leaves the boss/encounter incomplete. The final
combined snapshot is rechecked after the subsequent timer and active-slot edits.

## 2026-12-01 resumed addendum: shared proof batches and physical publication

The production adapter now consumes committed F2 witnesses once for the complete
original C06 update. `committedStrikeActorSenses` retires each fresh receipt while
walking the batch, even when the supplied authority map lacks that key. Calling
it independently with a boss-only map therefore discarded the separately
qualified Captain/Servitor witnesses. `roi_raid_actor_input.go` gathers all
published F2 authorities before that single consumption, retains the original
record indices, and exposes the resulting transient bundle only to the exact
core, resource join, C03 admission and native load epoch. Boss and Aksis handlers
read the same bundle; it is cleared after those handlers. A mixed boss/Eater
regression preserves both receipts, and a replacement admission cannot reuse it.

The raid's adapter invokes physical observation before common combat accounting.
Its former automatic CombatInput pre-hook is replaced by the same common
`missionCombatInput` called explicitly afterward, then one shared drain. This
matters when an ordinary C12 kill report creates both a source terminal witness
and statistics: a failed stats publication must not discard the terminal before
a later same-generation retired-zero F2. The regression uses a real Store,
account/character, encoded ordinary C12, and a deliberately failing writer. It
retains the physical witness, records exactly one ordinary kill, and retries the
frozen write without manufacturing a boss terminal or another kill. The adapter
also declines publication from an already retired primary socket.

The world simulator does not need to have a living personal body to report
nonplayer objects. `roiRaidPlayerForCharacter` resolves a positive native carry
parent through the actual unique authenticated room membership, then validates
the target participant's own current F12/body/life. A dead host can consequently
report a living guest carrying a part. Dead, cold, departed, unadmitted and
replacement-admission target lives fail. Personal triggers and interactions
continue to require their own living admitted player. These are offline
multi-session dispatch fixtures, not a claim of two running native clients;
`roi-multiclient-preflight.md` retains the native setup prerequisites.

Aksis containment now preserves creation-round identities for source actors and
charges, so an unused old-round charge cannot be relabeled to earn the next
round's node. The third round's seven-node reconstruction explicitly replenishes
three source servitors after three distinct consumed charges and one after six;
it never treats installed candidate alternatives as a spawn quantity. A genuine
old physical charge impact must eventually consume that object separately even
when it cannot earn a node. The present rejected relabel does not synthesize that
missing impact or a drop. After the seventh node, phase1 waits for the source
boss chest object rather than automatically advancing or reusing the initial
SIVA-cloud trigger. The owned Aksis helper qualifies a requested positive bound
F4 followed by an explicit same-lifetime bound-dead report. The reducer's earned
boss-shot requires its exact retained source, epoch, generation, admission,
resource join, record sequence and timestamp.

### Foundry damage holders and F22 correction

The shared dynamic metadata normalizer `tools/ps4/dynamic_type.py` independently
recovers named definition/runtime members. The Foundry exporter now preserves
the exact native damage profiles and full fixup-order joins for section29bc and
response29b6. The source fallen shield has base vitality15600 and a default-zero
shield section with one scale1 rule for numeric category4, priority0. The
invincibility holder instead has base vitality9999, a default-zero shield with
no exceptions, priority99. Category4 alone does not identify a charge projectile.
Opening publishes both holders onto the exact existing boss F2; retreat removes
the selective shield but retains invincibility. Earned `foundry-charge-gate`
removes invincibility while retaining the selective shield, before the separately
unsupported charge-allocation command. No holder projection edits enemy HP or
replaces the boss lifetime.

An important source correction: native F22 carrier8080297b's final fixup at+96
is a relative string reference. Installed Foundry8179ee6b..6e resolve to
`d_station0`, `d_station1`, `d_station2` and `d_door`. Words+104/+108 must not be
read as two physical device-group hashes; they are part of the carrier/string
storage. Earlier exports retained these raw operands but did not project them.
The actual named-device binding still needs its authored consumer/map join.
Likewise, complete fixup order is not a list of every scalar field: ordinary
scalar gaps are not automatically offset-qualified merely by adjacent matches.

### Foundry beacon opening

The source contains four pools of ten F4 placements at9248431d:4:3..42, all
using native template8179eea1 with the empty object token811c9dc5. The opening
now publishes one active placement per pool, choosing index0 deterministically
as explicit reconstruction. All other possible allocations are retired. The
actual native F4 motion channel is2, distinct from the expression's input
ordinal1. Its immediate position0 follows source event8179eee7 input
`device_position`6d408b83 through range trigger1 (<=0), triggers2/3 and finally
one-shot3 at+1200, the independently qualified contact action26. Position1 takes
the complementary range branch; it is not the contact target. Each offered
beacon requests its actual bound-entity report. Retreat and wipe retire all40
possible allocations; a fresh opening obtains new fenced allocations.

This establishes physical source activation, not personal collection. No
voltage, deposit, charge or consumption credit is generated by enabling these
objects, their position, a bound entity, or their aggregate station occupancy.
The actual contact recipient and consumption/rearm report remain unqualified.
The beacon source regression checks every placement/template plus the explicit
event edges and polarity; the actual failed whole-write opening regression also
checks that the committed authority contains exactly four active native beacons.

Before the beacon addition, the exact combined raid snapshot passed five focused
race runs: BAP137.010s and game90.690s, followed by pinned staticcheckv0.8.1 across
both packages. This includes the central proof batch, physical-before-statistics
ordering, multiplayer carry-parent lookup, deadline scheduler and current
Vosik/Siege/Aksis callbacks. The beacon increment is checked separately below.
The normal Director node remains unregistered: personal contact/charge/cannon
impact, several native expiry/effect projections, Siege install/rig progress and
mandatory later encounter inputs still prevent an honest playable claim.

The beacon increment passes five focused race runs (BAP9.800s). The contact
exporter's second version additionally retains00518ef0..00518f11: the
empty-payload branch reaches only the stack-canary epilogue and returns, with no
unconditional personal-report callback after that loop. It also records the
three remaining beacon component definition/runtime identities and exact source
hashes; their presence is not treated as proof of an interaction producer.

### Source holder empowerment, preparation and acknowledgement

The Aksis lane recovered the actual guardian boost chain from native
ho_boost_applier55 and of_boost_filter201 through8179e319, pattern8179e472,
attached entity8179e54a and effect8179e5de/d22e9530. Its independent source
artifact retains the actual PlayerSensorReference native resolver rather than
assuming an all-player filter. Server selection is legitimate here: the
contemporary [community walkthrough](https://www.reddit.com/r/DestinyTheGame/comments/54azp6/spoilers_comprehensive_wrath_of_the_machine_guide/)
describes three randomly selected people when Captains appear and a reshuffle
after the first two slams. The [Bungie community explanation](https://www.bungie.net/en/Forums/Post/220320014?page=0&path=1&sort=0)
likewise places empowerment during the Captain/cannon/charge sequence. The
reconstruction rotates a sorted roster deterministically instead of claiming
retail randomness. Captain arrival, not the third charge impact, enables initial
selection; subsequent accepted stuns prepare the next selection.

The shared reducer prepares an immutable three-person assignment for each
revision, retaining scene epoch, cycle, stun index, native admission, authenticated
participant and personal life. Fewer than three genuine native admissions does
not produce an assignment. Declared aksis-empowerment-1..12 commands carry the
historical revision; later roster/stage changes cannot select different people.
Preparation grants no empowered ownership. The Aksis receiver publishes the
actual source F33/F24, and PostDelivery runs after the shared outbox has been
acknowledged for every participant. Only an exact nativePublished tuple matching
all three prepared and still-current lives commits empoweredRevision. A target
lost while still prepared cancels that assignment and enters explicit encounter
recovery, allowing the cancelled effect to retire without granting credit. Loss
of an already published empowered person clears that person's permission while
preserving the other genuine owners.

Policy regressions cover fewer-than-three admission, no publication permission,
reopen/new-roster immutability, changed identity/life/admission/participant and
cancelled-target recovery. The complete game raid cohort passes5.009s after
these changes. The native serving cohort is rechecked with the owned Aksis
multi-recipient publication tests. Physical charge impact, actual back-stun
receipt and native gameplay acceptance remain independent requirements.

## 2026-12-01 third isolated native Foundry trial

The coordinator assigned the raid worker a third independent native controller
on epyc2. Before launch the host had64logical CPUs, load8.44,381GiB available
RAM and9.7/34.2GB VRAM allocated. Assists retained campaign containers
`d1ps4-roi-king-copy64`; strike retained `d1ps4-roi-wretched-eye-native`.
The new trial exclusively owns prefix `d1ps4-roi-raid-foundry-native`, provider
IP172.20.0.4, zero host-port mappings, profile `runs/roi-raid-foundry-native` and
DB `authenticated-state/roi-raid-foundry-native/game.sqlite`. Its server mounts
only that owned DB directory. A fresh mode0700 XDG directory is used. Access's
helper created the independent provider/catalog from a read-only SQLite backup;
no other trial's database, namespace or controller was reused.

The starting profile/database are the frozen pre-King
`roi-appcontent-prerequisites` fixture, with the same authorized local-provider
identity confined to the cloned namespace. Through Store.GrantItem and
APIMutate(EquipItems), the source-qualified ten-slot Hunter gear fixture derives
Light300 at level40. All23 mission/quest/progression/activity/offer table digests
remain equal before/after that equipment mutation. This baseline and equipment
are prepared starting state, not earned raid or campaign progression.

The private server build's only admission overlay calls the ordinary
`registerOrbisActivityDefinitions` with `roiRaidNormalSelection` and the current
`roiRaidCandidateDefinition`. Its full authored metadata validation remains
active. The overlay exists only in the owned remote build copy, not the shared
serving registry, and makes no whole-raid playability claim. The exact overlay,
source digest, binary hashes and setup boundaries are retained in
`roi-raid-foundry-native-build.json`. Server SHA256 is
f96650751ccdf898eb062fa1aa260b87dc338cabacb6c6d9a322c6159f43efac.
The source/game executable is unmodified. The emulator is qualified fixed64MiB
copy-buffer build9a5b1f07..., with GPU.copy_gpu_buffers=true only in the new
profile; its existing patch provenance is `roi-copy-buffer-capacity.json` and
`patches/shadps4/0003-command-buffer-copy-capacity.patch`.

Provider/catalog and server were started before the client, avoiding native
UDP3074 ownership conflicts. Ordinary title/sign-in and character selection
reached orbit with the prepared level40/Light300 Hunter. Bulk screenshots,
console and authenticated packet traces remain in the private trial. The next
check is normal Earth Director visibility/selection and actual Foundry spawn;
orbit is not an accepted encounter or beacon-contact result.

The last shared snapshot before this native build passes five focused raid race
runs (BAP145.791s, game104.785s) and pinned scoped staticcheckv0.8.1. This includes
actual four-recipient empowerment delivery with a deliberately failed third
writer and source-scope F12 binding negatives. A later Siege direct-parent relay
increment is checked by its owner independently and will be included in the next
combined snapshot; it was not silently credited to this earlier build.

Ordinary Set Destination→Earth followed by a full northeast pan reached the
Plaguelands label, with no Wrath/activity icons. The King's Felwinter icon was
visible. `roi-raid-native-earth-before.png` preserves this useful negative; it
matches the strike trial's separate visibility finding. The installed visibility
source subsequently explains it:80a5ffff/ref808017ae group2abaeb83@530 contains
Director380/381/626; ordered state0@27b8 tests native scalar1473>=0. Its source
mapping is character159/public408185636, the Rise of Iron main quest. The
in-progress fixture's0 correctly hides the raid; terminal stage-1 removes that
condition. Other ordered flags remain separate source predicates, not invented
campaign history.

The coordinator explicitly authorized the exact terminal main-story state as a
starting prerequisite fixture through ordinary campaign progression APIs. The
campaign lane owns that narrow helper and absent-native-baseline qualification;
no competing direct scalar/history writer is introduced here. Only this trial's
client/server were stopped, and a SQLite backup plus12 activity/mission/award
protected-table digests were retained before that future mutation. Its provider
and catalog remain in the independent namespace. No raid launch, physical beacon
contact or gameplay completion is claimed by this first attempt.

The later Siege increment passes five focused race runs (BAP5.602s), followed
by scoped staticcheckv0.8.1. It includes genuine host→guest direct-parent relay
without a sampled parentless report, exclusive ownership of the same allocation,
source ten-second exhaustion/carry bounds, dead simulator feedback and dead guest
rejection. A separate shared empowerment checkpoint regression exposed and fixed
a recovery edge: retiring old prepared lives during a new scene epoch must not
cancel that fresh attempt. The cancellation helper now ignores an assignment
from an earlier epoch. The focused game empowerment cohort passes0.731s.

The campaign-owned CLI SHA256aff06cf287eac8f6d26743587e3d0fc5f11cb30b7551e25dfc58ef8729e6f9e9
was then applied to the stopped owned copy with explicit local-store fixture and
supply-main-campaign attestations. Its13 ordered ordinary quest claims produce
source159=-1, adopt the qualified previously absent native scalar baseline and
grant the source campaign's one SIVA Cache Key. No Sword was added. The actual
before/after audit confirms all existing item rows and character class/level/
Light unchanged, and exact activity_awards/game_instances equality. The eight
changed tables are the expected main-quest claim/vendor receipts, native
character baseline and inventory/reference allocation tables. The compact public
receipt is `roi-raid-native-prerequisite.json`; full supplied-objective/vendor
claims remain in the owned private receipt. These are explicitly supplied
prerequisites, not earned campaign gameplay or raid awards.

The second private server SHA256 is
418ae735020a425181b0857e46c03778c9d20ddd50beebec14100d766a839806,
using refreshed shared source and the same isolated admission overlay. Only the
owned client/server containers were recreated, with a fresh mode0700 XDG
directory and fresh OAuth sign-in. The client again reached the prepared Hunter
and orbit. The normal Director visibility comparison follows next.

The second ordinary Earth Director comparison succeeds: the same northeast pan
now shows Plaguelands activity icons. The before/after pair
`roi-raid-native-earth-before.png` and `roi-raid-native-earth-after.png` validates
the recovered main-quest visibility gate together with the source-qualified
native baseline on this returning test profile. No raid or campaign gameplay
was invented for that result. Hover/normal selection and actual world admission
remain the following checks.

The purple triangle above the golden Temple icon was a Temple quest marker,
not the raid. Its actual selection correctly opened Iron Temple's ordinary
launch screen and was not launched. Using the independently exported Wrath
placement relative to Temple then identified the blue locked hexagon.
`roi-raid-native-wrath-locked.png` shows the exact native tooltip: **Wrath of the
Machine**, Level42 Raid, recommended Light370, Requirements Not Met. More Info
opens **Upgrade Required** for PlayStation Plus, preserved in
`roi-raid-native-plus-required.png`. Purchase was never selected and the modal
was cancelled. Thus visibility is accepted, but ordinary raid selection and
world admission are still blocked at the emulated platform Plus capability.
The parallel Wretched trial independently observes the same cooperative gate;
the access lane owns its source/ABI investigation. This is not a reason to seed
quest/history/scalar flags or invent raid completion.

### Explicit source player references during shared publication

Personal native probes uncovered two default-authority traps. Generated common
F12s can exist in the story baseline without an explicit retained
MissionAuthority record, and a pending plan's generated baseline is not itself a
successful F12 write. The catalog lane's scoped player-probe helper now includes
an unchanged complete current F12 in the same frozen filter/monitor plan when
needed. Its binding retains a stable publication ID and NeedsWrite; personal
credit requires that exact successful whole-write receipt plus the same current
target life/admission. Default construction or a mutable roster alone cannot
serve as prior publication proof.

The shared story layer also traditionally maps primary `players[0]` to each
facade's own group slot. That is correct for existing local-player policy, but
would silently retarget a guest simulator's explicit cold-host F12. The new
`PreservePlayerReference` option skips only that local-slot rewrite. Validation
accepts it only for guarded nonzero typed primary F12 state with no explicit
restart, allocation resume, tokens, other payload or timer/cinematic intent.
All existing policies retain their local-player behavior unless they opt in.
Real writer regressions verify the explicit host record and unchanged guest
state, the existing default remap, and eleven invalid-mode refusals; five race
runs pass in BAP2.844s. The catalog helper's additional actual cold guest→host
write/failure/retry and receipt-fence cohort passes in BAP0.381s. This does not
claim multiple running native clients or physical safe-room protection.

The parallel platform trace subsequently established successful SDK Plus
authorization, completed async consumption and the matching primary player,
while ordinary cooperative selection still displayed the upgrade modal. No SDK
permission/grant or game-check change was made by the raid worker. The access
lane is following the downstream game eligibility consumer, not seeding an
entitlement or unrelated history flag. The exact launch remains unaccepted.

The original twelve-revision empowerment bound was too small for the existing
four-refuge state graph. Four actual one-use refuge survivals leave a fifth
damage attempt before the next unprotected density; the [contemporary raid
guide](https://www.criticalhit.net/gaming/destiny-rise-of-iron-wrath-machine-boss-guide/)
and [Bungie player damage discussion](https://www.bungie.net/en/Forums/Post/215840427?page=2&sort=0)
corroborate five damage phases. Declared commands and the Aksis receiver now
allow revisions13..15. No fifth refuge is created. The regression earns all
four density survivals, requires all three fifth-cycle stuns, then confirms that
an unprotected fifth density enters failure with the boss incomplete. It passes
in game1.591s; the narrow bounds/cold-F12 race cohort passes five times in
BAP7.089s/game37.373s.

Broader shared-player regression setup initially lacked three pre-existing
capture-order JSONs in the remote workspace; the complete48KiB source fixture
directory was copied before further checks. The next run exposed an unrelated
existing test setup race: membership publication iterated MissionAuthority while
the patrol terminal helper wrote that map without its session lock. The helper
now takes the same guestWorld.mu around its direct authority setup. The affected
actual native-reservation test passes five race runs in BAP15.393s. Production
membership behavior is unchanged. A final combined raid/shared-player snapshot
is being checked after these changes.

The coherent shared snapshot now passes
`go test -race ./v2/internal/bap ./v2/internal/game -run
'^Test(ROIRaid|StoryExplicitPlayerReference|StoryResumeAllocation|MissionGroup)'
-count=1` (BAP91.441s, game29.399s), followed by pinned staticcheckv0.8.1 across
both packages. It includes the fifteenth empowerment revision, cold per-recipient
F12 bindings, explicit named-host reference, actual shared failed-write/retry,
Siege relay and the test-only patrol setup lock. `git diff --check` also passes.
This is the combined scoped check, not a claim of the full repository CI or a
native raid completion. The isolated native trial remains at the cancelled
cooperative eligibility prompt while the shared consumer is investigated.


### Private multiplayer native launch comparison and build-qualified inspection

The isolated Foundry namespace now runs provider SHA052670dd388fd45f65896db5014728139e183ff8b1ed3914532b10db0b08c31c and server SHAefcefaa2929af31eb21b238bd8245739edd39af32a4706915f098c53516f8363, with the same private candidate registration overlay. The only public provider configuration addition is `PrivateMultiplayerScopes=CUSA00219:0`; rollback copies of its binary/config remain private. This is an OAuth-subject/title/service/expiry-bound private-network feature, not a purchased subscription or persisted commercial key. The same prepared Hunter and campaign fixture remain in use. See `roi-raid-foundry-native-private-feature.json`.

The first restart reached Nightingale because the still-running localcatalog retained the provider's former network namespace. The precise failure was connection refused on the native content-manifest request at loopback8082. Restarting only the owned localcatalog after the provider corrected this infrastructure issue; the first failed sign-in supplied no feature-policy conclusion. Fresh sign-in then reached native character select and orbit normally.

The catalog lane independently scanned the new outgoing native account schema: field12 raw3/decoded2, alongside DLC249/254 raw3. The ordinary Wrath tooltip changed from Requirements Not Met/More Info with a Plus upgrade modal to Requires Better Gear/Select, preserved in `roi-raid-native-private-feature.png`. Actual Select stays on the map at Light300. No Foundry world, beacon collection, deposit or raid award is claimed. The shared Light model currently clamps equipped slots at the legacy335 cap; build-qualified higher equipment and its actual native stat recipe are the next prerequisite.

The existing read-only `d1-sensor-inspect` had always selected PS3 schemas. It now accepts explicit `-client-build orbis-56578`, retains native identities, and reports the chosen dialect; its default remains PS3. An independent anonymized native readiness row decodes only under the chosen Orbis layout. Full inspector tests pass0.245s; five race runs pass3.027s and pinned staticcheckv0.8.1 passes. The BAP native readiness control passes0.236s. An initially broad TestNative selector also selected unrelated tests whose existing remote capture fixtures were absent; no production workaround was made, and the inspector's required pre-existing fixture was copied before its complete check.


### Build-qualified equipped Light and native creation curves

The next native admission blocker was real equipment eligibility. The existing
weighted model capped every item at the PS3/April2016 limit335. The new
`EquippedLightForBuild` retains that legacy default and supports400 for the
qualified56578 consumer. A Store build view is immutable and local to its
connection; authenticated BAP binds it from the verified login build and account
views preserve it. Shared DB/API callers without a native connection use only
an already valid per-character Orbis native vector, as established by ordinary
native creation or explicit source-qualified adoption. The Light calculation
never creates/adopts that vector. Invalid vectors fail, absent vectors remain
legacy, and no item rows are migrated. Extended-power BAP resource reads
recompute their weighted total in the current view so a cached value from
another client dialect cannot change the transmitted result.

Full DB/API/investment tests pass22.161s/2.874s/0.449s after copying the existing
small testdata fixtures to the remote snapshot. New Light/view tests pass five
race runs in investment1.058s, DB13.582s, API14.704s, BAP10.489s; pinned
staticcheckv0.8.1 passes all four packages. The tests explicitly cover legacy and
native profiles in one account, account views, opposite cached-dialect totals,
no profile auto-adoption and unchanged stored item powers.

Stored Power alone is not native equipment proof. The catalog lane located the
actual global stat definitions:80a58001+448→80a5e244, Attack index11/public368428387
and Defense index1/public3897883278. Both use native8080173d with a level curve
through50→300/60→400 and quality curve[-100,-10]..[250,25]. Actual281a20 applies
1017530 to owned quality plus its adjustment, adds the selected creation level,
then calls1017640, scales and truncates. These arrays are typed interpolation
points, not event-expression bytecode. The ordinary raw-pair selector/scale path
is independently retained at26f7e0; no active talent quality adjustment is
inferred.

`tools/ps4/item_power.py` joins ten exact native item definitions and raw
zero-base primary pairs to those installed globals, preserving executable
consumer fingerprints and normalized data in `orbis-item-power-source.json.gz`.
`OrbisItemPrimaryStat` and weapon-only `OrbisItemAttack` support only those ten
items, base50, quality0..100, selector0, zero talent quality adjustment and unit
scale. Other items/inputs refuse. Their source recipe endpoint regression
matches the independent public recipe minima/maxima for all ten items, then
verifies the native computation's base50/quality100→400 endpoint. Five race
runs pass in investment1.072s. A drop recipe's maximum quality20 for these old
armor pieces is not an infusion ceiling; the installed primary-stat consumer
uses its global quality curve. This implements neither infusion costs/actions
nor a retail reward roll.

For the explicitly prepared raid fixture, the owned client/server were stopped
and the DB backed up before ordinary new grants/equip. Every input was checked
through the qualified primary-stat API. Ten new base50/required40/quality100
items produce Store-derived Light400; existing item powers and talent scalars
were retained. Only seven inventory/equipment/derived-character tables change;
52 protected tables, exact character identity/progression, game_instances and
activity_awards remain unchanged. `roi-raid-native-gear400.json` records this
fixture and helper hashes. Actual native item/character display and world
admission remain to be checked after the combined native weapon-vector build.
The positive private-feature trace was archived privately before the next
server reuses its configured trace directory. Provider/catalog stayed in their
current isolated namespace; the owned client/server are stopped for that build.


2026-12-01 native Light400 and first normal Foundry launch:

The native character panel and selection screen show Light400. Actual equipped
Hung Jury and Darkhollow Mask tooltips show400 Attack/Defense respectively, both
Require40; the compact source/build fixture and screenshots are retained in
`roi-raid-native-gear400-build.json`. The catalog lane independently decoded
actual outgoing World fields13/14/15: each has12 native stats and Attack400,
with source magazine/rate pairs. This establishes resource publication and both
primary-stat display types, not a raid hit or encounter pass.

Ordinary normal Wrath selection now reaches the Light370 pane with a green
LAUNCH control. First launch reaches native initial slice loading, physics join
and logged in_world, and actual F12 map21 Ready+Started/effective metric60.
However the server rejects activity.player-ready/wrath-of-the-machine as an
unqualified mechanic before delivering the opening. Three reconnects repeat
the same failure, followed by native BAP-loss cleanup and a later
SceFiosCallback null-execution crash. The latter is not yet an independently
qualified emulator fault. No visual owned body, movement or beacon contact is
accepted. `roi-raid-native-first-load.json` preserves the bounded chronology.

A new actual Director→C03→Current→Orbis C06 startup regression reproduces the
missing startup branch, then finds that combined Ready+Started also lacks a
retained source F16. The raid constructor now retains Initial phase0/map21
without manufacturing readiness; existing checkpoint lifetime survives scene
refresh. activity.player-ready uses the existing authored Playing whole-write
path; the opening marker waits for script activity.ready. Combined and separate
reports both publish the four actual selected beacon assets. Failed writes
retain their frozen plan and cannot obtain a receipt. Five race runs pass
14.711s. The owned failed native trace/console/runtime directory were archived
privately before the corrected trial. No emulator/game patch or progression
fixture change was introduced for this retry.


2026-12-01 accepted native Foundry opening/contact increment:

Private startup build abcedb5a2e09e7853d18b561c6eff85f129e9c19b56972ae7152b68e8b8eb9fd
repeats ordinary normal Director selection with the same Level40/Light400
fixture. The cold startup/whole-write retry/checkpoint regressions pass five
race runs14.994s and pinned staticcheckv0.8.1. It now renders the Foundry in
first person, stays connected, publishes the four chosen beacon F4s with
requested bound responses, and responds to actual movement. Vosik's Scorch
Cannon causes a real player death; ordinary Square respawn creates a new
owned body. No new emulator/game patch is required, and the earlier
SceFiosCallback cleanup crash does not recur during this accepted episode.

Walking, strafing and ordinary double-jumps reach source beacon33 near
(490.51,-211.62,6.90). At measured player(490.27,-213.82,8.31), the actual
native HUD shows Voltage Rising0:14 and electrical effects. Its current F4
report transitions from live/requested-bound sequence1 to explicit not-live
sequence2 at frame1455/time1796165517.111, with no values in that later
record. The captured prefix has only three C12 incidents, all before contact;
no personal C12 receipt is invented. This proves physical collection and a
global source-object retirement, while the collecting-player producer still
requires an independent source-qualified effect/report. The voltage effect
remains visible at0:00; expiry cannot be implemented as a wait for an assumed
client failure callback. Server state remains Foundry/voltage, stations[0,0,0],
impacts0 and awards0. `roi-raid-native-foundry-beacon.json` preserves bounded
trace hashes/metadata, poses, the exact limits and two durable screenshots.

The existing owned-player maximum-stat helper scales100x for navigation only:
its first300s interval restores before beacon contact. A second bounded180s
interval supports station return and is interrupted with SIGINT, with verified
same-life restoration. No enemy, sensor, completion or position memory write
is made. Ordinary Touchpad/holdTriangle returns to orbit; only the owned
Foundry client/server are then stopped. The isolated provider/catalog remain
available for the next source-qualified producer trial.


2026-12-01 offline follow-through from the actual contact:

The production Foundry observer now retains the current F4 generation, native
load/admission/join and prior requested-bound live report before accepting an
explicit later not-live record as a global retirement witness. Its original
retired time/sequence survives later zero reports; a cold zero, missing bound
precondition, changed generation/join, forged retained record, wrong load,
unrequested getter, disabled authority or unpublished opening cannot borrow it.
This emits no personal voltage, deposit, rearm or completion. Its independent
fixture is the normalized accepted native contact evidence.

Shared wiring also includes the Vosik personal room sampler and density-only
query wakeup, and the Aksis single-simulator personal pillar sampler with strict
life/admission/participant/cycle/challenge and frozen receipt expiry. The policy
checks the original density cutoff even when the scheduler wakes late, and a
fresh qualified outside report immediately revokes safety. Six-player source
queries remain serialized; there are no six competing world-simulator states.
Current full TestROIRaid passes BAP8.665s/game6.947s; targeted native observer/
room/pillar/refuge tests pass five race runs BAP17.538s/game67.501s, with pinned
staticcheckv0.8.1 exit0. `roi-raid-native-observer-validation.json` records the
scoped snapshot and checks, independently of the older frozen live build.

The next station source pass rejects an index shortcut. F4station[0..2] uses
template8179ee9d, whose only direct components are a network placeholder and
event/VFX component. Actual unmanaged station interactables come from the
previously unexpanded scenario entity-placement tag8179ee7e: template8179ee80
contains actual interactable8179ee99/80802b43, cooldown0, unlimited uses, accepted
pattern8179eeef. Its two numeric named actions are80802906/22ea417b and
80802761/06fbb745. They are local source actions, not attributed BAP receipts.
The map21 physical template817e83b1 separately contains real device817e83fd/
808025e3 plus authored event/expression components. The F4 anchor order differs
from the actual station/monitor positions, so no slot-label equivalence or
endpoint polarity is assumed.

`tools/ps4/roi_raid_foundry_station_contract.py` reproduces the four-entity/
25-component source contract with225 source hashes, the six unmanaged station
placements, three world instances, exact F22 registry/slot/map/name bindings
and seven native type tables. Name, slot, map, actual-device class, accepted-use
action class and executable mutations all reject. Reproduce on the private host
with `uv run --with capstone python tools/ps4/roi_raid_foundry_station_contract.py
--source encounter.json.gz --tags tags --tags station-tags --native-image
../game/patch-01.33-CUSA00219/eboot.bin --output roi-raid-foundry-station-source.json.gz`.
The typed closure is listed by `--missing`; extraction uses the existing
`tag_meta PACKAGES -v d1_roi -p ps4 --extract-dir station-tags TAG...` against the
installed package revisions. This source increment does not publish a station
charge or register the unfinished normal raid.

### 2026-12-01 — Native named-action incident producer and repair-socket input

The direct PS4 factory trace closes an earlier producer boundary. Installed
`80802761` has native GUID `335567f8`; constructor `003e13d0` registers the
`019366b0` action vtable, whose execution thunk `0103fc60` reaches `003e0790`.
That executor resolves each retained context target to a player, constructs the
incident payload and calls `0024bc80`. The active manager leaves selector3's
payload override empty, so the ordinary table resolves `80800854`: a header
and player, 303 wire bits with one zero pad bit. This payload has no socket,
station, map or position. Ordinary routing predicates still apply; this is a
source proof rather than an accepted-use capture.

The independent installed registry joins Foundry station action `06fbb745` to
native event107; Siege common `52c95207` to1244; and distinct A/B/C socket
identifiers `e8b880cf/cc/cd` to3576/3574/3575. The normalized server must compare
`fromOrbisIncident[nativeID]`, not the raw native index. The new strict
`DecodeROIRaidNamedPlayerIncident` preserves ordered companions, requires its
qualified expected event exactly once, and rejects arguments, wrong lengths
and padding. Reproduce the source with `roi_raid_named_incident_contract.py`
against the installed ELF, scoped tags and `schema-fields.json`; the durable
`roi-raid-named-incident-source.json.gz` retains all four accepted-use patterns,
five registry records, native factory/manager functions and independent wire
metadata. Six actual source mutations reject in
`roi-raid-named-incident-validation.json`.

`roi_raid_siege_socket.go` now receives those distinct player incidents through
the production raid input adapter. It requires the authenticated current
player/life, that same player's unique held matching part, current published
part generation/requested bound report, an enabled current rig, earned Meksis
terminal, and the existing carry/repair deadlines. Common1244 alone cannot
install, and a compound naming two distinct sockets is rejected. Duplicate use
cannot consume twice. A later bound death of an already consumed part does not
become part-lost. Native ordering remains unobserved: bound death before an
accepted-use receipt still follows the existing conservative failure path;
no grace period or invented completion was added. Larger Siege opening,
repair/ramp/operational projections remain independent unresolved boundaries.

Focused native decoder/socket/carry tests pass. Their repeated race cohort
(`TestROIRaid(Siege|NamedPlayer)`, count5) passed BAP9.987s; workflow-pinned
staticcheck0.8.1 passed. The full raid cohort passed BAP8.350s/game7.631s. These
fixtures disclose trusted earlier encounter setup and exercise actual native
C12 normalization plus the committed F4 carry translator. They do not claim a
native repair run or completed raid. The shared normal node stays unregistered.

### 2026-12-01 — Exact Foundry station target identities and next native episode

Catalog's native F51 target resolver joins definition+104 to world placement
+128, copied into the runtime entity record+160. Applying that exact identifier
join to Foundry resolves `d_station0` to `817e839d+2352` (left), `d_station1` to
`+2208` (right), and `d_station2` to `+2496` (bottom). The logical station order
agrees with the three monitor volumes; the separate F4 spark anchors have a
different first-two ordering. `roi-raid-foundry-station-source-v2.json.gz`
retains the exact identities/placements and references the native consumer
proof. Changed-controller, changed-placement and ambiguous-target controls
reject. Door target and endpoint polarity are still unresolved.

The accepted first-beacon trace/console/XDG state was archived without changing
the database. A fresh isolated episode uses the accepted startup build plus
only the already-tested installed incident-union translation/table. Its binary
and exact source delta are recorded in
`roi-raid-native-incident-union-build.json`. The purpose is to capture four
ordinary native beacon contacts and the normal station accepted-use event;
no raid progress or player voltage was seeded. The native action identifies
only its player, so actual station attribution remains a separate boundary.

### 2026-12-01 — Incident-union native route negative and alternate source draw

The incident-union-only episode reaches ordinary world admission and repeats a
real beacon33 contact. It does not reach four contacts or station use. The
initial death screen attributes the kill to Vosik's Scorch Cannon; ordinary
Square respawn works. A guarded100x maximum-vitality assist runs for300seconds
and records restoration. A later body loss follows restoration, but its final
killer screen was not captured. The private helper refuses a subsequent
assist because no live body exists. No guard was bypassed. The native buff
at0:00 still cannot qualify retail expiry parity while the punishment holder
is absent. Four C12 records contain no native107. Runtime station counts remain
zero, impacts zero, and activity awards zero. The client returns to orbit
normally; evidence is `roi-raid-native-union-route.json`.

The next private producer trial changes only the deterministic draw to native
F4indices5/17/31/34: offsets2/4/9/1 in the four actual ten-placement pools.
`TestPrivateFoundryAuthoredDraw` independently resolves each enabled name/index
from the installed scene and retains exactly four members. This diagnostic RNG
fixture uses existing authored positions and still requires four genuine native
contacts and ordinary station use. It changes neither shared normal beacon
policy nor any DB counter, voltage, ownership, timer, completion or award.
Heights remain contact targets rather than teleport landings; travel uses
ordinary movement. Its exact source/binary delta is recorded in
`roi-raid-native-authored-draw-build.json`.

### 2026-12-01 — Three native contacts and recoverable beacon allocation

The alternate authored draw produces genuine Voltage Rising x2 and x3. The
actual contact order is17,5,34, each retaining the original source-bound live
F4 before its later retirement. The eastern raised structure blocks the
attempted approach to31; the western approach is not completed before a visible
Vosik/Scorch Cannon death after assistance restoration. Two bounded100x maximum
vitality assists are journalled and restored. No fourth contact, Peak Charge,
native107, station increment, impact or award is accepted. The contact gaps
exceed15seconds, and the native punishment holder is absent, so this does not
establish retail timing parity. `roi-raid-native-authored-draw-observation.json`
retains exact frames, generations, sequences and limits; the x3 screenshot is
`roi-raid-native-voltage-three.png`. Normal orbit return and owned teardown
complete before the trace, console and XDG state are archived.

That trial exposes a separate allocation softlock: three opening beacons remain
consumed after the player's death. Shared policy now replenishes each qualified
native live-to-retired lifetime exactly once by selecting the next different
actual member in the same ten-placement pool. The immutable effect names the
pool and successor, retires the other nine and enables the successor through
the ordinary frozen whole-write plan. Exactly four opportunities remain
globally; unrelated pools and boss life are preserved. Immediate deterministic
rotation is reconstructed policy, not recovered retail randomness or cadence.
It grants no personal voltage. Actual failed-write/retry tests and source
placement checks cover every member, the station_two index/name swap, stale or
unbound observations and duplicate retired zeros.

### 2026-12-01 — Accepted-use ledger and bounded station query integration

The production incident adapter now retains a genuine native107 player receipt
as a pending use tied to its original authenticated life, admission, participant,
reporting admission/join and unmodified native serial. Zero serial is valid;
only the internal observation clock adds one. A second receipt cannot retarget
the existing1200ms attribution window. Death, replacement, timeout, ambiguity or
outside observation can cancel it; terminal history is bounded without pruning
pending uses. The ordinary deadline scheduler wakes at the original deadline.

Access's three-file station probe queries the three actual map21 F27 monitors
through their global F33 filters on the one simulator owning both domains. It
publishes an exact personal F12 binding, freezes a challenge, arms only after
the whole write, and requires newer committed echoed replies from all three
monitors with exactly one positive. The original Eater filter/monitor leases
must be restored by a successful whole write before attribution. A newer
outside getter during a failed restore revokes the candidate; a later gameplay
replacement is never overwritten. Split ownership, foreign/stale lives,
aggregate counts, missing replies and overlap cannot qualify. Shared
PostDelivery, C06 observation and deadline hooks are now wired.

Attribution records only the station and query provenance. It grants no voltage
or generator credit: the normal interaction caller's intrinsic four-stack
eligibility and an actual native four-contact/use control remain unresolved.
The integrated raid cohort passes BAP13.662s/game7.641s; the independent probe
validation and repeated race checks are retained in
`roi-raid-foundry-station-probe-validation.json`. The shared normal node remains
unregistered.

The next owned wrapper adds production's writable `/tmp` tmpfs while retaining
its read-only root. A network-isolated user1000 preflight successfully creates
and removes a temporary file; exact image/wrapper hashes are in
`roi-raid-native-tempdir-preflight.json`. This changes no provider or shared
server configuration and does not assert a completed reward transaction.

### 2026-12-01 — Native Voltage Maxed and actual station107

The replenishment-only private comparison uses binary
`3ad34edd01d8b080c95015cb8403a0206fcd608fdeb4e151b1c747e2e3d50948`.
It retains the prior authored opening draw and changes six production files;
the exact delta is in `roi-raid-native-beacon-refill-build.json`. Real contacts
17,5,34 retire their original native lives and publish fresh source-bound live
replacements6,18,35. Contact with replacement18 then produces the visible
**Voltage Maxed** HUD. The independently decoded history has zero failures;
first-zero and disabled replacement records are not counted as contacts.

Ordinary Square at the right station produces native107 alone, frame1360 at
1796175025.3109882, with the source-predicted38-byte player payload. The exact
unmodified client C12 body is retained in
`v2/internal/bap/testdata/roi-foundry-native-station-use.json`. Its checksum is
`891a6f0931de2a3bb712395f9391bf2b7b0749502051dc220731615aa1a010a5`.
An independent regression normalizes that actual body, checks its admitted
character identity and passes it through production receipt dispatch. Matching
owner is accepted, foreign owner rejected, original serial retained, and no
station is invented. The focused capture regression passes BAP0.310s.

Read-only poses before the approach and after Square are within the right
station's source volume. The charged HUD label disappears in the post-use
frame, though the frame is obscured by an attack flash. A prior zero-stack
Square attempt at the left station emits no107; target selection at that
earlier pose was not independently observed, so it is a limited negative.
The native incident itself names no station. No personal query was projected
in this bounded build. Runtime stations remain[0,0,0], impacts0 and awards0.

The contact gaps26.43/39.40/61.51seconds and the later station use exceed retail
timing. The punishment holder is absent, so this establishes four-contact and
ordinary UI-use production rather than15-second deposit parity. The bounded
100x maximum-vitality assist is restored before the normal orbit return; owned
client/server stop cleanly. Exact frames, source lifetimes, input observations
and limits are in `roi-raid-native-beacon-refill-observation.json`, with
`roi-raid-native-voltage-maxed.png` as the compact visual evidence.

The next isolated comparison adds only the actual native charge_detonation
holder77 and its explicit reconstructed filter88 selecting expiry flag
e2fbb5ec. The source15-second callback creates that flag; the selected prefab
contains an authored damage action. The original filter assignment and actual
native damage/timing still require observation. No server clock kills a
player, and this change grants no generator or reward credit.

### 2026-12-01 — Actual native expiry damage and ordinary fresh-life recovery

The isolated two-file expiry comparison is positive. Binary
`4fb07078f9ddb9cc08804061b94bb07aedf8ea4e868ec5ed7845d789bc8c843a`
adds the actual holder77 and reconstructed flag filter88 to the accepted
replenishment build. A real beacon17 contact produces Voltage Rising0:14.
The later death screen explicitly names **Voltage Discharge**, with Vosik as
the source, rather than the earlier Scorch Cannon attribution. The original
native body retires while bounded100x maximum-vitality assistance is active.
The server emits no timer-owned death.

Exact contact frame666 is1796175904.4567385; native terminal frame746 is
1796175936.2272637,31.7705 wallseconds later. The source/HUD duration is15 game
seconds; this emulator's slower advancement prevents an exact15-wall-second
parity claim. The terminal compound is[734,3780,2079,2767],168 payload bytes.
The independent read-only body watcher also loses that original body. The
assist stops and refuses restoration because the old body is gone; no identity
guard is bypassed or replacement body written.

Ordinary Square respawn produces a new native body with read-only limits
65/65/85/85. Durable policy reobserves life2/alive=true and an empty outbox.
This verifies no assistance persisted into that fresh life. Normal orbit
return and owned client/server teardown follow. Exact source/binary delta,
original incident body, timing, read-only observations and limits are in
`roi-raid-native-expiry-build.json` and `roi-raid-native-expiry-observation.json`;
the visible attribution is `roi-raid-native-voltage-discharge.png`.

The full raid cohort passes BAP13.376s/game7.805s, the Foundry repeated race
cohort passes count5/BAP19.045s, and pinned staticcheck0.8.1 passes BAP/game.
Stations remain[0,0,0], impacts0 and awards0. The original filter assignment is
still unavailable; the explicit reconstruction now has a genuine native
activation/death control. This does not establish completed generators,
personal station-query publication, a full encounter or multiplayer parity.

The coordinator assigned independent genuine-party infrastructure to the
`raid_party` lane. `roi-raid-multiplayer-plan.md` records the staged two-/three-
client controls, six-client full-run reservation and remaining identity,
network, ownership and host prerequisites without weakening retail gates.

### 2026-12-01 — Query route negative, completed input guards and expiry-safe sample

The first isolated station-query build admits normally, but the physical route
does not qualify. The initial unassisted character dies to a visible Scorch
Cannon; ordinary Square respawn and bounded assistance work. The later timed
sequence begins at(496.95,-222.07), outside its intended(493,-219) start, and
misses the planned contacts. It is interrupted before Square, all finite child
inputs are awaited, assistance is restored, and orbit return/owned teardown
complete. Native history contains four live/bound opening beacons and no
retirement, accepted107 or query. Backend positives are correctly retained;
no cold-observation or query failure is established. Exact evidence is
`roi-raid-native-station-query-negative.json`.

A control-sequencing error was also found: some earlier long exec calls printed
only their output and discarded a returned running-session ID. A pose could
therefore be mid-batch, and a subsequent input could overlap. These older pose
pairs are not completed-batch heading calibrations. Independently captured
native contacts,107 and Voltage Discharge remain valid. Every dependent action
now explicitly awaits process exit. The coordinator's separate route-controls
lane supplies a Docker/PID/trace/focus lease, short ordinary pulses, body/owner
guards and post-input measurements; it does not control this trial itself.

The station query now selects its frozen exact F12 first, then removes the
authored expiry attachment e2fbb5ec. The source-qualified ordered include/remove
semantics mean a fresh unique positive proves personal membership and no
matching expiry attachment at sample time. Zero means outside or ineligible;
it is never evidence that the effect is absent. Existing publication,
challenge, current-life, newer-sequence, timeout and Eater-restoration guards
remain. The ledger requires `nativeNotExpired` and still grants no generator
credit pending native query/projection validation.

Access's native hit transport increment is integrated as bounded historical
`terminalWitness.nativeAttack`. It freezes the exact original raw tag bytes,
dictionary, source, actor generation/round, receipt time and any independently
current attacker tuple. Missing, malformed or unresolved diagnostics do not
discard the existing terminal witness. Invalid compact selectors remain raw
diagnostics; neither they nor valid labels grant cannon or charge permission.
Later player replacement cannot reinterpret the frozen attack life.

The exact integrated raid cohort passes BAP13.147s/game7.951s. Repeated
Foundry/terminal/native-attack/codec race checks pass count5 with
BAP22.014s/game12.975s; pinned staticcheck passes after a test-only unused
assignment correction, followed by a focused0.324s rerun. Source hashes and
limits are retained in `roi-raid-foundry-expiry-query-and-attack-validation.json`.

### 2026-12-01 — Guarded walking calibration and pre-input departure

The route helper completes a genuine single-W floor leg from
(446.09,-201.30,4.72) to (453.69,-209.44,4.63), within0.60 units of the measured
goal. All11 short input processes finish before their corresponding poses are
sampled. A separate completed WA pulse advances predominantly+X. The coordinator's
isolated SDL check also finds the expected W/J/Shift-W events; no input-mapping
defect is established.

The later collection driver refuses before its first input because the actual
client has already departed to orbit. It creates no contacts,107, query or
generator credit. This episode therefore qualifies control calibration only.
The reason for the departure is not yet established. The bounded assist stops
with `restore_refused: the local player has no live body`; no retired-body guard
is bypassed. Only the owned client/server are stopped. Bulk journals and traces
are retained under the isolated remote trial, archived with the suffix
`guarded-control-departure-007`.

The calibration journal SHA256 is
`946abc4e47b92cf0d52cc0711b6bc40f44d677952c1733097ca9b200e078d0ae`;
the passive WA journal is
`d01e98e659fb8ee4aa7e126b35cf3bd258d54ea1907bce833884c08f6ceca95d`.
The collection journal is empty. The next route is prepared before world entry;
every dependent controller process must still finish before a measurement.

### 2026-12-01 — Four real contacts with expiry punishment active

The next ordinary Director launch reaches a fresh body with baseline limits
65/65/85/85. Bounded100x maximum-vitality assistance is disclosed. Completed,
guarded controller pulses produce genuine5→17→34→replacement18 contacts, with
28.004 wallseconds from first to fourth. The HUD shows Voltage Maxed. Contact18
occurs incidentally on the measured approach at(514.92,-240.45); the waypoint
driver continues south-east and stops on zero progress at(517.36,-245.61).
It sends no Square and starts no station query.

The later native death screen again explicitly names Vosik/Voltage Discharge.
Its terminal is frame891 at1796181478.8781197,22.864 wallseconds after the fourth
contact. Variable emulator advancement means these gaps do not establish whether
subsequent contacts reset the native countdown; an initial timing interpretation
was withdrawn. The assist refuses restoration after the original body retires.
Ordinary Square produces a fresh body with baseline limits65/65/85/85, followed
by normal orbit return and owned client/server teardown.

`roi-raid-native-four-contact-expiry-observation.json` retains exact source
generations, receipt times, terminal digest and negative boundaries. Bulk trace,
input and visual evidence remains in the isolated remote episode archive
`four-contact-expiry-008`. Stations remain[0,0,0], impacts0 and awards unchanged.
The next route removes the unnecessary south-east detour and recognizes the
already-observed18 contact before approaching the station. No expiry behavior
or cooperative requirement is relaxed.

The revised episode009 again produces all four contacts. It reaches the
northward station approach but stops before Square when a completed A pulse
fails to advance toward the target near(539,-233). Native expiry then kills
the original body. Ordinary Square recovery again shows65/65/85/85, followed
by normal orbit return and owned teardown. No107 or station query occurs.
The fixed initial heading estimate is inadequate for this later approach;
subsequent driving requires measured heading feedback and ordinary forward
sprint. No mapping defect, timer reset behavior or deposit is inferred from
this negative route. Bulk evidence is archived as
`four-contact-route-negative-009`.

Episode010 uses the newly source-qualified read-only `camera_observe.py` on
the actual Foundry body. Its near-body basis passes the same installed-code,
controller-zero, body and coherent-view guards. Ordinary forward sprint and
four genuine contacts reach(538.09,-212.72,2.17), inside the right station's
volume. The original body expires during Square; the complete trace contains
no107, the ledger stays absent, and stations remain zero. The ordinary fresh
life again has baseline65/65/85/85.

An ordinary orbit/relaunch on the same client creates a fresh game instance
and a new activity connection002. The old connection001 guard refuses before
input, and the correct source passes independently. This episode011 stops
after two contacts because its camera view changes during the coherent read;
native expiry follows while the controller is stopped. Body/build guards are
retained. The next driver retries only that precise read-coherence error three
times with20ms gaps, targets the interaction point directly, and briefly waits
for a near contact's real C06 before sending a needless correction. No semantic
input, timeout relaxation or deposit is introduced. Both episodes finish with
ordinary fresh-life checks/orbit and owned teardown; bulk evidence is archived
as `camera-sprint-station-expiry-010-011`.

The retail timing and four-delivery policy were rechecked against the
[contemporary normal guide](https://gameranx.com/features/id/75553/article/destiny-rise-of-iron-the-complete-wrath-of-the-machine-raid-guide/)
and [2016 community mechanics description](https://www.bungie.net/en/Forums/Post/220320014?page=0&path=1&sort=0).
They describe a fresh15-second opportunity to collect another voltage or
deliver a maximum charge, with four deliveries per spinner. They do not turn
variable emulator wall time into an observed native clock or identify a device
channel. The current station query remains ledger-only pending its native
positive and a separately qualified physical generator projection.

### 2026-12-01 — Native station attribution and expiry-safe cleanup accepted

Episode016 closes the physical input/query boundary on the same4006615 build.
Four genuine contacts produce Voltage Maxed. Ordinary Square at the previously
measured station foot point emits native107 in frame6221 at1796185260.4064398.
The original38-byte player payload is retained without replay. The server's
receipt at5260408ms starts the existing1200ms attribution window.

Actual frame6224 at5260.8750694 reports F27 indices89/90/91 counts[0,1,0]
and echoed challenge0x40000001. This is the exact current-player include query
with expiry attachment excluded, not aggregate Eater ownership. Frame6227 at
5261.3710332 restores all three original echo1/count0 reports. The policy
attributes station1 at5260886ms,478ms after receipt, only after the whole-write
restoration. The original player/life, source admission/join, query admission/
join and source revision remain frozen in the ledger. The outbox is empty.

The same body remains alive at5280.377,40.379s after the fourth contact, with
Voltage HUD and discharge prompt gone. Earlier100x-assisted native controls
die to Voltage Discharge; this assistance does not mask that punishment.
Assist020 is successfully restored at5317.369. Normal orbit return and owned
client/server teardown follow. Stations stay[0,0,0] and awards0: the captured
build deliberately implements attribution only.

The exact C12 and two original C06 batches are in
`v2/internal/bap/testdata/roi-foundry-native-timed-station-use.json`. Native
decode regressions preserve record occurrences, counts, challenge and restored
echoes. The compact receipt is `roi-raid-native-timed-station-observation.json`;
`roi-raid-native-station-prompt.png` and `roi-raid-native-station-cleared.png`
preserve the ordinary UI boundary. Current source facts and limits are now in
`notes/ps4-raid-foundry.md`.

The acknowledged keyboard's separate native preflight is retained in
`roi-raid-native-keyboard-session-preflight.json`. It holds the same controller
lease, waits for RELEASED and rechecks Current/admission/socket/body/focus.
Bounded camera settling accepts only a new fully supported sample with the
original identity guards; episode016 records a rejected sample followed by a
fresh valid sample. No failed view or movement write is used.

The following offline increment joins source-v7's ordinary charge criterion
with the native-positive restored query. Only future criterion-qualified uses
can earn one deposit; old and criterion-less ledgers remain ledger-only.
Immutable commands carry an absolute quarter to the exact F22 world instance,
with failed-write retry and duplicate protection. Four deliveries mapped onto
normalized device position is reconstructed retail policy, still requiring
native physical feedback and visual validation. The shared raid remains
unregistered. No historical receipt is credited retrospectively.

The private quarter candidate builds as632727503306563982d3496475b10d62094c8bb9265ad0e403bcf6a097ea5273.
Its six-file production overlay retains the accepted private draw and registration;
the independent private Foundry cohort passes BAP0.744s/game0.363s. The source
and exact test-only dependencies are recorded in
`roi-raid-native-station-quarter-build.json`. Shared full raid, Foundry race5
and pinned staticcheck checks pass before this native increment.

Episode017 collects all four genuine contacts but its diagonal approach stops
at(526.80,-230.19) on physical zero progress. Native expiry retires the body
before any107; stations remain zero and no use ledger is created. Ordinary
Square respawns a new body with65/65/85/85 limits. This is an unexercised quarter
projection, not a mechanic failure. Episode018 instead follows the measured
west/north/east corridor traversed during native-positive016; no movement or
camera guard is weakened.

### 2026-12-01 — First native earned station quarter

Episode018 on63272750 follows the measured west/north/east corridor and collects
5/17/34/18. Ordinary Square emits107 in frame1784 at1796188323.0744107.
Receipt8323077ms and attribution/deposit8323551ms are474ms apart, within the
original1200ms window. The exact four-stack criterion and fresh restored
singleton with expiry excluded earn station1 quarter1; counters become[0,1,0]
and the outbox empties. No historical receipt receives credit.

Actual F22index70 acknowledges revision2 in frame1794, then sends38 native
motion samples from0.00666667 to exactly0.25 at frame1836/8330.3466218/sequence41.
The sparse acknowledgement does not itself report a position; later positions
carry no repeated revision. Original C12/C06/query/restoration/ACK/interpolation
packets are retained in `v2/internal/bap/testdata/roi-foundry-native-station-quarter.json`.
`roi-raid-native-station-quarter-observation.json` records the source and
policy separation. Two screenshots retain ordinary maximum-voltage prompt and
cleared HUD/active generator; they do not independently identify a visible
quarter fraction.

A second ordinary Square after consumption leaves one use and[0,1,0]. The same
body survives, assist022 restores65/65/85/85 at8430.526, and owned client/server
teardown follows. Orbit return was requested but not observed in the retained
native state log, so it is not claimed. Provider/catalog remain unchanged.
Awards remain0. The shared normal raid remains unregistered; this acceptance
covers only the first quarter of one generator. Common charge ownership/impact,
all-station cycles, boss/door/checkpoint completion remain outstanding.

The source-tool filename collision is also repaired without changing either
contract: the physical graph remains `roi_raid_foundry_station_contract.py`,
while the separate unchanged query exporter is
`roi_raid_foundry_station_query_contract.py`. Both regenerate their retained
normalized artifacts exactly; the query's five actual-source controls reject.

The next scoped source pass joins station817e83b1/event817e8405's expression
channel5 named device_position to inclusive full-position trigger6. Children
6→10→11→one_shot12 select the actual kind10 constructor for charge817ebbfa,
the same carry prefab independently preserved by the Vosik source pass.
Orbis native2faaa0 reads input+48 and inclusive bounds+40/+44, latches entry,
and dispatches children. Its kind0 update branch resumes an ordered ordinal;
2f9040's separate kind0 start branch starts children in source order. The
source trigger11+1d value8 feeds2f9580's completion counter/restart path. No
PS3 consumer semantics are substituted for those native instruction checks.

`roi_raid_foundry_dispenser_contract.py` reproduces the scoped source and
native dispatch tables; nine mutations reject changed threshold, input,
namespace/edge, sequential kind, repeat, target entity, creation mode and
alternate-placement pointer. `roi-raid-foundry-dispenser-source.json.gz`
retains the contract and `roi-raid-foundry-dispenser-validation.json.gz` the
controls. This is still a source path, not a native full-generator/drop count.
The direct named-property getter and live full-position activation remain
unverified; original common carry ownership/throw/impact boundaries remain.
No unsupported output was silently acknowledged or fabricated pickup created.

### 2026-12-02 UTC — isolated no-AI navigation and arrival-arm correction

The original quarter6327 and AI-on endpoint247 controls remain stopped and
unchanged. Startup-full no-AI16dc reaches the right station on ordinary
input, but no pickup is qualified; a finite emission window before arrival
remains ambiguous. A return route crosses beacon34 and the native death screen
reports Vosik / Voltage Discharge. Thus disabling encounter demands did not
disable the authored Voltage punishment. Post-death movement is excluded.

A separately named arrival-armed no-AI fixture472acc starts the actual F22
station at0 and has a bounded operator-file helper intended to publish1. Its
first startup omitted the accepted startup.xml argument and hit Turtle before
gameplay; that negative is preserved, then the exact d75cf54f startup was
restored under `progress_logs/patch_manifests/ps4-133/startup.json`.
The corrected client measures left and bottom ordinary approaches; full
normalized acknowledged-input journals and limitations are in
`roi-raid-native-other-station-routes.json.gz`. Neither charged use nor
cooperative combat is claimed. Both stations are inside their exact source
volumes, with no beacon retirements during those measurements and counters0.

Arrival-arm009 does not actually publish: its file remains pending and exact
physical component observations remain0. The source-string edit missed the
private input call site. The helper writer test alone failed to catch this;
no failed-spawn claim is made. V2 uses an asserted insertion plus an actual
adapter-input/failing-writer/retry regression, PASS0.385s, binary2a6723a5….
Build records and separate v1/v2 patches retain exact scope. Native activation
and charge observation for v2 remain pending at this addendum. No generator
counter, checkpoint, award or completion is supplied by the private helper.

### 2026-12-02 UTC — Native full-spinner asset, pickup and immediate throw

The arrival-armed v2 fixture2a6723a5 now exercises its real publication path.
After ordinary arrival, F22right's actual source-bound device interpolates from0
to1. The source common charge817ec384 appears with Pick Up SIVA Charge, and
ordinary Square attaches both817ec398/399 effects to the current Guardian.
The fresh021 sequence follows pickup by ordinary R2 about2.14s after the retained
held-effects sample. Native throwing animation and an explosion follow, both
held effects retire, and the rifle returns with the same14-round magazine.
No target-specific impact or boss damage is claimed. Several ground allocations
coexist, so the player-only receipt cannot identify the selected object.

This explicitly named no-encounter-AI/forced-endpoint fixture establishes that
AI demand is not an upstream prerequisite for physical emission and use of the
asset. It supplies no generator credit: stations remain[0,0,0], policy pickups0
and awards0. The original normal-AI earned-quarter6327 remains a separate,
unchanged control. Episode014's late R2 spent a rifle round and is excluded;
015–020 did not establish a fresh held pickup immediately before R2. The
successful native journals, source handles, failures and teardown are retained
in `roi-raid-native-charge-observation.json.gz`, with three selected keyframes.
Actual return_fireteam_to_orbit is observed before owned client/server stop,
and the bounded max-vitality helper restores the native limits before teardown.

The original wire fixture `roi-raid-native-charge-wire.json.gz` retains453
source F22 samples, the current F12 Ready/Started prefix, two pickup-associated
native717 receipts, and immediate-R2-associated1920 plus header-only843.
Installed registry selectors independently qualify717/1920 as player payloads
and843 as header-only. `roi_raid_carry_incident_contract.py` preserves the
native Carry2719 accepted-use method661130, its actual local command0x26 and
five rejecting source mutations. The local-command receiver through717,
intrinsic R2 path through1920/843, selected allocation and target hit remain
unjoined. No shared named-player permission is added from payload shape/timing.
The archived Go extractor consumes original request bodies offline only.

The shared foundry-charges projector now publishes target1 on the three existing
F22 station endpoints; it creates no managed F4 pickup or inferred owner.
Actual writer failure/frozen retry and duplicate controls preserve the boss
lifetime and full F4 cohort. Source-derived full motion and original carry
receipts are independent fixtures, including negative serving checks that
those receipts alone cannot grant pickup or station credit. Latest focused
race5 passes BAP10.888s; the earlier full raid cohort passes BAP12.404s/game7.053s.
These checks do not establish native all-generator completion or later raid play.

Measured ordinary left/bottom approaches are retained in
`roi-raid-native-other-station-routes.json.gz`. Both finish inside their exact
source station volumes. The bottom route uses an eastern detour around a real
wall; neither route proves a charged use under normal combat. The next private
normal-AI candidate4a1b6b70 derives from accepted6327 with exactly one changed
projector file. It contains no arrival-file hook, forced endpoint or no-AI
change, and will require a new activity's genuine four-contact/use progression.


### 2026-12-02 UTC — normal-AI continuation and first successor-route controls

The new normal-AI4a1b6b70 trial verifies a fresh native activity with all policy
counters and actual spinner positions0; original6327's earned quarter is not
copied into the new activity. All four authored5/17/31/34 allocations are live.
The read-only root has a preflighted writable32MiB `/tmp`; an initial wrapper
execute-permission startup negative is stopped before sign-in, then server-first
startup and freshXDG are restored. The accepted startup XML/manifest is unchanged.

Ordinary input crosses the initial platform railing and reaches the lower floor.
A stopped obstacle near(453.03,-203.09) is not retried blindly: a short western
then southern detour passes(452.51,-210.07),(460.84,-220.13),(469.98,-222.56)
and reaches(478.34,-224.20) without contact. The first normal loop020 genuinely
collects5/17/34/18. Its station approach overshoots north, then collides with the
station base near(534.54,-211.47), and native Voltage Discharge retires the body
before Square. No107/use exists, counters remain0 and awards0. The driver stops
on actual body retirement. Max-vitality helper001 refuses restoration into that
retired body; ordinary respawn creates a new body with baseline65/65/85/85.

Respawn is actually measured at(458.12,-216.99,4.72), not assumed to return to
the initial platform. The fresh body/life is rebound before any further input.
A bounded ordinary forward/double-jump022 with no memory writes measures an
airborne trajectory up toZ8.612 from4.723, then lands near(461.40,-220.81,5.11).
This qualifies native double-jump delivery and that specific trajectory only;
source beacon coordinates remain contact targets rather than safe floor.
The elevated successor19/20 paths and prompt-first station approach remain
under investigation. A second separately journaled max-vitality helper is
bounded to this new native life; expiry punishment remains active.


The successor19 approach026 is physically bounded below the structure: peak
feetZ5.637 from2.562, no contact, and the body returns to the same lower floor.
A stationary turn028 at unchanged foot(486.20,-234.81,2.70) restores a visible
world behind the player; the forward black view is directional occlusion, not
proof of a renderer stall. No blocked jump is repeated with the same variables.
A further southwestern jump031 also stops below the obstruction; its rejected
camera sample is not reused. Ordinary travel instead follows the previously
walked western lane through(475.13,-251.08,3.33) and(474.24,-261.48,3.16).
A crossing is stopped on actual displacement and resampled before continuation.

Normal-AI034 now genuinely reaches/collects source beacon31 at
(489.07,-258.08,3.07), current generation1/sequence2/receipt1796199507238.
The ordinary southwestern exit passes(476.37,-261.46,3.36), then the bottom
station approach reaches(464.70,-282.21,2.93) inside source volume126 under
normal encounter AI. The single-contact timer retires the body during the final
look before any Square; therefore the planned one-contact eligibility control
is unexercised, not a negative interaction result. No107/use/counter/reward is
produced. These paths add real ordinary floor/contact evidence for later party
routing, but neither elevated successors nor four successful uses are claimed.

The normalized normal-AI episode journals are retained in
`roi-raid-native-normal-generator-observation.json.gz` (SHA1898cd05…ca5ecfa),
with selected31/expiry/orbit keyframes. Final fresh respawn independently has
native65/65/85/85 limits and actual return_fireteam_to_orbit→setup:orbit is
observed before only the owned normal client/server are stopped. Provider and
localcatalog remain unchanged. Final counters[0,0,0], uses absent and awards0.
The source-contract handoff is also refined:3b5d30 resolves a reflected component
interface, and353610 dispatches through that interface's method slot; neither
helper itself establishes the717 publisher. No pickup or impact permission is
promoted from this additional negative boundary.

### 2026-12-02 UTC — direct native carry-command receiver

The bounded static continuation now follows local0x26 beyond the intrinsic
661130 entry. Native3b5d30 requests interface26ca; the owner-qualified Guardian
component80a7466f/2708 declares that exact view. Abstract method2071f825 has the
concrete36e2d0 implementation, which feeds native3b8b20's real local command
buffer. Native3b6360 selects the pending-message table1935910; entry26 points
to object19351f8/vtable1935150. Its apply wrapper103ec10 reaches actual399f80,
which resolves the command's ground-object field and current player before its
native eligibility/transfer path. No payload shape or receipt timing supplies
this receiver join.

Carry function660780 independently constructs local2864/GUIDfc154781 events
with three EntityRefs and dispatches them to the carry and carrier participants.
The old/new participant ordering still needs an independent native semantic join.
A source-led receiver lead is also retained privately: owned Guardian80b1a086
has a2864 binding through actual adapter80b1a082 to runtime27f4 method9/658ff0.
That path updates client inventory state; it has not been joined to the717 C12
publisher. No categorical local-only conclusion is made.

`roi_raid_carry_dispatch_contract.py` reproduces the interface, local table,
actual receiver and event joins; five actual-source mutations reject changed
Guardian interface, concrete method, table object, actual receiver and event
class. `roi-raid-carry-dispatch-source.json.gz` and its validation preserve the
bounded instructions and source hashes. A whole-ELF check finds none of the
three observed incident hashes as literals or native type GUIDs, and a bounded
FNV1/FNV1a check of80,281 printable native strings finds no exact name match.
Searching717/1920 numeric immediates yields unrelated assertion-line/metadata
values, not a publisher proof. Receiver399f80/2864→717, intrinsic R2→1920/843,
source allocation and target-specific impact remain the exact next boundaries.
No allowlist, ownership assignment, charge consumption or completion is added.

The additional717 pass follows its actual registry pointer at5a20+8 to typed
8c3/3c2/5a2 operands. Operandb60ebd27 matches native24e147's initialization of
2651ca0, which3aa940 reads before generic24bc80 dispatch. Local control4b has
object1932ca8/vtable1932c00, whose apply callback377500 reaches3a8790→3a8a80
and the rate-limited player-event sender3aa940. This is a distinct path from
carry local0x26/399f80. Crucially, the003c2/005a2 rule interpreter and feedback
meaning have not been joined, so the shared operand does not establish the
public717 publisher or accepted pickup. No permission is added.
`roi-raid-carry-dispatch-source-v2.json.gz` retains this limit and exact source
spans; its eight actual-source controls reject. The original receiver-only
v1 artifact remains unchanged and reproducible without the optional registry.

Retrospective for the next worker: a helper-only publication test missed a
missing ingress call; always exercise the real adapter and failed retry.
A player-shaped receipt beside a successful native action can still be generic
feedback; preserve the source rule and actual publisher before granting state.
A navigation target beyond an interaction can waste the final native timer;
future timed drivers should use the actual visible prompt/current native charge
and the existing personal query, without weakening source/life/expiry gates.
Authored upper beacon positions remain contact targets, not safe floor or a
proof that a direct double-jump reaches them. Preserve every stopped collision
and change the approach. All full-generator and later cooperative acceptance
still requires genuine clients and native actions.

### 2026-12-02 UTC — solo objective and reconstructed minimum correction

The user explicitly requests a demonstrated full normal solo playthrough,
including genuine finish/rewards/return. Six remains the full-fireteam regression
cohort; it is not a retail minimum. `roi-raid-solo-audit.md` records the primary
solo accounts, description-only video access limits, native source boundaries
and per-encounter remaining work. The user recording R4GHzfjkc5w is a two-upload
full-run account, distinct from Aksis Bake's explicitly encounter-spliced normal
370/account-switch recording. Bungie's ScaRdrow interview independently confirms
solo Aksis and actual charge-lockout strategy.

The earlier exactly-three empowerment checks were reconstructed restrictions.
JS now prepares up to three distinct eligible current native lives, and BAP
requires exactly that immutable assignment's one-to-three bindings. Full parties
still choose three. Cold source F12 publication, both actual primed/boost pairs,
every real recipient's complete native write, lost-life removal and native1932
back use remain mandatory. No synthetic actor, stun, shield impact or ownership
is added. Actual solo/duo/full-party writer failure/retry and reducer recipient
cardinality controls pass; full TestROIRaid BAP13.492s/game8.134s, focused race5
BAP24.380s/game29.915s and pinned staticcheck0.8.1 BAP/game pass. Assists owns the
bounded offline charge allocation/ownership/impact source continuation while
this lane retains the native normal-AI Foundry client and shared mechanics.

The resumed unchanged4a1b normal-AI candidate performs an entirely ordinary
Director launch with accepted copy64 and a fresh owned XDG directory. The
normal-input approach036 reaches the first circuit without contacts. Timed
driver037 then genuinely collects5/17/34/18, stops at the station's near side
before the previous base collision, and holds ordinary Square. Native107 at
1796211646020 is personally attributed after all three current query replies
and lease restoration, 467 ms later. The frozen use earns station1 quarter1;
the actual device instance3bd89a1459baa633 reads position0.25, same body0dfac059
alive and awards0. The AI-on live prefix is retained in a read-only SQLite
backup; original6327 control remains untouched. Disclosed assistance is100x
maximum vitality plus bounded current-meter0 refresh; no enemy, counter,
sensor or award writes are used. `roi-raid-native-normal-quarter037-observation.json.gz`
(SHAd546b798…39b6c) retains the route, source lifetime witnesses, use tuple,
spinner observation and limits. Later successor35 jump approaches stop on
native rock collision without contact; authored coordinates still do not
establish a traversable landing. Route exploration continues with the earned
quarter intact.

Native route readiness was checked independently rather than inferred from the
subclass screen's green-plus icons. The owned Gunslinger already retains the
three original ordinary-API purchases1/0/20, including selected group3/node0.
The native tooltip names Double Jump. No talent was changed. At the same
source-owned start platform on a fresh living body, ordinary stationary Cross
rises1.27m; a second actual Cross after1000ms raises the peak4.15m;1800ms yields
3.64m. These are actual input/trajectory controls, not assumed physics maxima
or upper-beacon landings. The final rejected camera in058 is not used; a fresh
body read later confirms landing. `roi-raid-native-jump-comparison.json.gz`
(SHA561ee2fc…f8d16c) preserves all three input and trajectory journals.

The first assist restores baseline limits normally at its deadline; subsequent
native Vosik Scorch Cannon combat deaths are retained. Ordinary respawn creates
new life/body tuples; stale helpers refuse them. The genuinely earned quarter
survives these native respawns as[0,1,0], with no policy reset or credit supplied.
The source-qualified helpers are rebound to each new exact native body before
further assistance. Titan/Sunbreaker fixture and retail technique alternatives
are now assigned separately to `titan_preflight`; Hunter evidence is not
transferred to that character or described as a continuous cross-character run.

The south/east continuation reaches actual higher ground at
(533.83,-245.35,5.69), then an ordinary double jump and landing at
(531.25,-247.02,6.92). A second genuine double jump clears the rock and reaches
the upper platform. Native beacon35 retires generation2/sequence3 at
1796214178043 near(521.98,-244.85,9.51); the captured HUD shows Voltage Rising
0:14. Native36 is then rearmed/living at generation3. The pause between scripts
allows actual Voltage Discharge before the next prepared circuit070 starts;
its dead-body preflight refuses all input. The next circuit is unexercised,
not a successful four-contact run. The earlier earned quarter remains[0,1,0].
`roi-raid-native-upper-beacon35-route.json.gz` (SHA10f74e12…cb37a) preserves
the changed approaches, blocked step, actual trajectories, source retirement
and native HUD keyframe. The authored upper position is now positively reached
by one real Hunter; it is not a class or cooperative cardinality barrier.

Offline follow-through also fills the two previously unsupported earned
`foundry-damage` / `foundry-shield` output cases. They withdraw/reapply only the
already qualified of_boss86 and its fallen-shield/invincibility holders, keeping
the original native boss and beacons. Actual charge-impact and shield-observation
input remain separate unresolved boundaries; this adds no permission or native
damage-window claim. Real failing-writer/frozen retry/duplicate and unchanged
allocation controls pass race5 (4.165s); the full raid cohort passes BAP12.922s/
game7.278s and pinned staticcheck0.8.1 BAP/game passes. The serving4a1b binary
remains unchanged while this source candidate is checked.

The Hunter segment then uses ordinary respawn, a fresh source-owned bounded
vitality preflight and the normal Ghost return-to-orbit input. Native logs
confirm cleanup for `return_fireteam_to_orbit`, followed by `setup:orbit`.
Only owned normal client/server containers are stopped; provider/catalog remain
unchanged. The final read-only backup `hunter-quarter037-final-retired.sqlite`
retains stations[0,1,0], empty outbox and awards0. This is an incomplete Hunter
segment, not a completed raid or a checkpoint granted to the planned Titan.
The original6327 control,037 live-prefix backup and this retired-instance backup
remain distinct. Source-qualified Titan preparation is separate and the next
complete one-character demonstration will start from its disclosed fixture.


### 2026-12-02 — personal SIVA query and separate native Titan preparation

The source-qualified held-child717 payload now reaches the existing single
Foundry sampler through the shared incident router. Its durable ledger records
only a restored, fresh singleton attachment observation. It grants no ground
allocation, held pickup, charged impact, station credit or reward. The original
1200ms window, current native lives, complete source roster and original Eater
restoration remain required; actual107 preempts after restoration. The integrated
full raid cohort passes BAP13.686s/game8.188s; focused race5 passes10.627s/7.401s
and pinned staticcheck0.8.1 passes. See roi-raid-foundry-held-observation.md.

The separately owned Titan namespace is d1ps4-roi-raid-titan-solo-native on
epyc2. It uses a new cloned provider/catalog namespace, independent profile and
read-only SQLite backup of the frozen prerequisite DB. The retained authorized
private subject is reused only in isolation; the Titan is a genuinely new UI
character. No Hunter raid prefix is transferred. The first startup omitted
-p /trial/startup.xml and reached Turtle despite HTTP200. Restoring the exact
accepted d75cf54f1990bd6efc25decec94b81eaea2710f58095d62c7e6d88fdeda466ee
profile fixes content startup without changing the candidate binary or DB.
The owned wrapper now supplies that argument by default.

Ordinary native class selection and Finish create the Titan through C01,
initially level1/Light0 with fresh-native origin
orbis-56578-fresh-profile-zero-v1. The untouched character DB is preserved.
The stopped-copy fixture first refuses an original SQLite sidecar; a clean
SQLite backup then accepts the ordinary Store starting-fixture tool. Supplied
XP346000, ten source-qualified400 items, Lift/Fusion/Hammer/Suncharge and the
canonical13-step main quest unlock are labelled starting assistance, not earned
campaign or raid progress. The separate source receipts are
roi-raid-titan-native-starting-loadout-v1.json and
roi-raid-titan-native-starting-unlock-v1.json; provenance is
roi-raid-titan-native-prepared-v1.json.

Candidate bb21a4675a25294bfb806fe842e07a3c050fae906482951473e80752c6d16120
contains the latest qualified Titan source and the held-observation bridge.
Its only private launch/draw overlays are the normal380 candidate registration
and deterministic authored initial5/17/31/34 selection, matching Hunter037.
It keeps normal encounter AI and has no forced generator endpoint. Focused
actual-writer, reducer and Sunbreaker tests pass BAP0.954s/game0.498s after
copying the missing retained Titan source fixture into the exact remote snapshot.
Writable/tmp preflight passes. Titan native Hammer, jump, ordinary Foundry
progression and the remaining raid are still open.

The first native Titan selection genuinely plays both the opening movie and
in-world Cosmodrome intro to first-person control. Native Maximum Trial Level
notification is dismissed normally. The initial tutorial Leave Game action
returns to character selection (`switching_character`), and a second normal
selection repeats `character:prologue`. This is the prior party trial's verified
onboarding constraint, not Wrath admission. Root supplies the exact prior
Arcadia/post-onboarding fixture precedent from roi-party-native.md195–217.
A private adaptation requires only this already native-created Titan40/400
and its fresh origin, grants/equips Arcadia through ordinary Store calls and
sets those exact four profile keys. It does not mark tutorial gameplay earned.
A stopped-copy comparison confirms only the target profile and expected ship
grant/equipment bookkeeping change; all accounts, offers, game instances,
activity awards and other characters are unchanged. The complete
orbis_native_values vector is unchanged. Source/helper hashes and table audit
are roi-raid-titan-native-onboarding-fixture-v1.json. The initial overly broad
audit rejected expected item-reference bookkeeping before installation; the
completed bounded comparison passes. Original and prepared DBs remain distinct.

### 2026-12-02 — native Titan quarter and upper-route continuation

The independent Titan now earns a real first right-generator quarter through
four ordinary contacts and Square. A fresh normal entry on the narrow Orbit
renewal build repeats that result, and normal death/respawn retains the quarter
within that world. Elevated traversal remains under native qualification;
source floor and transient airborne arrival do not establish a stable landing.
The separately journaled bounded player aids restore native values before
ordinary deaths. See [the continuation record](roi-raid-titan-native-v2.md)
and its compact native observation. No completed generator, encounter or raid
reward is claimed.
