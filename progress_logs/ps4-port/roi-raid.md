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
