# September 17, 2026 — Static bubble/sensor catalog research

Task: determine whether bubble travel and sensor initialization can become
content-driven instead of adding captured scenes per boundary. Reviewed current
Tower/Guardian handlers, schema notes, Charm and current Sunrise/community work.
No production server behavior changed; no emulator or game binary was patched.

## Results

- Added `tools/package_sensor_catalog.py` with synthetic fixture tests. It reads
  PS3 TTK object slot arrays and direct placed component descriptors; reports
  missing parents/resources and unsupported roots instead of inventing them.
- Authored names are present, including the weapon pickup trigger, squads,
  waypoints, phases and final cinematic. FNV-1 phase names join stored hashes.
- Four Guardian tables contain 481 slots and 236 resolved descriptors. These
  counts include non-sensor resources; they are not a single active scene roster.
- Read-only saved live registry comparisons: Breach 171 matched; Divide 60
  matched/2 unresolved; Dock 45 matched/2 unresolved; final cinematic 1
  unresolved. Zero mismatches among resolved schema pairs. All in-scope slot
  identities have names. Common objects are explicitly outside the pilot.
- Found multiple object tags using registry key `992bb471`, demonstrating why
  scene/state selection must preserve authored object identity.
- Traced native reset + omitted auth body through the D1 sensor consumer,
  optional delta decoder and schema initializer. This can satisfy initialization
  bookkeeping without a captured body. Gameplay defaults and actual D1 travel
  using this method remain untested; no universal fallback was installed.

Current conclusions and implementation sequence:
[`notes/package-sensor-state.md`](../notes/package-sensor-state.md).
Durable evidence:
[`captures/ps3/analysis/sensor-catalog-20260917/`](../captures/ps3/analysis/sensor-catalog-20260917/).

## Extraction and comparison

Used the existing tiger-pkg build and Oodle runtime on a7950x, with active
`ps3_cosmo_activities_activity_025c_5.pkg` and its package dependencies. Listed
57 class `8080076e` object tables. For the four selected tables, extracted
245 placed roots and their 245 direct configurations. All those roots have
the verified 48-byte class `808003f6` layout. Kept binaries ignored.

Command shapes, from the tiger-pkg directory:

```sh
target/debug/examples/tag_meta <packages> 80cb8165 80cb8167 80cb83df 80cb8685 \
  -v d1_ttk -p ps3 --extract-dir <ignored-tags>
```

Follow object placement tags, then root `+12` configuration handles, through
the same extractor. Copy a flat extract directory; do not flatten mixed package
revisions together. Tool-side conflicts are rejected.

```sh
python3 tools/package_sensor_catalog.py \
  --tags .d1/sensor-research-20260917/tags \
  --object 80cb8165 --object 80cb8167 --object 80cb83df --object 80cb8685 \
  --live .d1/runlogs/guardian-full-20260916/r-breach-sensor-catalog.json \
  --live .d1/runlogs/guardian-full-20260916/g-divide-sensors.json \
  --live .d1/runlogs/guardian-full-20260916/r-dock-sensors.json \
  --live .d1/runlogs/guardian-full-20260916/r-final-sensors.json \
  --output captures/ps3/analysis/sensor-catalog-20260917/guardian-catalog.json
```

The output preserves extract hashes and normalized comparison evidence, so the
findings do not depend on retaining the ignored snapshots. Recreating the live
comparison requires new snapshots or those local files. Raw captures are not
required to run the parser tests.

Early parsing mistakenly counted the array's two zero header words as a slot.
Correct data begins at header+16; array ordinals now match live indices exactly.
Descriptor scans also initially caught relocation records. Require declared
key/family/index, supported prefix, component class and valid schema handles.
The fixture tests cover both pitfalls.

## Static client trace provenance

Read-only headless Ghidra project `destiny`, program `EBOOT.1.24.elf`, followed
by raw PPC disassembly because several decompilations truncated at save-register
helpers. Correct source image locally: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Existing TLS-only patch provenance:
`progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.ps3capture.elf.patches.json`.
The source pristine update hash is recorded there. No new patch manifest is
needed because no binary modification was performed.

```sh
uv run --with capstone tools/disasm_ppc_elf.py \
  .d1/ps3-capture/EBOOT.1.24.elf 0x001db34c 0x001db578
```

Focused disassembly is preserved in `native-reset-excerpts.txt` beside the
catalog. Important addresses: consumer `001df644`, reset call `001df818`,
optional body read `001db4d4`, initializer `002785e4`, barrier bookkeeping
`001df978`. An initial probe of `.d1/EBOOT.current.elf` used a different binary
revision; its disassembly was discarded/replaced, not used as evidence.

Saved live Guardian snapshots came from the prior completed-mission trial,
whose EBOOT provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The baseline hardware capture is `captures/ps3/traffic/20260528-235922/`.
See `progress_logs/2026-09-16-guardian-full-mission.md` for those live tests.

## External research

Charm `50d36ee1f9ecadad7522504c20b1f3f9c97e30af`: reviewed ROI activity/bubble/
resource structure declarations. Useful graph guidance, incompatible raw PS3
layout. Sunrise `5dc628ec50a36030e106bc6a74e305d58b668356`: reviewed scenario,
slot descriptor and bubble-state readers; SDK seed selection; typed auth
catalog/encoders; native scene readiness ordering. Inspected recent PRs and
leading forks including Nyxaraa and DoctorKarisma. READMEs are behind current
implementation; distinguish merged changes from open PRs and client-hook demos.

Useful upstream references and merge-status qualifications are linked in the
current note. No Sunrise or Charm source was vendored/copied into our tool.

## Validation and scope

`python3 -m unittest discover -s tools/tests -p test_package_sensor_catalog.py`:
11 tests pass. Covers array bounds/padding, malformed names, FNV-1, descriptor
false positives, absent schemas, direct/indirect references, unsupported layouts,
missing parents, source hashes, key aliases, ambiguous live comparison and
conflicting revisions. The real package pilot regenerates the counts above.

This research did not run a new live default-initialization trial, restart
RPCS3, deploy, or change Go server behavior. Existing unrelated dirty notes and
60fps research were preserved.
