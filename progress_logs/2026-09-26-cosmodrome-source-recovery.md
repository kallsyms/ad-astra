# September 26: Cosmodrome source selection recovery

The apparent missing/corrupt Cosmodrome source was an offline package selection
error. No alternate install, game modification or emulator run was needed.
The historical `2026-09-26-destination-content-integrity.json` accurately records
an incompatible *all-installed union*. It does not establish corruption of the
active1.24 content. This supersedes that log's unresolved source-blocker diagnosis.

## Independent selection evidence

The tracked signed manifest `captures/ps3/content/cdn-manifest-51273.pb` has
SHA256 `71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
Its adjacent HTTP headers identify the51273 response, downloaded May28,2026,
Last-Modified July27,2016. Decoding the855 field3 package registrations gives
Cosmodrome025c/0265 revisions0–2, Moon02a6 and Mars0280 revisions0–3,
Venus03f0 revisions0–2, and investment012f revisions0–4. Installed revisions4/5
outside those lists do not enter this manifest's registration sequence.
All855 registered namespace/path/package-ID/header64 identities match sources
on a3950x. No content from another build was substituted to make extraction pass.
The older independent live investment-table comparison in `notes/private-server.md`
also matches registered012f_4 rather than installed unregistered012f_5.

Native evidence from the CA-only1.24 ELF, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`:

- Registration worker00366b88 uses00c658dc for the content-manifest package count
  and00c65a74 for0x118-byte entries. It resolves the namespace/path, takes package
  ID at+108 and header64 ID at+110, then calls0035c704.
- 0035c704→000e660c queues event0f with explicit filename, ID, header identity and
  validation flags. The registration dispatcher000e48f4 calls000eaf6c.
- 000eaf6c reads the specified file's0x140-byte header, validates its platform,
  header signature/size, and optional package/header IDs. It orders the registered
  linked list by package ID and header patch halfword+20. 000eabd4 updates the
  active per-package table to that list's last/highest registered revision.
  It does not enumerate every installed filename.
- An alternate init.txt can also register content (native diagnostic explicitly
  mentions combining init.txt with manifest). This report establishes the normal
  manifest-driven baseline, not equivalence of arbitrary augmented manifests.

Headless read-only decompilation used `GhidraDecompileFunction.java` under the
existing ignored isolated script path, querying the functions above (body+8 for
save-thunk boundary issues). No Ghidra project or binary was changed.

## Extraction and result

`tools/prepare_manifest_package_view.py` validates exact registrations and builds
a fresh symlink-only offline view. It rejects identity mismatches, duplicate
identity fields, unsafe filenames and conflicting namespace filenames before
creating the view. Source paths were existing packages under a3950x
`/home/nickgregory/d1-tower-pair-20260913/config-lower/dev_hdd0/game/NPUB31202/USRDIR`.
The owned offline workspace remains
`/home/nickgregory/d1-destination-core-20260926`; no existing containers or their
processes were controlled. Bulk extracts remain ignored, not runtime resources.

Reproduction (run against the known install, not an arbitrary package union):

```sh
python3 tools/prepare_manifest_package_view.py \
  --manifest captures/ps3/content/cdn-manifest-51273.pb \
  --namespace d00000bb=/path/to/USRDIR/packages \
  --namespace a0000001=/path/to/USRDIR/a0000001/packages \
  --output .d1/manifest-package-view \
  --report .d1/manifest-package-view.json
```

Extract scenario→scene entry→resource list→placed object→config indirection with
`tiger-pkg tag_meta -v d1_ttk -p ps3 --extract-dir <ignored-tags>` against that
view. Run `tools/verify_package_tag_blocks.py --packages <view> --tags <ids.json>`
and `tools/package_sensor_catalog.py --tags <ignored-tags> --scenario <tag>
--output <ignored-audit.json> --runtime-output <catalog.json>`.
All14979 relevant tags across199 compressed blocks passed independent SHA1.
The adjacent `2026-09-26-manifest-selected-content-integrity.json` records exact
manifest/source/scenario hashes and registered package identities.

Eight normalized authored catalogs now live under `v2/internal/bap/content/`:

| File | Scenario | Primary/world checksums | Scenes |
| --- | --- | --- | --- |
| patrol_sensor_catalog.json |80cb8807|6a556a7f/e354f1ea|22|
| patrol_world_sensor_catalog.json |80cca6a0|3a934c71/e354f1ea|22|
| moon_sensor_catalog.json |80d4c00b|de8eb9b4/4776b394|15|
| moon_world_sensor_catalog.json |80d5e13d|f0f02e75/4776b394|13|
| mars_sensor_catalog.json |80d0000b|faed265c/325c4bed|30|
| mars_world_sensor_catalog.json |80d12225|6a6b0192/325c4bed|29|
| venus_sensor_catalog.json |80fe0032|31a42294/e24950ec|27|
| venus_world_sensor_catalog.json |80ff42f4|cf426998/e24950ec|27|

All six previous normalized catalogs' complete scene/sensor data are unchanged;
only provenance changes. Thirty-seven common source config tags have changed
hashes under the registered view. These do not change any modeled bindings.
Mars primary and ambient raw scenarios each differ in exactly two bytes from
the previously selected unregistered source:0x643/0x647. They are native state
entry+10/+14 for state7883faf0, map bubbleae6c430f: registered values6/2 versus
unregistered9/3. Their intent is unresolved and they are not modeled sensor or
startup insertion fields. Moon9→8, Mars145→144, all relevant cinematic/objective
identities, and Venus objective placement remain unchanged.

## Handoff and checks

Patrol activity80cb8035 references primary scenario80cb8807. Generated catalogs
use existing `loadPackageScenes`/`readPackageScenes` and `packageScene` helpers;
no runtime capture read was introduced. Patrol initial scene has map index0,
state index0, state hashd65ea142 and scene entry80cb8808. Ambient initial state
is6c6bca81, entry80ccaa9b. Other authored scene indices are multiples of8 through
168; use actual scene identity and load state rather than capture order. The
mission agent still owns Patrol serving conversion and state policies.

E4 must preserve these semantic registrations when normalizing content manifest
support data. Automatically registering all installed revisions would reintroduce
the source error. Alternate experimental manifests are distinct content selections.
The optional request for another install is no longer needed for this blocker.

Validation: eighteen package-view/catalog/block Python behavior tests passed;
`go test ./v2/internal/bap` passed, including catalog loading and destination
startup behavior. `git diff --check` passed. No emulator gameplay, commit or
push is claimed by this source-only stage.

## September26 addendum: independent physical PS3 source check

After the user enabled `ftp://ps3`, anonymous read-only FTP retrieved only the
first320 bytes of025c/0265 revisions0,1,2 (1920 bytes total), plus directory
metadata/file sizes. All six package IDs, header64 identities, revisions, sizes
and header SHA256s match the a3950x manifest-selected source. Evidence is in
`progress_logs/2026-09-26-ps3-content-header-check.json`; header bytes remain
ignored. No package body, EBOOT, license, key or private account data was read,
and no console file was changed. This confirms the relevant installed source
identity independently; it is not a new whole-package or live gameplay check.
