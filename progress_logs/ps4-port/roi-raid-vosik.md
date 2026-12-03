# 2026-12-01 Vosik native reconstruction

Owner: catalog worker, separate `roi_raid_vosik*` files. Raid owner composes the
helper script and shared adapter calls. Static work/builds use the approved
`epyc2` host in `~/d1-ps4-lab/roi-catalog`; no controller was allocated or used.
The whole raid remains absent from production registration.

## Retail mechanics and installed identity

The normal encounter has three charge lanes, repeated batches of three charges,
nine successful shield impacts before damage, a selected monitor after charge
batches, then a damage window and critical-density shelter. A missed monitor
also forces shelter. Up to two unused rooms are offered from four; a room is
consumed only when its own lock actually closes. Survivors repeat shield/damage
cycles until the real Vosik terminal. Half-health adds switch to shanks. Heroic
six-charge/larger-monitor and challenge charge-activated rooms are separate.
References: [Destinypedia](https://www.destinypedia.com/Wrath_of_the_Machine#Splicer's_Den)
and [Destiny Wiki strategy](https://destinygamewiki.com/wiki/Wrath_of_the_Machine#Vosik,_Archpriest_Part_2).
Guide timing descriptions do not establish wire fields or exact deadlines.

Installed 56578 normal Director380/public260765522 resolves scenario `8179e00b`
(`raid_promise`). Vosik is map24, registry `9d51e118`, object table `817a4544`.
Main phase `nest_boss_phase` has source hash `e7a4a31d`. The boss is F1:9
`sq_machine`, F2:10 `sq_machine__boss`, installed combatant `31ef8182` and member
`5cfe4c22`; the shared adapter already qualifies its native live/damage/shield
and ordinary-kill/retired-zero terminal.

The opening reconstruction selects one member per source category in three
ordinary groups (five members total), with independently authored AI rows and
firing-area sets. This is finite reconstruction policy, not an extracted retail
count and not a count of difficulty alternatives.

## Implemented boundary

`roiRaidVosikCommands` supplies actual installed opening and wipe population
states. The fixed boss has its own F2 lifetime independently of zero ordinary
boss-parent demand. Selecting normal monitor `i` enables both its authored
visual F4 `69+4*i` and damageable F4 `72+4*i`, restarting those allocations and
requesting the damageable object's bound-entity getter. The three separately
authored hard monitors are excluded.

`roiRaidVosikInput` receives the normal shared Orbis decoder/adapter path. It
requires the exact committed report (full record equality), current service,
native epoch, published enabled generation and one requested getter. Durable
helper witnesses retain a living report before accepting a later bound dead
entity. A missing entity/getter, cold zero, wrong object/generation/epoch,
same-sequence forged payload or replacement admission/join cannot destroy the
monitor. The existing reducer still owns selected-monitor identity and deadline.
The observer commits before the shared ingress drains once, including across a
failed publication.

Focused validation on the exact shared callback tree:

```text
go test ./v2/internal/bap ./v2/internal/game -run TestROIRaidVosik -count=1
ok bap 0.417s
ok game 0.263s
```

The tests include all15 normal source bindings, fixed/ordinary demand, actual
opening transport failure with identical frozen retry and encoded native F4
observation controls. The monitor-arm/deadline precondition in the input fixture
is explicitly an offline adapter policy fixture, not claimed native cadence.

## Source closure and remaining work

`tools/ps4/roi_raid_vosik_contract.py` exports the actual representative
safe-house, visual-monitor and damageable-monitor entities (`817a470f`,
`817a4714`, `817a4716`),35 unique component definitions, event/expression tables,
native typed metadata, endpoint bindings and input hashes into
`roi-raid-vosik-source.json.gz`. It reuses the verified full native type index
and shared tag/endpoint readers. No raw executable or protected data is copied.

The four room volumes are distinct F28 slots149..152. Their aggregate counts
cannot identify which player is inside. Personal protection requires an exact
player-filter/report join, not assigning the reporter to any nonempty room.
The F4 force-field objects have empty generic object tokens, so a named C12
destruction shortcut is unavailable. Button input, actual closed-door feedback,
charge creation/held ownership/throw impact and the native monitor/damage/density
cadence still require their concrete producers. Unnamed source timers remain
operands until their consumer paths are qualified. Unsupported effects retain
their durable outbox commands rather than claiming a complete encounter.


### 2026-12-01 retry/source addendum

Queued monitor commands now encode the exact source index as declared
`vosik-monitor-0` through `vosik-monitor-14`. A historic queued effect never reads
a later monitor choice from current state. The observer fences a current
monitor whose own replacement selection remains unacknowledged, so an earlier
still-enabled generation cannot satisfy the new deadline. Unrelated pending
commands do not block an otherwise current native getter. Both controls pass;
the combined Vosik/equipment/owned-ability cohort passes BAP0.620s/game0.314s.

The source export also preserves declared parent/type identities for installed
script-defined damage metadata (`80aac4e7 -> 80802872`, runtime
`80aac4e6 -> 8080236c`) and their hashes. It does not reinterpret their unnamed
fields or turn aggregate safe-room counts into personal occupancy. Raid owner
confirmed one simulator per map/global sensor domain, so any personal-room
qualification must serialize exact admitted F12 filter probes at that simulator.

### 2026-12-01 cold personal-filter publication

`roi_raid_player_probe.go` now binds an authenticated, living target to the
source simulator's own unique common F12 roster assignment. It does not borrow
the target's private F12 index. `prepareROIRaidPlayerProbe` returns a frozen
binding and, when needed, an ordinary unchanged F12 command containing the
complete baseline/retained authority, including tokens and readiness fields.
The guarded `PreservePlayerReference` mode retains that source reference even
when a guest simulator targets the host's slot.

The caller supplies the stable publication ID for the containing plan, retains
the binding, and uses `publishedROIRaidPlayerProbe` before accepting an
observation. A cold binding requires the actual `storyApplied` receipt as well
as the explicit F12 authority. A pending plan's generated baseline is not proof
that its first write succeeded. Changed source core, join, service, epoch,
scene, roster assignment, target admission or life invalidates the binding.

The focused remote tests pass (`bap 0.381s`), including an actual native failed
write followed by an identical frozen retry, cold guest-to-host publication,
complete authority preservation, ambiguous assignments and dead targets. This
helper supplies publication provenance only; personal room challenge/filter
serialization, occupancy, door closure and density initiation remain separate
mechanic work. No native raid gameplay pass or registration follows from it.

### 2026-12-01 personal room query receiver

`roi_raid_vosik_room.go` adds optional protocol queries after shared outbox
delivery. One actual simulator must own both global F33:147 and map24
F28:149–152; split owners refuse the query. It binds an authenticated living
target to that simulator's unique common F12, includes the unchanged cold
authority when needed, and writes a singleton PlayerRef filter plus a fresh
monotonic challenge to all four authored room monitors. Publication failure
retries the original plan before another target is selected.

All four current committed reports must echo that challenge and retain the
exact published filter, source epoch and player binding. Count1 requires both
AnyMatched and AllMatched; aggregate counts, missing reports and overlapping
positive rooms cannot select a room. A complete sample is bound durably to
the target life/admission and source admission/join. Sampling expiry1200ms and
round-robin interval100ms are reconstructed protocol policy, not retail room
timers. The deadline handler removes stale safety before evaluating the actual
density cutoff. Query wakeups and expiry never grant room credit or close a
door. A callback under `projectingCommands` returns before reading the locked
mission runtime.

Cold cancellation separately preserves actual F12 write provenance. A generated
baseline restored by optional-plan retirement is not evidence of an earlier
whole write. Matching cold authority is removed if no prefix containing it was
written; written and later authority remains intact. Actual writer/retry and
failed-versus-written retirement tests exercise this boundary.

`roi-raid-vosik-room-query.json` retains the source controller bindings and
bounded reference scan. Across5374 currently extracted raid tags, the exact
packed F33 reference occurs only at its own817a463a declaration+3f8. This does
not assert absence from unextracted bytes or dynamic name lookups. Native F28
intersection/popcount/echo proof is independently retained by the Aksis pillar
contract named there. No native room occupancy trial, density initiation,
physical door-closed producer or charge impact is claimed. Those seams keep
Wrath unregistered.

The released component cohort passes race5 (`bap9.414s`, `game4.787s`),
lock-order checks (`bap0.602s`) and pinned staticcheckv0.8.1 for BAP/game.
It includes real failed-write/frozen-retry and cold retirement, source-global
versus map simulator ownership, unadmitted retained-player selection, current
four-room challenge validation, source/life/epoch changes, stale/aggregate and
overlap negatives, actual nested Runtime.Drain callback safety, and
closed/unclosed/stale personal survival through policy reopen. Shared
PostDelivery/ordinary deadline wiring remains owned by the raid integrator.

The integrator's first combined full raid cohort passed BAP6.659s/game4.917s.
A subsequent concrete negative-case review found that a newly observed outside
result must revoke prior room protection immediately, without waiting for the
other three getters. The negative-only source/life-bound event and actual
two-query regression now cover this; partial batches still cannot grant
protection. Its tight follow-up passes race5 BAP8.008s/game4.176s, lock-order
BAP0.629s and pinned staticcheckv0.8.1. Native room gameplay remains untested.

### 2026-12-01 native device-controller feedback source

The 54 scoped F22 controllers use definition297b/GUID5054acf5 and runtime3087/
GUID4269ead1. The latter inheritsF51. Its GOT19b2ab8 resolves class handle28f5a00;
the initializer keeps that class register frombf81ce through the class-ID read
bf83b8, then installs four methods at19a3200. Native getter403df0 reports each
device channel's value and applied revision; updater4040f0 applies positive
strictly newer authority revisions. Channel0 uses authority+1f8, feedback+210,
actual device value+2b8 and applied counter+740. Channels1/2 use values+98/+530
and counters+730/+738. Source wire revisions are signed16 in authority and
signed32 in feedback. These are independent of the legacy physical offsets.

`tools/ps4/device_controllers.py` reproduces the source/tag/GUID/method/wire join
in `roi-raid-vosik-device-controllers.json.gz`. It extracts the pointed string
at definition+96, including the nine `d_nest_grenade_{right,center,left}[n]`
names and the four room force-field/light pairs. It does not turn adjacent
string metadata into aliases. Native observations still need a valid device,
fresh matching positive applied revision and the appropriate authored target;
the endpoint polarity/physical group join is not established by this export.
No drop, held charge, impact or door-closed event was added from these names.

### 2026-12-01 exact device target placement

The later native pass closes the instance-association boundary separately from
endpoint polarity. F51 initializer120210 passes the single64-bit value at
definition+104 into322850. Resolver322890 compares that identity to each actual
entity record+a0. Constructor32dbf0 copies placement+128 to record+a0 at32dda1/
32dda8. The two words following the pointed device name are therefore one
instance identity used by this resolver; they are not two physical group aliases.
All addresses here are module RVAs; the ordinary guest image base is400000.

`device_controllers.py` version2 exports all54 Vosik F22 controllers with one
unique source placement each. The source force fields bind to their actual F4
config placements:4656→470e,4658→4710,465a→4711,465c→4712, all at offset1248 and
template817a470f. The four room lights bind to817eb353 placements6096,5952,6384,
6240 respectively. World map24 root817eb352 has49 distinct placement-table tags,
528 placements and53 entity templates. The nine grenade controllers bind to
nine distinct817eb36b instances in817eb357; the nest door binds817eb36c at3072.
The normal/hard monitor device targets also resolve without index assumptions.

The complete source join, hashes and additional native instruction fingerprints
are in `roi-raid-vosik-device-targets.json.gz`. Reproduction adds
`--tags WORLD_TAG_DIRECTORY --world-root 817eb352 --require-targets` to the
earlier exporter command. Three independent controls reject a changed
controller identity, a changed source placement identity and an ambiguous second
placement; see `roi-raid-vosik-device-targets-validation.json`. Earlier channel
wire/getter controls remain in their original artifact. Python compilation and
diff review passed; no runtime server or current native build changed.

This supplies exact target instances for subsequent device queries. It does not
say which endpoint closes a room, when a grenade drops, who carries it or where
it impacts. Those remain separate authored/native producer boundaries.

### 2026-12-01 dispenser creation and normal room activation source

The normal room lock is activated by shooting or meleeing its lit panel, rather
than a use prompt. Independent retail references agree on shooting the device
inside the chosen room: [Gameranx](https://gameranx.com/features/id/75553/article/destiny-rise-of-iron-the-complete-wrath-of-the-machine-raid-guide/),
[Destinypedia](https://www.destinypedia.com/Wrath_of_the_Machine#Splicer's_Den).
The source forcefield entity's damage component817a474c has base vitality50.
No generic interaction was added from a component name. Its damage→event→closed
device behavior still requires the actual source/native join.

The dispenser path is now preserved separately. All nine controller targets
use world template817eb36b. That entity includes event component817eb400;
one_shot12/schema808003bb/kind10 references entity817ebbfa at+32. It is an entity
reference, not an80800576 pattern. Access supplied the native kind10 registration
anchor2fc101→2fde80; this pass independently checked the registration, the
handler's entity-tag read at2fdf34, source-context call308ca0 and ordinary entity
constructor32dbf0. The actual source mode2 and absent alternate-placement
pointer select the direct2fe283 constructor path; other geometry paths reach
2febdf. All code addresses are RVAs.

The spawned entity contains carry817ec384 (2580/2719), carry-effect817ec385
(2089/209b) and contact component817ec387. Its actual carried child is817ec390;
the release-child reference isffffffff. That child contains effect definitions
817ec398/817ec399 with identifiers4d0ea064/244e6500 through the already qualified
2698 identifier interface. The source also carries a generic network component
with dynamic slot binding; no named F4 pickup allocation was identified here.

`roi_raid_vosik_dispenser_contract.py` reproduces this source/native chain in
`roi-raid-vosik-dispenser-source.json.gz` (SHA256
d96df3c59dec17860588aa0b451640d8aa986829b6ef46c1929d685804c19409).
Its five independent controls reject a changed spawn entity, creation branch,
carried child, carried effect identifier and duplicate dispenser. Python compilation and diff
review pass; no serving code or active gameplay build changed.

These source effects alone cannot identify a particular charge owner, source
lane/batch, throw or impact. Device endpoint polarity and source/native timing
also remain separate. No native charge pickup or safe-room closure is claimed.
