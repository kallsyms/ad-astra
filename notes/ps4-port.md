# Destiny 1 PS4 port

The local `ps4` branch targets North American digital CUSA00219, application 01.33, binary build `56578.17.04.12.1251.evil`. The checkout has a pre-push hook that rejects this branch and commits descended from its private anchor. Keep game files, emulator profiles, account credentials, keys and raw authenticated traffic outside Git.

## What the client has demonstrated

* The retail executable boots under the supplied lab startup configuration on shadPS4 0.21.0. Headless Sway, RADV and an AMD GPU rendered the title and accepted controller input. The emulator shader fix implements AMD single-precision class comparison, including quiet NaNs. Stock 0.21.0 reached the title but stopped compiling a shader in the account setup UI.
* A private shadNet instance issued an authorization code for a new test identity. The Go server redeemed the code, verified its audience, expiry and subject, and issued a BAP credential. The client completed both SignOn requests, registered its installed packages and exchanged authenticated encrypted BAP traffic. The game server requires the configured shadNet origin and the signed Orbis catalog at startup. Use a fresh database dedicated to this build.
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

Inspect uses the public resource 1 link `536956f0` to resolve the selected character profile `91b5e5a9`. Its two 20-slot equipment arrays refer to the equipped instances, each published as a native item row with checksum `ef38431d`. [Build 56578 registered objects](https://github.com/p3n1cillin/d1reimagined-source/blob/3bd832dbac69794b07010e702c23e43df9868736/ps4/fixtures/56578/rtti/instances.tsv) · [Field layouts](https://github.com/p3n1cillin/d1reimagined-source/blob/3bd832dbac69794b07010e702c23e43df9868736/ps4/fixtures/56578/rtti/fields.tsv)

The executable's descriptor and field indexes can be extracted using the independent [d1-eboot research tools](https://github.com/p3n1cillin/d1reimagined-source/tree/main/ps4). Use the actual installed executable to resolve tags to checksums and compare field types, conditions, capacities and element layout. Treat reference captures from other application revisions as hypotheses.

The latest profile also contains owned starting equipment and all 37 native character progression definitions. With this profile a new Hunter automatically enters the opening cinematic and requests **A Guardian Rises**. The native Director index is 164. On an authenticated activity connection the client established the private activity host, accepted service bindings and requested its initial slice. The Orbis activity descriptor `8080198e` has a signed short and a counted list of up to 32 pairs of signed shorts after the checkpoint ordinal. The live ordinary request carried -1 and an empty list. The PS3 descriptor carries a name and hash at that point.

Build 56578 has 224 named client scenarios. The package records supply the private and public resource checksums at offsets 0x0c and 0x10 and the bubble array at 0x48. A Guardian Rises has 22 bubbles and 24 state entries. Its opening region is map bubble 14, state 1, bubble hash `d6ad210e`. This agrees with the client's reported region `PRV113.1`. The client loaded that region and reported a completed slice switch on the patched renderer. The opening movies retired on live client feedback. The subsequent switch to slice 112 created the local Guardian. The controller moved the Hunter across the highway and back. Position samples and the two screenshots are in the [in-world trial](../progress_logs/2026-12-01-ps4-port.md#first-controllable-cosmodrome-spawn).

The [opening cinematic](../progress_logs/ps4-port/prologue.jpg), [returning character](../progress_logs/ps4-port/returning-guardian.jpg), [orbit](../progress_logs/ps4-port/orbit.jpg) and [Earth Director](../progress_logs/ps4-port/earth.jpg) screenshots came from the live private client.

## World admission in 1.33

The common player sensor (family 12) adds a signed word at +0x28 in child `80802619` in both directions. Getter `4098e0` reads the local player's signed byte at +`738` and requires equality with authority before reporting Started; a separate prerequisite also applies. Initialization uses −1, but the native player configuration can replace it. The actual normal Wretched Eye Ready report contains 0, so the earlier Cosmodrome −1 baseline cannot be imposed on every activity. The server retains this observation only after admission, current scene, load epoch and sequence checks, and freezes it with each reply. [Native consumer proof](../progress_logs/ps4-port/roi-wretched-native-assignment-consumer.json) · [Actual startup trace](../progress_logs/ps4-port/roi-wretched-native-startup-guard.json)

The scoreboard team child `808008a2` adds a mandatory bit following its team field, and up to twelve teams can be represented. The object authority `808007d9` has a signed word at +4 between generation and the created flag at +8. Zero worked for the Cosmodrome objects in the playable scene. A malformed object in this baseline prevented creation of the player even after the client had finished switching regions.

Normal Wretched Eye has a segmented solo PS4 playthrough from the Director
through Orbit. The Hunter destroyed all six SIVA nodes, cleared the guards,
scanned the Ogre and defeated Kovik. The final segment resumed the earned scan
and used bounded player vitality and Golden Gun assists. One award delivered
Cydonia-AR3 and Sinaa Jaguar 2.1 to the backpack on return to Orbit. A separate
presentation trial resumed the original earned award. After Playing and the
normal countdown, the Activity Rewards tab showed 27 kills and both item tiles.
Once the Mission Summary tab settled, it showed the title, 21:49 duration,
player statistics and both lower panels. The ordinary sparse completion record
also populated both tabs. [Results framing and native screenshots](../progress_logs/ps4-port/roi-wretched-results-framing.md)
[Native opening](../progress_logs/ps4-port/roi-strike-native-opening-play.json) ·
[Kovik, Results and inventory evidence](../progress_logs/ps4-port/roi-wretched-kovik-native.md)

Incident indices are local to the build. Joining the 1.24 index and the installed 1.33 client registry by name hash maps 3,082 of 3,083 source incidents. The server translates the event IDs in both directions and retains their ordered payloads and arguments. Native-only hashes retain distinct internal canonical identities after the legacy index range; they have no inferred legacy gameplay meaning. The reversible Orbis projection preserves all 3,902 installed event identities, including ordered compounds with native-only companions. This fixes actual King kill reports previously discarded because any one companion lacked a legacy hash match. Unknown native indices still reject. [Source and namespace contract](../progress_logs/ps4-port/roi-native-incident-union.json) The live opening emitted 2681 (started), 1726 (skip), 891 (finished), 3403 (trigger), and a compound spawn report beginning with 566. [Reproduction](../tools/ps4/README.md) · [Independent incident catalog](https://github.com/p3n1cillin/d1reimagined-source/blob/2942b70/notes/ps4-56578-incident-catalog-2026-11-05.md)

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
admission. Shared activities retain their public identities. Only activities with serving adapters enter the registry. See the [shared catalog and
wire record](../progress_logs/ps4-port/roi-shared-catalog-and-wire.md) for the
specific source layouts, registered scope and offline checks.

The current Orbis-only normal registrations include the five Rise of Iron
chapters, Wretched Eye, Iron Temple node 398, and the separate Fall/Peace films.
Wrath and unsupported difficulty/playlist variants remain outside registration.
The completion path uses installed activity indices and durable mission/quest
receipts without inventing PS3 history flags. Results embed native item rows;
return delivery moves the committed reward references once. A failed native
delivery write retains a current-inventory publication retry on that connection.

An inactivity return can drop and re-subscribe the local account's World and
Orbit pages on the same main connection. The standalone Orbis server now
publishes a complete current owned page after each matching re-subscription
acknowledgement. The manual Ghost return retained both subscriptions in the
comparison trace. Native card and relaunch verification after the change is
pending. [Wire comparison](../progress_logs/ps4-port/orbis-idle-orbit-resource-renewal.md)

Fall never produces Plaguelands gameplay credit. Peace's result is published
only after its delivered owned F6 retirement; its sword grant additionally
requires the already committed real Tomb quest claim. Their native selected
activity, Ready/Started, Current and retirement paths pass offline serving
tests. Native playback and automatic successor selection still require client
observation. In The Iron Tomb, the native Titan physically collected and placed
both reactor cells. The reactor uses the two installed pickups and separate
holder filters, with current-parent interaction authorization and per-cell
retirement. The same character later entered Site 6 and deployed Ghost at the
upper-deck scanner. The native elevator Ghost link and the lower console object
have different world positions. [Tomb gameplay evidence](../progress_logs/ps4-port/roi-tomb-native.md)

Native item schema `80801732` has eight fields. Field 4 is an unqualified
eight-short subobject; talent state is field 5, quest selectors field 6 and
positional counters field 7. Item and reference indices resolve public hashes
through the installed 56578 order. Ordinary quest, vendor, award and inventory
mutation publication selects the negotiated build, including native retirement,
loot-profile and mission-world resources. A legacy scalar-change receipt still
delivers its committed item changes if the native scalar baseline is absent.

Selected inventory references also use build-specific positions. Installed
`80a5ffb6` and `80a5e238` place a twelve-slot Ornaments range before Bounties,
Artifacts and Quests: their native starts are 262, 280 and 290, respectively.
Persistent slots retain the canonical layout; Orbis publication joins the
public bucket hash and retains the position within that bucket. A full refresh
clears all 340 native entries. This fixes a source mismatch that placed canonical
quest slot 280 in the native Artifact range. Native Quest-tab and Director
visibility observations are tracked separately in the
[reference-layout record](../progress_logs/ps4-port/roi-native-inventory-references.md).
An unchanged-state native comparison now displays all three already-owned
quests, including Kovik's Sin/The Wretched Eye, in the ordinary on-orbit Quest
tab. Director visibility has its own installed gate: the active Earth book
selects `80a5ffff`, where Wretched tests main RoI scalar1473 ==−1 and the Kovik
stage, and Wrath's last state hides it while main1473 ≥0. The native selector
walks states backwards; later computed-input overrides remain intact. See the
[Director source contract](../progress_logs/ps4-port/roi-native-director-gates.md).

Profile field 12 accepts only the explicitly qualified 1,024-word
`orbis_native_values` vector. It never substitutes the PS3 `native_values` array.
The six base subclass grids and Sunbreaker have independent cross-build joins
for node order, activation/prerequisite metadata, ability/property bindings and
XP thresholds. Native talent publication requires the verified public grid and
its matching stored grid/progression identity. Gear grids remain unqualified.
[Base grids](../progress_logs/ps4-port/roi-assists-talents.json) ·
[Sunbreaker grid](../progress_logs/ps4-port/roi-raid-sunbreaker-talents.json)

Native world build field 4 (`80805513`) publishes gameplay ability slots from
the saved active selections of the class-matched, equipped subclass. The five
`8080196c` slots each hold a pattern and a sixteen-hash `80805ba4` modifier
array. The Orbis Sunbreaker purchase and switch paths require item XP, the
acquired Hammer node and a verified Taken King account offer for Suncharge or
Scorched Earth. Offline publication places the single active variant in Hammer
of Sol's slot. Native activation, modifier effects and Siege part transport
still require a client trial. [Schema evidence](../progress_logs/ps4-port/orbis-ability-schema.json) ·
[Titan preflight](../progress_logs/ps4-port/roi-raid-titan-preflight.md)

Orbis outer BAP0x15 is the ordinary purchased-offers refresh. Its packed field2
reports local offer numbers and field3 carries a private opaque credential.
The server verifies the credential's provider subject against the authenticated
game account and reads the complete CUSA00219/service0 entitlement list.
Adding a purchase requires both a qualified provider grant and a native report.
A later successful provider refresh removes revoked grants. A provider outage
preserves each previously verified grant until the earlier of its inactive date
and the verified response's expiration. These deadlines apply to account
publication, shared quest prerequisites and server-side talent checks. An expired or revoked purchase sends
explicit false values for its native cache slots.

The current native account field14 delta is sent before ordinary0x16 success.
That response itself grants nothing. Schema bias1 means wire3 decodes to owned2.
RoI maps only to slot254/flag6029; separately verified/reported TTK maps to its
own slots249/219/220. The source-qualified table excludes upsells and unknown
keys. A cache flag is not independent platform license evidence.
[Request, authority and publication record](../progress_logs/ps4-port/roi-campaign-offer-refresh.md)

The native `E0000002` paid-tier key is a separate current multiplayer feature:
`59f520` emits it only after the current controller's platform bit15 succeeds.
Installed purchase4 maps it to account slot12/runtime834; cooperative Wretched
and Wrath also require that investment flag. A successful SDK result alone did
not populate it. The server now intersects the actual report with an explicitly
enabled, verified private provider feature for the same subject/title/service.
That expiring decision stays in the BAP Session, publishes false on an ordinary
revocation refresh or expiry clock, and is rejected from durable commercial
offer storage. It does not inherit a seed account's cache or assert a retail
subscription. The actual native flag and ordinary Wretched Select → green Launch pane are verified; in-world validation remains separate. [Source and policy contract](../progress_logs/ps4-port/roi-native-cooperative-access.md)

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


The private shadNet operator granted the US PS4 Rise of Iron product to a copy
of the test account. Its authenticated entitlement view returned the grant as
active. With identical rank, gear and binaries, the level-40 Hunter saw
**Requires Rise of Iron** before and after the grant. In the post-grant trial,
Cross opened the Collection purchase/code screen. The client stayed in orbit
and never connected to an activity server. It enumerated local add-ons through
AppContent and made zero observed entitlement or commerce requests to shadNet.
The supplied archive contains the title update and extras. Its central
directory lists no separate add-on or license archive. [Native comparison](../progress_logs/ps4-port/roi-owned-playthrough.md) · [Private provider grant](../progress_logs/ps4-port/roi-provider-entitlement.md) · [Archive inventory](../progress_logs/ps4-port/roi-zip-entitlement-inventory.json)

The exact 56578 ownership consumer distinguishes AppContent status0
(`NoExtraData`: reads the SDK's 16-byte entitlement key and accepts an `E…`
offer number) from status4 (`Installed`: mounts and reads `offer_key.txt`,
accepting a separate `B…` content number). The metadata-only control reached
the latter file open and returned ENOENT; it did not call the key getter.
Installed investment row242 names `purchase.entitlement_rise_of_iron`, key
`E010002E`, and flag6029, which King's leader and fireteam requirements both
read. The separate upsell key is `E0100032`. The client does not derive the
purchase number from the product label. These source associations do not
themselves grant ownership. The [native contract](../progress_logs/ps4-port/roi-native-ownership-contract.json)
and [static analysis](../progress_logs/ps4-port/roi-entitlement-model.md#december-1-addendum--exact-56578-appcontent-ownership-contract)
retain executable/library hashes, offsets and the independently qualified
binary-to-hex parser. Access owns the subsequently authorized opt-in local
provider representation and its separate native acceptance trial.

That local SDK representation later made the unchanged client report
`E010002E`, while King's prerequisite remained false. Native source separates
the local offer list from account field14: its slot254 is copied into flag6029.
The ordinary purchased-offers request previously received only status200 and
no cache update. King also requires TTK slot249/flag5021. The server verifies
the separate Taken King grant and its native report before publishing that slot. [Source mappings and boundary](../progress_logs/ps4-port/roi-entitlement-model.md#december-1-follow-up--sdk-ownership-and-investment-prerequisites)
and [native cache codec](../progress_logs/ps4-port/roi-bap-offer-refresh-contract.json)
retain the normal refresh contract. Campaign owns the authorized handler work.


Native equipment now publishes individually qualified installed pattern and
arrangement selectors from `orbis_equipment_visuals.json` (fifteen definitions,
including five pieces of War Numen Titan armor).
The unchanged 56578 client drew Hung Jury with an ammo HUD and consumed a round
on ordinary R2 after this publication. Native world weapon-stat fields13–15
now publish installed raw vectors for the three individually joined guns,
with Attack computed from their owned persisted creation inputs. Unknown or
unequipped weapons explicitly clear those caches. Gear talents and other weapon
definitions remain unqualified. The unchanged native client now shows16/114
rounds; isolated ordinary primary fire caused1193 damage and reduced a Vandal's
health bar while ammo fell10→9. Gear, source checkpoint and quest state were
unchanged for that comparison.
See [the source and wire contract](../progress_logs/ps4-port/roi-native-weapon-stats.md)
and the equipped-weapon addendum in
`progress_logs/ps4-port/roi-shared-catalog-and-wire.md` for source and trial scope.

King now has native evidence for its lower authored insertion, ordinary gondola
approach/power/start interactions, passenger travel, escape trigger and earned
ridge respawn. A disclosed exact-earned continuation bypasses unresolved ascent
travel; its newly admitted mountaintop player restores the earned phase and can
kill real enemies. Fresh selected-owned terminals match committed combat
receipts after the incident-union fix, and same-session checkpoint recovery
works in the disclosed continuation. The four required F1 guards now have real
selected-owned terminals, later native consumed-quota increments and empty
retained-member lists. Defend and the owned Temple approach trigger both earned
their next objectives. On a fresh connection the saved Temple checkpoint
restored three surviving worshippers and kept the first defeated. The player
killed those three and Sepiks, then the ending cinematic played to retirement.
After the trial server's scratch mount was repaired, the earned post-Sepiks
journal prefix allowed a second native presentation of the ending. Results
showed 38 kills and 11 deaths. The server awarded King once, advanced the
owned quest to Walls, and retained both on return to orbit. Holding Triangle
for four seconds continued past Results. The station fixture and the
ridge-to-mountaintop continuation limit coverage of ordinary travel.
[Current campaign record](../progress_logs/ps4-port/roi-campaign.md) ·
[Native kill receipts](../progress_logs/ps4-port/roi-king-native-upper5-combat.json) ·
[Required-squad runtime evidence](../progress_logs/ps4-port/roi-king-native-upper6-required-squads.json) ·
[Native Defend and Temple receipt](../progress_logs/ps4-port/roi-king-native-defend-clear.json) ·
[King completion and reward receipt](../progress_logs/ps4-port/roi-king-native-completion.json)

Walls now has native acceptance for all seven required Hive, the real sensor-grid
Ghost scan and all eight final Fallen on one life in the disclosed Map14 earned
continuation. Activity Rewards displayed 24 kills and 28 deaths; one durable
award claimed Walls, created the Saladin hand-in and advanced native quest slot159
to300. A fully awaited five-second Triangle hold returned normally to orbit.
Approved player healing and recharge-only super assists were used. The earlier
Map7 renderer interruption and exact-earned reentry limit ordinary travel
coverage, and dark interior rendering remains. No item reward was granted by
this source-limited receipt.
[Walls completion and quest receipt](../progress_logs/ps4-port/roi-walls-native-completion.json) ·
[Native Results](../progress_logs/ps4-port/roi-walls-native-results.jpg) ·
[Native orbit return](../progress_logs/ps4-port/roi-walls-native-orbit.jpg)

Download Complete's opening is the Cortex, before Overwatch. An independent
2016 playthrough joins the mission HUD, courtyard Cabal and later laboratory
objective to the installed map names. The only authored three-player group
before the first-contact line selects slice40/groupd84ee8ad. Native Normal
launch admitted that group, spawned all eight courtyard populations and
earned laboratory access at the settled Cortex→Overwatch handoff. The
authored F4 console uses, Map0 shaft leaf motion, native descent trigger
and lower archive troops all passed with ordinary gameplay. Native Ghost
scan and all three defense waves led to Activity Rewards at 34 kills and
14 deaths, then normal Triangle return to orbit. The one durable
`mission-complete` record contained zero completion item grants.
The independent Hunter began with the campaign step already claimed.
Two exact-earned restarts and bounded player vitality assistance were used.
[Native route and limits](../progress_logs/ps4-port/roi-download-native-playthrough.md) ·
[Completion receipt](../progress_logs/ps4-port/roi-download-native-completion.json)

Campaign fixed actors now resolve the report combatant from the typed placement
AI initializer, falling back to the AI interface on the empty-name sentinel.
Candidate choice names are a separate identity and caused the first King
stealth mismatch. Complete native/legacy typed joins and all authored tiers
qualify the corrected King, Plaguelands Walker and Tomb lord bindings; the
unplayed bosses still require native terminal corroboration.
[Identity producer](fixed-actor-combat-identity.md) ·
[King source join](../progress_logs/ps4-port/roi-king-fixed-combatants.json) ·
[Walker source join](../progress_logs/ps4-port/roi-plaguelands-fixed-combatants.json) ·
[Tomb source joins](../progress_logs/ps4-port/roi-tomb-fixed-combatants.json)

## PS4 trial server scratch space

For a Docker trial with a read-only server root, mount writable scratch space
at `/tmp` with `--tmpfs /tmp:rw,nosuid,nodev,noexec,size=32m,mode=1777`.
The local image smoke test runs with a writable tmpfs at this path. Check that
the server UID can create and remove a temporary file before starting the client. A writable
database directory alone allowed King of the Mountain to play through the
ending, but SQLite returned `SQLITE_IOERR_GETTEMPPATH` (6410) during the award
transaction. Check the persisted award and successor quest after the film.
[Private service setup](../deploy/README.md) ·
[King completion and award failure](../progress_logs/ps4-port/roi-king-native-sepiks-ending.json)

## Controller timing in the headless PS4 client

On the Sway lab image, put `-s 700` before the first key in every new
`wtype` invocation. Release each key and wait for the process to exit before
sampling the player pose or submitting the next input. A long movement can
outlast the shell tool's default yield. Carry its session ID through to exit;
otherwise two batches can silently overlap.

An isolated SDL3 window using the lab emulator's library received the requested
key-down and key-up pairs for W, J followed by W, and Shift+W across separate
invocations. The emulator binds the SDL key symbol. Check the game's active
stick layout and compare two completed movements on unobstructed ground before
using a displacement as a heading calibration.
