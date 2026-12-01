# Destiny 1 PS4 port

The local `ps4` branch targets North American digital CUSA00219, application 01.33, binary build `56578.17.04.12.1251.evil`. The checkout has a pre-push hook that rejects this branch and commits descended from its private anchor. Keep game files, emulator profiles, account credentials, keys and raw authenticated traffic outside Git.

## What the client has demonstrated

* The retail executable boots under the supplied lab startup configuration on shadPS4 0.21.0. Headless Sway, RADV and an AMD GPU rendered the title and accepted controller input. The emulator shader fix implements AMD single-precision class comparison, including quiet NaNs. Stock 0.21.0 reached the title but stopped compiling a shader in the account setup UI.
* A private shadNet instance issued an authorization code for a new test identity. The Go server redeemed the code, verified its audience, expiry and subject, and issued a BAP credential. The client completed both SignOn requests, registered its installed packages and exchanged authenticated encrypted BAP traffic. The normal PS3 path still uses RPCN and its own content catalog.
* A new player reached Choose Your Class. Controller input created an Awoken male Hunter in the server database. The client and server were restarted. The same account returned to a selector showing that Hunter at level 1. A further selection reached `setup:orbit`, rendered Earth, and opened the Director. The Earth map showed the Plaguelands region.
* The client network is private. The supplied profile’s optional catalog mode consumes a document without the game's retail envelope verification. In this trial a separate loopback adapter first verified the **entire signed catalog** against the operator’s pinned RSA key. A one-bit signature change was rejected. The startup-only profile retained the game’s retail signer and rejected this operator-signed catalog. Original signed SKU validation stayed enabled. No retail-signed 01.33 registration list was available.

Build, authentication, catalog commands and extractor usage are in [the lab instructions](../tools/ps4/README.md). The emulator revision is [shadPS4 0.21.0](https://github.com/shadps4-emu/shadPS4/releases/tag/v.0.21.0).

## Build-specific data

| Data | PS4 evidence |
| --- | --- |
| English package registration | 2,105 installation package files verified against the supplied SHA-256 list. The reconstructed catalog selects 1,307 English/neutral live revisions and dependency generations. Three bootstrap packages are registered independently by the game. |
| Item definitions | `80a5ffbe / 80801933` contains 8,609 ordered item definitions. Every hash matched the English D1 world database. Of 6,489 shared with the PS3 catalog, 2,816 have a different compact index. Look up persisted public hashes before writing network item indices. |
| Director | Active `80a63a73 / 80801915` is in `ps4_investment_globals_0131_6.pkg`. Each of 653 entries points to a descriptor repeating the public activity hash. All 653 matched public activity definitions. The same class from an older generation can resolve to unrelated data in the active installation. |
| Character discovery | The third table in `80a5ffcc / 8080189f` associates 2,189 public flag hashes with native runtime IDs. The **table index** selects the two-bit history slot, and the runtime ID can exceed the 2,560-slot wire capacity. Project earned cross-build history by hash and slot. |
| Participation | Generated request 702 contains `8080193c`. Sixteen descendants make up its static closure. In 1.33 the last network subobject `80801805` holds optional arrays of 11 and 340 32-bit words. A client report consumed 19,715 bits plus five zero alignment bits. Membership, joinability and peer information are decoded by the same code used for PS3. |
| Investment resources | From the executable's registered object descriptors, the account is `6b30d2b4`, selected profile `003bc6e5`, roster card `3431f1ba`, compact orbit card `0444d2d9`, world character `67d97fc4`, and item `ef38431d`. Parent namespace and row key still matter. A correct checksum on a PS3-shaped body is insufficient. |

The executable's descriptor and field indexes can be extracted using the independent [d1-eboot research tools](https://github.com/p3n1cillin/d1reimagined-source/tree/main/ps4). Use the actual installed executable to resolve tags to checksums and compare field types, conditions, capacities and element layout. Treat reference captures from other application revisions as hypotheses.

The latest profile also contains owned starting equipment and all 37 native character progression definitions. With this profile a new Hunter automatically enters the opening cinematic and requests **A Guardian Rises**. The native Director index is 164. On an authenticated activity connection the client established the private activity host, accepted service bindings and requested its initial slice. The Orbis activity descriptor `8080198e` has a signed short and a counted list of up to 32 pairs of signed shorts after the checkpoint ordinal. The live ordinary request carried -1 and an empty list. The PS3 descriptor carries a name and hash at that point.

Build 56578 has 224 named client scenarios. The package records supply the private and public resource checksums at offsets 0x0c and 0x10 and the bubble array at 0x48. A Guardian Rises has 22 bubbles and 24 state entries. Its opening region is map bubble 14, state 1, bubble hash `d6ad210e`. This agrees with the client's reported region `PRV113.1`. The client loaded that region and reported a completed slice switch on the patched renderer. The opening movies retired on live client feedback. The subsequent switch to slice 112 created the local Guardian. The controller moved the Hunter across the highway and back. Position samples and the two screenshots are in the [in-world trial](../progress_logs/2026-12-01-ps4-port.md#first-controllable-cosmodrome-spawn).

The [opening cinematic](../progress_logs/ps4-port/prologue.jpg), [returning character](../progress_logs/ps4-port/returning-guardian.jpg), [orbit](../progress_logs/ps4-port/orbit.jpg) and [Earth Director](../progress_logs/ps4-port/earth.jpg) screenshots came from the live private client.

## World admission in 1.33

The common player sensor (family 12) adds a signed word at +0x28 in child `80802619` in both directions. The sensed producer compares the local player's signed assignment with authority before reporting Started. The solo unassigned value is −1. The scoreboard team child `808008a2` adds a mandatory bit following its team field, and up to twelve teams can be represented. The object authority `808007d9` has a signed word at +4 between generation and the created flag at +8. Zero worked for the Cosmodrome objects in the playable scene. A malformed object in this baseline prevented creation of the player even after the client had finished switching regions.

Incident indices are local to the build. Joining the 1.24 index and the installed 1.33 client registry by name hash maps 3,082 of 3,083 source incidents. The server translates the event IDs in both directions and retains their ordered payloads and arguments. A new-only event has no legacy handler. The live opening emitted 2681 (started), 1726 (skip), 891 (finished), 3403 (trigger), and a compound spawn report beginning with 566. [Reproduction](../tools/ps4/README.md) · [Independent incident catalog](https://github.com/p3n1cillin/d1reimagined-source/blob/2942b70/notes/ps4-56578-incident-catalog-2026-11-05.md)

## Plaguelands patrol

The Director entry for **Patrol the Plaguelands** is index 424 (`0x01a8`), public activity `355605844`, activity type `3497767639`, destination `2468353467` and place `3747705955`. The public definition lists activity level 42. The named Plaguelands activity in `ps4_cosmo_plaguelands_activit_07cf_3.pkg` has root `8179e003` and refers to its client scenario `8179e047` and companion `8179e00a`. Its spaceflight filler and spaceflight-out symbols are shared by other activities. A shared filler name alone does not identify a patrol.

A new character can inspect Earth without having earned the patrol. Contemporary players and guides identify the Rise of Iron campaign as its prerequisite. The basic boot-to-Director trial uses a new Guardian. A loaded world, a working activity connection and controllable in-world movement are separate verification requirements. [Rise of Iron quest walkthrough](https://destinygamewiki.com/wiki/Rise_of_Iron_%28Quest%29)

The private/public scenario checksums are `3a4a9eb0` and `6f6109d6`. All 25 bubble states resolved to map indices and resource-list tags. Six carry the package's public flag. This does not establish a playable insertion or authorize the activity. The trial's platform reported only the full-game and paid-tier offers, and the new Guardian had no Rise of Iron campaign progress. [Extracted map associations](../progress_logs/ps4-port/plaguelands-bubbles.json)

The map root `817da002` names all 25 regions through `817da003` and the scenario-local English bank. **Lords' Watch** resolves to map bubble 1, state 0, slice 8, scene entry `8179e049` and resource list `817a5824`. It is a public region. Its primary group includes the patrol controller registry `3e8f7a4c` in `817a5825`. Slot 100, family 59, is named `cosmo_plaguelands_patrol_controller`. The common player registry `4786c0e0` in `817c6744` declares the scoreboard at slot 0, timer at 2, lifetime at 3 and sixteen players starting at 5. Independent playthroughs place a patrol launch at Lords' Watch. This identifies the initial region statically. Server-driven gameplay there remains unverified. [Retail landing walkthrough](https://www.gamesradar.com/destiny-rise-of-iron-iron-medallion-locations-guide/4/)

The Lords' Watch map has 24 authored player spawn points in five groups, all under placement table `817da194` and spawn resource `817da1a1`. Nine belong to the familiar group `2ea8fb98`. The placement has zero translation and an identity rotation. For example, the first point in that group is approximately `(427.87, -122.04, 16.94)`. Native spawn selection and in-world collision at those coordinates have not been verified. [Spawn points and transforms](../progress_logs/ps4-port/lords-watch-spawns.json)

## Native activity and investment projection

`tools/ps4/scene_catalog.py` follows the native placed-sensor closure and exports
the same normalized scene format used by the existing server. It retains exact
map/global scope, resource groups, schemas and family-4 tokens, and blocks runtime
output for missing or unsupported placements. Slots and member alternatives do
not establish activation, population demand or safe floor. Source symbols and
the raw destination label are separate: `moon_raid_1:scenario_client` is installed
as `8108e004`, whose raw label is `moon_hive_raid1`.

New native definitions require an Orbis build restriction, exact public identity
and installed Director index, matching scenario metadata, a separate native
catalog and a complete serving adapter. Build checks precede selection and
admission. Existing PS3 definitions retain their public identities; unsupported
or extraction-only activities are not registered. See the [shared catalog and
wire record](../progress_logs/ps4-port/roi-shared-catalog-and-wire.md) for the
specific source layouts, registered scope and offline checks.

The current Orbis-only normal registrations include the five Rise of Iron
chapters, Wretched Eye, Iron Temple node 398, and the separate Fall/Peace films.
Wrath and unsupported difficulty/playlist variants remain outside registration.
The completion path uses installed activity indices and durable mission/quest
receipts without inventing PS3 history flags. Results embed native item rows;
return delivery moves the committed reward references once. A failed native
delivery write retains a current-inventory publication retry on that connection.

Fall never produces Plaguelands gameplay credit. Peace's result is published
only after its delivered owned F6 retirement; its sword grant additionally
requires the already committed real Tomb quest claim. Their native selected
activity, Ready/Started, Current and retirement paths pass offline serving
tests. Native playback and automatic successor selection still require client
observation. Tomb's reactor uses the two installed pickups and separate holder
filters, with current-parent interaction authorization and earned per-cell
retirement. The source/authority and retry tests do not establish physical carry
or deposit behavior in a client.

Native item schema `80801732` has eight fields. Field 4 is an unqualified
eight-short subobject; talent state is field 5, quest selectors field 6 and
positional counters field 7. Item and reference indices resolve public hashes
through the installed 56578 order. Ordinary quest, vendor, award and inventory
mutation publication selects the negotiated build, including native retirement,
loot-profile and mission-world resources. A legacy scalar-change receipt still
delivers its committed item changes if the native scalar baseline is absent.

Profile field 12 accepts only the explicitly qualified 1,024-word
`orbis_native_values` vector. It never substitutes the PS3 `native_values` array.
The six base subclass grids have independent cross-build joins for node order,
activation/prerequisite metadata, ability/property bindings and XP thresholds.
Their native talent publication requires both the verified public grid and its
matching stored grid/progression identity. Gear grids remain outside that
qualification. [Talent evidence](../progress_logs/ps4-port/roi-assists-talents.json)

Native world build field 4 (`80805513`) now publishes those equipped, owned
base-subclass gameplay ability slots from the saved active node selections.
Its five `8080196c` slots and sixteen-hash `80805ba4` modifier arrays match the
legacy executable schema. An alternate subclass cache, mismatched class/grid,
inactive node or missing owned selection cannot supply an ability. Empty slots
clear on a full native world refresh; gear perks/stat indices remain outside
this qualification. [Schema evidence](../progress_logs/ps4-port/orbis-ability-schema.json)

The base-game Full Purchase cache flag is public `276016ec`, legacy offer slot
16/runtime 838 and native slot 13/runtime 835. Native account field 14 uses 512
cache slots. Only an existing trusted slot-16 value is projected, unchanged, to
native slot 13; every other entry stays absent. No baseline or expansion offer
is seeded by this projection. A cache flag is not platform license evidence.

## Owned-player diagnostic assists

The Linux helpers in [assist-usage.md](../tools/ps4/assist-usage.md) inspect by
default and require the supported build, one local body, current native handles
and matching component ownership. Vitality scaling accepts only the qualified
65/65/85/85 limits, journals bounded writes and restores the same lifetime.
Native readback/restoration passed; damage resistance and invulnerability are
not established.

Golden Gun is qualified on the owned Hunter after normal talent acquisition
and world ability publication. Native observations include ordinary activation,
three-to-two rounds after firing, natural recharge and reactivation, and a
single-float refill followed by native readiness and another ordinary cast.
The helper permits one journalled refill per invocation, requires three rising
native recharge samples, and refuses active drain or a stalled simulation. Other
supers remain unqualified. [Native evidence](../progress_logs/ps4-port/roi-assists-super-evidence.json)
and [trial history](../progress_logs/ps4-port/roi-assists.md) retain the limits.

The returning-character Director fixture showed the actual King of the Mountain
node's [Requires Rise of Iron gate](../progress_logs/ps4-port/roi-assists-king-blocked.png).
A base Tower control received the corrected `city_tower_default1` event hash
`545aec79` but remained at `activity:initial_slice_set_loading`, with the native
900-tick prologue-filler timeout and no live body or world Ready/Started.
[Decoded control result](../progress_logs/ps4-port/roi-assists-scenario-result.json)
This does not establish native Tower gameplay admission or expansion access.
