# 2026-12-01 provider-backed public metadata observer

This is a separately authorized local sandbox experiment after the
[empty-registry observer](roi-appcontent-observe.md), not evidence of retail
add-on content supplied by the existing installation. The access worker's
generator required the retained active provider grant and official product
identity. It created only a 116-byte `sce_sys/param.sfo`, containing `CATEGORY=ac`
and the official content ID. There was no `offer_key.txt`, license, key or other
payload. [Fixture report](roi-appcontent-metadata-fixture.json).

The fresh `roi-appcontent-metadata` profile copied the preceding observer's
profile. Its only configuration difference was `General.addon_install_dir`,
from empty to `/trial/virtual-addons`. The sole file under that tree was
`CUSA00219/DESTINYRISEIRON1/sce_sys/param.sfo`, SHA-256
`fcdd3a8bf8fceb0cafe039e281e5b87b7c24e43ce4fedc6863062b642be29595`.
The same server/game, level-40 Hunter and equipment were retained. Read-only
comparison after teardown confirmed unchanged character rank, items, equipment,
talents and progression.

The separate observer adds public mount/key return logging and public
`/addcont*` open-path/result logging to the prior enumeration probe. The
[logging patch](roi-appcontent-metadata.patch) and
[build provenance](roi-appcontent-metadata-provenance.json) preserve its exact
scope. API branches, output writes and return values remain unchanged. No key
buffer or file contents are logged. Observer and restoration builds passed;
original AppContent/filesystem source and default emulator hashes were restored
before launch and verified again at teardown.

## Actual native boundary

Initialization succeeded and recognized one local metadata entry for service 0.
The registry count stayed one after processing linked service 1; that is a
cumulative count, not a second entry. Before ordinary King tooltip hover, eight
enumeration calls all requested service 0 and returned success `00000000` with
a hit count of one. Four count-only calls returned no array rows; four fetches
returned exactly `DESTINYRISEIRON1`, status **4 / Installed**.

| Calls | Capacity | Pointer present | Hit count | Returned rows | Guest return PC |
| --- | ---: | --- | ---: | ---: | --- |
| 1, 5, 7 | 0 | no | 1 | 0 | 004bc0f7 |
| 2, 6, 8 | 1 | yes | 1 | 1 | 004bc142 |
| 3 | 0 | no | 1 | 0 | 004bbea8 |
| 4 | 1 | yes | 1 | 1 | 004bbed8 |

The normal next calls were observed directly:

1. `sceAppContentAddcontMount`, service 0 and label `DESTINYRISEIRON1`, returned
   **00000000** and mount point **/addcont0**.
2. `sceKernelOpen("/addcont0/offer_key.txt", flags=0)` returned
   **80020002 / ENOENT**.
3. There were **zero** `sceAppContentGetEntitlementKey` calls.

Thus the installed-data branch really mounted the metadata directory and then
failed at the absent public file. No file was created to advance that branch.
The catalog worker's independent build-56578 analysis joins status 4 to this
mount/file path, and status 0 to the distinct entitlement-key path. Their
existence does not prove either branch supplies the purchase flag in this trial.

The [native tooltip crop](roi-appcontent-metadata-king.png) still shows
**Requires Rise of Iron**, with Cross **More Info**. The last real native state
was **setup:orbit**, with no King activity/world admission. The
[decoded result](roi-appcontent-metadata.json) and
[public-only call log](roi-appcontent-metadata.txt) preserve every return,
public label/status and exact open failure, with final private source-log hashes.

## Restoration

The client, game server and copied provider/catalog are stopped; original shared
services remain stopped. Source/default emulator restoration was verified before
the source/build lease was handed to the access worker for a later, separately
scoped experiment. The access worker owns restoration of the temporary profile
configuration. The public metadata file remains only in ignored trial state;
it is not a license or complete installed DLC package.

A later read-only check verified that the temporary profile's
`General.addon_install_dir` had been restored to its original empty value.
