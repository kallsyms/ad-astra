# December 1, 2026 — private provider entitlement trial

The user explicitly authorized provisioning Rise of Iron for the retained local
test identity through the private provider's supported operator interface. This
trial is separate from purchased Sony licenses and the prior no-grant baseline.

## Provider and product boundaries

The private shadNet source revision is
`a53dad52ae04aba321e62bcff8dc3743ba3e4814`. Its supported route is
`PUT /admin/v1/users/<id>/entitlements`, authenticated with an ordinary admin
login/bearer session and the configured `X-Admin-Api-Key`. The body includes
`label`, exact `title_id`, `service_label`, `entitlement_type`, dates and optional
consumable policy. The normal DELETE route accepts the same exact tuple for
revocation. `src/admin_api.cpp` validates the tuple and appends an audit entry;
`src/entitlement_db.cpp` scopes visibility to the caller's title and service.

The [official US product](https://store.playstation.com/en-us/product/UP0002-CUSA00219_00-DESTINYRISEIRON1)
identifies Rise of Iron for CUSA00219 as
`UP0002-CUSA00219_00-DESTINYRISEIRON1` and requires The Taken King. The installed
AppContent API uses a 16-character unified entitlement label from content-ID
offset 20, making this product's label `DESTINYRISEIRON1`, service label 0.
This product binding does not itself establish a provider-to-native SKU bridge.

In shadPS4 source revision `11557f2eb60b3b00712c8887c30852de7615d6df`,
`app_content.cpp` constructs add-on ownership from installed add-on SFOs and
their original `license.info`/`license.dat`, or paired service `.idx`/`.rif`
archives. `sceAppContentGetAddcontInfoList` enumerates that local array. It does
not fetch the provider's entitlement table. The native executable contains a
separate WebAPI entitlement list/per-label path and a `service` type filter.
Those namespaces must be measured separately; a provider row is not a signed
Store license, an installed add-on, or proof of a native SKU grant.

## Isolation and bootstrap

The original provider and catalog containers remained stopped. A consistent
copy of their private DB/configuration was used for `d1ps4-roi-provider` and
`d1ps4-roi-localcatalog`. The copied fixture is local provider user 1 and began
with zero entitlement rows and no admin rights. Management, TCP and WebAPI
listeners bind loopback inside an internal Docker network namespace, without
published host ports. Reusable account credentials, database snapshots,
operator secrets and full authenticated logs remain private and are not copied
to this repository.

The first clone omitted the original container's 35 loopback host mappings.
The game authenticated to the provider but failed its Destiny/STUN resolution
before account sign-in. The clone was recreated with those exact mappings;
Auth, SignOn and STUN resolution and provider status were checked before a new
baseline. This was a clone setup failure and supplied no entitlement evidence.

The provider's documented initial-admin mechanism is `AdminsList` in its
configuration. Operator provisioning uses a separate disposable operator
account in this isolated provider copy, registered by its standard local
CreateAccount command. The gameplay fixture is not promoted. Email validation
is disabled in the retained configuration; registration performs no external
verification or email send.

## Pending measurements

The strict native King baseline, authenticated grant/readback, post-grant SKU
observations and exact rollback result will be appended after the trials. No
game ownership cache flag, signed add-on/license, SKU predicate, or purchase
flow is synthesized by this procedure.

## Authenticated grant and provider readback

The fresh pre-grant native King tooltip again reported “Requires Rise of Iron”
on the retained level-40/Light-0 Hunter. The baseline client and game server
were stopped before enabling the disposable operator through the documented
configuration bootstrap. An ordinary authenticated operator PUT then changed
the isolated fixture's entitlement count from zero to one:

* Title `CUSA00219`, service label `0`, label `DESTINYRISEIRON1`.
* Type `unified`, active, nonconsumable, no expiration.
* No Taken King, base-game, wildcard-title or `service`-type rows were added.

The normal admin GET returned that exact active row, and an unauthenticated
admin read was rejected with HTTP401. On the post-grant client's normal platform
and account sign-in, the fixture's authenticated WebAPI returned an empty
`service` list and the active RoI row in its `unified` list. The gameplay account
remained non-admin. Before these two explicitly marked manual probes, the
provider had logged no native entitlement or Commerce requests during sign-in.
Redacted proof is `roi-provider-entitlement.json` beside this note.

The Go platform adapter does not currently fetch provider entitlements, and the
generated installation document has no source-qualified native
`content.entitlements` rows. The independent metadata/ownership audit is
`roi-entitlement-model.md`. An authoritative local provider row cannot fill that
missing association by itself; no speculative metadata or ownership cache
projection was added for this trial.

## Native result and retained fixture

The fixed post-grant run again displayed “Requires Rise of Iron” for King of
the Mountain. Ordinary Cross opened the Destiny: The Collection purchase/code
screen; it did not create an activity session or enter a mission. The controller
worker dismissed that screen normally and stopped its client/game server. The
rank, equipment, talents, progression and binary matched the pre-grant fixture.
Native proof is in `roi-owned-playthrough-after.json`, `roi-owned-king-after.png`
and `roi-owned-king-cross.png` beside this note.

Each run made three `sceAppContentGetAddcontInfoList` calls and recorded only
locally determined offer keys `0xE0000001` and `0xE0000002`. Across the entire
post-grant sign-in/King/Cross trial, the provider logged exactly two entitlement
queries, both the explicitly marked manual probes, and zero Commerce queries.
The game did not issue an observed provider entitlement query. The supported
private unified grant therefore remained separate from the native AppContent
and registered-SKU ownership path in this configuration. Adding a Taken King
row would not test the explicit prerequisite meaningfully before a native
unified lookup/association is established, so no additional grants were made.

The user requested retaining this exact local entitlement-state fixture. Its
private persisted provider directory is under the retained lab's
`roi-access-source/provider-provision-20261201/platform`, with a consistent
private backup named `provider-granted.sqlite`. It contains exactly the one
active RoI row and the ordinary grant audit entry. The gameplay account remains
non-admin. The original provider's account row/configuration compare unchanged
with their pre-trial snapshots, and its entitlement table still has zero rows.

After the trial, the cloned configuration disabled `AdminApiEnabled` and restored
the active `AdminsList`/`AdminApiKey` values to their original empty values. A
normal readiness check confirmed the platform/WebAPI listeners were live while
the admin listener on31350 was absent. The clone was then stopped. Both original
and cloned provider/catalog container pairs are stopped; no trial still needs
them. The disposable operator's credential/configuration remains protected in
the ignored private directory, outside Git, for deliberate rollback only.

For normal rollback, briefly enable that operator configuration inside the same
private namespace, obtain a normal admin bearer, and issue
`DELETE /admin/v1/users/1/entitlements?title_id=CUSA00219&service_label=0&label=DESTINYRISEIRON1`.
Read back the fixture's list, then disable management and stop the pair again.
Do not restore the entire original provider DB to revoke this one isolated row.
Reusing the granted fixture requires starting its cloned provider/catalog pair
and pointing the owned client/server wrappers at that provider namespace; URLs,
the gameplay identity and the entitlement tuple remain the retained values.

## Subsequent authorized metadata-fixture design

The next explicit authorization permits a provider-backed, per-profile virtual
add-on metadata fixture after the empty native list and current 1.33 consumer
are qualified. This is a new sandbox experiment, separate from both the failed
provider-only comparison above and an original signed Store add-on.

Source review confirms that `LoadAddonFolder` inserts an entry after reading
`CATEGORY=ac` and the official `CONTENT_ID`, then sets status4 (`Installed`).
It attempts to read the optional key afterward; an absent key only logs a
warning. Enumeration therefore does not require a key or payload in this
emulator implementation. `GetEntitlementKey` and `AddcontMount` are separate
interfaces. Their behavior has not been changed by this design.

`tools/ps4/provider_addon_fixture.py` now reads the exact active unified row and
its ordinary operator audit without modifying the provider. It rejects wrong
title/service/label/type, inactive/expired/consumable rows, an admin gameplay
identity, absent audit and an existing output tree. Its only generated asset is
a PSF1.1 `param.sfo` with the two public loader fields; there is no key, license
archive, payload or game-check change. The output is selected only by a copied
profile's add-on directory setting, keeping ordinary profiles unchanged.

Five focused authorization/namespace/isolation tests passed locally and on
epyc2 (0.065s/0.033s). They also verify that the input DB bytes remain unchanged
and the output contains only that public metadata file. Actual loader parsing
and the native ownership/King result remain acceptance boundaries for the next
observer run. The fixture has not yet been generated pending the static 1.33
label/offer/status contract. If a key or mount is subsequently requested, stop
and report that boundary rather than creating a key/payload or altering a
return value.

The completed empty-list observer then established the actual zero-result
contract. The static 1.33 consumer split was also recovered: status0 requests
an entitlement key, while status4 mounts the add-on and opens `offer_key.txt`.
The latter reads at least eight ASCII hex bytes and requires a `0xB` high
nibble. This establishes a further data boundary; no such file is supplied by
the metadata fixture.

The coordinator explicitly authorized one native metadata-only boundary trial
despite that expected mount/read. The generator checked the retained active
grant/audit and created the isolated fixture. Its sole file is 116 bytes,
SHA-256 `fcdd3a8bf8fceb0cafe039e281e5b87b7c24e43ce4fedc6863062b642be29595`.
The fresh copied profile is `roi-appcontent-metadata`; its only parsed setting
change is `General.addon_install_dir`: empty to `/trial/virtual-addons`. The
source profile and provider DB compare unchanged. Redacted generation/profile
proof is `roi-provider-addon-fixture.json` beside this note. The file is a
frozen sandbox representation of the checked grant, not live synchronization;
remove the override or revalidate/regenerate if that grant changes.

The controller owner received the exact paths, setting difference and public
metadata hash for its observer binary. The next trial may observe normal mount
and the missing-file result, but must not create `offer_key.txt`, a key/license,
or a payload or alter a return value to advance ownership. An initial search
of the already-installed game tree found no `offer_key.txt` filename. Further
source inspection is independent of the native result.

The original supplied ZIP central directory was then checked independently
without extracting or fetching any payload. None of its 2,124 entries has the
exact or related `offer_key` filename. That check and the installed-tree absence
are retained in `roi-offer-key-inventory.json` beside this note. They establish
the absence of a directly supplied mounted file, not a guess about every Tiger
resource's internal contents or a fabricated replacement value.

The native metadata observer accepted the generated PSF through the unmodified
loader: registry count 1, service 0, `DESTINYRISEIRON1`, status 4. The normal mount
returned success at `/addcont0`; `sceKernelOpen('/addcont0/offer_key.txt',0)` then
returned `0x80020002`/ENOENT. No key call had occurred at that milestone. This
qualifies the public enumeration/profile integration and the exact missing-file
boundary; it does not establish an owned expansion.

In parallel, the exact installed purchase definition was recovered at native
row 242: `purchase.entitlement_rise_of_iron`, public hash `0x1b927010`, offer key
`0xe010002e`. It is separate from upsell key `0xe0100032`. Those public source
identities were added to the fixture report; no entitlement-key bytes, installed
payload or SDK/game return value were generated or changed from them. The
remaining King ownership join is being audited before any further integration.

## Authorized provider-backed NoExtraData integration

The completed static join established that the actual King requirements include
runtime flag6029; the source RoI purchase definition grants that same flag.
Native account-offer slot254 is a downstream representation of it, not a grant
producer. No cache field was seeded. The independent supplied libc parser also
confirmed the buffer format: native formats all 16 bytes as 32 hex characters,
skips leading zeroes and accumulates unsigned64, saturating on overflow. The
correct sandbox encoding of the public purchase identifier is a zero-padded
16-byte big-endian value. ASCII or little-endian encodings do not work.
The final independent contract SHA-256 is
`5a0bbf2c8a8ce252de9a04e320fa2ff5cd9e40e034e22fb14797197851030803`.

The coordinator then explicitly authorized this local emulation representation
from the already-authoritative supported provider grant. The generic emulator
feature is retained as
`patches/shadps4/0002-local-entitlement-configuration.patch`; its exact source,
binary and validation provenance is
`progress_logs/patch_manifests/ps4-appcontent/local-entitlement-configuration.patches.json`.
No game executable, licensed payload, protected retail key, RIF or server
ownership cache was generated or modified.

The opt-in input is the copied profile's `UserDir/local_entitlements.json`.
Absent input leaves the ordinary loaders unchanged. The decoder validates its
version, title, linked service, bounded label, lifetime, NoExtraData/status0 and
complete hex buffer. Real installed/license entries take precedence. A
configured no-extra-data row has no mountable payload. Its normal key getter
uses the same stored-row copy as existing entries. Neither raw key input nor
JSON parse diagnostics are logged.

`tools/ps4/provider_entitlement_config.py` requires the existing active operator
grant/audit and the final independent purchase/parser contract before creating
this local snapshot. It derives the public purchase-number representation;
it does not claim to recover a retail protected key. Nine Python namespace,
authority, source-join and binary-encoding controls passed. The production
decoder's standalone C++ tests passed with g++14/C++23 and
`-Wall -Wextra -Werror`. The complete SDK Release target built successfully.
The exact feature patch passed reverse-application checking against that tree.

The new copied trial is `roi-appcontent-provider`, sourced from the original
empty-list observer profile. Its ordinary `config.json` is byte-identical,
including an empty add-on directory; only the private opt-in JSON was added.
The source profile and provider DB are unchanged. Its config hash is
`ce34cccd71fb2fff4b73cd7aa34ab7b9405be96a6f77bb727acd5133ec98a3bd`;
the uninstrumented feature binary hash is
`365926bfe79c67262df864bf654fae975c0e85059fb9c93e3e6ed12557a191b1`.
Redacted generation/provenance is `roi-provider-appcontent-integration.json`.
The controller owner received the source/build lease for a scoped, public-only
observer overlay and the actual status0/key/client-offer/King launch trial.

The preceding Installed4 profile was restored byte-for-byte to its original
configuration, with the public metadata/report retained for reuse. After the
NoExtraData trial, remove its opt-in JSON from the active copied user directory
and retain the private snapshot/report outside that active path. Default
profiles remain unmodified.

## 2026-12-01 17:57 UTC — native NoExtraData producer accepted, downstream gate retained

The public-only observer returned the sole service0 `DESTINYRISEIRON1` row
with status0. The unchanged client called its normal GetEntitlementKey API,
received success and logged the public purchase identifier `0xE010002E`.
This establishes the binary encoding and normal category4 producer; no raw SDK
buffer was logged. The observer binary SHA-256 is
`c5b1a43c8189f451c68cd357b72359604854577c31ef5953cda4f5837cea6af5`.
The exact feature source/default binary were restored before the observer run.

The native King tooltip nevertheless remained “Requires Rise of Iron” and
“More Info”; no activity launched. Read-only public logs distinguish this
from an entitlement missed only at boot: the initial local enumeration was
swallowed before signon, but after investment sign-in/ownership authority2
the client enumerated again, recorded `E010002E`, sent a purchased-offers
request, received its response, and returned to idle. The next source boundary
is that ordinary BAP refresh and downstream purchase-definition processing.
The controller owner and campaign/catalog workers are inspecting it; no server
offer cache, game check or extra grant was changed.

SDK inspection found the ordinary count/fill list calls and 24-byte
label/status row consistent with the actual consumer. Init uses the pre-existing
EntitlementUpdate event and normal mutex-protected queue; post-signon refresh
already occurred, so no speculative event change was made. The copied profile
opt-in remains active only while its controller-owned trial remains live;
restoration will be recorded after that owner confirms teardown.

## 2026-12-01 18:08 UTC — separate Taken King prerequisite fixture

The coordinator explicitly authorized a second source-qualified local grant
for the actual Taken King prerequisite, preserving the single-RoI comparison.
The official US product is
[Destiny: The Taken King](https://store.playstation.com/en-us/product/UP0002-CUSA00219_00-DESTINYTAKENKING/).
Installed purchase row30/public78e1f4b5, `purchase.entitlement_r1_s4`, key
`E010000C`, grants account slot249/runtime5021; its authored fanout also includes
slots219/220 for the older expansions. Each reported purchase still requires
its own authority; RoI does not imply Taken King.

A second provider copy, `provider-prerequisites-20261201`, received only the
normal operator PUT for service0 unified `DESTINYTAKENKING`, after verifying
the preserved active RoI grant. The response changed the copy from one to two
active grants; ordinary audit IDs are RoI2 and TakenKing3. Gameplay UID1 remains
non-admin. The copied management configuration was restored disabled after
logout; ordinary platform/WebAPI listeners were ready and management31350 was
closed before stopping the copy. Original services, the original player record,
and the prior single-grant copy remain untouched. The redacted authenticated
readback is `roi-provider-prerequisite-grant.json`.

The generator now has explicit `--include-taken-king` and
`--offer-projection-contract` arguments. Both audited active grants and exact
independent native purchase/flag joins must validate before any file is written.
Twelve Python controls pass locally and on the remote host, including absent
prerequisite audit, wrong native offer/flag, namespace isolation, no provider
mutation and the binary encoding negatives. SQLite readers now close explicitly.
The generic SDK feature/default binary are unchanged.

The separate copied profile is `roi-appcontent-prerequisites`, with unchanged
ordinary config/add-on directory and only the private two-row opt-in JSON. Its
SHA-256 is `a0dcad445ae88ab7827da08ee725d7a489c4a0bb4f75ec456dd2e0c94c109497`.
The controller owner received the stopped provider/catalog names
`d1ps4-roi-prerequisite-provider` / `d1ps4-roi-prerequisite-localcatalog`; full
redacted generation proof is `roi-provider-prerequisites.json`. The preceding
`roi-appcontent-provider` opt-in remains intact by coordinator instruction for
reusable comparison, despite the observer trial having stopped.

The ordinary C15 refresh was independently decoded without printing its private
credential field: packed field2 contains the three public keys
`E010002E,E0000002,E0000001`; field3 holds opaque platform credentials. The
server's old response was only C16 status00c8 with no account resource update.
Exact native low-kind3 decoder102bc20 subtracts bias1 after reading width2,
so true decoded2 requires raw3. Its independent source/refresh evidence is
`roi-bap-offer-refresh-contract.json`. No strict retail capture ordering of
field14 versus C16 was recovered: the native C16 callback reads neither cache
nor response payload. Publishing resource state before success acknowledgement
is a conservative delivery choice.
