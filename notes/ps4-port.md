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

Build 56578 has 224 named client scenarios. The package records supply the private and public resource checksums at offsets 0x0c and 0x10 and the bubble array at 0x48. A Guardian Rises has 22 bubbles and 24 state entries. Its opening region is map bubble 14, state 1, bubble hash `d6ad210e`. This agrees with the client's reported region `PRV113.1`. The client loaded that region and reported a completed slice switch on the patched renderer. Reaching controllable gameplay is still unverified.

The [returning character](../progress_logs/ps4-port/returning-guardian.jpg), [orbit](../progress_logs/ps4-port/orbit.jpg) and [Earth Director](../progress_logs/ps4-port/earth.jpg) screenshots came from the live private client.

## Plaguelands patrol

The Director entry for **Patrol the Plaguelands** is index 424 (`0x01a8`), public activity `355605844`, activity type `3497767639`, destination `2468353467` and place `3747705955`. The public definition lists activity level 42. The named Plaguelands activity in `ps4_cosmo_plaguelands_activit_07cf_3.pkg` has root `8179e003` and refers to its client scenario `8179e047` and companion `8179e00a`. Its spaceflight filler and spaceflight-out symbols are shared by other activities. A shared filler name alone does not identify a patrol.

A new character can inspect Earth without having earned the patrol. Contemporary players and guides identify the Rise of Iron campaign as its prerequisite. The basic boot-to-Director trial uses a new Guardian. A loaded world, a working activity connection and controllable in-world movement are separate verification requirements. [Rise of Iron quest walkthrough](https://destinygamewiki.com/wiki/Rise_of_Iron_%28Quest%29)

The private/public scenario checksums are `3a4a9eb0` and `6f6109d6`. All 25 bubble states resolved to map indices and resource-list tags. Six carry the package's public flag. This does not establish a playable insertion or authorize the activity. The trial's platform reported only the full-game and paid-tier offers, and the new Guardian had no Rise of Iron campaign progress. [Extracted map associations](../progress_logs/ps4-port/plaguelands-bubbles.json)

The map root `817da002` names all 25 regions through `817da003` and the scenario-local English bank. **Lords' Watch** resolves to map bubble 1, state 0, slice 8, private activity entry `8179e049` and resource list `817a5824`. It is a public region. Its primary group includes the patrol controller registry `3e8f7a4c` in `817a5825`. Slot 100, family 59, is named `cosmo_plaguelands_patrol_controller`. The common player registry `4786c0e0` in `817c6744` declares the scoreboard at slot 0, timer at 2, lifetime at 3 and sixteen players starting at 5. Independent playthroughs place a patrol launch at Lords' Watch. This identifies the initial region statically. Server-driven gameplay there remains unverified. [Retail landing walkthrough](https://www.gamesradar.com/destiny-rise-of-iron-iron-medallion-locations-guide/4/)
