# Orbis 01.33 lab tools

Use a private Linux machine for the CUSA00219 installation, package extraction, Go
build and shadPS4 build. The source checkout stays on the private development
branch. The generated files below belong outside Git.

`cooperative_access.py --tags TAG_DIR --image EBOOT --output CONTRACT.json`
exports the exact native CheckPlus result → reported paid-tier key → account
source slot → cooperative activity requirement join. It checks executable
instructions and installed expression/operand identities. This describes a
session feature and does not generate a subscription, license or owned cache.

`roi_strike_node_contract.py --source STRIKE_SOURCE.json.gz --tags TAG_DIR
--tags SHARED_TAG_DIR --image EBOOT --legacy-image LEGACY_ELF --output CONTRACT.json.gz`
joins all six selected Wretched Eye nodes to their shared installed destructible,
the zero-vitality death request, and the exact native F4 getter. Complete typed
field joins derive the response/action array offsets. The getter clears its
requested responses after entity removal, so absence of a bound-entity response
cannot itself establish death. See the [source](../../progress_logs/ps4-port/roi-wretched-node-source.json.gz)
and [five mutation controls](../../progress_logs/ps4-port/roi-wretched-node-source-validation.json).
A mission-local retirement policy needs separate
continuous native ownership and gameplay controls; this exporter supplies no
progress or universal F4 removal semantics.
The [native normalization episode](../../progress_logs/ps4-port/roi-wretched-node-normalization.json)
records a controlled node hit/removal and the actual outer-handler regression.
Mission adapters consume the already normalized sense dialect. The separate
[respawn contract](../../progress_logs/ps4-port/roi-wretched-node-respawn.json)
retains the new-life observation gap and the narrowly scoped allocation reset;
ordinary native deaths and respawns now produce fresh generation2–5 live
reports while retaining earned node/squad credit. Further node destruction
and the full strike remain pending.

## Check constant-engine publication order

`renderer_ce_de_controls.py` uses a completed Linux Ninja shadPS4 build to
exercise the actual Liverpool scheduler and PM4 handlers. It replaces the
application entry point with the C++ fixture and adds a read-only callback to
`DrawIndexAuto` in the scratch translation units. The fixture runs with no
rasterizer and queues each batch before either engine starts.

```sh
mkdir -p "$controls_dir"
git -C "$shadps4_source" show 11557f2:src/video_core/amdgpu/liverpool.cpp \
  > "$controls_dir/liverpool-baseline.cpp"
python3 tools/ps4/renderer_ce_de_controls.py \
  --source "$shadps4_source" --build "$shadps4_build" \
  --baseline "$controls_dir/liverpool-baseline.cpp" \
  --candidate "$shadps4_source/src/video_core/amdgpu/liverpool.cpp" \
  --output-dir "$controls_dir"
```

The candidate source has
[`ce-de-constant-publication.patch`](../../patches/shadps4/ce-de-constant-publication.patch)
applied. For an existing object-overlay build, pass its link working directory
with `--link-build` and its resolved linker argv JSON array with
`--link-recipe`. The script expects the compiler and libraries to be available
in the environment that produced the Ninja build. See the
[native command trace and comparison](../../progress_logs/ps4-port/roi-renderer-ce-de-scheduling.md).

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

For a read-only, build-qualified ownership trace, run
`orbis_ownership_contract.py` with Capstone. `--image` accepts the original
56578 ELF or its qualified section-header-normalized copy; `--compare-image`
checks that both load segments remain identical. `--tags` requires extracted
`80a58001`, `80a63a79`, `80a5ffcc`, `80a5ffcd` and `80a63a73`. `--libc` checks
the installed numeric parser independently. No key or ownership state is
generated:

```sh
uv run --with capstone python tools/ps4/orbis_ownership_contract.py \
  --image /private/image-no-sections.elf --compare-image /game/eboot.bin \
  --tags /private/investment-tags --libc /game/sce_module/libc.prx \
  --output /private/ownership-contract.json
```

The [qualified contract](../../progress_logs/ps4-port/roi-native-ownership-contract.json)
separates the SDK's NoExtraData/key path from its Installed/mounted-file path
and joins the actual Rise of Iron purchase definition to King's prerequisite.
Optional `--function RVA` and `--calls-to RVA` arguments retain bounded native
disassembly or decoded direct callers for further private analysis.

Add `--offer-projection-output /private/offer-mappings.json` to export all
installed purchase-key/scope2 source joins, excluding upsell/test definitions.
For historical comparisons, supply the PS3 `80a5f249` extract via
`--legacy-sources` and the PS3 branch's `demo_account_offers.json.gz` via
`--legacy-demo` to annotate matching public identities. The export records
associations. RoI and Taken King remain independently
authorized claims. The [mapping artifact](../../progress_logs/ps4-port/roi-native-offer-projection.json)
retains source offsets, hashes and the decoded2/raw3 cache encoding.

Run the game server with the private shadNet origin, signed catalog and TLS certificate.
Use a clean database dedicated to build 56578 (default SQLite path `.d1/ps4/server.sqlite`).

```sh
go run ./v2/cmd/d1-v2-server serve \
  -cert /private/signon.crt -key /private/signon.key \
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

Run `python3 tools/ps4/import_items.py /private/world.content` with the English
public D1 database to regenerate the additional PS4 item metadata and the
activity-completion map used by Bungie imports. Both tables join by public hash
to the installed 56578 registries. Native talent ordinals require their own
package joins.

`item_visuals.py` qualifies selected equipment visuals from the installed item
index and extracted `80801806 -> 80801020 -> 8080101a` definitions. Pass
`--index`, `--tags`, `--public-catalog`, `--image`, `--wire-descriptors`, repeated
`--item-hash` values and `--output`. It validates executable layouts, native
wire widths/biases and exact public pattern/arrangement equality before exporting.
The embedded `v2/internal/investment/orbis_equipment_visuals.json` currently covers
fifteen individually joined definitions, including the War Numen Titan armor.
Use `talent_index.py TABLE PROGRESSIONS GRIDS LEGACY_CATALOG LEGACY_SOURCES OUTPUT`
to compare Orbis and legacy subclass layouts and XP curves. The Sunbreaker
source records retain the Hammer of Sol node and its two variant operands. Add
`--image EBOOT` to check the native `0321` and `0322` request constructors and
the branch for an empty ability pattern. Capstone is required with `--image`.

`device_controllers.py --source SCOPED_SOURCE.json.gz --tags TAG_DIR --image EBOOT
--wire-descriptors DESCRIPTORS.json --output CONTRACT.json.gz` qualifies native
family22 channel feedback. It joins runtime3087/definition297b to their installed
GUIDs, the actual method registration, three scalar getters, applied-revision
checks and native authority/sense wire widths. The Vosik export is
`progress_logs/ps4-port/roi-raid-vosik-device-controllers.json.gz`. It preserves
the actual pointed device name at definition+96; adjacent string metadata is
not a physical group alias. Channel value/revision feedback does not establish
an authored open/closed/drop endpoint or a pickup/impact event.
Version2 also joins the single64-bit target identity at definition+104 to actual
placement+128, preserving the native constructor/resolver proof. Repeat `--tags`
for additional extracted dependencies and add `--world-root HEX` for each
scoped world map. `--require-targets` rejects missing or ambiguous target
placements. The full54-controller Vosik join uses world root817eb352 and is
preserved in `progress_logs/ps4-port/roi-raid-vosik-device-targets.json.gz`.

`weapon_stats.py --tags TAG_DIR --index ITEM_INDEX --stat-order NATIVE_STATS
--legacy-stat-order LEGACY_STATS --legacy-weapons LEGACY_WEAPONS.json.gz
--image EBOOT --wire-descriptors DESCRIPTORS.json --item PUBLIC_HASH CANONICAL_KIND
--output OUTPUT.json` qualifies the three equipped fixture guns. Repeat `--item`
for each public identity. It compares the exact raw vectors and all36 stat IDs
with independent coherent legacy sources, then checks the native world13–15
wire layout and executable weapon/Attack consumers. The embedded
`v2/internal/investment/orbis_weapon_stats.json` retains source hashes and bounded
instruction fingerprints. It does not convert public display bars or magazine
counts into raw stats. The serving world projection separately computes Attack
from qualified owned creation inputs through `OrbisItemAttack`; unsupported or
unequipped weapons publish explicit empty vectors to clear old native caches.

`inventory_layout.py` joins the native reference ranges in `80a5ffb6` to the
public bucket hash order in `80a5e238`. It also checks the native selected-profile
wire path and its 340 reference entries against the executable descriptor export:

```sh
python3 tools/ps4/inventory_layout.py \
  --layout /private/80a5ffb6.bin --hashes /private/80a5e238.bin \
  --wire-descriptors /private/schema-fields.json \
  --output /private/orbis-inventory-layout.json
```

The server retains its canonical persisted slots and projects each owned item by
public bucket hash and relative position. The native Ornaments insertion shifts
Bounties, Artifacts and Quests by twelve positions. A native-only or shared bucket
cannot borrow a canonical character range. The embedded source report is
`v2/internal/investment/orbis_inventory_layout.json`; the source joins and native
UI acceptance boundary are recorded in
[`roi-native-inventory-references.md`](../../progress_logs/ps4-port/roi-native-inventory-references.md).

`dynamic_type.py METADATA OUTPUT` normalizes an extracted script-defined
`80800000` class resource, including its parent, structure size, names and member
descriptors. Both instance offsets and method ordinals occupy the same metadata
column, so the report deliberately calls it `ordinal_or_offset`. It does not
authorize an instance write or method call. The independently checked damage
definition/runtime pair is retained in
`progress_logs/ps4-port/orbis-damage-type-metadata.json.gz`.

## Director map predicates

`director_groups.py` follows client root `80a58001` through its book aliases and
group index, then decodes installed `808017ae` map groups. These ordered map-state
predicates are separate from activity admission requirements. For example, the
active Earth book selects the RoI group resource `80a5ffff`; the older Earth
resource remains installed and can give a misleading unconditional result.

```sh
uv run --with capstone tools/ps4/director_groups.py \
  --tags /private/installed-tags --native-image /private/eboot.elf \
  --node 380 --node 426 --node 428 \
  --output /private/director-groups.json.gz
```

Supply the exact native client root, `80a5e221` group index, all fourteen group
resources named by that index, `80a5ffb7` books, `80a63a73` activities, and
`80a5ffcc/cd/ce` flag/scalar mappings. The exporter checks the executable layouts,
native backwards state selector and member-activation consumer. It reuses the
existing expression-tree reader without flattening NOT/OR/scalar predicates.
Scope-zero flags remain unresolved computed inputs. The durable source and
negative controls are `roi-native-director-gates.json.gz` and
`roi-native-director-gates-validation.json` under `progress_logs/ps4-port/`.
Neither extraction nor an offline predicate evaluation grants progression.

`roi_campaign_scalar_defaults.py --image EBOOT --schemas schema-fields.json
--output OUTPUT` independently checks native typed constructor writes and their
non-overlap with the 1,024-word character scalar field. Its source report is
`progress_logs/ps4-port/roi-native-scalar-defaults.json`. Fresh creation and an
explicit copied-fixture adoption have separate persistence policies; this
constructor proof does not identify an imported character's unknown baseline.

## Provider-backed local add-on metadata fixture

`provider_addon_fixture.py` is an explicit sandbox fixture for a copied test
profile. It reads the private provider DB without modifying it and requires the
exact active, nonconsumable unified Rise of Iron grant and its normal operator
audit for the non-admin gameplay identity. It writes only public `CATEGORY` and
`CONTENT_ID` metadata into a new directory; it creates no key, license archive
or game payload. It does not grant ownership or change emulator/game checks.

Qualify the current native label/status consumer before using this fixture.
Keep the native binary, server state and equipment fixed for the comparison.
Generate only on the private host, then point only the copied profile's
`General.addon_install_dir` at the resulting root:

```sh
python3 tools/ps4/provider_addon_fixture.py \
  --provider-db /private/provider-copy/db/shadnet.db --user-id 1 \
  --output-dir /private/copied-profile/virtual-addons \
  --report /private/copied-profile/virtual-addon-report.json
```

The existing loader records accepted add-on metadata as install status4 even
when its optional key file is absent. This is a local metadata representation
of an already authorized private-provider grant, not an original Store add-on.
Use the read-only AppContent observer to confirm the public enumeration. Stop
and report a new boundary if the client requests an entitlement key or mount;
do not supply a guessed key or payload or alter those return values. Restore
the copied profile setting when finished. Default profiles remain unchanged.

## Explicit local-provider AppContent configuration

The optional emulator feature in
[`0002-local-entitlement-configuration.patch`](../../patches/shadps4/0002-local-entitlement-configuration.patch)
loads `local_entitlements.json` only from that profile's ordinary user directory.
No file means the original behavior. The generic decoder scopes rows to the
loaded title, linked service labels, valid lifetime and bounded public label.
It accepts only NoExtraData/status0 entries with a complete 16-byte hex-encoded
buffer. Existing installed add-ons and real license rows take precedence;
configured no-extra-data rows do not provide a mountable payload. Neither
key input nor JSON parse diagnostics are logged.

For the specifically authorized CUSA00219 preservation fixture,
`provider_entitlement_config.py` requires the existing active provider grant and
normal operator audit, then checks the independent native ownership/parser
contract. It selects the actual purchase definition, never its upsell entry,
and produces a local sandbox representation of the public purchase identifier.
This is not a recovered protected retail key, Sony license or RIF. The normal
client remains responsible for deriving its ownership and Director state.

```sh
python3 tools/ps4/provider_entitlement_config.py \
  --provider-db /private/provider-copy/db/shadnet.db --user-id 1 \
  --native-contract progress_logs/ps4-port/roi-native-ownership-contract.json \
  --output-file /private/copied-profile/home/.local/share/shadPS4/local_entitlements.json \
  --report /private/copied-profile/local-entitlement-report.json
```

The source consumer formats all 16 bytes as 32 hex characters and invokes an
unsigned 64-bit parser. This fixture's qualified representation is therefore
a zero-padded big-endian purchase number, not ASCII text or a little-endian
integer. The generator tests reject both incorrect alternatives. It writes no
game-server ownership cache, installed payload or license archive. The config
is a frozen, private operator snapshot: revalidate/regenerate it if the grant
changes, and use it only with the matching copied gameplay identity.

The separately authorized prerequisite fixture adds Taken King only when that
same private identity has its own active unified `DESTINYTAKENKING` grant and
normal grant audit. Its official product is
[`UP0002-CUSA00219_00-DESTINYTAKENKING`](https://store.playstation.com/en-us/product/UP0002-CUSA00219_00-DESTINYTAKENKING/).
The installed purchase row30, `purchase.entitlement_r1_s4`, has public/key
`78e1f4b5`/`E010000C` and independently joins native prerequisite249/5021.
The extracted purchase also grants the two older expansion flags. Generate a
second copied provider/profile so the single-RoI comparison remains available:

```sh
python3 tools/ps4/provider_entitlement_config.py \
  --provider-db /private/prerequisite-provider/db/shadnet.db --user-id 1 \
  --native-contract progress_logs/ps4-port/roi-native-ownership-contract.json \
  --include-taken-king \
  --offer-projection-contract progress_logs/ps4-port/roi-native-offer-projection.json \
  --output-file /private/prerequisite-profile/home/.local/share/shadPS4/local_entitlements.json \
  --report /private/prerequisite-profile/local-entitlement-report.json
```

Both independent grants are required before writing either output row. This
does not change the SDK feature or default behavior. The native client must
still complete its ordinary purchased-offers exchange with the game server;
local SDK success alone does not establish a Director launch.

For the live comparison, keep `General.addon_install_dir` empty and all other
profile settings equal to the baseline. Use the public-only observer overlay;
capture status0, the normal key-call result, the client's own public offer key
and the Director action. Do not log the raw buffer. Remove the opt-in JSON after
the trial and stop only its owned client/server/provider/catalog processes.
Retain a private snapshot and the redacted report for reuse. Feature provenance
is in
[`local-entitlement-configuration.patches.json`](../../progress_logs/patch_manifests/ps4-appcontent/local-entitlement-configuration.patches.json).

The patch includes a standalone test for the actual production decoder. In the
private Linux SDK build environment, compile it without the emulator/GPU stack:

```sh
g++-14 -std=c++23 -Wall -Wextra -Werror \
  -I/private/shadps4/src -I/private/shadps4/externals/json/include \
  /private/shadps4/tests/test_app_content_local_entitlements.cpp \
  -o /private/local-entitlements-test
/private/local-entitlements-test
python3 -m unittest discover -s tools/tests -p 'test_ps4_provider*.py'
```

The read-only provider extension in
[`0001-oauth-entitlement-lookup.patch`](../../patches/shadnet/0001-oauth-entitlement-lookup.patch)
lets the backend query active labels using the already verified OAuth memory
grant, Basic client ID and explicit title/service scope. It does not accept the
console's separate persistent account token or require an admin listener. The
backend must independently bind the returned subject to SignOn and intersect
authorized labels with the client's reported purchase keys. See the
[route contract, tests and rollback](../../progress_logs/ps4-port/roi-provider-oauth-entitlements.md).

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
The optional `--actor-output`/`--actor-template` path also uses both metadata
images to join fixed-actor identity fields; see
`progress_logs/ps4-port/roi-king-stealth-combatant.json` for a bounded example.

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
For changed GUIDs, import `native_type_index(image)` and
`native_fields_for_schema(image, source_schema, index=None)`. The build56578
index has14,848 entries at file`0x12b1130`, stride16: relative descriptor pointer,
bank/ordinal as separate little-endian u16 values, then a zero word. A source
ID is`0x80800000 | bank<<13 | ordinal`. The decoder validates the complete index
and recursively retains kind11 fixed-array metadata. Compare complete typed
field order, including child types and array counts, before translating offsets;
pointer-width-dependent strides and child offsets remain available separately.

`roi_strike_inventory.py NATIVE_DIRECTOR.bin JOINED_ACTIVITIES.csv OUTPUT.json`
preserves the named strike variants' actual descriptor pointers, scenario symbols,
initializer tags and entry-category words. It checks the native descriptor`+a4`
field against complete independent story/social/cinematic/patrol/ordinary-strike
cohorts before exporting it; a matching English title does not establish that
the encounter scripts or other difficulty policies are interchangeable.

`roi_raid_siege_contract.py --source RAID_SOURCE --tags DIRECTORY --native-image
IMAGE --legacy-elf ELF --output SOURCE.json.gz` preserves Siege rig, explicitly
hard-named carry placements, their carried/released children, the skiff and
complete entity/component references. Rig-created repair interaction children
retain their distinct accepted-use patterns and exact matching part identifiers.
Repeat `--tags` for scoped additional component extracts; conflicting revisions
are rejected. It exports20 complete matched layouts through the source-schema
index, the separate ten-second carry countdown/release lifetime and distinct
part effect identifiers.
Using these physical assets in ordinary mode is reconstructed encounter policy;
this export alone does not establish ownership, an installed-socket report or gameplay.
See the [bounded Siege source pass](../../progress_logs/ps4-port/roi-raid-siege.md).

`roi_raid_foundry_station_contract.py --source RAID_ENCOUNTERS --tags DIRECTORY
--native-image EBOOT --output SOURCE.json.gz` distinguishes the F4 station spark
anchors from the actual unmanaged interactables and world devices. Repeat
`--tags` for additional typed dependencies; `--missing` lists the next closure.
It retains the station accepted-use pattern, native device-controller names and
registry/slot/map bindings, source expressions/events and complete native type
tables. The three station controllers join actual world placements through the
native instance identity; the door has no target in this map closure. The
[source contract](../../progress_logs/ps4-port/roi-raid-foundry-station-source-v2.json.gz)
and [mutation controls](../../progress_logs/ps4-port/roi-raid-foundry-station-validation-v2.json)
do not qualify the local named actions as BAP receipts or equate F4 placement
indices with logical station indices.

`roi_raid_foundry_station_query_contract.py --encounter-source RAID_ENCOUNTERS
--tags DIRECTORY --native-image EBOOT --monitor-proof MONITOR_CONSUMER
--player-proof AKSIS_INPUT_V5 --output SOURCE.json.gz` exports the separate
singleton station-volume query contract. `--validate` writes the five actual
source mutation controls to a distinct output. This exporter preserves the
exact F33/F27/F58, player-reference, count and echoed-challenge consumers; it
does not export the physical station entity graph. The two exporters have
distinct names after an earlier filename collision. Both reproduce their
retained normalized contracts without changing them.

`roi_raid_foundry_dispenser_contract.py --tags DIRECTORY --image EBOOT
--common-charge-source VOSIK_DISPENSER_SOURCE --output SOURCE.json.gz` follows
the station's named device-position input, inclusive full-position range,
ordered event children, finite completion repeats and actual native charge
constructor. Repeat `--tags` for the physical station closure. `--validate`
writes nine actual-source negative controls to a separate output. The native
range/sequential/repeat consumers are independently checked in Orbis, including
the two dispatch tables. This does not observe a live full-station drop or
authorize pickup, impact or completion credit.

`roi_raid_named_incident_contract.py --native-image EBOOT --tags DIRECTORY
--network-fields SCHEMA_FIELDS.json --output SOURCE.json.gz` follows the native
`80802761` factory, executor and active incident manager for station, repair
socket and Aksis back accepted-use actions. Repeat `--tags` for their scoped
dependencies. It joins installed actions to selector3/player payload `80800854`,
keeps the header-only Aksis companion separate, and preserves the independent
native wire descriptors. The
[source contract](../../progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz)
qualifies decoding; it is not a captured accepted-use report. This payload has
no station, map, position or socket. Current player life and the encounter's
physical ownership/occupancy proofs remain separate requirements.

`roi_raid_carry_incident_contract.py --native-image EBOOT --tags DIRECTORY
--named-player-contract NAMED_SOURCE.json.gz --output SOURCE.json.gz
--validation CONTROLS.json.gz` exports the native carry-episode717/1920 player
selectors and843 header selector, plus Carry2719's actual registered accepted-use
method and local command0x26. Repeat `--tags` for the catalogue and common charge
component. Five actual-source mutations reject changed identity, selector,
runtime, method and default player-payload factory. The
[contract](../../progress_logs/ps4-port/roi-raid-carry-incident-source.json.gz)
explicitly retains the missing local-command→717 and intrinsic weapon→1920/843
publisher joins. It adds no gameplay allowlist, ground-allocation identity,
pickup/throw/hit permission or award.

The original isolated asset-trial request bodies can be re-exported with the
[archived offline Go test](../../progress_logs/ps4-port/roi-raid-native-asset-extractor.go.txt):
temporarily place it in `v2/internal/bap/`, set `ROI_RAID_ASSET_TRACE` and a new
`ROI_RAID_ASSET_OUTPUT`, then run `go test ./v2/internal/bap -run
TestPrivateROIRaidNativeAssetExtract -count=1`. Remove the temporary test afterward.
It preserves native C12/F12/F22 bodies while omitting the selected-account
envelope/service token; it sends no input and replays no report.

To resolve player start locations, use `map_spawns.py MAP_RESOURCE --missing`,
extract the listed tags, then add `--tags DIRECTORY` and repeat until the
list is empty. Run without `--missing` to export authored positions, rotations,
spawn groups and placement transforms. The Lords' Watch map is `817da18a`.

`trigger_volumes.py --source SCENE_SOURCE --native-image EBOOT --legacy-elf
LEGACY_ELF --tags DIRECTORY --sensor REGISTRY:58:INDEX --output OUTPUT.json.gz`
exports exact declared native F58 records. Repeat `--tags` and `--sensor` for the
required scope. It verifies complete old/native layouts for `67a/82a/937`, derives
the new array stride and float-block anchors, and checks native names, finite
unit transforms and vertex/bounds agreement. The
[raid monitor geometry](../../progress_logs/ps4-port/roi-raid-monitor-volumes.json.gz)
includes the Foundry station and Aksis charge/buff/cannon-monitor volumes.
Bounds and footprint vertices describe source geometry; they establish no safe
floor, activation or individual/continuous player occupancy.

`roi_raid_aksis_servitor_contract.py --source AKSIS_CONTROLLERS.json.gz
--tags DIRECTORY --volumes VOLUMES.json.gz --native-image EBOOT
--monitor-proof F27_CONSUMER.json --output OUTPUT.json.gz` joins all nine
Servitor destination queries and the cannon monitor geometry to the installed
map9 controller data. Include F58 `210/223/235`, `249–251`, `262–264` and
`275–277` in the input geometry report. An optional `--validation FILE`
checks seven changed installed-source cases. [Aksis query evidence](../../progress_logs/ps4-port/roi-raid-aksis-serving-reachability.md)

To regenerate the cross-build incident map, extract the client registry tag
of class `80800659` referenced by `client_startup_globals`. On this installation
the root is `80b1a000` and the reference at +0x3c is `81656598`. Supply
the 1.24 incident catalog report and the extracted registry to
`incident_indices.py LEGACY_REPORT ORBIS_REGISTRY OUTPUT`. Each output line
gives the native index for that legacy index. A dash identifies a missing name
hash. The server uses the resulting file in both directions. [Legacy catalog report](https://github.com/p3n1cillin/d1reimagined-source/blob/2942b70/lab/history/ps3-era/research/JOIN218-incident-catalog-report.json)
Add `--native-only-output FILE` to preserve all820 unmatched installed hashes
as distinct internal canonical IDs after the3083 legacy slots. They keep their
original payloads and round-trip to their native IDs; they do not become known
mission inputs merely by being representable. The exact source union is in
`progress_logs/ps4-port/roi-native-incident-union.json`.

For the build 56578 Linux solo trial, run `python3 player_position.py HOST_PID`
on the emulator host before and after a bounded controller input. Use the host
PID of the owned shadPS4 process. It opens process memory read-only and checks
the guest instructions, the solo player, the live body and its finite position.
This permits checking displacement even before the player has a weapon or HUD.

### Repeat a measured floor leg

Use `route_follow.py` on the Linux Docker host for the solo build 56578 Sway
trial. Retain sole controller ownership during the whole invocation. Give it
the host PID, client container name and live `connection-NNN.bap.jsonl` for that
client's activity connection. Omit the last two options to inspect the current
scene and player without sending input.

```sh
python3 -B tools/ps4/route_follow.py HOST_PID CLIENT_CONTAINER ACTIVITY_TRACE \
  --route tools/ps4/routes/walls-entrance.json \
  --output /private/trial/walls-entrance-01.jsonl
```

A route names the native slice, provenance and one to eight measured floor legs.
Set `current_hash` when the measured spawn's native Current hash is known.
Each leg records its start and goal XYZ, the ordinary W/A/S/D movement key under
the observed camera facing, and the speed measured in units per second. Use
fixed view and short, walkable ground segments the player has already crossed.
Use screenshots to qualify turns, obstacles and fresh view orientation. Choose
separate controller actions for jumps, interactions and slice crossings.
Pulses default to at most 650 ms. An already measured leg of at most 12
horizontal units can set `max_hold_ms` up to 2000 for fewer keyboard setups.

The follower locks `.controller.lock` under the host directory bound at
`/trial`. Use that same file with `flock -n LOCKFILE COMMAND` for manual input
batches. The follower checks the focused shadPS4 window, the live TCP socket,
native C15 Current, and the same owned body throughout. It waits for each
`wtype` press and release before measuring position. It stops on a pending
world request, changed admission, life change, unexpected displacement or lost
progress. After a stop, review the journal and scene before resuming manual
play. Position feedback comes from read-only guest memory.

### Reuse the Wayland keyboard during timed routes

Compile the session helper on Linux with the Wayland client and xkbcommon
development libraries. On the PS4 lab build image use `gcc-14` for `cc`.

```sh
cc -std=c17 -O2 -Wall -Wextra -Werror tools/ps4/wayland_keyboard.c \
  -lwayland-client -lxkbcommon -o d1-pad-keyboard
install -m 755 d1-pad-keyboard OWNED_TRIAL_DIRECTORY/d1-pad-keyboard
```

The owned client mounts that directory at `/trial`. Add
`--persistent-keyboard` to the follower to reuse one Wayland virtual keyboard
from the first pose to the last. It waits 700 ms once at startup. Each pulse
waits for a compositor round trip after release and another 120 ms before
returning its acknowledgement. Closing the command pipe aborts an active
hold and releases its keys. The independent test used Sway with the accepted
emulator build's SDL library. [Virtual keyboard protocol](https://github.com/swaywm/wlroots/blob/master/protocol/virtual-keyboard-unstable-v1.xml)

An encounter driver can reuse the session while retaining its own native
observation guards. `observe` must validate the pinned activity connection,
scene and body, as the floor follower does.

```python
with controller_lock(pad.trial) as lease:
    with pad.keyboard_session(lease, observe) as pulse:
        pulse('w', 1800, sprint=True)  # W and X down, then X released after 100 ms.
        pulse('v', 1500)
```

The supported single keys are W, A, S, D, V, J, L and N. Pulses are at most
2000 ms. The optional sprint prefix holds X alongside W. Keep the display
focused on the owned emulator and let each call return before sending the next.

### Observe the emulator's pad state

Run `pad_observe.py` during an already planned input window. It samples the
connected controller bound to the live `scePadRead` handle of the owned solo
trial. The helper fingerprints the copybuf64 shadPS4 build and verifies the
same guest body and open pad handle after sampling.

```sh
python3 -B tools/ps4/pad_observe.py HOST_PID --seconds 8 \
  --output /private/trial/pad-01.jsonl
```

The journal samples every 20 ms and emits changes in the raw Orbis button
mask, axes or interception state. The button mask is hexadecimal. Left and
right stick centers are 128, and trigger centers are 0. Each change includes
`report_time_us`, the emulator's process-relative timestamp in microseconds.
The completion row counts timestamp advances even when controls held steady.

These samples reflect the latest emulator state available to the guest
pad-copy call. When `intercepted` is true, the pad-copy path substitutes the
intercepted button flag and neutral axes. The emulator also updates the report
timestamp while the pad is neutral. Compare the sampled controls with visible
actions or player movement to investigate a missed input. The journal alone
cannot establish which reports the guest consumed or how its input clocks
advanced.

### Read the owned camera heading

On the emulator host, use `camera_observe.py` for the solo build 56578 player's
settled near-body view. Pass `--body` to keep an input comparison pinned to the
same life.

```sh
python3 -B tools/ps4/camera_observe.py HOST_PID --body LIVE_BODY_HEX
```

The read-only result contains the observer eye position, eye height above the
owned body's position, forward and up vectors, yaw and pitch. Yaw is zero along
world +X and increases toward +Y. Pitch increases upward. Sample after the
controller action has completed. The helper validates the native observer path,
an occupied solo controller, the same body, and a stable unit camera basis near
that body. Reacquire the view after a respawn or camera transition.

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


`roi_raid_vosik_contract.py` exports the normal Vosik monitor/room entity,
component, event and expression graph with source hashes and verified 56578
native type metadata. Supply `--source` (raid encounter source), one or more
`--tags` directories, `--native-image` and `--output`. Its source-only output
does not infer a charge impact, personal volume occupant or closed room from
controller names or aggregate counts. See
`progress_logs/ps4-port/roi-raid-vosik.md` for the currently qualified boundaries.

`roi_raid_vosik_dispenser_contract.py --tags DIRECTORY --image EBOOT
--device-contract DEVICE_TARGETS.json.gz --output OUTPUT.json.gz` exports the
nine exact dispenser targets, their native kind10 entity-creation handler and
the spawned carry/carry-effect/carried-child chain. Repeat `--tags` for the
source/world dependencies. This preserves the distinction between the source
spawn chain, a particular held owner and an actual projectile impact. The
source artifact is `progress_logs/ps4-port/roi-raid-vosik-dispenser-source.json.gz`.

`roi_raid_vosik_dispenser_activation.py --image EBOOT --tags DIRECTORY
--targets DEVICE_TARGETS.json.gz --dispenser DISPENSER_SOURCE.json.gz
--output ACTIVATION.json --validation CONTROLS.json` follows the exported
position property to the native spawn action. Run it with the catalog reader
and `capstone` on the Python path. The [projection and source record](../../progress_logs/ps4-port/roi-raid-vosik-dispenser-projection.md)
lists the required sources, mutation controls, and scope of the F22 authority.

`roi_vosik_room_observe.py PID CONNECTION_TRACE --start-ticks TICKS --output
ROOM_PROBE.jsonl` samples the four installed Splicer's Den locks and lights
during one bounded Current192 observation. It joins exact placement and full
live-object identities, records device position and revisions, lock meters,
the Guardian's authored protection attachment, and original BAP frame
brackets. The [room shot recipe](../../progress_logs/ps4-port/roi-raid-vosik-native-handoff.md#bounded-read-only-shot-observation)
describes the operator journal and the before/after controls.

`roi_siege_observe.py PID CONNECTION_TRACE --start-ticks TICKS --body BODY
--seconds 22 --output NEW_FILE.jsonl` samples the native Siege Engine in one
owned solo trial. It resolves the exact F4:0 allocation and both of its full
component handles. It records the five damage meters, device motion and
revisions, rig and player positions, and the surrounding BAP frame numbers.
Use one log per separately aimed turret or core attack. The
[Siege operator notes](../../progress_logs/ps4-port/roi-raid-siege-ingress.md)
list the source placements and required gameplay witnesses.

`tomb_sprint.py` holds the mapped forward stick across steering and one L3
tap on the supported Tomb X11 renderer. `calibrate` compares walk and sprint
on a measured straight section before the final scan and then reverses to the
starting area. `follow --wait-for-scan SECONDS` observes the genuine final
scan before it leases the controller and starts the escape. Both modes log
native pad, motion and camera field of view. See the
[Tomb sprint commands and evidence](../../progress_logs/ps4-port/roi-tomb-sprint-control.md).

`roi_raid_aksis_contract.py --source RAID_SOURCE --encounter RAID_ENCOUNTER
--native-fields SCHEMA_FIELDS --tags DIRECTORY --output OUTPUT.json.gz` exports
the two map9 Aksis registries, source candidates/AI routes, gate component roots
and independent native gate wire descriptors. Repeat `--tags` as needed.

`roi_raid_aksis_input_contract.py --native-image EBOOT --legacy-elf LEGACY_ELF
--network-fields SCHEMA_FIELDS --tags DIRECTORY --output OUTPUT.json.gz` requires
Capstone and preserves the
chest damageable, back-interactable source chain, complete effect-identifier
typed layout and bounded native method trace. It rejects conflicting extracts
and records the hard-ping action's empty target-payload list. It establishes no
personal carry, charge impact, empowerment or held-stun event. See the
[Aksis log](../../progress_logs/ps4-port/roi-raid-aksis.md) for reproduction,
publication tests and unresolved native boundaries.
Version 3 also retains the exact accepted-use rebind handler and owner-context
effect; it does not turn that attachment into a personal interaction receipt.

`roi_raid_aksis_carry_contract.py --native-image EBOOT --legacy-elf LEGACY_ELF
--network-fields SCHEMA_FIELDS --tags DIRECTORY --output OUTPUT.json.gz` joins source Captain/Servitor damage
responses to their actual dropped entities, native carry/release children and
attached-effect identifiers. Complete old/native typed field order qualifies
the offsets. Include the extracted interface-adapter directory with another
`--tags`; version 2 also preserves native attached-effect identifier comparison
and its independent wire descriptor. This does not establish
a BAP possession, matching charged hit, projectile impact or consumption event.

`np_plus_observe.py OWNED_HOST_PID --image PRIVATE_56578_ELF --output RECEIPT`
opens the explicitly owned Linux emulator's memory read-only. Exact native
fingerprints qualify the task result, private multiplayer feature bits and
current game/controller identity equality. No identity values, credential or
key bytes are emitted; it neither changes permission nor invokes guest code.
See the [permission boundary](../../progress_logs/ps4-port/roi-native-plus.md).


`item_power.py --tags TAG_DIR --image EBOOT --item-source ITEM_SOURCE.json
--output SOURCE.json.gz --runtime-output RUNTIME.json` qualifies selected native
primary-stat creation inputs. It joins exact item definitions/raw zero-base
stat pairs to installed global80a5e244 Attack11/Defense1, then retains the actual
281a20 quality→creation-level→raw-stat consumer and native interpolation code.
The serving catalog covers sixteen joined level50 definitions at quality0..100,
selector0, zero talent quality adjustment and unit scale. Repeat `--item-source`
to regenerate using the Hunter and Titan cohorts together. The full original
consumer proof is
`progress_logs/ps4-port/orbis-item-power-source.json.gz`; the independent drop
recipe sources are `roi-hunter-gear-fixture-source.json` and
`roi-titan-gear-fixture-source.json` in the same directory.

`orbis_player_startup_contract.py --image EBOOT --output OUTPUT.json` exports
the hash-pinned native F12 assignment/Started consumer, method relocations and
source-schema GUID/runtime-handle joins. It reads the executable only. The
proof distinguishes the initial −1 assignment from the later configured value;
it does not identify the assignment enum or bypass the separate Started
prerequisite. See `roi-wretched-native-assignment-consumer.json` under
`progress_logs/ps4-port/` and the actual sanitized Ready fixture in
`v2/internal/bap/testdata/roi-wretched-native-ready.json`.

`squad_feedback_contract.py --image EBOOT --wire-descriptors SCHEMA_FIELDS
--output OUTPUT.json.gz` requires Capstone and exports the native F1 consumed
quota getter, class/method registration, allocation demand, member-removal
callback and generation reset. It distinguishes field3's reference predicate
from field10's per-template counters. The source proof is
`progress_logs/ps4-port/roi-native-squad-feedback-contract.json.gz`; it does not
turn a C12 kill into proof that a particular source member retired.
Add `--binding-output BINDING.json.gz` for the copied-runtime allocation record,
serial-validated member reference and direct physical entity-handle joins. The
matching `roi-native-squad-member-binding.json.gz` artifact retains module RVAs
and the separate guest image base; it does not inspect process memory.

`roi_raid_carry_dispatch_contract.py --native-image ELF --tags DIRECTORY
--guardian-inventory PRIVATE_OWNED_COMPONENTS.json --carry-contract
roi-raid-carry-incident-source.json.gz --output SOURCE.json.gz --validation
VALIDATION.json.gz` extends the intrinsic carry entry point through the actual
local0x26 receiver. Extract80a7466f with the installed `tag_meta` first. The
independently retained owner-qualified Guardian inventory is private input;
only its hash and the qualified component/source binding are exported. The
contract follows the26ca reflected control method, native pending-message
handler table/wrapper/399f80 and the2864 ownership-event producer. Five actual
source mutations reject changed interfaces, method targets, table objects,
receiver and event class. This does not join a C12 pickup publisher or grant
ownership, throw, impact, completion or reward permission.

Add `--feedback-operands` and include registry81656598 in a repeated `--tags`
closure to reproduce `roi-raid-carry-dispatch-source-v2.json.gz`. It retains the
717 rule's exact operand shared with a separate rate-limited player-event path
and eight rejecting source controls. The003c2/005a2 rule interpreter and the
feedback meaning remain unqualified; this option does not assert a public717
publisher or accepted pickup semantics.

`roi_raid_charge_lifecycle_contract.py --native-image ELF --carry-component
CARRY_COMPONENT --output SOURCE.json.gz --validation VALIDATION.json.gz`
recovers the charge allocation, previous carrier and new carrier fields in the
native ownership event. It also follows the path that clears the carrier while
retaining the allocation. Pass `--charge-tags DIR` for each extracted dependency
directory to trace the held charge's event 717 back to its owning entity. That
event identifies the player. Associating a throw with the original charge or a
boss hit requires additional observations. The [raid charge lifecycle report](../../progress_logs/ps4-port/roi-raid-charge-lifecycle.md)
records the source inputs and validation results.

During an owned solo raid trial, `roi_siva_carry_observe.py` samples the
original charge component while the controller operator picks it up and
throws it. Use the actual activity connection and its emulator process lifetime.

`guardian_max_voltage` lists live `8179f1e3` effect components whose direct
owner is the sampled Guardian. Use only coherent samples. The corrected
observer saw the same live effect twice before a genuine right-generator
interaction in trial 073 and saw it disappear after the accepted use. This
can cue the controller to try a deposit. Use the accepted interaction and
the generator's physical state to verify that it succeeded.

```sh
python3 -B tools/ps4/roi_siva_carry_observe.py HOST_PID ACTIVITY_TRACE \
  --start-ticks START_TICKS --seconds 22 --output /private/trial/siva-carry.jsonl
```

The observer opens guest memory read-only and checks build 56578, the current
scene, the open activity socket and the same solo body. `--entity-refs` records
both original EntityRef words for the Guardian, each observed charge and its
resolved carrier, and contact entities. Use the default Current 168 for
Foundry, `--current-slice 192` for Splicer's Den or `--current-slice 72`
for Aksis.
The `cannons` and `cannon_projectiles` fields identify actual allocations by
their distinct installed elemental components. Preserve coherent samples and
the original BAP and controller journals to correlate an attempted hit. A
missing row or unresolved reference leaves release or retirement unqualified.
Current 72 also reports `guardian_cannon_lockout`. A positive sample requires
the exact installed release effect `817a9bb2` on the sampled Guardian. The
effect's authored lifetime is 30 seconds. A missing sample alone cannot
establish expiry or an accepted SIVA pickup.
[Evidence and procedure](../../progress_logs/ps4-port/roi-raid-charge-ownership-observation.md)

`roi_raid_aksis_lockout_contract.py --native-image ELF --tags DIR --output
SOURCE.json` verifies the three source cannon release definitions, the timed
effect and the common SIVA pickup criteria against build 56578. Repeat
`--tags` for additional extracted dependencies. `--validation` writes the
results of five source mutation controls.
[Lockout verification](../../progress_logs/ps4-port/roi-raid-aksis-solo-readiness.md)

### Iron Temple brazier availability

`roi_iron_temple_interaction_contract.py` joins each installed `298a` interaction's
intrinsic availability flag to its native character-history source, and exports
bounded getter/setter and availability-consumer proof. It distinguishes those
flags from the three distinct accepted-use receipts. The active-and-unlit
assignment is reconstructed server policy; the exporter does not claim native
interaction acceptance.

```sh
python3 tools/ps4/roi_iron_temple_interaction_contract.py \
  --image /private/orbis56578.elf --tags /private/temple-tags \
  --validate --output /private/roi-iron-temple-interaction-contract.json
```

The exact registered tags are `81813548`, `8181354a`, `8181354c`, `80a5ffcc` and
`80a5ffcd`. `--validate` must reject three altered availability identifiers,
wrong source scope and wrong runtime mapping. Requires Capstone and the normal
installed-package extracts; no game image or package payload belongs in Git.

`roi_iron_temple_use_contract.py` independently joins the three source accepted-use
messages to the installed selector3/header+player incident factory. It retains
the saved Use argument, checked handle, player adaptor and normal dispatch proof,
and verifies that the corresponding F4 GetSense gates are disabled. It does not
claim every upstream generic dynamic Use caller or invent an F4 acknowledgement.

```sh
python3 tools/ps4/roi_iron_temple_use_contract.py \
  --native-image /private/orbis56578.elf --tags /private/temple-tags \
  --named-player-contract progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz \
  --validate --output /private/roi-iron-temple-use-source.json
```

Nine mutations cover the three messages, selector, runtime, disabled F4 gate,
Use method, factory and player-builder call. The normal native Square use is
separate evidence; raw player payloads and game images remain private.

## Iron Temple door source audit

`roi_iron_temple_door_contract.py --help` documents the private installed-source
inputs for the normal Temple's three F22 controllers. It joins their complete
world instance identities, the paired physical component, native motion
initialization and the separate F4 interaction beside the Isenfyre gate.
The [normalized audit](../../progress_logs/ps4-port/roi-iron-temple-door-source.json)
retains twelve mutation controls. Numeric defaults, authored animation names,
reconstructed social policy and actual passability are separate evidence.
This tool is read-only and supplies no ownership or quest grant.

## Plaguelands first scan

`roi_plaguelands_scan_contract.py` exports the installed opening F63 target,
scenario placement, physical scanner and native progress normalization. The
corpse is a separate scenario placement near the old Grid computer; it is not
in the direct world-map placement table. Duration inherits the resolved generic
interaction default. The exporter is offline and read-only; it does not perform
interaction or grant progression.

```sh
PYTHONPATH=tools/ps4:tools python3 tools/ps4/roi_plaguelands_scan_contract.py \
  --source /private/the_plaguelands-source.json.gz \
  --tags /private/campaign-tags --tags /private/first-scan-physical-closure \
  --image /private/orbis56578-normalized.elf \
  --native-receipt progress_logs/ps4-port/roi-plaguelands-native-first-scan.json \
  --validate --output /private/plaguelands-first-scan-source.json
```

The normalized contract and linked native receipt distinguish installed source,
actual held-Square completion and persisted stage advancement. Eight in-memory
negative controls cover identity, declaration, template, schema, duration,
progress normalization and the nearby old computer substituted for the corpse.

### Arbitrary coordinates within a loaded PS4 map

`coordinate_travel.py` uses the private `d1labtravel` server and an owned solo
Linux shadPS4 trial on build 56578. The client inserts its new player body
through the ordinary map loader. During that load the helper temporarily points
each candidate in one eligible spawn group at the requested world XYZ. It
identifies the resident table from the full ordered package rows, verifies
the replacement and restores the original bytes on exit. The first native
Wretched Eye landing took 1.46 seconds and settled 1 cm above the measured
floor. See the [native trial](../../progress_logs/ps4-port/roi-coordinate-travel.md).

Take the map JSON from `map_spawns.py`. Read the current activity with
`curl --unix-socket "$socket" http://localhost/`. Use the actual solo instance,
session, phase, slice and an offered group. Reusing the current group also
works. The helper requires a fresh native map observation and a new live body.
Take the host PID and start ticks from the owned client (the in-world
`camera_observe.py HOST_PID` output includes both). Supply the same trial
directory used by the controller. First run a read-only
lookup. Then use a new journal and the coordinates of a measured landing
with collision in **that same slice**.

```sh
python3 tools/ps4/coordinate_travel.py --pid "$pid" --start-ticks "$ticks" \
  --trial "$trial" --socket "$socket" --placements "$placements" \
  --session "$session" --activity "$instance" --phase "$phase" \
  --current "$slice" --group "$group" --inspect --journal "$trial/lookup.jsonl"
```

For travel replace `--inspect` with `--xyz X Y Z` and supply a fresh journal.
Read its landed pose, restoration and server state before issuing further input.
Walk across the actual objective or bubble boundary. A mesh point can be on the
wrong floor and a point in a neighboring bubble can lack collision. If the
server returns an empty group list, wait for the owning gameplay session to
settle and inspect its readmission before attempting another hop.

Some scenes select a different physical spawn group from the group named in
the load request. When a trial lands exactly at an independently identified
fallback row, `--fallback-group HASH` also redirects that group's rows in the
same verified table. The server still receives only its eligible group. Keep
the failed landing as evidence, and verify the next pose before moving.
