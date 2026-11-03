# Database character roster

## September 15 state ownership update

The September 15 audit additionally projects DB Light into cached stat ID 0,
DB/package-ranked fractional level, and stored Grimoire. Stat ID 2 is not proven
to mean Light and is no longer assigned Light. Fixture key replacement precedes
DB roster synthesis so selecting a newly created character cannot alias its
sibling's membership key. Change Character now sends native P0/P2/P4 cache
invalidation while retaining DB ownership. See [state audit](server-state-audit.md).

V2 generated response `0x00ce` is synthesized from the database on every
request, including Guardian intro, empty accounts, post-create refreshes,
Warlock selection and destination-specific flows. Captured roster fixtures
remain protocol test references; production roster dispatch does not load them.

The response is `status:u16`, `token:u16`, discriminator `3:5bits`, embedded
resource byte length `u16`, then that many unaligned resource bytes and three
zero padding bits. The hardware two-character response is 4177 bytes with a
4170-byte resource; the older 2149-byte response holds a 2142-byte resource.

The later type-4 account snapshot also projects membership into the selector.
Its `b5df2907` child wraps `808018c7`; field 1 repeats the same counted key
vector. Every outgoing account resource update now rewrites that vector from
the DB, preserving its unrelated tail. Replacing only `0x00ce` lets this later
snapshot restore captured membership and hide newly created characters.

`AccountInvestmentState.Unknown60` (historical JSON `CharacterCapacity`)
publishes an unsigned32 `808018c7.2` at native offset `+0x60`. The old capacity
label had no qualified native limit reader. Its literal 3 producer is independent of
the DB creation-limit constant 3. A fresh-client 2/3/2 trial with the same two
membership keys changed only that account-body leaf; the full roster resources
were identical. All three clients still showed **Create New Guardian** and
opened **Choose Your Class**. No creation was finished. The field's native
visible meaning remains unresolved; this is not proof of an ignored field or
hard-coded cap. See the [scoped capacity receipt](../progress_logs/2026-10-26-visual-semantics/identity/capacity-roster/receipt.json).

The resource has one type-3 account parent, flag 1:

- `a2ac2c74`, schema `80801951`: account key, explicit four-bit character count,
  up to ten character keys, then two fixed account-counter arrays. An empty
  account has zero keys and no character children, not a captured create card.
- `7d473c17`, schema `80801954`: one card per stored character. The row/header
  keys agree. Nested `808017fc` encodes race, gender, class as biased bytes.
  Class codes are Titan 0, Hunter 1, Warlock 2, also used by creation. Nested `80801855` contains level/progression fields and a cached stat array.
  Field 12 (`80804703`, sixteen `808017e3` pairs) initializes slot 0 with
  stat ID 0 and DB Light; the other fifteen pairs use ID -1 and value 0.
  The `80801954.0` field is the character key, not the race enum.

`PlayerSensorState.LevelMetric` (`80802619.1`, full state `+0x34`) keeps
the historical JSON key `Level`. Its qualified sensed producer copies the
upstream world scalar through player `+0x151c`; native sensed 53.5 at displayed
level 40 and Light 335 differs from the ordinary level. The owned checkpoint
and Guardian producers now use the same level/Light calculation as World
metadata, supported by [two exact retail authority joins](../progress_logs/2026-10-26-visual-semantics/identity/levelmetric-recipient060/producer-correction-result007.json).
`LevelMetric` describes this source relationship; it is not a recovered native
symbol. Two retained native client reports explicitly carry 53.5 and 40.0,
matching their preceding World values; this qualifies the
[sensed metric feedback role](../progress_logs/2026-10-26-visual-semantics/identity/levelmetric-native-feedback116-proposal.json).
The reports come from different equipment contexts, 351 and 656 seconds after
the respective publications. Received-authority visual and combat effects
remain unqualified; the [source naming correction](../progress_logs/2026-10-26-visual-semantics/identity/player-level-metric-name035-result.json)
and the separate authority-use gap are preserved.

The fractional character-level scalar at `80801855.1` (`+0x4`) equals
`float32(integer level + normalized display fraction)` in all 12 selected
complete retail World records, matching the current stored and mission writers.
These are character-level units, not raw accumulated XP. The separate
`80801923.0` progress-bar witness does not establish a visible consumer for this
build float. A separate remote Inspect path does read the received build `+0x4`:
type1/class1 profile `+0xb64` is floored and used as the level axis of the
Intellect, Discipline and Strength maximum-stat curves. Their installed maxima
are 100 at level 20 and 300 at level 40. The final row values undergo further
transformations; a visible stat-bar or tooltip contrast remains unverified.
Ordinary stored projections currently supply Light only in the aggregate stat
array, so nonzero totals for these three stats are a separate producer gap.
See the [composition contract](../progress_logs/2026-10-26-visual-semantics/identity/fractional-level-composition052.json)
and [received numeric consumer](../progress_logs/2026-10-26-visual-semantics/identity/fractional-received-consumer583-source.json).

An isolated own-roster control changed only the received stat 0 value from 1
to 42 and back to 1. Both yellow Light labels followed, while level 20,
effective rank, floating Light and all other card bytes stayed fixed. The
complete A2 response equals A. This qualifies that P3 roster consumer; the
writer uses a local scalar rather than an `investment.NativeStat.Value`
instance. The held `NativeStatLight = 0` name remains an association, without
general World, remote-player or DB-unit meaning. See the
[root review](../progress_logs/2026-10-26-visual-semantics/equipment/roster-light-stat0-root-independent-review001.json).

`BuildCharacterRoster` filters characters by the selected account, rejects
invalid/duplicate keys, and generates resource lengths and child counts.
The server uses the authenticated session's account-scoped store.
Missing/failed database access is an error, never a replay fallback. The
roster derives level directly from the owned character. The former
`roster-level-override` option has been removed.

Public Inspect subscriptions use a separate type1 namespace. Its native class1
row (`58c09878` / `808017a5`) is keyed by the selected character, with the
shared Build and Display schemas at fields7/8. The server projects identity,
stored appearance when present, derived build/display data and equipped item
keys/instances only. It does not forward another account's private type4 page.
Remote disclosure requires both exact sessions admitted and loaded in the same
Tower; queued writes recheck the source, selection and admission. Departure,
selection change and unsubscribe withdraw the complete page. The class0 link
now maps the admitted subscription parent key to the current selected-character
key: the native preview path requires class0+8 before its class1 lookup, while
the direct numeric-text path reads class1 separately. The link's unknown nested
field and profile auxiliary fields3/6 remain absent. The
[typed-link correction](../progress_logs/2026-10-26-visual-semantics/identity/public-profile-link-validation492.json)
passed the handler, privacy and lifetime checks. The
[paired follow-up](../progress_logs/2026-10-26-visual-semantics/identity/public-profile-actual495-result563.json)
rendered the remote character and qualified the keyed link/profile/item rows,
while remote equipment icons kept loading; the same runtime loaded self icons.
Native `008208b8` first selects a 32-byte reference in profile field4 before
looking up its item key in class3. The
[reference correction](../progress_logs/2026-10-26-visual-semantics/identity/public-profile-equipment-validation566.json)
supplies those twenty equipped-only kind/key rows in the same slot order as
field5; the unknown header and reference metadata remain absent. Its offline
checks pass. The later
[paired icon check](../progress_logs/2026-10-26-visual-semantics/identity/monitor047-inspect-support574.json)
rendered the foreign weapon, armor and Ghost icons, with the same runtime's
fresh self-menu control qualified separately in
[its provenance receipt](../progress_logs/2026-10-26-visual-semantics/identity/monitor047-self-provenance575.json).
The complete kind1 response and keyed native rows match; blue/magenta character
material artifacts remain unresolved. No tooltip or broader material pass is claimed.
Compact.Class and Account.DisplayName retain separate evidence scopes: the
profile has no name, and equal aligned names do not isolate the details row's
session-name preference from its DB fallback.

Creation saves the exact fixed 234-bit `8080181a` appearance in
`appearance_json.schema_8080181a_hex` (30 bytes, six zero padding bits), retaining
`payload_hex` as provenance. The serializer also reads older raw-create profiles.
The fields are `16,8,8,8,16,16,16,48,48,16,32,2` bits; the two 48-bit arrays
contain three s16 asset/palette selectors each, not established RGB triples.
Race/gender/class are separate, presence-tagged biased bytes in `808017fc`.
Hardware create frame363 and selected resource frame364 of `20260528-235221`
carry identical appearance bits at body offsets27 and94 respectively.

Roster cards emit stored appearance. Outgoing selected/gameplay resource
snapshots replace present identity and appearance fields from the selected
character after account-key projection. Sparse updates and other players' rows
are preserved. Seeds/imports without PS3 customization cannot supply a face to
the roster. The complete appearance survives DB and wire round trips. `0x00cd`
still has a separate capture-backed serializer.

### Selector equipment and preview initialization

`80801855.6` now contains twenty generated `8080183c` equipment records, using
only this character's equipped DB items. Each record carries the instance key,
raw item kind, weapon sandbox pattern index, gear art arrangement index, and
initial `80801069` metadata (`811c9dc5`, decoded zero). The two visual indices
come from the manifest's `equippingBlock`, joined to the active PS3 kind table;
class-specific arrangements take precedence over the generic arrangement.
They are not item kinds or public hashes. Full semantics of `80801069` remain
unresolved; its initial values are grounded in the hardware roster.

A fresh-roster control isolates the chest arrangement selector: 197 → 780 →
197 changes Scoutmail's plate to the authored Armamentarium chest art and
restores it, while the owned Scoutmail key, kind, pattern and palettes stay
fixed. Original complete cards differ only at `8080183c.3`; A2 restores every
byte. This qualifies the roster art consumer, without equip, ability,
public-catalog fallback or gameplay/remote-reader claims. See the
[result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-roster-arrangement-001-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/equipment/roster-arrangement-root-independent-review001.json).

The slot mapping is subclass0, helmet1, gauntlets2, chest3, legs4, class item5,
primary6, special7, heavy8, ship9, Sparrow10, Ghost11, emblem12, shader13,
emote14, horn15. Unknown slots stay empty. A genuinely empty weapon has key0
and all three kind/pattern/model indices -1. Empty ship/Sparrow slots retain
key0 with default visual definitions `8dbd`/`8dc9`, exactly as the newly
created Warlock in frame389 of `20260528-235221`; these do not grant items.

A native Character-menu control verifies subclass slot0: ordinary Equip
changes Striker → Defender → Striker, joined to selected `80801714.5[0]`
and World `808017fd.3.6[0]` key/kind publications. The other nineteen slots
stay fixed. This verifies selection, without subclass gameplay, ability,
passive-perk or talent-switch effects. The level20/XP148000 disposable fixture
also needed the separate account-history source1212, named **Level 15**,
prepared from false1 to true3. Current character level alone did not supply
that account fact. Its earned milestone policy remains unresolved; the fixture
discrepancy does not establish a production defect. See the
[result](../progress_logs/2026-10-26-visual-semantics/identity/subclass-slot-result003.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/identity/subclass-slot-root-independent-review003.json).

The roster initializes `80801855.9` to sixteen present -1 values. The later
September15 gameplay investigation identifies these as passive sandbox-perk
indices (Khvostov talent property declares417, matching the world grant).
Gameplay projection now resolves the active stored talent selections.
Omitting it is not equivalent to supplying an empty vector. Cold-launch
ablations rendered with equipment plus field9 and failed with equipment alone.
Equipment keys/kinds/model IDs alone also failed; including the nested initial
metadata produced a model. The September 15 audit adds resolved material palettes from manifest default
and locked dyes, equipped shader colors and current instance overrides. These
are joined to the active palette/channel catalogs; unmapped later-content
palettes cannot be invented.

A fresh-roster control independently verifies the instance palette selector:
the same Scoutmail chest, Default Shader and channel 0 show a dark, white,
then dark upper plate under Color 567/3805/567. The complete native 80801954
card changes only that Color at `4.6[3].0.5[0].0.1` and restores exactly.
Color is a palette-table index. This result applies to the roster avatar;
Channel, the earlier insensitive Character-menu surface, live world/peer
rendering remain unverified. The separate talent MaterialVariant byte selects
an installed talent-upgrade material-requirement set; its reversible cost-panel
control does not establish an appearance-material effect.
See `progress_logs/2026-10-26-visual-semantics/equipment/eq-item-dye-roster-001-result.json`.
The independent material-requirement review is
`progress_logs/2026-10-26-visual-semantics/equipment/material-requirement-root-review.json`.

The received item talent `Progression` selects an installed XP-to-rank curve.
With the same Unwilling item, grid and XP 10,000, selector 232 → 214 → 232
reversibly fills the Upgrade editor's progress ring and adds green node markers.
Curve 214 is a diagnostic pairing from an installed Thunderlord definition;
this does not establish a retail-authored Unwilling build. The source evaluator
gives ranks 3 → 8 → 3, but no numeric rank label was displayed. Materials remain
insufficient throughout, so this control does not establish a Select prompt,
purchase availability or a gameplay effect. See the
[result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-talent-progression-001-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/equipment/talent-progression-root-independent-review001.json).

The separate received talent `Grid` index also has a scoped native control.
With Unwilling identity and every other transmitted item field held,
338 → 279 → 338 changes the tooltip's Upgrade cue to Details and back,
removes/restores the perk-description section, and removes/restores the editor's
green ring and Material Details cue. Only the shared intrinsic node was active
before baseline; the foreign starter grid is a diagnostic pairing. The immediate
B view retained cached icons. Its reopened single-node image was still loading,
so a settled alternate layout remains unverified. No purchase, perk or gameplay
effect is established. See the
[result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-talent-grid-001-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/equipment/talent-grid-root-independent-review001.json).

The item child's `RawKind` has a separate tooltip consumer. On the same carried
Khvostov key, 8e0e → 8e17 → 8e0e changes Magazine 25 → 22 → 25 and
the stat-bar lengths, and removes/restores the Equip cue. The name, flavor text
and Attack 5 remain held. Reference Kind stays 8e0e, so B is an explicitly inconsistent
diagnostic copy of two compatible starter Auto Rifle definitions. This verifies
tooltip presentation without a name-selector, firing-capacity, equip-success or
malformedness claim. See the
[result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-item-raw-kind-001-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/equipment/item-raw-kind-root-independent-review001.json).

The selected reference's `Kind` is a distinct tooltip control. With the same
carried key and item child held at `RawKind` 8e0e, reference Kind
8e0e → 8e17 → 8e0e changes the name, flavor text and drawer icon from
Khvostov to Marshal-A and back. The stat and Magazine section and Equip cue
disappear in B and restore in A2; Requires Level 1 and Attack 5 remain held.
The sparse publication contains only slot 93's Kind, with key, metadata and
inventory header omitted. This deliberately inconsistent reference/child pairing
qualifies presentation only; it does not establish a retail item conversion,
equip success or gameplay compatibility. See the
[result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-selected-reference-kind-001-result.json)
and [independent review](../progress_logs/2026-10-26-visual-semantics/equipment/selected-reference-kind-root-independent-review001.json).

A separate limitation remains before the first gun: the complete native,
unarmed Exo Titan card from hardware `20260528-235221` frame256 also displays
no model. This points to client behavior rather than just missing fields in
our generated card; no client fix or fake starter weapon is installed.
Hover tests require time for assets to load and are not a substitute for a
cold launch. One old test character also has cross-class equipped armor, so it is not a
valid control for the normal loadout path. The server does not silently
replace such equipment.

Creation's old common-item assignments were shifted: `833d` is an emblem,
`8d70` a shader, `9176` an emote, and `975d` the intro quest. New characters
receive those items in their actual buckets, with the class's starter emblem.
A transactional startup repair corrects only these exact legacy pairs on
`created_by=bap-0x01f5`, starter-version1 profiles, preserving item keys,
ownership, and later valid equipment. It is tested on SQLite and PostgreSQL.

A cold launch with the valid armed Titan renders its saved appearance and DB
loadout using only the generated roster. The 783-byte live response and
screenshot are in `captures/rpcs3/analysis/20260914-character-preview/`.
Experiment details: `progress_logs/2026-09-14-character-preview.md`.

Implementation: `v2/internal/bap/roster.go`. Tests cover the hardware envelope,
malformed lengths/padding, zero-to-three members, account filtering, class/race/
gender, levels, intro and post-create requests, and database failure.
Run evidence: `progress_logs/2026-09-11-roster-from-db.md`.


Static decoding correction: `808045c4` and `8080599a` are fixed arrays of 16
and 32 s16 values, with one presence bit per element. Supporting those wrappers
lets the original 2004-byte Titan roster card decode through bit 16027, leaving
five padding bits. Treating each as a single scalar mislocated the cached stats.


Live verification: an isolated three-character DB displayed Hunter17/light42,
Titan1/light0 and Warlock40/light300, with the correct race/gender values.
A separate empty DB entered Choose Your Class and remained empty. Screenshots
and generated responses are under `captures/rpcs3/analysis/20260911-db-roster/`.

Fresh creation and intro-entry evidence: `progress_logs/2026-09-14-character-creation.md`.

The remote GAME-hover tooltip is a separate consumer from the owned selector
card. An isolated recipient-only `CharacterLevelDisplay.Light` 8/42/8 control
left the already-open remote tooltip at 8, with P0/DB state and the compact
Join companion held. This does not establish which received page supplies the
tooltip. A later timed rehover sampled the self tooltip, so it adds no remote
negative. A subsequent screenshot-guided horizontal leave/rehover and ordinary
roster-tab round trip reacquired the exact remote tooltip, which still showed
8 with no superseding compact update. The received-cache probe refused its
descriptor guard, so cache application remains unproved. Exact packet/visual limits are
in `progress_logs/2026-10-26-visual-semantics/identity/remote-light006/README.md`.

Offline source now distinguishes the actual contact subclass from its parent
widget and traces a nested integer accessor. In the valid-contact update path,
a same-key type0 character record takes precedence; compact Light supplies the
fallback. The final GAME text-node binding and the branch used in that trial
remain unobserved, so this is a conditional source lead, not its established
cause. See `progress_logs/2026-10-26-visual-semantics/identity/remote-light006/tooltip-source-followup024.json`.

The World Primary weapon pattern is also a behavior selector in its own qualified consumer. With Marshal identity, art, stats and the complete item body held, pattern 5→8→5 changed one released 0.08-second R1 pulse from one round to a three-round burst and back. Native weapon definition, magazine capacity, starting ammo and the HUD icon are downstream pattern-selected outputs. The complete World body restores exactly. This does not qualify roster/API pattern aliases or damage/element semantics. See [the scoped result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-world-weapon-pattern-001-result.json) and [Root200 independent review](../progress_logs/2026-10-26-visual-semantics/equipment/world-weapon-pattern-root-independent-review001.json).
