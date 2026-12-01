# Orbis 01.33 lab tools

Use a private Linux machine for the CUSA00219 installation, package extraction, Go
build and shadPS4 build. The source checkout stays on the private development
branch. The generated files below belong outside Git.

## Boot and sign-in

`prepare_startup.py EBOOT INPUT_XML OUTPUT_XML` selects the four startup and
logging groups from the profile included with the installation. It checks the
executable hash, load segments and original bytes before producing shadPS4 XML.
Boot the unmodified installation with `shadps4 -g /game/eboot.bin -p OUTPUT_XML`.
For 0.21.0, apply this repository's `patches/shadps4/0001-gcn-f32-class-mask.patch`
to the emulator source before building for gameplay. The unmodified emulator
can reach the title and sign in, then stops when it compiles an investment
screen shader. Use a Wayland compositor with the real Vulkan render node on
headless AMD hosts. The lab used Sway's headless output, GLES2 and RADV.

shadPS4's platform service and Ad Astra's HTTP services must agree on the
shadNet WebAPI origin. Ad Astra accepts HTTPS or an HTTP IP loopback origin.
The tested setup uses a dedicated internal Docker network namespace with
shadNet on 31313 and its WebAPI on 31315. Provision a separate local shadNet
test account and configure its credentials in the emulator profile. The
official 0.21.0 platform connection transports the password in plaintext.
Use a private network for that connection. Keep reusable credentials and keys
out of logs, command arguments and Git.

Route the game's Sony OAuth token host and its Destiny SignOn hostnames to Ad
Astra's HTTPS listener inside that namespace. Supply a TLS certificate for the
mapped names. The game sends its shadNet authorization code to
`POST /2.0/oauth/token`. Ad Astra redeems it with the configured WebAPI, checks
the game's audience and the grant expiry, issues an ID token and verifies the
access token again at `POST /SignOn?platform=orbis&build=56578.17.04.12.1251.evil`.
The identity used for the database is the WebAPI's issuer and numerical subject.
Changing the WebAPI origin changes the issuer.

## Content registration

Generate the native index and sign it with an operator-owned RSA-2048 key.

```sh
python3 tools/ps4/package_catalog.py /game/packages /private/orbis.json
go build -o /private/d1-orbis-catalog ./v2/cmd/d1-orbis-catalog
/private/d1-orbis-catalog sign -document /private/orbis.json \
  -key /private/content.key -out /private/orbis.pb
```

The English catalog includes the latest package in each neutral/English group
and each generation supplying blocks for a live entry. The game self-registers
the three bootstrap groups. A content-derived GUID couples the signed body to
SignOn configuration. The local inventory describes installed files. Retail
DLC ownership rules cannot be reconstructed from these block references.

Add the following options to the ordinary server invocation with HTTPS, BAP
and a persistent database. Leave insecure local authentication disabled.

```sh
-shadnet-webapi http://127.0.0.1:31315 \
-orbis-manifest /private/orbis.pb \
-orbis-manifest-public-key /private/content.pem
```

With a genuine retail-signed PS4 catalog, omit the public-key option and point
the content base URL directly at the server. The signed envelope is served at
`/orbis/content_manifest/m`. No retail 01.33 catalog was available for the lab.

For the supplied development profile's document input, run the verifier in the
emulator's isolated network namespace. Set the server's advertised content
base URL to `http://127.0.0.1:8082` for that lab. The verifier pins the catalog
key and returns the document only after validating the entire response. Keep
the server's manifest listener at 8080. Never reuse the client-adapter URL as
its upstream. The startup-only profile uses the stock content signer.

```sh
/private/d1-orbis-catalog client \
  -url http://127.0.0.1:8080/orbis/content_manifest/m \
  -public-key /private/content.pem
```

## Inventory

Extract tag `80a5ffbe` using `tag_meta -v d1_roi -p ps4` against the installation.
Pass the extracted binary and an unpacked D1 world SQLite database to:

```sh
python3 tools/ps4/item_index.py /private/native-item-table.bin \
  /private/world.content /private/orbis-items.csv
```

The CSV joins the ordered native row index, public item hash, definition tag
and public English name. Production gameplay serializers must select indices
for the client's build. A shared public item hash is stable across these
builds even where its compact network index differs.

For the small embedded server lookup use `--hash-order v2/internal/investment/orbis56578_items.txt` in addition to the CSV output. The text file has one public hash per zero-based item index.

Extract the **active** Director and source registry tags with the same PS4 package reader. The extractor checks all node pointers against their public hashes and the bounds of each array. It also emits the character history hash order used by the server.

```sh
python3 tools/ps4/activity_index.py /private/80a63a73.bin /private/80a5ffcc.bin \
  /private/english-world.sqlite /private/director.csv v2/internal/investment/orbis56578_history.txt
```

Read the version-specific results and remaining gameplay gaps in [the port notes](../../notes/ps4-port.md).

Use `--activity-hash-order` to write the Director's native hash order. Pass `--progressions /private/80a5ffc5.bin --progression-index orbis56578_progressions.csv` to extract the 37 character progression definitions and their native short IDs. Use `scenario_index.py SCENARIO ENTRY_DIRECTORY OUTPUT.json` on an extracted Orbis client scenario and its entry tags for bubble, state, map and resource-list associations. The [Plaguelands export](../../progress_logs/ps4-port/plaguelands-bubbles.json) contains 25 resolved states.

`scenario_globals.py PACKAGES` lists the scenario tags for extraction with
`tag_meta`. Use the complete installed packages directory because a symbol
can name a tag stored in a different package. After extracting those tags, run
`scenario_globals.py PACKAGES --rows EXTRACTED_DIRECTORY` to regenerate
`v2/internal/investment/orbis56578_scenarios.csv`. Each row gives the
scenario symbol, private and public resource checksums and number of bubbles.
For a single scenario, `scenario_index.py SCENARIO --entry-tags` lists the
entry resources needed for the detailed export.

On shadPS4 0.21.0 apply `patches/shadps4/0002-volume-leading-slices.patch`
as well to reach the first Cosmodrome slice. The renderer encounters a 32-slice
volume after some of its leading layers have already been bound as a 2D array.
The patch preserves those layers when constructing the full volume.

For localized names add `--destination DESTINATION_ROOT --map-tags DIRECTORY`
to the detailed scenario export. The tag directory must include the destination
name table, the scenario's string bank and that bank's English resource. For
the Plaguelands these are `817da003`, `817bc157` and `817c676f` under
root `817da002`. Names are keyed by map index and hash within that bank.

`scene_objects.py RESOURCE_LIST` prints the object tags to extract for a scene.
Add `--objects DIRECTORY` to emit each object's resource group, registry key
and authored slot names, families and indices. The resource list for Lords'
Watch is `817a5824`. Slot declarations establish which objects are available.
Placement and active phase still determine which ones participate at runtime.

`scene_catalog.py` follows the complete placed-sensor dependency closure for a
selected scenario. Use `--missing` repeatedly with `tag_meta` until it prints no
tags, then export the source contract and compact server catalog. Multiple
`--tags` directories are supported, but conflicting revisions are rejected.

```sh
python3 tools/ps4/scene_catalog.py --tags /private/extracted \
  --scenario 8179e026 --missing
python3 tools/ps4/scene_catalog.py --tags /private/extracted \
  --scenario 8179e026 --output /private/oath-source.json.gz \
  --runtime-output /private/oath-runtime.json.gz
```

The reader validates native 64-bit object/placement arrays, 88-byte indirect
roots and source-qualified configuration descriptors. It preserves authored
resource groups, map/global scope, schemas and family-4 tokens; missing or
unsupported placements block runtime export. It does not decode AI policy,
terrain or encounter activation. A declared slot, extracted catalog or initial
spawn candidate does not make an implemented or authorized activity. Keep a
scenario's package symbol separate from the destination name stored in its raw
resource. Save exports by scenario tag when several activities share that name.

`roi_campaign_sources.py SOURCE.json.gz --tags DIRECTORY --missing` follows
the exported roster's native squad and AI dependencies. After extracting its
closure, add `--candidates CANDIDATES.json.gz --routing ROUTING.json.gz` to
export source member alternatives, selectors and authored AI policy rows. Counts
of alternatives do not establish population demand or safe insertion positions.

`roi_strike_contract.py --source SOURCE.json.gz --tags DIRECTORY --registry HEX`
exports scoped native squad candidates, fixed/object entity placements, AI rows,
firing-area membership and component references. Repeat `--registry` for each
owned registry. Use `--missing` until the typed closure is extracted, then supply
`--output SOURCE.json.gz --candidates CANDIDATES.json.gz`. It preserves all three
candidate tiers and does not select population counts or encounter activation.
The Wretched Eye scope and reproducible registry list are in
[its work log](../../progress_logs/ps4-port/roi-strike.md).

`roi_strike_collectible_layout.py --legacy-elf ELF --native-image ELF --component
TAG.bin --output LAYOUT.json` joins the registered collectible GUID and complete
typed field order before translating the independently known legacy target
field. It exports metadata/source hashes and the actual native component target,
not executable bytes. Import `native_fields(image, guid)` and
`legacy_fields(path, descriptor_va, guid)` for another explicitly qualified class;
the command-line target recovery remains scoped to Wretched Eye's collectible.
An ordinal match does not recover semantics for other fields.

`roi_strike_inventory.py NATIVE_DIRECTOR.bin JOINED_ACTIVITIES.csv OUTPUT.json`
preserves the named strike variants' actual descriptor pointers, scenario symbols,
initializer tags and entry-category words. It checks the native descriptor`+a4`
field against complete independent story/social/cinematic/patrol/ordinary-strike
cohorts before exporting it; a matching English title does not establish that
the encounter scripts or other difficulty policies are interchangeable.

`roi_raid_siege_contract.py --source RAID_SOURCE --tags DIRECTORY --native-image
IMAGE --legacy-elf ELF --output SOURCE.json.gz` preserves Siege rig, explicitly
hard-mode carry placements and their complete entity/component references.
Repeat `--tags` for scoped additional component extracts; conflicting revisions
are rejected. It exports matched metadata fields and explicitly unresolved
carry layouts, without inferring an ordinary-mode pickup or repair producer.
See the [bounded Siege source pass](../../progress_logs/ps4-port/roi-raid-siege.md).

To resolve player start locations, use `map_spawns.py MAP_RESOURCE --missing`,
extract the listed tags, then add `--tags DIRECTORY` and repeat until the
list is empty. Run without `--missing` to export authored positions, rotations,
spawn groups and placement transforms. The Lords' Watch map is `817da18a`.

To regenerate the cross-build incident map, extract the client registry tag
of class `80800659` referenced by `client_startup_globals`. On this installation
the root is `80b1a000` and the reference at +0x3c is `81656598`. Supply
the 1.24 incident catalog report and the extracted registry to
`incident_indices.py LEGACY_REPORT ORBIS_REGISTRY OUTPUT`. Each output line
gives the native index for that legacy index. A dash identifies a missing name
hash. The server uses the resulting file in both directions. [Legacy catalog report](https://github.com/p3n1cillin/d1reimagined-source/blob/2942b70/lab/history/ps3-era/research/JOIN218-incident-catalog-report.json)

For the build 56578 Linux solo trial, run `python3 player_position.py HOST_PID`
on the emulator host before and after a bounded controller input. Use the host
PID of the owned shadPS4 process. It opens process memory read-only and checks
the guest instructions, the solo player, the live body and its finite position.
This permits checking displacement even before the player has a weapon or HUD.

## Rise of Iron quest and social source contracts

`roi_quest_contract.py WORLD ITEM_CSV EXTRACTED_TAGS OUTPUT` joins the original
main quest's ordered parent, children, objective master table, scalar source map
and native NPC predicates. Use `--chain koviks-sin` for the separately owned
Wretched Eye quest. Keep the installed CSV's native indices separate from the
new stable server item identities in the output. The exporter validates the
main final Tyra declaration as one actual SIVA Cache Key; it does not infer the
separate cinematic sword from reward display text.

`iron_temple_contract.py COMPLETE_SENSOR_SOURCE.json.gz EXTRACTED_TAGS OUTPUT`
retains normal Director node398/social_observatory, the three distinct torch
controller slots and their placed-template interface dependencies. It validates
the Orbis 88-byte component binding layout. Its placement coordinates are local;
the output explicitly lists the still-unqualified native interaction and normal
social activation boundaries. Current semantics and source paths are in
[the quest note](../../notes/ps4-quests.md).

`roi_raid_quest_contract.py WORLD ITEM_CSV EXTRACTED_TAGS OUTPUT` joins Metal
and Flesh's three separate native objectives, its successor's exact Shiro
dialog action and its two original SIVA Cache Keys. It assigns stable server
kinds `a300..a302` independently of the installed item indices. It infers no
acquisition, raid loot roll or cache opening.

`roi_raid_foundry_contract.py EXTRACTED_TAGS OUTPUT --native-image EBOOT
--legacy-elf LEGACY_ELF` preserves station/beacon component interfaces, event
namespaces, range inputs, expression channels and raw monitor operands. It
compares full typed metadata for five classes by GUID and hashes both private
executable inputs. Those layouts do not establish a personal voltage deposit;
see the [raid source and acceptance record](../../progress_logs/ps4-port/roi-raid.md).

Use `uv run --with capstone python roi_raid_monitor_contract.py --image EBOOT
--tags EXTRACTED_TAGS --output OUTPUT` for the direct PS4 monitor follow-up. It
resolves SCE relative relocations, validates the registered method handlers,
checks the unique count-getter fingerprint and retains the source instructions.
It records the numeric runtime type-ID linkage limit separately from the proven
count/identifier fields. It infers no individual player or voltage deposit.
