# Aksis serving reachability, 2026-12-02 UTC

The PS4 raid candidate now publishes the exact Servitor destination monitors
and can accept a current Servitor reaching an authored volume as a wipe
condition. This is verified offline through the serving path. Ordinary
containment and the final fight still have missing physical inputs and
server-owned phase decisions. The normal raid registration and the live trial
were left in their existing states.

## Input and phase audit

| Boundary | Owner | Current serving path |
| --- | --- | --- |
| Spawn and kill a Captain or Servitor | Authored actors, actual weapons and the current native simulator | Fixed F1/F2 spawn commands exist. The adapter can commit distinct live F2, owned ordinary C12 terminal and later F2 retirement. Native map9 actor routing and real terminals remain unobserved. |
| A surviving Servitor reaches a destination | Native AI and owned F27 volume feedback | Added the scoped bridge below. Native AI traversal and successful F27 delivery in the raid remain unobserved. |
| Captain drops, Guardian takes or releases cannon | Native damage responses, allocations and actual player carry | The installed cannon drops and local `80802864` ownership path exist. No allocation-bearing ordinary network observation is qualified in the adapter. The production `roi.pickup.created/taken/released` calls apply only to requested managed Siege parts. The JS `raid-native-release` side effect also only has a Siege projector receiver. |
| Match a charged terminal hit to the correct Servitor | Native shot, carried cannon instance and attributed damage/retirement | C12 preserves the actual current attacker and applied hit classification independently of the reporter. The live F2 terminal bridge supplies no weapon or pickup tuple to `cannonTerminal`. The matching cannon-instance/charge proof and its consumption path are absent. |
| Servitor death produces a charge and the player takes it | Native damage response, current allocation and direct carrier | The shared damage definition creates the native charge. Current named and effect telemetry supplies no exact autonomous allocation-to-player join. |
| Select 2/3/7 containment vents | Server round policy and exact authored F4/F22 pairs | The reducer accepts `roi.containment.targets`, but at this audit point production supplied no target-set decision. No player packet is needed to choose active slots. Genuine hits against published targets remain required. |
| Impact a vent or the boss, and retire the charge | Real throw, target-specific applied impact and original allocation lifetime | No production `roi.containment.node` or `roi.charge.impact` emitter exists at this audit point. Existing reducers expect the item in `held` when the impact arrives. Real release and flight need retained identity through impact, including physically consumed mismatches that earn no progress. |
| Shoot the containment chest | Actual damage and scoped F4 bound death | An existing projector enables `c51f1499:4:1` only after containment clear. Real bound live then dead in that generation can enter `guard-boss`. The input is wired and offline tested. |
| Teleport the boss and begin critical density | Server timing/phase policy with authored native gates and routing | Exact gate projectors exist. At this audit point production supplied no `roi.aksis.teleport` or `roi.aksis.density` producer. The existing elapsed scheduler only handles deadlines already set. A native back use still needs actual empowerment, a settled boss target and the current interaction. |
| Empowerment, stun and pillar safety | Server assignment; ordinary held use and physical presence | Publication/ownership, actual C12:1932 back use and exact personal F28 pillar ingress are wired and offline tested. Authentic native acceptance remains pending, and the normal phase decisions and impacts are upstream prerequisites. |
| Damage, final stand and final retirement | Real attack and native current-health/terminal observations | The adapter publishes true decreasing F2 body fractions, then requires C12 and retired zero. On 4-bit positive fractions, only code 1 is at or below the configured 5% final-stand threshold. A lethal change from code 2 or higher can skip that state. Confirm native transition protection or a source-backed threshold handoff before assuming ordinary lethal damage can always conclude the encounter. |
| Award, Results and return | Durable server command delivery and normal client view | The final test proves one `strike.quest.credit`, `activity.complete` and `activity.results` are queued. The raid candidate leaves `Completes` false, so shared completion rejects the award. The adapter also lacks `results.present`. Normal durable award, qualified inventory rewards, Results and return require separate serving integration. |

This audit uses the shared [raid reducer](../../v2/internal/game/scripts/roi_raid.js),
[input router](../../v2/internal/bap/roi_raid_input.go),
[Aksis actor ingress](../../v2/internal/bap/roi_raid_aksis_input.go),
[projection](../../v2/internal/bap/roi_raid_contract.go),
[terminal command test](../../v2/internal/bap/roi_raid_aksis_terminal_test.go),
and [completion policy](../../v2/internal/bap/mission_completion.go). The
server-owned target and timing policies are independent of the evidence
needed for player actions or physical impact.

## Exact Servitor destination feedback

The nine `3b251237` F27 definitions at `178–180`, `184–186` and `190–192`
own fixed destination F58 volumes `249–251`, `262–264` and `275–277`
respectively. The typed config and raw `root+0x68` volume references agree.
Each prefab repeats three disjoint left/mid/right geometries. The associated
global F33 filters are `181–183`, `187–189` and `193–195`. The complete
scoped controller-config audit found no explicit extra references to these
filters. The F27 schema is `8080077e` with signed count and revision echo.
The native getter counts members of its fixed volume that pass the
published filter. A count is useful for a particular actor only when the
filter selects that exact current unit. [Installed source and code](roi-raid-aksis-servitor-source.json.gz) ·
[F27 consumer and wire layout](roi-raid-monitor-consumer.json)

The unit filter is the installed `8080091d` operation. The class registration
`01927960`, GOT `0191a630`, GUID `1a36fa57`, and initializer `001258d0` select
callback `00126240`. It resolves the exact authority reference through
`00109760`, takes the current AI handle from `001bd450` at `+0x218`, and
resolves the unit through `00137c00` at `+0x3c`. Unresolved handles add nothing.
The include operation adds only that unit to the filter set. This is separate
from adding any player, accepting a raw count for the lane, or picking an
unrelated Servitor of the same element.

The normal actor population command now publishes each affected lane's three
query pairs in the same frozen plan as its exact F2 restart. The ingress
requires one match, the whole written plan, the expected echo and a newer
committed record, current encounter, source load/connection/admission, the
same published actor generation and both global and map simulator ownership.
The central F2 batch still consumes original records once. Actor retirement
is handled before F27. A zero, old, ambiguous, foreign or retired observation
cannot wipe the party. A wipe retires the associated filters, and a refill
creates a new challenge for the restarted generation. This bridge only
supplies `roi.servitor.arrived`. It does not force AI to walk or supply credit
for a kill, carry, damage or encounter result.

The F27 query's retained scope intentionally rejects the old source receipt
on a replacement connection. Same-generation query refresh after simulator
handoff is still open. A fresh population wave provides a new binding. The
unmodified client has not run this ingress and the package data do not prove
that the reconstructed AI route enters a destination on its own.

## Cannon and applied-hit findings

The nine cannon-name F27 controllers have the same geometry, even though
three authored F58 indices are used. Their shared z interval is about
`−322.91..−271.91`, distinct from the Servitor destination volumes.
These F27 getters expose counts and echo only. Ground cannon identity
and the Guardian carrying it require separate evidence. A generic cannon
carry effect also cannot identify Arc, Solar or Void. The current source
shows all three carry components (`8179e5e0`, `8179e5e2`, `8179e5e4`) use
the same `80802719` runtime and held child `817a9ba7`. The middle definition
pointer `+0x4a0` is absent in all three. [Independent carry closure](roi-raid-aksis-carry-source-v4.json.gz)

An additional negative applies to the charge probe. The common cannon
release-side source entity `8179e804` contains `808028b6` component `8179e8ca`.
Its pattern at definition `+0x68` is `8179ea72` (SHA-256
`a43bab5bf13c2ce4ba8c1f583481c8b9c0c9c2c51c9d8b60d0d7ae5709a601d7`).
That pattern's one `80802388` action at `0x48` references `817a9bb0`.
The child contains effect `817a9bb2` (SHA-256
`24544a2099642e48da4e6545f7109bfbd2fa70887124aed03ccbab8478131061`).
Its actual `80802698` definition `+0x28c` stores `4d0ea064`, the same
identifier as one of the two SIVA held effects. A positive `4d0ea064`
alone is therefore unsafe evidence for a SIVA charge in the Aksis arena.
Foundry's scoped marker path is unchanged. Holding or releasing a cannon
also cannot be inferred from marker presence without real owner context.
The exact ground `EntityRef` from local `80802864`, the carrier relation and
actual projectile/target proof remain independent. [Local ownership lifecycle](roi-raid-charge-lifecycle.md)

The Arc and Void cannon drop entities share `808028b6` component `817a9baa`.
Its direct `+0x68` reference is empty. Its periodic list includes pattern `817a9bab` with source
conditions `rounds_loaded == 0` and `detonator_tether == 0`. That is an
authored conditional cannon path. It was not promoted to a wire receipt or
to a charge-duration claim.

An independent native classification join further qualifies C12's stored
numeric `context40`. `005112f0` reads applied hit byte `+0x26`. In the
damage-scale selector, `00515812` calls that getter and `00515821` passes the
result as the damage-type enum to `004f4cf0`. The C12 producer calls that
same getter at `005354ba` and copies its AL into context `+0x2c0` at
`005354bf`, from which the existing publisher emits incident `+0x40`.
This is the applied damage-type enum, independently of the compact labels.
The source cannon impulse types are Solar 1, Arc 2 and Void 3. The three
cannons share the same compact labels. Shot charging, physical weapon identity,
and Guardian ownership need separate proof. The adapter preserves the existing
numeric receipt and requires that additional proof to set `cannonTerminal`.
[Prior projectile evidence](roi-raid-aksis-projectile-source-v5.json.gz) ·
[Damage rule consumer](roi-raid-aksis-projectile-source-v4.json.gz)

## Validation

The installed monitor artifacts were regenerated on the private epyc2
analysis host. The exact 56578 normalized executable and actual package
closures supplied the schema and code checks. Seven source controls rejected
wrong monitor index, map and volume, wrong cannon volume, wrong filter index
and domain, and another explicit filter consumer. The normal Go tests exercise
the real writer, exact artifact pair mapping, decoded C06, actor observation,
wrong join/filter/generation, duplicate sequence, empty/multiple counts,
missed publication, frozen retry and wipe withdrawal. No client operation
or real native Aksis progression was performed for this audit.

To regenerate the query artifact, use `trigger_volumes.py` to export the
12 F58 bindings listed above, including cannon `210/223/235`, then pass the
scoped Aksis controller report, exact image, extracted config directory,
volume report and F27 consumer proof to
`tools/ps4/roi_raid_aksis_servitor_contract.py`. The optional `--validation`
emits the mutation-control outcomes for each checked installed source.

## 2026-12-02 UTC — Normal completion, fragment award and Results

Normal activity `260765522` is installed Director node 380. Its installed
public activity definition names the completion flag `3546642005` and the
descriptive Raid Set Gear reward `1772473720` with value 0. The ordered Orbis
character history source resolves the completion flag to slot 1363. The
completion transaction persists the earned value separately from legacy
history. Subsequent native profile publication projects exactly that flag.
[Installed activity order](../../v2/internal/investment/orbis56578_activities.txt) ·
[Installed history order](../../v2/internal/investment/orbis56578_history.txt)

The installed public SQL manifest SHA-256 is
`3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262`.
The exact JSON rows for the activity, fragment, and flag hash to
`c4adf28e98e62a7f73d83720745f537bc42e4a74eeb528a490de19019f5a1aff`,
`99d9a0c459af7676a631f98a7a9d29fd5a77f617b92608ff24920ef73751d0dd`, and
`dd860574283dfc2e7519d6170e644e8b989c81506ca804ca010aaf1adb0b5d8d`
respectively.

The installed manifest and 56578 item table identify **SIVA Key Fragments**
as `2206724918`, native compact index 6185, Materials bucket `3865314626`,
maximum stack 200 and reward source `4160622434` (Wrath of the Machine).
Bungie's November 2016 balance update defines three fragments for a first
Normal boss kill in a week, two for the second and one for the third.
Subsequent kills that week yield zero. Normal Aksis uses a character-scoped
award slot for each of those three quantities and the shared Tuesday
09:00 UTC reset. Its source-qualified, persisted `activity.complete` must
belong to the actual completed Normal encounter before any grant. The
transaction freezes the original timestamp and award, including a zero
payout. Subsequent publication or return cannot claim an additional tier.
[Installed item order](../../v2/internal/investment/orbis56578_items.txt) ·
[Bungie hotfix archive](https://destiny.bungie.org/patchnotes/54) ·
[Weekly claim implementation](../../v2/internal/db/roi_raid_completion.go)

Bungie documents the retail fragments as white engrams in the world. The
serving reconstruction awards the same material directly to the character's
stack and retains a durable overflow decision when the bucket is full.
Overflow uses the existing retry-on-inventory/login path. Physical fragment
drops and pickup, additional boss rewards, cache keys, keyed caches, random
gear, and other difficulty awards remain open. Metal and Flesh credit for
Aksis follows its separate owned quest step. [Bungie player-support report](https://www.bungie.net/7/en/News/article/45436/undefined) ·
[Quest credit policy](../../v2/internal/investment/roi_raid_quest.go)

Successful delivery runs the common post-completion countdown and scoreboard
flow. The authored final scene stays at phase index 9, hash `ecd98d98`,
map 9 for both F16 countdown (6) and Results (7) on Wrath registry
`24c67333`. The normal elapsed event emits one Results command and moves
the reducer to the shared postgame phase, so the usual Director-init return
path now applies. The 30-second countdown follows the shared private-server
policy. Native timing and the actual screen, Triangle Continue, and orbit
transition on Wrath still need a PS4 run. The same shared Results and Continue
flow already has a live Orbis control in the campaign.
[Wrath projector](../../v2/internal/bap/roi_raid_contract.go) ·
[Common countdown](../../v2/internal/bap/mission_completion.go) ·
[Normal Walls reference](roi-campaign.md#2026-12-02--actual-walls-completion-reward-receipt-and-orbit-return)

The ordinary final stand still needs a positive current F2 body fraction at
the reconstructed 5% threshold, within an active damage window. A first
zero is ambiguous. A current C12 terminal alone cannot complete the raid.
The subsequent same-generation retired zero must qualify within the final
stand. If the real observation jumps from positive code 2 or higher directly
to corroborated retirement, the old implementation strands the attempt with
a dead actor. The reducer now requests ordinary checkpoint retry for that
case and for another corroborated retirement outside the final stand. The
retail final stand is a distinct event, so the missing low-positive observation
cannot establish its completion. The installed Aksis registry names F24:116
`boss.ho_finale_trigger`, config `8179e2bf`, holder entity `8179e333`, and
effect component `8179e3cd`. Its installed classes and current evidence do
not yet establish a minimum-health gate, native center relocation, an alternate
authoritative final-stand marker, or the retail threshold/timer. The existing
ten-second window is reconstruction policy. [Installed Aksis closure](roi-raid-aksis-source.json.gz) ·
[Bungie interview with the first solo clear](https://www.bungie.net/7/en/News/article/45413)

The holder effect component's SHA-256 is
`81d4b7331c32c3084e7606db3fcdfdcda1d15ca23f1f09b4e21cc42350f51b80`.
Its `80802698` root is `0x258`. The same cross-build `808027b5` join used
for Siege's exact ten-second carry exhaustion resolves lifetime at
root `+0x2a0` and the expression arrays at `+0x318` and `+0x328`.
Those typed arrays contain `34003e00` with a single float4
`[-1, -1, -1, -1]`. The finale trigger's attached effect supplies no
positive duration for a raid timer. [Independent lifetime-field join](roi-raid-siege-source.json.gz)
