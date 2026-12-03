# December 1, 2026 — PS4 owned-player assist qualification

Work used the private `ps4` checkout and the authorized epyc2 lab, with heavy
analysis under `~/d1-ps4-lab/roi-assists`. Nothing was pushed. The access worker
leased the existing `roi-access` client/server to this worker for bounded
controller and process-memory operations. Platform offers, account access and
mission/quest state were not modified during the initial trial.

## Native identity and maximum vitality

The level-one Hunter was controllable in the opening playable Cosmodrome scene,
with an unarmed first-person view. The existing `player_position.py` fingerprints
matched the installed executable at its +0x400000 guest mapping. Native handle
resolution identified body `65fac421`, object owner `2ffb81d3`, and one live owned
damage component: definition `80a6a128`, definition view `a28`, schema `80aac4e7`,
component handle `7dfac42c`. The same native accessor pool resolves both handles;
checking the handle in the resolved component rejects templates and stale copies.

PS3 resource IDs cannot be copied: PS4 `80aabd40` is now an unrelated resource.
Extracting the installed neutral globals' 107 class definitions instead found
`80aac4e6`, named `object_bs.damage.damage_component.c_damage_component_instance`,
and definition class `80aac4e7`. Its independent property metadata identifies
`component_handle` at `24`, `sobject_handle` at `2c`, `stat_collection` at `30`,
`damage_meter_instances` at `318`, and four native scalar/meter arrays. The current
component has 65/65 at `30/34` and 85/85 at `c0/c4`, consistent with the independently
understood PS3 maximum-vitality stat groups. Their PS4 damage/HUD consequences
still need observation; plausible numbers alone are not that proof.

`vitality_assist.py` scaled only those four maximum-stat floats by 100 for two
seconds. Exact readback was 6500/6500/8500/8500, then automatic restoration
verified 65/65/85/85 on the original process, body, owner and component handle.
An ordinary bounded `d` controller input afterwards moved the player from
approximately `(378.159,-957.452,10.018)` to `(378.285,-957.332,10.044)`. This
establishes the bounded write/restore boundary and continued input response.
There was no damage trial, health HUD comparison, invincibility demonstration,
kill, activity completion or quest credit in this test.

Numeric/source evidence: [summary](roi-assists-vitality.json) and the small
[write journal](roi-assists-vitality.jsonl). The private screenshots, extracted
classes and raw read-only inspection data remain on the lab host. Both helper
processes exited, all keys were released, and the lease returned to the access
worker. The server/client remained running under that owner's control.

## Super boundary and checks

The unarmed opening Hunter had 98 current owned components and no match for the
PS3 Striker reference schema `80802afe`. This is not a PS4 superclass mapping or
proof that an unlocked Hunter lacks super. The initial `super_assist.py` is
read-only; `--fill` fails before opening memory. It must remain gated until the
PS4 charging field, published readiness and a real cast/recharge/reactivation
are established on a qualified unlocked player. No progression was fabricated
in the initial test.

Seven safety regressions passed: baseline restoration and durable prewrite
receipts; partial-write restoration without retry; respawn refusing further
writes; wrong array schema refusal; already modified baseline refusal;
nonfinite/unbounded request refusal; and reused component-generation refusal.
Run command: `python3 -B -m unittest discover -s tools/ps4 -p test_assists.py -v`.

The concrete lesson from the October 10 retrospective applies here: schema and
runtime namespaces differ across builds, exact ownership precedes plausible
float interpretation, write/readback is narrower than gameplay effects, and an
unarmed level-one fixture cannot qualify a super refill. Native verification
must preserve those separate boundaries.

## Higher-level Hunter fixture and missing publication

The coordinator subsequently authorized a disposable higher-level Hunter fixture
on the same base-game identity, leaving platform offers untouched. With the old
client/server stopped, SQLite backup copied the trial DB to the separate
`authenticated-state/roi-assist-super/game.sqlite`. The original DB was retained.
The fixture initialized 148,000 character XP for level 20 and 10,000 XP in each
owned Gunslinger counter, then invoked the existing `UpgradeItemTalent` API for
nodes 1 (grenade), 0 (jump), and 20 (Golden Gun), in prerequisite order. The
[fixture receipt](roi-assists-fixture.json) records the actual acquired node and
ability triples. This is prepared starting progression, not earned gameplay.
Native character history stayed byte-identical; account/offer/history tables
were unchanged; ordinary reconciliation offered the Path quest with zero credit.

A fresh profile rendered the Hunter at level 20 and selected it through normal
controller input. The ordinary prologue and opening cinematics ran; the existing
feedback script skipped in-world cinematics using only bounded Circle inputs and
observed their actual incident reports. Body `17fac442` appeared at the authored
spawn and moved through controller input. The client displayed **Maximum Trial
level reached! To unlock higher levels and rewards, please purchase Destiny!**
above its Collection offer screen. Dismissing that UI restored control. This is
a native observation, not proof of a particular entitlement check or a license
claim. No offer, account entitlement, retail check or SKU validation was changed.

Two independent serializer omissions explain why the prepared DB alone cannot
qualify a refill. The Orbis account wrapper omitted all optional fields after 5,
including native field 14 (offers); the catalog worker is investigating legitimate
base offer publication. Separately, `orbisRuntimeItemBody` deliberately omitted
field 5 (talents) because native grid/progression selectors were unqualified.
The prepared node purchases therefore did not reach the client. The initial
level-20 world had no new owned component *types* and no super HUD.

## Native subclass source equivalence

`talent_index.py` now joins the installed `80a5e227/808018c2` grid registry and
`80a5ffc4/80801779` XP registry to extracted grids and the independent legacy raw
fixtures in `v2/internal/investment/testdata/talent_activation_sources.json`.
All six base subclass grids passed: node hash/set order, variable and step count,
property/ability-slot/pattern/passive bindings, explicit prerequisite counts,
node flags, condition/material counts, required node set/rank, alternate flag,
progression public identity, and every XP threshold. Gunslinger selects native
grid 131/progression 107. The complete exact six-row mapping and source hashes
are [retained here](roi-assists-talents.json).

Four [negative controls](roi-assists-talent-controls.json) modified the actual
extracted Gunslinger node identity, ability slot, XP threshold or progression
selector in memory. Each was rejected for its specific mismatch. No modified
package was served. This qualifies only the six base subclasses; gear and Rise
of Iron talent grids are outside this result. The catalog worker owns the shared
serializer and will publish persisted talents only for the qualified sources.

## Published talents and ordinary controls

The catalog worker's dated binary
`d1-v2-server-20261201-native-investment`, SHA-256
`ea80de5b65c211f085619859b8f347c369655ce12045fbb1fae36c5dc1a9301b`,
ran with the same prepared DB in the fresh `roi-assist-ready` profile. The actual
character menu showed level 20. The Gunslinger editor displayed the acquired
[Golden Gun and L1+R1 binding](roi-assists-golden-gun.png), establishing that the
qualified native field-5 publication reached the client. The native
[trial-cap notice](roi-assists-trial-cap.png) remained. Its unchanged account
had no new trusted full-purchase offer added; absence and false ownership are
not interchangeable facts.

Ordinary L1+R1 input in the unarmed opening produced no visible Golden Gun cast,
no bottom-left super HUD and no new owned component type. This does not qualify
charging/spending or a refill. A normal Nav Mode showed Triangle Leave Game;
both a bounded hold and short press left it in-world. Ordinary exploration toward
Enter the Wall then fell into a ravine and ended in Guardian Down/Misadventure.
The read-only player guard refused because the local player had no live body.
No vitality or super helper was active, no memory write followed that refusal,
and no mission sensor or completion flag was edited.

Each new Wayland `wtype` invocation needed a leading delay (700 ms worked)
before its first key. Without it, short first horizontal inputs sometimes did
nothing while the second key worked. This was an input-delivery timing issue,
not proof of a stuck player or incorrect mapping.

The coordinator next authorized a separately labelled returning-character
fixture for Director comparison. [The first copy](roi-assists-returning-fixture.json)
raised XP coherently to level 40 and changed only the routing metadata
`guardian_intro=false`/`first_run_cinematics_played=true`; offers, quests and native
history stayed equal. Those metadata flags alone did not stop the native
first-mission request. The server refused it with `guardian mission not admitted`,
and the client showed honeydew. A later [returning-history fixture](roi-assists-returning-history-fixture.json)
uses the existing tower-solo-gold sandbox history baseline, on another disposable
copy. That history is prepared test state, not earned campaign or quest evidence.
Account, offer and quest rows remain unchanged. This isolates the native
first-run history boundary without granting any platform access.

## Actual Director gate and base control

The returning-history fixture reached stable orbit and opened the ordinary
solar-system Director. On Earth, hovering the actual Felwinter Peak node showed
**KING OF THE MOUNTAIN**, red **Requires Rise of Iron**, Level 42 Story,
Recommended Light 280 and Impossible. Cross selected its More Info action and
opened the Collection Purchase/Enter Code UI. The client remained `setup:orbit`;
there was no activity launch or gameplay admission. The lossless
[tooltip crop](roi-assists-king-blocked.png) removes unrelated UI and account
information; [source/crop hashes and coordinates](roi-assists-king-blocked.json)
record its provenance. No UI text was generated or changed.

As a control, ordinary Tower selection returned to orbit with a green Launch
button. Cross started the native countdown and the authenticated activity
connection passed matchmaking/private host setup. The client assigned region
`PRV24.24`, hash `1ad5e415`, its slice-switch task, then logged **Timeout entering
the prologue-filler (given 900 ticks)**. It stayed at
`activity:initial_slice_set_loading`, with a black frame and no live player body.
That separates a native expansion-access UI gate from a later base-game world
admission failure. It is not a Tower gameplay pass. Bulk evidence remains in
private `runs/roi-assist-returned` and its corresponding server trace directory.

The coordinator requested a combat-patrol comparison next. A new disposable
copy received one clearly labelled [Khvostov fixture grant](roi-assists-weapon-fixture.json)
through the ordinary `Store.GrantItem` path, equipped in the primary bucket with
source creation 1/required 1/quality 0. No mission-pickup handler was invoked.
Account, offer, account-history and quest rows compared equal before/after;
this weapon is prepared test equipment, not an earned pickup.

## Patrol fault and controlled appearance variation

Normal Cosmodrome patrol selection (Level 4/Easy) was accepted and launched. It
passed activity host setup and assigned public region `PUB56.56`, hash `6aa103db`,
its slice-switch task. The client then exited 133, not OOM, with **Unhandled
access violation at code address 0x141eb6b: Read from address 0x18**. There was no
qualified live combat body or super spend. This differs from the earlier Tower
black frame. The compact [boundary record](roi-assists-native-boundaries.json)
keeps those observations separate.

A single controlled variation added only an [owned default ship fixture](roi-assists-ship-fixture.json)
through `Store.GrantItem`, retaining the same XP/talents/weapon/history/offers.
Orbit still rendered no ship. The patrol reached the same public region and
same null fault. A bounded hardware execution breakpoint confirmed that the
first argument to the faulting routine was null; no guest text patch, replacement
descriptor or crash mask was used. The instrumented process exited 139 after
continuing the ordinary failure. Static callers resolve a typed native resource
and pass its optional relative field at +0x48 into that routine. The exact failed
resource identity is not yet qualified; this is not evidence of a Vulkan fault
or proof that a ship visual caused it.

The access worker independently checked the actual installed Tower source:
`city_tower_default1`, scenario `80c7a005`, map 3/state 0, entry `80c7a023`, state
`174dce22`, resource list `80c7a0f8`, is the genuine `PRV24.24` insertion. See
[the independent Tower contract](tower-admission-contract.json). The old Tower
trace had C03 and heartbeat/loading reports but no C06 sensor batches or player
Ready/Started, so no social-player readiness acceptance is claimed.

A later trace check found that those older controls had received the root
scenario symbol in their activity-player event rather than the installed native
scenario name. They therefore do not test the catalog worker's corrected event.
A different omission also matters for super: Orbis `writeVisibleBuild` omitted
build field 4, while the legacy world projection fills `80805513` with gameplay
ability selectors. Acquired item talents in the menu alone did not supply those
world selectors. The six-grid equivalence already qualifies their underlying
ability-pattern bytes; the shared serializer owner is validating publication.

The coordinator authorized one final fresh-intro ground-route attempt with
owned fixture weapon/talents. The existing first-weapon route shares the exact
PS4 outside coordinates: `337.56,-914.31,2.35` then `322.66,-902.75,1.59`.
The failed earlier shortcut at x364 was on the wrong side of that established
route. The new [ground fixture](roi-assists-ground-fixture.json) retains the
original intro history and uses ordinary controls, not memory position writes.

## 2026-12-01 native Golden Gun qualification

The catalog worker's `native-abilities` build, SHA-256
`9b94b1484ca62002b2ce09ff7944581c919436f5cb813d6c9f1b409fc555eb7b`,
publishes the six qualified equipped subclass ability selectors into native
world field 4. With the same acquired Golden Gun node and fresh intro fixture,
the client now showed **Super Charged** and ordinary L1+R1 actually equipped
Golden Gun. This resolves the prior world-selector omission; the acquired item
tooltip by itself had not qualified a cast.

On the same live body `45fac421`, the owned Golden Gun component is definition
`80a6a0ab`, view `1450`, schema `808023e7`. Read-only samples observed energy at
`+1fc` drain during the cast, then naturally recharge through 0.05454, 0.13039,
0.58103, 0.77944, 0.92403 to 1.0. The published value at `+bec` followed it;
native full publication was 1.000056 and used charges at `+1f8` changed from one
to zero. After that natural recharge, ordinary L1+R1 reactivated Golden Gun and
ordinary R2 changed the visible loaded count from three to two. The compact
[natural cast/fire comparison](roi-assists-super-natural.png) retains those
native pixels. [Crop/source hashes](roi-assists-super-images.json) record the
separate weapon and HUD crops; no game pixels were generated or changed.

A read-only hardware watchpoint on the owned energy field stopped immediately
after native instruction `9b2604` stored `+1fc`. Offline native disassembly
independently identifies its clamp/charge-count transition, the `9b23f0` getter
of `+bec`, and the `9b293c` publication store. The helper checks those exact
instruction bytes in addition to process/body/component ownership. The
[source hashes and numeric evidence](roi-assists-super-evidence.json) describe
the supported Golden Gun mapping; this does not qualify another class.

Two single-float refill trials were performed. The
[first journal](roi-assists-super-initial.jsonl) records 0.458136 to 0.9999, then
native energy 1.0/publication 1.00000095/one available charge. Ordinary L1+R1 and
R2 then produced a second [three-to-two comparison](roi-assists-super-refilled.png).
The final helper also requires three increasing native recharge samples before
its one write, because this field drains during an active Golden Gun. Its
[phase-guarded journal](roi-assists-super.jsonl) passed, and an immediate
[live active-cast retry](roi-assists-super-active-refusal.jsonl) exited 1 with
`active or stalled cast refused`, before any planned or actual write. There is
no maintained refill process. Energy is consumed normally and is not restored.

All 13 safety regressions pass, including active drain/stall refusal, changed
native code/counters, reused handles, body replacement, uncertain write handling,
bounded vitality restoration and existing-receipt refusal. The current usage is
in [assist-usage.md](../../tools/ps4/assist-usage.md). Older JSON trial summaries
with `writes_enabled=false` describe the earlier unqualified runs; the new
super evidence is the later qualification record.

The ground route reached the first metal stairs near `329.45,-835.86,1.92`
using ordinary walking, a bounded jump over a car and read-only position checks.
Near the doorway the frame became almost entirely black; a step at
`332.93,-821.18` descended to the lower floor instead of the source route's
`328.60,-821.99,3.81` doorway. Ordinary backtracking kept the same body live but
did not establish the upper passage. No memory movement, mission weapon pickup,
enemy kill or objective completion was claimed. The ground trial and its server
were stopped after super validation. No reachable enemy damaged the player, so
vitality remains qualified only for limit readback/restoration, not invulnerability.

The acquired-talent and trial-cap screenshots were also reduced to lossless
crops; their [full-source/crop hashes](roi-assists-ui-crops.json) preserve
provenance. The King tooltip crop is unchanged.

## 2026-12-01 corrected scenario Tower control

One fresh profile, `roi-assist-scenario`, used an unchanged SQLite backup of the
returning-character sandbox and the same `native-abilities` server binary.
[The copy receipt](roi-assists-scenario-fixture.json) records that provenance;
account offers and genuine platform data were not edited. Normal Director Tower
selection produced its launch countdown and entered activity host setup.

The actual S09/S12 at frame 155 contained native incident 3092, which the
name-hash index map joins to legacy incident 2426. Its 58-byte/463-bit typed
activity-player payload carried activity `3743955707` and corrected scenario
hash **545aec79**, the installed `city_tower_default1` symbol. This confirms
that the new event reached the native client; it is not a source-only claim.
The previous root-name hash was `59ad083e`.

Despite that correction, the client assigned `PRV24.24` / `1ad5e415`, assigned
its slice-set-switch task, and again logged **Timeout entering the
prologue-filler (given 900 ticks)**. The last real native state remained
**activity:initial_slice_set_loading**. The owned-player guard reported
`the local player has no live body`; there were no C06 sensor batches or native
world Ready/Started. [The compact decoded result](roi-assists-scenario-result.json)
retains public event fields, traffic counts and source hashes without service
tokens. The failed base control remains distinct from the Director's explicit
Rise of Iron gate and from the successful intro Golden Gun experiment.

Both owned client/server pairs for the final ground and scenario trials are
stopped. No assist or debugger remains active. The shared platform/catalog
adapter was not changed or stopped. Native Tower world admission, actual mission
weapon pickup and damage resistance remain unverified.
# 2026-12-01 addendum: equipped King Hunter vitality lifetimes

The later Store-equipped level40/Light300 Hunter retained the same qualified
native vitality maxima **65/65/85/85**. In the owned `roi-king-copy64` King trial,
a 100x, 180-second invocation completed and verified exact baseline restoration.
A separate 300-second invocation stopped when the local body died during
ordinary traversal. Its journal recorded `restore_refused` at the no-live-body
guard; it did not follow the replacement. Read-only discovery on the new body
returned fresh **65/65/85/85**. The helper was not running when that client and
server stopped cleanly.

The [King travel receipt](roi-king-gondola-travel.json) preserves journal hashes,
body lifetime boundaries and limitations. These checks qualify readback,
restoration and replacement refusal on the equipped Hunter. They do not prove
invulnerability, damage resistance, an outgoing hit or a kill. The new usage
wording in `tools/ps4/assist-usage.md` reflects the additionally observed baseline.

## 2026-12-01 addendum: upper King combat and controlled restoration

`roi-king-upper2` reached actual rendered, attacking Stealth Vandals, then lost
the owned body. The vitality helper stopped and refused dead-lifetime
restoration. A server checkpoint error independently prevented the ensuing
restart. The death cause was not sufficiently observed to distinguish ordinary
damage from knockback/fall; max-stat scaling remains unverified as protection.
The [contact/wipe receipt](roi-king-upper-contact-wipe.json) preserves its exact
body, journal and original screenshot hashes.

In the fresh `roi-king-upper3` comparison, the equipped Hunter's owned Golden
Gun naturally charged, and one guarded refill produced native readiness and
the actual **SUPER CHARGED** HUD message. No cast or enemy kill was tested.
A private snapshot restoration edge kept the mission phase pending despite a
responsive body. Before stopping, an owned SIGINT let the vitality helper's
normal `finally` path restore the same component; a separate read verified
65/65/85/85. The [native playthrough log](roi-king-native-playthrough.md)
retains the exact journals and the separate mission-state boundary.

## 2026-12-02 · Sunbreaker and ordinary weapon ammunition

The solo raid operator retained the controller on epyc2 in
`roi-raid-titan-solo-rev125-full-native`. The inspected 56578 Titan kept
PID 2905025, start ticks 47950656, body `3afaca95` and Hammer component
`49facb11` across both casts. The equivalent installed Sunbreaker grid
selects slot 1, pattern 14 for Hammer of Sol. Live discovery matched the
exact installed component definition `80a7e2ac`, view `0x15d0` and
schema `808023e7`. The extracted definition SHA-256 is
`a52b165278279c9887fbcb27ff2e67c00fe82c580a54bb9c310fd17b0e7cbbd4`.
The verified native charge and publication instructions match the
Golden Gun fingerprints. [Installed Sunbreaker progression and selectors](roi-raid-titan-preflight.md)

The initially full Hammer had charge 1.0 and one available charge.
The operator's ordinary L1+R1 at Unix 1796246024.013 visibly equipped the
Hammer. The same component reported charge 0.998413 and one used charge at
1796246024.086. After ordinary R2 throws and cast expiration, charge reached
0.0 and then naturally recharged. The passive receipt recorded a briefly
negative published fraction at expiration, followed by positive rising
charge and publication. The refill helper requires finite, nonnegative
samples and refuses an active or stalled cast.

The authorized one-shot refill required three increasing native samples
with zero charges available. The journal planned one write to the exact
owned component's `+0x1fc` charge float at 1796246118.641. It changed
0.122109 to 0.999900. A native tick released the used charge and published
1.000001, with charge 1.0 and one available, by 1796246118.744. The helper
exited. Ordinary L1+R1 at 1796246148.455 consumed readiness again, and
subsequent R2 showed a Hammer throw and visible fiery impact. The passive
readback saw 0.996825 and zero charges available at 1796246148.532. This
qualifies same-lifetime rechargeable Hammer of Sol and its post-refill
reactivation on this Titan.

The read-only ammunition comparison resolved the same Guardian's installed
weapon selector `80a759e9/0x418/808024b2`. The equipped owner handles begin
at selector `+0x1f4`, at a 12-byte stride. Each weapon object row links
through `+0xa8` to its `808020ce` component and through that component's
`+0x60` to the weapon state. The two states matched source definitions
`80a6a08f/0x3240` and `80a6a0d6/0x3070` of class `80aaba30`.
The installed dynamic class names a magazine field with schema `80802135`.
The live magazine offset is `+0x2250` for both exact weapon states, verified
by owner, schema, signed parent offset, and the self-handle/offset pair.
Native getters `0x707470` and `0x707320` return reserve and loaded rounds
from magazine `+0x240` and `+0x244`.

| Ordinary control | Reserve before → after | Loaded before → after |
| --- | --- | --- |
| Primary shots | 34 → 34 | 16 → 8 |
| Primary reload | 34 → 26 | 8 → 16 |
| Special reload | 4 → 0 | 0 → 4 |
| Two observed special shots | 0 → 0 | 4 → 2 |

The special reload settled at Unix 1796246298.308. The observer saw the two
subsequent loaded decrements at 1796246301.950 and 1796246303.326. Both
reserves later increased in one sample, primary 26 → 130 and special
0 → 4, while loaded counts held. All ammo observation was read-only.
Native reserve setter `0x708000` writes `+0x240` and also performs
weapon notifications and HUD reserve bookkeeping. Ammo replenishment
continued through ordinary gameplay.

The helpers exited and the operator retained the live raid. The original
private journals have these SHA-256 values.

| Receipt | SHA-256 |
| --- | --- |
| Natural Hammer cast and recharge | `df8b2b881ed07c1be1068c3690b01a570a94719ee701fdf81f863471187ca21b` |
| Single refill | `6cee9ef843f127bf301dfc81d2cd3cbab314daa2dc212eed9748b90ad1d53333` |
| Passive post-refill cast | `1ed6e2867393e8c31de5fc5ec80e23d81df306f69a9f45059b9de4a57621da48` |
| Visible post-refill impact, `coord-hammer-cast-c2-3.png` | `6080b3b0b9f3ae4552c2cc41940513d05b34e2495e32dc00849d5ce047f88077` |
| Primary and special ammunition samples | `6cf45118d0cd5b2f5d63f9a362c59e71f759d18b2879a2af218826506d729e31` |

Fourteen assist regressions passed on epyc2. The current command and
expected-body option are in [assist usage](../../tools/ps4/assist-usage.md).
