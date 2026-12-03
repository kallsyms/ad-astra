# 2026-12-01 — Orbis entitlement model audit

This read-only audit accompanied the access worker's supported local-provider
comparison. It made no provider grant, client patch, license artifact or account
cache change. The access worker owns provisioning and the assists worker owns
the emulator. Their trial result is separate from the source boundaries below.

## Ad Astra's current model

`v2/internal/shadnet/client.go` redeems a real OAuth authorization code and
verifies the token's account subject, audience and expiry. `Identity` contains
user ID, online ID, client ID and expiry. Neither that client nor
`v2/internal/http/orbis.go` retrieves provider entitlements or imports an
entitlement list into investment state.

The account-facing Sandbox allowlist is in
`v2/internal/debugapi/requests.go`. It exposes owned inventory, character,
quest/bounty and progression operations; there is no entitlement or platform
offer grant operation. Its event route accepts only item grant/equip/move and
rejects arbitrary packet/event injection. Character unlock flags are character
progression, not a platform ownership model.

`account_offers` is a separate trusted legacy two-bit cache. Its capacity is
256 entries, absence is retained, and the first update requires a complete
trusted baseline. `UpdateAccountOffers` has no production caller; explicitly
identified demo seeds and source-qualified
quest flags have their own bounded persistence paths. None fetches a shadNet
grant. A cache row cannot substitute for platform entitlement evidence.

The native account projector has one verified cross-build cache join: existing
Full Purchase public hash `276016ec`, old slot 16, maps unchanged to native
slot 13 in the 512-slot native field. Other entries are absent. There is no
verified Rise of Iron provider-grant-to-cache mapping and no new projection was
implemented in this audit.

The installed package-registration document is another separate namespace.
`tools/ps4/package_catalog.py` selects active installed package revisions and
their dependencies; the normal signed content registration describes those
files. The SignOn/authentication path and a package's presence do not establish
the local account's ownership of an expansion.

The supplied native `install.pb` and `orbis.pb` were decoded individually:
both contain 1,307 package records and one GUID, with no entitlement records.
Their different GUIDs identify generated local views. `internal/manifest` can
preserve explicit entitlement metadata, but its current platform-license model
decodes the PS3 branch; no authentic 1.33 entitlement ID/product/license
association was supplied to native generation. This is a descriptive
registration gap, independently of the provider grant and ownership decision.

## Supported local-provider API

The inspected shadNet revision is
`a53dad52ae04aba321e62bcff8dc3743ba3e4814`. Its `src/admin_api.cpp` explicitly
states that operators grant entitlements because this provider has no store.
Authenticated `PUT /admin/v1/users/<id>/entitlements` accepts a title serial,
service label, entitlement label, `service` or `unified` type, dates and optional
consumable counters. It sets the owning user, records `granted_by`/`granted_at`,
updates the entitlement model and writes an audit entry. This is a supported
local-provider grant, distinct from a Sony license file.

Its `src/webapi/webapi_routes_entitlements.cpp` exposes authenticated
`GET /v1/users/me/entitlements` and per-label lookup. The result is scoped to
the authenticated user's current title and requested service label; list
requests can filter `service`/`unified`. This supported provider path does not
establish which path the particular game uses to qualify a specific expansion.

The official product is
[`UP0002-CUSA00219_00-DESTINYRISEIRON1`](https://store.playstation.com/en-us/product/UP0002-CUSA00219_00-DESTINYRISEIRON1).
The product page identifies Rise of Iron and its Taken King prerequisite. The
installed AppContent header defines a 17-byte unified-entitlement label buffer
and a content-ID suffix starting at byte 20, giving the 16-character product
label `DESTINYRISEIRON1`. A correct product label alone is not a demonstrated
native consumer or a BAP field mapping.

## Native consumer boundary

At inspected shadPS4 revision
`11557f2eb60b3b00712c8887c30852de7615d6df`,
`src/core/libraries/app_content/app_content.cpp` builds its add-on list from
installed add-on SFOs and license inputs, or its normal RIF/IDX loader. The
enumeration and entitlement-key calls read that loaded list. That loader does
not consume shadNet's entitlement database. No synthetic add-on/SFO/RIF or key
was created to bridge the two paths.

The actual installed ELF independently contains the native WebAPI list path
`/v1/users/me/entitlements?service_label=%u`, the appended
`&entitlement_type=service`, and per-label lookup. These strings establish an
implemented service-entitlement request path; they do not prove that it is the
Rise of Iron unified-license consumer. The access/assists comparison must keep
the game binary and player state fixed to test the supported provider grant.

An earlier label for source `80a5ffcf / 8080193b` was misleading: its 124 rows
point to `8080171c` vendor definitions. Three independently extracted children
confirmed this, matching the existing `notes/quest-reward-execution.md` model.
It is not a platform-offer or SKU entitlement registry.

Source hashes retained for this audit:

| File | SHA-256 |
| --- | --- |
| shadNet `src/admin_api.cpp` | `e3827a354f24939f5101dd160ff38dc9977eddc2b15603a295500b4400da3cd6` |
| shadNet `src/webapi/webapi_routes_entitlements.cpp` | `6847420c314b602ca9f0e9f0b13b94e7981194fafe096af92b921bfd7fd5fdb0` |
| shadPS4 `app_content.cpp` | `9f3b8e17e5bdf1f00ba8f2235101d80b981d7354a6e6108a191e5502773afc3b` |

The absence of an Ad Astra projection is factual. Whether the normal provider
grant changes this client's expansion gate is the separate controlled trial;
no cache value is inferred or written while that consumer remains unqualified.

## Supplied ZIP central-directory check

The original existing `destiny-1.33.zip` and its sparse central-directory cache
`zip.index` agree byte-for-byte over the 341,483-byte metadata suffix. Both list
2,124 entries: 2,119 files and five directories under `extras/` and
`patch-01.33-CUSA00219/`. Only the central directory was inspected; no archive
member was extracted and no large payload was fetched again.

The only SFO filename is `patch-01.33-CUSA00219/sce_sys/param.sfo`. There are
no `.rif`, `.idx`, license, addcont or entitlement-named members and no nested
ZIP/RAR/7z/tar/gzip archive. The manifest-named members are the checksum list
and Tiger `ps4_shared_manifest_*` packages, which are engine asset tables,
not an original CDN registration message. This filename audit does not inspect
every embedded asset or claim that an unrelated console license exists.

Exact counts, offsets, metadata and filename-list hashes are retained in
[`roi-zip-entitlement-inventory.json`](roi-zip-entitlement-inventory.json).

## Public registration recovery addendum

The installed executable, original SFO, signed SKU file, retained native logs
and supplied archive filenames were checked for original CDN locators. The SKU
logs retain base content version `52553-6-2940354`; they do not supply the final
registration GUID/filename. Both existing native `.pb` catalogs are generated
package-only views. The public package mirror's "View Manifest" is a list of
2,105 engine filenames, not a product/license registration message.

A [2014 first-person proxy record](https://www.bungie.net/en/Forums/Post/66447054)
supplies a genuine PS4 beta CDN locator. The publisher still serves its
6,475-byte response, and the existing PS3 51273 control still matches its tracked
SHA-256. Those controls demonstrate CDN reachability; neither establishes a
56578 entitlement association. The Internet Archive prefix query returned an
empty result on retry. The inspected Common Crawl collections yielded no
matching record. No large archive payload was downloaded.

The original preservation project's
[content investigation](https://raw.githubusercontent.com/p3n1cillin/d1reimagined-source/2942b70dc8a0a5a2a2095c659ec735f38cf32e35/ps4/design/content-and-packages.md)
also distinguishes the missing CDN registration from the public investment
definition database. Its
[older entitlement analysis](https://raw.githubusercontent.com/p3n1cillin/d1reimagined-source/2942b70dc8a0a5a2a2095c659ec735f38cf32e35/ps4/design/signon-and-entitlement.md)
separates descriptive manifest entries, temporary SignOn ownership and local
AppContent enumeration; its offsets belong to 01.29 and were not copied to
01.33. A guessed offer key, package namespace, license branch or ownership flag
was not substituted for the missing source association.

The bounded search results, URLs and hashes are recorded in
[`roi-registration-recovery.json`](roi-registration-recovery.json). No genuine
matching registration was recovered, so native generation and ownership
projection remain unchanged. The strict supported-provider A/B is recorded by
the access/assists owners; it likewise did not make King launchable.

## December 1 addendum — comparison with the 01.29 emulator

The upstream researchers worked backwards from the same Rise of Iron purchase
prompt. Their 01.29 client used the SignOn offer list during package
registration, then switched to the locally enumerated add-ons before entering
orbit. Their emulator's entitlement-key getter returned zeroes. [Upstream
SignOn and entitlement study](https://github.com/p3n1cillin/d1reimagined-source/blob/2942b70dc8a0a5a2a2095c659ec735f38cf32e35/ps4/design/signon-and-entitlement.md)

I checked both retained 01.33 console logs for the two AppContent calls.
The successful pre-grant baseline (`roi-playthrough-baseline`, SHA-256 prefix
`3451d6737f72`) and post-grant trial (`roi-playthrough-owned`, prefix
`345207ed8557`) each logged three add-on list calls and zero entitlement-key
calls. Both functions log on entry in our emulator build. Its key getter can
return the stored key for a matching installed add-on. In these trials the
game never asked it for one. The outstanding diagnostic is the actual list
of labels and install statuses returned for a normally installed expansion
on this title/profile. The existing call logs do not contain those list results.

## December 1 addendum — exact 56578 AppContent ownership contract

This static pass used the supplied 01.33 executable and C library, rather than
transplanting 01.29 addresses. The original executable SHA-256 is
`8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660`.
The previously normalized `image-no-sections.elf` is
`672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`;
both PT_LOAD segments compare byte for byte. Ghidra was unavailable on the lab
host, so the pass used SCE import/relative relocations, ELF unwind boundaries
and Capstone. No executable or client memory was modified.

The compact, validated evidence is
[`roi-native-ownership-contract.json`](roi-native-ownership-contract.json).
[`orbis_ownership_contract.py`](../../tools/ps4/orbis_ownership_contract.py)
reproduces it from the executable, installed extracts and `sce_module/libc.prx`.
The artifact preserves import NIDs, GOT/PLT addresses, native function hashes,
selected consumer instructions and package resource hashes. Addresses below
are ELF virtual offsets. The observer's guest return PC `0x4bc0f7` joins
RVA `0xbc0f7` with load base `0x400000`.

The SDK row is 24 bytes: 20 bytes of label storage followed by a 32-bit status.
The native client has two separate consumers:

| Source row | Native consumer | Ownership input | Published category |
| --- | --- | --- | --- |
| `NoExtraData=0` | `0xbc0a0` | Passes the row's label and service to `sceAppContentGetEntitlementKey`; formats all 16 returned bytes as 32 hexadecimal characters, parses base16, and accepts the low 32 bits only with high nibble `E`. | `4`, used by orbit ownership |
| `Installed=4` | `0xbbe60` → `0xbbd50` | Mounts the add-on, opens `<mountpoint>/offer_key.txt`, reads up to ten bytes, requires at least eight, and parses the first eight ASCII characters as a `B…` hexadecimal number. | `2`, separate installed content |

The status0 producer does **not** look up a product label in an investment or
manifest table. The label identifies the SDK key request; the returned bytes
carry the ownership number. `0xbc3a0` publishes that number to category4.
The orbit state machine `0x59f520` explicitly iterates category4, obtains each
number through handle accessor `0xb8170`, and fills the local offer array
`0x26bd5f8`, count `0x26bd6f8`. Checker `0x5a03a0` uses the SignOn list only
while authority `0x26bd6fc` equals1; otherwise it scans the local array.
An installed metadata row cannot replace the status0 key consumer.

The numeric parser was independently qualified against supplied `libc.prx`,
SHA-256 `c464526471be636de799780112d7f2f91e57164e75a8d53d1117d480d6203937`.
Import NID `zlfEH8FmyUA` resolves to the library's export at `0x1b590`, which
calls the parser at `0x1b340`. It skips leading ASCII zeroes, accumulates in a
64-bit register, and returns `UINT64_MAX` on overflow. Consequently ASCII
`E010002E` placed directly in the SDK buffer would be converted to hexadecimal
ASCII codes and does not represent the desired number. A zero-padded binary
16-byte big-endian representation encodes the descriptive number correctly;
this observation does not recover a retail entitlement key.

### Installed Rise of Iron and King join

Client investment root `80a58001` / class `80801750`, field `+0x2f8`, names
`80a63a79` / class `80801822`. Its typed `80801944` array has 266 rows of
40 bytes. Row242, file offset `0x2600`, is public hash `1b927010`, symbol
`purchase.entitlement_rise_of_iron`, with offer key **`E010002E`** at row+16.
Its packed flag operand is `0002178d`. Row252 is the separate symbol
`upsell.rise_of_iron`, key `E0100032`; the upsell key must not be substituted
for the purchase key.

King's normal Director node387 / public hash103493304 resolves to descriptor
`0x23448` in `80a63a73`. Descriptor+`0x40` points to requirement root `0x69e80`.
Both requirement vectors contain an exact one-step `80801776` expression:
opcode1, flag6029 (`0x178d`). The same flag is listed by the RoI purchase row.
`80a5ffcd` record6029 names public flag `a40a00fd`, scope2, source254;
`80a5ffcc`'s account-offer array slot254 independently confirms public
`a40a00fd` → runtime6029. These are descriptive source associations, not
authorization to invent an account cache or platform license.

### Observed empty list and installed metadata control

The observer owner measured initialization success with an empty registry, then
five list calls through character sign-in, all service0, return0 and hit count0.
The two actual title services were primary `UP0002-CUSA00219_00` and linked
`UP0002-CUSA05042_00`. No key or mount request followed. This supersedes treating
the earlier three log lines as a fixed call count.

The separately authorized metadata-only control enumerated
`DESTINYRISEIRON1` as Installed4. The native client mounted `/addcont0`, then
`sceKernelOpen('/addcont0/offer_key.txt', 0)` returned `0x80020002` / ENOENT.
There was no `GetEntitlementKey` call. This directly matches the installed
branch. The original ZIP inventory and extracted tree contain no such file;
no payload or `B…` key was supplied.

The coordinator subsequently authorized a distinct, opt-in local emulator
representation of the already audited private-provider grant. Access owns its
generic SDK configuration and provider generator. The exact installed purchase
number and the qualified binary encoding can support that local representation;
they do not constitute a recovered retail protected key or publisher license.
This static lane made no server cache grant, provider mutation or emulator
behavior change. The native acceptance of that new local representation remains
the controller owner's separate observation boundary.

### Static validation and retained private analysis

The exporter passed against the original and normalized executable, installed
investment resources and supplied C library. Six real-source mutations were
rejected: substituting the upsell key, changing the purchase-table root,
changing the account source flag, removing King's RoI requirement, replacing
the status0 comparison with status4, and supplying an unqualified image.
[`roi-native-ownership-validation.json`](roi-native-ownership-validation.json)
records the results against the exact contract artifact hash. Python compilation
and `git diff --check` passed.

Private bulk disassembly remains under the assigned `roi-catalog` lab directory:
`ownership-producer.json`, `ownership-installed.json`, `ownership-orbit.json`,
`ownership-handles.json`, `ownership-manager.json`, `ownership-consumers.json`,
`ownership-king-consumers.json` and `ownership-libc-parser.json`. Reproduction
requires the supplied installation; no executable, library or raw resource
payload was copied into Git. The installed definitions distinguish the two
purchase numbers and expose a reproducible native boundary; they do not prove
which protected retail credential Sony would return for an original license.

The useful corrections were concrete: counting log entries did not reveal the
SDK's empty result, an Installed row selected a mounted-file consumer rather
than the entitlement iterator, and the apparent hexadecimal string path still
required checking the native formatter and library parser. Future entitlement
preflight should retain list arguments/results and qualify the exact parser
before constructing a local metadata or SDK fixture. No repeat gameplay run
was needed for this static lane.

## December 1 follow-up — SDK ownership and investment prerequisites

The authorized local SDK projection subsequently succeeded: the unchanged client
enumerated status0, accepted the ordinary key getter result, and recorded local
offer `E010002E` after authority2. It then sent the purchased-offers request and
received its response. King still displayed **Requires Rise of Iron**. This
falsifies the hypothesis that successful SDK enumeration alone populates the
Director prerequisite cache; it does not invalidate the key/encoding contract.

The missing stage is now source qualified. `808018c7` account field14 has decoded
offset `0x5428` and nests `80801807`; its 512-entry byte cache starts at account
`+0x5430`. Investment interface slot `+0x298` calls `0x25f750`, which resolves
client root `+0x528` to `80a5ffcc`'s second array. In unlock source dispatcher
`0x28bc60`, source case3 selects `0x28be84`; instructions `0x28bec0..0x28bed4`
copy each account cache byte at `0x5430 + source_slot` to the merged flag's
runtime index. The RoI source is slot254 → flag6029. This loop does not call
the local ownership manager or synthesize a cache value from its key list.

Flag leaf `0x28cfe0` returns true exactly for decoded byte2. The independently
qualified native scalar decoder at `0x102bc20` reads the descriptor's width,
subtracts its bias at `0x102bc38`, and stores the byte at `0x102bc3a`.
`80800302`'s descriptor at `0x1308050` has width2 and bias1. Therefore decoded
true2 requires **raw wire3**; raw wire2 means decoded1 and remains false.
Access preserves the independent decoder and response callback evidence in
[`roi-bap-offer-refresh-contract.json`](roi-bap-offer-refresh-contract.json).

Campaign's normal-route review found outer BAP request `0x0015`, not a generated
request: protobuf field2 contains the local offer numbers and field3 contains a
credential. The live request included `E010002E`, `E0000002` and `E0000001`.
The existing server only acknowledged it with bare status200 and published no
account resource. The native response callback only completes the refresh state;
it does not copy ownership into the account cache. Campaign owns the separately
authorized normal handler and provider validation; no cache was written by this
static lane.

### Exact mappings and independent authority

[`roi-native-offer-projection.json`](roi-native-offer-projection.json) contains
35 installed non-upsell, non-test purchase definitions with scope2 account
targets, exact definition/operand/metadata/source offsets and source hashes.
It also contains 250 public-identity joins to the original PS3 source table,
preserving the existing trusted wire values. The export is descriptive data,
not permission to grant every listed offer.

| Offer key | Installed symbol | Native source slots → runtime flags |
| --- | --- | --- |
| `E0000002` | `paid.tier` | 12 → 834 |
| `E0000001` | `full.sku` | 218 → 2668; 13 → 835 |
| `E010000C` | `purchase.entitlement_r1_s4` | 249 → 5021 (Taken King); 219 → 2669 (Dark Below); 220 → 2670 (House of Wolves) |
| `E010002E` | `purchase.entitlement_rise_of_iron` | 254 → 6029 |

King's other requirements are flag2566 / public `5f3d6b7e`, displayed as
Level40, and flag5021 / public `78e1f4b5`, displayed as The Taken King.
The former has no persisted source mapping; the latter is native account slot249.
The original PS3 identities are TTK slot248, Dark Below slot222 and House of
Wolves slot223. Read-only checks of both the current provider trial game DB and
its observer source found raw2 at all three positions, decoded1 false. Full
Purchase slot16, paid-tier slot15 and base-bundle slot221 were raw3, decoded2.
There was no already-owned TTK state hidden by the native projection.

The RoI claim and TTK claim require **separate authoritative provider grants and
separate unchanged-client reports**. RoI `E010002E` must not imply TTK
`E010000C`, even though King requires both. The coordinator separately
authorized access to provision TTK through the supported private provider API;
server projection must wait for the client's actual `E010000C` report and its
validated provider authority. Existing trusted legacy states may be translated
by public identity without promoting raw2 to raw3. Other source-table entries
remain unavailable unless their own authority is established.

The minimal source-faithful experiment is to observe the normal purchased-offers
request, its verified per-offer authority, the ordinary account field14 delta,
and the decoded bytes/merged flags for native slots249/254 and flags5021/6029.
This separates receipt delivery and cache refresh from SDK ownership, without
patching checks or manufacturing a cache baseline. The controller owner retains
the native trial and its own read-only probes.

Final follow-up validation passed: all 35 definitions and 250 legacy joins;
the four explicit key fan-outs above; upsell/test exclusion; separate RoI/TTK
authority policy; preservation of existing false legacy states; and rejection
of a corrupted source mapping. Results are in
[`roi-native-offer-projection-validation.json`](roi-native-offer-projection-validation.json).
Related focused `TestAccountOffers*` and
`TestOrbisBaseGameOfferUsesVerifiedSparseNativeSlot` passed in the assigned
private checkout (DB0.364s, BAP0.281s). Four related JSON artifacts parsed,
the extractor compiled, and `git diff --check` passed. No controller or cache
mutation was used for this validation.
