# RPCS3 Automation Tools

The PS4 preservation helpers are documented in [tools/ps4/README.md](ps4/README.md).

`tools/ps4/renderer_ce_de_controls.py` runs synthetic PM4 submissions through
baseline and patched Liverpool schedulers. The
[PS4 renderer controls](ps4/README.md#check-constant-engine-publication-order)
describe how to run the comparison against an existing shadPS4 build.

`tools/ps4/roi_raid_carry_incident_contract.py` preserves installed raid carry
incident selectors and the native accepted-use entry point with explicit missing
publisher joins. It is an offline source exporter; see the PS4 helper guide.
Its `np_plus_observe.py` records source-qualified private multiplayer permission
booleans and identity equality from an owned Linux trial without writing memory.
`tools/ps4/cooperative_access.py` exports the installed SDK result, paid-tier
key, native source slot and cooperative requirement join; it grants no access.
`tools/ps4/orbis_player_startup_contract.py` exports the stock F12 assignment
comparison and Started prerequisite with hash-pinned native consumer/schema
joins. It reads only the executable and does not alter player state.
`tools/ps4/route_follow.py` repeats short, measured floor legs with keyboard-mapped
controller input and verifies the owned player's displacement after release.
[PS4 route usage](ps4/README.md#repeat-a-measured-floor-leg).
Timed routes can reuse one Wayland keyboard for their guarded pulses.
[Persistent keyboard usage](ps4/README.md#reuse-the-wayland-keyboard-during-timed-routes).
`tools/ps4/pad_observe.py` samples the supported emulator's live pad axes
during ordinary inputs. [PS4 pad observation usage](ps4/README.md#observe-the-emulators-pad-state).
`tools/ps4/camera_observe.py` reports the owned player's native eye position,
view forward vector, yaw and pitch. [PS4 camera usage](ps4/README.md#read-the-owned-camera-heading).
`tools/ps4/tomb_sprint.py` measures and steers continuous Site 6 sprint on the
owned Tomb X11 trial. [Tomb sprint operator commands](../progress_logs/ps4-port/roi-tomb-sprint-control.md).

## Source declaration inventories and read-only Ghidra queries

`source-symbol-inventory` inventories supplied Go source files with the Go AST,
including grouped/embedded/anonymous struct fields, type definitions/aliases and
all constants. Run it remotely with the module's pinned Go toolchain:

```sh
go run ./tools/source-symbol-inventory --root SOURCE \
  --files go-files.json --output-dir OUTPUT
```

The input is a JSON array of repo-relative Go paths. Production and test rows
are separate; file hashes, parse coverage and best-effort constant-evaluation
diagnostics are retained. `collect_source_symbol_inventory.py --source-root
SOURCE --manifest baseline-manifest.json --output-dir OUTPUT` supplements it
with Python AST bindings/properties, exhaustive JavaScript tokens and JSON key
patterns. JavaScript tokens and sampled JSON values are candidates, not inferred
enum meanings; use `inventory_js_semantics.cjs` for Acorn property/member/constant
syntax. See the [visual semantics inventory schema](../progress_logs/2026-10-26-visual-semantics/inventory/README.md)
for deterministic IDs, source scope, content identity separation and limits.

The collector also writes full JSON scalar domains and exact numeric/hex
content-key occurrences. Use `--json-domains-only` with a distinct output
directory to expand a previous JSON census without replacing its raw outputs.
The 64-value samples in the key-pattern file are a compact preview; the domain
sidecar retains all observed values. Content IDs and literal domains do not
establish semantic enums by themselves.

`merge_visual_semantics_inventory.py` joins the five domain inventories,
explicit source reviews, handoffs and append-only root result reviews. Its
default root is `progress_logs/2026-10-26-visual-semantics`. It keeps containers,
unknowns, content identities, external domains and diagnostic controls separate
from provisional live cases. Run its focused checks with
`python3 -m unittest tools.tests.test_merge_visual_semantics_inventory`.
An append-only root correction can name exact earlier `supersedes_review_ids`
with a `correction_reason`; superseded scopes remain historical and no longer
contribute direct source coverage. See [the review controls](../notes/visual-field-verification.md).
If a review accidentally targets an absent declaration-derived case instead of
an existing explicit case, a later root review may supply
`case_target_corrections` alongside that explicit supersession. Each mapping
names `review_id`, exact `from_case_ids`, existing `to_case_ids`, and unchanged
`covered_source_ids`. The merger validates the source/target relationship and
unchanged accepted scope/status, preserves the original target as history, and
never creates a case or guesses an alias. See root405 for a concrete example.
The optional `inventory/root-case-scope-adjudications.jsonl` requires an accepted
root record naming one exact existing `case_id` and its complete frozen AST
`covered_source_ids`, with a reason, evidence and `no_status_transfer: true`.
It pins each record as input provenance and applies only a non-promoting case
scope, preserving the prior scope, result status, source adjudications and
canonical siblings. No positive canonical result implicitly changes another
case's scope. Run `python3 -m unittest tools.tests.test_merge_visual_semantics_case_scope`
for these guards.
It retains explicit source revision/name aliases without replacing the frozen
census. Unnamed automatically expanded numeric/bit domains remain outside the
named-enum queue; a root-reviewed scoped effect can still qualify one subcase.
Exact cross-owner case IDs and accepted consumer-group links retain their source
provenance without adding duplicate trials. Stale labels on reviewed non-live
source remain in a separate scope-resolution sidecar. The task's exact
HTTP output-property boundary list is checked against case kind, owner scope,
source location and frozen file hash; it cannot blanket-exclude API mutation inputs.
Named native-resource exports use a separate `pyexport_` / `nativeenum.` index
and root source-review ledger. The merger may reference those exact namespaces
without inventing Go declarations or cases. Accepted source roles and decoder
revisions preserve the frozen ID/location; they never promote visual status.
Explicit supplemental source IDs retain their original Python occurrence/group
namespaces. Runtime executor assignments can hand a case to another lane while
preserving its canonical ID, owner and result status. Receiving-owner legacy
label resolutions keep exact source IDs, target children and original labels;
they neither infer a new case nor extend native result coverage.

`build_visual_semantics_supplement_queue.py --inventory-dir INVENTORIES
--review-input REVIEW_INPUT.json --output-dir OUTPUT` groups the non-Go census
for source review on the remote host. The review input carries exact existing
case/source links, pending script aliases and JSON reader reviews. Its queue
keeps unresolved consumer ownership explicit, distinguishes export metadata,
and preserves every source occurrence in a binding group. Python local/library
references and repeated JS names are syntax candidates, not additional gameplay
fields or experiments. Whole-file tool roles and actual typed JSON/JS readers
still require source review before disposition or semantic association.
Run its independent checks with
`python3 -m unittest tools.tests.test_visual_semantics_supplement_queue`.

`build_visual_semantics_contact_sheets.py --plan PLAN --output-dir NEW_DIRECTORY`
creates full-frame review sheets from explicitly hash-qualified original images.
All source SHA256s must match before rendering; originals are never modified.
It preserves aspect ratio, places labels outside frames, and writes a transform
and output-hash manifest. JPEGs are bounded review aids, not replacements for
original pixel evidence. Use unique output directories and retain missing or
overwritten supporting frames explicitly in the plan.

`verify_bubble_roundtrip.py --since UNIX_TIME` retains preceding authority
events only as same-admission context. The initial Plaza reference may predate
the window; both destination/return crossings and the required claims/purges
must be newly observed inside it. The report separates `context_events` from
`observed_events`, records the S04 admission boundary, and prevents a later or
foreign admission from supplying selector state or dwell traffic. Prefix replay
uses the same mask/source/selector/epoch checks as observed events.
The authority decoder retains the optional reference scalar as `extra`,
including the native loader's observed values 1 and 0. Its meaning remains
unknown; it does not change the reported Current index, ordinal or hash.

`GhidraReadOnlyQuery.java` performs bounded `info`, `refs`, or `decompile`
queries on an existing analyzed project. Unlike helpers that create missing
functions, it never changes program definitions. Use an independent project
copy, the matching official Ghidra release and `-readOnly -noanalysis`:

```sh
analyzeHeadless PROJECT_DIRECTORY PROJECT -readOnly -noanalysis -process EBOOT.1.24.elf \
  -max-cpu 2 -scriptPath tools -postScript GhidraReadOnlyQuery.java decompile 0xADDRESS
```

At most sixteen addresses are accepted; references stop after64 rows and each
decompilation has a twenty-second timeout. Missing functions stay missing. PS3
OPD entries resolve to existing code functions without defining or renaming them.

## Offline Python checks and retained research tools

CI runs the general portable suite with Python 3.12 or newer, independently of
inventory browser/model tests:

```sh
python3 -m venv .d1/tools-python
.d1/tools-python/bin/pip install -r tools/tests/requirements.txt
.d1/tools-python/bin/python -m unittest discover -s tools/tests
```

The pinned dependencies cover NumPy motion scans and Pillow timing-image imports.
Tests that require a locally owned game ELF report skips on ordinary checkouts;
the suite never fetches game binaries or starts a console. Manifest augmentation
and timing comparison tests now live under `tools/tests` and join discovery.

Embedded server catalogs under `v2/internal/investment/` and
`v2/internal/bap/content/` are committed as `*.json.gz`. Tools read and write
them through `json_artifact.py`: a `.gz` path is gunzipped on read and written
as gzip with mtime 0 and no stored filename, so regenerating unchanged data is
byte-stable. Pass the `.json.gz` path as `--output` when regenerating an
embedded catalog; any other suffix writes plain JSON.

A lack of current server references does not make an offline tool obsolete:

- `decode_stage20_pkg.py` decodes supplied package blobs; `stage20_state_report.py`
  summarizes saved runlogs/RSP evidence. Their historical names do not imply a
  supported live replay path. Use their `--help` to select explicit inputs.
- `probe_udp_capture.py <pcap>` summarizes UDP traffic without needing session
  keys. `mutate_bap7b_capture.py <input.jsonl> <output.jsonl>` makes bounded,
  length-preserving offline resource mutations; it never sends them to a server.
- `fp_disasm.py` decodes saved RSX shader programs. Source absolute and indexed
  input flags follow the separate native SRC0/SRC1/SRC2 layouts; it is not a
  shader interpreter. `ghidra_dump_range.py`,
  `ghidra_find_refs.py`, and `ghidra_search_symbols.py` are Ghidra scripts, not
  ordinary Python commands; run them through read-only Ghidra analysis as shown
  in their headers.
- `dump_bap_runtime_objects.py` reads the marker window defined by
  `read_bap0b_markers.py`; use it only with the matching instrumented build.
  `rpcs3_gdb_smoke.py` checks an explicitly configured GDB endpoint.
  `ps3_ftp_mirror.py` remains a console-file acquisition helper with explicit
  remote/local paths; neither tool is part of offline CI.


## Server peer policy

Solo destinations use generated no-peer admission. Shared Tower uses actual
client peers. The former server-peer transport switches and experimental
shared-strike adapter have been removed; reliable server-originated world
replication remains incomplete. Offline transport codecs and causal audits
remain available. See `notes/peer-connection.md`.

## Read-only mission sensor inspection

Inspect decoded C06 observations in a saved or growing decrypted BAP JSONL trace:

```sh
go run ./v2/cmd/d1-sensor-inspect \
  -input .d1/runlogs/my-trial/traces/decrypted_bap.jsonl \
  -conn 1 -key 85639451 -variant 1 -index 16 -native-field 7 -history
```

The command reads once to the current EOF and prints JSON to stdout. It has no
client controls, network access, or file writes. `-input -` reads stdin. Omit
filters to inspect all decoded records; keys are hexadecimal. Explicit directions
other than `client_to_server` are ignored. An absent direction is accepted for
legacy traces. The default schema dialect is `-client-build ps3`; use
`-client-build orbis-56578` for PS4 1.33 traces. The report retains native sensor
identities and records the chosen dialect in `client_build`; it does not convert
Orbis records into the legacy mission schema. `-native-field 7`
requires that numeric native field to be present, so the returned frame,
timestamp, sequence, and record index identify its last observed value.

`latest` contains one raw observation per connection and full sensor key
(registry key, variant, index). Ordering is `frame_order`, then `frame_ts`, then
source line and record index; missing ordering values sort first. Sequence is
reported, not maximized: it can reset across lifetimes. The command does not
infer scene lifetime or merge sparse fields. Without a field filter, the latest
record can omit an earlier field. `-history` adds decoded-record changes while
ignoring sequence-only differences; it is not a reconstructed mission timeline.

`failures` identifies malformed JSON, envelope/hex errors, and strict sensor
batch decode failures with available frame/time provenance. A failed batch
contributes no partial records. Record filters do not hide failures in the
selected connection. A partially written final JSON line is diagnosed as
`partial_json` and `partial_trailing_line`; complete preceding rows still appear.
Rerun after the writer completes it. Complete JSON without a final newline is
accepted. Row diagnostics keep exit status zero; invocation/read failures return
nonzero. A single input line is limited to 4 MiB. Native fixture and malformed
input tests: `go test ./v2/cmd/d1-sensor-inspect`.

## Mission trial profile preflight

Before a live mission trial, inspect its SQLite DB or a consistent SQLite backup:

```sh
python3 tools/mission_trial_preflight.py .d1/runlogs/my-trial/server.sqlite \
  --account local-account --character titan-light8 \
  --expected-display-name RPCS3_public_trial_name --require-primary
```

This read-only check reports account selection and ownership, the exact expected
public RPCN display name, stored level versus progression-derived level, and all
owned/equipped primary, special, and heavy weapons. `items.container='equipped'`
is the server projection authority; backpack ownership alone does not equip a
weapon. It also rejects conflicting item definitions in selected-inventory
references. Prepare loadouts through the existing DB grant/equip helpers: editing
an item kind alone leaves those separately serialized references stale.
Omit `--require-primary` for a weaponless intro; special and heavy weapons
are never required. The tool does not read credentials or emulator configuration,
modify the DB, infer unlock flags, or prove Director/activity eligibility.

Progression rank uses `v2/internal/investment/import_progressions.json` by default
(`--catalog` selects another copy), with persisted reward counters overriding the
initial profile as in server projection. Absent counters project as zero, which
is identified explicitly in the report. Output is JSON; exit codes are 0 for no
discrepancies, 1 for reported discrepancies, and 2 for input/read errors. SQLite
is opened with `mode=ro` and a consistent read transaction, including committed
WAL state. Tests: `python3 -m unittest discover -s tools/tests -p 'test_mission_trial_preflight.py'`.

`check_container_image.py <d1-server|auth> <image> --platform linux/amd64|linux/arm64`
checks the image architecture and smoke-tests service startup, SQLite, HTTP and
metrics in a disposable non-root container. The platform flag is optional for
native builds; cross-architecture execution needs QEMU binfmt support. See
[container build and CI instructions](../deploy/README.md).

## Strike matchmaking reference

`rpcs3_strike_setup.py --container <name> --output-dir <new-directory>` drives
stable orbit to the Devils' Lair search through `rpcs3ctl.py` with screenshot/OCR
checks. It uses SSH, remote Tesseract and the same custom emulator containers as
`rpcs3_tower_setup.py`. `--stop-before-launch` stages a client at confirmation,
which is useful when testing overlapping searches from two accounts.
`--from-screen earth|confirmation` resumes after a reviewed checkpoint.
If final OCR is inconclusive, status is `launch_requested`; inspect the saved
image or BAP trace before sending more inputs.

`rpcs3_strike_pair.py --containers <first> <second> --output-dir <new-directory>`
stages two already-running, headless RPCS3 clients from the title screen, launches
both strike searches together, and records search/handoff/world/stability views.
Use `--from-screen orbit` when both clients are already in orbit. Both must use
separate RPCN accounts and network identities, pointing at the same server.
The script records inputs and screenshots; inspect both world views to establish
mutual visibility. It does not infer success from elapsed time or open sockets.

`analyze_strike_matchmaking.py <decrypted_bap.jsonl> [...]` finds native strike
selections and summarizes peer-publication/search polling times and the main
activity handoff. It does not print peer connection keys. If necessary, first
decrypt the original pcap and HTTPS log with `ps3_decrypt_capture.py`.
The July27/29 Devils' Lair comparison is documented in
`captures/ps3/analysis/20260914-strike-matchmaking/README.md`.

`input_examples/orbit_launch_devils_lair.d1script` drives stable orbit through
Earth, level8/Normal Devils' Lair, and Launch at1280x720. It requires an eligible
character. Dismiss any first-login popup and wait out progression notifications
before running it with `rpcs3ctl.py script`; verify the final screen says
“Searching for Guardians” rather than assuming timing-only inputs succeeded.

`rpcs3ctl.py` is a dependency-free helper for the early Destiny 1 private-server workflow.

RPCS3 has a real IPC layer, PINE, but it is not a full remote-control API. PINE can report emulator status, current title metadata, and read/write emulated memory. Launching, stopping, screenshots, and input still need to be handled outside PINE.

## What I found

- No public RPCS3-specific MCP server turned up in web/GitHub searches.
- There is at least one PCSX2 MCP/debugger project, but it targets a modified PCSX2 client and the PS2 debugger surface, not RPCS3.
- RPCS3's source and config tree show video/audio recording and RSX capture replay, not native input movie/TAS recording or input script playback.
- RPCS3 can boot from the CLI with options such as `--no-gui`, `--headless`, `--fullscreen`, `--input-config`, `--savestate`, and game id boot targets.
- RPCS3 does not expose a general proxy setting. For server redirection, use `Net -> IP swap list` / IP-Host switches. RPCS3's DNS hook answers matching hostname lookups with configured IPv4 addresses before packets leave the emulator.
- Current Destiny network observations live in `notes/network-observations.md`.

## Setup

The reusable Destiny game configuration is checked in at
[`configs/rpcs3/config_NPUB31202.yml`](../configs/rpcs3/config_NPUB31202.yml).
See its [installation and networking notes](../configs/rpcs3/README.md) before
copying it into RPCS3's `custom_configs/` directory.

Enable RPCS3 IPC once:

```sh
python3 tools/rpcs3ctl.py enable-ipc
```

If RPCS3 is already running, restart it after changing IPC settings.

Discover local paths and installed games:

```sh
python3 tools/rpcs3ctl.py discover
```

## Common Commands

Start Destiny through RPCS3:

```sh
python3 tools/rpcs3ctl.py start --wait-pine 10
```

`start` checks the executable, any explicit boot file or directory, and writes
a temporary create/append/fsync probe in its actual state and launch-log
directories before spawning RPCS3. With positive `--wait-pine`, early process
exit or unavailable PINE at the deadline returns failure. A live process stays
running and tracked for inspection after a timeout. Without that wait, startup
remains asynchronous. Supply the existing image's Qt/runtime environment and
the intended ELF as usual; the helper preserves that configuration.
An existing PID file must be writable; preflight preserves its old contents
until the new process starts.

When reusing a container preparation script, copy and verify its runtime
dependencies as well as the script. This includes any referenced Vulkan ICD
descriptor and its in-image library, the owned display/window-manager setup,
and optional audio socket/configuration. Check these inside the new container
before starting RPCS3; a copied script can exit before emulator startup when a
descriptor is missing. Preserve the donor's working GPU injection and process
limits, including a stack limit set in the same shell that starts RPCS3.
Dismiss Qt dialogs with cleanup that releases any keys pressed on that owned
display even if the dialog window disappears.

Check process and PINE state:

```sh
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py pine title
python3 tools/rpcs3ctl.py pine id
```

High-rate read-only diagnostics should import `PineClient` and use
`read_many([(operation, address), ...])` so all reads in one logical sample
travel in one PINE frame and one socket connection. Do not implement a sampler
as a loop of `read8`/`read32`: the current RPCS3 PINE server accepts a new
socket for each request and does not close the previous accepted descriptor
until shutdown. Run405 reached roughly 10,000 individual requests, exhausted
RPCS3's file descriptors, and caused guest package opens to fail with
`errno=24`. Batched reads also make early/late coherence windows substantially
shorter. Validate all derived addresses before constructing the batch and
discard a row if its cached roots or indices changed.

The marker-gated custom headless Vulkan build also supports a native renderer
screenshot request through PINE. Set `D1_RPCS3_HEADLESS_SCREENSHOT` before
starting RPCS3, then request and copy each frame before the next request
overwrites it:

```sh
D1_RPCS3_HEADLESS_SCREENSHOT=.d1/runlogs/<run>/live.png \
  python3 tools/rpcs3ctl.py start --headless --wait-pine 20
python3 tools/rpcs3ctl.py screenshot --native
cp .d1/runlogs/<run>/live.png .d1/runlogs/<run>/frame-01.png
```

This requires the tracked headless-Vulkan RPCS3 patch and its marker; ordinary
GUI builds should continue to use `python3 tools/rpcs3ctl.py screenshot PATH`.

Dump the live investment kind table after the character/inventory UI has
loaded. This uses the custom RPCS3 GDB/RSP stub and avoids the slow PINE
word-by-word path:

```sh
python3 tools/dump_kind_table_rsp.py \
  --out .d1/runlogs/<run>/kind_table_live.bin \
  --lookup 0x972c 0x98ba
```

The dumper reads `DAT_01a208b8` and the table bytes with `mADDR,LEN` packets;
it does not set breakpoints or continue the target. Stop/restart RPCS3 after
use if detach leaves the PPU paused.

Compare a complete live dump with the active static package `0x80a5f241` row:

```sh
python3 tools/resolve_merged_kind_table.py diff \
  --table .d1/runlogs/<run>/kind_table_live.bin \
  --package .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin
```

For the current 1.24/Taken King package set this diff should be empty because
the live `DAT_01a208b8` dump is byte-identical to
`ps3_investment_globals_012f_4` tag `0x80a5f241`. Extract that row from a
package directory where `_012f_4` is the highest `012f` variant; the full mirror
has a later `_012f_5` entry at the same index with a different ref, and
latest-only tiger-pkg lookup can pick the wrong row. Diff against the older
`0x80a5f178` row only when explaining the historical quest-region offset.
Some live third-word handles will not resolve through static package `tag_meta`
because the tiger-pkg package index keeps only one latest package per pkg id.
Inspect all patch variants for the handle's package id before treating it as
absent:

```sh
python3 tools/inspect_d1_patch_tag_variants.py \
  .d1/runlogs/pkg-merged-packages-hard \
  0x80a62e14 0x80a62f9d 0x80a631d4
```

For offline extraction, build an exact manifest-selected view first. An
installed package revision absent from the manifest is not automatically active;
merging every installed filename can select incompatible tables. This matters
for Cosmodrome025c/0265 and the investment tables described above.

```sh
python3 tools/prepare_manifest_package_view.py \
  --manifest captures/ps3/content/cdn-manifest-51273.pb \
  --namespace d00000bb=/path/to/USRDIR/packages \
  --namespace a0000001=/path/to/USRDIR/a0000001/packages \
  --output .d1/manifest-package-view \
  --report .d1/manifest-package-view.json
```

The output directory must be new. The tool checks every registration's package
ID, header identity and patch revision before creating readonly-source symlinks;
it never changes installed packages. `--raw` accepts an unsigned protobuf
manifest. Feed this directory to tiger-pkg and `verify_package_tag_blocks.py`;
the latter's highest-revision lookup is correct only within the selected view.
Keep the manifest SHA256 and relevant source hashes with generated catalogs.

The server now embeds the normalized signed content catalog; ordinary runs need
no `-content-manifest-file` or package directory. That flag accepts validated
catalog JSON or supported signed/unsigned protobuf and regenerates the response.
`-package-dir` explicitly synthesizes unsigned content, retaining all revisions
in the selected locale; use `-package-namespace 0xa0000001` for update packages.
Unsigned content still requires the existing client signature-bypass setting.
See `notes/content-manifest.md` for signature semantics and custom content limits.

`augment_content_manifest.py` makes a narrowly modified raw content manifest
for installed package revisions that are absent from the captured signed
manifest. It strips the capture's 264-byte signed envelope, preserves all
existing protobuf fields and their order, and appends only the requested
package-registration entries. Boot the result only with an EBOOT patched to
accept the raw manifest schema:

```sh
python3 tools/augment_content_manifest.py \
  captures/ps3/content/cdn-manifest-51273.pb \
  .d1/runlogs/<run>/content-manifest-augmented.pb \
  --package /path/to/packages/ps3_mars_activities_activityo_0280_4.pkg \
  --package /path/to/packages/ps3_mars_activities_activityo_0280_5.pkg
```

The tool can instead experimentally rewrite an equal-length product content ID
only inside top-level entitlement records:

```sh
python3 tools/augment_content_manifest.py \
  captures/ps3/content/cdn-manifest-51273.pb \
  .d1/runlogs/<run>/content-manifest-ttk-npub.pb \
  --entitlement-content-rewrite \
  UP0002-BLUS31181_00-DESTINYTAKENKING=UP0002-NPUB31202_00-DESTINYTHEGAME01
```

It can also remove the nested license-requirement field from a selected
entitlement record with `--entitlement-remove-license-requirement ID`. Both
operations are content-manifest experiments, not an entitlement grant. Live
RPCS3 Dreadnaught tests showed that neither the region-content-ID rewrite nor
removing the requirement changed the client-owned `account_offer` status used
by the world-transition DLC predicate. Package registration and entitlement
rewrites do not copy package data, select an activity, change Director unlock
state, or provision a PSN/RPCS3 license.

`find_package_showcase_candidates.py` joins the final public D1 inventory
manifest to the active `0x80a5f241` kind table and reports the narrow
test/template/placeholder candidate set plus active definitions omitted from
the final public manifest:

```sh
python3 tools/find_package_showcase_candidates.py \
  --manifest .d1/runlogs/bungie-manifest-20260626/world_sql_content_39adcbfdc2021172e8ccf4720ca76023.content \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin
```

Use `--json` for a machine-readable report. The classifications are package
facts for manual review, not claims that an item was unreleased. As with other
active-kind work, the table must be the `_012f_4` generation rather than a
latest-only lookup.

`generate_investment_unlock_flags.py` regenerates the compact v2 registry used
by the unlock-flag debug API from the active selected-character mapping row.
It accepts only the known 1.24 `_012f_4` row SHA-256, reads the 1,628 records at
`0x51d0`, verifies each reserved halfword is zero, and preserves only each
record index/source slot, public hash, and runtime ID:

```sh
python3 tools/generate_investment_unlock_flags.py \
  .d1/runlogs/director-unlock-package-scan-20260731/active-unlock-tables-4/80a5f249_ref-8080189f_type-10_subtype-00.bin \
  v2/internal/investment/unlock_flags_generated.go
```

The generated registry is normalized metadata, not a copy of the extracted
package row. The source table has no display-name column; readable annotations
in `v2/internal/investment/unlock_flags.go` are separate RE joins.

`generate_director_unlock_slot_catalog.py` builds the evidence-qualified names
and consumer list layered on that registry. It validates and parses all 144
active compound expressions, the inline expressions in the 22 active Director
group-reference rows, and all 338 active Activity nodes. It joins mapped
runtime IDs through the selected-character source table, uses the local Bungie
world manifest for public activity/book names and other flag-named consumer
fields, and writes both the embedded registry metadata
(`unlock_flag_usages.json.gz`, decoded by `unlock_flags.go`) and the readable
notes table:

```sh
python3 tools/generate_director_unlock_slot_catalog.py \
  .d1/runlogs/director-unlock-package-scan-20260731/active-unlock-tables-4/80a5f249_ref-8080189f_type-10_subtype-00.bin \
  .d1/runlogs/director-unlock-package-scan-20260731/active-compound-table/80a5f219_ref-808033f3_type-10_subtype-00.bin \
  .d1/runlogs/director-unlock-package-scan-20260731/active-director-group-refs \
  .d1/runlogs/director-unlock-package-scan-20260731/active-node-table/80a60d9f_ref-80801915_type-10_subtype-00.bin \
  .d1/runlogs/bungie-manifest-20260626/world_sql_content_39adcbfdc2021172e8ccf4720ca76023.content \
  v2/internal/investment/unlock_flag_usages.json.gz \
  notes/director-unlock-slot-catalog.md
```

The names mean "known to be used by" rather than "exclusively controls."
Runtime IDs used by Director expressions but absent from the selected-character
map are retained in the Markdown appendix instead of being silently dropped.

Show RPCS3 network redirection settings:

```sh
python3 tools/rpcs3ctl.py network
```

Inspect DNS queries and outbound connect targets from RPCS3's runtime log:

```sh
python3 tools/rpcs3ctl.py dns-log
python3 tools/rpcs3ctl.py dns-log --tail-lines 20000 --events
```

Use live Destiny item resolver probes through RPCS3 PINE only as diagnostics
after the character inventory UI has loaded:

```sh
python3 tools/dump_item_definition_tables.py \
  --timeout 10 \
  --kind 0x8e0e --kind 0x8e17 \
  --dump-metadata-range 0x8e00:0x8e30
```

`--dump-metadata-range` is a legacy/provisional raw-kind window probe. Static
RE now shows the hot item-card tables consume normalized selector slots, so
known controls must validate in the same UI state before drawing conclusions
from that dump. Avoid `--scan-tables` during ordinary live probes; it is a
speculative pointer scanner and can wedge PINE if it touches bad candidate
addresses.

Summarize decoded BAP packet families across named local-clock windows:

```sh
python3 tools/summarize_bap_windows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Pass repeated `--window label=HH:MM:SS..HH:MM:SS` arguments to focus on
specific LOG anchors. The output groups BAP ids, generated `0x0a`/`0x0b`
tokens, selected-account `0x08`/`0x09` kinds, and `0x7b` resource-list
children without dumping full selected-account timelines.

Summarize the known June 16 Tower NPC interaction windows in one pass:

```sh
python3 tools/summarize_tower_npc_timeline.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

This prints the Rahool generated `0x0385` decryption/resource mutation chain
and the Xander selected-account offer selector/materializer plus generated
`0x0388` quest-accept chain. Pass repeated `--window
label=HH:MM:SS..HH:MM:SS` arguments for adjacent Tower NPC windows.

Summarize raw pcap TCP/UDP conversations over the same style of windows:

```sh
python3 tools/summarize_pcap_windows.py \
  captures/ps3/traffic/20260616-161919/traffic.pcap
```

This uses a small stdlib pcap parser so it works even when `tshark` display
filters are awkward for timestamp slicing. Use it to check whether candidate
events align with BAP/TCP only, Demonware/world UDP, or peer traffic.

Route game hostnames to a local server:

```sh
python3 tools/rpcs3ctl.py network --add-swap "*.deadorbit.net=127.0.0.1"
```

Multiple mappings are separated internally with `&&`:

```sh
python3 tools/rpcs3ctl.py network --swap-list "host1.example=127.0.0.1&&*.example.net=127.0.0.1"
```

Restart RPCS3 after changing network settings. The mapping affects DNS lookups only; direct IP connections need OS-level packet redirection or a game/client patch.

Run a physical PS3 against the local `d1-v2-server` while capturing traffic:

```sh
sudo /opt/homebrew/bin/python3 tools/ps3_custom_server_capture.py \
  --listen-ip 192.168.1.196 \
  --interface en7 \
  --ps3-ip 192.168.1.195 \
  --dns-upstream 192.168.1.1
```

Set the PS3 DNS server to `--listen-ip`. By default, the script answers only
SignOn `www*.signon.*` and Demonware bdAuth `panther-ps3-auth3.*.demonware.net`
hostnames with that address, starts `tcpdump`, and runs
`.d1/bin/d1-v2-server serve` with PS3-facing HTTP/HTTPS, main/activity BAP
(`--bap-port`, default 10000; `--activity-port`, default 30001), STUN and
world-UDP listeners. The world-UDP port (`--world-udp-port`, default 3074) is
removed from `--stun-ports` when both share `--listen-ip`. STUN hostnames are
left to upstream DNS; pass repeated `--domain` flags for broader intercepts.

Each capture directory gets its own `server.sqlite` (seeded with `--seed`,
default `tower-solo-gold`; override the path with `--db`), the decrypted BAP
trace at `decrypted/decrypted_bap.jsonl`, `d1-server.log`, `dns.jsonl`,
`traffic.pcap` and `capture_metadata.json`. A PS3 signs in through PSN rather
than RPCN, so the default adds `-insecure-local-auth`;
pass `--rpcn-public-key` only for RPCN clients. The login changelog notice is
disabled unless `--changelog-git-dir` names a repository. Use
`--stun-alternate-ip` for alternate-source SignOn NAT replies on a LAN address,
and `--server-arg` for any other `d1-v2-server` flag.

Unless `--server-bin` or `--no-rebuild-server` is passed, the script rebuilds
`.d1/bin/d1-v2-server` when `v2/` or `internal/` Go sources are newer than the
binary; under `sudo` it builds as `SUDO_USER` to avoid root-owned artifacts.
It signs the HTTPS leaf certificate with `.d1/ps3-capture-ca/ca.pem`, so the
PS3 must run an EBOOT patched to trust that capture CA. For RPCS3 runs that
already trust a fixed local SignOn certificate, pass `--server-cert` and
`--server-key` together; the metadata records `server_cert_mode=fixed`.
`--print-server-command` prints the server command without starting anything.

The v1 replay launcher and `tools/bootflow_probe.py` are retired. Current
capture-wrapper examples use v2 flags; old replay/push experiments remain in
append-only progress logs. Offline payload extraction and mutation tools below
produce analysis inputs, not inputs accepted by the serving binary.

Use
`tools/input_examples/select_titan_inventory_primary.yml` with
`uv run tools/rpcs3ctl.py flow ... --output-dir <dir>` to select the Titan,
open the character inventory screen with Start, move the Destiny cursor to the
primary-weapon slot, press Cross on that slot, and capture review screenshots.
Use `tools/input_examples/select_titan_quests_page.yml` for quest-state
verification; it selects the Titan, opens the character screen with Start,
presses L1 once, and captures the resulting Quest page.
For Tower activity probes that need staged reruns, use
`tools/input_examples/select_titan_orbit.yml` from the title screen,
`tools/input_examples/charselect_titan_orbit.yml` when the game is already at
character select, then `tools/input_examples/orbit_launch_tower.yml` from
orbit. The orbit-to-Tower flow uses calibrated stick input rather than Destiny
cursor detection for `SET DESTINATION`, selects the Tower node, moves to the
Launch button, and captures review checkpoints. It now includes the final
launch-button nudge that matched the latest manual recovery path; dry-run still
only proves YAML parsing, so treat live screenshot checkpoints as the authority
for a Tower-launch attempt.

For the Venus mission replay loop, use
`tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml`.
Start at character select with the Titan already highlighted in the top slot;
running it from the title screen can enter character creation instead. It
first stores an optional destination preference through the running server's
debug endpoint. That preference does not expose Venus or change the orbit
background; the Director node must already be available from the character's
owned history and unlocks. The flow then selects the Titan, waits for orbit,
dismisses any initial unlock cards with
repeated full-length Cross presses, opens the Director, selects Venus and the
Ishtar Collective story mission, then presses Launch. Run it with
`uv run tools/rpcs3ctl.py flow ... --output-dir <dir>` so every step has a
review screenshot and the final post-launch state is preserved. The server must
already be running; the flow handles a fresh `tower-solo-gold` database itself.
The equivalent standalone debug request is:

```sh
curl -sS -X POST http://127.0.0.1:8080/debug/last_destination \
  -H 'Content-Type: application/json' \
  --data '{"destination":"venus"}'
```

The old `-activity-key` membership rewrite and Plains/Oasis carrier experiments
are retired. Explicit nonzero keys are rejected. Generated admission derives
activity identity and scene catalogs from the current validated selection;
changing one captured membership key did not establish a valid destination.
Historical experiment details remain in the progress logs.

Avoid repeated `rpcs3ctl.py screenshot` polling during the launch/loading
interval. One high-frequency PINE screenshot control perturbed request order
and stalled in the flight stream before late peer preparation. For these
timing-sensitive world-load captures, use one external screen recording and
extract review frames after the run; use PINE screenshots only at sparse
checkpoints.

`tools/analyze_xander_offer_state_delta.py` is the focused Tower/Xander
selected-account comparator. It finds the unique Xander long offer selector in
`captures/ps3/traffic/20260616-161919`, reports the immediate preceding
kind-`0x05` state row, picks the closest same-class control row, and prints the
word/byte deltas that are the current field-level mutation target for NPC
offer-state work:

```sh
python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Use `--traffic-root captures/ps3/traffic --only-focuses` to confirm whether
the Xander selector suffix appears anywhere else in the durable corpus without
printing every zero-match capture. Add `--same-class-report` with explicit
class offsets to show all same-shape predecessor rows and the client branch
that follows each one:

```sh
python3 tools/analyze_xander_offer_state_delta.py \
  --traffic-root captures/ps3/traffic \
  --only-focuses \
  --class-word-offset 0x08 --class-word-offset 0x0c \
  --class-word-offset 0x24 \
  --same-class-report --same-class-next-window 0.5
```

For the current Xander capture this reports only two same-shape rows:
frame `79542`, which is followed by an ordinary `0x0f` poll, and frame
`79684`, which is followed by the unique `0x15/c802` offer selector.
The exact final-row tail `029418000347e0` is stricter: a root-level
`analyze_selected_account_state_rows.py --traffic-root` scan with kind `0x05`,
body length `62`, and `--contains 029418000347e0` finds only frame `79684` in
the durable corpus. Use the exact tail plus descriptor index `0x82` as the
current offline signature, not `86c0a00b` alone.
Add `--occurrence-report` to count the final pre-selector row words, selector
suffix, and following materializer anchors in a focused clock window:

```sh
python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --occurrence-report \
  --occurrence-start 17:10:00 --occurrence-end 17:14:30 \
  --only-focuses
```

For the current Tower window, the final pre-selector `previous_w2c=20da0575`,
`previous_tail12=0800000000029418000347e0`, and the client
`request_selector_suffix=000000c80200000000000000` each appear exactly once.
The Xander `0x0b` materializer family words `05401d16/40aff800` appear four
times in ordinary/offer rows, but its offer header anchors `w10=00000640`,
`w1c=00082280`, and tail `030000000040000811c9dc50` appear exactly once.
Use `tools/analyze_selected_account_materializers.py` when comparing the
second-layer `0x0b` response itself. With an explicit focus frame and controls,
the tool now limits the row dump to those rows before printing pairwise diffs:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --focus-frame-order 79696 \
  --control-frame-order 70391 \
  --control-frame-order 74812 \
  --control-frame-order 84695 \
  --word-diff --word-diff-limit 0x180 \
  --min-block 24 --max-blocks 12 --preview-bytes 48
```

For Xander, that concise diff shows the offer materializer is a
branch-specific header/body-layout/tail variant after the client has already
chosen `0x15/c802`: the shared body aligns at `focus+0x61` to `control+0x80`,
not at the start of the same-family row.

`tools/scan_pkg_row_refs.py` scans extracted package row `.bin` files for exact
32-bit row/tag references. Use it to test whether a package-row corpus embeds a
known quest/title family or activity anchor before treating a package-side ID as
a runtime BAP selector:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --target-row-dir .d1/quest-analysis/black-garden-idda-family-20260618 \
  --target 0x01da0000 --target 0x000001da
```

Use `--summary-only` when a target is expected to be broad and the per-file
output would be too noisy. The summary prints hit-file counts per target and
groups those hits by parsed row `ref`, which is useful for checking whether a
bridge row is specific or just a common support connector.

`tools/analyze_pkg_support_parent_tables.py` summarizes extracted package
support parent-table rows. It reports embedded `0x80aa....` tag references,
long flat consecutive tag lists, and repeated `0x24`-byte record tables across
the row payload whose first word is a support tag. Use it after
`cache_graph_no_oodle` or Tiger row extraction shows a candidate's parent row,
so flat support lists are not mistaken for per-quest record tables:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b7 --show-records
```

Add `--only-target-hits` when scanning broad extracted-row directories so
unrelated rows are suppressed:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis .d1/runlogs \
  --target-tag 0x80aa94b7 --target-tag 0x80aa9895 \
  --only-target-hits --show-records
```

Use `--child-tags-only` to print the unique support-child tags referenced by
flat runs and record groups. This is useful for targeted `tag_meta` extraction
of child rows after broad same-reference parent extraction:

```sh
python3 tools/analyze_pkg_support_parent_tables.py \
  .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --child-tags-only
```

`tools/analyze_pkg_record_runtime_links.py` compares those parent-table
records against observed `0x0eb6ac38` runtime rows and sparse selected-reference
entries from decrypted captures. Use it after a parent-table candidate looks
plausible but live runtime-row cloning fails:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa94b6 --target-tag 0x80aa94b7 \
  --target-tag 0x80aa94b8 --target-tag 0x80aa94b9 \
  --traffic-root captures/ps3/traffic \
  --ignore-small-word-max 0xff \
  --max-rows 2
```

Use `--traffic-root` for all durable decrypted captures, and use
`--ignore-small-word-max` plus `--ignore-word` for calibrated controls where
generic tiny constants or `0x0020000x` flags should not count as distinctive
record-word hits:

```sh
python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --target-tag 0x80aa954b --target-tag 0x80aa954f \
  --traffic-root captures/ps3/traffic \
  --ignore-word 0x00200000 --ignore-word 0x00200004 \
  --ignore-word 0x00200008 \
  --ignore-small-word-max 0xff \
  --max-rows 2
```

`tools/analyze_pkg_parent_record_columns.py` is the column-visible companion
for the same parent-table work. It preserves every `0x24`-byte record word,
groups records by parent/group offset, and joins each child tag to extracted
support-row fixed words plus runtime/selected counts from decrypted captures.
Use it when a candidate needs to be compared against observed controls in the
same parent-table class:

```sh
python3 tools/analyze_pkg_parent_record_columns.py \
  .d1/quest-analysis/support-parent-tables-20260618/80aa94a3_ref-80801ab5_type-10_subtype-00.bin \
  .d1/quest-analysis/support-parent-tables-20260618-more/80aa9530_ref-80801ab5_type-10_subtype-00.bin \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --traffic-root captures/ps3/traffic \
  --target-kind 0x94b7 --target-kind 0x954b --target-kind 0x954f \
  --show-all
```

Known package refs are annotated when local schema names are available. Treat
labels such as `ref=0x80801ab5(D1 SEntityModel/B51A8080)` as a warning that
the row is model/asset context, not automatically a quest materialization
parent. For the current Black Garden parent table, target `0x94b7` has no
runtime rows or selected refs, while same-parent controls `0x954b/0x954f`
do have runtime/selected observations but still do not copy parent-record words
into runtime bodies or selected metadata.

`tools/analyze_pkg_support_child_rows.py` summarizes extracted `0x80aa`
support child rows. It prints fixed words `+0x04`, `+0x0c`, `+0x34`,
`+0x48`, and `+0x70`, fixed support-family hits at `+0x0c/+0x70`, exact
target-word hits, and the diagnostic two-part tail candidate used by the quest
runtime-row analysis when the row has the two-part marker `+0x04 = 2`. This is
useful after a parent-table row identifies a child group such as Black Garden's
`0x80aa94b6..94c6`:

```sh
python3 tools/analyze_pkg_support_child_rows.py \
  .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --kind 0x94b7 \
  --target 0x000001da --target 0x55f93db5 --target 0x679f807e
```

Add `--only-target-hits` when scanning a broad extracted corpus and only rows
containing at least one `--target` value should be printed.
Use `--family <value> --only-family-hits` when the question is specifically a
support-family match at `+0x0c/+0x70`; this avoids false positives where the
same value appears as an unrelated word such as a row size.

`tools/analyze_pkg_support_parent_families.py` joins parent-table membership
with extracted `0x80801b4c` support child rows. Use it when checking whether an
active parent band actually contains a target support family:

```sh
python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/runlogs/black-garden-family-scan-20260619/support-0154-80801b4c \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-tag 0x80aa9895 --parent-tag 0x80aa94a3 \
  --target-family 0x000001da \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x98c1 \
  --mark-kind 0x98f3 --mark-kind 0x94b7
```

The current Black Garden contrast is: `0x80aa9895/ref=0x80801b37` has 81
children, all family `0x0118` or `0x0242`, with zero `0x01da` hits; the only
`0x01da` child in the scanned parent rows is `0x80aa94b7`, under
`0x80aa94a3/ref=0x80801ab5`.

The broader active-parent-class check uses `tag_meta --same-reference` from
`0x80aa9895` to filter and extract the 50 `0x80aa.../ref=0x80801b37` parent
rows, then extracts all 2,916 unique support children reported by
`--child-tags-only`. Re-running the parent-family join with those children:

```sh
python3 tools/analyze_pkg_support_parent_families.py \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --target-family 0x000001da --only-target-family
```

prints only the header (`support_rows=2916 parent_rows=50 ...`), and
`analyze_pkg_support_child_rows.py --family 0x000001da --only-family-hits`
prints no rows. Current evidence therefore has no Black Garden-family support
child under any extracted `0x80aa.../0x80801b37` active-parent-class row.

`tools/analyze_quest_support_children.py` follows the main child-reference
slots inside quest-like `0x80801b4c` support rows (`+0x18`, `+0x1c`, `+0x60`,
and `+0x64`) and resolves one extra referenced row when it is already present
in local extracts. Use it to compare observed active quest support rows against
Black Garden candidates and check whether known title/activity anchors appear
in the support row, immediate child rows, or resolved terminal rows:

```sh
python3 tools/analyze_quest_support_children.py \
  .d1/quest-analysis \
  .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --kind 0x94b7 \
  --anchor 0x80a616cb --anchor 0x80a5e1b5 --anchor 0x80a580dd \
  --anchor 0x55f93db5 --anchor 0x8639835c --anchor 0x679f807e \
  --anchor 0x80d00005 --anchor 0x80d000a4
```

`tools/analyze_quest_definition_rows.py` summarizes package-side quest
definition rows without treating them as BAP runtime selectors. It reports D1
`0x80801806` inventory/quest-definition shape/size words, the variable
`0x808018ea` quest-index block, `0x80803484` display-row string hash fields,
optional active `0x80a5f241` kind-table hits, and compact u16 arrays in rows
such as `0x81060798`:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  .d1/quest-analysis/black-garden-idda-family-20260618 \
  --kind 0x1334 --kind 0x1346 --kind 0x1769 \
  --target-u16 0x01da --target-u16 0x1d4c --target-u16 0x188f \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin
```

Use repeated `--tag <full-row-tag> --dedupe-tags` for exact package-row
checks when several row directories contain duplicate extracts, for example
the Black Garden definition/display rows:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 --tag 0x80a616cb \
  --dedupe-tags
```

Exact tag probes also print a generic summary for rows whose `ref` is not one
of the currently decoded definition/display classes. This keeps direct-tail
checks observable for rows such as `0x80801963` and `0x808008be`, instead of
silently omitting them when no recognized u16-array wrapper is present.

When `--traffic-root` or `--jsonl` is provided alongside `--kind-table-row`,
the `active_kind_table=` annotation also includes selected-reference and
runtime-row counts for each package-side raw kind. Current Black Garden
definition/index raw kinds (`0x8bf7`, `0x8c09`, `0x9016`,
`0x9270..0x9272`, and `0x92c6..0x92c8`) all report
`selected_refs=0:runtime_rows=0` across the tracked corpus; known rendered
quest package rows such as `Nothing Left but the Fall` show the same zero
counts. Treat these as package/investment IDs, not selected-character active
quest runtime IDs.

Use it to keep readable package-name/package-row evidence separate from the
selected-character runtime compact kind and tail-selector problem.

For v1.24 inline descriptors, `decode_bap_schema_bits.py` and
`resolve_bap7b_descriptors.py` report each field's own location/tag, which precede
its control word by 12/8/4 bytes. Older output accidentally labeled a field with
the following field's location/tag; wire presence, widths, and traversal were
unaffected. The bounded native squad fixture test is
`python3 -m unittest discover -s tools/tests -p 'test_inline_schema_locations.py'`.

`tools/decode_bap_schema_bits.py` decodes v1.24 inline array-wrapper schemas
by default. It handles booleans, biased integers, real32, optional and dynamic
schema handles, fixed scalar arrays, and count-limited arrays. Use it to
inspect selected-character `0xeb4b8439` quest/item reference slots such as
`root.0.3.1[282]`; pass `--no-decode-arrays` only when comparing against the
older fixed-field walk.

`tools/summarize_selected_refs.py` is a focused parser for the known
selected-character `eb4b8439.root.0.3.1` reference block. Use it when mapping
quest, item, reward, or equipment-reference deltas without dumping the full
schema tree:

```sh
python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --context 731 --context 733
```

Some full selected-character load snapshots leave the compact reference area in
the residual body rather than the sparse-delta path decoded by the schema
walker. For those, use the raw bit scanner against runtime keys that appear as
`0x0eb6ac38` children in the same capture. Raw hits include the three optional
selected-reference metadata fields after the runtime key, printed as
`meta=a,b,c`, so full snapshots can be compared against sparse equip or quest
deltas:

```sh
python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --context 2 --raw-scan-runtime-keys --kind 0x972c
```

`tools/compare_selected_ref_windows.py` compares those raw-hit windows between
two selected-load snapshots. It is useful when checking whether a later quest
cluster came with nearby raw companion state outside the parsed sparse
selected-reference entries:

```sh
python3 tools/compare_selected_ref_windows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --left-label initial --right-label moon \
  --left-context 2 --right-context 2
```

`tools/analyze_quest_state_refs.py` is the quest-focused wrapper around the
selected-ref and runtime-row helpers. It prints full selected-load quest-like
refs, sparse selected deltas from generated quest/update exchanges, 155-byte
runtime-row kind/tail summaries, and the short objective/progression tuple
where the current `0x60000019d42416a9` row shape is present:

```sh
python3 tools/analyze_quest_state_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --no-events
```

Use `--event-token 0x0388 --event-context <request-context>` for narrow
quest-accept/progression exchanges, or omit those flags to scan the known
`0x0388` and `0x0321` generated-update tokens.

`tools/resolve_quest_step_kinds.py` resolves the character-load quest-step
compact kinds (the non-`0xfffb`-tail `0x0eb6ac38` rows) to investment identity.
Each quest step is an inventory item: compact kind `= decoded_index | 0x8000`,
resolved through the active `0x80a5f241` table. With a complete
live table dump it reports the `(public_hash, runtime_def_handle)` for each
quest step. The stale `0x80a5f178`/`0x187e` extract is not authoritative for
quest-region wire indices.

```sh
python3 tools/resolve_quest_step_kinds.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --context 2 \
  --kind-table-row .d1/runlogs/quest-kind-live-table-20260625/kind_table_live_after_inventory_rsp.bin
```

Readable step names come from `0x80803484` display rows via the Docker QuickTag
`static_item_name` example over the merged package mirror
`.d1/runlogs/pkg-merged-packages-hard`; the def-row -> display-row link is by
public hash, so it is not traversable in QuickTag's tag graph.

`tools/analyze_quest_support_mapping.py` joins the selected-reference/runtime
view to extracted package support rows and support parent tables. Use it when
checking whether a package-side support candidate, such as Black Garden
`0x94b7`, has matching runtime rows, selected refs, family words, a derived
tail candidate, and parent-table membership:

```sh
python3 tools/analyze_quest_support_mapping.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/observed-rows \
  --pkg-row-dir .d1/runlogs/black-garden-jade-package-20260618/rows-merged \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --candidate-kind 0x94b7 \
  --kind 0x972c --kind 0x9775 --kind 0x97c2 --kind 0x9887 \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 --kind 0x98f3
```

Use `--traffic-root captures/ps3/traffic` when the question is whether a
candidate appears anywhere in the durable decrypted BAP corpus. Explicit JSONL
paths and recursive roots can be combined; duplicate paths are ignored.
Parent-table memberships are de-duplicated by parent tag/ref/kind/shape/detail
so repeated extracted row directories do not inflate the membership count.

Observed active `0x98xx` quest support rows resolve under flat parent
`0x80aa9895`; Black Garden candidate `0x94b7` has the package-family words and
derived tail candidate but no observed runtime rows or selected refs.
Use repeated `--support-word-offset` values to add compact support-row columns
when comparing candidate rows against observed controls:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --parent-row-dir .d1/quest-analysis --parent-row-dir .d1/runlogs \
  --kind 0x98b5 --kind 0x98ba --kind 0x98c1 \
  --kind 0x98f3 --kind 0x94b7 \
  --support-word-offset 0x14 --support-word-offset 0x18 \
  --support-word-offset 0x1c --support-word-offset 0x28 \
  --support-word-offset 0x2c --support-word-offset 0x30 \
  --support-word-offset 0x34 --support-word-offset 0x48 \
  --support-word-offset 0x60 --support-word-offset 0x64
```

For Black Garden, this shows `0x94b7` shares the two-part support-row class
with observed high-slot row `0x98f3` (`w04=2`, `w2c=0x206`) but has different
child refs, different parent membership, and still no runtime/selected
observations.

Use `--include-support-range` with `--kind-min/--kind-max` when the question is
whether unobserved support rows in a range carry useful anchors. For the active
quest band, this prints all loaded `0x98a5..0x98ff` support rows instead of
only the observed selected/runtime rows:

```sh
python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --kind-min 0x98a5 --kind-max 0x98ff \
  --include-support-range \
  --support-word-offset 0x04 --support-word-offset 0x0c \
  --support-word-offset 0x34 --support-word-offset 0x48 \
  --support-word-offset 0x70
```

`tools/audit_black_garden_bridge.py` is the compact reproducibility command
for the current Black Garden proof boundary. It prints the readable display
row, definition-row active kind-table hits, zero selected/runtime counts for
package-side raw kinds, the `0x94b7` support lead, the active
`0x80aa9895/ref=0x80801b37` flat parent band, a broader all-`0x80801b37`
active-parent family scan, and observed active controls in one table:

```sh
python3 tools/audit_black_garden_bridge.py \
  --row-dir .d1/quest-analysis \
  --support-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --support-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --support-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --traffic-root captures/ps3/traffic \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin \
  --extra-kind 0x972c --extra-kind 0x9775 --extra-kind 0x97c2 --extra-kind 0x9887
```

Current output keeps the Black Garden add/progression boxes open:
`0x8bf7/0x8c09/0x9016` and index-derived raw kinds have zero selected/runtime
observations, `0x94b7` has package support and parent records but zero
selected/runtime observations, and observed active controls still calibrate
through runtime rows plus selected refs. The active parent-band section also
reports `family_counts 0x0118:54, 0x0242:27` and
`black_garden_anchor_check family_0x01da_children=0 anchor_word_children=0`,
so the current active band itself has no obvious Black Garden family,
definition, display, title-hash, or description-hash anchor.
The all-active-parent scan broadens that check across every extracted
`0x80801b37` parent row and reports parent/run/child counts plus whether any
joined support child carries fixed family `0x01da` or the current Black Garden
anchors. A zero there is still negative boundary evidence, not a substitute for
an active Black Garden runtime tuple.

`tools/analyze_pkg_family_scan_csv.py` summarizes package-wide raw family-word
CSV scans, such as the Black Garden `0x01da` scan, and joins the resulting
candidate low-word kinds against selected refs and runtime rows:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --summary-only
```

By default it filters for `ref=0x80801b4c`, size `0x25a`, and paired
big-endian `+0x0c/+0x70` family hits. Use this before treating a family-word
support row as a runtime selector: in the current Black Garden scan, the fixed
`0x01da` shape produces 165 package-side candidates and none of their low-word
kinds appears in the durable decrypted BAP corpus. Pass explicit
`--size`/`--require-offset` values to check nearby support-row variants such as
the `0x26a` rows with paired `+0x0c/+0x80` hits.

For a broader negative/triage pass over every raw row in a saved scan, disable
the default support-row filters:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --traffic-root captures/ps3/traffic \
  --any-ref --any-size --no-required-offsets --endian any --only-observed
```

The current broad `0x01da` pass has 456 raw candidates across 108 packages and
still zero observed selected/runtime kinds. The saved `0x0474` scan similarly
has 13 broad candidates and zero selected/runtime observations, with no
`0x80801b4c` support-row candidates.

The same helper can join those CSV candidates to extracted support parent rows
and mark parent groups that also contain observed active quest kinds:

```sh
python3 tools/analyze_pkg_family_scan_csv.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --word 0x1da --any-ref --any-size --no-required-offsets --endian any \
  --traffic-root captures/ps3/traffic \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --mark-kind 0x98b5 --mark-kind 0x98ba --mark-kind 0x9775 \
  --mark-kind 0x98c1 --mark-kind 0x98f3 --mark-kind 0x972c \
  --mark-kind 0x9887 \
  --summary-only
```

Current result: broad `0x01da` candidates have `parent_kinds=23` but
`marked_parent_kinds=0`; the fixed support-row filter has `parent_kinds=2`
and `marked_parent_kinds=0`. `0x80aa94b7` still appears only under the
`0x80801ab5` SEntityModel parent group, not in a parent group with the active
quest controls. The current fixed scan also exposes a low-word collision:
package row `0x80d09309` has a Black-Garden-family `0x01da` hit, but the
active-parent row with the same low word is `0x80aa9309`, whose support family
is `0x00de` and which has zero selected/runtime observations. Do not treat
low-word-only co-occurrence as a package-to-active bridge.

`tools/analyze_pkg_scan_cooccurrence.py` joins package-wide scan CSVs by full
row tag and package. Use it to test whether a filtered support-family candidate
set co-occurs with title/hash rows before treating a package clue as a readable
quest bridge:

```sh
python3 tools/analyze_pkg_scan_cooccurrence.py \
  .d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word1da.csv \
  --secondary title55=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word55f93db5.csv \
  --secondary desc679=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word679f807e.csv \
  --secondary title863=.d1/runlogs/black-garden-package-wide-scan-20260619/type10-size400-800-word8639835c.csv \
  --nearest 8
```

The current saved Black Garden scans have no same-tag and no same-package
co-occurrence between the fixed `0x01da` support candidates and the known title
or description hash hits. With `--nearest`, the closest fixed support-family
row to the saved Black Garden title/description hash row is still
`0x80aa94b7` in package `0x0154`, at package distance `0x28` from title row
`0x80a58447` in package `0x012c`; it remains a package-side clue, not a
runtime/materialization bridge.

For package-readable mapping rechecks, combine
`tools/analyze_quest_definition_rows.py`,
`tools/summarize_localized_query_hits.py`,
`tools/analyze_quest_support_children.py`, and
`tools/summarize_runtime_rows.py --traffic-root`. Saved QuickTag lookup logs
under `.d1/runlogs/` can distinguish readable package evidence, such as
`The Black Garden` title rows, from runtime selector proof. Treat
package-side support clues with no selected refs or runtime rows as unresolved
until a live capture or separate materialization bridge connects them to the
client's active quest rows.

`tools/summarize_runtime_rows.py` summarizes `0x0eb6ac38` runtime rows without
dumping the full schema tree. It reports the child key, bit-packed embedded
runtime key match, `root.3` compact kind at bit `0xd9`, and the empirical
16-bit tail selector at body offsets `0x6b..0x6c`:

```sh
python3 tools/summarize_runtime_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --length 155 --kind 0x98b5 --kind 0x98f3 --kind 0x972c
```

Use `--group-by-kind-tail` when checking whether a compact kind has a stable
tail selector across captures. Pass `--traffic-root captures/ps3/traffic` to
run the same check across the durable decrypted capture corpus without listing
each JSONL explicitly.

`tools/analyze_runtime_row_templates.py` groups `0x0eb6ac38` runtime rows
after normalizing known variable fields: embedded runtime key, compact kind,
and the `0x6b..0x6c` tail selector. Use it to test whether a synthetic quest
row still matches an observed row template after those fields are rewritten:

```sh
python3 tools/analyze_runtime_row_templates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --non-default-tail --show-examples --show-group-diffs
```

`tools/analyze_quest_runtime_selector_indices.py` correlates runtime selector
halfwords from the full `0x6b` selector run with structured package rows,
including quest-index blocks and recognized u16 arrays. Use `--only-targets`
for focused audits such as checking whether Black Garden package indices ever
appear as runtime selectors:

```sh
python3 tools/analyze_quest_runtime_selector_indices.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis \
  --target 0x188f --target 0x1d4a --target 0x1d4b --target 0x1d4c \
  --only-targets --hide-runs
```

`tools/analyze_quest_tail_selectors.py` correlates non-default 155-byte
`0x0eb6ac38` tail selectors with extracted `0x80aaNNNN` package support rows.
It prints `tail >> 3`, low selector flags, matching support-row metadata, and
an explicitly diagnostic two-part `0x80801b4c` support-row tail candidate. The
observed `0x98f3` two-part support row derives its captured tail `0x1d8b`; the
same relation currently gives Black Garden candidate kind `0x94b7` a
diagnostic tail candidate `0x188f`:

```sh
python3 tools/analyze_quest_tail_selectors.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --pkg-row-dir .d1/runlogs/destination-unlock/pkg-extract-97-99-support-20260617 \
  --pkg-row-dir .d1/quest-analysis/black-garden-broader-row-hits-20260618 \
  --candidate-kind 0x94b7
```

Treat that `0x188f` value as a package-derived diagnostic tail candidate, not
as a proven Black Garden runtime identity. Live Quest UI probes admitted the
`0x94b7/0x188f` row but rendered `Gloves of the Jade Rabbit`, so the value is
useful evidence for the package lead but is not sufficient for an add-quest
proof.

`tools/build_selected_ref_push.py` builds a narrow selected-character
`0xeb4b8439.root.0.3.1` sparse delta and wraps it as a BAP `0x7b` resource-list
payload accepted by `d1-server -bap-push-hex`. Use it for controlled
row-admission probes when you already know the selected-reference slot, compact
kind, runtime key, count/high-water value, and optional metadata fields:

```sh
python3 tools/build_selected_ref_push.py \
  --check \
  --sequence 0x345 \
  --count 94 \
  --entry 283:0x94b7:0x60000019d5b194b7:1,93,-
```

Pass `--bare` when assigning the payload to a shell variable for wrapper/server
push runs. A static inventory experiment clearing the first metadata field for
slot `44` used:

```sh
python3 tools/build_selected_ref_push.py \
  --check --bare \
  --sequence 0x240 \
  --count 98 \
  --entry 44:0x8145:0x60000019d5aac2d8:-,1,0
```

That exact inventory shape produced `porpoise` in live replay, so treat it as
a negative static-clear probe rather than a proven shimmer/seen-state toggle.

Historical inventory-acquisition and Black Garden push modes belonged to v1
and are retired. Their field hypotheses and negative results remain in the June
2026 progress logs; use the offline extractors for comparison, and the current
typed inventory API for supported owned-item operations.

`tools/extract_bap_push_hex.py` prints captured BAP frame payloads for offline
comparison. Its legacy push-hex format is not a v2 server injection interface:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 1614
```

Use `--bare` for a machine-readable payload entry. Preserve capture state,
connection and frame provenance when comparing it to generated current state.

`tools/mutate_selected_account_push.py` starts from a captured selected-account
`0x08`/`0x09` frame, mutates selected-account body-relative bytes, halfwords,
or words, and emits a legacy push-hex entry for offline inspection where
only a few candidate state-row fields should change while preserving the rest
of the captured envelope. One already-tested Xander candidate copies the
pre-offer row's kind-`0x05` row class, adjacent status words, lookup word, and
correlated flag words from frame `79684` into post-accept frame `84406`:

```sh
python3 tools/mutate_selected_account_push.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 84406 \
  --copy-from-frame-order 79684 \
  --selected-account-kind 0x05 \
  --copy-word 0x08 --copy-word 0x10 --copy-word 0x14 \
  --copy-word 0x24 --copy-word 0x28 --copy-word 0x2c
```

That changes seven bytes in the post-accept row:
`body+0x0b`, `+0x12`, `+0x17`, `+0x27`, `+0x28`, `+0x2c`, and `+0x2d`.
The narrower live probes that copied only `+0x24`, or copied
`+0x08/+0x24/+0x28/+0x2c`, were valid negatives as delivered/paced.

For selected-account window probes, the same extractor can filter by connection
index, clock window, selected-account response kind, and emit one
comma-separated list for `-bap-push-hex`:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:58.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --selected-account-kind 0x05 --join
```

Use `--all` to print each matching entry with metadata instead of failing on a
multi-match window, `--max-count N` to trim an ordered match set, and
`--summary` to print counts/frame metadata without dumping push hex. Summary
frame rows are numbered `#001`, `#002`, etc., which is useful when planning
suffix probes from a larger selected-account window. Use
`--match-index-start N --match-index-end M` to keep a 1-based inclusive range
after the other filters; summaries preserve the original match ordinals.

For the Moon fly-in cutscene negative control, the cutscene-time server frame
from `20260616-172247` is selected-account BAP `0x09` frame order `459`; the
following selected-account poll is activity-connection BAP `0x08` index `39`.
That packet-only probe can be prepared as:

```sh
CUTSCENE_STATUS=$(
  python3 tools/extract_bap_push_hex.py \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --frame-order 459 --id 0x09 --bare
)
```

The extracted value is an offline comparison input; the capture wrapper no
longer accepts replay/push flags.

Use `tools/analyze_bap_activity_launches.py` to summarize protobuf-like
`0x2a/0x2b` director/activity selection pairs. This is useful for cutscene and
launch correlation because it extracts the subtype, dynamic token, nested
field-11 selection body, paired `0x2b` state body, and nearby activity BAP
handoff:

```sh
python3 tools/analyze_bap_activity_launches.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl
```

In the June 16 captures, the Moon launches share subtype-4 selection
`f1=0xa4e2dee90d f2=0xf4b3a6a406`. Other Earth/Old Russia mission launches
share the same paired `0x2b` response-state hash, so the request selection body
is the cleaner destination discriminator.

Main-session resources come from current DB and validated admission state.
Capture replayers, capture-delay options and external file readiness gates have
been removed. Activity readiness follows the owned service protocol.

`go run ./v2/cmd/d1-fixture-catalog -output <path>` remains an offline preservation
helper. Run it from the repository root: the command explicitly reads the two
documented seed captures. Its pure BAP decoder has no filesystem discovery or
capture loading, and the serving binary does not call this command.

For the historical Xander Tower offer neighborhood, inspect captured rows
without replaying them into a current account:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --summary
```

Frame `79684` precedes the distinctive Xander offer selector; frame `79696`
is its matching materializer. Historical live row-injection experiments and
negative results remain in the June 2026 progress logs. They are not current
launch instructions or proof of a working vendor affordance.

`tools/analyze_selected_account_offers.py` groups selected-account `0x15`
query/offer selector requests with the preceding same-connection server rows
and the following selected-account `0x0b` materializer. Use it when isolating
Tower vendor/NPC offer branches, especially to separate the client-chosen
selector from the server row that likely made that selector available:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:13:00 --end 17:13:05 \
  --all --lookback-seconds 6.0 --lookahead-seconds 2.0
```

Use `--table` and `--only-response-class offer-tail` when you need a compact
one-row-per-branch report with the request selector, immediate predecessor row,
predecessor timing/word columns, and following materializer fingerprints:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --lookback-seconds 8 --lookahead-seconds 1.5 \
  --focus-suffix 0000c802000000000000 \
  --only-response-class offer-tail --table
```

Use `--family-summary` for a grouped branch-family report. This is easier to
read during corpus checks because it groups by response class, request suffix,
immediate predecessor signature, and materializer family:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --family-summary --only-response-class offer-tail \
  --focus-suffix 000000c80200000000000000 \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Add `--aggregate` when scanning more than one path or a `--traffic-root`; this
merges the branches into one grouped report and labels examples with their
capture directory:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --focus-suffix 000000c80200000000000000 \
  --family-summary --only-response-class offer-tail --aggregate
```

Pass `--elf .d1/ps3-capture/EBOOT.1.24.elf` to append the decoded
kind-`0x05` predecessor `body+0x24` descriptor lookup, and
`--traffic-root captures/ps3/traffic` to scan the durable decrypted corpus:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --table --only-response-class offer-tail \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

In the current corpus, Xander is the only offer-tail branch with the
`0x15/c802` request suffix and an immediate kind-`0x05`, len-`62`
`actions` predecessor resolving to descriptor index `0x82`.

`tools/analyze_selected_account_state_rows.py` summarizes selected-account
server `0x09` state rows, with filters for row kind, clock window, body length,
and contained hex bytes. Use it to compare candidate Tower/world-state rows
before a client-side vendor branch:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:58 --end 17:13:05 --body-len 62 \
  --show-words --diff-by-offset --tail-len 14
```

Use `--traffic-root captures/ps3/traffic` for corpus checks. The per-capture
clock filters still apply to each individual capture, so leave `--start` and
`--end` off when checking whether a row shape appears anywhere.
Use `--global-summary` to aggregate matching rows across all inputs instead of
printing one block per capture, and repeat `--summary-word-offset` when several
candidate fields should be counted. `--only-nonempty` suppresses empty
per-capture blocks for focused row listings.
Pass `--any-kind` to scan all selected-account server row kinds, and use
repeated `--lookup-low` values when checking whether `body+0x24` low-index
descriptor selectors appear anywhere in the corpus.

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 \
  --global-summary \
  --summary-word-offset 0x08 --summary-word-offset 0x24 \
  --summary-word-offset 0x28 --summary-word-offset 0x2c \
  --decode-kind05-lookup \
  --elf "/path/to/EBOOT.BIN"
```

Current `actions.vectorConversion` companion-selector corpus check:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --lookup-low 0x82 --lookup-low 0x8a \
  --lookup-low 0x1a8 --lookup-low 0x1d2 \
  --lookup-low 0x2a4 --lookup-low 0x2f8 \
  --global-summary --summary-word-offset 0x24 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --lookup-branch-summary --next-client-window 3 \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Across the durable captures this finds six rows, all kind `0x05`. The Xander
rows are the three `raw=0x20000082` hits in `20260616-161919`; the only
companion hit is one `raw=0x000022a4` row in `20260604-192525`, followed by an
ordinary `0x0f` poll. There are no `body+0x24` hits for `0x1a8`, `0x1d2`, or
`0x2f8`. A focused `0x28c/0x2a4/0x2b4` scan shows that the `0x2a4` row is
between same-shape `actions.vectorConversion` rows that now decode as
`copy_f64` and `copy_u64`, so treat the trio as a descriptor-family state
update, not a direct branch trigger.

With `--lookup-branch-summary`, the same focused corpus command groups each
descriptor row by the next same-connection selected-account client request:
the three `raw=0x20000082` rows split into two ordinary `0x0f` polls and one
long `0x15/c802` Xander selector; `raw=0x00000082` also leads to an ordinary
`0x0f` poll, `raw=0x000022a4` leads to an ordinary `0x0f` poll, and
`raw=0x2000008a` leads to a `0x12` report. That keeps the final
`0x20000082` row as the only durable row in this descriptor family that
precedes the Xander branch.

For the Xander capture, the three `raw=0x20000082` rows are a short
action-vector ramp, not a one-bit quest marker. Only the final row is followed
by the unique durable `0x15/c802` branch:

```text
frame 79358: w28=0x42100000 w2c=0x20ba0575 tail=...344d0 next=0x0f poll
frame 79542: w28=0x82100000 w2c=0x20ca0575 tail=...34670 next=0x0f poll
frame 79684: w28=0xc2100000 w2c=0x20da0575 tail=...347e0 next=0x15/c802
```

With `--decode-action-vector-wire`, the same three rows expose the packed
after-selector ramp as `wire_b0_hi2=1/2/3` and `wire_b2d_hi=0xb/0xc/0xd`;
the final pre-selector packed payload is
`c210000020da0575fc810800000000029418000347e0`. This output is the
selected-account wire payload after the descriptor selector, not the decoded
action object consumed by the client comparator helper.

This keeps `body+0x24 = 0x20000082` as an `actions.vectorConversion`
comparator selector, not a visible NPC-toggle proof by itself.

Use `tools/analyze_selected_account_bursts.py` when branch outcome matters more
than individual rows. It groups selected-account server responses by
same-connection client request and prints the next selected-account client
branch:

```sh
python3 tools/analyze_selected_account_bursts.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:54 --end 17:13:05 \
  --lookup-low 0x82 \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

For the Xander window this shows three `index=0x82` bursts. Phases 1 and 2
lead to ordinary `0x0f` polls; phase 3 is a one-row burst at frame `79684`,
then the client emits the unique long `0x15/c802` selector 25.2 ms later.
Across the durable traffic root, `--lookup-low 0x82 --branch-kind 0x15`
prints only that final Xander burst.

Use `--dump-vectorconversion-static` when the backing descriptor/helper state
needs to be audited without manual disassembly:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-vectorconversion-static --static-ref-limit 8
```

The dump prints the tuple helper cluster (`0x00253800..0x00253a94`) and the
selected-account descriptor entries for `0x82`, `0x83`, `0x1a8`, `0x1d2`,
`0x2a4`, and `0x2f8`. This is for narrowing the decoded
`actions.vectorConversion` backing-state path; broad helper caller counts mean
these routines are not standalone NPC marker bits.

Current Xander corpus check: len-62 `sensor_auth_update` rows with
`body+0x24 = 0x20000082` appear three times, all in
`20260616-161919`. The final pre-selector row is unique when filtered by tail
`9418000347e0` or by `+0x2c = 0x20da0575`; it has
`+0x08 = 0x86c0a00b`, `+0x24 = 0x20000082`, `+0x28 = 0xc2100000`, and leads
25.2 ms later to the long `0x15/c802` selector.

Use `--show-next-client` to annotate each server state row with the next
same-connection selected-account client request. Add `--next-client-kind` when
keepalives or incidents would otherwise hide the branch request you care about.
This is useful for checking whether a candidate state row actually precedes a
branch choice such as Xander's long `0x15/c802` offer selector:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:04.3 \
  --kind 0x05 --show-next-client --next-client-kind 0x15 \
  --next-client-window 3
```

Use repeated `--frame-order` filters when the comparison rows are
non-contiguous. For the current Xander before/after boundary, this compares
the two pre-offer rows against the post-accept ordinary branch row in one
offset diff:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x50 \
  --diff-by-offset --diff-by-byte --max-byte-offset 0x50 \
  --decode-kind05-lookup --decode-action-vector-wire
```

For that boundary, `--decode-kind05-lookup` applies the current-ELF
kind-`0x05` handler's `body+0x24` split. The Xander pre-offer rows decode as
`group=0,index=0x82`, while the post-accept ordinary-branch row decodes as
`group=0,index=0x8a`. `--diff-by-byte` still exposes the adjacent raw byte
differences, including `body[0x0b] = 0x0b` before offer versus `0x07`
post-accept.

Pass `--elf /path/to/current/EBOOT.BIN` with `--decode-kind05-lookup` to also
resolve that low index through the selected-account pointer-table region at
`0x01898168`. In the current 1.24 ELF, indices `0x00..0x30` are the known
kind-name strings, while the adjacent helper vectors begin at `0x34`. With
`--elf`, the summary header also prints the selected-account kind name; for
the current Xander row class, kind `0x05` is `sensor_auth_update`. The Xander
pre-offer `index=0x82` slot resolves to `0x01850ee0` with first descriptor
entry `0x00e3e54c/0x01891798`; the post-accept ordinary branch `index=0x8a`
resolves to `0x01850f20` with first descriptor entry
`0x00e3ce00/0x01891798`. The analyzer also resolves the shared second
descriptor pointer's first schema field when available; for this Xander slice,
both entries report `schema0=kind=0x16140000:offset=0x3c:name=actions`, so the
meaningful split is the first descriptor routine, not a different schema field.
The current static classifier labels `0x00e3e54c` as
`build_compare_action_vectorConversion_span_0x1f4`: it builds a generated
byte/u16/u16 action-vector tuple and compares it through `0x00e3e318`. Treat
that as a comparator over backing action/vector state, not as a direct
wire-field copy or passive quest-marker bit. The compare helper uses decoded
object offsets (`+0x54/+0x56`, bit 1 of `+0x58`, and nested state at decoded
object `+0x10`), so copying the raw selected-account bytes after `body+0x24`
is not expected to reconstruct the visible Xander branch by itself.

Use `--dump-kind05-static-range START[:END]` with `--elf` to inspect the
current-ELF pointer-table region directly, without a JSONL input:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --elf "/path/to/EBOOT.BIN" \
  --dump-kind05-static-range 0x7c:0x90
```

`tools/analyze_selected_account_materializers.py` lists and compares
selected-account `0x09` kind-`0x0b` materializer rows. For Xander, compare the
1701-byte offer-tail materializer against same-target ordinary controls:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 74812 --frame-order 79696 --frame-order 84695 \
  --focus-frame-order 79696 \
  --control-frame-order 74812 --control-frame-order 84695 \
  --preview-bytes 24 --show-words --word-diff \
  --word-diff-limit 0x40 --min-block 0x80 --max-blocks 8
```

Frame `79696` is the Xander offer materializer. It shares a `0x60e`-byte
central block with ordinary controls `74812` and `84695`, shifted from control
offset `0x80` to focus offset `0x61`, and differs in early header words plus
the final offer tail. Use this before trying a tail-only materializer mutation.
Use `--family-summary --summary-only` to group materializers by body words
`+0x08/+0x0c` and show the preceding selected-account client request. For the
Xander window:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:14:30 --contains 05401d16 \
  --family-summary --summary-only
```

The `0x05401d16/0x40aff800` family has ordinary materializers before and after
Xander, while frame `79696` is the single same-family offer-tail row and is
preceded by the long `0x15/c802` selector.

The same helper accepts directories or `--traffic-root`, plus `--only-family`
and `--only-nonempty`, for corpus checks:

```sh
python3 tools/analyze_selected_account_materializers.py \
  --traffic-root captures/ps3/traffic \
  --only-family 0x05401d16/0x40aff800 \
  --family-summary --summary-only --only-nonempty
```

Add `--tail-class offer-tail` to prove that the same-target Xander offer-tail
materializer appears only in `20260616-161919` among the durable capture set.

`tools/analyze_inventory_lifecycle.py` correlates `0x0eb6ac38` runtime item
rows, selected-character reference metadata, generated `0x0193` item-key
actions, and optional later full-snapshot metadata. Use it when checking
whether item acquisition, equip/apply, or later snapshots actually clear a
candidate new/shimmer field:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --only-targeted \
  --scan-client-key-payloads
```

`--scan-client-key-payloads` scans every client-to-server BAP payload for the
selected runtime keys. In `20260616-161919`, all targeted created-item hits are
exactly big-endian generated requests shaped `0x0193 <runtime-key> 00`; the
Sterling-created keys at `17:17:50..17:18:14` have no client-to-server key hits
in that capture.

`--scan-selected-key-payloads` scans server-to-client selected-character
`eb4b8439` child payloads for those runtime keys. This is useful for the
388-byte `0x0193` response summaries, where targeted item keys appear in a
byte-aligned key table at offsets such as `0xd9`, `0xf9`, and `0x101`.
Raw byte windows around those hits show contiguous runtime-key table entries,
not adjacent per-key seen flags; Sterling-created keys have no byte-aligned
hits in the later full selected-child table.

`--scan-client-kind-incidents` scans client selected-account kind-`0x12`
incident bodies for the selected compact item kinds. This catches the
post-acquisition reports that carry only a compact kind, such as Sterling
`0x954b`/`0x954f` at body offset `0xcf`, and uses a two-second per-item summary
window by default so same-kind duplicate acquisitions are easier to separate.
These hits are kind-only and are not runtime-key seen-clear proof.

`--timeline` prints the chronological selected-reference appearances for each
created runtime key. Add `--timeline-neighbor-slots 1` when checking equip/apply
or seen-state candidates, because captured `0x0193` responses can update the
created slot with metadata-only entries and also touch the preceding slot:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --later-full-jsonl captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 \
  --key 0x60000019d5b18807 \
  --timeline --timeline-neighbor-slots 1
```

In the focused Sterling/control window, the two equipped controls get
metadata-only `0x0193` response entries such as `slot44:-,1,-` and
`slot85:-,5,-`. The three Sterling-created rows have no post-create
selected-reference timeline entry in the primary capture; their later
`meta2=0` values only appear in the later full snapshot. Treat that as a
normal full-snapshot materialization clue, not as a captured hover/seen clear.

`tools/analyze_inventory_action_responses.py` summarizes the server rows
returned for generated `0x0193 <runtime-key> 00` equip/apply requests. Use it
to check whether the response carries a runtime item row, a target compact
kind, or only equipment/container movement deltas:

```sh
python3 tools/analyze_inventory_action_responses.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --key 0x60000019d5aac2d8 \
  --key 0x60000019d5b19e20

python3 tools/analyze_inventory_action_responses.py \
  --traffic-root captures/ps3/traffic \
  --summary-only
```

Across the durable corpus, all 17 observed `0x0193` responses include a p0
`0x30d274d2` child and zero `0x0eb6ac38` runtime item children; none of the
p0 bodies contain the compact item kind. The June 16 created gear controls do
not carry their full target keys in p0 either. Treat these responses as
equip/container movement evidence, not a proven new/shimmer clear.

`tools/compare_inventory_runtime_snapshots.py` compares created
`0x0eb6ac38` runtime item bodies against a later full snapshot. This checks
whether equip/apply or passive full-snapshot materialization changes the
persistent runtime row body, independent of selected-reference metadata:

```sh
python3 tools/compare_inventory_runtime_snapshots.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --later-context 2 --only-created-with-selected-entry
```

Add `--only-targeted` to limit the table to created rows later targeted by
`0x0193 <runtime-key> 00`. In the June 16 comparison, all surviving created
selected item rows have `body_equal=True`, so the known equip/apply and
Sterling acquisition controls do not move a persistent `0x0eb6ac38` body bit.

Use `--start`, `--end`, `--only-created-with-selected-entry`, and `--summary`
for compact window checks. For the Sterling/new-item window, add
`--kind-max 0x95ff` to exclude the quest/objective-shaped `0x97xx`/`0x98xx`
rows and show only the two equipped controls plus the three Sterling item
creations.

For live RPCS3 runs that only have `d1-server.log`, use
`tools/summarize_server_bap.py` to get a compact BAP timeline or generated
token summary. Add `--key <runtime-key>` to scan client plaintext for a target
item instance in both byte orders. Add `--generated-body-summary <token>` when
you need per-request payload hashes, successive byte diffs, and optional
`--needle-hex`/`--needle-ascii` payload scans:

```sh
python3 tools/summarize_server_bap.py \
  .d1/runlogs/inventory-acquisition-hover-new-material-20260619/d1-server.log \
  --key 0x60000019d5b18807 \
  --generated-summary --summary-only

python3 tools/summarize_server_bap.py \
  .d1/runlogs/inventory-acquisition-hover-new-material-20260619/d1-server.log \
  --generated-body-summary 0x02be \
  --needle-hex 60000019d5b18807 \
  --needle-hex 954b \
  --needle-ascii "YELLOW CHROMA" \
  --summary-only
```

For the fresh material hover probe this reports eight `0x02be` refresh
requests plus the normal setup tokens and `key_hits=0` for every token/length
group. The body summary shows the acquisition refresh changes only offsets
`+0x0429/+0x042a`, later pre-hover refreshes stay byte-identical, and the
post-hover refresh changes only `+0x0429`; the inserted item key, compact kind,
and name have zero payload hits. That makes the no-hover-clear result
reproducible even without a `decrypted_bap.jsonl` sidecar.

`tools/find_inventory_seen_candidates.py` scans decrypted BAP captures for
created selected-character item rows whose runtime keys appear in later
client-to-server packets. Inputs may be individual JSONL files or capture
directories; directory inputs recursively expand to any
`decrypted_bap.jsonl` files, including ignored live runlogs. Use
`--suspicious-only` to suppress the known equip/apply shape and print only rows
with repeated hits or a packet other than `0x0193 <runtime-key> 00`. Add
`--totals-only` for wide corpus checks where per-capture summaries are too
noisy. By default the scanner keeps the known 155-byte runtime item row shape;
pass `--length 0` to accept every `0x0eb6ac38` runtime payload length when
checking whether quest/progression or other selected rows were skipped:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --length 0 --kind-min 0x8000 --kind-max 0xffff \
  --suspicious-only --totals-only
```

Add `--token-summary` to also count selected generated request tokens across
the same input set. By default it summarizes the item-family neighborhood
`0x0192..0x0195`; pass `--summary-token 0xNNNN` to choose a different token
set. The current root-level corpus run reports `0x0192=3`, `0x0193=17`,
`0x0194=0`, `0x0195=7`, `0x0196=6`, `0x0389=0`, and `0x0709=0` when the
expanded current-ELF reward/action table tokens are requested, making the
absence of durable `0x0194`, `0x0389`, and `0x0709` packets directly
reproducible.

Add `--scan-kind-payloads` when checking whether later client packets contain
the created row's compact kind without carrying the runtime key. For focused
windows, pair it with a compact-kind range and `--kind-hit-window`:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind-min 0x954b --kind-max 0x954f \
  --scan-kind-payloads --kind-hit-window 90
```

Those hits are 16-bit kind-only matches, so use them as incident/report
evidence rather than as item-instance seen-clear proof. For selected-account
`0x08`/`0x09` frames, the scanner prints both the full BAP payload offset and
the selected-account envelope body offset (`sa_kind=...:body_off=...`), which
matches the offsets used by `analyze_inventory_lifecycle.py
--scan-client-kind-incidents`.

Add `--creation-summary` to group selected item creations by the generated
request token immediately preceding the runtime row. This is useful for
separating acquisition-style creations from later equip/apply traffic without
reading every verbose row:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --token-summary --scan-kind-payloads --kind-hit-window 30 \
  --creation-summary --suspicious-only
```

In the June 16 capture, the three Sterling `0x0192` creations group together
with zero later key-bearing client hits and three compact-kind incident hits.
The root-level durable corpus currently reports exactly three `0x0192`
requests, all in that Sterling window, all 17 bytes long, all keyless package
opens. Use `tools/diff_bap_capture.py exchange --token 0x0192 --scan-keys` to
print the decoded request fields (`package_key=0`, tail bytes), p4 admission
children, and generated-completion sequence refs for those exchanges.
With `--length 0 --kind-max 0xffff`, the June 16 scan widens from 22 to 38
selected runtime rows, mostly adding quest/progression rows, and the durable
corpus widens from 24 to 41 rows. The key-bearing result is unchanged:
corpus-wide, every later item-key hit is still the ordinary
`0x0193 <runtime-key> 00` action, and there are zero suspicious key-bearing
seen-clear candidates.

The ignored live-runlog corpus can be checked the same way:

```sh
python3 tools/find_inventory_seen_candidates.py \
  .d1/runlogs \
  --kind-max 0x95ff --suspicious-only --token-summary \
  --summary-token 0x0192 --summary-token 0x0193 \
  --summary-token 0x0194 --summary-token 0x0195 \
  --summary-token 0x0196 --summary-token 0x0389 \
  --summary-token 0x0709 --totals-only
```

The current local-runlog scan covers 506 JSONLs, finds 10 created selected
item rows, and still reports zero key-bearing hits, zero suspicious candidates,
and zero item-family generated request tokens in this set.
The widened `--length 0 --kind-max 0xffff` local scan currently covers 507
JSONLs, finds 35 selected runtime rows, and still reports zero later key hits
and zero `0x0192/0x0193/0x0194/0x0195/0x0196/0x0388/0x0389/0x0709` generated
requests in that set.

Do not treat the `rpcs3_rsp_probe.py` `task18-dispatch-row1c-gate` breakpoint
label "generic row dispatch marks row seen" as an inventory hover/shimmer
finding. The decoded v1.24 dispatcher window updates task bitmasks at
`+0x440` and `+0x448` based on generic row callback return values; it is task
row bookkeeping for row `0x1c`, not a selected item state field.

`tools/analyze_item_action_dispatch.py` validates the current boot-ELF item
action dispatcher anchors without Ghidra:

```sh
python3 tools/analyze_item_action_dispatch.py
```

It checks the installed RPCS3 `EBOOT.BIN` hash, the
`cui::c_item_progression_reward_item_container` string at `0x0133ec0c`, the
`row+0x64` switch key, and the case `0..14` mappings to
`0x0385`, `0x0387`, `0x0389`, `0x0192`, `0x0193`, `0x0194`, `0x0195`,
`0x0196`, `0x0388`, and `0x0709`. It also prints the nearby
`cui::c_investment_item_widget` and
`c_cui_loot_pickup_item_server_message_component` enum/display tables so those
UI-only state tables are not mistaken for generated item requests. It also
groups generated-request wrappers by normalized instruction template; in the
current boot ELF, `0x0193` and `0x0194` share one template and both stage a
u64 argument from `r27/r28`. The decoded UI tables are local byte stores:
investment item widget cases store
`state_byte` values `2,0,2,1,0,3` with `stb r5,0(r3)`, loot pickup state cases
store `state_byte` values `0..4` with `stb r6,1(r31)`, and loot pickup display
cases store `display_byte` values `0,1,1,2,2` with `stb r3,0(r31)`. They do
not look like generated request builders or persistent item-row state fields.

The analyzer also prints `investment_widget_static_path`, which preserves the
deeper `cui::c_investment_item_widget` render/update path. Current v1.24
anchors are render/update `0x007d70a8`, state mapper `0x007d6fa0`, flag helper
`0x00470554`, status helper `0x004704e0`, fallback item lookup `0x004703c4`,
and deferred item-id status/cache update `0x007d7358 -> 0x0046ff4c`.
Instruction checks pin the local flag-helper bit ORs and the widget
`+0x72`/`+0x70` deferred item-id stores, the later reload/clear of `+0x72`,
the status-helper read from item/status byte `+0x50d0`, the local classifier
that maps that byte to display enum `1` or `2`, and the flag-helper predicates
that set bits through local/global UI checks including selector/hash
`0x01ad5da4`.

The same run also prints `investment_flag_helper_caller_contexts`, which pins
every direct caller of `0x00470554`. The verified callers are
`0x007a9fec`, `0x007ad46c`, `0x007c2fb4`, `0x007d7118`, and `0x007df528`.
Their anchored instruction checks show the helper output being reloaded from a
caller-local stack byte and projected into object bytes `+0x8b/+0x8c`, render
resource selection, the main investment item widget display path, or local
object halfword flags `+0x5c`. This keeps the two-bit flag-helper path in the
client presentation/object-state bucket; it is not a generated request builder
and does not identify a persistent server row/field for shimmer.

The same analyzer prints `investment_status_byte_static_path` for the
`+0x50d0` item/status byte. It separates all 19 executable low-16-bit
`0x50d0` hits from the 12 actual memory uses (`lbz=5`, `lwz=3`, `stw=3`,
`stb=1`) and verifies the only direct byte store:

```text
0x00c44700 stb r3,+0x50d0(r26) word=0x987a50d0
```

That store writes constant enum `5` inside the local status aggregation
routine `0x00c44204`. The same routine increments local `+0x50cc/+0x50d4`
counters, copies the status enum into a local event byte, maps it through
table `0x013c27b0`, and emits the event through `0x00c4fdc4`. A separate
comparison path checks the byte against enum `4`, and the `0x0046ff4c` branch
target remains an item-id status/cache sync helper, not a proven seen-clear
mutator. This is useful for client UI RE, but it is not yet a server-side
selected-reference or runtime-item shimmer field.

For future hover/inspect captures, the useful static item-family neighbor is
generated request token `0x0194`. In the current boot ELF, the item-action
dispatcher uses row action code `5` (`row+0x64`) for observed
`0x0193 <runtime-key> 00` equip/apply and action code `6` for the adjacent
`0x0194` wrapper. The normalized wrapper-template grouping confirms the body
shape is the same u64-key serializer as `0x0193`, so the expected packet is
`0x0194 <runtime-key> 00`. The progression/reward item-container component
string and absence of any `0x0194` caller outside that action table mean this
is not a plain hover/seen-clear candidate without packet or UI proof.
The observed neighbor `0x0196` is not a shimmer clear in current evidence: the
six durable primary-capture examples use 17-byte non-runtime-item-key bodies
and are followed only by compact acknowledgements plus `0xeb4b8439`
selected-summary rows.
`tools/rpcs3_rsp_probe.py` probe `generated-request-builder-v124` now includes
the `0x0192..0x0195` token load/submit breakpoints plus the action-code
`5`/`6` wrapper callsites.

For quick current-ELF reference checks without Ghidra,
`tools/elf_ppc_refs.py` reports direct PPC branch targets plus allocated
big-endian 32-bit and 64-bit literal/pointer hits:

```sh
python3 tools/elf_ppc_refs.py \
  "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  0x00471ed4 0x0133ec40
```

Use `tools/item_kind_catalog.py` to inventory observed runtime item compact
kinds from decrypted captures:

```sh
python3 tools/item_kind_catalog.py captures/ps3/traffic
```

The catalog reports `0x0eb6ac38` runtime item rows, their raw compact wire
kind, schema-decoded/package-entry candidate value, candidate base globals tag
`0x80aa0000 | raw_kind`, candidate globals package/entry index, observed
runtime keys, and currently proven labels such as raw `0x8e0e`/
`KHVOSTOV 7G-02` and raw `0x8e17`/`MARSHAL-A`. Pass an extracted active
`0x80a5f241` row with `--kind-table-row` to resolve public hashes to raw BAP
kinds statically.

Known empirical labels and public hashes can be queried directly:

```sh
python3 tools/item_kind_catalog.py --lookup-name Khvostov captures/ps3/traffic
python3 tools/item_kind_catalog.py --lookup-public-hash 0x1cba8a98 captures/ps3/traffic
python3 tools/item_kind_catalog.py --lookup-investment-tag 0x80a5e02f captures/ps3/traffic
python3 tools/item_kind_catalog.py --lookup-compact-kind 0x8e0e captures/ps3/traffic
python3 tools/item_kind_catalog.py --lookup-compact-tag 0x80aa8e0e captures/ps3/traffic
python3 tools/item_kind_catalog.py --lookup-resource-tag 0x80aa8e0e captures/ps3/traffic
```

If package analysis has already identified a runtime resource entity in the
`ps3_globals_0154_0.pkg` `0x80aaNNNN` family, `--lookup-resource-tag` still
prints the legacy wire conversion. Treat that as a correlation for observed
compact kinds, not as the public-hash resolver. The current static resolver is
the active investment-manager table `0x80a5f241`.

Gjallarhorn now resolves through the active kind table:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-public-hash 0x4bf4be3f \
  --kind-table-row /tmp/d1-item-static/tag_meta/80a5f241_ref-80801933_type-10_subtype-00.bin \
  captures/ps3/traffic
```

That command reports decoded index `0x0825`, raw BAP kind `0x8825`, public hash
`0x4bf4be3f`, and row tag `0x80a615f8`. The stale `0xd43119c4` value should
not be used for this local D1/Taken King package set.

The same raw kind can be reached from the base public-index investment row tag
or the active kind-table row tag:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-investment-tag 0x80a5dbf3 \
  --public-index-row .d1/charm-analysis/80a58051_ref-80801933_type-10_subtype-00.bin \
  --kind-table-row /tmp/d1-item-static/tag_meta/80a5f241_ref-80801933_type-10_subtype-00.bin \
  captures/ps3/traffic

python3 tools/item_kind_catalog.py \
  --lookup-kind-row-tag 0x80a615f8 \
  --public-index-row .d1/charm-analysis/80a58051_ref-80801933_type-10_subtype-00.bin \
  --kind-table-row /tmp/d1-item-static/tag_meta/80a5f241_ref-80801933_type-10_subtype-00.bin \
  captures/ps3/traffic
```

If you have extracted the base `0x80a58051` public-hash index row with
`tiger-pkg`, pass it to show the separate package-side
`public_hash -> investment_tag` result:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-public-hash 0x1cba8a98 \
  --public-index-row .d1/runlogs/item-kind-probes/pkg-extract-base/80a58051_ref-80801933_type-10_subtype-00.bin \
  captures/ps3/traffic
```

This package index does not produce the BAP compact item kind by itself. It
only confirms the public/API hash side of the lookup, for example Khvostov's
`0x1cba8a98 -> 0x80a5e02f` investment tag.

To extract the active kind table, use the update package set and tag
`0x80a5f241` from `ps3_investment_globals_012f_4`. Keep the extracted rows local under `.d1` or `/tmp`; they are
derived game package payloads and should not be committed.

```sh
PACKAGES="$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/a0000001/packages" \
OUT=.d1/runlogs/item-kind-probes/pkg-extract-active-kind-table \
.d1/tiger-pkg/d1-tiger-docker.sh 80a5f241
```

The `tag_meta --extract-dir` output has a four-byte prefix; the tool detects
both prefixed and raw row payloads. The row has 12-byte entries:
`u32 public_hash, u32 zero, u32 investment_item_row_tag`; entry index `idx`
maps to raw BAP kind `idx | 0x8000`.

To include the package name-resource path, also pass the public-index row and
item string index row. The tool will compute
`public_hash -> item_index -> string_row_tag` and can auto-open matching
`<tag>_*.bin` rows from a directory:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-public-hash 0x4bf4be3f \
  --kind-table-row /tmp/d1-item-static/tag_meta/80a5f241_ref-80801933_type-10_subtype-00.bin \
  --public-index-row .d1/charm-analysis/80a58051_ref-80801933_type-10_subtype-00.bin \
  --item-string-index-row .d1/charm-analysis/80a5801a_ref-808034c7_type-10_subtype-00.bin \
  --item-string-row-dir .d1/charm-analysis \
  captures/ps3/traffic
```

For Gjallarhorn this prints item index `2075`, string row tag `0x80a5ceac`,
and the per-item string references, including name ref
`index_word=0x008d0000,string_hash=0x4cf4d660`. Rendering that hash to English
still requires localized string bank resolution through Charm/QuickTag. A local
Docker-backed QuickTag check can inspect the string row without live emulator
memory:

```sh
docker run --rm --platform linux/amd64 \
  -v "$PWD/.d1/quicktag-src:/work" \
  -v "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages:/packages:ro" \
  -w /work d1-tiger-pkg-amd64 \
  bash -lc 'cp -f /work/target/debug/oo2core_3_win64.dll /work/target-linux-amd64/debug/examples/; cp -f /work/target/debug/liblinoodle3.so /work/target-linux-amd64/debug/examples/; cd /work/target-linux-amd64/debug/examples; ./static_item_name /packages 0x80a5ceac --depth 0'
```

That prints localized candidates for `0x4cf4d660`, including `Gjallarhorn`.
Use the string row's bank/container discriminator to choose the exact candidate
when turning this into first-class tooling.

`tools/summarize_localized_query_hits.py` summarizes saved QuickTag
`find_localized_values` output into a compact note-friendly table. Use it when
the raw output has hundreds of repeated localized-string hits:

```sh
python3 tools/summarize_localized_query_hits.py \
  .d1/runlogs/quest-localized-cluster-20260618/find-localized-values.txt \
  --query "The Last Array" \
  --query "A Lay of the Land" \
  --query "Complete a Bounty" \
  --query "The Dark Beyond"
```

This parser does not run QuickTag itself; it summarizes a saved QuickTag log.
Keep durable conclusions in `notes/` or `progress_logs/`, because `.d1`
runlogs are local ignored state.

`tools/analyze_pkg_row_graph.py` builds a reference graph among extracted
package row `.bin` files. Use it when exact co-occurrence scans fail and you
need to know whether two row sets are connected indirectly through extracted
rows:

```sh
python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b5 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 10 --undirected --show-reachable-targets --show-paths
```

For the current Black Garden quest work, this finds an indirect support-graph
path from the package support lead `0x80aa94b7` into the observed active parent
band: `0x80aa94b7 -> 0x80aa94a3 -> 0x80aa94b8 -> 0x80aac83d ->
0x80aaa050/0x80aaa06b -> 0x80aad7e5/0x80aad7e6 ->
0x80aa98b9/0x80aa98d4 -> 0x80aa9895`. The readable Black Garden title rows
such as `0x80a616cb` and `0x80a5e1b5` still do not reach that support band in
the current extracted graph. Treat this as a package support-family bridge,
not a solved active Black Garden runtime identity.
Use `--show-paths` when the provenance matters: the current bridge appears
only in undirected mode and uses ignored `.d1/runlogs` extracts plus reverse
edges through shared support-neighborhood rows, while directed reachability and
the curated `.d1/quest-analysis` graph both remain zero.

If you also have the extracted `0x80801806` investment item row and base
`0x80a58060` public-list row, pass them to test additional resolver
hypotheses:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-name Gjallarhorn \
  --public-index-row .d1/runlogs/item-kind-probes/pkg-extract-base/80a58051_ref-80801933_type-10_subtype-00.bin \
  --investment-row .d1/runlogs/item-kind-probes/pkg-extract-gjallarhorn/80a5dbf3_ref-80801806_type-10_subtype-00.bin \
  --public-list-row .d1/runlogs/item-kind-probes/pkg-extract-base/80a58060_ref-808016fe_type-10_subtype-00.bin \
  captures/ps3/traffic
```

The investment-row analysis reports the public hash at offset `0x20`, the
packed `0x9c` public-list pointer, and any raw compact-kind/full compact-tag
byte hits. Known Khvostov and Marshal-A investment rows do not contain their
packet compact kinds or full `0x80aa....` compact tags, so absence there is
expected and should not be treated as a failed extraction.

For a concise side-by-side check of the current denied resolver shortcuts, run:

```sh
python3 tools/item_kind_resolver_matrix.py
```

It compares Khvostov, Marshal-A, and Gjallarhorn package-side tuple ordinals,
public-list indices, descriptor lows, stat tails, and known raw compact kinds.
This is the quickest way to verify that investment tuple/index candidates are
not the wire IDs. Prefer the active `0x80a5f241` table for current static
public-hash to raw-kind resolution.

If you also have the extracted base `0x80a58003` metadata list row, pass it to
show the runtime metadata-list side observed from PINE:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-name Khvostov \
  --public-index-row .d1/runlogs/item-kind-probes/pkg-extract-base/80a58051_ref-80801933_type-10_subtype-00.bin \
  --metadata-list-row .d1/runlogs/item-kind-probes/pkg-extract-runtime-metadata/80a58003_ref-808034a4_type-10_subtype-00.bin \
  captures/ps3/traffic
```

For known items this prints the empirical compact kind plus metadata tags such
as Khvostov `0x80a58086` at selector slot `0x39`. That metadata list is also
not the public-hash resolver; it is diagnostic evidence for the client runtime
item-definition path.

Lookups also print the package anchor math. For example, Khvostov wire raw kind
`0x8e0e` schema-decodes to `0x0e0e`; in active kind table `0x80a5f241`, entry
`0x0e0e` maps to public hash `0x1cba8a98` and row tag `0x80a61be2`.

The lookup output includes the 16-bit raw kind to write into
`0x0eb6ac38.root.3`, the decoded/package-entry candidate value, the candidate
package/globals tag, observed runtime keys, and the coherency rule for
selected-character/container references. Unknown names or public hashes fail
closed unless the active kind table or a captured runtime item row maps them.
The `resolver_status` line is `known_bap_kind_static_table` for table-backed
public-hash mappings such as Gjallarhorn, `known_bap_kind_with_metadata_selector`
for older UI-plus-metadata controls, and `resource_tag_wire_conversion_only`
for a bare legacy resource tag.

To inspect the client-side loaded definition tables directly, run RPCS3 to the
character inventory/details screen and use:

```sh
python3 tools/dump_item_definition_tables.py --kind 0x8e0e --kind 0x8e17
```

This reads RPCS3 PINE memory only. It follows the currently suspected
client-side compact-kind tables and also reports a best-effort sibling
`0x002a66dc` metadata-table entry guess. The late item-card paths consume an
already-selected compact kind, so this helper is evidence-gathering for the
remaining public hash/name to BAP-kind/selector resolver gap, not a proven
hash resolver by itself.
Static RE later showed the legacy `DAT_01ab5150+8` probe overlaps a lazy
object's constructed-flag slot; treat any definition-table result from that
path as provisional unless the known Khvostov/Marshal-A controls validate in
the same live UI state.
Pass `--scan-tables` to additionally scan nearby manager/cache pointer blocks
for plausible relative-offset tables if the static `+8` cache slot is zero.
The table caches are UI-state sensitive; dump while the inventory/details UI is
still live, before the BAP replay session disconnects and the client unloads
the item manager.

For the late item-card presentation selector path, the live table scanner is
only a diagnostic. It can prove whether public/investment IDs are embedded in
loaded rows while the item UI is still open, but a hit is not automatically a
BAP `root.3` value:

```sh
python3 tools/dump_item_definition_tables.py \
  --scan-kind-range 0x0000:0x2000 \
  --scan-kind-range 0x8000:0xa000 \
  --scan-row-bytes 0x400 \
  --scan-metadata \
  --search-word 0x4bf4be3f \
  --search-word 0x80a5dbf3 \
  --search-word 0x1cba8a98 \
  --search-word 0x80a5e02f \
  --search-word 0x6873ae9c \
  --search-word 0x80a5dbb0
```

The Khvostov and Marshal-A search words are controls: if the scan does not find
anything for the known items while their cards can render, either the range is
wrong, the table cache is not live, or those IDs are not embedded in the loaded
row bytes. Do not convert a hit from these late item-card tables with
`0x8000 | index`; static RE shows they consume normalized small selectors, not
raw BAP values.

Current static RE caveat: the hot item-card lookup tables resolved from
`0x80a58000` consume smaller normalized indices, not raw `0x8e0e`/decoded
`0x0e0e` directly. `0x80a58003` has count `0x1d4`, and `0x80a58031` has count
`0x1f`, so those values are out of range for the observed child rows. These
tables are generated from static package rows plus lazy package-manager
resolution; for example, `0x80a58003` contains alternating zero/tag slots, with
Khvostov metadata tag `0x80a58086` at selector slot `0x39` and Marshal-A
metadata tag `0x80a58088` at selector slot `0x3d`.

`tools/item_kind_catalog.py --investment-row ...` also prints investment-row
descriptor pairs at offsets `0x100/0x104` and the stat-like tail at `0x150`.
For Gjallarhorn those are currently `05000fd3`/`06000fd4` plus stat pairs such
as `0x0f=0x64`, `0x13=0x64`, and `0x1a=0x50`. These are useful for confirming
the public/investment row, but targeted co-occurrence scans showed the
Khvostov/Marshal-A control pairs do not bridge to compact tags, so do not use
them as BAP `root.3` values.

A later package scan found Gjallarhorn's public hash in
`ps3_globals_0151_0.pkg` row `0x80aa3d57`, paired with investment-side row
`0x80a5804a` by ref/class `0x80800659`. This is not currently a compact-kind
resolver: Khvostov/Marshal-A controls do not appear in that globals row, and it
does not contain the known compact tags `0x80aa8e0e` or `0x80aa8e17`. The
derived low-half candidate `0xbd57` was also rejected in RPCS3: the coherent
rewrite fired, but the primary slot rendered as a corrupted/loading placeholder.

The historical `tower-20260605` mixed replay profile and its endpoint rewrite
options are retired. Current `ps3_custom_server_capture.py` serves v2 generated
state; use its documented `--world-udp-port`, `--stun-listen-ip` and
`--server-arg` options when constructing a diagnostic listener layout.

When running under RPCS3 with local DNS/HTTP/BAP on `127.0.0.1`, use
`--stun-listen-ip 127.0.0.2` if RPCS3 redirects Demonware STUN/NAT hosts to the
alternate loopback address. Without that split, SignOn and manifest fetch can
succeed while the client fails before BAP with `marionberry`.

Create a patched decrypted EBOOT copy that avoids the macOS privileged low UDP binds:

```sh
python3 tools/patch_eboot.py
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1patch.elf"
```

The default patch changes the Demonware game-socket local bind request to UDP `10001` and the later voice-adjacent local bind request to UDP `10002`. See `notes/client-patches.md` before changing ports or patching in place.

For an owner of Taken King content whose RPCS3 profile lacks the original
add-on RAP/license material, the narrow 1.24 compatibility patch handles the
world-transition DLC error-`0x17` branch and only the TTK account-offer operand
in the later runtime-unlock expression:

```sh
python3 tools/patch_eboot.py \
  --source <baseline-1.24.elf> \
  --output <owned-content-dlc-compat.elf> \
  --manifest progress_logs/patch_manifests/rpcs3/<name>.patches.json \
  --skip-local-port-patches \
  --patch-world-transition-dlc-rejection
```

This changes VA `0x0036ea24` from `beq 0x0036ea40` to `b 0x0036ea40`, then
hooks VA `0x00c5be34` through a shim which returns true only for runtime unlock
`0x138b` and preserves the retail evaluator for all other operands. It
preserves the server-selected activity, scalar/rank and possibility checks,
non-TTK requirements, and completed-transition checks; it is not a broad
permission bypass or a substitute for server progression state. See
`notes/client-patches.md` and the combined validated manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.ttk-license-bypass-20260816.patches.json`.

For the narrow activity-state diagnostic, force selected-account helper
`0x0027284c` to return false at its final instruction. This prevents only the
known state-5-to-state-6 cleanup transition at `0x00339440`; it is a diagnostic
control, not a server fix. Always retain the generated patch manifest:

```sh
python3 tools/patch_eboot.py \
  --source <baseline-1.24.elf> \
  --output <activity-hold-state5.elf> \
  --manifest progress_logs/patch_manifests/rpcs3/<name>.patches.json \
  --skip-local-port-patches \
  --patch-activity-terminal-helper-force-false
```

The narrower marker build can also force the helper false at runtime without
affecting character selection, orbit entry, or Director navigation. Build with
`--patch-activity-terminal-helper-markers`, leave control word `0x01a741dc` at
zero during boot, then enable the hold after the destination activity
connection opens:

```sh
python3 tools/rpcs3ctl.py pine write32 0x01a741dc 1
python3 tools/rpcs3ctl.py pine read32 0x01a741dc
```

Any nonzero value makes subsequent helper returns false; writing zero restores
normal behavior. The marker reader labels the word as
`activity_terminal_helper_runtime_force_false`.

If that helper is not reached, distinguish four initially suspected
instructions that can commit activity slot state `6` with the state-writer
probe:

```sh
python3 tools/patch_eboot.py \
  --source <baseline-1.24.elf> \
  --output <activity-state6-writers.elf> \
  --manifest progress_logs/patch_manifests/rpcs3/<name>.patches.json \
  --skip-local-port-patches \
  --patch-activity-terminal-helper-markers \
  --patch-activity-state6-writer-markers
```

Read the result through `tools/read_bap0b_markers.py --filter
activity_state6`. The four counter families identify the direct callback
writer at `0x0033535c`, initialization/restore writer at `0x00338010`,
external-mode/account-flag writer at `0x0033925c`, and terminal-helper writer
at `0x00339440`. This is not an exhaustive list of writes to slot offset
`+0x4e0`; a zero result does not prove that state `6` was never committed. The
probe is observational only and does not suppress any transition.

For the two statically proven state-6 `peer_leave_request` callsites, build a
runtime hold with `--patch-activity-peer-leave-runtime-hold`. Leave control
word `0x01a74234` at zero through boot and the first world handoff, then set it
nonzero after mission-host authorization:

```sh
python3 tools/rpcs3ctl.py pine write32 0x01a74234 1
python3 tools/rpcs3ctl.py pine read32 0x01a74234
```

When armed, the trampolines at `0x003352bc` and `0x00335754` skip both the
kind-`0x0e` sender call and its immediate state-7 store, leaving the slot in
state `6`. Read `activity_peer_leave_*` labels with
`tools/read_bap0b_markers.py`. This is a diagnostic hold, not a server fix.

If a run emits selected-account kind `0x0e` without hitting either documented
direct callsite or any known state-6 writer, build with
`--patch-activity-peer-leave-entry-markers`. The entry trampoline at
`0x002743fc` counts every invocation and records the dynamic caller LR plus
the incoming `r3`, `r4`, and `r5` values under the
`activity_peer_leave_sender_entry_*` labels. This distinguishes an indirect
sender call from a missed direct-callsite marker without suppressing the send.

`--patch-activity-send-kind-callsite-markers` adds a paired transport probe:
the repeatedly observed kind-`0x0f` keepalive callsite is a positive control,
while the sole statically identified constant-kind-`0x0e` peer-leave callsite
gets its own counter. Use it when the entry marker and decrypted request trace
appear to disagree. The keepalive control also records the concrete transport
object, vtable, slot-`0x18` OPD, and code target so a shared lower-level send
method can be instrumented directly.

`--patch-activity-transport-send-markers` wraps that shared
`send_message_via_bap` method (`0x0048e7f0`). It records the latest transport
send and separately preserves the caller LR and arguments whenever the inner
selected-account kind is `0x0e`, even if later messages overwrite the general
last-send fields.

For no-sudo SignOn/bdAuth iterations on the repo-local HTTPS server, build with
the local HTTPS port patch:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1nosudo.elf" \
  --local-https-port 8443 \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults
```

This keeps the retail Demonware auth hostnames intact and patches the bdAuth
port immediate instead. Do not add `:8443` to the Demonware auth host strings;
the client already formats bdAuth URLs with a separate port argument.

For the current SignOn bootstrap boundary, use one of the marker-only probes
below, then read the labeled state through PINE:

```sh
python3 tools/patch_eboot.py ... --patch-signon-success-markers
python3 tools/patch_eboot.py ... --patch-signon-pump-markers
python3 tools/read_signon_state.py
```

`--patch-signon-success-markers` records the parsed SignOn success payload and
manager copy. `--patch-signon-pump-markers` records the result-code switch in
`FUN_00b6b8a4`, including whether public state `3` was published.

Create the current marker-only BAP `0x0b` secondary-queue diagnostic EBOOT:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bsecondary.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-secondary-markers
```

Read the labeled marker window while RPCS3 is running:

```sh
python3 tools/read_bap0b_markers.py
python3 tools/read_bap0b_markers.py --watch 0.5
```

Create the current focused BAP response queue-admission diagnostic EBOOT:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bapapply.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-ingress-markers \
  --patch-bap-event-apply-markers \
  --patch-bap0b-dispatch-markers
```

Stop the tracked RPCS3 process:

```sh
python3 tools/rpcs3ctl.py stop
```

Take a screenshot:

```sh
python3 tools/rpcs3ctl.py screenshot
```

Send a single default keyboard-mapped input:

```sh
python3 tools/rpcs3ctl.py tap cross
python3 tools/rpcs3ctl.py hold ls_up 1.0
python3 tools/rpcs3ctl.py combo l1 r1 --duration 0.2
```

When the custom RPCS3 build includes `patches/rpcs3/d1-remote-pad-control.patch`,
prefer deterministic remote pad input over keyboard injection:

```sh
python3 tools/rpcs3ctl.py pad caps
python3 tools/rpcs3ctl.py pad press cross --duration 0.08
python3 tools/rpcs3ctl.py pad stick left --x 1 --y 0 --duration 0.25
python3 tools/rpcs3ctl.py pad set --lx 128 --ly 0 --ttl-ms 500
python3 tools/rpcs3ctl.py pad clear --all
```

Cursor helpers use screenshots plus a lightweight built-in PNG detector, then
drive the cursor with the remote pad overlay:

```sh
python3 tools/rpcs3ctl.py cursor locate
python3 tools/rpcs3ctl.py cursor goto --x 842 --y 448 --trace .d1/runlogs/cursor.jsonl
python3 tools/rpcs3ctl.py cursor click --x 842 --y 448
```

Use `--trace` when tuning cursor movement. The JSONL trace records each
measured cursor position plus the emitted stick state and duration. Cursor
screenshots must come from the RPCS3 window; the helper refuses accidental
full-screen cursor captures unless `--full-screen` is explicit.

For the settled 1280x720 character screen with the intended character in the
first card, restrict detection to the center-to-card corridor. Bright armor on
the left can otherwise win the generic cursor detector. The existing Titan
selection flows use this ROI and click once after two near-target samples:

```sh
python3 tools/rpcs3ctl.py cursor --roi 560,240,640,220 goto \
  --x 850 --y 330 --max-steps 12 --trace .d1/runlogs/charselect-cursor.jsonl
```

Inspect the saved hover for the intended card and `Log In` before a separate
manual Cross. If that hover is already visibly qualified, use one bounded Cross
instead of rerunning cursor detection. Different image sizes or card layouts
need their own target/ROI; this corridor is not a world or Director preset.
The `from_charselect_titan_orbit_nogate.yml` flow still needs the caller to
qualify the character screen first; it now uses cursor feedback rather than
the old timed stick sweeps and double Cross.

Run an input script:

```sh
python3 tools/rpcs3ctl.py script tools/input_examples/menu_probe.d1script
```

Run a feedback/check flow with YAML:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/flow_example.yml
uv run tools/rpcs3ctl.py flow my-flow.yml --output-dir .d1/runlogs/flow-review
```

Flow scripts use the inline `uv` dependencies in `tools/rpcs3ctl.py` for
`PyYAML` and `Pillow`. They are meant for deterministic menu automation with
screen feedback rather than blind sleeps. Relative paths in a flow are resolved
from the YAML file's directory.

For a settled paired Tower world, `input_examples/paired_tower_roster_short_taps.yml`
uses the tested single menu taps and stops at Roster. Review the exact account
order before continuing the [observed Public/Join sequence](../progress_logs/2026-10-26-visual-semantics/equipment/paired-monitor-inspect047/FORMATION190.md).

Supported step forms include:

```yaml
steps:
  - wait_image: {image: reference.png, threshold: 0.93, timeout: 60}
  - wait_not_image: {image: reference.png, threshold: 0.93, timeout: 10}
  - move_cursor: {x: 842, y: 390, tolerance: 25}
  - assert_text: {contains: "Create New Guardian", timeout: 10}
  - press: cross
  - click: {x: 842, y: 390}
  - stick: {stick: left, x: 0.0, y: -1.0, duration: 0.25}
  - wait: 1.0
```

`wait_image` captures into a temporary file once per polling interval and
compares against the reference with a downsampled Pillow similarity score.
`wait_not_image` uses the same comparison but succeeds once the best reference
similarity falls below the threshold.
`assert_text` uses `tesseract` from `PATH` for OCR when that step is present.
Polling screenshots are not retained. Passing `--output-dir` writes one review
PNG after each completed step, a failure PNG for a failed step, and
`flow-summary.json`.

The Venus/Ishtar launch probe flow remains useful for observing a generated
Venus admission. The former Oasis/Plains carrier identity rewrites are retired;
these scripts do not select those unsupported authored worlds.

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/from_charselect_titan_launch_venus_ishtar_probe_nogate.yml \
  --output-dir .d1/runlogs/<run>/flow-venus-probe
```

The probe variant ends after its Launch hold; the ordinary flow retains a
post-launch wait and review screenshot. Tower headless probe scripts remain
input diagnostics for an actual Tower selection.

For direct Cosmodrome patrol controls, prefer
`from_charselect_titan_cosmo_patrol_settled.d1script`. Its 55-second orbit wait
lets the acknowledgement-gated Director resource burst complete before it
opens Set Destination. The `*_fast.d1script` variant can race that gate on a
warm cache and is appropriate only when the missing resource burst is itself
the intended negative control.

For native Mars/Exclusion Zone protocol controls, prefer the complete
deterministic path:

```sh
python3 tools/rpcs3ctl.py script \
  tools/input_examples/from_charselect_titan_mars_exclusion_settled.d1script
```

It starts at character select, waits 55 seconds for the gated initialization,
then selects Mars, opens Exclusion Zone, and launches. The same route is split
at character select with
`from_charselect_titan_orbit_settled.d1script`, then into
`orbit_open_director_destinations_headless.d1script`,
`director_select_mars_headless.d1script`,
`mars_open_exclusion_zone_headless.d1script`, and
`activity_card_launch_headless.d1script` for warm-session or phase-specific
experiments. The settled character-to-orbit script retains the cold-safe
60-second wait without invoking the ordinary macOS window screenshots used by
YAML flow review, which are unavailable in a headless Vulkan run. Keep the
native Mars route as the exact control when evaluating activity-authority
projections; a foreign locally selected Director target is not equivalent.

For Patrol arrival checks, start from a settled Solar System map and use
`director_select_moon_patrol_headless.d1script` or
`director_select_venus_patrol_headless.d1script`. For Mars, use the existing
`director_select_mars_headless.d1script`, then `mars_open_patrol_headless.d1script`.
For Reef social arrival, `director_select_reef_headless.d1script` selects Vestian
Outpost from the same Solar System map. Each leaves the activity card open for
`activity_card_launch_headless.d1script`.
These paths were measured at 1280×720 with the custom headless build. Dismiss
visible destination-reveal prompts first, and verify the named activity card and
launch countdown. Arrival checks should wait for the spawn animation to finish
before measuring controller movement; native stage36 can precede a playable
first-person actor.

`tools/input_examples/routes/tower_vault.json` reuses the measured Plaza vault
approach. Replay it with `rpcs3_mission_route.py` from Tower slice24; it performs
one guarded relocation, faces the terminal and holds Square. It opens the vault
only. Validate native Store/Take separately against the exact runtime item key,
character/account ownership and persisted location. The cropped title check
avoids the full-screen OCR miss observed during October4 acceptance.

`tools/rpcs3_rsp_probe.py activity-slot-terminal-v124` covers the retail 1.24
activity-slot terminal branch (`0x0033a934` through `0x0033aa50`). Restrict a
run to the identity comparison with `--only 0x0033aa24`; omit `--only` to arm
the complete breakpoint set. The capture-backed activity replay can defer its
first connection before kind `0x30`, so key debugger attachment to the
relevant connection phase rather than a fixed delay after Launch.

Summarize selected-account activity streams and compare a live server runlog
against hardware captures:

```sh
python3 tools/analyze_selected_account.py \
  .d1/runlogs/server-tower-latest.log \
  captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl \
  --compare
```

For v2 runs, the aggregate BAP JSONL can be used directly as the live side:

```sh
python3 tools/analyze_selected_account.py \
  .d1/runlogs/v2-rpcs3-latest/decrypted_bap.jsonl \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --live-jsonl \
  --compare \
  --events
```

The tool prints client kind sequences, response bursts after each request, and
a simple edit-distance ranking for capture connection alignment. It separates
declared body bytes from selected-account trailer bytes so selector/trailer
drift is visible. Use it before adding more selected-account replay special
cases. Pass `--events` when response grouping might hide a delayed or
server-initiated selected-account row; that mode prints raw chronological
`0x08`/`0x09` order without inferring which request a response belongs to.
For late kind-`0x06` branch work, use `--prefix-family` to print only requests
whose body starts with one of the provided hex prefixes plus nearby
selected-account events:

```sh
python3 tools/analyze_selected_account.py \
  --prefix-only \
  --prefix-family 000000000031986286c0a000e1124a,000000000031986286c0a001e1124a \
  --prefix-before 3 \
  --prefix-after 6 \
  .d1/runlogs/v2-rpcs3-latest/decrypted_bap.jsonl \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
```

Input injection and window screenshots use macOS accessibility/screen-recording permissions. Grant those to the terminal app running the script if macOS blocks events or capture.

Generate a focused RPCS3 GDB command file for the current BAP event-replay
blocker:

```sh
python3 tools/rpcs3_gdb_probe.py event-replay
gdb -q -x .d1/gdb/event-replay.gdb
```

That probe installs software breakpoints at `0x00419dcc` and the two following
branch targets, continues the stopped target, and prints the game-instance
branch globals, event row, and manager queue state when the generated BAP `0x0b`
response is replayed. RPCS3's GDB stub stops the emulated target on attach, so
run `continue` after inspecting values if the probe is generated without
`--continue-after-hit`. The stub rejected hardware breakpoints during the
2026-05-10 event-replay trial; use `--break-kind hbreak` only as an experiment.

Trace the client-side source of a selected-account kind-`0x0e` activity
disconnect:

```sh
python3 tools/rpcs3_gdb_probe.py activity-disconnect --continue-after-hit
gdb -q -x .d1/gdb/activity-disconnect.gdb
```

This stops at the sender entry `0x002743fc` and send callsite `0x002745b0`,
prints the source message object and a 16-frame backtrace, then resumes. It is
useful during world-load failures where the client accepts the final host-state
response but immediately emits kind `0x0e` and closes the activity socket.
The same addresses are available as the `activity-disconnect-v124` preset in
`tools/rpcs3_rsp_probe.py` for register/stack dumps or custom D1 trace-ring
work.

The custom RPCS3 build supports non-pausing D1 trace-ring attachment when RPCS3
is launched with `RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1`. Pre-arm tracepoints after
startup, let the deterministic UI flow reach the protocol phase, and dump the
ring afterward. Without that environment variable, an RSP or GDB attachment
can still leave the guest globally paused. Do not add
`handle SIGTRAP nostop noprint pass` to a generated GDB file: GDB's resulting
signal-policy packet triggered an RPCS3 stub hex-parser failure. After every
attachment, verify both game motion and `tools/rpcs3ctl.py status`.

For a true stopping write watchpoint on a known guest address, use
`rpcs3_rsp_probe.py --watch-abs` without `--trace-only`:

```sh
python3 tools/rpcs3_rsp_probe.py memtrace-only \
  --watch-abs 0x3073e020:0x4:role-state \
  --max-stops 1 --wait-timeout 180
```

This sends RSP `Z2`; it is distinct from `--memtrace-abs`, whose custom RPCS3
sampler checks memory only when a configured D1 tracepoint fires. A
`memtrace-only --trace-only --memtrace-abs ...` invocation has no sampling PC
and will report zero changes. The current custom build also does not reliably
resume after a stopping watchpoint hit. Treat one hit per boot as reliable;
when targeting a later transition, poll the word through
`tools/rpcs3ctl.py pine read32` and arm `--watch-abs` only after the desired
predecessor state appears.

Reassemble a large object captured in register-relative chunks by the custom
non-stopping trace ring:

```sh
python3 tools/extract_rsp_trace_object.py .d1/runlogs/<run>/rsp-trace.log \
  --pc 0x0027159c --reg r29 --size 0x5038 \
  --output-dir .d1/runlogs/<run>/membership-objects
```

The extractor reads the raw `Qd1TraceDump` response, verifies that every byte
is covered exactly, and writes one binary plus a SHA-256 summary per hit. For
timing-sensitive runs, pre-arm the trace at RPCS3 startup and set
`RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1`; dump it only after the protocol phase.

The more relevant current probe follows the generated response through local
dispatch and parser/queue code:

```sh
python3 tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit
gdb -q -x .d1/gdb/response-dispatch.gdb
```

That installs breakpoints at `0x008248b0`, `0x00419d90`, `0x004181cc`,
`0x00418270`, `0x004182b4`, `0x00417740`, `0x0041865c`, and `0x004182c8`.
Attach before initiating the client request whose generated BAP `0x0b`
response is under inspection. The generated command files tell GDB to
pass through RPCS3's recurring `SIGTRAP` at `0x000f7cf8`; if the emulator still
pauses there, run `continue`.

Resolve live BAP `0x7b` parent/child descriptor handles through PINE:

```sh
python3 tools/resolve_bap7b_descriptors.py
```

Run this after Destiny is booted with PINE available. It prints the live BAP
table pointer, schema registry pointer, parent slots, child descriptor handles,
resolved schema addresses, and child header tokens needed when constructing
`0x7b` server pushes.

Summarize decrypted retail BAP `0x7b` pushes from a capture:

```sh
python3 tools/analyze_bap7b_capture.py \
  captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl \
  --timeline \
  --dump-payloads captures/ps3/analysis/bap7b-payloads
```

The analyzer parses parent/child headers, groups child tokens and keys, searches
the child payloads for known Stage20/resource marker words, and can dump each
child payload as a standalone blob for follow-up schema or package probes.

Decode an individual `0x7b` child body through the v1.24 static schema:

```sh
python3 tools/decode_bap_schema_bits.py \
  --handle 0x80801810 \
  --jsonl captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  --context 32 \
  --max-depth 4
```

Use `--handle` for the resolved schema handle that corresponds to the child
token, and `--child-token` when a context has multiple children. The output
prints schema field paths, row offsets, presence bits, scalar values, and
bias-decoded signed values. Pass `--full-body` only when the complete payload
hex is needed; large rows are truncated in the label by default.

The same decoder accepts selected-account `0x08/0x09` envelopes directly.
This decodes the unique 302-byte Tower `global_activity_state` body through
schema `0x80800b8f`:

```sh
python3 tools/decode_bap_schema_bits.py \
  --handle 0x80800b8f \
  --jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --selected-account-kind 0x01 \
  --unique-payloads --body-length 302 --max-payloads 1 --max-depth 8
```

`--unique-payloads` suppresses repeated polling copies, `--body-length`
selects a particular activity encoding, and `--max-payloads` bounds output.
`remaining_bits=0` is expected for the Tower body. Longer activity bodies can
end with zero to six alignment-padding bits.

The former World's Grave byte-overlay environment variable
`D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES` and the
`-character-inventory-fixture` server flag were retired on September 26.
Inventory snapshots now serialize owned DB state. Use the typed inventory,
talent, quest and native-history APIs for state changes; capture comparisons
remain offline analysis inputs.

Compare May 28/29 decrypted BAP captures and inspect generated-request
exchanges:

```sh
python3 tools/diff_bap_capture.py summary captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py compare --limit 30 \
  /tmp/d1-capture-decrypt/20260528-234639/decrypted_bap.jsonl \
  /tmp/d1-capture-decrypt/20260528-234941/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py exchange --token 0x0193 --scan-keys \
  captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py exchange --token 0x0192 --scan-keys \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_capture.py exchange --token 0x01f8 \
  /tmp/d1-capture-decrypt/20260529-001245/decrypted_bap.jsonl
```

This tool normalizes away obvious context/sequence noise and is meant for
differential analysis, not protocol implementation. The `exchange` view now
prints decoded `0x0192` package keys/tails, known `0x0385` and `0x0388`
markers, and explicit generated-completion sequence references. `compare`
includes selected-account `0x08`/`0x09` rows by default because they control
the current Tower activity branch; pass `--exclude-selected-account` only for
older
resource-row-focused comparisons. Pass `--strict-payloads` when same-id/same-len
protobuf-like packets such as `0x2a`, `0x2b`, or `0xab` might differ in body
content.

For Tower launch trace diffing, use the newer byte-aware comparator. The
example below compares the derived June 1 no-external-UDP branch against the
peerful June 4 `192525` branch; do not label the latter as solo/gold in new
analysis.

```sh
python3 tools/diff_bap_traces.py summary \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_traces.py compare \
  --left-label june1-solo --right-label june4-peerful \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_traces.py bytes \
  --left-label june1-solo --right-label june4-peerful \
  captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_traces.py diff-of-diffs \
  --candidate-label v2 --baseline-label replay --gold-label gold \
  .d1/runlogs/<v2-run>/decrypted_bap.jsonl \
  .d1/runlogs/<replay-run>/decrypted_bap.jsonl \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
```

By default `compare` auto-picks the activity selected-account connection and
starts at client kind `0x03` (`join_request`). It aligns packets by structural
identity, reports changed body byte spans, and searches changed words in
earlier frames so dynamic session/account values can be traced back to their
source. For main-connection launch windows, use `--focus conn --left-conn 0
--right-conn 0 --start-id 0x10 --start-direction c2s`.
Use `bytes` when you want only raw offset-level packet data differences; it
uses the same alignment and start-window options but does not print recurrence
or counter interpretation. For selected-account `0x08/0x09` packets it prints
the envelope token, envelope header, body, and trailer separately so body
analysis does not hide session-token or declared-length drift. Use
`diff-of-diffs` to compare `(candidate vs gold)` against
`(baseline replay vs gold)` with the same alignment rules; `candidate-only`
rows are new v2 regressions, `baseline-only` rows are replay mismatches that v2
fixed, `shared` rows are matching deviations from gold, and `different` rows
show places where both server paths diverge from gold in different ways.

For runtime replay, `tools/rpcs3_rsp_probe.py` has a `bap7b-child-apply` group
that logs child header tokens, parent key/type, token-to-class lookup returns,
schema decode call state, and target resource rows.

For Destiny 1.24 Director visibility work, the
`director-unlock-gates-v124` group traces the per-node model initializer, the
node-definition unlock evaluator, and the final runtime-unlock predicate. In
non-stopping mode, recorded `r4` values are respectively Director node short
IDs or runtime unlock IDs:

```sh
python3 tools/rpcs3_rsp_probe.py director-unlock-gates-v124 \
  --trace-only --wait-timeout 120 --timeout-ok --resume-target-on-exit
```

Arm this after orbit is loaded, open the Director during the trace window, and
use `--trace-dump-filter-pc` with `0x00798f34`, `0x00c3d61c`, or `0x00c5bea4`
when only one layer is needed.

Warning: on the 2026-07-31 Director investigation, an RSP-backed read/trace
left the guest paused even with `--resume-target-on-exit`; a later check also
exposed RPCS3's abnormal-termination dialog while stale PINE state still said
`running`. Prefer `tools/rpcs3ctl.py pine read32` for non-invasive reads. After
any RSP Director probe, check both `tools/rpcs3ctl.py status` and the RPCS3
process/UI state, then stop and restart RPCS3 before trusting another live
test. Do not treat a PINE `running` result alone as proof that the guest is
advancing.

Do not use `tools/patch_eboot.py --patch-bap-world-goal-markers` right now.
The current world-controller-goal-data marker trampoline crashed before
SignOn/BAP traffic in the 2026-05-11 probe, and the patcher rejects the flag
until that trampoline is reworked.

## Related-Build Type-Dump Queries

`tools/query_bungie_types.py` queries the flattened newer-Bungie-game type
dumps under `resources/types/`. The files contain explicit FNV1 name/hash
pairs and flattened generated-schema method or persistence layouts. Treat
these as cross-title evidence: primitive schema handles and high-level naming
can be stable, while complex handles and exact layouts can change by build.

```sh
python3 tools/query_bungie_types.py summary
python3 tools/query_bungie_types.py lookup 0xa6ada445
python3 tools/query_bungie_types.py lookup 'slice_set|worldserver'
python3 tools/query_bungie_types.py method activity_host_get_worldserver_data
python3 tools/query_bungie_types.py \
  method activity_host_get_activity_host_startup_options --secondary
```

`lookup` checks explicit enum/type/method hashes, request/response handles,
leaf class handles, and both numeric and semantic field paths. `method`
collapses repeated numeric array elements to `[*]`; `--secondary` selects the
semantic paths which name indexed bitset or table entries where the dump
provides them.

## Input Script Format

The format is intentionally small:

```text
# comments are ignored
wait 1.0
tap cross
hold ls_up 0.5
combo l1 r1 0.2
pad press cross 0.08
pad stick left x=1 y=0 duration=0.25
pad state lx=128 ly=0 buttons=cross ttl_ms=500
pad clear
screenshot
```

Supported input names match RPCS3's default keyboard pad mapping: `cross`, `circle`, `square`, `triangle`, `start`, `select`, `ps`, `dpad_up`, `dpad_down`, `dpad_left`, `dpad_right`, `ls_up`, `ls_down`, `ls_left`, `ls_right`, `rs_up`, `rs_down`, `rs_left`, `rs_right`, `l1`, `l2`, `l3`, `r1`, `r2`, `r3`.

For long headless world-load runs, prefer the checked-in split scripts under
`tools/input_examples/` (title sign-in, character login, orbit/director
navigation, destination selection, and activity-card launch). Wait for each
script process to finish before starting the next one; overlapping scripts can
interleave pad states and invalidate an otherwise deterministic comparison.

YAML feedback flows support `wait_image` with either one `image:` reference or
an `images:` list. When a list is provided, `tools/rpcs3ctl.py flow` captures
one screenshot per poll and uses the best similarity across all references.
The canonical Tower flow uses this to accept both the older black-screen orbit
prompt reference and the newer `Write Color Buffers` rendered orbit prompt.

## Longer-Term Direction

For menu/login automation this script should be enough. For reliable analog stick motion, a custom RPCS3 input handler or an OS virtual-controller backend will be cleaner than keypress automation.
The active design for that replacement is `notes/rpcs3-remote-pad-control.md`.

## Destiny Retail Freecam Poke

`tools/d1_freecam_poke.py` is an experimental, reversible PINE-memory helper
for the PS3 01.24 flying-camera path recovered in
`notes/client-freecam.md`. It validates the game ID/version and the complete
camera-mode dispatch table before writing anything:

```sh
python3 tools/d1_freecam_poke.py status
python3 tools/d1_freecam_poke.py apply
python3 tools/d1_freecam_poke.py restore
```

`apply` redirects all runtime camera constructors to the retail mode-2 flying
camera. The change is used on the next normal camera-mode transition; the
helper does not invoke guest code. `restore` puts the original 18 dispatch
entries back. A restart also discards the live patch. Do not apply it during a
run owned by another experiment; the interactive path still needs isolated
runtime validation.

## Headless Ghidra Query Helpers

The `GhidraFind*.java` helpers are small read-only searches for stripped PS3
ELFs in an existing Ghidra project:

- `GhidraFindRefsOnly.java` prints Ghidra references without a raw-memory scan.
- `GhidraFindAddressLoads.java` finds PowerPC `lis` plus low-half address
  materializations.
- `GhidraFindWordValues.java` scans initialized memory for aligned exact words.
- `GhidraFindScalarInstructions.java` finds scalar constants used by
  instructions.
- `GhidraFindConstantVtableFamilies.java` groups OPD-backed vtables by tiny
  constant-return virtuals.
- `GhidraTraceOpdVtables.java` follows code to OPD descriptors, vtable entries,
  and installers.
- `GhidraFindOffsetClusters.java` groups requested structure offsets accessed
  through the same non-stack base register.
- `GhidraDecompileRanges.java` decompiles explicit start/end function ranges.
  It temporarily normalizes the known PS3 GCC register-save prologue calls;
  always use `-readOnly -noanalysis` so those analysis changes are discarded.

Example against the root Destiny project:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath tools \
  -postScript GhidraFindRefsOnly.java 0x006fc678 0x00700270 \
  -log /dev/null -scriptlog /dev/null
```

For a small executable range, `disasm_ppc_elf.py` is faster than opening the
project and preserves the exact v1.24 instruction bytes:

```sh
uv run --with capstone tools/disasm_ppc_elf.py \
  .d1/ps3-capture/EBOOT.1.24.elf 0x00333658 0x003337cc
```

The start and stop arguments are virtual addresses; the range must stay inside
one executable ELF section.

For a bounded decompilation, pass start/end-exclusive pairs to
`GhidraDecompileRanges.java`. If Ghidra reports an OSGi script-bundle compilation
error for the full tools directory, copy the selected Java helper into a small
ignored script directory and use that directory as `-scriptPath`. For example:

```sh
mkdir -p .d1/ghidra-countdown-query
cp tools/GhidraDecompileRanges.java .d1/ghidra-countdown-query/
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath .d1/ghidra-countdown-query \
  -postScript GhidraDecompileRanges.java 0x003a6e38 0x003a72a4 \
  -log /dev/null -scriptlog /dev/null
```

`package_encounter_graph.py` exports AI-component `value_inputs` alongside
its interface and compiled-AI resource. Join an input's `offset` to the owning
entity's `component_bindings` input view before interpreting an AI predicate
ordinal: the producer's output index can differ (Malok AI input5 reads
expression output1). Event and AI getters use the shared `80800927` decoder.
Unknown getter words remain explicit; named graph toggles and value getters
are separate namespaces.

## World-Controller Goal-Member Runtime Snapshot

`dump_world_goal_member_state.py` takes one read-only PINE snapshot of the
v1.24 world-controller per-member scheduler state. Member 2 is the typed
`atomic-cascade-join-data` goal member used by the load-path phase around
`0x00354acc`:

```sh
python3 tools/dump_world_goal_member_state.py --member 2
python3 tools/dump_world_goal_member_state.py --member 2 --json
```

The tool reads the manager pointer at `0x01abc8b0`, the member record at stride
`0x6368`, and the two small global join gates used by `0x00340c08`. It reports
statuses 0, 1, 2, or 5 when the visible flags determine them. `0-or-3` means
the final branch also depends on the resolved member object's mode and should
not be guessed from the snapshot. Use it inside a prebuilt event/timing batch;
do not manually poll it across a latency-sensitive Launch transition.

## Codex Goal Watchdog

`tools/codex_goal_watchdog.py` works around sporadic final `badRequest` turn
failures during long Codex goals. Run it instead of invoking `codex` directly:

```sh
uv run tools/codex_goal_watchdog.py
uv run tools/codex_goal_watchdog.py -- --search
uv run tools/codex_goal_watchdog.py -- resume --last
uv run tools/codex_goal_watchdog.py -- resume <session-id>
```

The wrapper starts one loopback `codex app-server` and launches the TUI through
a local WebSocket proxy. The proxy observes the TUI's existing `error` and
`turn/completed` event stream; it never polls `thread/turns/list` or reloads
persisted history. When a matching failed turn leaves its goal `blocked`, a
separate control connection waits briefly and calls `thread/goal/set` with
`status: active`, equivalent to `/goal resume`. It never overrides paused,
complete, usage-limited, or budget-limited goals. Five resumes per ten minutes
is the default loop guard; see `--help` for delay, limit, dry-run, and custom
error-pattern controls.

To use an app-server you started separately, point the watchdog at that
upstream server. The watchdog launches the TUI through its observing proxy:

```sh
codex app-server --enable goals --listen ws://127.0.0.1:4500
uv run tools/codex_goal_watchdog.py \
  --connect ws://127.0.0.1:4500 \
  -- resume <session-id>
```

All watched clients must use that same app-server process. Do not point a
second app-server at the same active goal session; separate processes can race
to continue one persisted goal.

### Wall-clock frame-rate patch comparisons

For NVIDIA performance trials, `rpcs3_headless_xorg.py` starts an isolated
headless Xorg display with a matching NVIDIA driver and Matchbox window manager.
It refuses existing display locks/sockets, saves configuration/logs/owned PIDs
and stops its children if startup fails. Run it inside the disposable GPU
container. Prerequisites are `xserver-xorg-core`, `matchbox-window-manager`,
`x11-utils`, and the **host driver's matching** `nvidia_drv.so` and
`libglxserver_nvidia.so`. On the tested Ubuntu host these modules were under
`/usr/lib/x86_64-linux-gnu/nvidia/xorg/`; copy or mount them into the container
without replacing its NVIDIA runtime libraries. This does not require a desktop
login or physical display. Stop the owned container after stopping RPCS3 to
clean up the display processes.

```sh
python3 tools/rpcs3_headless_xorg.py --display 100 --bus-id PCI:16:0:0 \
  --module-dir /run/nvidia-xorg --output-dir /run/display100
DISPLAY=:100 python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcs3 \
  --boot-path /path/to/your/EBOOT.elf --wait-pine 20
```

Use the correct GPU bus ID: `nvidia-smi --query-gpu=pci.bus_id --format=csv,noheader`
reports hexadecimal bus numbers, while this Xorg example uses decimal
(`00000000:10:00.0` becomes `PCI:16:0:0`). Pass the same display to screenshots,
timing trials and `rpcs3_tower_setup.py --display :100`. Xvfb can introduce a
substantial presentation-copy bottleneck even with NVIDIA Vulkan rendering:
an A3950X profile found `xcb_put_image`/socket copying dominated the render
thread, and the same experimental patched title screen improved from about
34 FPS to 66 FPS on NVIDIA Xorg. Do not equate that title result with gameplay
validation.

`rpcs3_timing_trial.py` runs a bounded controller action, screenshots and read-only
Destiny 1.24 timing/pose telemetry against a running emulator. Run it **inside**
the dedicated headless emulator container, with its PINE socket and `DISPLAY`.
Both PPU and SPU must use LLVM. Complete loading/compilation and establish the
same starting pose or menu before each trial; the helper does not launch or
teleport the character.

```sh
uv run tools/rpcs3_timing_trial.py --action look --hold 2 --seconds 8 \
  --interval 0.2 --output-dir /run/baseline-look
uv run tools/rpcs3_timing_trial.py --action look --hold 2 --seconds 8 \
  --interval 0.2 --output-dir /run/candidate-look
uv run tools/rpcs3_timing_compare.py /run/baseline-look /run/candidate-look \
  --output-dir /run/compare-look
```

Actions are `idle`, `walk`, `look`, `jump` and `cursor`. Input starts at two
seconds; jump presses Cross for 0.12 seconds. Short controller leases and final
cleanup release input on errors. All output directories must be new. Linux
screenshots use a persistent MSS/X11 connection; the older ImageMagick capture
path was too slow for 0.2-second intervals. The JSON records requested and actual
capture times, input acknowledgments, simulation ticks, camera/player movement,
buffer sequence, flip timestamps and skipped-buffer counts. Configuration
snapshots omit RPCN credentials. Comparison produces paired images, differences
and measurements, and reports emulator configuration changes.

The buffer sequence alone is **not displayed FPS**: the presentation callback
can skip sequence numbers. Sampled flip/camera changes are lower bounds when
polling misses updates. Review the screenshots and actual sample gaps, and use
a baseline that really sustains 30 FPS before claiming equivalent motion at
60 FPS. Image differences also include lighting, animation phase and initial
pose differences; the script deliberately does not declare a gameplay pass.

### In-world visual driving and bubble verification

For a fresh GPU container, compare its full environment, GPU device requests,
devices and mount permissions with the successful owned trial before booting.
The NVIDIA runtime needs `NVIDIA_DRIVER_CAPABILITIES=all` in the known setup;
`--gpus all` alone did not expose Vulkan in the Dark Beyond trial. Verify the
effective renderer and PPU/SPU decoder settings in the native RPCS3 log, as well
as the profile YAML. Its setup correction and reusable preflight are retained
under `captures/rpcs3/analysis/20261010-dark-beyond-implementation/`.

Wait for dependency preparation to finish successfully before Vulkan probes or
native boot. Confirm actual Vulkan device enumeration and the native used-renderer
log; global YAML and `nvidia-smi` alone do not establish rendering readiness.
A requested Vulkan renderer explicitly rejected as unsupported is a device-support
fallback, not evidence of a YAML parse failure. The [retained before/after probes](../progress_logs/2026-10-26-visual-semantics/infrastructure/channel-A001-renderer-readiness-addendum002.json)
failed before preparation completed and passed afterward; the original old-container
cause remains unknown.

`tools/input_examples/routes/dark_beyond_accelerator.md` covers the first normal
Moon mission's opening after actual playable admission. It stops before the
accelerator scan so the supervisor can correlate owned native kills and the
interaction prompt. Use one Luna conversation for the game session; resume it
after supervisor checks.

`rpcs3_visual_drive.py` runs a Luna controller conversation against an existing
RPCS3 instance in a dedicated Linux/Xvfb Docker container. Complete title,
character selection and Tower launch with the existing deterministic input
scripts first. The visual agent is only for in-world movement; the route tells
it to stop if it sees menus. It defaults to `gpt-5.6-luna`, **fast mode**, low reasoning effort, and
resumes one exact Codex thread across every screenshot/action turn.

`tools/input_examples/routes/wolves_gambit_opening.md` covers bounded Vault
opening combat after independently qualified Current128/content16 readiness.
It records the current PS3 mapping: L1 aim, R1 rifle fire, L2+R2 Striker super.
The supervisor verifies quotas and the Oracle transition; the driver cannot
infer a kill from a disappearing target or an empty room. Start a new driver
thread after a native client restart.

`routes/crotas_end_abyss_spawn_clearance.md` bounds ordinary local clearance
beside the Abyss spawn rock before a stationary HUD audit. It keeps the driver
on the current floor and separates its observations from native ownership,
membership, pose and field-publication checks. A brief empty view or a driver
completion is not a kill or encounter-completion receipt.

`routes/visual_semantics_crota_toggle_summon.md` bounds ordinary movement around
the Finale checkpoint crystal into its gathering volume. It stops at a visible
encounter change; the supervisor separately qualifies the bound Crota actor.
It permits no fighting and does not establish a shield-stun or raid result.

`routes/visual_semantics_crota_toggle_line_of_sight.md` bounds ordinary movement
to an unobstructed view of the green "Crota, Son of Oryx"; the orange Swordbearer
is a different recipient. The supervisor checks the original view and actual
damage separately before starting a field contrast.

`tools/input_examples/routes/mission_death_public_barrens.md` bounds a Garden's
Spire public-area death check to one ordinary death and respawn. The supervisor
joins the native incident to persisted statistics and F15 publication, then
verifies ordinary Orbit exit; a driver's stopped camera is not a success receipt.

`tools/input_examples/routes/wolves_gambit_finale_close_floor.json` reaches the
source-qualified final encounter floor after fresh Current128/content16 and
owned full physics. Its original guarded write and subsequent real Scorch
Cannon kills are retained in the linked evidence. Square near the dropped
cannon picks it up; camera0 suspends incompatible player assists. Use the
existing aim helper's supported aim-only mode and ordinary R1 attacks there.
The route does not certify captain gates, rewards or mission completion.

`tools/input_examples/director_select_nexus_headless.d1script` selects the
ordinary level 14 Nexus card from the centered Solar System map at 1280x720;
inspect the card before launching. `routes/nexus_commons_ngen_spawn.json`
replays a physically verified native Commons player spawn near the approach.
It remains a source-area landing; `routes/nexus_approach.md` explores the
actual passage and does not claim a completed boundary or strike.
`routes/nexus_commons_southern_approach.json` preserves the later measured
southern source-floor approach near[-312.61,-374.11,25.45]. It requires loaded
Current120 and the standard identity, distance and physics guards. Ordinary
movement qualified this floor; the JSON teleport itself is not yet validated,
and no combat credit follows from it. `routes/nexus_commons_ngen_boundary.json`
composes eastward pipe inputs from the two actual Current56 admissions. It
merges two observed forward chunks into one four-second action to fit the
observation limit. Parser validation passed; the changed timing and combined
teleport/replay remain unexecuted. Inspect each landing and native boundary receipt. The closed orange side door needs no toggle. The rejected TURN BACK
exterior point is excluded.

`tools/input_examples/routes/nexus_population_review.md` scopes the ordinary
population review to the real Servitor gate, upper N/GEN Fallen and entrance-cave
Goblins. Resume one visual-driver conversation for that game session. The
supervisor independently checks native populations, damage/kill reports and earned
re-entry; this description is not a full strike or unattended-route pass.
`routes/nexus_ngen_upper_player_spawn.json` uses authored map7 player-spawn row0
and passed the unchanged identity/physics/settling guards during the upper
population review. It establishes a supported upper floor, not an exit route.
Incoming fire can prevent subsequent posture qualification; do not bypass those
guards or repeat an uncertain position write.

`tools/input_examples/director_select_winters_run_headless.d1script` selects
the ordinary level 14 Winter's Run card from the same centered Solar System
map. Inspect the selected card before launching. `routes/winters_run_approach.md`
describes initial exploration toward the Cinders; it is not an accepted route
or evidence of strike completion.
`routes/winters_run_cinders.md` drives the opening clear, native Ghost interaction
and defense waves with ordinary inputs. It requires independently confirmed
Current48 and discloses optional bounded vitality/ammo/super assistance.
Use `--pause-while-thinking` for decisions and actual stick movement between
bursts; stationary attacks and memory hops do not prevent native inactivity.

`tools/input_examples/routes/sunless_cell.md` and
`tools/input_examples/routes/shield_brothers.md` describe ordinary Director
strike travel, interactions, and combat milestones. Start them only in the
loaded activity, retain one conversation for the game session, and compare
every reported milestone with native observations and server traces. These
descriptions are exploration instructions; they are not measured memory-hop
routes or evidence of completed strikes.

`tools/input_examples/routes/echo_chamber_pickup_probe.md` stops before a real
charge pickup, after pickup, and after an explicitly resumed drop step. Keep
the deposit disabled during that development probe and correlate each boundary
with BAP packets, sensor observations, and screenshots.

`tools/input_examples/routes/echo_chamber_campus_doorway.json` replays the
verified Waking-side native player-spawn landing near the Campus passage.
It checks Current224, physics ownership and the visible objective; subsequent
ordinary walking must earn the Campus boundary. This assisted route does not
claim courtyard travel or a completed strike.

`tools/input_examples/routes/echo_chamber_campus_guards.json` lands at the
measured playable guard firing approach. Earn both guard kills with actual
attacks before replaying `tools/input_examples/routes/echo_chamber_first_charge.json`
to the measured first-charge ground. Relocation earns no encounter progress.

`tools/input_examples/routes/echo_chamber_campus_inner_spawn.json` replays an
exact native Campus player spawn with bubble/physics guards. The landing is
stable. The native entrance spawn is also retained in
`tools/input_examples/routes/echo_chamber_campus_entrance_spawn.json`.
Ordinary walking from the entrance around the central boulder and through the
riverbed reached the first socket. The settled final foot position is reusable
through `tools/input_examples/routes/echo_chamber_first_socket.json`. Use
`tools/input_examples/routes/echo_chamber_charge_delivery.md` for bounded
ordinary carrying input. Stop repeated movement with no displacement and do
not use the failed outer east cliff route as a landing. A native prompt and
accepted issued-revision acknowledgement are required to credit a deposit:
hold Square continuously for two seconds after the Place Relic prompt appears.
First-socket proof is retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-first-deposit-ack.json`.
It proves the acknowledgment and earned gate. Explicit managed Object Restart
now retires only the earned pickup lifetime; the next native trial verified
generation advance, cleared bindings and ordinary camera restoration in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-managed-charge-retirement.json`.

Measured `echo_chamber_second_charge.json`, `echo_chamber_second_socket.json`,
`echo_chamber_third_charge.json` and `echo_chamber_third_socket.json` in the same
route directory replace the failed lower-river climbing attempts. Each landing
requires current Campus ownership and physical settling before actual Square
pickup/deposit input. All three southern deliveries are preserved in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-southern-deliveries.json`.
`echo_chamber_campus_to_steps.md` is bounded visual exploration of the next
passage; it does not establish a measured crossing or full strike pass.
The normal staircase route remains unresolved. One exact paired Steps native
spawn relocation earned Current104 but replaced its physics component during
post-write verification; no retry was made. Fresh read-only ownership and
normal movement verified arrival. Measured `echo_chamber_north_charge.json`
and `echo_chamber_north_socket.json` retain the accepted northern approaches.
The pickup candidate settled lower than requested; its route uses the actual
measured floor. Actual Square pickup/deposit and native acknowledgement proof
are in `captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-northern-delivery.json`.

`rpcs3_carry_observe.py` adds a read-only native carry observation to those
boundaries. Pass the family-4 object's `--key`, `--index`, `--expected-config`,
the verified `--component-tag` resource, an observation `--label`, and a new
`--output` path. It guards the emulator, charge owner, sensor identity, component
resource handle, definition view, and activity before returning the native
state byte, raw context words, and attachment-parent handle. A direct player
parent is resolved through the native 20-slot mapping and returned as a
16-digit hexadecimal character key; duplicate mappings or changed generations
fail closed. A parent alone does not establish carrying. Diagnostic memory
reads never authorize a deposit. The ordinary Echo charge pickup/drop/repickup
probe now corroborates the requested native BAP parent report against the
pickup state and direct-parent mapping; compact proof is retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-carry-parent-cycle.json`.
Production carry authorization uses that requested current-generation BAP
report and the authoritative full-key fireteam roster, without reading memory.

`tools/input_examples/routes/tower_shared_player_observation.md` provides a
bounded Plaza avatar check for shared-Tower trials. Supply the expected public
player name with `--session-note`, use `--objective-survey` and
`--selector-hex 08fbf5a0f90d10c8cb80f605`, and run one driver at a time.
Check the other client and native replication state independently;
a rendered name alone does not establish mutual avatar visibility.

`tools/input_examples/routes/tower_arrival_movement.md` checks a rendered Plaza
arrival with two ordinary two-second forward walks. Use the same Tower selector,
`--objective-survey --bubble 24 --camera-mode 0 --max-steps 3`, then independently
verify pose displacement and sustained connection traffic. It performs no menu
selection or vendor interaction.

`tools/input_examples/routes/destination_startup_observation.md` checks the
first playable objective and marker after a destination cinematic. Supply the
destination and expected objective with `--session-note`, use
`--objective-survey --selector-hex HEX` for that actual activity, and independently
check player/load/cinematic reports. It deliberately stops near spawn.

`tools/input_examples/routes/patrol_zone_transitions.md` surveys roads between
Patrol zones. Supply the actual Patrol selector, initial `--bubble`,
`--camera-mode 4 --objective-survey --navigation-telemetry`, and a concrete
destination/stop condition in `--session-note`. Create any `--steering-file`
before launching. Verify Current changes, scene/ownership traffic and movement
independently; Requested preloads and the driver's `done` do not prove travel.
Record successful approaches as measured mission routes for later trials.
Resume the same controller conversation when changing activities in the same
game session. A camera guard stops the harness on death; recover through the
normal UI before resuming, and retain that failure in the trial record.

`tools/input_examples/routes/moon_patrol_anchor_roundtrip.json` records measured
approaches to Archer's Line -> Anchor of Light and back. Each hop relocates
within the currently owned zone and uses ordinary movement across the boundary.
Validate and run it through `rpcs3_mission_route.py` with the standard identity,
physics and fresh-trace guards. The poses and subsequent crossings were observed
on October 4; the complete shortcut replay has not yet been rerun. See
`progress_logs/2026-10-04-patrol-zone-transitions.md` for the evidence and limits.
`tools/input_examples/routes/venus_patrol_academy_entry.json` similarly records
the measured Shattered Coast tunnel approach and controller crossing into Ishtar
Academy. Its complete shortcut replay also remains unverified; the live crossing,
scene traffic and subsequent movement were observed independently.
`tools/input_examples/routes/mars_patrol_hollows_entry.json` records the measured
Barrens underground approach and ordinary crossing into The Hollows. The live
crossing passed the three-connection handoff checks and subsequent movement;
the complete relocation shortcut has not been replayed separately.

The prompt also reminds the driver to use purposeful button actions during
long exploration, such as checking NavMode, sprinting, or jumping an obstacle.
Destiny's gameplay watchdog requires both digital changes and stick-category
changes: stick-only navigation can time out, as can firing from one position
while aiming exclusively through memory. Use ordinary purposeful controller
movement between combat bursts. The harness does not inject automatic keepalive
input. See `notes/client-errors-controller.md`; Restoration M demonstrated the
digital-side limit, and Warmind N2 returned to Orbit with error0x012 despite
continued firing after prolonged absence of ordinary stick movement.

`--steering-file PATH` rereads a short supervisor note before each decision.
Use it to correct a landmark, explain a measured obstruction, or report a
verified protocol observation while retaining that same conversation. The file
is limited to 4096 characters and does not add tools to the controller agent.
Keep per-run steering files under `.d1/runlogs/`.

```sh
python3 tools/rpcs3_visual_drive.py \
  tools/input_examples/routes/tower_hangar_roundtrip.md \
  --host a7950x --container <your-rpcs3-container> \
  --control /run/tools/rpcs3ctl.py --display :99 \
  --trace .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<run>/visual-drive
```

The container must have the repo control helper and `rpcs3_memory.py` beside
it, PINE enabled, ImageMagick `import`, and a writable `/run/shots` directory.
Only run one controller at a time. The parent validates bounded stick/button/
wait actions; it never executes model-generated command strings. Codex uses
read-only sandboxing with shell, connectors, browser/computer tools and code
execution disabled. The parent performs SSH and RPCS3 operations. The model
receives screenshots and route text, not SSH credentials or server logs.

Output includes each screenshot, Codex turn log, controller event, thread ID,
latency, route revisions/SHA256, summary, and a separate protocol verdict.
Final live-state and controller-release checks must also pass; a model
completion based on a stale screenshot cannot produce a success exit.
Output directories must be
new. The route is reread each turn, so a supervisor can update its instructions
without abandoning the conversation. A model `done` result is not a pass unless
the server trace also proves the round trip and dwell traffic. The checker does
not prove that NPCs are visually correct; review those screenshots separately.

Start a new conversation for each fresh game session by omitting `--resume`;
all decisions within that session still resume one exact thread. This avoids
accumulating unrelated failed-run history. To continue an interrupted
controller in the same game, pass `--resume <thread_id>` from its
summary and use a new output directory. `--started-at <original Unix time>`
continues the same trial clock. After restarting the game, omit both `--resume`
and `--started-at` to begin a fresh conversation and trial clock. The CLI uses the HTTPS
Responses transport to avoid repeated failed WebSocket handshakes in this setup.
No model calls occur before fresh Tower traffic and the normal following camera
are present. Model tools remain disabled on resumed turns too.

```sh
python3 tools/verify_bubble_roundtrip.py \
  .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --dwell 60 --since <drive-start-unix-time> \
  --output .d1/runlogs/<run>/bubble-verdict.json
```

The checker reads the live current reference, not the requested/preloaded
reference. It requires Plaza 24 → Hangar 16 → Plaza 24 on the same connection,
claim/purge replies with advancing epochs, destination sensor-owner
reacquisition, destination snapshots, both dwell
periods and no leave within the validation interval. `--since` prevents older
successful crossings from satisfying a new run.

Linux screenshot capture now uses the same control entry point:

```sh
DISPLAY=:99 python3 tools/rpcs3ctl.py screenshot /run/shots/current.png --full-screen
```

Use this only on a dedicated emulator Xvfb display. Linux capture requires
explicit `--full-screen`; it does not guess a desktop window.

### Bulk RPCS3 guest-memory differences

`rpcs3ctl.py memory snapshot` reads mapped writable PS3 memory from the owned
Linux RPCS3 process, validating title/version and the guest mapping against
PINE first. This avoids adding a custom bulk-read opcode to RPCS3. It requires
permission to read that process's `/proc/<pid>/mem` (the existing isolated GPU
container setup supplies it). No memory is modified by snapshots or comparison.

```sh
python3 tools/rpcs3ctl.py memory snapshot --output-dir /run/shots/idle-a
# Remain stationary, then take idle-b. Move briefly, then take moved.
python3 tools/rpcs3ctl.py memory snapshot --output-dir /run/shots/idle-b
python3 tools/rpcs3ctl.py pad stick left --x 0 --y -1 --duration .3
python3 tools/rpcs3ctl.py memory snapshot --output-dir /run/shots/moved

# Offline, with snapshots copied into ignored local state:
uv run --with numpy tools/rpcs3ctl.py memory compare \
  .d1/runlogs/<run>/idle-a .d1/runlogs/<run>/idle-b .d1/runlogs/<run>/moved \
  --output .d1/runlogs/<run>/candidates.json
```

The first two samples remove changing idle values; the final sample selects
bounded finite float changes. Candidates are not proof of character position:
confirm against separate translation, rotation and return movements before
writing. Dumps are bulk game/runtime memory and belong only in ignored local
state. The default guest range is `0x10000..0x80000000`; `--start`/`--end` can
narrow it. Snapshot manifests record guest addresses, binary identity and timing. Use
`--include-readonly` for temporarily protected data pages; `--end 0x100000000`
also includes mapped graphics memory and stacks.

`memory pose` reads the 01.24 camera subsystem's per-player position, velocity,
forward and up cache. It is observational, not a proven teleport target.
Snapshots include this pose before and after the bulk read. With stationary
samples taken at different positions, `memory locate-pose <dump-a> <dump-b>
--output matches.json` intersects matching XYZ triples. Use `--field forward`
for orientation copies. It rejects a sample if the pose changed during its read.
Matching copies still require controlled runtime validation before writing.

`memory locate-motion <dump-a> <dump-b> --output motion.json` finds XYZ vectors
whose translation matches the camera while allowing a constant offset. Keep
the camera orientation fixed and allow movement to settle before each sample.
This can distinguish character-root candidates from camera-position copies;
the reported offsets are observations, not proof of a writable transform.
It rejects samples from different processes or with camera rotation/drift.

`memory actor` reads the character transform found by those scans. The default
`--address auto` scans the live entity table for a unique transform matching the
local head position. It supports following-camera mode 0 and story first-person
mode 4. The command validates title/version, running state, camera mode, quaternion
and local-player identity. Explicit addresses still undergo those checks. The
old `0x602ae390` Tower allocation is not a universal pointer.

```sh
python3 tools/rpcs3ctl.py memory actor --physics-component auto
python3 tools/rpcs3ctl.py memory actor --physics-component auto \
  --expect <current-x> <current-y> <current-z> \
  --position <target-x> <target-y> <target-z> \
  --output /run/shots/new-relocation.json
```

`--physics-component` resolves the player body through its component/body table
and verifies ownership against the local transform. It shifts the root and both
motion-history positions by the same XYZ delta, preserving their fourth words
and center-of-mass offset, then updates the rendering cache. Half-unit and
larger relocations survived ordinary walking; see the physics evidence linked
in `notes/rpcs3-world-driving.md`. Actor discovery requires the transform row's owner handle to identify that
row, excluding stale and adjacent copies of the same position. Even a sole
nearby transform must agree with both full-generation player references; a
teammate near a stale camera position cannot substitute for the owned player.
The existing nearby-head limits still apply to that referenced transform. On Linux,
`auto` finds the current component by the local owner handle and
validates its body; this handles pool compaction during bubble loading.
Multiple validated component copies referencing the same body are accepted;
distinct matching bodies are rejected as ambiguous.
An explicit address can also be supplied. Mismatched owners or moving histories
are rejected. The helper requires expected values and a new evidence file.
PINE batches the writes but does not pause the guest CPU.

For continuous **read-only** navigation telemetry, first discover the component
while stationary, then reuse its explicit address and full owner generation:

```sh
python3 tools/rpcs3ctl.py memory actor --physics-component <component-address> \
  --expect-owner <full-owner-handle> --observe-motion
```

This mode takes fresh actor poses around each body read and rechecks the full
owner and component/body pointers. It never scans the arena or permits writes.
`motion_observation.coherent=false` marks an unavailable position interval;
retain its diagnostics. Moving histories do not imply a missing body, and this
mode never establishes relocation readiness. Relocation's stationary, posture,
expected-position and write-journal requirements remain unchanged.
The journal records `write_call_returned` and, on failure, `failure_phase`.
A `post-write verification failed` error means the write call returned before
the subsequent pose/physics check failed; it is not a rejected pre-write guard.
A failed write call can still have partial effects. Neither case is safe to
retry automatically. Route replays retry only known guard rejections with no
write journal.

An outer script must also stop dependent controller actions after a nonzero
result, failed live-context read, unverified relocation, changed player owner,
or unreached heading. Use checked subprocess calls or explicit result checks in
the same sequence; shell newlines and separate tool calls can otherwise send
inputs after the helper correctly refuses. Preserve the original exclusive
journal and do not retry a write that may have taken effect. A later read-only
support observation qualifies only that later observation. The tracked route
and visual action runners already enforce their dependencies; see the
[private-wrapper sequencing assessment](../captures/rpcs3/analysis/20261013-guarded-input-sequencing/independent-review.json).

Auto post-write verification can make up to three **read-only** observations
when a selected physics component moves between discovery and validation, or
when the actor root demonstrably moves while its full owner generation stays
unchanged. The original PID/start time, executable UUID and full player owner
are checked around every attempt. Explicit addresses remain strict; camera,
posture, position and orientation settling failures are not retried. Journals
record `verification_lifetime` and any `verification_retries`. This never repeats
a write, changes its target, or adopts a respawned player. A final verification
failure still means the original write may already have taken effect.

Without `--physics-component`, position writes remain disabled unless
`--allow-unverified-position` is explicitly used for an isolated RE probe.
Render-cache-only writes produce `idle_only_unverified`; normal movement
restores the original physics position. They are not teleport evidence.

Camera yaw/pitch are resolved through `read32(0x01b294c4)+0x38`, for local
player slot zero. `--angles YAW PITCH --expect-angles OLD_YAW OLD_PITCH` writes
them in radians, optionally together with position. Positive pitch looks down;
level yaw zero looks along +X, and yaw pi/2 looks along +Y. Both angle writes,
a combined position/orientation write, and restoration were verified live.
The command checks the rendered-camera forward vector after settling. The
visual harness saves separate `*-pose.json` observations for waypoint recording;
it gives Luna screenshots and controller history only.

`tools/rpcs3_memory_drive.py` runs a measured two-leg boundary route after
deterministic Tower setup. Its JSON route has a `legs` array for `from: 24,
to: 16` and then `from: 16, to: 24`, or the corresponding North round trip
`24 → 0 → 24`; each leg supplies `position` (XYZ),
`angles` (yaw/pitch radians), and `forward_seconds`. Use poses measured just
outside each boundary, facing through it. The runner rejects a waypoint if
relocation itself crosses, sends exactly one forward-stick hold per leg, waits
for the client's current-bubble report and state-2 load completion, and
monitors each destination for 60 seconds. The completion check follows the optional NPC inspection relocation: state 3
can persist while standing in the overlap corridor. It records screenshots and independent protocol evidence. For inspection
poses it also checks the expected NPC name with Tesseract after the dwell,
using local Tesseract when installed or Tesseract on the SSH host. Screenshots
still document whether the model renders correctly. The checked-in `tools/input_examples/routes/tower_hangar_boundary.json`
contains boundary poses verified with one forward hold per crossing.
Require both NPC checks as well as protocol success. The runner discovers the current physics component automatically on Linux
and refuses ambiguous or mismatched ownership. Optional `inspection` poses
within each destination provide named-NPC views without adding controller
inputs. These poses have `position`, `angles` and an explanatory `npc` label.
An optional normalized `npc_region: [left, top, right, bottom]` crops a single
label region for OCR. Pillow isolates neutral-white label pixels before enlarging
the crop, and preserves the processed evidence image. If the first mask does
not read the exact name, a stricter brightness mask and then the original
grayscale crop are tried; all three still
require the exact normalized name, with no fuzzy spelling substitutions. Include vertical margin
for idle camera movement and horizontal NPC animation. The crop uses multiline
OCR so the vendor subtitle can be included. `tools/input_examples/routes/tower_hangar_amanda_boundary.json`
uses the same boundary crossings with Amanda Holliday and Rahool inspections;
the original `tower_hangar_boundary.json` checks Roni and Rahool.
`tower_north_eva_boundary.json` covers Eva Levante in North and Rahool on return.
The runner tolerates only the known read-only camera-owner race after arrival,
with a 15-second bound; write guards remain unchanged. `--review-npc-images`
records OCR misses for manual review, and must not be reported as an OCR pass.
Offline protocol checks can select North using `verify_bubble_roundtrip.py --via 0`;
the default `--via 16` checks Hangar.

```sh
uv run tools/rpcs3_memory_drive.py tools/input_examples/routes/tower_hangar_amanda_boundary.json \
  --container <owned-container> \
  --trace .d1/runlogs/<server-run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<new-memory-trial>
```

A route may embed up to three local PNG/JPEG landmark references using Markdown
image links relative to the route file (maximum 5 MiB each). The visual driver
attaches these at the first decision of each harness run, including resume,
after the current screenshot; subsequent decisions retain them through the
same conversation history. The
Tower route includes recorded Rahool/stairway, cable-stair and Amanda-platform
references. These are references,
not current observations or proof of an NPC loading in the live destination.

`tools/rpcs3_tower_setup.py` automates the menu prelude without a model. It
uses calibrated controller inputs, OCR checkpoints for title/character/orbit,
and a fresh Plaza reference plus following-camera mode before completing.
Start the custom emulator and server first; choose `--from-screen character`
or `--from-screen orbit` only when that is the actual current screen. The SSH
host needs Tesseract and ImageMagick. The inputs and orbit-button OCR crop
are calibrated for a 1280×720 display. A failed checkpoint saves its latest
image and stops.

```sh
python3 tools/rpcs3_tower_setup.py --container <owned-container> \
  --trace .d1/runlogs/<server-run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<new-setup>
```

After it reports `in_world`, run the visual or memory route driver. No Luna
request is made during this setup.

Long visual sessions use `--compact-tokens 32768` to compact history within
the same Codex conversation. The threshold counts growth after the carried
compaction prefix, so a large retained summary does not force compaction on
every decision. The driver also keeps a stable temporary working directory
for the duration of a run. The configuration is documented in the
[Codex configuration reference](https://learn.chatgpt.com/docs/config-file/config-reference#model_auto_compact_token_limit).
Compaction may take longer than a normal decision; use `--decision-timeout 180`
for long runs. Route versions, thread ID and timing remain recorded.

For repeated PINE use, apply
`patches/rpcs3/d1-pine-close-disconnected-client.patch` to the custom emulator.
It releases disconnected client sockets instead of exhausting host descriptors.
The Linux build and ordinary-query socket-count check passed. The separate
`d1-null-bound-surface-fallback.patch` handles a missing cached framebuffer
surface by using the existing regular texture lookup.

For the optional renderer diagnostic `D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1`, see
`patches/rpcs3/d1-eager-descriptor-updates-probe.patch` and the September 10 driving
log. It tests flush-at-bind updates; it is not a proven general graphics fix.

The visual driver also accepts nonzero `x`/`y` on a `press` action to hold the
left stick concurrently with the button (for example, jumping forward over a
low rail). It bounds the duration, gives the pad state an expiry, and clears
it in `finally`, including interruption. Separate jump/walk actions may land
before walking starts.

For a Titan with Lift installed, the explicit `--lift-jump` visual-driver option
adds `press lift_jump` with a total duration of0.36..4seconds and optional left
stick movement. Existing ctl replay runs Cross0.12s, release0.12s, Cross0.12s,
then the remaining movement time in one remote process. This avoids SSH latency
between airborne presses; ordinary Cross is unchanged. Input receipts retain
the full script, hash and completed/unverified result. The stationary native
comparison is in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-lift-control.json`.
This calibrates input timing, not a safe landing or a completed encounter.

### Story surveys and measured objective routes

`rpcs3_tower_setup.py --stop-at-orbit` runs the deterministic title/character
sequence and stops before selecting a destination. Use deterministic menu inputs
until the activity is in-world; reserve Luna for navigation.
The character checkpoint accepts the database's single Titan card and uses its
centered layout; it no longer requires a replay-only Warlock to be present.

`rpcs3_guardian_intro.py` prepares a fresh `guardian-intro` seed using the
captured unarmed level-one Titan. Start the server and headless custom emulator
first, then pass `--container`, `--trace` and a new `--output-dir`. It selects the
first character and sends Circle skip holds during cinematics. It stops when the
first-person camera and player actor resolve, without moving the character.
The checked-in `routes/guardian_first_weapon.md` description (under
`tools/input_examples/`) is for the subsequent Luna survey; use selector
`0889ddb6f00610f4b3a6a406`, initial `--bubble 112` and `--camera-mode 4`.
`guardian_first_weapon.json` in that directory contains 24 measured hops through
pickup and a brief R1 firing check; read its validation status before use.
The final two screenshots check the loaded-ammunition HUD for 25 then 24.
These checks require the 1280x720 layout used by the remote setup. `guardian_first_weapon_acquire.md` is the
separate pickup/fire observation stage. Use `verify_guardian_weapon.py
--trace PATH --db PATH --output PATH` to correlate the live pickup incident,
Khvostov publication and persisted primary equip. `grant_verified` is server
state evidence; `usability_verified` stays false until a separate real-input
and visual/ammo check establishes firing. The memory route runner waits briefly
after controller release so camera/actor comparison does not race sprinting.

`rpcs3_visual_drive.py --objective-survey --selector-hex HEX` follows a checked-in
route description in one Luna fast conversation. It records actor poses with
screenshots and writes `checkpoints.jsonl` when the model reports a changed
objective/marker. These are observations, not verified objective completions.
Use `--bubble INDEX` (repeatable) for a supported initial bubble; the default is
Tower24/16. `--resume THREAD_ID --session-note '...'` continues the same chat
after an interruption. Compaction counts the full active context (`total`);
counting only growth after the carried prefix allowed each resumed screenshot
request to retain an ever-growing history. The default threshold is 98,304
tokens: the observed compactor retains recent user screenshots, so a 32K
threshold caused repeated compaction without getting below that threshold.
A restarted game must finish
deterministic setup first.

Example Tower survey, after the ship has been claimed:

```sh
python3 tools/rpcs3_visual_drive.py \
  tools/input_examples/routes/tower_zavala_survey.md \
  --objective-survey --selector-hex 08fbf5a0f90d10c8cb80f605 \
  --container d1-bubble-20260910b \
  --trace .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<run>/zavala-survey
```

`rpcs3_mission_route.py` replays multiple measured memory/controller hops from one
JSON file. Run through `uv` for its Pillow dependency. It checks the executable
UUID, selected activity, fresh client traffic and bubble before resolving the
actor/physics component; writes are guarded against the observed current pose.
Replay uses automatic physics-component resolution because native pool
compaction can move that component during the released verification frame.
The existing readback pins the original player lifetime and revalidates its
unique live body; it never retries a write or adopts a respawn.
`input_examples/routes/cerberus_garage_ambient.json` reuses a measured Rubicon
garage floor for ordinary Cerberus, Current112 only. Its October16 reuse passed
the standard guards and supported visible native Cabal combat; it neither
interacts with the terminal nor claims an encounter clear. See the
[scoped ambient receipt](../captures/rpcs3/analysis/20261016-public-ambient-native/README.md).
Each hop has source/destination bubbles, XYZ, yaw/pitch, bounded controller
`actions`, a dwell and expected text. A normalized `text_region` enables cropped
OCR; use `verify_bubble_only: true` explicitly for transit points without text.
Combat hops may set `preserve_view: true` and use a bounded `face` action to
turn with controller feedback after relocation; replay requires the heading
check to succeed before moving. This avoids mixing a camera write with damage
flinch while retaining the position and activity guards.
Before a position write, establish that the target's supporting collision is
loaded in the currently admitted source scene. A previously passing coordinate
in another Current is insufficient: the same floor can be absent after its map
resources retire. Source/destination bubble fields and post-write checks do not
establish loaded collision. Use a supported landing in the loaded source scene
and ordinary controller movement across the actual transition. A post-write
stationarity failure may mean the write applied over absent collision; preserve
the journal, stop, and use native recovery instead of repeating the write.
Known-floor hops declare `required_loaded_bubble` independently of their
source/destination expectations. Replay checks this source-residency requirement
before view or position writes, and newly recorded poses include it. Changing
`to_bubble` or `from_bubble` cannot override the declared loaded-support scene.
Existing paired-spawn boundary routes retain their own evidenced readiness
conditions; this field does not establish collision preload for those routes.
The script prints each target pose before writing and saves the write evidence,
post-hop screenshot and summary. It stops on mismatches and clears controller
state. Passing a route does not establish quest progression or mission completion.
Live route/visual guards read the full trace's connection, current-scene,
departure, entity-ownership exchange and client-time metadata through
`read_activity_sessions(..., decode_sensor_state=False)`. They avoid repeatedly
hashing historical S05 sensor payloads. Final `verify_bubble_roundtrip.analyze`
still performs the full sensor decoding and acceptance checks; metadata alone
does not establish sensor initialization or a passed round trip.

`input_examples/routes/dark_beyond_court_upper.json` retains the ordinary
The Dark Beyond 171 Court approach's measured raised entrance and upper floor.
The successful route follows the right-hand stairs around the central cover,
then the exposed outer paving; distant shots from the entrance were occluded.
Both reuse points require loaded Current 24, fresh owned stationary full physics
and the original relocation guards. The route is known-floor reuse, not a
certified corridor or completion proof. Native combat, final Ghost and Orbit
evidence are indexed in
`captures/rpcs3/analysis/20261011-dark-beyond-native-completion/receipt.json`.

For remote live traces, use `rpcs3_trace_mirror.py` instead of repeatedly copying
the growing whole file. It verifies any existing local prefix, transfers only
new newline-complete JSON records, and rejects rotation, truncation, offset or
resume mismatches. It never weakens the route's traffic freshness guard. Stop
the old mirror first; preserve the output and select a new file when the server
starts a new trace lifetime. A transport error stops this helper; restarting
verifies the complete saved prefix again.
This assumes the serving writer appends within a lifetime. Inode/size checks
cannot detect an arbitrary same-inode truncate-and-regrow between polls; stop
the mirror before restarting or rewriting the server trace.

```sh
python3 tools/rpcs3_trace_mirror.py --host a3950x \
  --remote-path /path/to/owned/trial/traces/decrypted_bap.jsonl \
  --output .d1/runlogs/<run>/decrypted_bap.jsonl \
  --stop-file .d1/runlogs/<run>/stop-mirror
```

```sh
uv run tools/rpcs3_mission_route.py validate \
  tools/input_examples/routes/tower_retrieve_ship.json
uv run tools/rpcs3_mission_route.py replay \
  tools/input_examples/routes/tower_retrieve_ship.json \
  --container d1-bubble-20260910b \
  --trace .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<run>/retrieve-ship
```

The three-hop ship route reaches Amanda's interaction pose; it does not claim
the ship. `input_examples/amanda_claim_ship.yml` packages the tested menu inputs
with a Shipwright OCR gate (wrapper dry-run verified). Run that flow with the
control tool on the emulator host, using `--output-dir`. After the claim,
`input_examples/routes/tower_amanda_to_zavala.json` returns to Plaza and reaches
the measured Vanguard-room approach. The normal Zavala interaction is still
unverified because the renderer crashed on the room descent. An explicit orbit
diagnostic confirmed the captured quest update exposes Restoration, but the
original launch received Venus state and failed with urchin. Restoration now
has its own primary/secondary startup, player readiness and opening objective
updates. Live surveying reached the crashed ship and deployed Ghost; progression
stalls at the unhandled incident/sensed-state exchange. No visible enemies were
observed in that opening survey.

Record another checkpoint while stationary and in-world:

```sh
uv run tools/rpcs3_mission_route.py record .d1/runlogs/<run>/route.json \
  --mission 'Restoration' --id ghost-approach --objective 'VISIBLE OBJECTIVE TEXT' \
  --container d1-bubble-20260910b \
  --trace .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<run>/ghost-approach
```

Review the recorded hop's expected text and add any normal trigger-crossing or
interaction action before replay. `--start-hop ID` resumes at a measured hop
while retaining live guards. Actor/physics discovery is validated in both Tower
and Restoration. `input_examples/routes/restoration_opening_revisit.json`
contains three measured opening-area poses ending at Deploy Ghost. All three
passed in 25.77 seconds in a fresh run, with a cropped OCR check of the prompt. In this story trace, legacy route
fields named `bubble` hold insertion/world reference indices 56/48, not decoded
physical bubble IDs. Promote only reviewed routes and small non-secret evidence
out of `.d1`.

`analyze_story_sensors.py` inventories selected-account traffic and strictly
decodes the known server `05` sensor framing. Record payloads remain opaque;
`variant` is an identifier field, not a proven sensor-class name. Stream-start
is not labeled a reset. The JSON includes packet counts, ownership maps,
record keys/bit lengths and unique legacy digests; unrecognized bodies remain
explicitly `unparsed`.

For `sensor_records(..., include_payload=True)`, `payload_sha256` hashes
`bytes.fromhex(payload_hex)`, including low zero padding in the emitted
MSB-aligned bytes. The legacy `sha256` field retains its historical digest of
the record's unsigned bit value right-aligned in the same byte count.

```sh
python3 tools/analyze_story_sensors.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --connection 2 --connection 9 --connection 13 \
  --output .d1/runlogs/<run>/hardware-sensors.json
```

`analyze_story_sensors.py` also extracts the first typed identifier from client
`06`; it does not pretend the remaining body uses the `05` grammar.
`rpcs3_sensor_catalog.py` reads the current native sensor registry through PINE,
resolving key/variant/index to sensed/auth schema handles and activity association.
It also reports `initial_pending` and `update_pending`. An applicable missing
initial record can block every queued sensor update, even when a cinematic's
authority payload was successfully decoded. These flags describe replication
state, not whether an enemy is alive or a collectible is visible.
Run it beside `rpcs3ctl.py` on the emulator host; it performs no writes:

```sh
python3 /run/tools/rpcs3_sensor_catalog.py > /run/shots/sensor-catalog.json
python3 tools/analyze_story_waypoints.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --connection 2 --output .d1/runlogs/<run>/reference-waypoints.json
uv run tools/rpcs3_mission_route.py replay \
  tools/input_examples/routes/restoration_opening_revisit.json \
  --container d1-bubble-20260910b \
  --trace .d1/runlogs/<run>/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/<run>/opening-revisit
```

The waypoint analyzer accepts only the verified family-32 ten-entry delta and
reports unsupported shapes. Its positions are marker targets, not safe teleport
coordinates. For a visual story survey, add `--camera-mode 4` to
`rpcs3_visual_drive.py`; keep menu inputs deterministic and use `--resume` to
retain the same Luna conversation across survey segments.

Current findings and limitations: `notes/story-mission-survey.md`.

### Restoration first mission transition

The server's embedded `v2/internal/game/scripts/restoration.js` now consumes
validated Ghost evidence from both activity streams and advances to **ACCESS
COSMODROME NETWORK**. See `notes/game-encounter-scripting-spec.md` for the
implemented API and its limits. Mission snapshots/outbox live in SQLite
`game_instances`; `game_events` is the revision-ordered audit log. Debug session
listings include `activity_instance_id` and `activity_role`.

From a fresh Restoration opening objective, with navigation mode closed:

```sh
uv run tools/rpcs3_mission_route.py replay \
  tools/input_examples/routes/restoration_ghost_transition.json \
  --container d1-bubble-20260910b \
  --trace "$RUN_DIR/traces/decrypted_bap.jsonl" \
  --output-dir "$RUN_DIR/ghost-transition"
```

The four-hop file reaches the measured ship pose, checks **Deploy Ghost**, holds
Square for five seconds, opens navigation mode, and verifies the new objective
with OCR after 60 seconds of live traffic. Authored mission routes allow button
holds up to eight seconds; visual-agent inputs retain their four-second limit.
The final position is the ship interaction location, not a landing position at
the next objective. This checks an objective transition, not combat or rewards.

# Collection survey and trace correlation

`input_examples/quests/essential_elements_arc.json` is an explicit debug seed
for Titan's **A Sword Reforged / Essential Elements (Arc)**. POST it to
`/debug/quests` on a fresh test server with `main-1` connected. It targets slot
282 and can replace a quest in that slot. Verify the response's raw kind
`0x9738` and public hash `0x638f8101`; the observed client displays Materials
Gathered `0/10` and Arc Ability Kills `0%`. This skips prerequisites and does
not implement objective counters, loot rolls, or persistence on relog.

On the dedicated Linux X11 emulator display, `rpcs3ctl.py pause` and `resume`
set the tracked game window's state using RPCS3's normal Ctrl+P shortcut, then
verify it through PINE. Commands are idempotent and reject an ambiguous game
window. This is a manual diagnostic control, not a visual-driver mode. A live
39-second pause in the collection survey caused the public host to disconnect
on resume, and server reconnection admission remains unimplemented. Do not
count paused time as a stability dwell or use long pauses between live inputs.

`input_examples/routes/cosmodrome_spinmetal_survey.md` is the in-world Luna
survey description. Finish deterministic loading first. Use the visual driver
with `--objective-survey`, the Restoration selector, fast Luna, and reuse its
thread ID with `--resume` across pauses. A Dead Ghost is a separate collectible,
not a sword material. `input_examples/routes/steppes_shed_dead_ghost.json`
revisits the first visually discovered Ghost prompt through the existing guarded
mission-route runner; it deliberately does not collect it. A previously
collected Ghost may fail the prompt check.
For routine driving, `--preview-width 640` attaches small JPEG previews to
Luna and saves them locally. Run through `uv run --with pillow` for this mode.
Each full PNG remains in the remote container; its local `.source.json` sidecar
records the exact path, size and SHA-256 alongside the preview hash. A failed
preview or original-hash check refuses capture without downloading a full PNG
as a fallback. Omit the option to retain the existing full screenshot behavior.

The expanded survey now permits other Cosmodrome areas, records named-area
checkpoints and 30-second dwells, and pauses after the first Spinmetal harvest
for independent inventory/quest verification. This is a test instruction, not
a claim that those transitions or pickup accounting already work. Update live
route files with an atomic rename so the driver cannot read an empty file
while it is being rewritten. Optional `--navigation-telemetry` supplies the
already measured actor position, camera heading, and forward/right movement
vectors to Luna, helping it detect
retracing or blocked movement. It also computes displacement since the previous
observation and highlights repeated movement attempts with less than 0.25 world
units of net movement. This is advisory feedback, not a collision or completion
detector; it does not generate recovery inputs. It does not expose memory writes to the agent;
the default remains visual-only driving. The run summary records this mode. With
telemetry enabled, Luna also gets a bounded `face` action: for example
`{"kind":"face","control":"right","x":-1,"y":0,"seconds":4}` requests
west. Here x/y describe a world direction. The helper reads the camera heading
and sends ordinary right-stick pulses, stopping within 0.1 radians or at the
time limit. It writes no game memory. Pulse timing and the final heading error
are saved in `inputs.jsonl` and returned to the conversation; a completed action
can still report `reached: false`. Inspect the next image before walking.
Relic following-camera views are supported after `memory actor` validates the
local player owner; a following-camera mode by itself is insufficient.

`input_examples/routes/steppes_west_loading_probe.json` revisits the user's
recorded western loading pause. It is a failure-reproduction probe, not a
successful Mothyards route or a collection test. The memory helper re-discovers
auto-selected actor/physics components after a write because loading can move
them; uniqueness, ownership and stationary-pose checks still apply. A failed
post-write check does not imply rollback: inspect its evidence and live pose
before another action.

`input_examples/routes/cosmodrome_lunar_approach.json` extends the measured
Mothyards route to the guarded industrial building interior. Its three hops
stay within the 250-unit relocation limit. The interior is exposed to enemies;
this route is a position revisit, not combat safety or a subsequent named-area
transition test. All source poses are retained in the September 11 collection
evidence. Pre-write guard failures now retain their original error even if no
remote write-evidence file was created.

`verify_shore_handoff.py TRACE --output RESULT.json` checks the first
48-to-88 crossing on primary/source/new-host connections1/3/4: live claims,
purge masks, current references, source/destination scenes, sequences, and
primary slot-6 ownership restoration. The hardware Warmind capture passes;
the pre-fix live loading trial fails. It proves neither visible entities,
collection accounting nor return traversal.

`input_examples/routes/cosmodrome_forgotten_shore_entry.json` uses four measured
hops through the Mothyards waterfall canyon, then a controller advance into
the first public88/86308fe4 boundary and a30-second dwell. The original run
stalled there; the route is intended to test the scoped shore-host path.
It does not harvest resources or verify a return crossing.

`input_examples/routes/cosmodrome_northern_cliff.json` combines six measured
Mothyards approaches through the western incline and northern cliff base.
It preserves ground reached by controller for continued resource surveys.
The route format is validated; the complete six-hop sequence has not yet been
replayed end to end. It does not assert cave entry, a further area crossing,
or a resource award.

`input_examples/routes/cosmodrome_mothyards_entry.json` expects public reference
48 after that boundary, then revisits Luna's measured aircraft-wreck-field
position and dwells for 30 seconds. Coordinates and visual observations are
preserved in `captures/rpcs3/analysis/20260911-collection/mothyards-first-entry.json`.
Run it with `rpcs3_mission_route.py replay` after deterministic Restoration
loading. This route checks position/reference stability; verify destination
scene traffic and actual pickup awards separately.

Correlate recorded controller inputs and poses with activity and main traffic:

```sh
python3 tools/analyze_collection_trial.py RUN/traces/decrypted_bap.jsonl \
  --drive-dir RUN/luna --drive-dir RUN/luna-resumed \
  --output RUN/collection-analysis.json
```

The report includes every pose/visual observation, Square-input windows, C12
incident envelopes, first C06 identifiers, and S05 sensor records. `--before`
and `--after` adjust the time window (defaults 2 and 10 seconds). It preserves
opaque event payloads and does not infer a collected item or a counter increase.
Use screenshots and separate inventory/quest state evidence to establish those.
See `progress_logs/2026-09-10-collection-survey.md` for the current experiment.


For a fresh Guardian intro run, after starting the `guardian-intro` server and
headless emulator (use a new DB and output directories per attempt):

```sh
uv run tools/rpcs3_guardian_intro.py --container CONTAINER \
  --trace RUN/traces/decrypted_bap.jsonl --output-dir RUN/setup
uv run tools/rpcs3_mission_route.py replay \
  tools/input_examples/routes/guardian_first_weapon.json --container CONTAINER \
  --trace RUN/traces/decrypted_bap.jsonl --output-dir RUN/route
python3 tools/verify_guardian_weapon.py --trace RUN/traces/decrypted_bap.jsonl \
  --db RUN/server.sqlite --output RUN/grant-check.json
```

With `--db`, the grant checker resolves the equipped rifle and character keys
from the isolated run database instead of assuming the captured item instance.
It rejects ambiguous databases with multiple equipped Khvostovs.

Review the final two route screenshots alongside the grant check. Route success
is scoped to its checks; `mission_completion_verified` remains false because
this demo stops at the first usable gun.

The full-mission extension is `input_examples/routes/guardian_complete.json`,
with its first-exploration instructions in `guardian_complete.md` beside it.
It includes the original pickup route, encounter trigger checks and measured
Divide approaches; its `validation` field records the current verification
scope. Use `--start-hop south_corridor` to continue after a separate first-gun
replay, or another named checkpoint when resuming a stopped run. Resume only
within the same live mission and matching bubble; the runner does not create
missing encounter state. O and P verified the original 85 hops in uninterrupted
replays and cleared all five ship-room groups. R verified all87 checkpoints
with one guarded resume, the departure movie, accurate results and ship delivery
after Continue. September17 trial P additionally verified the automatic City
cinematics and playable Tower arrival, using an abbreviated measured route with
guarded resumes. See `notes/guardian-intro.md` and the durable evidence under
`captures/rpcs3/analysis/20260917-guardian-city-arrival/`. Final combat used
supervised camera assistance in addition to Luna; this does not establish
unattended combat reliability.
Standing and crouched relocations validate the corresponding physics capsule
against the measured eye height; transitional postures are rejected.
The runner allows eight seconds for read-only discovery and known pre-write
guard rejections to settle under enemy fire. A retry additionally requires that
the remote helper's exclusive write journal does not exist. Planned, partial,
or unverified writes are never retried automatically.

`rpcs3_guardian_complete.py` orchestrates deterministic setup, the original
first-gun route, the remaining measured travel, and one continuous Luna
fast/low conversation for combat. Start an isolated server and RPCS3 first:

```sh
uv run tools/rpcs3_guardian_complete.py --container CONTAINER \
  --trace RUN/traces/decrypted_bap.jsonl --output-dir RUN/complete --god-mode
```

`--god-mode` explicitly enables the guarded 100x player limits plus bounded
refreshes. It journals writes and attempts to restore limits on exit; cinematic
removal of the player causes restoration to be skipped rather than writing a
stale component. `--route-only` stops at the fight; `--from-world --start-hop ID`
resumes measured travel in the same mission. `--resume THREAD` preserves an
existing Luna conversation. Append guidance to the output directory’s
`steering.md` (or pass `--steering-file`) to steer that same conversation.
The final movie must independently report started
and retired on the wire; reward delivery still needs its own verification.
Do not run another controller driver concurrently.

For slow emulation, `--movement-time-scale 1.5` lengthens a route's walking
inputs without changing camera turns, button holds, coordinates or expected
signals. Each walking pulse remains at most four seconds, with at most four
actions per hop. Any scale that exceeds those limits is rejected; the current
full route already fills some hops and cannot be scaled wholesale by 1.5.
This does not bypass heading, relocation or transition checks; inspect and
resume a failed checkpoint rather than assuming the extra time guarantees it.
`--route PATH` selects another measured checkpoint file for a focused retest;
the normal selector, bubble, memory and trigger checks still apply. The default
remains the full87-checkpoint route. Its ship-room entry now asserts
`062dd95d:29:16`; visible enemies alone do not prove that trigger has fired.

Add `--tower-arrival` to continue past rewards and verify the automatic City
cinematic activity and Tower admission. Add `--skip-arrival-cinematics` only
when testing the skip path. The checker holds Triangle for four seconds at
Continue (eight on a slow-emulator retry), requires both City movies to start and
retire, checks Tower current24, then waits for a playable actor and at least
60 seconds of sustained Tower traffic without a leave. It saves screenshots,
wire event positions and the final actor pose in `arrival/`. To run just that
checker while stopped at the completed mission's results screen:

```sh
uv run tools/rpcs3_guardian_arrival.py --container CONTAINER \
  --trace RUN/traces/decrypted_bap.jsonl --output-dir RUN/arrival
```

Use a fresh run trace. The checker does not select a destination or write any
mission, inventory or actor memory. Omitting `--skip-cinematics` lets the movies
play normally; an emulator crash is a failed trial, not an arrival success.

To record that route continuously, finish the deterministic setup above, then
run the recording wrapper instead of the ordinary route replay:

```sh
uv run tools/rpcs3_record_guardian_intro.py --container CONTAINER \
  --trace RUN/traces/decrypted_bap.jsonl --db RUN/server.sqlite \
  --output-dir RUN/movie --audio-server tcp:127.0.0.1:47139 \
  --audio-source d1_intro_recording.monitor
```

The wrapper captures the headless container's 1280×720 X display at 30 fps with
FFmpeg, retains every route input, and adds a three-second pause immediately
after each memory relocation. Existing destination dwells are kept at three
seconds or longer. After the route's pickup and first shot, it fires twice more
and checks that each short trigger press consumes one to three rounds (the
Khvostov is automatic). The output includes an
uncut `a-guardian-rises.mp4`, the materialized route, screenshots, grant evidence,
and encoder/probe logs. Keep the large footage in ignored run state.

Before starting RPCS3, enable Cubeb audio and route it to a dedicated Pulse sink
with `PULSE_SERVER` and `PULSE_SINK`; the source above is that sink's monitor.
Verify it contains game audio. The wrapper expects FFmpeg with `x11grab`, Pulse,
and libx264 in the container. It neither configures audio nor starts/stops the
emulator or server. Restore the original audio configuration and remove only
the Pulse modules created for the run during cleanup. See
`progress_logs/2026-09-11-guardian-intro-video.md` for the tested remote setup.


The schema decoder recognizes per-element presence in the fixed s16 arrays
`808045c4` and `8080599a`. These occur before the roster's cached stat fields;
without this handling, later field offsets are wrong. See
`notes/character-roster.md` for the database-generated `0x00ce` envelope and
its corresponding account-snapshot membership projection.

`verify_mothyards_handoff.py RUN/traces/decrypted_bap.jsonl --output RESULT.json`
checks the first public Mothyards entry: three current48 references, live
C20/C19 mask union in S17, matching C1a/S18 purge, per-stream scene records and
monotonic S05 sequences. Defaults are primary/source/host connection indices
1/2/3; override with the corresponding flags. It passes run G and rejects
run F's missing ownership/scene exchange. It does not verify visible entities,
return crossings, long-running emulator health, or pickup accounting.

Story visual and memory-route runs bind monitoring to the primary activity
connection of the selected launch. Retirement of an old public-area host does
not terminate a healthy run; a stale or departed primary still does. This
prevents source-host retirement during successive bubble crossings from being
mistaken for an activity disconnect.

`tools/input_examples/routes/cosmodrome_shore_coast.json` extends the measured
Forgotten Shore entry with Luna's coastal-road checkpoint. The entry includes
a loading pause and a second one-second forward input: the first short input
can stop before the actual crossing. Both routes preserve the 250-unit hop
limit and standard activity/pose guards; neither is a collection script.

## Measured Shore survey endpoints

`input_examples/routes/cosmodrome_shore_survey.json` extends the five-hop
Shore entry with measured hull, boat-overlook, seawall-base, and road stops.
Use `rpcs3_mission_route.py replay` with the usual container, trace, and output
directory arguments. The complete nine-hop sequence has not yet been replayed;
only its entry and individual endpoint revisits were verified. It contains no
pickup or quest-progress assertion. Known terrain-clipping and out-of-bounds
probes are excluded and recorded in
`captures/rpcs3/analysis/20260911-collection/shore-manual-survey-q.json`.

## Retail Spinmetal comparison endpoints

`input_examples/routes/cosmodrome_patrol_ps3_spinmetal.json` adds two newer
PS3-reported Mothyards resource locations to the verified native entry route.
Both were recorded read-only while the user drove VNC (rusty panels, then a
cargo truck). The complete four-hop route is format-validated but has not
been replayed. It does not assert resource visibility or collection.

`input_examples/routes/cosmodrome_patrol_spinmetal_references.json` selects
native Patrol (`08f4baea4f10d7e5ee830d`) for guarded memory replay of both
user-matched locations. Both roots are now measured; the two-hop replay passed
in 16.7 seconds with a three-second dwell at each endpoint. Run with
`rpcs3_mission_route.py replay` and the usual container, trace and output
directory arguments after loading the correct activity. The second hop uses
level pitch: looking down steeply at the cab exceeds the current actor-camera
matching tolerance. These are comparison locations, not guaranteed resource
spawns or collection assertions. No Spinmetal node or prompt was observed.
The original Restoration-context references remain separately preserved.

## Patrol initialization record audit

For the first native Patrol Mothyards crossing, replay
`input_examples/routes/cosmodrome_patrol_mothyards_entry.json` using
`rpcs3_mission_route.py` with the usual container, trace and output arguments.
The measured two-hop route passed in 46.7 seconds including a 30-second dwell;
`verify_mothyards_handoff.py` passed all nine wire checks. It asserts neither
return travel nor resource collection.

`compare_patrol_sensor_snapshots.py LIVE_TRACE --output REPORT.json` compares
native Patrol's three initial sensor record sets against July 30 hardware.
Use `--live-primary` and `--live-world` when the live connection indices differ
from 1/2. The input must isolate one launch; ambiguous matching snapshots are
rejected. Output includes missing/extra identifiers, payload-hash equality,
and a summary of later reference updates. It does not decode collectible
semantics, validate ownership, or send packets. See
`notes/collectible-initialization.md` for the static trace and limits.

## PS3 capture P2P key log

`ps3_capture_patch_elf.py --ca-cert .d1/ps3-capture-ca/ca.pem --p2p-keylog`
combines the existing capture CA patch with local bdDTLS key logging on the
verified updated ELF. Supply explicit `--source`, `--output`, and a durable
`--manifest` path. The default console log is `/dev_hdd1/d1-p2p-keys.bin`;
it appends one record per successful derivation. `ps3_p2p_keylog.py LOG.bin
--output LOG.json` decodes retrieved records without printing keys to stdout.
Keep key logs in ignored local state. HDD1 is Destiny's mounted writable
syscache; the earlier HDD0 and HDD0/tmp variants failed on hardware because
those root-owned locations are unavailable to the retail title process. See
`notes/ps3-p2p-keylog.md` for the build, SELF wrapping, retrieval, format, and
pending hardware validation.

`GhidraTestP2PKeylog.java` executes generated logger instructions headlessly
against synthetic keys and mocked filesystem calls. Python reader/guard tests
run with `python3 -m unittest discover -s tools/tests -p test_ps3_p2p_keylog.py`.

### Public world state

The former `patrol_sensor_probe.py` and `-patrol-sensor-probe-file` raw captured-body injection path has been retired. Public-world authority now comes from typed owned state and authored catalogs. Historical probe artifacts remain offline evidence.

`rpcs3_interactables.py` reads Destiny 1.24's registered interactable-component
list through PINE and resolves associated entity positions. Run it beside
`rpcs3ctl.py` on the emulator host:

```sh
python3 rpcs3_interactables.py --near -277.408 -684.729 7.787 --output interactables.json
```

It checks the game/version, pool and entity bounds, observed node layout,
resource identity, and list links. Unexpected layouts or concurrent changes
raise an error; retry on a stable in-world frame. It currently supports the
observed resource-rooted node at offset `0x140`, not every native component
layout. A listed object is not necessarily usable, and absence does not rule
out another interaction mechanism. The optional distance is to the entity
position, not a measured interaction radius. This tool performs no writes.

The retired Spinmetal injection demonstrated that the object generation must
advance when changing enable state. That evidence remains under
`captures/ps3/analysis/20260911-spinmetal/`; it is not an inventory or respawn
controller. Current authored controller generation and harvest accounting are
documented in `notes/world-collectibles.md`.

`input_examples/routes/cosmodrome_patrol_spinmetal_observed_h.json` records the
clean H node's verified player landing and Square hold. It is an observed
placement example, not a guarantee of the same spawn on another activation;
confirm the matching live node before replaying it.

`input_examples/routes/cosmodrome_steppes_spinmetal.json` preserves the measured
Steppes approach used for the October 5 automatic inventory-credit pass.
Its candidate can vary between activations; inspect the current prompt before
holding Square. `input_examples/routes/cosmodrome_collectibles.md` supplies the
visual survey instructions for materials, ordinary chests, and the Dock 13
gold chest. `input_examples/routes/cosmodrome_dock13_gold_chest.json` preserves
the measured player pose at that gold chest's interaction prompt. Its fixed
placement is hidden after the character discovers it.
`input_examples/routes/cosmodrome_mothyards_ordinary_chest.json` preserves a
verified ordinary-chest approach at the east end of a plane wreck. Check its
current candidate before attempting collection; the approach does not force
a chest to spawn there.

## Essential Elements progress

The transient counter probe and its server event have been removed. Use
`quest_progress.py` with the persisted quest-progress API described below.

`cosmodrome_spinmetal_quest_observed_a.json` under `input_examples/routes/`
records the September 11 successful six-second Square harvest approach.
Validate the current node position with `rpcs3_interactables.py` before using
it; a fresh activation can choose another placement. The route proves travel
and controller input, not inventory credit. Packet and visual evidence are in
`captures/rpcs3/analysis/20260911-collection/spinmetal-quest-counter-trial.json`.

For the completion trial, use `essential_elements_arc_almost_complete.json`
(9 materials / 500 kills), harvest a verified live node, inspect the trace,
then use `essential_elements_arc_complete.json` (10 / 500) to isolate the final
counter presentation. Both specs live beside the progress spec and use the
same command. The second send is explicitly a diagnostic, not automatic
credit for the preceding harvest. The completed tooltip has no claim action;
see `notes/quest-completion.md` for the retail comparison and missing server
transactions. The offline schema decoder also now recognizes selected
`80804c21` as the 2048-entry presence-gated 2-bit array; its tail alignment is
covered by `python3 -m unittest tools.tests.test_quest_completion_schema`.

# Persistent generic quest progress

`quest_progress.py` reads `/debug/quests/progress` or submits a file containing
`mode` (`set`/`increment`) and `objectives` (`objective_hash`/`value`). Supply
`--character`, `--output`, and, for writes, `--runtime-key` and `--event-id`.
Writes require `--send`; without it the exact request is saved for review.
`--base-url` selects the local server. The first write must set every objective
in the definition; later partial updates preserve other counters. Reuse an
event ID when retrying one award. Writes are durable even without a connected
client. The API separates persistence from delivery failures.

Examples under `input_examples/quests/`: `essential_elements_arc_persist.json`,
`essential_elements_arc_credit.json`, and `eliksni_hunting_persist.json`. These
are persistence specs; the older transient probe format is no longer supported.
See `notes/quest-progress-persistence.md` for commands and implementation scope.

`generate_quest_objectives.py --manifest <public SQLite manifest>
--kind-table <80a5f241 extracted bin> --output
v2/internal/investment/quest_objectives.json.gz` rebuilds the embedded objective
catalog. It joins item types 4/12 to their ordered objective hashes/targets and
records input hashes. The current catalog has 744 numeric quest/bounty kinds.

## Bounty reconciliation trials

`analyze_bounty_reconciliation.py` correlates incremental counter updates with
C12 kill incidents and records the separate `0192` claim. It is read-only:

```sh
python3 tools/analyze_bounty_reconciliation.py \
  captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl \
  --runtime-key 60000019d7d7bb09 \
  --output .d1/runlogs/bounty-analysis.json
```

`input_examples/routes/cosmodrome_bounty_last_kill.md` is a bounded in-world
visual-driver task for the existing contiguous-chat `rpcs3_visual_drive.py`
harness. Use deterministic menus to enter Patrol first. The successful manual
controller sequence and current limitations are in
`progress_logs/2026-09-12-bounty-reconciliation.md`; protocol details are in
`notes/bounty-reconciliation.md`.

`analyze_mission_reconciliation.py CAPTURE --connection N [--connection N]
--main-connection 0 --start UNIX_SECONDS --end UNIX_SECONDS --output report.json`
correlates capture-supported solo kill/precision/death incidents with sparse XP
updates and runtime inventory changes. Explicit windows prevent mixing successive
missions. See `notes/mission-reconciliation.md` for scope and current wire findings.

`rpcs3_dark_within.py --container NAME --trace TRACE --output-dir RUN [--explore]`
uses deterministic menus to select The Dark Within, waits for a playable actor,
and replays the measured three-hop Mothyards approach. `--explore` then starts
one persistent Luna conversation with low reasoning effort and the fast tier,
using `input_examples/routes/dark_within_explore.md`. The default route is a short survey. For the validated full mission route,
use the wizard approach and completion options documented below. Start the custom headless emulator/server first.

For repeatable graphics checks at the Steppes spawn, add `--stop-after-load`.
This saves `spawn.json` and `spawn.png` and returns before any route movement.
`rpcs3ctl.py rsx-capture` requests a native RSX frame capture through the custom
PINE extension; RPCS3 pauses after saving it. Resume explicitly afterward.
Capture success does not establish replay fidelity: the current Destiny native
RRC replay can fail shader reconstruction, so validate rendering in live play.

For the Steppes-to-Lunar-Complex graphics check, use
`--route tools/input_examples/routes/dark_within_graphics_check.json` instead
of `--stop-after-load`. It ends at the Ghost door without deploying Ghost.
Record the load and route with `rpcs3_recording.py`, then retain at least 40 seconds
indoors for intermittent-flash checks. See `notes/rpcs3-scene-artifacts.md` for
the tested custom build, shader mode, before/after evidence and validation limits.

For a supervised two-client Darkness recovery survey, use
`input_examples/routes/dark_within_darkness_party.md` with
`rpcs3_visual_drive.py --objective-survey`, the actual Dark Within selector and
each client's own trace. It limits combat to nonterminal progress, actual
death/revive inputs and exploratory reverse travel. The forward JSON route
remains the qualified travel source; the new Markdown does not establish a
reverse floor or a recovery pass. Keep one Luna fast/low conversation per
emulator session, one controller per client and a bounded steering file.

For the experimental Dark Within private-area/Ghost route, pass
`--route tools/input_examples/routes/dark_within_ghost_door.json` to
`rpcs3_dark_within.py`. The interior checkpoint produced real arrival and Ghost
interaction reports; the shortened boundary hop and physical door progression
are still being retested. Route success does not certify mission completion.

`rpcs3_dark_within.py --route tools/input_examples/routes/dark_within_first_wave.json`
adds the measured Ghost interaction and first Hive room to the deterministic
mission launch. Route success means only navigation succeeded; inspect live
mission incidents, persisted counters and the results UI separately.

`rpcs3_recording.py start --metadata .d1/runlogs/<run>/recording.json` records the
remote headless game display (video-only by default). After a successful trial,
use `finish --metadata <same-file> --output <new-file.mp4>`; for a failed trial,
use `discard --metadata <same-file>` to stop its verified recorder PID and delete
its large remote video. Encoder logs and metadata remain for diagnosis. A
30-minute recording cap bounds unattended disk use. Optional audio requires
`--audio-server` and a dedicated game `--audio-monitor` ending in `.monitor`.

For in-world visual decisions, `rpcs3_visual_drive.py --pause-while-thinking`
pauses RPCS3 while Luna decides, with a brief network pump every seven seconds.
Each controller action runs unpaused. `emulation-pauses.jsonl` records verified
pause/resume receipts; cleanup resumes even when the model request fails. This
assistance is not invulnerability, and paused time is not a stability dwell.
Keep `--resume THREAD_ID` to retain the same driving conversation.

`rpcs3ctl.py memory vitals` reads the observed Destiny 1.24 local-player HUD
health/shield fields. Writes to these fields changed the bar but did not prevent
real deaths in sustained combat; the tool deliberately exposes read-only values.

For resource-row decoding, prefer an actual token when available:
`python3 tools/decode_bap_schema_bits.py --token 0x30d274d2 --payload-hex HEX`.
This resolves the v1.24 static descriptor and avoids confusing a shared
prefix with the complete codec. Live interleaved trace analysis now honors
explicit per-frame connection IDs.

`rpcs3_dark_within.py` accepts `--from-screen title|character|orbit`,
`--visual-route FILE`, `--resume THREAD_ID`, and `--pause-while-thinking`.
It still validates the selected activity and measured route before handing
control to Luna. The experimental debug `equipment_sync` event now emits
both gameplay(page0) and inventory(page4) equipment state using independent
parent sequences; its full in-world launcher behavior is not yet validated.

### Winter presentation/FIFO snapshot

`rpcs3_rsxfifo_probe.py` collects a bounded read-only Winter Current176 snapshot
from exact Linux `be149eae…`, with explicit PID/start/guardian and PINE peer,
code, user, stage and mapping guards. It reads no more than64 bytes at GET and
never attaches a debugger, pauses a process, sends input or writes memory.
It has20 offline tests; live qualification remains pending. See
[`notes/winters-run-fifo-diagnostic.md`](../notes/winters-run-fifo-diagnostic.md)
for the owner-run command, new-output requirement, accepted travel provenance
and `qualified=true/coherent=false` torn-snapshot limit.

```sh
python3 -m unittest discover -s tools/tests -p test_rsxfifo_probe.py
```

### Native restricted-respawn status

`rpcs3_respawn_state.py` samples the recovered Destiny1.24 restriction status,
separate outside-map status, and raw wipe-timer fields. It reads only
through PINE after checking the tracked Linux process, exact supported UUID,
native opcode spans, selected user0, gameplay stage36, readable guest mappings, and agreement
between PINE and `/proc` memory. It resolves the native status singleton for
each sample and rejects a changed process/root or a transition during a read.
It sends no input, pauses no process, and writes no guest memory; no actor handle
is needed while dead. Run beside the trial's sole controller:

```sh
python3 /run/tools/rpcs3_respawn_state.py \
  --seconds 30 --interval 0.5 --output /run/shots/new-respawn-state.jsonl
python3 -m unittest discover -s tools/tests -p test_respawn_state.py
```

The output must be new. `restricted` is the cached native map-qualified
restriction predicate; `timer_boolean0` is the separately copied F34 Boolean0.
Native00392820 copies that byte, `timer_running` and both timer floats
independently. It does not prove that Boolean0 enables a countdown widget.
These fields are not proof of a particular skull/banner's visibility, and the
probe does not recover original mission boundary writers. The supported UUID
matches the existing assist/probe baseline; other images fail closed. Native
acceptance is pending. Contract and analysis-image provenance are in
[`shared-re/control-contract.json`](../progress_logs/2026-10-17-darkness-implementation/shared-re/control-contract.json).

### Native inactivity input feedback

`rpcs3_inactivity_probe.py` reads Destiny1.24's selected local-user input clocks
inside the custom Linux RPCS3 environment. It sends no inputs and writes no
guest memory. Run it beside the sole controller's genuine actions:

```sh
python3 /run/tools/rpcs3_inactivity_probe.py \
  --input-clocks-only --seconds 30 --interval 0.5 \
  --output /run/shots/new-input-watchdog.jsonl
```

The output file must be new. Exact UUID/opcode, active selected-user, gameplay
stage36, process and configuration guards reject unrelated state. Each row
reports changes since the first sample. Require `digital_advanced`,
`analog_advanced` and `combined_advanced` after real button and stick-category
changes; requested duration and actor displacement do not prove sampling.
Gameplay chooses the older category timestamp and keeps its combined clock
monotonic. A held button or a missed low-FPS pulse may leave one category stale.
At a safe spawn, qualify a real press/release such as reload and ordinary stick
movement with this feedback before replaying an encounter. Repeat checks
between combat bursts; a rejected guard requires a new baseline. Dread's sole
controller qualified all three clocks with Square1.5s, forward1.5s and L2/R2
0.5s. Those durations are one successful input sequence, not a sampling rule.

Without `--input-clocks-only`, the probe requires the native cached clock to be
ready. The explicit option also permits the native fallback-clock path, while
reporting `age_available=false` and null clock, age and threshold predicates.
It observes category/combined changes and actual configured thresholds without
calling a guest function or substituting host time. Feedback alone supplies no
long-term prevention guarantee. Native provenance and remaining limits are in
`notes/client-errors-controller.md` and
`captures/rpcs3/analysis/20261009-client-inactivity/native-input-watchdog-contract.json`.
The compact successful interval and subsequent clock-ready race rejection are
in `captures/rpcs3/analysis/20261009-client-inactivity/dread-input-feedback-qualified.json`.

`rpcs3_inactivity_assist.py` is a separate opt-in diagnostic duration assist.
It changes only the currently selected gameplay inactivity configuration word
from an observed 900000ms to 43200000ms (12 hours). Native code loads a 32-bit
word, sign-extends it, and compares the millisecond age directly; the extension
is positive and below 2^31. It does not refresh clocks, send inputs, or change
mission, authentication or progression state. The configuration is shared by
the guest process, rather than belonging to one guardian. Use it only in the
owned disposable trial and keep the sole controller's gameplay inputs useful.
One native application/restoration qualification passed, with independent
900000→43200000→900000 snapshots and useful real gameplay input. Its receipt is
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-inactivity-duration-native-qualification.json`.
This does not demonstrate long-term inactivity prevention.

```sh
python3 /run/tools/rpcs3_inactivity_assist.py \
  --pid CURRENT_PID --user 0 --seconds 30 \
  --output /run/shots/new-duration-qualification.jsonl
```

`--seconds` bounds the helper lifetime to 1..43200s. There is one install, with
the plan flushed to disk before writing, and a conditional restore on normal
exit or SIGINT/SIGTERM. A process-wide duration-assist lock excludes concurrent
instances of this helper; it neither claims controller ownership nor excludes
other memory tools. Every install requires exact PINE peer/PID/starttime,
executable/opcodes, active selected user, gameplay stage 36 and configuration
guards. Maintenance checks this policy without sampling volatile clock
readiness; the initial install still uses the unchanged strict input probe.
Read-only maintenance also accepts decision-paused emulation with all the same
process, opcode, configuration and user/stage checks. Install and restoration
still require the game to be running. Keep the extension during a live trial;
restore after independently verified input-clock refresh or during owned
teardown. Visible movement alone does not establish fresh watchdog clocks.
A changed stage, user or substate ends the assist. Restore also works
after a stage change, but requires the same process/configuration/roots and
unchanged sibling timer values. It writes only if the selected word still has
this helper's extended value; an already restored original needs no write.
An uncertain PINE reply never triggers an install retry. Inspect the journal;
an explicit conditional restore uses the same guards:

```sh
python3 /run/tools/rpcs3_inactivity_assist.py \
  --pid SAME_PID --restore /run/shots/new-duration-qualification.jsonl \
  --output /run/shots/new-duration-restore.jsonl
```

SIGKILL, host failure or a rejected teardown guard can leave the value extended
until a valid explicit restore or guest restart. Read/check/write is not a
CPU-atomic transaction. This changes a duration measured from the native
combined input timestamp, rather than creating a new deadline 12 hours from
installation; it cannot reverse an already started return-to-orbit operation
or repair a simulation stall. Qualification should retain independent original,
extended and restored probe snapshots plus actual same-session movement.
The exact field/type evidence is in
`captures/rpcs3/analysis/20261009-client-inactivity-duration/assist-contract.json`.

For a short static-research interval, `rpcs3_gameplay_liveness.py` can be the
sole controller. It requires a freshly measured guardian full owner, emulator
PID and Current bubble. It sends an ordinary1.5s reload and1.5s alternating
strafe every interval and requires both native category clocks and their
combined timestamp to advance after every cycle:

```sh
python3 /run/tools/rpcs3_gameplay_liveness.py \
  --pid CURRENT_PID --owner CURRENT_FULL_OWNER --bubble CURRENT_BUBBLE \
  --seconds 120 --interval 30 --output /run/shots/new-liveness.jsonl
```

Use a new output path and a locally playable floor with room for short strafes.
Duration is bounded to600s and intervals to10..60s. Wrong owner/scene/process,
unobserved clock changes, travel beyond12m in one strafe, or three negligible
movement attempts stop the loop. SIGINT/SIGTERM clears the pad only if the
original PINE peer/process still matches. Stop and verify teardown before
another visual driver or controller: its per-port flock excludes only another
instance of this helper, not arbitrary pad tools. With native clock-ready0 it
can qualify input changes, but still reports no age or deadline. Its tests
cover guard ordering and feedback rejection; native inactivity prevention has
not yet been validated. It never writes native clocks or mission state.

### Diagnostic vitality assistance

Inside the custom Linux RPCS3 container, `python3 /run/tools/rpcs3_vitality_assist.py`
inspects the unique local-player vitality component. For an explicitly assisted
mission test, `--scale 100 --output /run/shots/vitality.json` raises the known
82.5 shield /85 health limits to8250/8500. `--restore /run/shots/vitality.json
--output /run/shots/vitality-restored.json` restores the saved limits only when
the same process/player and expected modified values still match. A respawn or
restart can replace this state; never reuse an old component address. The helper
requires the supported 1.24 executable and refuses stacked/nonbaseline changes.
This is a maximum-vitality probe, not a verified invincibility flag. Videos using
it should disclose assistance. `rpcs3ctl.py memory vitals` remains read-only HUD
telemetry and is not itself an authoritative write target.
The level-one intro's65 shield /85 health baseline is also recognized, scaling
to6500/8500. The same ownership and baseline checks apply.

For source/receiver investigations, distinguish resource **slot stride**, an
indexed type's **fixed size**, serialized **view offsets**, and actual live
object/relative-array extent. The native resource resolver uses table+`0x30` to
locate a slot, then applies masked forwarding. That stride alone does not bound
the resolved object's storage. A type-index size likewise need not include
trailing data: the exact equipment method-list writer appends at most two
entries through config+`0x94`, inside its qualified 152-byte resource region,
despite an indexed fixed size of 56. Prove bounds with the actual allocation,
relative headers/counts and writer; do not silently remove a failed size guard.

Keep handle and header domains separate. A positive owned-component header at
`+0x14` is not the HUD API wrapper's resource/view pair at `+0/+4`. Negative asset
references also require their source-qualified arithmetic-shift index and
unsigned32 address-wrap rules; do not reuse a positive-component resolver as a
general asset locator. The P12 bounded lookup qualified its owner/cache baseline
but found no receiver after unsupported filters; this is not absence proof or
a maximum-field effect. See [the exact P12 limitation](../progress_logs/2026-10-26-visual-semantics/infrastructure/p12-readonly-receiver-closure-005.json)
and [the independent equipment writer bound](../progress_logs/2026-10-26-visual-semantics/equipment/re-world-stats-004/method-list-binding-receipt.json).

For the Dark Within approach, `tools/rpcs3_dark_within.py --vitality-scale 100`
explicitly enables the guarded diagnostic vitality helper after spawn. Use
`--route tools/input_examples/routes/dark_within_wizard_approach.json` for the
west-stair route: the office waypoint lies beyond the actual objective trigger.
Route hops may specify `expect_signal` as `key:family:index`; verification is
scoped to the selected launch and primary activity connection. The decoder checks
the complete C08 envelope length; its opaque sender word may be nonzero in a
paired session and is not an ownership check. `preserve_view:
true` performs position-only relocation, useful when damage flinch prevents an
angle write from settling. Heading then belongs to controller inputs. This
eight-hop route was validated in completed AC/AD mission runs.

For read/write health experiments, `rpcs3_vitality_assist.py --refresh-seconds 60
--output /run/shots/damage-refresh.jsonl` is a bounded, opt-in player damage-pool
probe. It clears the two measured shield/health damage fractions after validating
executable, current owner and schema80802c31; it records every write and refuses a
new respawn owner. A grenade produced shield damage50/82.5. The L intro run survived the complete final fight with zero deaths using
100x limits and repeated bounded refreshes. This remains diagnostic player
assistance, not a discovered invincibility flag.

For an assisted mission whose normal progression updates reset those limits,
`rpcs3_vitality_assist.py --maintain-seconds 600 --output /run/shots/limits.jsonl`
reapplies a fixed100x value only from either recognized player baseline. Already
boosted values are left unchanged; values are never compounded. This mode checks
every0.2seconds for at most600seconds, records planned/applied writes and verifies
them. An exact pre-write component-compaction scan failure permits up to eight
read-only retries with the original player and emulator identity; no write or
post-write failure is retried. It stops on an invalid playable camera, changed
player or emulator, unknown
limits, or failed write verification. Start a new explicit invocation after a
real respawn. It changes only the current player's four limit fields and can be
paired with the separately bounded damage-fraction probe above; neither mode is
evidence of normal unassisted survival. Stop owned helper processes when the run
ends.

`rpcs3_mission_target.py` is a read-only entity/content-resource lookup for the Gotra
instance (definition80cd0476), validated against its visible nameplate. It
checks the current table generation and component owner, and refuses missing or
ambiguous targets. This prevents treating an old boss spawn coordinate as the
boss's current position.

The imported `current_target()` result retains legacy keys `unit` and
`unit_handle`. They identify the content resource reached through entity
row+3c, whose header+4 is the entity definition and header+3c its owner.
They do not identify the engine cUnit object. Applying cUnit member offsets
requires a separate NPC binding; the target lookup does not supply one.

`rpcs3_mission_aim.py --container NAME --control /run/OWNED/tools/rpcs3ctl.py --trace TRACE --selector HEX --bubble INDEX
--owner OWNER --definition HASH --output-dir RUN/aim` aims the player camera at
an explicitly observed unit using its current read-only position. Default mode
only records the before/after aim screenshots. Add `--fire-seconds 1` for a bounded real
L1+R1 burst (maximum15seconds); `--height` selects0..6m above the unit origin
so tall bosses can be targeted without changing the helper. Use the shortest
burst needed and inspect observed vitality/ammunition before another burst.
Run only after stopping other controller drivers. The selector, bubble, camera,
owner and definition are checked; no enemy, ammunition, player position or
mission state is written. Output includes target observation, camera-write
journal and before/after screenshots. During a burst the camera follows the same
owned target with bounded repeated angle writes, compensating for recoil/flinch.
Target generation and player ownership are checked on each tick. A successful
burst or disappearance from the unit list is not proof of a kill.

The current unlocked40 Restoration run also qualified this helper for its final
two Dock supports: fresh list/owner/entity80cd02c5, height1 and actual3second
L1/R1 bursts killed both immediately after slow visual aiming had missed.
Use `input_examples/routes/restoration_guarded_combat.md` for the supervisor
procedure and actual cohort/kill checks. Preserve the owned remote runtime-log
environment when using a container-specific wrapper; do not change shared helper
guards to accommodate a stale process or target.

`input_examples/routes/last_array_first_drop.md` bounds normal169's initial
native trial to Skywatch arrival, a real Vandal drop and an actual pickup.
The current scaffold has no qualified recovery callback. Kills, Family35
integers and generic collectible messages do not earn Ghost recovery. The
supervisor owns guarded travel/aim assists and trace inspection; Luna stays
within screenshots and ordinary controller input until the pickup is recorded.

`rpcs3_dark_within.py --boss-super` adds `rpcs3_dark_within_boss.py` after the
checked travel route. The helper records the live target, moves only the player
onto the measured final-room floor beside it, waits3seconds, and sends the real
L2+R2 input. It assumes a charged Titan super; the validated trial starts a fresh emulator.
Replaying immediately after spending the super does not restore its charge. Its output preserves player write
receipts, the controller command and before/after screenshots. The helper killed Gotra in completed AC/AD runs. Route/attack success alone
does not assert reward delivery; use the results verifier below.

`rpcs3_mission_results.py --container NAME --output-dir RUN/results` waits for
Activity Rewards, reviews Mission Summary and Advancement, holds Triangle for
four seconds, and requires the orbit UI. Screenshots and controller receipts
are retained. `rpcs3_dark_within.py --finish-results` invokes it after combat.
The complete assisted command is:

```sh
python3 tools/rpcs3_dark_within.py --container NAME --trace TRACE \
  --output-dir RUN --from-screen title \
  --route tools/input_examples/routes/dark_within_wizard_approach.json \
  --vitality-scale 100 --boss-super --finish-results
```

Start recording after `RUN/spawn.json` appears and finish after results return
to orbit. This records memory-assisted travel and real controller combat; the
optional vitality scale is diagnostic assistance, not working god mode. The
Director flow uses OCR checkpoints before advancing each menu.

### Quest order and reward metadata

`analyze_quest_rules.py` extracts declared quest successors and advertised
reward values. It cross-checks optional active package rows against the public
manifest, rejecting wrong patch identities, conflicting extracts, malformed
relative pointers, invalid counts and inconsistent quest order.

```sh
python3 tools/analyze_quest_rules.py --manifest MANIFEST.sqlite \
  --kind-table ACTIVE_80a5f241.bin --rows EXTRACTED_0131_PATCH4_ROWS \
  --output quest-rules.json
```

The catalog is research data, not permission to advance or grant rewards.
Numeric zero values, vendor conditions, completion history and loot roll rules
must not be guessed. See `notes/quest-definition-rules.md` for the two decoded
package components and their limits.

`generate_bounty_rewards.py --manifest MANIFEST.sqlite --kind-table
ACTIVE_80a5f241.bin --rows EXTRACTED_0131_PATCH4_ROWS --output
v2/internal/investment/bounty_rewards.json.gz` produces the server's embedded bounty
reward catalog. Unlike the broader research catalog, this requires a matching
package row for every active manifest bounty and checks all declared values.
Zero entries remain metadata; generation does not authorize claims or guess
history indices, combat predicates, item quantities, or progression-slot mappings.

`generate_story_rewards.py` builds the embedded base-campaign reward catalog:

```sh
python3 tools/generate_story_rewards.py --manifest MANIFEST.sqlite \
  --kind-table ACTIVE_80a5f241.bin --rows EXTRACTED_0131_PATCH4_ROWS \
  --output v2/internal/investment/story_rewards.json.gz
```

It requires package validation of all three quest parents and 31 steps, selects
normal campaign activities, and preserves concrete vendor offers and costs.
Use coherent investment package generation `0131_4`, not latest-only patch5.
The small `tools/data/story_reward_references.json` adds web-sourced campaign
reward evidence; override it with `--references`. SHA256 provenance is emitted
for every input and checked package row. Zero declarations, hidden vendor
groups and documented campaign rewards do not authorize grants. See
[`notes/story-rewards.md`](../notes/story-rewards.md) for coverage and limitations.

### Standalone RSX alias test

`rsx_alias_repro/` contains a PSL1GHT test, shaders, build rules and pixel
checker for overlapping render-target reconstruction. It demonstrates the
Vulkan read-timestamp bug independently of Destiny. See
[its README](rsx_alias_repro/README.md) for the test-specific RCB/WCB settings,
ELF/SELF build, expected images, and hardware-validation status.

### RSX atlas readback regression

`rsx_blit_pitch_repro/` builds a standalone PSL1GHT test for partial-row Vulkan
readback corruption. It assembles seven synthetic atlas tiles and independently
checks every output pixel with `verify.py`. See
[`rsx_blit_pitch_repro/README.md`](rsx_blit_pitch_repro/README.md) for build/run
commands. No Destiny assets or server are needed.

### RSX fragment discard/stencil test

`rsx_stencil_repro/` contains an asset-free PSL1GHT/Cg test of fragment KIL
versus `NV4097_SET_SHADER_CONTROL` bit 0x80, with color and stencil readbacks.
See its README for building, running, and the result checker. Version 7 has
matching physical-PS3 and corrected Linux Vulkan results.

## Shared Tower test account fixtures

`clone_local_account.py` copies an account's characters, inventory and loadout
references into a new local test account with distinct runtime IDs. Use it on
an offline, disposable test DB; existing destinations are rejected. The copied
profile records fixture item-key aliases so capture-backed initialization can
project inventory membership and equipped-item references consistently. It
does not copy activity sessions or reward-claim history.

```sh
python3 tools/clone_local_account.py .d1/runlogs/<run>/server.sqlite \
  --destination tower-guest --name D1TowerGuest --key-offset 0x1000000
```

The v2 server's opt-in `-local-account-bindings PATH` reads a JSON map from
isolated client IPs to existing DB account IDs. This binds connection-local DB
selection, not authenticated SignOn identity. Unmapped client addresses are
rejected when the map is enabled. Use distinct container IPs for shared Tower
experiments; clients sharing one NAT are not supported by this local harness.

## Captured P2P decryption

`v2/cmd/d1-p2p-decode` decrypts v1.24 bdDTLS data using a matching PS3 binary
key log. It verifies the captured Murmur HMAC, uses the Tiger-derived IV, and
validates byte-1 CBC padding. It does not use the older live-stub plaintext
scoring/IV fallback. Input is a seven-column TSV generated by tshark; output is
a new mode0600 JSONL file. Keep key logs and full plaintext in ignored run state.

```sh
tshark -r captures/ps3/traffic/<capture>/traffic.pcap -Y udp -T fields \
  -e frame.number -e frame.time_epoch -e ip.src -e udp.srcport \
  -e ip.dst -e udp.dstport -e udp.payload > .d1/runlogs/<run>/udp.tsv
go run ./v2/cmd/d1-p2p-decode \
  -input .d1/runlogs/<run>/udp.tsv \
  -keys .d1/runlogs/<run>/d1-p2p-keys.bin \
  -output .d1/runlogs/<run>/p2p.jsonl
```

The first occupied Tower admission window from `20260911-214510` authenticated
and decrypted2850/2850 bdDTLS data packets. UDP application replication after
this layer still requires decoding; plaintext first bytes are not the older
stub's fabricated ACK format.

### Live peer replication views

`decode_world_goal_parameters.py` is a bounded offline decoder for native
`parameters-update`/`parameters-request` peer messages (0x25/0x26). It decodes
desired-activity member5 structurally, including the signed checkpoint ordinal,
and several simple neighboring members. Unsupported members fail explicitly;
the native allocation size cannot be used to skip their variable wire bodies.

```sh
python3 tools/decode_world_goal_parameters.py --reliable-hex HEX --bits EXACT_BITS
python3 tools/decode_world_goal_parameters.py --hex STANDALONE_CONTROL_HEX
python3 tools/decode_world_goal_parameters.py --jsonl .d1/runlogs/RUN/p2p.jsonl
python3 -m unittest discover -s tools/tests -p test_world_goal_parameters.py
```

The reliable form requires an already reassembled message, including its6-bit
kind and16-bit native-size header. Use the existing `worldwire` channel parser
to extract fragments; bind full sender generations from the connection
handshake, order each stream from its initial sequence1, deduplicate repeats,
and concatenate exact fragment bit extents through the final fragment. Do not
concatenate across missing fragments or changes of connection generation.
The JSONL mode requires `plaintext_hex` records and rejects BAP-only traces
or logs containing packet lengths without bytes. Mixed inputs report how many
rows lacked peer plaintext. It surveys only the first standalone control message per packet;
it does **not** establish absence from reliable streams. The September11
retail messages are in reliable streams. See the Director checkpoint section
of `notes/crotas-end.md` for the labeled Resume/Restart experiment and the
tracked survey's coverage limits. This decoder does not alter server admission.

`python3 /run/tools/rpcs3_replication_views.py` runs beside `rpcs3ctl.py` on the
emulator host. It reads the three replication domains and their nineteen peer
view pointers through PINE, reporting phase/ID, readiness, failure state,
entity-send gating and pending counts, and hashed view signatures. It does not pause RPCS3, change memory, or expose
transport keys. The v1.24 offsets come from `896c54`, `92e474`, `91f840`, and
`92d568`; this is a diagnostic, not a proof of visible multiplayer by itself.

`rpcs3_shared_tower_setup.py` drives two already configured Linux containers
through deterministic menus, waiting for the first player's Tower before the
second joins. It keeps a local copy of the shared server trace and saves both
arrival screenshots and memory poses. The server, distinct RPCN users, account
bindings, and isolated container network must already be configured. An initial
LLVM compilation is allowed up to 15 minutes without sending controller inputs.
Cloned configs sharing a PSID must use distinct network identities; in each
container run `python3 /run/tools/rpcs3ctl.py network --derive-mac-from-psid false`
and restart RPCS3. Different RPCN usernames alone are insufficient. The harness
rejects duplicate platform/MAC identities observed in fresh C03 joins. The
1280x720 Tower menu flow checks the Launch button highlight before pressing
Cross to tolerate slower controller-cursor movement.
The client containers need Pillow for that image check. It reads the exact
captured observation through stdin; screenshots no longer share a fixed remote
`driver.png` filename. First-login destination unlock cards can interrupt the
calibrated menu sequence: inspect its saved screenshots and resume from the
actual screen rather than repeating the entire login. Shared Tower arrival
does not prove fireteam membership or generated-mission co-op; see
`notes/friends-and-fireteams.md` for the current validation limit.

```sh
python3 tools/rpcs3_shared_tower_setup.py \
  --host a3950x \
  --container d1-tower-pair-1-20260913 \
  --container d1-tower-pair-2-20260913 \
  --remote-trace /home/nickgregory/d1-tower-pair-20260913/server/traces/decrypted_bap.jsonl \
  --output-dir .d1/runlogs/shared-tower-check
```

Start at the title screen. Alternatively, `--boot-path` starts the given ELF in
both stopped containers (`--rpcs3` defaults to `/run/rpcs3`). The tool refuses to
replace running emulators and leaves successful clients running for inspection.
For the standalone A3950X custom build, also pass
`--qt-plugin-path /usr/plugins/platforms` when booting.
Its `both_in_world` result proves arrival only; verify mutual avatar visibility
and movement separately. It does not provision accounts or reset server state.
For a departure/rejoin trial, pass `--join-existing` with one `--container` and
a fresh output directory. It boots/drives only that guest; the surviving world
host and the server stay running. If that guest is already in orbit, omit
`--boot-path` and pass `--from-screen orbit`.

For the prepared paired Dark Within trial, three small headless recipes end
at review gates: `paired_orbit_reveals_open_director_headless.d1script`,
`paired_tower_game_peer_join_hover_headless.d1script`, and
`paired_solar_dark_within_hover_headless.d1script`. Their exact starting states,
Public privacy prerequisite, Join confirmation and eight-second leader departure
are recorded in
[`dark_within_darkness_party.md`](input_examples/routes/dark_within_darkness_party.md).
Use `rpcs3ctl.py script <path> --dry-run` before staging. Each batch requires the
documented screenshot check; none creates a party or changes server state.
On the dedicated Linux display, capture review images with `screenshot
<new-path> --full-screen`, and pass `--full-screen` to YAML `flow` too.


## Authenticated server setup and database migration

V2 now requires `-rpcn-public-key PATH` and a signed RPCN ticket. Existing
research/debug examples require explicit `-insecure-local-auth`; IP account
bindings are accepted only in that research mode. See
`notes/server-auth-and-storage.md` for the complete configuration and limits.

`python3 tools/rpcs3ctl.py network --d1-server-ip IP --d1-stun-ip IP` installs
all game and STUN redirects, with specific NAT routes before domain catchalls.
It replaces the swap list; restart the emulator afterward. Configure a second
reachable server IP with `-stun-alternate-ip` for non-loopback SignOn NAT tests.

`go run ./v2/cmd/d1-db-copy -source SQLITE_PATH -destination POSTGRES_URL`
copies an offline database into an empty destination, preserving durable
character/inventory/quest/reward state and omitting live sessions/credentials.
Either argument supports either backend. `D1_DATABASE_URL` supplies the default
destination, and also the v2 server's database default. Stop source writers
first; a populated destination is rejected. No ORM is used.

### Ad Astra accounts, API calls and sandbox migration

See `notes/ad-astra-api-and-accounts.md` for service setup, endpoint support,
Bungie linking/import fidelity, and the independent `ad-astra-auth` binary.
`/debug/` is retired. `-insecure-local-auth` only affects game SignOn/BAP;
it no longer exposes unauthenticated management routes.

- `python3 tools/ad_astra_config.py --live-url <origin> --sandbox-url <origin>`
  creates private consumer registrations, a random account encryption key,
  and per-service `.env` files in `.d1/ad-astra/`. It never overwrites an
  existing configuration. For local testing add
  `--origin http://127.0.0.1:8090` and use loopback environment origins.
- `python3 tools/ad_astra_api.py <url> [--body request.json]` makes a GET or
  JSON POST. Supply an account-UI OAuth token in `AD_ASTRA_ACCESS_TOKEN` for
  mutations and `/Sandbox/` routes. The tool refuses to forward credentials
  across redirects or non-TLS URLs other than loopback development/tunnels.
- `quest_progress.py` and RPCS3's
  `set_destination` flow action now use `/Sandbox/` and the same token
  environment variable. The server selects only the authenticated account's
  main stream.
- To regenerate the item identity, eligibility, and preview-visual catalog:

  ```sh
  python3 tools/generate_api_item_catalog.py \
    --kind-table <extracted-active-80a5f241-row.bin> \
    --manifest <D1-world-manifest.sqlite> \
    --output v2/internal/investment/api_items.json.gz
  ```

  This joins the active PS3 package kind table to manifest item hashes. It
  emits metadata only and records the input SHA-256 hashes; no game package
  binary, API key or provider credential is included. `visualDefinition` keeps
  the equipping block's weapon sandbox pattern index, gear art arrangement
  index, and class-specific arrangements. These generate the character
  selector equipment records independently of captured item instances.

To obtain the RPCN linking proof without uploading your RPCN password to Ad
Astra, quit RPCS3 and run:

```sh
uv run --with PyYAML tools/rpcn_link_ticket.py \
  --rpcn-config /path/to/rpcs3/rpcn.yml \
  --challenge <challenge-from-your-account-page> \
  --output .d1/rpcn-link-ticket.txt
```

Paste the resulting base64 ticket into the same signed-in account page while it is fresh.
The signed cookie binds this proof to that browser session; ordinary game tickets
and linking tickets generated for another session are rejected.
The account website also offers a standalone download at
`/downloads/rpcn_link_ticket.py`, with Windows/macOS/Linux instructions. The
repository command is a wrapper around that same embedded implementation in
`v2/internal/accountservice/downloads/rpcn_link_ticket.py`.
RPCN credentials stay local and go only to RPCN over validated TLS. For a
self-hosted RPCN deployment use `--ca-file`, or an independently verified
`--tls-cert-sha256` DER certificate pin. Public `np.rpcs3.net:31313` uses the
operator-pinned certificate documented in `notes/ad-astra-api-and-accounts.md`;
unexpected rotation fails before credentials are sent. The helper supports
RPCN protocol versions 30–32 and refuses unknown versions before sending
credentials. Its wire contract and pin isolation are covered by
`tools/tests/test_rpcn_link_ticket.py`. Public RPCN login/ticket issuance and
account-service signature verification/linking passed on September 16, 2026.

### Service metrics smoke test

`metrics_smoke.py` starts the current game and account binaries with isolated
SQLite databases and unused loopback ports, exercises anonymous API reads,
rejected OAuth exchange, malformed BAP teardown, and a real STUN binding, then
checks both Prometheus scrapes for traffic, pool stats, and process memory.
It stops only its own processes, needs no live credentials/emulator, and refuses
to overwrite its output directory. Process RSS validation on macOS needs a CGO
build. See `notes/metrics.md` for scrape configuration and Grafana dashboard.

```sh
go build -o .d1/bin/d1-v2-server ./v2/cmd/d1-v2-server
go build -o .d1/bin/ad-astra-auth ./v2/cmd/ad-astra-auth
python3 tools/metrics_smoke.py \
  --d1-binary .d1/bin/d1-v2-server \
  --auth-binary .d1/bin/ad-astra-auth \
  --output-dir .d1/runlogs/metrics-smoke-unique-label
```

## Container smoke checks

`check_container_image.py <d1-server|auth> <image-tag>` starts a disposable,
non-root service container and checks SQLite, HTTP and metrics. It requires
Python 3 and a local Docker daemon, uses only a test public key, and cleans up
its containers and temporary state even on failure. See
[`deploy/README.md`](../deploy/README.md) for image build commands and CI details.

## Bungie import catalogs

`generate_import_customization_catalog.py` and
`generate_import_talent_catalog.py` produce numeric hash/index/roll metadata for
character imports. They do not emit game assets. Read
`notes/bungie-import-fidelity.md` for the client functions and schemas behind
the mappings. Extract from the coherent active 1.24 package view, with `_012f_4`
and `_0131_4` as the highest variants for those package IDs; latest-only `_5`
lookup resolves different entries at some of these tag indices.

```sh
python3 tools/generate_import_customization_catalog.py \
  --faces <extracted>/80a5e20d_ref-808016fe_type-10_subtype-00.bin \
  --channels <extracted>/80a5e20e_ref-808017f6_type-10_subtype-00.bin \
  --colors <extracted>/80a5e20f_ref-80801906_type-10_subtype-00.bin \
  --output v2/internal/investment/customization.json.gz

python3 tools/generate_import_talent_catalog.py \
  --table <extracted>/80a5e1ec_ref-808018c2_type-10_subtype-00.bin \
  --grids <directory-containing-referenced-80801963-grid-extracts> \
  --manifest <D1-world-sql-content-database> \
  --output v2/internal/investment/talent_grids.json.gz
```

`generate_import_bucket_catalog.py` exports character/account reference ranges
from the active inventory layout and bucket-hash tables.
`generate_import_progression_catalog.py` exports the 37 native character
progression slots and joins public XP/rank thresholds. Use the same coherent
package view described above and an extracted SQLite manifest, not its ZIP:

```sh
python3 tools/generate_import_bucket_catalog.py \
  --layout <extracted>/80a5f239_ref-80801766_type-10_subtype-00.bin \
  --hashes <extracted>/80a5e1fd_ref-80801937_type-10_subtype-00.bin \
  --output v2/internal/investment/import_buckets.json

python3 tools/generate_import_progression_catalog.py \
  --table <extracted>/80a60da6_ref-808010e1_type-10_subtype-00.bin \
  --manifest <D1-world-sql-content-database> \
  --output v2/internal/investment/import_progressions.json

python3 -m unittest discover -s tools/tests -p test_import_catalogs.py
```

Catalogs record SHA-256 provenance. Their paths are inputs; the repository does
not depend on ignored local package extracts at runtime or in Go tests.

## Client error codes

`client_error_catalog.py` resolves PS3 1.24 numeric client errors to animal
names, annotated failure predicates and activity/session translation entries.
It does not equate these with BAP/HTTP status values. Lookup uses the checked-in
catalog and needs neither an emulator nor local game assets:

```sh
python3 tools/client_error_catalog.py lookup baboon
python3 tools/client_error_catalog.py lookup 0xbc --json
python3 tools/client_error_catalog.py trace <saved-rpcs3-native-trace.txt>
python3 tools/client_error_catalog.py coverage
python3 -m unittest discover -s tools/tests -p test_client_error_catalog.py
```

The `trace` command reads custom RPCS3 `hit,...` records from the central
transition (`0x00355d54`) or error latch (`0x00535ee4`) and emits reduced JSONL
with numeric code, name, LR, target stage where applicable, and known causes.
It omits unrelated register/memory data, which may contain peer keys. Existing
`rpcs3_rsp_probe.py` presets such as `activity-lifecycle-order-v124` can capture
the transition hook using the custom build. Follow the RPCS3 skill and normal
`rpcs3ctl.py` setup before live tracing. This tool does not arm any hooks itself.

For regeneration, copy `pkg_export_string_banks.rs` to `examples/` in the local
`tiger-pkg` crate (tested with 0.20.1), then build and run it:

```sh
cargo build --example pkg_export_string_banks
target/debug/examples/pkg_export_string_banks <packages> <ignored-bank-dir>
```

Use the existing Oodle runtime and readable base/patch package set. Keep its
DLL beside the runtime or in its working directory as required by linoodle.
Use a separate working directory for each package set's lookup caches. Missing
English rows are reported as skips. The helper exports game assets; keep all
output ignored. Its output filenames pair `<tag>_container.bin` with
`<tag>_english.bin`. Extract UI globals tag `80814001`, class `80802ae1`, with
the crate's `tag_meta --extract-dir` helper. Then:

```sh
python3 tools/client_error_catalog.py build \
  --elf <pristine-1.24-EBOOT.elf> \
  --banks <ignored-bank-dir> --container 80aa24d6 \
  --dialogs <ignored-rows>/80814001_ref-80802ae1_type-10_subtype-00.bin \
  --output tools/data/client_errors_124.json
```

The builder checks the pristine ELF SHA256, decodes its startup constructor
without executing it, reads the translation tables, and joins dialog/body
hashes to English strings. It fails on unexpected constructor instructions or
malformed tables. It merges researched annotations from
`tools/data/client_error_re/*.json`, validates their code keys and evidence
levels, and retains contributions from multiple families to the same code.
Lookup shows `proven`, `inferred`, or `unresolved` beside each annotation.
`coverage` reports the strongest annotation per code; it does not claim that
every upstream cause is known. Do not replace unresolved causes
with guesses based on the UI wording. Package revision details, limitations,
native addresses and evidence are in `notes/client-error-codes.md`.

### Stored-state audit maintenance

`tools/package_destination_map.py` resolves destination map membership for
player spawn tables independently of scenario sensor placements. For example:

```sh
python3 tools/package_destination_map.py --tags "$DESTINATION_TAG_DIR" \
  --destination 81004002 --scenario 80fe00bf --map 7 --map 15 \
  --output "$RUN_DIR/venus-map-spawns.json" --missing "$RUN_DIR/missing.json"
```

Verify requested source blocks before extracting missing tags, then repeat.
The output retains map ordinals/world slices, resource-layer metadata, source
hashes, exact placement arguments and authored spawn coordinates. Layer
activation, loaded collision and safe teleport floors remain separate checks.
Placement initializer `808028fa` also exports `device_group_binding` with the
relative string at+8 as `device_group`. This connects a placed wrapper to names
such as `dg_lowergarden_door`; the name alone does not establish its opening
condition or make the placement origin a safe player landing.
Optional `--scenario` resolves area display names in that scenario's string
bank. Keep the bank scope: identical hashes can name different places in
different destinations. Missing localized strings remain null.
See `notes/static-encounter-reconstruction.md` for the recovered PS3 graph and
the independent Commons native-position check.

`tools/package_havok_convex.py` reads verified extracted PS3 Havok resources
with the exact 32-bit big-endian `hk_2012.2.0-r1` packfile profile:

```sh
python3 tools/package_havok_convex.py <ignored-havok-resource.bin> \
  --minimum-clearance 0.5 --output "$RUN_DIR/local-convex-faces.json"
```

It validates fixups and serialized bounds, decodes convex hull vertices, and
exports upward faces with their local plane, polygon, convex radius and XY edge
clearance. Unsupported classes remain listed in the output; compressed mesh
decoding is outside its scope. Join the owning component and full placement
transform separately. These faces are static landing candidates: collision
filters, body activation, animation, other nearby geometry and residency in the
current loaded map still require independent evidence and an unchanged guarded
trial. Supported moving surfaces can carry a neutral player and fail the
stationarity guard; their authored transform is not a current stationary anchor.
See `captures/rpcs3/analysis/20261008-strike-trials/sunless-static-collision-landings.json`
for the Asylum source joins and bounded validation plan.

`tools/package_terrain_render.py` decodes the constrained PS3 `80801b2e`
mode3 terrain render profile from verified extracted resources:

```sh
python3 tools/package_terrain_render.py <terrain-root.bin> \
  <raw-position-buffer.bin> <raw-index-buffer.bin> --near -437 -730 \
  --minimum-clearance 1 --output "$RUN_DIR/terrain-render-candidates.json"
```

It verifies all six decoded bounds and restarted strip indices, then
exports nearby upward triangles with source bytes, edge clearance and overlap
evidence. Candidate height stays anchored to the selected triangle; only upward
support within `--lod-height-tolerance` (default0.10m) can reconcile detail-level
variation. Standing-band obstructions are flagged instead of raising the point
to another level. This is render support, not collision proof. Other objects,
activation and the required loaded Current remain independent checks. See
`captures/rpcs3/analysis/20261008-strike-trials/undying-terrain-render-candidates.json`.
The importable `footprint_support(triangles, xy, radius, reference_height)` helper
checks coverage across adjoining source triangles. Internal triangle seams do
not reduce the standing area: it clips the complete footprint and checks the
polygon union between every vertex and edge intersection. Missing ground and
surfaces at another height refuse. This is source coverage only; callers still
check headroom, remaining layers and original native ownership/physics guards.
See `tools/tests/test_triangle_footprint_support.py` for dense-ground and hole
fixtures.
Authored offsets may differ from the tile-derived values: verified Trenchway
root `8129a257` has a Y difference of -18 while every decoded endpoint matches
its declared bounds. The reader preserves `tile_offsets` and
`tile_offset_delta` as unnamed metadata; it does not require equality or relax
the bounds check. The independent endpoint fixture and original-reader refusal
are retained in
`captures/ps3/analysis/20261012-the-dreadnaught-first-chasm-terrain/receipt.json`.

`tools/package_static_render.py` follows the constrained PS3 static render
path `80801ac6` descriptor → `808008b4` instance row → `80801ab5` mesh:

```sh
python3 tools/package_static_render.py --tags <verified-tag-directory> \
  --descriptor 8129b05d --near 337.712679 464.740046 --z-range 20 23 \
  --minimum-clearance 1 --output "$RUN_DIR/static-render-candidates.json"
```

It reuses the package array reader, decodes signed16 XYZ with mesh scale/shift
and the full instance matrix, and validates authored finite/ordered bounds and
Z endpoints. Supported position strides are8/12; indices are BE uint16 triangle
lists. Output retains exact source bytes/hashes, selected height and nearby
model obstruction evidence. Use `--z-range` to exclude unrelated levels at the
same XY. Coordinates are in the model-instance frame: join the owning placement
transform separately. Collision, other objects and loaded Current remain
unproved. The Sunless pedestal report retains an exact reader reproduction.

`tools/package_havok_local_convex.py` inspects the recovered PS3
`0x11` local convex stream in Will shape `80ce0a94` and Scourge shapes
`81004c2b`/`8100a11a`. Sections partition all paired records and primitives with
no packed vertices. The primitive proxy selects its paired vertex record and
owning BVH leaf; the leaf AABB supplies the native vertex domain. The earlier
global-domain decoder is invalid even when whole-asset endpoints agree. The
reader rejects malformed trees, mismatched proxies and mixed compressed meshes,
checks every local bound endpoint, applies an explicit
`hkQsTransform`, and recovers supporting hull faces:

```sh
python3 tools/package_havok_local_convex.py <verified-shape-resource.bin> \
  --translation -647.6142578125 -287.01483154296875 95.40437316894531 \
  --rotation 0 0 .9238795042037964 .3826834261417389 --scale 1 1 1 \
  --output "$RUN_DIR/local-convex-faces.json"
```

The [native consumer and leaf-domain fixtures](../captures/ps3/analysis/20261012-local-convex-bvh-leaf-domain/source-contract.json)
retain the exact section, proxy, node and vertex associations. The earlier Will
validator checks a superseded global-domain reconstruction; its coordinates are
not source-qualified by the corrected reader. Actual measured floors remain
separate evidence.

Global endpoint comparison retains the existing absolute tolerance of `1e-6`
or allows at most two adjacent, exact finite float32 values. The
[retained Juncture fixture and regressions](../captures/ps3/analysis/20261014-local-convex-float32-endpoints/receipt.json)
cover the two-ULP rounding difference, larger mismatches and binade boundaries.
Leaf containment and stream guards remain unchanged. Inline `hkpBoxShape`
children remain unsupported; this precision correction does not qualify them
or establish a landing or headroom.

`tools/package_havok_mixed.py` separately decodes the recovered `06010100`
mixed triangle/quad/`0x11` convex profile. Supply an independently verified
resource hash; the reader never computes a replacement expected hash:

```sh
python3 tools/package_havok_mixed.py <verified-shape-resource.bin> \
  --sha256 <verified-resource-sha256> --output "$RUN_DIR/mixed-primitives.json"
```

It retains indexed polygon order, owning BVH leaf domains, complete section
coverage, disjoint triangle/convex storage ownership and the existing `1e-4`
endpoint guard.
A zero-count array without a fixup requires a zero raw pointer and zero masked
capacity. Nonfinite packed-codec fields are allowed only in sections declaring
zero packed vertices; section domains and every decoded vertex remain finite.
The [verified small resources and provenance](../captures/ps3/analysis/20261014-havok-mixed-empty-unused-codec/fixture.json)
and `tools/tests/test_package_havok_mixed.py` cover both cases, malformed inputs,
ownership guards and unchanged boarding output. Pure triangle profile
`06000000`, collision filters, transforms, margins and walkability remain
outside this reader. Decoded geometry alone does not approve a landing.

For a bounded source support query, select declared assets using their authored
AABBs transformed through each owning placement. Placement-origin distance can
exclude a large mesh that actually overlaps the query. Decode only the small
overlapping subset with a qualified reader; AABB overlap itself is neither a
standing face nor headroom proof.

The output is a collision vertex face, without a runtime convex-margin or
player-root-origin correction. Will's first native hop failed strict settling;
these coordinates are not an accepted landing. The source spans and failed
receipt are preserved in `notes/will-sniper-roof-geometry.md` and its fixture.

The same profile also permits odd vertex counts. Each primitive starts at an
eight-byte storage unit; an odd count requires four zero padding bytes, which
are retained separately and never decoded as a vertex. The reader validates
every record start, zero padding, complete stream consumption and all bounds.
Six independent retained Dust resources exercise 68 hulls, including 17 odd
counts, in
`captures/ps3/analysis/20261009-local-convex-odd-count/retained-byte-fixture.json`.
This adds no mixed-mesh, render stride 4/20, collision-margin or landing support.

Within that same stream, three-vertex records are validated and retained under
`bounds_validation.excluded_planar_records`; they are excluded from supporting
face output because their sidedness and runtime margin are unqualified. The
retained `8129e388` fixture has 93 records, with 91 eligible hulls and two such
planar records. Complete stream consumption and authored bounds include all
93 records; malformed padding or degenerate triples still refuse. Actual
other compressed profiles remain unsupported. See
`captures/ps3/analysis/20261012-local-convex-planar-records/retained-byte-fixture.json`.

- `go run ./v2/cmd/d1-fixture-catalog` exports the explicitly named offline demo
  inventory/progression seed from durable capture evidence to
  `v2/internal/investment/demo_inventory.json.gz` (gzip when `-output` ends in
  `.gz`). Run `-h` for output options. It is not part of login or item granting; runtime initialization reads
  the checked-in definition catalog and persists it once.
- `python3 tools/generate_selected_schema.py --elf <retail-1.24-ELF> --output
  internal/bapwire/schema.json` exports structural schema metadata only.
  Its maintained roots are `tools/selected_schema_roots.json`; add newly used
  independent roots there so later regeneration retains them. `--root` adds
  temporary research roots for a one-off export. The checked-in root closure
  includes account, activity, world, inventory, timer and dynamic sensor codecs.
  The shared codec uses native field descriptors to locate optional fields and
  serialize reconstructed records, including nested arrays and dynamic schemas.
  It does not export captured player values.

`tools/generate_quest_selectors.py` augments the public quest/objective catalog
with native 1.24 objective indices from inventory component `80801a06`, array
`808019c3`. Run it after regenerating public quest objectives. Use the active
kind table and item rows from the matching package generation (`0131_4` for
`80a62...`); it rejects hash/count mismatches. It emits per-row source hashes,
not game assets or player counters:

```sh
python3 tools/generate_quest_selectors.py \
  --catalog v2/internal/investment/quest_objectives.json.gz \
  --kind-table <active-80a5f241-row> --rows <extracted-item-rows> \
  --output v2/internal/investment/quest_objectives.json.gz
```

`generate_import_talent_catalog.py` also exports native ability pattern IDs,
used with persisted node/step/roll selections to initialize gameplay abilities.

`generate_gameplay_weapon_stats.py --kind-table <active 80801933 table>
--manifest <D1 manifest SQLite> --rows <coherent patch4 item extracts>
--output v2/internal/investment/weapon_stats.json.gz` exports native weapon base
stat inputs from `80801806.0x20 -> 8080178b -> 8080190c`. It validates item
identity and array headers; public display values must not replace raw gameplay
values. The talent catalog generator also exports `80804628` passive perk indices
from each native property, resolved against stored node/step/random selections.

For build56578, `tools/ps4/weapon_stats.py` separately qualifies the installed
three-weapon raw vectors, complete36-entry stat order, native world13–15 wire
fields and executable Attack consumer. Its embedded source is
`v2/internal/investment/orbis_weapon_stats.json`; `tools/ps4/item_power.py` supplies
the independently qualified creation-level/quality-to-Attack calculation. See
`tools/ps4/README.md` for arguments and the deliberately limited item/input scope.
`tools/ps4/device_controllers.py` independently qualifies build56578 F22 channel
value/applied-revision feedback and source names. Its contract explicitly leaves
authored endpoint polarity, grenade/drop mechanics and door closure unresolved.
With repeated `--tags`, `--world-root HEX` and `--require-targets`, version2 also
qualifies each controller's exact authored instance through the native64-bit
placement identity and resolver. The54-controller Vosik source join is retained
in `progress_logs/ps4-port/roi-raid-vosik-device-targets.json.gz`.
`tools/ps4/roi_raid_vosik_dispenser_contract.py` follows those nine dispenser
targets through the stock kind10 entity-creation handler into the carry and
carried-effect source. It does not manufacture possession, lane or impact.

### Executable quest and mission reward policies

`generate_reward_policies.py` joins the 31 web evidence records, active item and
quest catalogs, the public D1 manifest and active PS3 vendor package rows:

```sh
python3 tools/generate_reward_policies.py --manifest /path/to/world.content \
  --vendor-table /path/to/80a5f24c_ref-8080193b_type-10_subtype-00.bin \
  --vendor-rows /path/to/extracted-vendor-rows
```

The table and vendor definitions must come from investment package generation
`0131_4`. Output is `v2/internal/investment/reward_policies.json.gz`. Native event
predicates are joined by quest objective selector; native sale indices are not
public API sale indices. See `notes/quest-reward-execution.md` for layouts,
coverage, provenance and remaining limitations. Do not commit package binaries.

### Capture-free deployment

Runtime responses use typed state generators and embedded authored catalogs.
The default signed content manifest also uses embedded metadata. No capture
bundle or capture mount is needed; the old runtime-fixture bundler is retired.
Optional validated content overrides and package directories remain supported.
See `deploy/vm/README.md` for required configuration and storage mounts.

`check_container_image.py` verifies capture-free manifest delivery as part of
service startup. On hosts without container-compatible ARM64 binfmt support,
pass `--platform linux/arm64 --qemu-static /path/to/qemu-aarch64-static` using a
standard host-native static userspace QEMU build. The tool mounts it read-only
and runs the image's original entrypoint plus the same smoke-test arguments;
the image and host registrations remain unchanged. The emulator is validation
infrastructure, not a service dependency. CI continues using its QEMU setup.


### Recovering FNV names from server constants

`go run ./tools/fnv-recover` inventories integer and standalone hex-string
literals in non-test Go source under `cmd,internal,v2`. It searches QuickTag's
dictionary with FNV-1/FNV-1a, then searches lowercase identifier fragments and
optional component recombinations with FNV-1. It records source locations,
candidate methods, arguments, dictionary SHA-256, and search-space sizes as JSON.
Matches are preimages, not proof of original names; see
[`notes/fnv-constant-recovery.md`](../notes/fnv-constant-recovery.md).

Keep the decompressed dictionary and bulk results in ignored working state:

```sh
mkdir -p .d1/fnv-recovery
zstd -dq -c .d1/quicktag-src/crates/strings/wordlist.zst > .d1/fnv-recovery/words.txt
go run ./tools/fnv-recover -wordlist .d1/fnv-recovery/words.txt \
  -out .d1/fnv-recovery/direct.json
```

Reproduce the September 15 expanded search (single process, no GPU required):

```sh
go run ./tools/fnv-recover -wordlist .d1/fnv-recovery/words.txt \
  -pairs -1 -triples 1000 -separators '_,,.,-' \
  -prefixes ',g_,s_,b_,av_,gv_,global_,activity_,character_,account_,unlock_,unlocked_,has_,is_' \
  -suffixes ',0,1,2,3,4,5,01,02,03,_0,_1,_2,_3,_4,_5,_01,_02,_03,_enabled,_complete,_completed,_unlocked,_visited,_flag,_state' \
  -out .d1/fnv-recovery/expanded.json
```

`-pairs N` / `-triples N` use the N most frequent underscore components;
`-pairs -1` uses all components. Prefix and suffix options act on whole original
dictionary entries. Empty comma-separated entries mean no prefix/suffix/separator.
Use `-focus 13bde3ae,13bde3af,13bde3ac` to restrict the expensive expanded search
to particular source values. Direct lookup still covers the full inventory.
Use `-roots path1,path2` for a narrower Go-source scan. Pair/triple search uses
reversible FNV state joins; triple prefix-map memory grows with N squared.

Validate the hash vectors, inverse, collisions, source filtering and searches:

```sh
go test ./tools/fnv-recover
```

### Container changelog history

`python3 tools/export_git_history.py .build-history` exports HEAD's complete
commit ancestry into a bare commit-only Git repository for the d1-server image.
Use a full checkout (`fetch-depth: 0` in CI). It refuses existing destinations
and shallow repositories; regenerate this ignored directory when HEAD changes.
Commit IDs/messages/parents are preserved, while file contents, hooks, remotes,
reflogs and credentials are excluded. This repository supports commit traversal,
not checkout, diffing or full-object `git fsck`. No runtime network fetch occurs.

### Inventory website browser regression

`tools/tests/inventory_browser.py` starts disposable real auth/game services
with three fixture Guardians, exercises the inventory page in headless Chromium,
and shuts down both services. It refuses an existing output directory and writes
desktop/mobile screenshots, fixture logs and a result summary there. It does not
use live game accounts or an emulator.

```sh
node --test tools/tests/inventory_model.test.mjs
uv run --with playwright==1.63.0 python -m playwright install --only-shell chromium
uv run --with playwright==1.63.0 python tools/tests/inventory_browser.py \
  --output-dir .d1/runlogs/inventory-browser-test
```

Use `--offline-icons` for deterministic CI without requests to Bungie's image
host; omit it to verify real manifest icons. Linux may require Playwright's
`install --with-deps` for system libraries. The fixture is an opt-in Go test,
`TestInventoryBrowserFixture`, controlled by `D1_INVENTORY_BROWSER_DIR`; normal
`go test ./...` skips its long-running server loop.

The item catalog generator also preserves manifest `icon` and `itemTypeName`
for this page. The manifest and PS3 kind-table join remain unchanged; screenshots
and icon binaries are not embedded in the catalog. See `notes/account-inventory.md`.

The browser test also checks that drag/equip/lock use public Destiny API routes.
The Node suite covers the client-side vault-hop sequence and stops on partial
or ambiguous failures. No private inventory endpoints are required.

### Imported equipment discovery and activity completion flags

`generate_inventory_bucket_unlocks.py ROW --output OUTPUT` extracts equipment
bucket discovery gates from active PS3 `80a5f21e / 80803480` (inventory UI table).
The generated `v2/internal/investment/inventory_unlocks.json.gz` joins runtime flags
to the selected-character source registry at runtime.

`generate_activity_completion_flags.py MANIFEST ACTIVITY_ROW SOURCE_FLAGS_ROW
--output OUTPUT` joins explicit public `completionFlagHash` values to both the
active `80a60d9f / 80801915` activity table and `80a5f249 / 8080189f` source flags.
It generates `v2/internal/investment/activity_completion_flags.json.gz`. Both tools
validate input hashes; pass the active `_4` rows, not similarly addressed `_5`
rows. Neither generator includes game assets or private account snapshots.

### Static bubble resource and sensor inventory

For encounter reconstruction, read `notes/static-encounter-reconstruction.md`
first. `package_sensor_catalog.py --encounter-output <path>` additionally joins
the selected scenario's controllers with geometry and native definitions.
`package_encounter_graph.py --tags <dir> --catalog <full-catalog.json> --root
<hex-tag> --depth 3 --output <path>` follows explicit entity/component edges and
decodes supported conditional patterns, timer actions, AI policies and volumes.
Repeat `--tags`/`--root` as needed; conflicting revisions fail. Supplemental
destination tables use `--placement-table <hex-tag>` and retain unresolved scene
membership. `unresolved` and untyped reference candidates are research leads,
not generated activation policy.

Partially decoded pattern containers retain `unresolved: true` and expose
separate `action_groups` with their payload-relative `field_offset`; traversal
now finds nested dependencies without asserting execution order or timing.
The exporter also follows the relic's `80802b8f`/`808026da` explicit pattern binding
and records `808003c0` performance resource references. Unknown identifiers and
container control fields remain unnamed. Damage components (`80aabd40`) expose
base vitality, section names, ordered category/property multiplier rules and
unresolved typed behavior variants. Property ordinals are not assumed to be
weapon names, and base vitality is not final difficulty-scaled hit points.
Firing-area resource components (`80800633`) expose scoped polygons, triangle
indices and area-set membership. Join AI policies to these sets to locate their
physical destinations; AI bounds are not verified player collision geometry.
See the coverage limits and current
RE targets in `notes/static-encounter-reconstruction.md`.

For deeper static reconstruction, first export the executable's verified native
type index, then pass it to the encounter exporter:

```sh
python3 tools/package_native_types.py --elf "$ELF" --output "$RUN_DIR/native-types.json"
python3 tools/package_encounter_graph.py --tags "$TAG_DIR" \
  --catalog "$RUN_DIR/catalog.json" --native-types "$RUN_DIR/native-types.json" \
  --depth 4 --output "$RUN_DIR/encounter.json"
```

The ELF reader guards the exact PS3 1.24 revision and exports GUIDs, superclass
relationships and native sizes. No emulator or guest write is needed. Component
roots, typed placement argument chains, squad candidate specialization, named AI
inputs/performance categories, expression VM IR and event scheduling links are
exported through `package_component_graph.py`, `package_placement.py`,
`package_expression_vm.py` and `package_event_graph.py`. These modules are offline
analysis helpers, not replacement client interpreters. Unknown payloads stay
explicit; candidate arrays do not specify desired population. See
`notes/encounter-native-semantics.md` for native consumers, exact layouts,
Crota/Devil's Lair contracts and the boundary between package mechanisms and
reconstructed server policy. Independent fixtures are included under `tools/tests/`.

Conditional action `80802a17` exports `operator` from the signed byte at payload
`+8` (0 `all`, 1 `any`). Reading a big-endian word would misdecode native bytes
`01000000` as 16777216; the neighboring bytes have no established meaning. The
original-tag regression fixture preserves predicates and both child branches.

Entity definitions also export `component_bindings`: exact input and output
resource/schema/offset views, component ordinals, and output channel ordinals
from the native `8080054e` wiring table. Join an event's input view to the
expression output, then join the expression input to its native getter. Preserve
`component_resource` separately from the view's `resource`; inherited views can
name different resources in the same component slot. S.A.B.E.R.-2's `boss_phase`
is an independent fixture for this join.

`package_component_graph.entity_interface_exports(blob, guid)` resolves the
entity's separate GUID hash export table. Use the GUID from the verified native
type index, and retain every matching 28-byte export: several components may
implement the same interface. Component inheritance and serialized runtime views
do not enumerate these exports. Join each `interface_metadata` resource to its
native method table before assigning meaning; SABER/Echo charge exports for
`80800568` all have no-op sensed-data methods and do not establish a carrier.
When inspecting static metadata through the native resource pools, negative tag
handles use the signed namespace calculation, preserving bit10 after shifting;
the low 10-bit pool mask is only valid for positive runtime handles.

```sh
python3 -m unittest discover -s tools/tests -p 'test_package_*py'
```

`package_map_approaches.py --tags <destination-extract-dir> --template <hex-tag>
--output <path>` enumerates static object anchors and nearby approach candidates.
Optional `--distance` and `--lift` control the offsets. It makes no memory writes
and does not claim floor/collision validation. Use the existing guarded mission
route helper to validate a candidate, then ordinary movement for contact events.
The Crota lantern example and supported family/pattern meanings are in the note.
Alternatively, `--graph <encounter-graph.json> --sensor <registry:family:index>`
resolves an object's placements or a monitor/trigger's volume sources. Volume
approaches supply XY outside the bounding envelope and retain the vertical
interval; obtain floor Z independently before making a guarded trial route.
Missing geometry and nonidentity transforms remain explicit unresolved results.
The map-derived first-lantern trial is preserved as
`tools/input_examples/routes/crotas_end_static_first_lantern.json`, including
provenance for the initial rejected height and the measured accepted pose.

`package_sensor_catalog.py` reads flat PS3 TTK `tag_meta` extracts and emits
authored slot names, FNV-1 phase-name matches, placement references, sensor
schema handles and source hashes. Runtime scene bindings preserve `resource_groups`
from the three authored resource arrays, including multiple source memberships; do
not flatten them when selecting primary/ambient ownership. Missing provenance is
not a common/all scope. It does not connect to RPCS3 or modify the server. See `notes/package-sensor-state.md` for findings and limits.

When regenerating a roster that selects mission controllers, pass
`--runtime-base <existing-runtime-catalog.json>` together with `--scenario` and
`--runtime-output`. The extractor validates every retained binding against the
complete authored scenario and restores all directly declared group0 resources.
Registry selection must not omit resident startup dependencies. Additional
group1 public populations remain outside the selected roster; existing selected
bindings keep their original ownership. The
[Cerberus dependency fixture](../captures/ps3/analysis/20261010-cerberus-dependencies/README.md)
records the native initialization barrier and exact regeneration boundary.

The encounter graph's squad definitions also export `placement_sources` through
`package_squad_spatial.py`: typed `8080132b` points and `80801465` regions from
squad-root arrays at `+0x24` and `+0x2c`. These sources are separate from member
candidate transforms, which can all be local zero. Region position/radius and
axis/extent have native consumer evidence in `notes/winters-run-spawn-placement.md`.
Remaining fields retain offset-based unknown names. Neither source count nor
member-category count establishes active population, activation timing or an
external placement override. Include the referenced squad definition in the tag
set and traversal depth; a controller name alone will not expose these fields.

Definition `80802324` also exports `proximity_device`: enable state, authored
hold value, query radius, optional volume reference and local position records.
Join its entity's component bindings to find the controlled device. Hold values
use native clock conversion and are not reported as seconds. This local door
behavior is separate from server squad activation; see
`notes/video-encounter-reconstruction.md` for the Iron Line example.

Extract class `8080076e` objects, their placement roots (`808003f6`) and direct
configuration tags (`80800861`) from a coherent active package view. With the
existing tiger-pkg examples and Oodle runtime:

```sh
target/debug/examples/tag_meta <packages> 80cb8165 80cb8167 80cb83df 80cb8685 \
  -v d1_ttk -p ps3 --extract-dir <ignored-extract-dir>
python3 tools/package_sensor_catalog.py --tags <ignored-extract-dir> \
  --object 80cb8165 --object 80cb8167 --object 80cb83df --object 80cb8685 \
  --output .d1/sensor-catalog.json
```

The object-only first pass exposes `placements[].placed_tags` and reports
missing tags. Extract those roots; each supported 48-byte `808003f6` raw tag
has its configuration handle at big-endian offset 12. Extract those referenced
configurations and rerun. Keep the extractor's `<tag>_ref-<class>_*.bin` names.
The optional `entity_placement_tag` points to a separate entity/transform table,
not a sensor parent. Empty patched-out placements are recorded explicitly.

`package_collectibles.py` consumes the full offline scenario catalog and exports
resource/ordinary-chest controller candidates and fixed gold-chest discoveries.
Extract the scenario's `808009a2` entity tables, referenced `80800734` templates,
and their `80800861` components as well as the sensor configurations. Supply
additional flat tag directories with repeated `--tags`; conflicting revisions
are rejected. The export retains component/placement hashes, scene membership,
target tokens, discovery flags and positions. Positions are object origins,
**not validated player landing poses**.

```sh
python3 tools/package_collectibles.py --tags <ignored-extract-dir> \
  --catalog .d1/patrol_world-catalog.json \
  --output v2/internal/bap/content/patrol_world_collectibles.json.gz
```

Repeat for ambient scenarios `80cca6a0` (Earth), `80d5e13d` (Moon), `80ff42f4`
(Venus), and `80d12225` (Mars). Their checked-in exports contain 251 controllers
and 20 fixed discoveries. Rewards and respawn scheduling are separate server
policy; see `notes/world-collectibles.md` for the native field joins and limits.

`package_trigger_volumes.py CONFIG... --output OUTPUT.json` exports named
geometric volumes from selected `80800861` configurations whose component is
`80800937`. It validates the relative array headers and reports family58 keys,
map bubbles, bounds, floor polygons, authored transforms and source hashes.
Restoration `80cd0066` and Warmind `80cb89b6` are verified examples. Select the
configuration reached through the scenario's placement graph; matching a name
in an unrelated scenario is insufficient. These coordinates are geometry,
not safe teleport poses or evidence that a trigger is enabled. The exporter
does not transform coordinates or infer mission prerequisites.

Optionally repeat `--live <saved-sensor-catalog.json>` to compare key, family,
index and both schema handles with existing read-only live registry snapshots.
Out-of-scope, unresolved and ambiguous records remain explicit. The generated
object-only catalog is an inventory of candidates. To produce a scene roster,
extract the scenario, selected scene entries, all three resource-list groups,
and their object/configuration dependencies. Then use the scenario-aware mode:

```sh
python3 tools/package_sensor_catalog.py --tags <ignored-extract-dir> \
  --scenario 80c7a005 --output .d1/tower-catalog.json \
  --runtime-output .d1/tower_sensor_catalog.json
python3 tools/package_sensor_catalog.py --tags <ignored-extract-dir> \
  --scenario 80cb800d --state a38f9d03 --state 1eee6a63 --state 194d9275 \
  --state 439d9d22 --state da43c5ad --state 00bc0bb1 \
  --output .d1/guardian-catalog.json --runtime-output .d1/guardian_sensor_catalog.json
```

The compact outputs match the format embedded under `v2/internal/bap/content/`.
They describe identities and schemas, not activation values. Missing resources,
unsupported placements and conflicting bindings stop scene generation. Keep
raw extracts ignored; normalized metadata and provenance hashes can be tracked.
Runtime defaults are separately annotated in `tower_sensor_defaults.json.gz`.

```sh
python3 -m unittest discover -s tools/tests -p test_package_sensor_catalog.py
```

### Isolated mission servers

Use a dedicated database, trace directory and network namespace/ports for each
trial. The server can start from an empty working directory with its binary and
explicit configuration; capture files are offline analysis/test inputs only.

Include trace preservation in every launcher review, including a return from a
private continuation to the normal server. `v2/internal/bap/trace.go` opens its
output with `O_TRUNC`. Before restarting a launcher, require a fresh trace
directory or a verified immutable copy of the existing complete trace, with its
size, hash and retention locator recorded. Keep any later trace loss explicit;
selected packet windows must not be described as the original complete trace.

Warmind and Restoration first-entry state is generated from typed native
annotations. The validated Warmind object/trigger/squad policy and Restoration
ambient-member policy are unconditional; earlier diagnostic subset switches
have been removed. Scene refresh and checkpoint reconstruction use retained
mission state. See `notes/warmind-mission.md`,
`notes/mission-initialization-review.md` and the historical trial receipts.

Warmind live navigation preparation uses
`input_examples/routes/warmind_mothyards_entry.json` and
`input_examples/routes/warmind_shore_entry.json`. Their coordinates come from
measured Cosmodrome travel; both Warmind variants passed live trials H and I.
Objective interactions and arrival triggers still require their real controller inputs.
Run `rpcs3_mission_route.py validate <route>` before replay. Stop after Mothyards
entry for the actual Sparrow interaction; use Shore travel only after that
objective advances. `warmind_objective_survey.md` describes the single persistent
in-world controller conversation and distinguishes native markers from player
poses. Use `--control` for the isolated run's `rpcs3ctl.py`, and a continuously
updated private trace file for the live selector and bubble guards.

`warmind_private_approach.json` uses the measured first-deck return and three
controller-reached road poses after both amplifier scans, keeping each relocation
below 250 units. It waits 25 seconds per hop, then uses the ordinary strafe/forward
inputs that crossed the private boundary in M. The combined route passed fresh captured-baseline N3 replay. Require
`infiltrate_skywatch`, completed amplifier releases and stable Shore88. Final
verification requires Current72; the route never bypasses the basement door.

`warmind_first_room.json` records M’s combat vantage before the basement door.
Use only after full private72 admission, then inspect actual enemies and fire
normally. The position was observed during genuine combat; fresh N3 guarded relocation replay passed. Neither route writes enemies or mission state.

`warmind_upper_guard.json` is a candidate settled upper-floor checkpoint from
M’s geometry-derived diagnostic placement. The initial post-write posture check
failed during falling; independent later readings found stable camera4/floor.
Fresh N3 replay passed. Before use, verify owned private72, persisted door-open
state and no active lower-room encounter left to clear; never bypass a gate.



`rpcs3_interaction_target.py --key 96268dc5 --index 43` reads a loaded
interaction object's entity position. Run it beside `rpcs3ctl.py` and
`rpcs3_sensor_catalog.py` inside the owned custom RPCS3 container. It checks the
known 1.24 executable, sensor/component layout and stable live owner references;
unsupported layouts fail closed. It does not pause, drive, or write memory.
The result explicitly is **not a safe player landing coordinate**. Use it to
resolve an authored endpoint before ordinary navigation, then record the actual
player prompt pose with `rpcs3_mission_route.py`. Warmind I verified both
amplifiers against their live entities; see `notes/mission-objective-markers.md`.
Offline guards: `python3 -m unittest discover -s tools/tests -p test_interaction_target.py`.

The observer also accepts `--pid <expected-emulator-pid> --port 28012` and
`--expected-config <controller-tag>`. It reports the sensed authority generation
and native live-entity predicate, rechecking those fields and the activity/table
identities. Neither presence nor disappearance alone proves a combat kill.
For the active Crota Oversoul use `--key f8b8a075 --index 3
--expected-config 8108e38a`; index2 is the decorative skybox. The returned
`definition` is the controller config, not spawned entity8108e38b.

Sensor catalog `resource_handle` identifies the parent allocation from the
activity registry's handle/offset tuple; `resource_address` includes that
embedded offset. It is not necessarily an ECS component with a full runtime
handle at header+14. Read-only probes must retain and recheck the registry
tuple, key span, activity registry, controller header and sensor binding rather
than applying the ECS-specific `resolve_component` generation check to it.

`rpcs3_mission_aim.py` can use that independently observed object with its
existing bounded camera/ordinary-fire loop:

```sh
python3 tools/rpcs3_mission_aim.py --host a3950x --container <owned-container> \
  --trace <current-local-trace.jsonl> --selector <current-selector> --bubble 32 \
  --pid <expected-emulator-pid> --owner 0x<observed-full-entity-handle> \
  --object-key f8b8a075 --object-index 3 --object-config 8108e38a \
  --object-generation <observed-positive-generation> --height 0 \
  --fire-seconds 0 --output-dir <new-review-directory>
```

Review the aim-only screenshot before using a bounded positive fire duration.
Aim-only calls (`--fire-seconds 0`) also support the following camera used by
held relics, with the shared actor reader's independent full player-owner check.
In that mode, facing uses the player root rather than the offset following
camera; `--height 0` faces the target root. First-person aiming keeps its camera
origin. The write journal records both the origin and camera mode.
Positive fire durations require first person on every camera tick; changing
camera mode or player ownership stops the operation. Relic attacks remain
separate ordinary controller actions after reviewing the aim.
Synchronize `rpcs3_interaction_target.py` beside the remote control tool first.
Object mode requires all four object selectors and PID, and rejects
`--definition`. Each camera tick rechecks the PID, current activity, controller
key/index/config, exact entity handle, acknowledged generation and live state.
A replacement or disappearance stops input; it never retargets automatically.
Only player camera angles are written. Target state, health and mission state
are not changed. Object geometry has an explicit150m limit; NPC callers retain
their80m limit and existing flags. The shared limits remain height0..6m and
duration0..15seconds. Origins are aiming candidates, not proven collision
centers or safe player landing points. Move ordinarily closer if out of range.
Focused guards: `python3 -m unittest discover -s tools/tests -p test_mission_aim.py`.


### Read-only transition errors under LLVM

Run `rpcs3_transition_state.py` beside `rpcs3ctl.py` in the owned Linux emulator
container. It uses only PINE reads, validates the Unix-socket peer PID and known
Destiny1.24 UUID, and works with running or paused LLVM without changing state:

```sh
python3 tools/rpcs3_transition_state.py --pid <owned-rpcs3-pid> --interval 1 --samples 1800 > <owned-run>/transition-state.jsonl
```

Default is one snapshot; maximum3600 samples, intervals0.1..60s. Stop the
owner's polling process when the trial finishes. JSON contains current/pending
controller stage/error, the bounded recovery latch, and the copied numeric
error/dialog/opaque diagnostic. `stable:false` means the double read or
controller pointer changed; retain it as a partial observation, not a coherent
state. Unchanged initial values are not new errors, and polling may miss brief
changes. No debugger attach, pause/resume, input, memory writes, config reads,
or client patches occur. CLI PID validation currently requires Linux;
`read_snapshot(client)` can be used with an already-owned read transport.
Field provenance and limitations are in `notes/client-error-codes.md`.

The deterministic `rpcs3_tower_setup.py` character checkpoint recognizes the
optional “Join and Conquer” / “Not Now” signup screen by both OCR strings and
declines it with one recorded Circle input. Other screens do not trigger this
action. The Warmind `warmind_room02_entry.json` route records the actual monitor49
crossing; require its native event and spawned13/15, then reinforcement16, before
using the upper-floor checkpoint. `warmind_terminal.json` is a prompt-only
measured candidate; confirm the real prompt before Square. Both routes passed fresh N3 replay, including the actual monitor event and
terminal prompt; interaction still requires ordinary Square input.

Warmind N2 target lookup also accepts the specifically observed entity flag
`0x9e020`. The same Stealth Vandal owner/resource changed from `0x9c020` to this
value during its approach. Its meaning is unresolved; it is not an alive/dead
predicate. `rpcs3_mission_aim.py` shares the lookup's exact accepted values,
while retaining owner, executable, player-camera and distance checks. A visible
nameplate and actual controller damage remain required for combat evidence.
Defeated actor entries can remain in the target table. Neither the inspected
vitality component fields nor raw combat-packet identities currently provide a
verified alive filter; inspect the scene and actual hit/kill responses. See
`progress_logs/2026-09-18-warmind-kill-victim-identity.md` for the bounded negative
identity comparison.

Warmind defense combat checkpoints: `input_examples/routes/warmind_defense_terminal_side.json`
and `warmind_defense_far_stairs.json` contain exact controller-measured N2
poses. Require owned private72 and actual terminal deployment before use; they
do not activate waves or clear enemies. Fresh N3 guarded replay passed for both routes during active wave1. Use ordinary purposeful stick movement between combat targets,
plus real controller damage; camera memory writes do not refresh the native
analog inactivity timer. Exact pose evidence is
`progress_logs/warmind-20260917-evidence/n2-defense-poses.json`.

Warmind `input_examples/routes/warmind_array_firing.json` preserves the measured
array firing position from the generated-objects trial. It passed fresh guarded N3
replay in 15.77 seconds. Require persisted `destroy_array`, all defense squads
cleared and owned private72 before use. Inspect the exposed core and use real
controller fire; the route does not shoot or complete the objective. N3 then
cleared the array with two four-second rifle bursts and verified results52/9/0.
Use Triangle held four seconds for Continue, then verify Orbit and durable reward
delivery. See `progress_logs/warmind-20260917-evidence/n3-completion-receipt.json`.

### Devils' Lair strike survey

For the isolated October 8 strike clients on a3950x, a7950x and epyc2, see
[`strike_trials/README.md`](strike_trials/README.md). It records container
ownership, network/profile isolation, accepted client boot path, lifecycle
commands and the Vulkan setup required by the reusable runtime images. The AMD
host uses `strike_trials/Dockerfile.amd` and `launch_amd_client.sh` with a
separate writable profile, read-only game/firmware and only its render device.
For the AMD client's ordinary Will300 selection,
`input_examples/epyc2_director_select_will_of_crota.d1script` records the
individually verified Director inputs from a settled Solar System map. It
stops on the launch panel; verify the native title and level16 before Launch.
Its complete unattended replay has not been validated.

`input_examples/routes/devils_lair_survey.md` is the in-world task for the
continuous Luna fast/low controller conversation. Use deterministic
`rpcs3_tower_setup.py --stop-at-orbit`, then `rpcs3_strike_setup.py` first.
The survey uses `--objective-survey --navigation-telemetry --camera-mode 4
--bubble 160 --selector-hex 08d0e0f7df0f1087ba8ba80f` with the usual remote
container/control/trace/output arguments. Preserve its thread ID and use
`--resume` after supervised recovery; a reported landmark is not proof of a
world transition. `input_examples/routes/devils_lair_approach.json` stores
measured Rocketyard approach positions for guarded `rpcs3_mission_route.py`
replays. It does not skip combat or assert mission completion.

`input_examples/routes/devils_lair_guard_approach.json` records Z controller
travel through the Lair upper doorway, covered passage and grated descent.
Use it only after current-bubble168 admission. The first seven hops replayed
after a Lair checkpoint; the arena-floor write landed but failed post-write
posture validation under fire. Stop and inspect that receipt/current owner
before continuing with controller movement; do not blindly retry. The final
guard-floor landing is measured but not replay-verified. Guards and Sepiks
still require actual combat.

`input_examples/routes/devils_lair_sepiks_combat.json` stores the measured AC
upper platform used for real Striker damage against Sepiks. Replay it only in
an admitted Lair 168 after the guard objective. It does not enable assistance,
cast supers, or complete the strike. The boss can move out of range; observe
its position and use ordinary movement before further casts. AC replayed this
landing twice, and used the existing arena-lane pose for reinforcement rifle
fire. See `progress_logs/2026-09-20-devils-lair-ac-live.md`.

`rpcs3_super_assist.py` is an opt-in Striker super refill helper for the custom
Linux RPCS3 container and the exact supported Destiny1.24 ELF. It resolves the
living player's component on every observation, rejects other owners/schemas,
and stops across respawn or an invalid camera/identity. Run without
flags to inspect; use `--fill --output <new.jsonl>` for one refill or
`--maintain-seconds 600 --output <new.jsonl>` for bounded repeated refills. It
writes owned energy just below1, allowing the game's next charging tick to
publish full readiness; it does not cast the super or change mission state.
See `progress_logs/2026-09-18-devils-lair.md` for the live repeat-cast evidence.

### Read-only authored squad member positions

Run `rpcs3_squad_targets.py` beside `rpcs3ctl.py`,
`rpcs3_sensor_catalog.py`, and `rpcs3_transition_state.py` inside the owned
Linux custom RPCS3 container:

```sh
python3 tools/rpcs3_squad_targets.py --pid <owned-rpcs3-pid> --key 4c63792c --index 24
```

The helper verifies the PINE peer PID/1.24 executable, loaded squad sensor,
component layout, actor generation, owning squad, and entity generation. It
reads at most 32 squad entries and rechecks identity/lifetime after reading.
A race fails the sample rather than returning a stale target. Absent actor or
entity handles appear in `unresolved`. Entity flags are raw; membership does
**not** prove the target is alive. Entity positions are **not safe player
landing points** and are not qualified against parent transforms or collision.
A live strike placement near an enemy position fell through the floor. The
helper never writes, pauses, calls guest code, or sends inputs.

Offline guards: `python3 -m unittest discover -s tools/tests -p test_squad_targets.py`.
Provenance: `progress_logs/2026-09-18-strike-squad-member-positions.md`.

The Devils' Lair approach route now includes measured Refinery admission and
Ghost deployment. `input_examples/routes/devils_lair_refinery_combat.json` is
an experimental sweep of measured player positions with real Fist of Havoc inputs, intended
only after deployment with the separately enabled bounded super helper. It
never declares a wave finished; inspect live squad reports/objective counters.
Entity-position hints from `rpcs3_squad_targets.py` must not be substituted
for measured player landing coordinates.

`input_examples/routes/devils_lair_refinery_supplemental.json` adds two west
floor positions and the north spawn approach, measured and individually replayed
in trial Q. It preserves the current view to avoid unnecessary camera writes
under flinch. These are optional combat positions, not automatic enemy-clear
assertions; target movement can still require ordinary walking or aimed fire.

`rpcs3_refinery_combat.py` supervises these measured sweeps one hop at a time.
Pass the isolated remote `--db`, exact `--instance`, emulator `--pid` and full
`--player-owner`, the current decrypted `--trace`, and `--execute`; see `--help`
for a complete invocation. Enable bounded vitality/super assistance separately.
It reads persisted progress, retains identity and relocation guards, and stops
on death, disconnect, a failed hop, timeout, or a sweep without progress.
`--in-place-fallback` allows two real super inputs before stopping for manual
aim. It never writes NPC health or mission counters; its success status only
means the Refinery cleared, not that the strike finished.

`input_examples/routes/devils_lair_refinery_exit.json` records the post-clear
red-sign doorway, interior turn, southwest stair approach, and upper catwalk.
It requires an already cleared Refinery. All ten hops passed a full guarded
replay in trials Q and U with the existing view preserved; it ends before the final hallway trigger. It checks bubble
continuity only and does not grant encounter completion or skip a load zone.


`input_examples/routes/devils_lair_blast_approach.json` records the controller-
measured outdoor approach to the visible Walker in trial U. It requires an
already admitted Blast scene and activated encounter. Its seven-hop memory replay passed in trial W after checkpoint recovery
(83.17 seconds); it neither crosses a load zone nor clears the boss.

`input_examples/routes/devils_lair_walker_combat.json` reuses a measured U
player landing beside the Walker and a real super input. The guarded hop
passed in U and W, followed in U by controller combat that cleared the boss.
A second W landing, `walker-open-floor`, records the settled player pose
before the final successful approach/slam; its memory replay is untested.
The route alone does not certify victory. Enable bounded player health/super
assistance separately and verify the fresh squad-clear report afterward.


`input_examples/routes/devils_lair_walker_exit.json` records one settled U
player pose beside the lower shutter behind the defeated Walker. Run only
after a witnessed Walker clear (`reach_lair`). W replay passed13.52seconds; it
ends outside the door and cannot substitute for its authoritative opening.


`input_examples/routes/devils_lair_lair_approach.json` records the confirmed
post-Walker pipe-room, hallway and upper-stair positions from W (14 hops).
It requires the genuine Walker clear and open shutter22. The upper catwalk
step crosses bubble16→168 through ordinary stick input. The upper-stair-room
same-bubble hop passed13.574s; full route replay is not yet verified.
Do not use it to bypass a closed door or infer encounter completion.

Combat routes may opt into `prealign_view: true` per hop. This journals an
angle-only update to the requested view before physics discovery; repeated
supers or flinch can pitch the camera far enough down to fail the standing
height check. It retains activity, executable, source-bubble and expected-angle
guards, never retries a possibly started write, and still requires the complete
physics/ownership/stationary checks before moving. It conflicts with
`preserve_view`. Devils' Lair H passed this path live. The approach route's
regional prompt checks require `uv run` (Pillow).

Optional fresh combat hints for the persistent visual driver: add
`--navigation-telemetry --squad-key 4c63792c --squad-index 38 --squad-index 39`.
The helper batches up to32 distinct loaded squads, saves each observation in
`NNN-squads.json`, and passes the nearest16 candidate positions to Luna.
Omitting `--pid` in the standalone reader uses the tracked RPCS3 PID, still
verified against the PINE peer. Missing observations are reported as unavailable,
never as cleared encounters. Hints do not authorize memory writes or establish
that a member is alive; visual terrain and combat feedback remain necessary.
This mode cannot be combined with `--pause-while-thinking`.


### Combined bounded player assistance

`rpcs3_vitality_assist.py --combined-seconds 600 --output <new.jsonl>` explicitly
combines fixed100x limit maintenance with the existing measured player damage
pool refresh in one loop. It never compounds limits: only the two documented
baselines or already100x values are accepted. Existing `--refresh-seconds`
continues to refresh damage only. Neither mode guarantees survival between polls
or during animation; neither changes enemies or mission state.

Combined mode and repeated `rpcs3_super_assist.py` refills use
`rpcs3_assist_probe.py`: one initial discovery scan, then native resource-handle
resolution on every read. Copy this dependency alongside the two helpers.
The full resource generation, definition/schema, owner, both player entity
references, executable, PID and process start time must remain valid. Compaction
may change the address; respawn or process replacement ends the invocation.
Paused status or validated camera0 suspends writes until the original bounded
deadline (at most600seconds). Only camera4 permits writes; other cameras and
invalid guards fail immediately. During an already owned super-refill loop, a
finite out-of-range energy sample also suspends writes until a fresh validated
sample is available; the receipt records both values. Initial out-of-range or
non-finite samples fail. Values are never clamped and the owner/deadline remain
unchanged. No debugger pause or guest code call is used.

Combined receipts record every observation, including limits, damage fractions
and read duration, plus planned/written batches or suspension/failure. The process
is running, so pre/post guards cannot make a PINE batch CPU atomic. Start a fresh
explicit invocation after respawn and stop old helper processes before replacing
their files. Tests: `test_assist_probe.py`, `test_vitality_assist.py`, and
`test_super_assist.py` under `tools/tests`. See
`progress_logs/2026-09-18-assisted-combat-cadence.md` for the H death evidence and
remaining causality limits.


Assist read-race handling is deliberately narrow: the exact head/root mismatch
seen during trial I may re-resolve up to four times with three50ms waits. Every
attempt rechecks the original PID/starttime, executable and owner generation;
other first-person guard failures and all write failures remain fatal. Camera0
is checked before actor references, because a super can temporarily disagree in
those caches. That mode suspends all writes without inspecting/adopting another
owner; returning to camera4 requires the original complete identity checks.
Combined receipts include `read_attempts`. No write is retried by this mechanism.

An already-bound helper also suspends on a typed disagreement between the two
player-owner caches when entity-table metadata is valid and one full handle
still equals the original owner. This covers a read racing actor relocation or
camera transitions before a write. It does not authorize using either disagreeing
cache: returning to writes requires a complete fresh observation with both
handles, generation, component schema, executable and PID/starttime valid.
Initial binding, invalid table metadata, a wholly different owner, and all
post-write failures remain fatal. Suspension logs a reason and retains the
original deadline. Sync `rpcs3_memory.py`, `rpcs3_assist_probe.py`,
`rpcs3_vitality_assist.py`, and `rpcs3_super_assist.py` together, after stopping
old helper processes; this change does not require a server restart.

### Measured Refinery corridor to Blast entry

`input_examples/routes/devils_lair_blast_entry.json` bridges the cleared
Refinery exit route to Blast admission using nine player poses measured during
Y's ordinary controller traversal. Run only after all three layers clear and
`reach_blast` is active. The first eight hops preserve view in bubble152;
the final pre-boundary hop prealigns South with the existing strict player/
physics guards, then uses a bounded face4/walk4 controller sequence to require
bubble16. Y's actual crossing used face6/walk4; this shorter replay is
**untested** and must stop if heading/admission verification fails. It does not
certify Walker activation or mission completion.

Offline format validation (no emulator access):
`python3 tools/rpcs3_mission_route.py validate tools/input_examples/routes/devils_lair_blast_entry.json`.

### Optional measured Refinery hop ranking

Add `--squad-hints` to `rpcs3_refinery_combat.py` to rank the existing measured
combat/supplemental hops from fresh read-only squad member positions. Existing
`--execute`, exact instance/PID/full-player-owner arguments and bounded
assistance setup still apply. This option needs `rpcs3_squad_targets.py` and
`rpcs3_sensor_catalog.py` beside the remote control tool, and the repository's
local `v2/internal/bap/content/devils-lair_sensor_catalog.json.gz`.

Current stage gate names resolve through the authored Refinery catalog;
persisted-cleared groups are omitted, and stage3e targets only fallen03c.
Member hints may include corpses. They never prove life, progress, or safe
landings: all landing coordinates remain the existing measured player poses.
Ranking favors clusters within a heuristic9m distance with double-weighted
height differences. Unproductive choices rotate through other measured poses;
missing, partial, stale or invalid hints use the original sweep order.

Each hint read validates the same PID/start time/UUID/player owner before and
after the member scan. A fresh persisted-state and connection observation runs
before acting. Death, interruption, new scene epoch/owner, disconnected stream,
failed guarded hop, duration and no-progress stops retain their existing
behavior. Ranking does not retry controller actions or enable health/super
assistance. `supervisor.jsonl` records samples, ranking and fallback reasons.

Offline tests: `python3 -m unittest discover -s tools/tests -p 'test_refinery*.py'`.

Generated Refinery combat hops now use **one normal Square reload, the existing
three-second wait, one super with a brief forward-stick hold, and the existing
wait**. The forward super is bounded to0.3s with x=0/y=-1. `east-step` instead prepends
reload to its existing measured stick/super/wait sequence, also totaling four
actions. `north-spawn` preserves its four-second waits but shortens the source
stationary0.8s super hold to0.3s for the new forward input.
The source measured route files remain unchanged; the generated `hop-NNN.json`
and `combat_actions_planned` journal entry show the actual planned actions.
The four-action validator and per-action live-context checks are unchanged.
Trial V2 returned to Orbit with “Still there?” despite repeated super chords and
one rifle kill, so repeated supers alone are insufficient evidence of idle
activity. Reload plus ordinary movement is a new trial, not a proven inactivity
fix. No separate input loop or watchdog bypass is added.

### Validate package chains before scenario extraction

`verify_package_tag_blocks.py` independently validates D1 PS3 compressed block
SHA1s against the **latest** package table and its referenced patch files. Use
it before trusting decompressed scenarios: an incompatible older patch file can
otherwise produce an all-zero extraction. It reads files only.

```sh
python3 tools/verify_package_tag_blocks.py --packages <merged-package-directory> --tags <tag-ids.json>
python3 tools/package_sensor_catalog.py --tags <flat-tag-extracts> --scenario 80d4c00b --output <audit.json> --runtime-output <normalized-sensor-catalog.json>
python3 -m unittest tools/tests/test_package_tag_blocks.py
```

The tag file is a JSON array of eight-digit hexadecimal IDs. Verification exits
nonzero on a hash mismatch and rejects truncated files/empty entries. The compact
catalog includes original state-array indices, named sensor/schema bindings,
scenario checksums/hash, and hashes of source tags. It contains no serialized
captured state. See `progress_logs/2026-09-26-destination-content-integrity.json`
for the incompatible Cosmodrome chain and validated Moon/Mars/Venus provenance.

### Authored public-world candidates

`public_world_catalog.py` exports typed squad member categories and candidate
entity alternatives from verified manifest-selected tags. It never converts
candidate counts into live population. Each named sibling AI objective also
retains its exact key/index, source hash, selectors and authored policy rows.
An objective with selectors but no policies remains detached at attachment−1;
the solo routing choice uses a policy row index, not its selector number. See
`notes/public-world-ai-routing.md` for the native contract and regression.
Supply the primary extracted tag directory
and independently verified missing definitions:

```sh
python3 tools/public_world_catalog.py --tags MANIFEST_TAGS --tags VERIFIED_DEFINITIONS \
  --scenario 80cca6a0 --output patrol_world_encounters.json --missing missing.json
```

Verify every requested package block with `verify_package_tag_blocks.py` before
extracting missing definitions. Use scenario `80ff42f4` for Venus ambient.
Source hashes are retained per definition. `-world-population-budget` bounds the
local ambient actor budget per scene (default16, maximum256). This reconstructed
solo policy is not retail encounter scheduling. Demand, cleared state and seeds
survive scene refresh and socket replacement within the selected world.

Capture-era activity identity and launch overrides, peer transport experiments,
and file-based preparation gates are removed. Select an authored destination
through the Director and change character level through owned persistent state.

### Offline Guardian dispatch differential audit

Peer connection generation has a separate causal audit:

```sh
go test ./v2/internal/stun -run 'TestRetail(ConnectionCausalResponses|InitialReliableAndAckCausal)' -v
D1_TRANSPORT_CORPUS=/path/to/private/authenticated-corpus \
  go test -tags offlineaudit ./v2/internal/stun \
  -run TestRetailConnectionEncryptedCausalAudit -v
```

The ordinary test uses the small checked-in retail control fixture. The encrypted
audit additionally needs the private keylog and `retail-udp.tsv`; never add keys
to tracked fixtures. It authenticates an earlier local request to select session
keys before comparing ten generated target ciphertexts (control replies, request
retries, initial reliable establishment and ACKs). Initial channel targets also
exercise the production session pump and compare every output it emits. See `notes/peer-connection.md`
for exact coverage and remaining reliable-channel/admission work.

`offline_dispatch_audit_test.go` is an opt-in diagnostic, excluded from server
builds. It drives captured main character selection, Director selection and
activity requests through production handlers, including real successful-write
observers. It never seeds mission authority from reference server messages.

```sh
D1_AUDIT_CAPTURE="$PWD/captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl" \
D1_AUDIT_OUTPUT=/absolute/ignored/path/audit.jsonl \
D1_AUDIT_CONNECTION=1 D1_AUDIT_LIMIT=1200 \
go test -tags offlineaudit ./v2/internal/bap \
  -run TestOfflineGuardianDispatchAudit -count=1 -timeout=60s
python3 tools/audit_guardian_dispatch.py /absolute/ignored/path/audit.jsonl \
  --output /absolute/ignored/path/report.json
```

The default input limit is20;0 attempts the entire selected stream. Output paths
must be absolute because `go test` changes to the package directory. A failed
dispatch retains preceding output and its error. July30 connection1 is the
independent held-out Guardian run. The corpus/provenance and current differences
are in `captures/rpcs3/analysis/20260927-offline-guardian-audit/`.

Reports retain bytes, typed unknowns/presence, packet and record order, generated
enqueue batches and first-drop preceding state. Captured plaintext does not
identify the retail server's internal enqueue batches. Later captured client
inputs are counterfactual after the first output divergence: successful offline
dispatch does not establish client acceptance or gameplay success. Exact retail
profile/history and other main/world inputs remain unreconstructed. The random
owned lease is recorded and mapped explicitly; its derived spawn seeds are not
blanket-normalized. Bootstrap DB timestamps precede the virtual-time bubble.

For the bounded shared admission audit, the separate opt-in diagnostic compares
five independent initial neighborhoods (four Guardian runs and one Tower run):

```sh
D1_ADMISSION_AUDIT_OUTPUT=/absolute/ignored/path/admission.json \
go test -tags offlineaudit ./v2/internal/bap \
  -run '^TestOfflineAdmissionCaptureAudit$' -count=1
python3 tools/audit_selected_admission.py \
  /absolute/ignored/path/admission-before.json \
  /absolute/ignored/path/admission-after.json \
  --dispatch /absolute/ignored/path/audit.jsonl \
  --output /absolute/ignored/path/admission-comparison.json
```

Run the diagnostic in each source version for before/after evidence. It calls
the shared admission helpers directly with captured joins; the companion
dispatch files independently verify the real lease/main/handler path. Repeat
`--dispatch` for independent runs. The report preserves optional fields, unknown
scalars, raw records and sequence differences; it does not normalize the missing
scoreboard reference away. See
`captures/rpcs3/analysis/20260927-offline-admission-audit/README.md`.

For actor/squad retained-state comparison on those same actual-dispatch outputs:

```sh
python3 tools/audit_encounter_publication.py /absolute/ignored/path/audit.jsonl \
  --compact --output /absolute/ignored/path/encounter.json
D1_ACTOR_REFRESH_OUTPUT=/absolute/ignored/path/reset-snapshot.json \
go test -tags offlineaudit ./v2/internal/bap \
  -run '^TestOfflineActorCommandRefreshAudit$' -count=1
```

The report preserves changed S05 record inventories, presence/reset bits,
revision/cursor and strict retained-field differences. Omitted command entries
retain their previous active slot; unknown constructor defaults stay missing.
`--compact` omits unchanged authority publications, and the input hash always
identifies the complete stream. The separate reset diagnostic exercises the
real scene snapshot builder after typed Guardian commands; it is not captured
server state. Inspect it with `sensor_records(..., include_payload=True)` and
`decode_actor_record` from the existing offline readers. Evidence and limits:
`captures/rpcs3/analysis/20260927-offline-encounter-audit/README.md`.

### Offline bootstrap and resource corpus audit

The opt-in `offlineaudit` Go diagnostics exercise current builders/handlers
against independent retail captures without starting a server or emulator.
They write observations rather than asserting whole-payload golden tests.
`tools/audit_bootstrap_report.py` compacts those observations; it never supplies
state to the serving implementation.

Create a text file containing absolute capture JSONL paths, one per line, then:

```sh
D1_BOOTSTRAP_AUDIT_CORPUS=/absolute/corpus.txt \
D1_BOOTSTRAP_AUDIT_OUTPUT=/absolute/corpus-output.jsonl \
go test -tags offlineaudit ./v2/internal/bap \
  -run '^TestOfflineBootstrapCorpusAudit$' -count=1

D1_AUDIT_CAPTURE=/absolute/decrypted_bap.jsonl \
D1_AUDIT_OUTPUT=/absolute/main-handler.jsonl \
go test -tags offlineaudit ./v2/internal/bap \
  -run '^TestOfflineBootstrapHandlerAudit$' -count=1

python3 tools/audit_bootstrap_report.py \
  --corpus /absolute/corpus-output.jsonl \
  --handlers /absolute/main-handler.jsonl \
  --output /absolute/report.json
```

`TestOfflineDirectorHandlerAudit` uses the same capture/output variables and
executes each captured selection in an isolated fresh account. Unsupported
activities remain reported errors. The main bootstrap audit restores only
account/character keys from client C03; it does not infer historical inventory
or history from expected responses. It stops after the first main Director
request. Reference windows end at the next client packet and are not assumed
causal response groups. Static profile/summary/completion comparisons explicitly
substitute reference clocks/identity/sequence; resource round-trips and child
schema coverage alone do not establish generated-state parity. See
`captures/rpcs3/analysis/20260927-offline-bootstrap-audit/README.md` for the
site-to-corpus matrix and remaining differences. Keep bulk output ignored.

### Cross-destination admission corpus

`TestOfflineDestinationAdmissionCorpus` (build tag `offlineaudit`) reads an
absolute-path list in `D1_ADMISSION_CORPUS` and writes JSONL to the absolute
`D1_ADMISSION_CORPUS_OUTPUT`. It labels direct current-state initialization
separately from reference-only unsupported indices and occupied-room history.
`TestOfflineSelectedAccountDispatchAudit` reuses the actual handler/owned lease
harness with `D1_AUDIT_ACTIVITY_INDEX` (default161), existing capture/connection/
limit/output variables, and successful transport observers. Auxiliary leases
must be reconstructed before claiming full multi-stream coverage.

```sh
python3 tools/audit_destination_admission.py before.jsonl after.jsonl \
  --dispatch city-may.jsonl --dispatch city-july.jsonl --output comparison.json
```

This summary preserves strict initial differences and raw later scoreboard
presence/reset data. Complete source audit hashes accompany reduced record
inventories. Corpus, provenance and remaining limits are in
`captures/rpcs3/analysis/20260927-offline-destination-admission/README.md`.

### Offline authored mission scenes and command composition

The opt-in scene diagnostic admits owned selected-account streams, then calls
current scene builders without installing reference authority. It generates
initial, refresh and re-entry publications. The separate effect diagnostic
exercises the common Lair projector with explicit named effects and captures
its emitted command/refresh/re-entry state; it does not simulate gameplay gates.
Run heavy work remotely when local disk is constrained:

```sh
D1_AUDIT_OUTPUT=/absolute/scenes.jsonl go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineMissionSceneAudit$' -count=1
D1_AUDIT_OUTPUT=/absolute/effects.jsonl go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineMissionEffectsAudit$' -count=1
python3 tools/audit_mission_scenes.py /absolute/scenes.jsonl /absolute/cases.json --elf /absolute/EBOOT.1.24.elf --output /absolute/scenes-full.json --summary /absolute/scenes-summary.json
python3 tools/audit_mission_scenes.py /absolute/effects.jsonl --effects --elf /absolute/EBOOT.1.24.elf --output /absolute/effects-full.json --summary /absolute/effects-summary.json
```

The scene manifest is a JSON list of `{capture, connection, frame, name, stage}`;
`stage` defaults to `initial`. Names correspond to the Go diagnostic. The
checked-in corpus at `captures/rpcs3/analysis/20260927-offline-mission-scenes/`
records exact source pcaps, selected frames and coverage limits; adjust working
capture paths after recreating decrypted derivatives. `--elf` reads native
schema descriptors through `offline_schema_record.py`; unsupported dynamic
fields remain explicit errors. Reports preserve resets/presence/unknowns and
sensed tails. Exact-record counts are not a semantic pass rate. Compact reports
include a hash of their full field comparison, never expected server fixtures.

### Offline story completion and retained control state

`TestOfflineDarkWithinLifecycleAudit` exercises owned admission, the durable
Dark Within adapter, actual projectors and queued payloads, persistent reopen
and duplicate-event retries. Its production results timer runs under
`testing/synctest`. Inputs are explicit adapter domain events; this does not
replay historical wire combat or simulate client application.

```sh
D1_AUDIT_OUTPUT=/absolute/dark-lifecycle.jsonl go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineDarkWithinLifecycleAudit$' -count=1
python3 tools/audit_story_lifecycle.py /absolute/dark-lifecycle.jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --elf /absolute/EBOOT.1.24.elf --output /absolute/dark-causal-comparison.json
```

The independent native-descriptor audit reconstructs preceding retail authority
deltas before comparing each generated reset/re-entry snapshot. It separately
checks queued resource parent/character identities and reports persisted awards
and progression. Constructor omissions and unknown fields remain differences;
they are not normalized. Current reward-policy persistence is not retail reward
parity. See `captures/rpcs3/analysis/20260927-offline-story-lifecycle/README.md`
for the single independent completion source, phase mismatch and coverage bounds.

### Sparse mission command publication versus retained authority

`audit_command_publication.py` compares before/after actual-handler Guardian
traces and explicit Lair projector sequences. It independently decodes native
fields, reports raw record sizes and exact retail matches, and reconstructs
retained authority separately. The Lair opt-in audit includes generated initial
scene snapshots so the comparison starts before commands, without reference
state injection. Actor counted arrays retain inactive capacity in this oracle.

```sh
python3 tools/audit_command_publication.py guardian /absolute/before-may28.jsonl /absolute/after-may28.jsonl --elf /absolute/EBOOT.1.24.elf --output /absolute/guardian-delta.json
python3 tools/audit_command_publication.py lair /absolute/before-lair.jsonl /absolute/after-lair.jsonl --elf /absolute/EBOOT.1.24.elf --output /absolute/lair-delta.json
```

Use `TestOfflineGuardianDispatchAudit` and `TestOfflineMissionEffectsAudit` to
produce inputs. Guardian compares actor/squad and objective/performance retained
state at each publication; Lair compares accumulated changes to emitted refresh
and re-entry snapshots. This does not establish retail scheduling, packet
grouping or live acceptance. See
`captures/rpcs3/analysis/20260927-offline-command-deltas/README.md`.

### Native mission application stages

`audit_mission_stages.py` compares captured-input Guardian and actual-projector
Lair outputs before/after S05 staging. It preserves ordered record bytes, stage
headers and contexts, reports final sequence differences, and independently
reconstructs Guardian actor/squad checkpoints. Lair also checks emitted refresh
and re-entry snapshots. Use existing opt-in audit tests to generate inputs.

```sh
python3 tools/audit_mission_stages.py guardian /absolute/before-may28.jsonl /absolute/after-may28.jsonl --elf /absolute/EBOOT.1.24.elf --output /absolute/stages-may28.json
python3 tools/audit_mission_stages.py lair /absolute/before-lair.jsonl /absolute/after-lair.jsonl --output /absolute/stages-lair.json
```

Identical retained fields are not a callback-equivalence claim: each S05 is a
native application boundary. Stages preserve repeated-key and role barriers;
distinct dependent records are decoded together. Dynamic acceptance must still
verify runtime allocation and actual enemies. See
`captures/rpcs3/analysis/20260927-mission-application-stages/README.md`.

### Causal Venus membership/publication audit

The opt-in Go audit restores only preceding captured C03 identity, membership,
global state and client Current/sensor-stream history, issues a real owned
admission, then invokes the selected-account handler. It covers two independent
retail runs. Targets never initialize generation. Run from the repo root with
those tracked capture prerequisites available:

```sh
go test -race -tags offlineaudit ./v2/internal/bap -run '^TestOfflineMembership(CausalTransitions|TargetPackets)$' -count=1 -v
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineGlobalPublicationHistory$' -count=1 -v
```

The first command checks five complete S0b bodies and five complete selected-account
row sets under declared prepare/flush events. Virtual time and joined writer
teardown make the audit deterministic. These events do not reconstruct retail
server dispatch times. The second command reports earlier global and scoreboard
changes, including unchanged repeated S01 snapshots. July30's sparse target still
has a three-context offset because an intervening globals/clock publication window
is not generated. Service-token mapping remains explicit: these passing target
comparisons are not literal encrypted-wire or whole-window equality. See
`progress_logs/2026-09-29-venus-membership-causal.md` for source/check provenance.

The destination admission diagnostic also includes `reference_host` and its
`host_frame`, exposing the decoded S04 `ClockAnchorTicks`. Compare those with
`reference_sensors[].stream.sequence` using the preceding state; the compact
61-admission correlation is in
`captures/ps3/analysis/peer-parity-20260929/admission-clock-corpus.json`.
Scoreboard diagnostics now name the former `Unknown4460` block `ClockReference`
(`Ticks`, `WorldID`), and S02's former `Unknown04` is
`TickIntervalMilliseconds`. Historical reports retain their original field names.

Auxiliary initialization and overlapping source/target attachment have separate
offline diagnostics using real issued leases and literal earlier credentials:

```sh
go test -race -tags offlineaudit ./v2/internal/bap -run '^TestOfflineAuxiliary(InitialPublication|Handoff)$' -count=1 -v
```

`InitialPublication` restores earlier admission state and checks the missing
heartbeat-free initialization: eleven of twelve literal selected-account rows
match, with one explicitly classified world-creation-second uncertainty.
`Handoff` restores prior primary/source/target admissions and membership, then
dispatches target inputs for independent Ishtar80→224 and Patrol56→48 handoffs.
It reports strict target and sensor-record differences; a passing diagnostic
execution does **not** mean wire parity. Its normal flush is a declared event,
not a recovered capture dispatch time. Target records never seed generation.
Neither diagnostic claims full BAP framing/encryption parity. Provenance and
remaining window differences are in
`progress_logs/2026-09-29-auxiliary-initial-publication.md` and
`progress_logs/2026-09-29-auxiliary-owned-scenes.md`.

`TestOfflineAuxiliaryPlayerHistory` is a read-only companion survey of earlier
player initialization, live authority updates, and occupied roster identity:

```sh
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineAuxiliaryPlayerHistory$' -count=1 -v
```

The handoff diagnostic applies each stream's preceding observations and client
authority in order and restores earlier typed player authority/observations.
It still does not reconstruct all shared cross-stream resource and sensed
metadata; that limit must remain distinct from full target-output equality.

`TestOfflineAuxiliaryRegistrationHistory` compares full captured sensor key sets
against the authored global-placement and complete scene sets, with surrounding
Current/Requested history. It is a structural survey, not a generated-byte pass:

```sh
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineAuxiliaryRegistrationHistory$' -count=1 -v
```

`TestOfflineAmbientDepartureAfterMembership` reconstructs July30's earlier
occupied-player snapshots and the connected-mask removal row immediately before
S05 in frame19363. It compares the complete empty-player record. This is a
row-level cutoff, not generation of the same packet's membership removal.
`TestOfflineAmbientObservationIdentity` surveys decoded ambient C06 player keys
against preceding C03 admission identities in the July28/July30 runs.

```sh
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineAmbient(DepartureAfterMembership|ObservationIdentity)$' -count=1 -v
```

`TestOfflineAmbientSequenceHistory` surveys earlier/full sequence-controller
records in June16, July28, and July30 captures. It identifies retained commands
without using a comparison target as generator input:

```sh
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflineAmbientSequenceHistory$' -count=1 -v
```

The later Ishtar handoff diagnostic starts before C20 source abdication and
logs each actual handler's immediate rows plus the declared normal flush.
Known prior input kinds have explicit restoration limitations; unclassified
kinds fail. Earlier S05 sensed buffers are counted separately from live C06
observations. This remains an incomplete shared checkpoint, with complete
output differences reported rather than normalized away.

`TestOfflinePlayerMonitorIndependentInitialRecords` checks complete 191-bit
monitor records from independent June16 and July30 hardware observations. It
covers inactive fresh initialization and an explicit active authority binding;
it is a serializer oracle, not proof that retail activation inputs were recovered.
Ordinary tests separately exercise validated C06, retained world lifetime,
and socket replacement without resetting known live sensed state.

```sh
go test -tags offlineaudit ./v2/internal/bap -run '^TestOfflinePlayerMonitorIndependentInitialRecords$' -count=1 -v
```

### Combat and checkpoint descriptor audit

`audit_combat_checkpoint.py` reads the supplied retail ELF's descriptors and
audits event606 candidates, complete C15 messages, and family4/family40 S05
authority prefixes. It reports ambiguous candidates and failures, preserves
separate logical frame indices, and records input hashes. It does not authorize
combat events or change the server. Type35's 64-bit interpretation is contextual;
S05 sensed suffixes are not part of this audit.

```sh
python3 tools/audit_combat_checkpoint.py \
  --elf .d1/ps3-capture/EBOOT.1.24.ca.elf \
  --output .d1/combat-checkpoint-audit.json \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl
```

The October 3 reference report is in
`captures/ps3/analysis/20261003-workaround-research/combat-checkpoint-audit.json`;
interpretation and native callback/clock provenance are in
`notes/combat-checkpoint-protocol.md`.

`extract_cryptarch_policy.py --vendor-rows <active-PS3-row-directory>
--manifest <world-SQLite-manifest> --output v2/internal/investment/cryptarch_policy.json.gz`
extracts both cryptarchs' authored engram sales and the explicit preservation
loot pool. Inputs must use the validated active package chain; see
`notes/cryptarch.md` for the unrecovered retail roll semantics.

`tools/input_examples/routes/tower_cryptarch.json` is the measured Tower Plaza
Rahool inspection approach for `rpcs3_mission_route.py replay`. From that
checkpoint, the October4 native trial advanced twice with left stick
`(.3,-1)` for2 seconds, then held Square4 seconds to open the cryptarch.

`tools/input_examples/routes/tower_gunsmith.json` records the measured safe
Tower Plaza floor beside Banshee-44. Replay it with `rpcs3_mission_route.py`,
the owned container and current live trace after Tower admission; the normal
identity/physics guards and cropped Banshee OCR remain required. The October15
trial qualified the original approach with `tower_gunsmith_survey.md` and then
replayed the hop after a fresh admission. Square for one second opens the vendor.
Relic turn-ins required Cross held for three seconds on the selected item;
dialog acceptance used a short Cross. Route arrival does not prove a turn-in.

`tools/input_examples/routes/reef_petra_measured_approach.json` records the
stable Reef0 interaction stance measured during the October14 House of Wolves
offer trial. Replay it through `rpcs3_mission_route.py` with the current owned
trace and normal player identity/physics guards. Its bubble-only verification
establishes travel; separately open Petra's **Queen's Wrath** vendor and inspect
the actual offer. `reef_petra_quest_offer.md` records the ordinary approach and
exact Welcome to the Reef text, whose references to Variks and the other NPCs
are quest objectives rather than a different vendor identity.

`tools/input_examples/routes/reef_cryptarch_visit.md` bounds a separate approach
to Master Ives for the Welcome to the Reef introduction. It stops before the
final dialogue action; the supervisor qualifies the actual `0388` request and
quest-counter publication. Vendor proximity or opening alone is not credit.
`reef_master_ives_measured_approach.json` records the later successful standing
interaction pose. Replay still requires fresh owned-player physics and loaded
Reef0; it establishes travel, with the dialogue action verified separately.

### Patrol terminal catalog

`package_patrol_terminals.py` exports primary-scenario Patrol interaction
controllers from the full `package_sensor_catalog.py` catalog and extracted
registered tags. It records sensor identity, map bubble, authored interaction
token, position, and source config tag. Object positions are not safe player
teleport destinations.

```sh
python3 tools/package_patrol_terminals.py --tags <ignored-extract-dir> \
  --catalog <full-primary-scenario-catalog.json> \
  --output <terminal-catalog.json>
```

`package_patrol_missions.py` combines these beacons with selected retail objective,
Ghost object/filter, navigation and interaction bindings for all four planets.
Its input directory contains `<catalog>-audit.json` files from the full package
exporter. The selection table is explicit server policy; package positions and
identities are extracted rather than copied from a traffic capture.

```sh
python3 tools/package_patrol_missions.py --tags <ignored-extract-dir> \
  --catalog-dir <full-patrol-catalog-directory> \
  --output v2/internal/bap/content/patrol_missions.json.gz
```

`input_examples/routes/cosmodrome_patrol_mission.md` is the visual route for
finding a beacon and exercising its objective with ordinary controller actions.
`cosmodrome_steppes_patrol_terminal.json` records the measured terminal approach;
`cosmodrome_mothyards_patrol_combat.json` records two successful combat approaches.
`cosmodrome_patrol_verbal_space_program.json` reuses the measured crashed-ship
approach for the scan assignment. Interact and verify completion separately.
Use these JSON routes with `rpcs3_mission_route.py`, the current trace and normal
identity/physics guards. Observe enemies afresh; reaching a pose does not prove
a kill or objective completion. The latter route's first pose is also near
Mothyards terminal 2, useful for checking that offers return after completion.
See `notes/patrol-missions.md` for supported policies and remaining gaps.

For a private scenario such as Crota’s End, `public_world_catalog.py` also accepts
repeatable `--resource-group` values. The default remains public group1. Use
`--resource-group 0 --resource-group 1 --resource-group 2` to inspect all authored
squad scopes, with tags extracted from the registered manifest package view.
The exported member arrays are candidate alternatives, not encounter spawn counts.

Crota’s End entrance surveys use `input_examples/routes/crotas_end_entrance.md`
and `crotas_end_descent.md`. The measured approach JSON lands outside the plate
volume; ordinary movement must activate it. The separate
`crotas_end_bridge_end.json` is safe only after observing the formed bridge in
the current attempt. Neither guarded hop establishes encounter completion.
See `notes/crotas-end.md` for the current implementation and validation limits.

`crotas_end_abyss.md` guides visual exploration with camera/footing checks.
`crotas_end_first_lamp_active.json` and `crotas_end_second_lamp.json` preserve
measured approaches within an already loaded Abyss. The second was recorded
under melee flinch; level the camera through controller input after hopping.
The third-lamp JSON preserves a subsequently measured southern approach around
the pit and has passed guarded replay after respawn. The fourth-lamp and
fourth-lamp-exit JSONs record ordinary travel; those two landings have not yet
been replay-tested. Direct southward travel east of the fourth lamp's rock was
blocked; the measured exit goes around its west side. Darkness removal, lamp
burnout and combat require separate visual/protocol confirmation.

The fifth and sixth lamp JSONs now preserve measured, replay-verified landings.
Use the fifth lamp's eastern detour in `crotas_end_abyss.md`; the earlier western
route fell into a pit. These routes require a live first-person player in the
same loaded Abyss and all normal ownership/physics guards. They do not reset
spent lamps or prove the exit defense. See the current raid notes for assisted
trial provenance and checkpoint validation status.

The seventh, eighth and ninth lamp JSONs preserve later ordinary controller approaches; their guarded replays still need validation. The visual route explicitly requires periodic objective checks or other purposeful button actions: native gameplay can classify prolonged stick-only travel as inactive. No server or client inactivity policy is disabled.

Crota Abyss route continuation: `crotas_end_tenth_lamp_south_detour.json` passed guarded replay with `preserve_view`; the recorded steep camera pitch must not be reapplied during a position hop. The `crotas_end_twelfth_lamp*.json` routes record ordinary travel around the southern pit cluster and the activated lamp12 approach. Lamp11 was bypassed. See `routes/crotas_end_abyss.md` under `tools/input_examples/` for the failed north/east routes and current visual guidance.

The Crota lamp14 approach is recorded in
`input_examples/routes/crotas_end_fourteenth_lamp.json` and passed guarded
replay with `preserve_view`. Returning does not reactivate a spent lamp.
The northwest gap near(52,-378) blocked the X trial; ordinary travel west
along Y≈-388 passed south of those rocks. These route results do not prove
exit-defense or raid completion.


Crota’s End measured X routes now include
`tools/input_examples/routes/crotas_end_fifteenth_lamp_south.json`
(guarded replay passed), `crotas_end_sixteenth_lamp.json`, and
`crotas_end_abyss_exit_plate.json` in that directory. The exit-plate route
passed guarded replay in AA; the sixteenth-lamp hop remains unverified. North from(17,-379)
was fatal. Southwest from(15,-385) reached the final lamp and exit plate.
Activation is independently confirmed, but the original X defense stalled on
an incorrect stream dependency; these routes do not establish completion.

`tools/input_examples/director_select_crotas_end_headless.d1script` opens the
normal raid card from the centered Solar System map; follow it with the shared
`activity_card_launch_headless.d1script`. AA repeated the selection and its
expected Director selector. `tools/input_examples/routes/crotas_end_abyss_defense.md`
is the visual route for the exit defense/crossing. Run its timed defense without
`--pause-while-thinking`, and independently check server state before crossing.

Player-assist observations also suspend if a super changes from first-person to
following camera during a read, after rechecking the same owner. They return no
writable state from that observation and retain the original bounded deadline.
An unchanged camera or changed player lifetime still rejects the observation.

The raid route `crotas_end_abyss_bridge_start.json` records a measured approach
to the generated Abyss bridge. Replay requires formation in the current attempt;
its saved pose precedes the first moving segment and is not a crossing pass.
Visual driving stops the remaining action batch when heading control reports
that it did not reach its target, so a failed turn cannot trigger a dependent
walk. `face` has its own bounded convergence budget, separate from raw camera
stick pulse limits.

`crotas_end_abyss_bridge_midpoint.json` and
`crotas_end_abyss_bridge_far_landing.json` record additional measured crossing
positions. Both require the bridge to be formed in the current attempt. The
midpoint write applied in AB8 but failed post-write verification when restoring
a sharply downward view; it now preserves the settled current view. Never retry
an unverified write without inspecting its journal and actual player state.
The far landing passed guarded replay in AC; ordinary movement then passed
the previously sealed door.
These routes support section-by-section validation, not a continuous encounter
completion claim. Use ordinary camera input to inspect new geometry beyond them.

`crotas_end_abyss_exit_approach.json` records AC’s measured position just before
the phase-exit volume. Use it only after the bridge is formed and the door is
open, then walk south to generate the actual exit contact. Guarded replay passed in AD. `crotas_end_lens_bridge.md` covers visual exploration after
confirmed Current32; its package coordinates are orientation hints, not safe
teleport positions.

`crotas_end_lens_near_plate.json` records the measured AD central-plate pose.
`crotas_end_lens_poison.md` scopes native poison entry/exit inspection; the
supervisor must correlate effects with health and position.
`crotas_end_lens_west_bank.json` records a stationary AK overlook, not a safe
onward crossing: an eastward step from that rim caused a death. Its guarded
replay remains unverified.
Use it only in Current32 after the native Lens load settles; its first guarded
replay is pending. Landing on it may activate the plate, so use ordinary
movement when testing activation itself.

The visual driver and mission-route guard identify a reconnected primary by
an accepted same-service-token admission after the original transport becomes
silent. An explicit activity leave still terminates the route; unrelated
world-host connections do not replace its primary. A running route remains
pinned to its connection and must be restarted after a reconnect.

`package_encounter_graph.py` now exports damage-section responses and their
explicit entity edges, packed shield-section records, and firing-area polygons
with AI set membership. Damage response2375 identifies the native force-death
bit while preserving unknown flags; response2461 identifies the retained
child slot and damage-instigator attribution, preserving its unknown first
word. This distinguishes destruction from an attached visual effect.
Response exports now name `vitality_threshold`, `crossing_direction`, and
`once_per_component`; the authored name alone does not determine direction.
Shield records expose signed `processing_priority` (higher values run first)
and a separate local `section_index`. Attachment2291 names the
`use_damage_instigator` attribution flag; its attachment target remains the
damaged entity.

To inspect a restoration impulse, pass its extracted tag with `--root`, for
example `--root 8108e520` with the ordinary `--tags`, `--catalog`, and `--output`
arguments. Config class80aac3a2 exports `damage_impulse.behaviors`; variant
80802976 names `body_amount`, `shield_amount`, mode eligibility, and optional
unused-body carry into shield restoration. These are restoration amounts,
converted through the effective section vitality scale and maximum clamp by
the native consumer, not final damage or fixed percentages. Result flags4/8
retain their native bit names because their broader presentation semantics
remain unknown. Unsupported variants preserve schema/offset and `unresolved`.

The native808027b5 timed modifier's lifetime is documented, but its general
composition path inside80802698 is not yet structurally exported. The exporter
does not discover it by scanning for class words or assume Crota's embedded
offsets apply to other modifiers. Use the durable native contract for that
remaining manual inspection.

These outputs separate authored geometry and routing
from reconstructed server quotas. See
[static encounter reconstruction](../notes/static-encounter-reconstruction.md)
for resource layouts, independent fixtures and remaining semantic limits. AI
polygons are candidate inspection locations, not verified player landing points.

`tools/input_examples/routes/crotas_end_hall_approach.json` records a player
landing measured after walking through the open Bridge exit. Walk north into
the mapped Hall entry volume to exercise the trigger; the route itself does
not complete an encounter or preserve the timed chest. See the October7 Crota
completion log for the Bridge-entry fixture and assisted combat provenance.

`crotas_end_hall_exit.json` records the far side of both Shrieker barriers,
before the ordinary pit descent. `crotas_end_council_approach.json` records
the lower entry corridor after that descent; walk east across the Council
start volume. Both routes use measured player landings, not actor coordinates.
The 250-unit hop guard still applies: use the Hall approach as an intermediate
landing when starting at the Bridge entrance.

The `crotas_end_council_left_entry.json`, `left_inner.json`,
`right_outer.json`, and `right_inner.json` routes (each with the
`crotas_end_council_` prefix) record measured upper-hall landings. They shorten
repeat combat trials after ordinary stair and corridor exploration. The inner
landings stop on the approach side of the boss-room barriers; reaching them
does not prove a gate opened. Resolve each live enemy's identity again before
using the bounded aiming helper, and use ordinary attacks to earn progression.


`package_encounter_graph.py` also decodes player spawn tables80800701 into
`spawn_points` (80800500 rows,48 bytes), including orientation, position and
named group. Find the table reference in the map's808003de placement argument,
extract that registered resource, and pass `--root <tag>` with the ordinary
catalog/tag arguments. For example, Moon raid Lens810b06ff references810b0724;
its Hall and Finale groups differ from the map's default Bridge spawn. These
points feed native safe-spawn selection; exporting them does not establish that
an arbitrary direct teleport is safe. See
`notes/static-encounter-reconstruction.md` for the lifetime override contract.


`tools/input_examples/routes/crotas_end_finale_chalice_approach.json` records
verified lower courtyard floor near the Chalice. It does not teleport onto the
Chalice pedestal or Crota's upper platform. Use
`crotas_end_finale_interactions.md` for the bounded visual interaction survey;
Square pickup was accepted natively, but this alone does not prove health
regeneration or a boss-damage window. Keep one controller conversation per
emulator lifetime and record new safe platform poses before replaying them.


`tools/input_examples/routes/crotas_end_finale_upper_platform.json` records a
grounded Crota platform approach reached by walking east from the left Council
hall, south around the corner, then southeast up the wide ramp. This avoids the
lower courtyard jump. Guarded replay passed in an inactive Finale checkpoint;
active enemies can occupy the platform, so inspect the live scene before reuse.
Arrival does not establish shield damage, sword damage, or completion.

`tools/input_examples/routes/crotas_end_finale_crystal_approach.json` records
an observed native Finale checkpoint arrival west of the crystal. After a
guarded replay, walk north, east and south around the crystal to reach the
gather volume; direct eastward movement collides with it. Reaching this pose
is not proof that summoning started: check the gather report and encounter state.

### Native ammo pickup observation

`rpcs3_ammo_pickups.py` follows the native ammo subsystem's component list
over read-only PINE. Run it beside `rpcs3ctl.py` and
`rpcs3_transition_state.py` inside the owned custom Linux RPCS3 container:

```sh
python3 tools/rpcs3_ammo_pickups.py --pid EXPECTED_PID --limit 256
```

It validates the executable UUID, Unix-socket peer PID, ammo interface,
indirection pool, full component/owner generations, and finite positions.
Output includes ammo slot/type, remaining pickup fraction, resource handle,
owner and position. `stable:false` means the list/table/counts changed during
observation; repeat a read before relying on it. Ownership changes and cycles
fail explicitly. There are no pause, input, guest-call, inventory, or memory
write operations. Positions identify drops, not safe teleport landing points.

The pool's24-byte stride describes an indirection slot, not a pickup body.
Runtime ammo type can override the authored definition at creation; do not
classify by a model or tag alone. Slot0 was independently confirmed by native
primary drops and the PRIMARY AMMO FULL HUD; slot1 was confirmed by ordinary
special pickup with +18 HUD. Slot2 is the native heavy-weapon binding; a sampled
empty ground list does not establish that the weapon has no loaded ammunition.
Native consumer
and layout evidence are in
`captures/ps3/analysis/20261007-encounter-workflow/native-ammo-pickups.json`.

`rpcs3_weapon_ammo.py` inspects the current player's three equipped weapon
slots and follows each native weapon-state/magazine binding. It reuses the
existing read-only owned-component discovery and full resource-generation
checks. Run from the same Linux tooling environment:

```sh
python3 tools/rpcs3_weapon_ammo.py --pid EXPECTED_PID
```

Output separates `loaded`, `reserve`, `magazine_capacity`, and
`total_capacity_stat`. The Finale observation had one loaded rocket with zero
reserve, despite no heavy pickup remaining in the sampled ground lists.
The observer checks player ownership before and after the sample, both entity
and component generations, magazine schema/parent relationship, and unchanged
equipment bindings. It rejects unexamined magazine compositions. Counts can
change during gameplay; this is a read-only observation, not an ammo refill or
proof of a particular drop's collection. No server policy depends on these
tooling offsets.

`rpcs3_ammo_assist.py` is the separate opt-in reserve refill helper for the same
supported custom Linux client. It reuses the complete owned selector → weapon →
magazine chain, full generation checks and player-lifetime probe. It writes only
reserve counts up to the observed total capacity minus loaded rounds; magazines
still require normal reloads. It neither fires weapons nor changes mission state.

```sh
python3 tools/rpcs3_ammo_assist.py
python3 tools/rpcs3_ammo_assist.py --fill --output "$RUN_DIR/ammo-refill.jsonl"
python3 tools/rpcs3_ammo_assist.py --maintain-seconds 120 \
  --output "$RUN_DIR/ammo-maintain.jsonl"
```

Maintenance is bounded to600 seconds and suspends writes during supported
camera transitions. Firing/reloading between the two pre-write samples also
suspends that refill without writing; the next iteration takes a fresh sample.
A changed owner, equipment race, or uncertain write stops
the helper; inspect its journal before restarting. Each write requires a new
receipt path. Stop it on trial teardown, and disclose ammo assistance alongside
health/super assistance in validation records. Static tests cover refill versus
loaded rounds, stale ownership and partial-write failure. Native reserve refill,
normal primary reload and actual firing passed in the Pits trial; see
`captures/rpcs3/analysis/20261008-strike-trials/guarded-ammo-refill.json`.
Maintenance and other weapon reloads remain separate validation cases.


### Decode ordinary Director checkpoint intent

`python3 tools/decode_service_select.py <decrypted_bap.jsonl>` decodes client
BAP `0006` service-select requests, including the requested activity index and
signed checkpoint ordinal (`-1` fresh start). Native internal
`request_activity_host` kind8 uses this special wrapper; scanning selected-account
C08 kinds misses it. The decoder checks both bounded wrapper variants, shares
the peer tool's8080198e descriptor decoder, and leaves the remaining host schema
uninterpreted. See `notes/packet-structs/0x06-0x07-service-select.md` and the
hardware `director-service-select-survey.json` for independent checkpoint0 and
fresh-start evidence. It only inspects files and does not mutate server state.

### Generate installed strike identities

The installed PS3 Activity-node research matrix is the source for the typed
server alias catalog:

```sh
python3 tools/generate_strike_activity_catalog.py \
  captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json \
  v2/internal/bap/installed_strikes_generated.go
```

The generator validates the source table fingerprint and the70 unique node and
selection identities. It emits identifiers, scenario references and descriptor
categories, exact base initializer selections and per-node variable overlays.
`--initializers` defaults to the adjacent tracked
`activity-variable-initializers.json` research catalog; it supplies typed
declarations using the recovered native conversion. Missing resource lists,
unknown value kinds and conditional overlays fail generation. The output
excludes newer public-manifest level labels. Mission factories
explicitly register only implemented variants through `registerInstalledStrike`.
The catalog itself does not enable gameplay, unlock accounts or infer a rotating
modifier schedule or checkpoint/reward policy. See `notes/strike-reconstruction.md`.

### Inspect Director discovery and presentation gates

`package_director_groups.py` exports class808017ae group members and ordered
state expressions, including a different gate that may leave a visible map
icon grey even when Activity-node admission has no simple requirement:

```sh
python3 tools/package_director_groups.py --tags-dir "$TAG_DIR" \
  --unlock-sources "$SOURCE_MAP" --node 294 \
  --output "$OUTPUT_DIR/director-groups.json"
```

First verify the selected package blocks with `verify_package_tag_blocks.py`.
Supply the extracted80a5f249 mapping as `SOURCE_MAP`; its account history,
account offers and character history stay separate. Repeat `--node` to select
several activities, or omit it for all groups. Output records resource hashes,
record offsets, postfix opcodes and exact source slots. Optionally pass
`--objectives <extracted-80a5f242>` to annotate flags enabled by owned incomplete
objectives, including the ordinary Sunless/Shield/SABER discovery quests. This
keeps objective-definition indices, value selectors and runtime flags distinct.
Other unmapped flags remain unresolved: source-less does not mean global
availability, since native computed conditions also lack persistent slots.
No account data is modified.
See `notes/director-unlock-tables.md` and the independent Crota/Echo joins in
`captures/ps3/analysis/20261008-strike-inventory/director-discovery-gates.json`.

### Summoning Pits launch and gate survey

`input_examples/director_select_summoning_pits_headless.d1script` selects the
ordinary level10 strike from the settled Solar System map at1280x720. Follow
it with `activity_card_launch_headless.d1script`. The ordinary matchmaking
window still applies before a solo launch.

Once in-world, `input_examples/routes/summoning_pits_gate_approach.md` supplies
the Luna visual driver's Hellmouth-to-gate survey. Record the real approach
pose before deploying Ghost; reaching the gate is not encounter completion.
A persistent blue Level Up tutorial on the unlocked account is separate from
loading and does not prevent normal movement.

`input_examples/routes/summoning_pits_anti_camp_review.md` bounds an optional
upper-platform survey from the measured arena rifle floor. Its October16 route
reached lower terrain only; matching the upper monitor's horizontal bounds
does not establish its vertical occupancy or a safe upper landing.

The encounter graph's `activity_points` output decodes scoped family44 HUD
waypoints from component `808008b0`, preserving exact names, map ordinals and
transforms. Use it to generate objective targets; these positions do not prove
a safe teleport landing. See `notes/static-encounter-reconstruction.md`.

The encounter graph's expression component output separates `writable_names`
from `native_input_names`, each resolving a scoped hash pair to a channel.
`writable_slot=-1` marks a channel without a retained writable vector slot.
Use these indexes before constructing actor argument commands; matching a
channel's name alone does not prove that it accepts writes.

### Nonlethal enemy vitality preconditioning

`rpcs3_enemy_vitality.py` is an explicit one-shot diagnostic for the custom
Linux PS3 1.24 client. It defaults to read-only inspection. Supply the exact
extracted entity and damage-component resources, current full entity owner,
and emulator PID:

```sh
python3 tools/rpcs3_enemy_vitality.py \
  --entity-tag <entity_ref-80800734_type-10_subtype-00.bin> \
  --damage-tag <component_ref-80800861_type-10_subtype-00.bin> \
  --owner <full-owner> --pid <rpcs3-pid>
```

The entity file has root `80800906`; its component array binds the damage
resource. Class `80800861` is a generic component wrapper, so that filename
alone does not identify damage. Select the uniquely bound component whose
runtime view is `80aabd3f` and definition view is `80aabd40`, as decoded by
`package_component_graph.layout`. Other components with the same wrapper class
must be rejected. Six ordinary Cinders/Will enemy bindings already pass the
unchanged validator; see
`captures/ps3/analysis/20261009-ordinary-enemy-vitality/layout-contracts.json`.

After reviewing that observation, an explicitly authorized trial may add
`--remaining 0.01 --output <new-journal.jsonl>`. The tool derives the named body
pool and serialized storage layout from those resources, requires an exact
entity/component binding and live generation, and lowers only the authoritative
and local body remaining fractions. It rejects zero, healing, dead targets,
player targets, shield aliases, changed ownership and changed pre-write values.
All other pools must remain unchanged on readback. No failed write is retried.
The printed plan and journal include the actual addresses and values before the
single write batch. Source hashes and the process lifetime are retained.

For an explicitly authorized weak-point mechanic check, `--section c172fc31`
selects that exact authored section name instead of the body. It must uniquely
bind a valid kind-0 vitality pool, with no other section aliasing that pool.
Missing, ambiguous, shield and other section kinds are rejected. Both selected
storages must remain positive and decrease while the body remains alive; all
other pools must be unchanged after the write. For the Shield Brothers Goliath,
the exact engine name/kind/pool bytes are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/shield-tank-engine-section-storage.json`.
Use positive near-break preconditioning followed by actual attacks to cross
the part's native damage response. The body-only default is unchanged.

These raw storage writes bypass native damage-response callbacks and dirty
notifications. They cannot validate skipped health gates. Use ordinary attacks
to cross each mechanic under test and deliver the final hit; verify the native
terminal report and durable reward independently. Disclose preconditioning in
trial evidence. This is not a server option or a gameplay completion mechanism.
See `captures/ps3/analysis/20261007-encounter-workflow/crota-body-vitality-storage.json`
for the native storage evidence. Unit tests cover nonlethality, shield preservation,
stale observations and uncertain write outcomes.

### Ordinary Undying Mind courtyard route

`input_examples/routes/undying_mind_ordinary.md` describes the ordinary
Director303 visual trial.
`input_examples/routes/undying_mind_lower_open_floor.json` records the measured
open combat floor reached by ordinary movement in trial3. Actual rifle combat
worked from it, and its exact guarded hop passed on the next ordinary launch.

`input_examples/routes/undying_mind_lower_courtyard.json` provides a guarded
replay target within lower-garden bubble104. Its guarded live replay passed
during the third defense wave. Use `rpcs3_mission_route.py` with the owned client,
current trace and a new output directory. Arrival does not clear any squads:
actual combat reports and authored cohort exhaustion must advance the waves.

`input_examples/routes/undying_mind_lower_exit.md` is a bounded visual survey
from the cleared lower defense's exit-side authored spawn. It includes measured
obstructions and supports navigation telemetry through `rpcs3_visual_drive.py`.
It is exploration guidance, not a validated map-transition route or strike pass.
`input_examples/routes/undying_mind_lower_exit_approach.json` now provides the
validated alternative authored approach spawn beside the exit corridor. Its
`observed_controller_sequence` is documentary metadata for the manually driven
lower-to-upper crossing; the route helper executes only the guarded approach
hop. The crossing was confirmed by native scene200 and server upper-residents.

`input_examples/routes/undying_mind_upper_approach.json` preserves authored
player spawn1d9e6fd1, which passed guarded landing after that crossing. It is an
approach point, not proof of upper-garden population or completion.

For the finite Darkness recovery check, use
`input_examples/routes/undying_mind_darkness_enemy_death.md` with the usual
Luna fast/low objective survey after actual Current200. The qualified lower
courtyard then `undying_mind_lower_boundary_floor.json` keep each relocation
within the existing250-unit guard; a direct default-spawn-to-boundary hop does
not. From the measured boundary floor facing angle0, ordinary left-stick
x=-1 for2seconds crossed104→200. After fresh ownership settles,
`undying_mind_upper_bottom_floor.json` reaches the nearby existing attackers.
The scoped candidate6 trial accepted one actual enemy death, native restriction
clear/rearm and ordinary control after retry; its exact evidence and historical
earned-prefix assistance are in
`progress_logs/2026-10-17-darkness-implementation/strikes/native-undying-run2/`.
The separate `undying_mind_darkness_death.md` fall survey found enclosed walls;
it does not establish a qualified fall-death route. Native status sampling uses
`rpcs3_respawn_state.py`; set `RPCS3_RUNTIME_LOG` to the owned profile's actual
log when it differs from the helper's cache default. A new Current report can
precede actor readiness, so retain the normal actor/physics guards.

`input_examples/director_select_undying_mind_headless.d1script` selects ordinary
Undying Mind303 from the Mars map immediately after the shared Mars-selection
script. Inspect the card for **The Undying Mind, Level20** before Launch. The
recorded pad durations are bounded navigation aids; compilation/menu frame rate
can change their landing, so the script does not claim automatic acceptance.

Before diagnosing an empty encounter after a zone crossing, run
`rpcs3_sensor_catalog.py --require-initialized --output <survey.json>` beside
RPCS3 in its container. It preserves the read-only survey and exits nonzero if
any currently loaded sensor still awaits initial authority. Player readiness
alone can precede native001df358's all-sensor initialization barrier; inspect
pending identities before spending time exploring or changing encounter logic.
A transient failure while loading calls for a later read, not a memory write.

`package_encounter_graph.py` follows holder definition `80800740`'s entity
resource at definition-view offset `+0x44` and emits a `holder_entity` edge.
This makes status/debuff attachments reachable during recursive export. For
example, Blighted Chalice's eight miasma holders bind `80d57713`, while its
regeneration holder binds `80d57714`. The adjacent `+0x40` word is not an entity
tag. Authored volume/filter names identify spatial relationships; activation
and clearing policies require separate evidence.

The encounter export also follows definition `808028b6`'s activation pattern
at `+0x34` and its typed `80802721` periodic rows, preserving their authored
intervals separately from event durations and attached entity lifetimes. The
Blighted Chalice fixture distinguishes a paused3.5-second countdown, a1-second
rate-only start poll and a separate3.7-second sustained action. See
`captures/ps3/analysis/20261008-blighted-chalice/shadow-touched-pattern-contract.json`
for native consumer offsets and the partial attachment graph. These edges do
not establish the server's filter recipients or repeated regeneration cadence.

The focused Chalice status validator checks retained raw placement, timing and
identifier-receiver fields without requiring local package binaries:

```sh
python3 captures/ps3/analysis/20261008-blighted-chalice/validate_status_policy.py
```

Its `status-policy-review.json` / `status-policy-native.txt` companions prove
that regeneration trigger0 runs its3.7-second sustained wait before the
restoration child. They preserve the source associations used by the explicit
server passage policy, with original authority activation/reset limits. See
`notes/blighted-chalice-status-policy.md`; validator success is not native
status or gameplay acceptance.

`package_compiled_ai.py` exports a compiled AI resource's selected graph,
runtime traversal slots, conditions and sustained/entry/exit action records:

```sh
python3 tools/package_compiled_ai.py <compiled-ai.bin> --graph 107 --output <ai.json>
```

Graph-local node references use child-first traversal, including distinct
instances of a repeated authored node. Predicate operands are limited to arities
verified in the native consumer; unknown opcodes expose a labelled storage
preview. Adjacent argument-pool words do not establish a timer or operand count.
The independent Echo slice in `tools/tests/fixtures/echo-compiled-ai-slice.json`
records source hashes and native consumer addresses. This exporter preserves
scheduling evidence; it does not simulate AI or establish a damage window.


`input_examples/epyc2_director_select_sunless_cell.d1script` is the measured
AMD1280x720/30fps Solar System→Dreadnaught→ordinary Sunless Cell level36 menu
selection. Begin only on the settled centered Solar map after destination
reveal popups. It stops on the reviewed activity panel; Launch remains a
separate bounded controller action after checking the title and level.

`input_examples/epyc2_director_select_shield_brothers.d1script` uses the same
settled Solar map and stops on ordinary Shield Brothers level36. Its measured
Mausoleum/Hold travel remains separate from this menu selection. Inspect the
title and level before pressing Launch.

`input_examples/routes/sunless_founts_west_combat_approach.json` reuses the
Current0 authored west-room spawn that passed two native guarded relocations.
It exposes the real Wizard room and staircase; it establishes travel only.
Check each required Wizard cohort, actual attacks and earned gate opening
separately. Native limits and source joins are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-native-approaches.json`.

The combined player vitality helper (`--combined-seconds`, maximum600seconds)
uses one bound `OwnedComponentProbe` for fixed100x limits and damage refresh.
A prewrite change between a supported baseline and its own fixed100x limits
discards the complete observation and permits at most four fresh guarded reads.
Unknown limits, a different owner/lifetime, or any possibly applied write failure
still stop assistance. The native transition and super-camera suspension proof
is `captures/ps3/analysis/20261009-dreadnaught-trials/vitality-known-limit-native.json`.

`input_examples/routes/sunless_founts_upper_passage.json` reuses the actual
grounded west Wizard-room upper passage after two independent native settling
checks. It requires loaded Current0; real attacks and all three current-generation
Wizard clears remain necessary to open the Founts exit.

`strike_trials/prepare_expansion_offers.py` prepares a new SQLite copy for an
explicitly authorized fully unlocked disposable account. It enables the exact
installed expansion offer slots222/223/248 with packed value3, preserves all
other entries/accounts/table contents, and checks integrity and foreign keys.
It requires an existing complete trusted offer baseline and never edits the
source DB. See [the strike trial setup](strike_trials/README.md) for stopped
installation, fresh account publication, and optional clean-runtime checks.
Offer223 is House of Wolves; enabling TTK at248 alone does not admit Shadow Thief.

The existing `v2/cmd/d1-strike-quest-setup` command also prepares the independently
bound incomplete story steps `38913` (The Coming War), `39105` (The Dark
Beyond), `38915` (Cayde's Stash), and `39107` (The World's Grave), using the same
`-db NEW-copy.sqlite -account ACCOUNT -character CHARACTER -kind KIND` arguments.
It grants an absent owned quest or initializes
an existing owned item at objective zero through `GrantItem` and
`ApplyQuestProgress`. It rejects foreign, ambiguous or already-earned state;
these story additions change no unlock flags or native questline scalars. Preserve
the stopped original and compare all table/selected-reference changes before
fresh authentication. [The source/check receipt](../captures/ps3/analysis/20261010-story-incomplete-quest-setup/source-validation.json)
and [Coming War clone delta](../captures/ps3/analysis/20261010-coming-war-source/starting-quest-setup.json)
separate this explicit starting setup from actual mission completion.
The [Cayde's Stash binding](../captures/ps3/analysis/20261010-story-rollout-inventory/caydes-stash-quest-binding.json)
requires raw kind38915 and objectivefeaf6922; adjacent38914 is the separate
Talk to Cayde-6 step and is not provisioned or completed by this mission.
The [World's Grave binding](../captures/ps3/analysis/20261010-story-rollout-inventory/worlds-grave-quest-binding.json)
requires raw kind `39107` and objective `8cf3e12f`; this preparation grants no
completion, successor, reward, or mission sensor state.
The same helper supports raw kind `38916` (The Dreadnaught), public hash
`a19e91c9` and objective `7e966fb8`, from its
[independent installed declaration](../captures/ps3/analysis/20261011-dreadnaught-quest-initializer-declarations/independent-declaration-review.json).
It prepares only an owned incomplete starting step on a stopped disposable
copy; ordinary mission272 must earn the completion separately.
The same typed zero setup supports raw kind `39081` (The Sword of Crota), public
hash `934b568b`, objective `fd1c4d4a`, and selector 859, from the
[installed declaration](../captures/ps3/analysis/20261011-sword-crota-quest-declarations/binding.json).
This is the Dark Below Sword prerequisite, separate from Moon Chamber of Night.
Prepare only a new stopped disposable copy and preserve the accepted baseline;
the helper grants no earned objective, successor, XP, or mission state.

`input_examples/routes/sword_crota_hellmouth_gatehouse.md` describes the bounded
retail sequence for ordinary 175: Archer 8, Hellmouth 16, Gatehouse 96, actual
Sword attachment and three distinct Princes. It is a visual-driving brief,
not a measured travel replay or native completion receipt. The supervisor must
verify actual scene admission and fresh player ownership at each boundary.
`input_examples/routes/sword_crota_hellmouth_to_gatehouse.json` adds four
measured Hellmouth floors and the ordinary final Gatehouse crossing. Validate
it with `rpcs3_mission_route.py validate`; its complete guarded replay has not
run. Begin only after Banuk with fresh actualCurrent16 and all original player,
physics and distance guards. The [final native packet](../captures/rpcs3/analysis/20261012-sword-crota-native-completion/receipt.json)
separates earned combat/XP/owned quest credit from the accurately recorded idle
Orbit exit. Preserve the inactivity extension until confirmed departure.

`input_examples/routes/worlds_grave_circle_to_grave.json` preserves six measured
Current 40 floors and the ordinary final crossing into Grave 88. The route goes
north around the column before following the farther east southern passage;
source connection spawns can face back into the prior room. Validate it with
`rpcs3_mission_route.py validate`; its complete guarded replay has not run.
`input_examples/routes/worlds_grave_console_and_defense.md` records the actual
Deploy Ghost hold, fresh respawn qualification and automatic completion after
the final cohort. [The native completion packet](../captures/rpcs3/analysis/20261011-worlds-grave-native-completion/receipt.json)
separates uncertain source-spawn writes from later stationary support, actual
combat from assistance, and mission XP from active-owned quest credit.

`input_examples/routes/chamber_night_temple_grave_known.json` uses the measured
Current24 descending-corridor floor and short ordinary crossing into Grave88.
The supervisor must first verify the earned cinematic retirement and normal
gate projection; the route runner enforces its selector, Current and original
physics guards. The complete guarded replay has not run. The [accepted177
completion](../captures/rpcs3/analysis/20261012-chamber-night-native-completion/independent-final-review.json)
separates uncertain source-row writes from later support, once2000 XP from
owned888 quest credit, and normal heldTriangle4 departure from the subsequent
inactivity restoration. Keep full screenshots remote and use bounded JPEG
previews for routine inspection.

`input_examples/routes/shrine_oryx_hellmouth_gatehouse_known.json`,
`shrine_oryx_circle_wisdom_known.json`, `shrine_oryx_wisdom_shrine_known.json`
and `shrine_oryx_console_known.json` adapt previously measured same-Current
floors to ordinary179. Validate each with `rpcs3_mission_route.py validate`.
Route validation alone does not prove an179 passage. The supervisor must verify the actual
Frigoris prerequisite, earned door projection, scene admission and fresh
original owner/physics guards before travel; the runner cannot infer mission
policy from a floor. Shrine's final core remains a diagnostic boundary:
bound-entity removal alone cannot earn completion, rewards or quest credit.
The [source packet](../captures/ps3/analysis/20261012-shrine-oryx-source/receipt.json)
keeps source-owned player spawns separate from native supported floors.

`input_examples/routes/shrine_oryx_gatehouse_circle_measured.json` compresses
the actual179 Gatehouse96 exit to one independently measured Current96 floor
and a short ordinary east crossing into Circle40. The full measured route is
retained in [the route receipt](../captures/rpcs3/analysis/20261013-shrine-oryx-measured-gatehouse-circle/receipt.json).
The compressed guarded hop validates offline and has not been replayed. Require
earned Frigoris/door state and fresh same-Current owner/body/fullphysics guards;
never reuse a possibly applied write as a retry.

`prepare_earned_will_restoration.py` prepares only the user-authorized exact
earned Will backup with its separately reviewed restoration binary and source
manifest. It creates a new directory, journals before copying, preserves every
row and compares complete table digests. It refuses changed inputs and existing
trial directories; it starts no server or emulator. The isolated server overlay
is absent from production. See [the restoration runbook](../captures/rpcs3/analysis/20261009-will-earned-restoration/README.md)
for pinned artifacts, fresh normal admission and the remaining gameplay/native
qualification boundaries. The isolated binary uses `-seed none` and the exact
instance-valued `D1_EARNED_WILL_RESTORE`; actual Current72/Ready/Started and a
safe native floor must be verified before travel. Run the exact-fixture tests with
`D1_EARNED_WILL_SETUP_ROOT` pointing at the reviewed remote directory; local
tests without that private fixture explicitly skip those four cases.

`prepare_earned_shadow_restoration.py` creates only a review-only copy of the
exact earned Shadow backup, pinned isolated binary and source manifest. It
starts no process, preserves all 49 tables and snapshot bytes, journals before
copying, and marks preparation `approval_pending=true`, `native_release=false`.
Changed inputs and existing output directories are refused. The isolated Go
bootstrap is absent from production; see [the Shadow continuation proposal](../captures/rpcs3/analysis/20261009-shadow-earned-restoration/README.md)
for the exact pins and separate approval/application boundary. Run all six
setup tests with `D1_EARNED_SHADOW_SETUP_ROOT` pointing at the reviewed remote
directory; four private-fixture cases explicitly skip without that environment.

`rpcs3_echo_wall_probe.py` captures one read-only Echo F4 wall/F22 physical
binding snapshot under exact process, executable, Current200 and guardian
lifetime guards. It uses bounded allocation-marker/resource resolution and
rechecks both owners and schemas, with exclusive output creation before PINE.
It sends no controls or guest calls and follows no body/bone transforms. Eight
offline tests cover a retained floor allocation and empty-wall/refusal cases;
live wall-specific qualification is pending. See the
[allocation-only runbook](../captures/ps3/analysis/20261010-echo-wall-allocation-probe/README.md)
for the separately pinned future diagnostic variant and the safe stopping point.

`input_examples/routes/blighted_chalice_circle_to_wisdom.json` reuses the
measured lower Circle connector under loaded Current40 and the standard owner,
body and standing-physics guards. Its two hops lead into ordinary ESE/South
movement that produced native Current104. It excludes the earlier unqualified
source-tuple relocation, which failed post-write verification; a later natural
landing was independently qualified before travel. Inspect each completed hop
before further inputs and resolve the new physics component after the Hall
transition. The compact proof and assistance disclosure are in
`captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-circle-to-wisdom/receipt.json`.

`input_examples/routes/blighted_chalice_wisdom_to_shrine.json` reuses an actual
standing floor at the resident Current104 west tunnel bend, followed by ordinary
West movement across the native72 boundary. It is schema-validated; this route
file has not been replayed. The earlier nominal authored row608 relocation
failed verification and is excluded from the landing. Keep original ownership,
loaded104 and independent settling guards, inspect each completed result, and
resolve the changed physics component after Shrine entry. The corresponding
receipt is `captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-wisdom-to-shrine/receipt.json`.

### Fallen S.A.B.E.R. carried-charge deposit

`input_examples/routes/fallen_saber_mine_deposit_approach.json` records the actual
selected-character carry approach to the native **Place Relic** prompt in
Mine128/Map16. It uses one guarded relocation to a source-qualified floor that
was subsequently settled natively while retaining the carried charge. The
route has no scripted interaction: perform the genuine Square deposit and
verify its generation/revision acknowledgement and the resulting mission phase
separately. The source screen has missing geometry and layer/headroom limits;
this is a measured prompt approach, not a general clearance claim. See
`captures/rpcs3/analysis/20261010-saber-carry-native/actual-deposit.json` and its
independent review for the actual interaction and disclosed travel assistance.

`input_examples/routes/fallen_saber_carry_and_arena.md` supplies visual guidance
for the same game session. Mine exit devices102/103 are north near XY90/-69 and
86/-65; the far-south arena waypoint belongs to the next map and is not a Mine
navigation heading. Exit coordinates are approach locators, not safe landings.

`input_examples/routes/a-strangers-call.md` describes ordinary Venus181's two
console interactions, Academy clear/conflux/three defenses and authored outro.
Use it only after the supervisor verifies the playable scene and current phase;
resume after earned objectives rather than repeating its first step. It provides
visual driving guidance, not measured teleport floors. The normal181 adapter is
separate from the older Ishtar184 survey flow above.

`input_examples/routes/ishtar_collective_first_drop.md` bounds ordinary184's
normal first-drop diagnostic. The supervisor first qualifies current admission
and floor, then real Cyclops combat and the actual Vex Mind Core appearance.
The driver stops before the first pickup input for request/entity capture; a
kill or quota is not recovery, and the scaffold remains at collect_core until
that ingress is understood. Use the normal184 selection, one Luna fast/low
thread and original helper guards; no Academy/reward/completion claim follows
from this route.

`input_examples/routes/ishtar_collective.md` continues the normal184 production
run after the owned automatic core pickup path was qualified. It separates
supervised combat, actual Campus entry, Ghost analysis, three defenses and the
return-Ghost terminal. Use the current earned stage and one continuous controller
conversation; automatic contact pickup requires no Square input. The route is
visual guidance, not a measured landing or proof of the remaining objectives.

`input_examples/routes/ishtar_collective_analysis_access.md` uses the retained
continuous retail front-door landmarks to reach Campus's actual Deploy Ghost
prompt. Enter through the west/front oval doorway, then contour the interior
console bank; the side panel is not the entrance. This route stops before
Square for the supervisor's current token/phase and real interaction check.
Its native analysis, defenses and natural return/rewards/Orbit evidence is in
`captures/rpcs3/analysis/20261011-ishtar-collective-completion-native/receipt.json`.
For ordinary Striker input through the visual driver, use `super`, which expands
to L2+R2; literal `l2+r2` is not a supported compound button alias. Original aim
range and player guards still apply, and target position does not prove exposure.

`input_examples/routes/last_array_dome_recovery_approach.json` reuses native-supported resident Skywatch floor approaches for normal Last Array169. Fresh original actor/physics/current guards remain mandatory; resolve the actual dome member for aim and walk through its genuine drop separately. `last_array_recovery_and_array.md` is the single-conversation visual route for remaining recovery, Array admission, station combat and three defense waves.

`input_examples/routes/last_array_outdoor_combat_approach.json` and `last_array_console_return.json` reuse measured player floors in Current72. Their exact observations and successful original-guard settlement journals are in `captures/rpcs3/analysis/20261011-last-array-array-floor-approaches/receipt.json`. They preserve view and require fresh ownership/physics/current guards; real combat and interaction remain separate. The outdoor ramp avoids the garage and pillar that obscured earlier rifle bursts.

After the three defense waves, `last_array_return_after_defense.md` returns to
the console floor, then ordinary westward movement enters the phase-armed
return volume. No second Square is required. The genuine new return event,
Results, held Triangle4, once-only XP and settled Orbit are accepted in
`captures/rpcs3/analysis/20261011-last-array-native-completion/independent-review.json`.
The guarded floor relocation alone grants no return or completion credit.

`input_examples/routes/the_archive.md` supplies the normal 186 visual route and
objective boundaries. Its source connection chain and resident spawn hints do
not qualify landing support. The assisted route, real combat/repairs/extraction,
once-only reward and final Results/Orbit are accepted in
`captures/rpcs3/analysis/20261011-archive-completion-native/independent-review.json`.
Use the continuous retail segments early
when choosing an unfamiliar branch, and keep the supervisor's earned stage
ahead of the base route instructions.

`input_examples/routes/scourge_of_winter.md` supplies ordinary 188's guide-derived
hideout, Guard, dock, boarding and Draksis boundaries. Its source candidates and
motion polarity require native qualification; it is not a measured route or
completion claim. Keep one Luna fast/low conversation, check reached facing,
and use ordinary movement through the source-qualified spatial gates.

`input_examples/routes/fist_of_crota_guide.md` provides ordinary204's first
guide-derived visual survey from Blast through the Refinery ritual/Blade to
Sardon in the Grottos. It allows the guide's Omnigul bypass and describes native
sword pickup and the automatic Sardon-death ending without an invented Ghost
interaction. It is not a measured route or native completion proof. Use one
Luna fast/low conversation after startup; the supervisor verifies current
scene/lifetime and owns guarded fresh-target aim, assists and reward/exit checks.

`input_examples/routes/fist_of_crota_blast_refinery.json` records the measured
Current16 approach and ordinary one-second forward crossing into Current152.
Its original no-hop native crossing is accepted in
`captures/rpcs3/analysis/20261011-fist-of-crota-native-refinery/independent-review.json`.
The guarded replay recipe has been syntax-validated but was not replayed in this
trial. It requires current16 and the original player/physics guards; the resident
spawn/source vectors remain separate from the measured route.

The [Cayde lift/climb/cache route](input_examples/routes/caydes_stash_lift_climb_cache.md)
pairs exact car-b allocation/occupancy with the physical23→310m ride, real power
scan, checkpoint and cache interaction. Its
[checkpoint-to-Echo JSON](input_examples/routes/caydes_stash_checkpoint_to_echo.json)
reuses only resident Current8 floors after earned power, requires the ordinary
owned checkpoint callback before upper row80, and retains original hop guards.
Route-schema validation passed; this combined JSON has not been replayed as a
fresh automated run. Final Results is proven; the automatic226 successor exit
remains a separate server boundary.

`input_examples/routes/siege_of_the_warmind_guide.md` provides ordinary206's
guide-derived first survey through Mothyards, Forgotten Shore, Bunker RAS-2 and
the Seraphim Vault. It uses console approach, Omnigul retreat, three portal waves
and the Might's automatic ending. It supplies no measured landings or native
completion proof. Consult continuous retail landmarks before long exploration,
use image-relative actions unless the compass is measured, and keep one Luna
fast/low conversation. The supervisor checks fresh scene/lifetime, phase-armed
reports, real combat, once-only rewards and the actual exit.

`input_examples/routes/siege_of_the_warmind_shore_entry.json` adapts the previously
measured Steppes56→Mothyards48→Shore88 approach to the exact normal206 selector.
It preserves the four original guarded placements and ordinary crossing inputs;
the accepted normal167 run separately qualifies their reuse. It supplies no
Bunker landing or Siege objective credit. Require fresh owned physics/current
checks and inspect each possible-write refusal before continuing.

`input_examples/routes/siege_of_the_warmind_north_arena_floor.json` and
`input_examples/routes/siege_of_the_warmind_north_ring_floor.json` reuse exact
Current136 stationary supported floors from the completed206 run. Original
samples and separate guarded repeat journals are pinned in the final native
completion route addendum. Preserve the original full ownership/physics/current
guards, same loaded scene and view, with ordinary attacks after fresh target aim;
these routes award no mission credit. Use a full panorama and continuous retail
landmarks at junctions, await reached facing, and keep concurrent Jump+Forward
and simultaneous L2+R2 distinct from sequential commands.

`input_examples/routes/the_dreadnaught.md` supplies ordinary272's first visual
route through the trench, Ghost-revealed platforms, Hall of Souls cores and Hull
Breach. It is guide-derived context without measured landings or native pass
credit. The supervisor verifies the normal intro/playable admission order,
distinct scan/core lifetimes, beacon token, Goliath terminal, dustoff retirement
and once-only quest/rewards/exit. Use the retained continuous route landmarks
before long exploration; source candidates retain the original ownership,
stationary physics and250m guards.


### Exclusion Zone193 qualified travel points

`input_examples/routes/exclusion_zone_qualified_travel.json` preserves seven
source-supported standing points that passed the original native relocation
guards in the isolated112 trial. Use only entries whose required actualCurrent
is already loaded, and keep ordinary boundary/interaction/combat segments
between them. The catalogue excludes unverified transition hops and is not a
complete automatic mission replay. Validate its structure with
`python3 tools/rpcs3_mission_route.py validate tools/input_examples/routes/exclusion_zone_qualified_travel.json`.
The final monitor entry can be resumed with `--start-hop valley-monitor-platform-approach`
after genuineCurrent208/Ready/Started and earned Bracus/key. Evidence and
assistance limits are in
`captures/rpcs3/analysis/20261012-exclusion-zone-native-completion/receipt.json`.

`input_examples/routes/enemy_of_my_enemy_normal.md` records normal251's
assisted Hull/Hold/Mausoleum route, actual statue camera-height correction,
containment floors and normal heldTriangle exit. The one-stage
`enemy_of_my_enemy_hull_to_hold.json` and `enemy_of_my_enemy_rupture_entry.json`
reuse native-confirmed resident floors with fresh original actor/physics guards.
Check their earned-phase preconditions first; neither route grants combat,
Ghost-scan or reward credit. Validate each with `rpcs3_mission_route.py validate`.
Final native provenance is
`captures/ps3/analysis/20261013-enemy-my-enemy-native-completion/receipt.json`.

### Native progression unlock flags

`package_progression_flags.py` exports rank-derived runtime flags from the
active `80a60da5 / 80801779` table in `ps3_investment_globals_0130_4`.
Use the verified patch generation; later same-tag item rows have different
identities. The exporter retains progression hashes, native definition indices,
minimum ranks and record offsets. Multiple producers for one runtime flag
combine with OR. Ownership and earned XP remain separate inputs.

```sh
python3 tools/package_progression_flags.py \
  --table <verified-80a60da5-row> \
  --output <progression-flags.json>
```

The checked export and exact pristine-client source8 consumer proof are in
`captures/ps3/analysis/20261014-quest-native-scalars/`. Character level flags
derive from the owned character-level progression; they do not require
persisted history updates or a global availability override.

### Quest vendor rules and progression policies

`package_vendor_quest_rules.py` exports installed native vendor predicates,
action operands, sales, inline prerequisites and prices from verified rows. Its
legacy `completionFlag` annotation does not establish the action operand's
namespace; see `notes/unlock-expression-contexts.md`. Pass
the manifest-declared `0131_4` vendor table/rows, active `80a5f249` source map,
`80a5f242` objective table and API item catalog. Package block verification must
close before parsing. Native event/sale indices are not public manifest array
positions. The tool preserves unknown producers without executing them.

```sh
python3 tools/package_vendor_quest_rules.py \
  --vendor-table <verified-80a5f24c-row> --rows <verified-vendor-rows> \
  --unlock-sources <verified-80a5f249-row> \
  --objectives <verified-80a5f242-row> \
  --items v2/internal/investment/api_items.json.gz --output <vendor-rules.json>
```

`package_unlock_contexts.py` builds a read-only cross-reference from flags and
scalars through complete postfix expression trees to Director groups, vendor
sales, events and individual actions. It also associates global keyed
expressions with matching installed vendor identities. Unlike the older vendor
export, it does not join action `+0a` to runtime unlock IDs. It does not edit
server policy, save state, or the generated Sandbox naming catalog.

```sh
python3 tools/package_unlock_contexts.py \
  --unlock-sources <verified-80a5f249-row> \
  --scalar-sources <verified-80a5f24b-row> \
  --objectives <verified-80a5f242-row> \
  --compound-expressions <verified-80a5f219-row> \
  --activity-nodes <verified-80a60d9f-row> \
  --director-groups <directory-of-verified-808017ae-rows> \
  --vendor-table <verified-80a5f24c-row> --vendor-rows <verified-vendor-rows> \
  --items v2/internal/investment/api_items.json.gz \
  --manifest <verified-public-world-SQLite-manifest> \
  --previous-catalog notes/director-unlock-slot-catalog.md \
  --output <contexts.json.gz> --report <contexts.md>
```

Source, scalar, node, compound and manifest inputs are hash-pinned. Director,
vendor and objective inputs must come from the independently verified active
package generation; their structures are checked and hashes retained, not
automatically proven active by their filenames. Output contains no timestamps;
gzip output is deterministic. Empty expressions remain explicit because their
meaning belongs to the caller. All branches, namespaces and unresolved operands
are preserved, and consumer coverage must not be read as a count of fully
understood flag meanings. The October 16 compact inventory and native excerpts
are in `captures/ps3/analysis/20261016-unlock-expression-contexts/`.

To inspect a slot, load the gzip JSON, find the `flags` record whose `source`
has `scope == "character_history"` and the desired `slot`, resolve its `reads`
IDs in `contexts`, then look up each context's `expression` in `expressions`.
`scalars` has a separate reverse index. Do not discard NOT/OR branches or
substitute a scalar/action operand for a flag ID with the same number.

`generate_quest_progression_policies.py` compiles the reviewed base/expansion
proposals into typed runtime policies and objective event bindings. The durable
compressed vendor export is sufficient to reproduce the catalog without a local
console dump. Additional reviewed inputs under `tools/data/` keep exact activity
producers, class/time predicates, purchase bindings and tutorial sale recipes
separate from the extraction. The coverage output records every input digest,
all 96 classifications and unresolved source boundaries.

```sh
python3 tools/generate_quest_progression_policies.py \
  --base captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/rule-proposal-with-vendors.json \
  --taken captures/ps3/analysis/20261014-taken-king-quest-progression-research/policy-proposal.json \
  --vendors captures/ps3/analysis/20261014-quest-progression-integration/vendor-quest-rules.json.gz \
  --output v2/internal/investment/quest_progression_policies.json.gz \
  --coverage captures/ps3/analysis/20261014-quest-progression-integration/coverage.json
```

The default objective output is `v2/internal/investment/quest_objective_events.json.gz`.
A policy entry does not establish that its native gameplay producer exists; read
`notes/quest-progression-integration.md` and the source coverage before claiming
an entire quest chain is playable.

`package_talent_upgrade_policies.py` extracts the bounded free deterministic
prerequisite closure of the six legacy Super nodes from pinned native grid and
progression byte fixtures. It distinguishes the property header from the actual
activation at node+relative+0x28, preserves ANY acquired member of a required
node set, and refuses unsupported costs, conditions or restrictions. Reproduce
the catalog with `--fixture v2/internal/investment/testdata/talent_activation_sources.json`,
`--output <policy.json>` and `--evidence <decoded-rows.json>`; the source contract
is `captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json`.
The same output includes separate switch policies for qualified free,
deterministic, single-step members of native same-set groups. Their own set is
read at node+0x1c and is kept distinct from the activation's prerequisite set.
Switch policies do not broaden the purchase-policy closure; unresolved costs,
conditions, variable properties and sequential steps remain unsupported.

`package_relic_talent_policies.py` inspects inventory puzzle grids against the
exact table/grid hashes in `v2/internal/investment/talent_grids.json.gz`. Pass
`--table <80a5e1ec row> --grids <verified current grid directory>
--manifest <public manifest> --grid-hash <hash>` (repeat for each grid), plus
`--output <evidence.json>`. It retains native predicates, source offsets, and UI
coordinates, checking the public exclusions against native exclusive sets.
Old tables that happen to retain the same grid index are rejected.

For the five qualified Sleeper relics, add `--sleeper-policy-output <path>` to
generate the bounded inventory-node policy. The grid hashes are 3073939669,
3073939668, 3073939671, 3073939670, and 3073939665. This mode refuses other
relic families and unqualified predicate operations; it does not implement a
general talent-expression interpreter. The compact source record is
`v2/testdata/research/ps3/analysis/20261015-sleeper/relic-grids.json`.

### Installed patrol public-event contract

`package_public_events.py` exports all13 Earth/Moon/Mars Warsat placements from
verified `package_encounter_graph.py` exports. Run compressed-block verification
before extraction; supply the three scenario graphs with no unresolved typed
references:

```sh
python3 tools/package_public_events.py \
  --earth "$RUN_DIR/patrol_world-encounter.json" \
  --moon "$RUN_DIR/moon_world-encounter.json" \
  --mars "$RUN_DIR/mars_world-encounter.json" \
  --output "$RUN_DIR/public_events.json"
```

The exporter joins the occupancy monitor's source to its Warsat spawner and
retains scoped controller identities, placements, native squad member
categories, source AI rows, sequences and source hashes. Runtime timing and
bounded population choices are explicit preservation policy, not recovered
retail scheduler data. See `progress_logs/2026-10-15-sleeper-warsats.md` for the
source contract, policy limits and native validation status.

The checked-in `moon_patrol_warsat_approach.json`,
`cosmodrome_patrol_warsat_approach.json` and
`mars_patrol_warsat_approach.json` routes use independently measured loaded
floors. Wait for the actual owned deployment and landing before approaching;
ordinary movement and heldSquare must start Ghost. The separate
`mars_patrol_warsat_defense_floor.json` records the measured settled postlanding
floor and preserves the native view during a guarded return. Every relocation
retains the normal identity, Current, loaded-floor and physics checks. Native
ring occupancy, actual combat and terminal/reward evidence are separate from a
successful route replay.

For Moon, the 11 metre approach floor is supported but was inside an observed
landing hazard in the October 28 semantics trials. Wait at the admitted spawn
until the exact Warsat is grounded. The separate
`moon_patrol_warsat_ghost_front.json` then reuses a measured alive interaction
floor. Require a readable **Deploy Ghost** prompt and ordinary defense
acknowledgement; a successful hop or Square input alone does not establish them.

## Offline mission dependency inventory

`go run ./v2/cmd/mission-dependency-inventory` inventories every implemented
mission in the actual serving Director registry, including exact aliases,
computed authored scene bindings, known custom adapter inputs, checkpoints,
interactions, fixed actors, death/destruction witnesses, carries and command
capabilities. It parses the composed JavaScript with Goja to index event
handlers, guards, field literals, helper calls, state writes and computed
accesses. It opens no server sockets, character DB or emulator.

```sh
go run ./v2/cmd/mission-dependency-inventory \
  -output /tmp/mission-inventory.json \
  -summary /tmp/mission-inventory.md
```

Use `-pretty` for indented JSON and `-repo-root <checkout>` when running outside
the repository root. Script/capability policy groups retain exact node/selection,
launch and checkpoint differences in `aliases`. `scope` separates the 35 ordinary
campaign replays and Guardian tutorial from special missions, quest cinematics,
raid and quest patrol content. Four Taken strike variants and quest policies are
explicit; they do not increase the 14 ordinary core-strike count.

`server_declaration`, normalized package provenance and partial reviewed
feasibility constraints remain separate evidence tiers. AST field literals are
candidate values; guards are syntactic source references. Custom adapters use
their existing typed maps/selectors plus a clearly labelled reviewed subset.
Unbound catalog families, computed predicates and incomplete package extraction
remain visible. Every `feasibility.closed_world` is false; generic lifecycle
models do not supply mission-specific physics or navigation evidence. See
[`notes/offline-mission-inventory.md`](../notes/offline-mission-inventory.md) for
the schema, coverage and limitations.

## Offline mission transition exploration

`collect_mission_domain_seeds.py` observes the existing game tests through a
temporary Go source overlay. It changes no checked-in source and starts no
server or emulator. Format 2 observes original opens, dispatches, Drain delivery
attempts (including partial/failing calls) and Reload sources. Original events,
definitions, test outcomes, exact snapshot fingerprints and command vectors are
bounded to 256 MiB by default/five minutes and remain ignored local trial state.
`--trace-limit-mib` accepts 1–1024 MiB; truncation exits unsuccessfully even if the
Go tests pass, and replay refuses failed/truncated collections.

```sh
python3 tools/collect_mission_domain_seeds.py \
  --output-dir .d1/runlogs/<unique-label>/seeds --trace-limit-mib 256
go run ./v2/cmd/mission-state-explore \
  -seed-dir .d1/runlogs/<unique-label>/seeds \
  -output .d1/runlogs/<unique-label>/exploration.json \
  -repo-root . -max-seeds 2 -max-dispatches 4000
```

The command replays canonical cold passing seeds through the actual JavaScript
host and perturbs retransmission, VM restoration, event order and recovery.
Per-policy results explicitly distinguish synthetic domain completion from
client feasibility and show missing models and bounds. Same-ID retransmissions
and durable restores must preserve original state; new-ID duplicate/reorder/wipe
branches are diagnostics. They do not establish physical room access, native
enemy/pickup production, DB rewards or exhaustive mission liveness.
Original command issue/deadline times remain exact. Baselines compare complete
snapshots and ordered delivery outcomes as well as state and emitted commands;
emitted completion counts include subsequently drained output. Legacy collections
are explicitly qualified as event-state/emission-only. Original reopened
instances remain separately scoped restored prefixes rather than inferred cold
lineages, and external store-fault injection is not simulated.

The reusable `v2/internal/missionexplore` search engine refuses unknown constrained
events and propagates unknown/bounded continuations instead of inventing
deadlocks. Historical Shadow door, Last Array progression and respawn source
mutations prove discrimination of local fault controls. Read
[`notes/offline-mission-exploration.md`](../notes/offline-mission-exploration.md)
for state equality, explicit clocks, fixture scope, resource bounds and checks.
The refreshed run and operation omission controls are recorded in
[`progress_logs/2026-10-23-solvability-regression/replay/`](../progress_logs/2026-10-23-solvability-regression/replay/README.md).

`mission-door-audit` reuses the same format 2 baselines for the independently
reviewed gate groups and event contracts. Its 53 gameplay and six film rows keep
unknown or adapter-owned boundaries explicit. Assumed successful gate endpoints
remain assumptions; this audit does not establish full physical routes.

```sh
GOMAXPROCS=2 go run -p=2 ./v2/cmd/mission-door-audit \
  -seed-dir <format2-seeds> -inventory <fresh-mission-inventory.json> \
  -repo-root . -output <audit.json> -summary <audit.md>
go test ./v2/internal/missiondoors ./v2/cmd/mission-door-audit
```

Read [`notes/assumed-door-audit.md`](../notes/assumed-door-audit.md) for the
current contract scope. Diagnostic trials record actual perturbation indices
and swapped events. A distinct current-scope continuation after fresh-ID
duplicates preserves the original failed fixed suffix and logs each scope
replacement; neither branch proves native re-admission.

`population_source_prepare.py` creates a fresh raw dependency cohort for requested
catalogs from an already manifest-selected package view. It checks the view's
registered filenames, verifies compressed-block SHA1 before each extraction
batch, and follows scenarios, scene entries, resource lists, placed objects,
direct/indirect configurations and squad candidate definitions. Its receipt and
raw tags stay ignored. Unsupported component/template/script closure is not
implied by a complete F1/F2 population roster.

```sh
python3 tools/population_source_prepare.py \
  --packages /path/to/manifest-package-view \
  --manifest-report /path/to/manifest-package-view.json \
  --tag-meta /path/to/tag_meta --library-dir /path/to/oodle-library-directory \
  --catalog nexus --catalog summoning-pits \
  --output-dir .d1/population-source-new

python3 tools/population_roster_audit.py extract \
  --catalog nexus --catalog summoning-pits \
  --tags .d1/population-source-new/tags \
  --output .d1/population-rosters.json --summary .d1/population-rosters-summary.json
```

Both tools also accept repeated `--scenario NAME=HEX`; `--catalog` reads only the
scenario selector from the serving catalog, then reparses every raw authored
state independently of serving registry filters. Conflicting consumed sources,
missing resources and unsupported placements stay explicit. `source_complete`
covers supported scenario/resource/F1/F2/candidate-definition extraction, not
entity-template semantics, original script reachability or native gameplay.

`population_roster_audit.py probe` runs actual production scene initialization,
authored Effects callbacks and optional shared ambient constructors offline. Its
request selects exact installed nodes and supplies explicit command/snapshot
stimuli; see
[`generator-requests.json`](../progress_logs/2026-10-17-population-rollout/shared/generator-requests.json).
It serializes checkout-local installs, creates a uniquely named temporary Go
probe, and removes it in `finally`, including setup/write/runner failures. Existing
paths are never overwritten. BAP/game production sources and the probe template are hashed
before and after execution; changed or unreadable sources return failure and
leave an explicitly unqualified diagnostic output without an exact source hash
claim. Use an isolated checkout on a build host for
large trees. Legacy custom projectors remain unresolved unless a scoped probe
records their actual production builders.

```sh
GOMAXPROCS=4 python3 tools/population_roster_audit.py probe \
  --requests /path/to/requests.json --output .d1/population-runtime.json
python3 tools/population_roster_audit.py compare \
  --rosters .d1/population-rosters.json --runtime .d1/population-runtime.json \
  --catalog nexus --node 306 --output-dir .d1/population-comparison
```

Comparison retains all F1/F2 source rows, joins enabled fixed actors to their
authored parent squads, and records catalog retention separately from positive
activation. Mixed aliases require explicit node selection. Ambiguous scene
matches remain unscoped positives; missing source yields no zero denominator.
Candidate-array lengths are alternatives, not demand. A positive builder
command does not establish that its supplied state is naturally reachable or
that an actor appears in RPCS3. Resource-group1 in a private scene may belong to
the primary activity, so world-catalog presence alone is not admission proof.

`rpcs3_dark_within_door_probe.py` is a read-only, source-qualified diagnostic for
Dark Within object `41d61614:4:0` / config `80cb8925` and its owned device
`80aad787`. Run it beside the maintained RPCS3 tools with the current owned PID,
process start ticks, Guardian handle and native activity-registry index:

```sh
python3 /run/tools/rpcs3_dark_within_door_probe.py \
  --pid <owned-pid> --start-ticks <current-start-ticks> \
  --guardian <current-full-handle> --activity-registry <current-index>
```

It brackets the executable, player, object and component identities while reading
all three current/target/revision channels and the proven group/wrapper fields.
It sends no input, follows no group/wrapper handles, and performs no memory write
or automatic retry. A missing bound entity is reported without component
discovery. The caller must separately bracket actual primary Current64, own
fresh live F12 and wire ownership; neither F4 Enabled nor wire SIM establishes
the unmeasured native entity-path authority or activity-mask predicate. See the
[consumer/source contract](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/private24-door-consumer/receipt.json).

## Sequence audio, subtitles and visual-effect dependencies

`audio_landmark_match.py` ranks occurrences of extracted audio in a gameplay
PCM WAV. Supply a separate pinned `dpwe/audfprint` checkout and install `numpy`
and `scipy`. It resamples/downmixes references, records source hashes, reports
coherent offset peaks with distributed time support, and runs a time-shuffled
null control. It does not declare the best match correct or infer a mission
trigger. Reference sample-zero offsets can precede audible support because of
trims, loops or masked audio; inspect the reported support intervals.

```sh
python3 tools/audio_landmark_match.py \
  --audfprint /path/to/audfprint --query /path/to/gameplay.wav \
  --references /path/to/decoded-wems --output /tmp/new-audio-matches.json
```

Keep bulk game audio and walkthrough recordings ignored. The
[two-video Garden's Spire trial](../progress_logs/2026-10-21-audio-matching/README.md)
records positive VO/music matches, ambiguity, dependency versions, payload
hashes and unresolved bank-parser behavior. This is a bounded research tool,
not a complete bank interpreter or calibrated detection benchmark.

`package_audio_bundle.py` adds source-qualified controller definitions/scopes,
authored event namespaces, primary/alternate subtitle digests, descriptor
primary/secondary events, soundbanks and candidate stream arrays to a mission
bundle. Repeated `--catalog` and `--registry` select the scope; omitting registry
filters includes shared catalogue controllers. Same media retains all selected
controllers and source aliases. A descriptor stream can belong to its secondary
release event: bank membership alone does not identify the event that played it.
Use `--include-text` only for ignored worker input.

```sh
python3 tools/package_audio_bundle.py \
  --sequence-graph /scratch/sequence-graph.json \
  --bindings-inventory /scratch/binding-inventory.json.gz \
  --catalog gardens-spire --registry 3d68033c \
  --tags /scratch/audio/tags --wav-dir /scratch/audio/wav \
  --bank-summary /scratch/audio/bank-summary.json \
  --output /scratch/mission-audio.json
```

Create an initial bundle without `--tags`, `--wav-dir` or `--bank-summary`, then
feed its requested payload list to `package_audio_prepare.py`. It verifies the
complete manifest registration set and compressed blocks, copies the extractor
and compression libraries into its own fresh scratch directory, extracts banks
and streams, decodes each stream once without looping, and optionally retains
wwiser XML plus a compact object/target/source/trim summary. Re-export the bundle
with those payload paths to populate media IDs, WAV hashes and bank joins.

```sh
python3 tools/package_audio_prepare.py \
  --bundle /scratch/mission-audio.json \
  --packages /path/to/manifest-package-view \
  --manifest-report /path/to/manifest-package-view.json \
  --tag-meta /path/to/tag_meta --library-dir /path/to/compression-libraries \
  --vgmstream /path/to/vgmstream-cli --wwiser /path/to/wwiser.py \
  --output-dir /scratch/new-audio-assets

python3 tools/audio_reference_fingerprints.py \
  --audfprint /path/to/pinned/audfprint --references /scratch/audio/wav \
  --output-dir /scratch/audio/fingerprints
```

`audio_landmark_match.py --reference-fingerprints /scratch/audio/fingerprints`
reuses this cache only when the waveform SHA256, cached-array SHA256, analyzer
source hashes, density, sample rate and frame hop agree. Keep bulk WAVs, WEMs,
fingerprints, full subtitle text and walkthrough recordings ignored. The
[October22 asset rollout](../progress_logs/2026-10-22-audio-rollout/assets/README.md)
retains compact bundles, integrity/decode receipts and explicit scope limits.

`wwise_music_semantics.py` checks version89 big-endian raw HIRC/index-addressed
decision-tree records against a complete wwiser XML export, including
concatenated bank roots. It joins controller choices and retains client-owned
transitions without executing playback or converting music quantization into
server timers. The rollout's isolated wwiser patch fixes big-endian child
halfword extraction; retain its provenance when regenerating bank XML.

`controller_choice_joins` requires a descriptor reached from that controller
whose bank payload hash matches the inspected bank. Same-Switch candidates
without that direct reference remain in `unscoped_controller_choice_candidates`;
they may describe a global interaction, but do not establish playback ownership.
Even a direct bank reference does not prove event-to-tree reachability or an
audible trigger. Missing descriptor/hash provenance remains unresolved.

```sh
python3 tools/wwise_music_semantics.py \
  --bank /scratch/audio/banks/80d00ac7.bnk \
  --xml /scratch/audio/banks/banks.xml \
  --controller-bundle /scratch/gardens-spire-mission-full-text.json \
  --output /scratch/warbase-verified.json
```

`package_sequence_graph.py` joins exact F5 sequence entities to their component
event namespaces, audio descriptors, English subtitle hashes and visual-effect
program identities. It follows decoded dependencies and retains source SHA256s;
unknown event payloads, alternate selection, mission producers and spatial
bindings remain explicit. Default output contains subtitle hashes and text
digests. Use `--include-text` only for ignored research output.

```sh
python3 tools/package_sequence_graph.py \
  --tags /path/to/verified-sequence-tags --root 8127630e \
  --output /tmp/sequence-graph.json
```

Repeated `--tags` directories must agree on every repeated tag's class and bytes.
`--roots-json` accepts a tag-ID array or an object keyed by tag ID. To retain
controller definitions and their own scene scopes, supply the compact audit's
`--bindings-inventory binding-inventory.json.gz` and optional repeated
`--catalog`. Controller parameter tables preserve each name, value and predicate
reference separately: authority arguments are allowed-choice bitmasks, with the
highest native-eligible bit selected. The tables do not supply mission input
masks or original timing policy.

`sequence_source_prepare.py` creates a fresh metadata cohort from a previously
manifest-selected package view. It verifies registered filenames and compressed
block SHA1 before each extraction round, then follows supported sequence,
component, audio/subtitle and effect dependencies. It leaves bulk audio/video
and referenced media payloads unextracted.

```sh
python3 tools/sequence_source_prepare.py \
  --packages /path/to/manifest-package-view \
  --manifest-report /path/to/manifest-package-view.json \
  --tag-meta /path/to/tag_meta --library-dir /path/to/oodle-library-directory \
  --roots-json /path/to/sequence-root-ids.json \
  --output-dir /tmp/new-sequence-metadata
```

The output directory must be new. `sequence-graph.json`, extraction requests,
integrity receipts and `receipt.json` retain the bounded cohort provenance.
An empty metadata frontier does not close unknown patterns, effect programs,
native speech priority or original server scheduling. See the
[October17 source pass](../progress_logs/2026-10-17-presentation-pass/assets/README.md)
for schema/native anchors, source counts, examples and checks.

### Original capture presentation timelines

`capture_presentation_timeline.py` extracts original F5 authorities, complete
selected-account inputs and S05 output packets from corrected decrypted capture
JSONL. It preserves activation ticks separately from publication sequence and
packet timestamps, including argument-only updates, stops, retained snapshots,
reset flags, epochs, stream owners, lifetime records and original S02 globals.
Original C2a subtype4 selections qualify the activity variant independently of
the C15 Current ordinal. No mission scripts are read and no input cause or
server timer is inferred.

```sh
python3 tools/capture_presentation_timeline.py /path/to/decrypted_bap.jsonl \
  --segment-id original-retail-scope --connection 1 \
  --first-frame 4090 --last-frame 4165 \
  --original-pcap captures/ps3/traffic/20260727-105633/traffic.pcap \
  --output /tmp/original-presentation.json
```

`--bracket-spec` accepts a JSON list with `id`, `conn_index`, `anchor_frames`
and inclusive `input_windows`. Optional `input_connections` retains paired
public producers while F5 boundaries remain on their original primary stream;
`prior_sensor` and `context_input_frames` retain explicit prior observations.
Every F5 record in a retained S05 output receives an anchor, including records
outside the requested primary milestones. Account admission/profile payloads
are omitted. Other selected input kinds remain available even when their role
is unknown. First active observations and reset snapshots are not relabelled as
starts. Classification compares connection/epoch history and does not decode
an unproved resource lifetime transition.

`record_payload_hex` contains MSB-aligned record bytes with zero right padding;
`record_sha256` hashes those exact bytes. `record_integer_sha256` retains the
older sensor helper's separate right-aligned integer-byte digest. Input/output
`inner_sha256` hashes the complete emitted `inner_hex`; client inner bytes
include the four-byte request selector, while `schema_hex` excludes it.
`timestamp_us` is integer Unix capture time, not the F5 clock.

Use original retail/hardware recordings as oracles. Generated custom-server
trials remain useful diagnostics but cannot establish retail expectations.
See the [capture inventory and limits](../progress_logs/2026-10-18-retail-presentation-captures/README.md),
[per-activity coverage](../progress_logs/2026-10-18-retail-presentation-captures/activity-coverage.md)
and [canonical bounded fixtures](../v2/internal/bap/testdata/retail-presentation/).
Run `python3 -m unittest tools.tests.test_capture_presentation_timeline` for
original-byte, clock, role, malformed-input and bracket-integrity checks.

### Offline encounter workbench

`encounter_workbench.py extract-spire` extracts the bounded ordinary Iron Line
reference from corrected retail decryption. It reads native schemas and the
sensor catalog, never the candidate script. `compare` creates `comparison.json`
and a standalone interactive `index.html`, keeping requested squad demand,
presentation controller state, candidate inputs and unresolved timing separate.

`go run ./v2/cmd/encounter-replay -input <replay.json>` runs the real authored
mission VM and production F1/F5 projection helpers with a documented prior-state
cutoff. Optional `-candidate <bare-script.js>` replaces only the offline script;
registered command capabilities remain in force. It is not a live server mode.
This first scope dispatches F1 feedback only, with no client, transport, actor
death, physical feasibility or full-mission verification. F5 onset is not scored.

See [the reproducible Iron Line baseline](../progress_logs/2026-10-21-encounter-workbench/README.md)
for commands, independent capture hashes, limits and known mismatches. The
bounded `replay.json` there works without bulk capture decryption. Run
`python3 -m unittest tools.tests.test_encounter_workbench` and
`go test ./v2/internal/missionexplore ./v2/cmd/encounter-replay` for focused checks.
Future model evaluations use GPT-6.1-Sol; preserve a held-out reference and
report coverage separately from agreement.

The [Sol refinement trial](../progress_logs/2026-10-21-encounter-hillclimb/README.md)
exercises a real candidate → replay → feedback → revision loop. Workbench reports
now separate matching demand from strict request ordering and unfinished quotas.
A missing later request can be explained by an earlier quota mismatch rather
than treated as an independent failure. These diagnostics do not prove a live
deadlock or recover the retail trigger predicate.

`encounter_replay_checks.py` prepares duplicate-packet, shifted-clock, durable VM
reopen, no-feedback and withheld-sensor controls. Obtain the sensor history with
`d1-sensor-inspect -history` from the same corrected capture and connection.

```sh
python3 tools/encounter_replay_checks.py prepare \
  --input progress_logs/2026-10-21-encounter-workbench/replay.json \
  --sensor-history /tmp/client-sensors.json \
  --withhold-sensor db9e22b4:1:15 --out /tmp/spire-controls

go build -o /tmp/encounter-replay ./v2/cmd/encounter-replay
mkdir -p /tmp/spire-results
for variant in baseline duplicate clock-shift no-feedback withheld reopen; do
  /tmp/encounter-replay -input /tmp/spire-controls/$variant.json \
    > /tmp/spire-results/$variant.json || break
done

python3 tools/encounter_replay_checks.py assess \
  --input /tmp/spire-controls/baseline.json \
  --reference progress_logs/2026-10-21-encounter-workbench/retail.json \
  --results /tmp/spire-results --forbid-withheld sq_miniboss \
  --forbid-withheld sq_miniboss_backup --out /tmp/spire-controls/checks.json
```

Withholding removes complete packets, including collateral records. The
forbidden requests test an explicitly declared dependency hypothesis, not an
independent retail counterfactual. VM reopen retains the admitted core and does
not simulate transport reconnection or a checkpoint wipe. No-feedback is a
zero-duration probe, not a timer liveness test. Coverage and these limits belong
in the result, even when every declared control passes.

`encounter_model_trial.py` runs a prepared, bounded **GPT-6.1-Sol/high** candidate
job through the official Codex CLI with its existing login. It uses macOS
`sandbox-exec`, records structured events, hashes immutable inputs, and preserves
editable candidate files separately. Supply `--workspace`, `--out`, `--prompt`,
`--codex`, repeatable `--allow-edit` relative paths, and `--deny-read` paths for
the reference repository, other trial workspaces, SSH material and session
history. Optional `--image` paths are relative to the prepared workspace.
The launcher performs no deployment, model selection or remote-host discovery.
Keep candidate Go copies in isolated build trees; archive them as patches or
`.go.txt` files so chronological evidence does not become another Go package.

The [second refinement study](../progress_logs/2026-10-21-encounter-hillclimb-v2/README.md)
adds original C12 incidents and candidate-side interaction admission. Extract
with `--include-incidents --character-key-hex <capture-character-key>` to retain
all C12 envelopes alongside C06. Ownership is an explicit fixture premise;
it is not inferred from a convenient incoming action. The offline runtime uses
the production incident decoder and retains candidate F4 enable state. A real
captured action against a disabled candidate controller is reported and refused,
so a count match cannot hide an impossible gate interaction. Other incident
families are decoded where supported and retained as observations; combat
victims are not automatically assigned to squads or dispatched as actor deaths.

`encounter_evidence.py build` joins native quota fields against retail authority,
object observations, C12 incidents and F5 changes on the capture clock. It
reports the events between quota saturation and the next request batch without
asserting that the earlier quota caused that request. Same-frame BAP message
order is preserved; record indices restart in each message. `query --ledger
<ledger.json> --start 130 --end 160 --kind incident` selects a bounded interval.
Quota exhaustion, actor deaths, first visibility and audible playback remain
different observations.

`encounter_trial_suite.py` runs an already-built, isolated candidate through the
original-byte replay and labelled counterfactual controls, then emits the
comparison, ledger, compact model feedback and artifact hashes. This prototype
requires one target-bearing interaction in the fixture. Declared post-action
squads and required quotas are hypotheses supplied by the researcher, not
automatically discovered retail rules.

```sh
python3 tools/encounter_trial_suite.py \
  --binary /tmp/candidate/encounter-replay \
  --input progress_logs/2026-10-21-encounter-hillclimb-v2/replay.json \
  --reference progress_logs/2026-10-21-encounter-workbench/retail.json \
  --catalog v2/internal/bap/content/gardens-spire_sensor_catalog.json.gz \
  --out /tmp/candidate/evaluation \
  --dependent sq_miniboss --dependent sq_miniboss_backup \
  --require-quota sq_wave_2_a --require-quota sq_wave_2_b \
  --require-quota sq_wave_3_a --require-quota sq_wave_3_b
```

The output directory must be new. A successful tool exit means evaluation
finished; read `checks.json` for the pass/fail verdicts. Early/late actions retain
the original payload and change only its timestamp; deletion controls remove
one original BAP message, including any collateral records, while preserving
other messages in the same TCP frame. These are implementation counterfactuals,
not additional retail playthroughs or proof of client feasibility. Presentation
comparison separately grades F5 marker/arguments and context-reference equality;
native playback tick age and audible onset remain ungraded. Run focused tests
with `python3 -m unittest tools.tests.test_encounter_evidence`.

`encounter_audio_evidence.py` joins source-qualified package audio bindings,
original landmark reports and explicit identity reviews into a separate-clock
audio/video ledger. Every peak and shuffled-time null remains available. Full
source bindings are retained once; observations refer to them without repeating
large placement tables. JSON and gzip JSON inputs/outputs are supported.

```sh
python3 tools/encounter_audio_evidence.py build \
  --bundle /path/to/package-audio-bundle.json.gz \
  --matches video-a=/path/to/video-a-matches.json.gz \
  --matches video-b=/path/to/video-b-matches.json.gz \
  --reviews /path/to/reviews-and-video-events.json \
  --semantics /path/to/native-argument-semantics.json \
  --out /tmp/new-audio-ledger.json.gz

python3 tools/encounter_audio_evidence.py query \
  --ledger /tmp/new-audio-ledger.json.gz --controller seq_music_warbase

python3 tools/encounter_audio_evidence.py query \
  --ledger /tmp/new-audio-ledger.json.gz --recording video-b --start 569 --end 573

python3 tools/encounter_audio_evidence.py evaluate \
  --ledger /tmp/new-audio-ledger.json.gz --candidate /tmp/actual-runtime.json \
  --coverage /tmp/trusted-controller-coverage.json --out /tmp/new-audio-feedback.json
```

The bundle's `references` rows identify a reference WAV, its optional decoded
hash, media ID/tag, descriptors/events and all candidate controllers. A reviews
file has `decisions` keyed by `recording_id`, `reference` and zero-based
`peak_index`, with `status` (`supported`, `rejected`, `unresolved`) and `reason`.
Unreviewed peaks remain candidates regardless of score. Reviews may also include
`recordings`, `events` and `causal_hypotheses`. Each video/spatial event needs an
ID, recording ID and `interval_seconds`; additional frame paths, uncertainty,
camera gaps and source provenance are preserved. A sampled subtitle frame is
not a first/last visibility bound. Hypotheses reference stable evidence IDs.

Evaluation consumes actual `encounter-replay` observations or a real Go mission
driver's `presentation_emissions` (`controller_key` or `controller_name` plus
scene, `marker`, `arguments`, and source/case). Supply the controller coverage as
a separate trusted JSON list of keys or name/scene objects. Known native keys
require a matching key; a name-only emission or coverage item cannot establish
that identity. A candidate's own
coverage claim is ignored. Missing output is graded only when every possible
producer and its media/event/native-dispatch role are independently qualified.
Descriptor stream-array membership alone yields only
`possible_binding_emitted_unresolved_action_role`, including for secondary-event
release audio. Strong `compatible_controller_emitted` requires a verified WAV
hash and separately source-qualified `media_event_path_verified`,
`native_audio_transition` (`start`/`stop`) and `media_event_path_provenance`.
Sequence `action_role` is a different namespace. Missing source waveform hashes
retain candidates but block controller and argument credit. Runtime-present is
separate from audible/action-compatible, timing and gameplay causality.
The sequence marker/argument contract applies only to keyed family5 controllers.
Other keyed families, including F11 music, retain potential output and trusted
coverage but stay `unknown_runtime_controller_semantics`; even a supplied
marker0 cannot borrow F5 start credit, and covered absence is not a failure.
The driver must declare
`runtime_kind` as `offline_contract_driver` when its inputs are scripted rather
than original capture bytes. `causal_checks` remain labelled declared invariants.

`--semantics` optionally attaches independently recovered native argument/media
constraints. For highest-eligible-bit music selection, an absent required bit
only excludes a **new** selection by that update. Retained playback and queued
transitions remain possible. `evaluate --selection-context` accepts trusted
independent occurrence/state/eligibility observations when available; without
them, audible compatibility remains unknown. Do not infer silence from mask0.
Fingerprint support is never used as an audible onset or server activation.

Add `--audio-ledger` and optionally `--audio-coverage` to the existing trial suite
to include these dimensions in its real-input feedback. `encounter_evidence.py
build --audio-ledger` retains the audio namespace and links controller identities
without registering video clocks against packet time. For strikes with source
metadata or visual observations but no matched audio, omit `--matches` at build
time: sources and video frames remain queryable, and audible validation is
explicitly `not_evaluated_no_supported_audio`. Passing a scripted invariant test
does not establish walkthrough timing or audible playback.

Use [the reusable worker prompt](encounter_audio_worker_prompt.md) and
[hypothesis schema](encounter_hypotheses.schema.json) for isolated Sol iterations.
Only candidate mission files are editable; evidence, coverage and evaluators
must be immutable in the worker sandbox. Preserve existing production cues when
evidence is incomplete. Focused tests:
`python3 -m unittest tools.tests.test_encounter_audio_evidence`.

### Isolated visual-semantics field fixture

`visual_semantics_probe.py` installs `visual_semantics_probe.go.tmpl` into a
disposable copy of the server source. It refuses the checkout containing the
tool. Build that copy into the trial's private binary directory; the installer
adds no production flag or HTTP route. Its request and receipt paths are fixed
at compile time, and its manifest records the baseline and changed source hashes.

```sh
python3 tools/visual_semantics_probe.py \
  --source-root /tmp/d1-visual-trial-source \
  --source-digest '<qualified baseline digest>' \
  --request-path /run/server/visual-probe/request.json \
  --receipt-path /run/server/visual-probe/receipts.jsonl \
  --manifest /tmp/d1-visual-trial-source/visual-probe-manifest.json
```

Write a request atomically with a unique `case_id`, an explicit unexpired
`deadline_unix_milli`, and `scope: "activity"`. `action: "inspect"` records an
actually ready primary's session, scene, clock and typed controller states.
`capture` additionally requires that exact `expected_session_id`, `catalog`,
`registry`, `family`, `sensor_name`, `domain`, and a new `baseline_id`.
`publish` changes one existing JSON-pointer `field` to `value` in that captured
baseline; `restore` republishes it. A source-qualified `setup` may install a
complete typed display fixture, but is labelled qualification-only. Capture a
new baseline after setup before running individual comparisons.

The publication context uses the request deadline with a five-second cap on
caller waiting. The queued receipt retains the explicit request deadline: expiry
at guard admission refuses encryption and frozen retries. Processing admitted
before expiry, including encryption and batch assembly, can finish later; expiry
cannot recall pending bytes or bytes already handed to the transport.

Supported typed activity domains are `objective`, `timer`, `sequence`, `music`,
`hard_wipe`, `scoreboard`, `new_user`, `lifetime`, `performance`, and `object`.
JSON pointers use the models' actual serialized names, including retained legacy
keys such as `/Unknown2C` for objective `ShowTimer`. Pointer mutation never writes
memory or bypasses a codec. The ready primary and baseline must retain the exact
admission, Current, scene occurrence and sensor epoch. A changed unrelated field
requires a restore or a newly qualified capture. The projector can normalize
activation samples or generations; compare requested and committed states in the
receipt and decode the original server trace before assigning a result.

A private lane-specific adapter may register a typed `scope: "main"` domain in
the isolated source. No main mutation is supplied by default. Preserve one
controller owner per client, record A/B/A screenshots and packet/frame timing,
and distinguish this diagnostic display fixture from earned gameplay progress.
The receipt contains the actual running binary SHA256, source digest, request
hash, publication counters and whole-write outcome. It is not visual acceptance.

The [grouped device110 package](../progress_logs/2026-10-26-visual-semantics/infrastructure/actor-object-arguments109/runnable110/README.md)
reuses this private writer for a bounded twelve-state channel0/1 comparison.
Its observer, original-record decoder, real deployment preflight and one-controller
caller keep native quantitative evidence separate from pixels. Initial empty
physics targets are a bounded read-only prerequisite; ownership/source failures
never authorize a field write or a blind retry.

`inventory_js_semantics.cjs` refines an exhaustive lexical inventory with Acorn
syntax trees for live mission scripts and account-service web JavaScript/ESM.
Run it on a host with Acorn already installed, against the exact frozen source:

```sh
node tools/inventory_js_semantics.cjs \
  --source-root /tmp/qualified-source \
  --lexical-census /tmp/inventory/script-schema-symbols.jsonl \
  --output-dir /tmp/inventory
```

It writes syntax occurrences, distinct file/binding candidates, literal domains,
source hashes and parse-error coverage. Every occurrence retains its own Acorn
ID and any matching original lexical IDs. Missing lexical joins remain counted;
negative literals, regexes and templates can expose lexical-scanner limits.
Computed dynamic properties remain explicit unknowns. Methods, source metadata,
thresholds, content IDs and actual visible consumers still need lane review;
neither repeated tokens nor literal comparisons are automatically visual cases.

`inspect_cui_program.py` reads an already extracted PS3 1.24 `80802dd5` compiled
CUI program. The caller must qualify that root class from extraction provenance;
length and typed child arrays do not authenticate it. The tool performs no package
extraction or emulator access:

```sh
python3 tools/inspect_cui_program.py /path/to/program.bin --output /tmp/program.json
python3 -m unittest tools.tests.test_inspect_cui_program
```

It checks the declared resource length, signed relative offsets, allocation tag,
duplicate counts, typed schemas and complete spans. Supported arrays are child
programs (`80802cbc`, stride 8), component records (`80802c6d`, stride 16), shared
path descriptors (`8080313a`, stride 8), path pairs (`808031cc`, stride 4), and
bindings (`80802005`, stride 32). Native `0082999c` and `00881240`/`008814e0`
distinguish each binding's source component/path at `+0`/`+4` from its destination
at `+0xc`/`+0x10`. `0088cbe4`/`0088cc40`/`0088ce04` resolve a shared prefix followed
by the inline final pair; `00755204` supplies the scope/property encoding.

The output retains component indices, packed scope/property indices, signed
arguments and the opaque final eight binding bytes. It does not assign property
names, evaluate conversions or visibility, resolve arbitrary template graphs, or
prove a loaded revision or visible output. The retained-window tests distinguish
known contact Name/Level/Light paths and an independently registered text-widget
destination. Source provenance and the bounded ClanTag result are in
`progress_logs/2026-10-26-visual-semantics/identity/cui-binder-source001.json`.

### Bounded travel on a reviewed floor segment

`rpcs3_floor_travel.py` walks between two measured same-floor points using the
existing ordinary heading/stick controls. It requires a fresh container,
process/start-time, executable UUID, full player owner, exact activity selector,
gameplay admission token, Current and live trace binding. The plan records both
original point sources and their hashes. A source pin is provenance; review the
floor and its prerequisites before running. The helper does no pathfinding,
memory position writes, combat, interaction or mission-state repair.

```sh
python3 tools/rpcs3_floor_travel.py --host HOST --container EXACT_CID \
  --control /run/ctl_runtime.py --trace RUN/client-control.jsonl \
  --binding RUN/fresh-travel-binding.json --plan RUN/reviewed-floor.json \
  --lease-path /home/USER/OWN_TRIAL/control-client.lock \
  --stop-file RUN/stop-travel --output RUN/travel.jsonl --seconds 180
```

The binding contains `container`, `connection`, `admission_token` and `lifetime`
(`process: [pid,start_ticks]`, `uuid`, `owner`). Use the same host flock path as
all other controllers for that client. Create the stop file and await process
exit/lease release before giving the route or measurement control. Each leg must
show actual displacement, progress toward its reviewed endpoint, and newer
original client frames on the same activity connection. Those frames alone do
not establish sensor or combat progress. Look-only or blocked input fails immediately. A changed
body, admission, activity, Current, stale stream or departure refuses further
movement. A thin trace must retain every original client frame for that
connection, including C08 kind6, plus the original Current, leave and admission
rows. Do not manufacture timestamps or filter traffic and then weaken the guard.
Lease loss also prevents further control and pad clearing into another owner's
session. Stop/deadline checks precede each movement action and heading pulse.
Normal SSH exit acknowledges release; transport failure or forced local-holder
cleanup leaves remote release unknown. A subsequent controller must acquire the
actual host lock before acting.
The helper requests at most five minutes of travel and is not an unattended idle
substitute; bounded transport/cleanup may finish after that deadline.

Displacement and traffic alone do **not** qualify inactivity protection. Native
gameplay keeps the older digital-change and analog-category timestamps; walking
alone can leave the combined clock stale. For a bounded preparation window, add
`--input-feedback`: each leg uses Select to inspect and close the objective view,
then requires actual displacement and read-only native digital, analog and
combined clock advances. The existing inactivity probe supplies executable,
selected-user, gameplay-stage and timer-policy guards. A missed button sample,
stale category, changed policy or probe refusal fails the leg; requested inputs
are not treated as sampled inputs. Cached-clock fallback still leaves native
ages unavailable. Qualify this mode under the current owner before exposing a
second player to death, and keep its controller lease until the short measured
sequence takes over. This changes no inactivity duration or policy. The earlier
075 displacement-only controls remain historical travel checks, not evidence
that either input category or the combined clock advanced.

`rpcs3_load_gate.py` runs on a Linux container host before a short native trial's
setup deadline. Pass the owned `--client`, `--environment`, exact native `--pid`
and `--start`, expected `--ordinal`, actual `--client-ip`, own ordinary `--trace`,
and fresh `--output`. The observed Current+0x90 is the Ordinal, not a general Index.
It waits up to120 seconds for the first-person camera and advancing, recent BAP
traffic scoped through per-connection client metadata, while holding process/start/
executable identity and verifying the PINE peer. A published Current alone
does not establish playable admission. Loading observations and refusals are
retained; the helper sends no input or memory writes. Run the trial's full
selected-player/owner/source qualification once after admission. An ownership or
source failure there remains terminal; this gate does not retry it or start any
experiment deadline while the world is loading.

The [Orbis lab tools](ps4/README.md) cover the CUSA00219 01.33 emulator
startup profile, shadNet sign-in, signed package catalog, item index and
cross-build incident index extraction. `ps4/scene_catalog.py` exports the native
placed-sensor closure, and `ps4/roi_campaign_sources.py` joins its squad/member
alternatives and AI routing without inferring encounter activation.
Its optional `--spatial-output FILE --spatial-squad REGISTRY:1:INDEX` mode also
requires `--native-image` and `--legacy-elf`; it joins the complete squad,
point and region layouts before exporting scoped actor placement candidates.
Those points establish neither player floor nor continuous safe paths.
`ps4/roi_campaign_scalar_defaults.py --image EBOOT --schemas SCHEMA_FIELDS.json
--output DEFAULTS.json` qualifies the fresh native profile's scalar initialization,
including every typed default write. The offline `v2/cmd/d1-roi-profile-defaults`
helper requires `-local-store-fixture -db -account -character -evidence` and
adopts that baseline only with explicit local-fixture provenance; stop all fixture
writers first. It preserves existing native values and rejects imported profiles.
It grants no items or completion. Unknown profiles receive no automatic backfill.

For an explicitly authorized, fully unlocked local selection fixture,
`v2/cmd/d1-roi-campaign-fixture -local-store-fixture -supply-main-campaign -db
STOPPED_COPY -account OWNER -character CHARACTER -evidence PROVENANCE` supplies
the13 ordered main quest claims through ordinary Store objective and vendor
APIs. Preserve a backup and stop every fixture writer first. The receipt lists
each supplied step, the terminal native stage and declared SIVA Cache Key.
This is supplied prerequisite state: it creates no campaign activity awards,
native gameplay/film events or Young Wolf's Howl. Existing unrelated quests and
native values remain intact; replay grants no second key.

`ps4/inventory_layout.py` joins native reference ranges to public bucket hashes
and checks the executable's 340-entry profile array. `ps4/dynamic_type.py`
normalizes script-defined class metadata while preserving the distinction
between storage offsets and method ordinals. Their inputs and limits are in the
[Orbis tools guide](ps4/README.md).

`ps4/roi_strike_contract.py` preserves scoped native candidate tiers, entity
placements and firing-area routes. `ps4/roi_strike_collectible_layout.py` joins
registered executable GUID/typed-field metadata before extracting the Wretched
Eye Hoard's native target. Its importable `native_type_index(image)` and
`native_fields_for_schema(image, schema, index=None)` resolve all14,848 installed
source IDs, including classes whose GUID changed. Recursive kind11 metadata
retains fixed-array counts, strides and child fields; a complete old/new typed
order comparison is required before using an old consumer offset. Usage,
private input requirements and limits are in
the [Orbis tools guide](ps4/README.md); extracted source and acceptance limits
are in the [Wretched Eye log](../progress_logs/ps4-port/roi-strike.md).

`ps4/roi_raid_quest_contract.py` validates the separate Metal and Flesh
objectives, native Shiro action and two-key declaration.
`ps4/roi_raid_foundry_contract.py` retains native station/beacon event and
expression operands with independent executable layout joins. Reproduction
commands and the unqualified voltage/deposit boundary are in the
[Wrath log](../progress_logs/ps4-port/roi-raid.md).
`ps4/roi_raid_monitor_contract.py` joins the installed Foundry monitor class
through the complete native type index, GUID registry, ELF relocations and
reflected method table to its actual count/identifier producer. That report
does not contain personal voltage, deposit or charge credit.
Pass `--network-descriptors <schema-fields.json>` from the qualified native
descriptor export to include the independent F27 authority/report wire closure.
`ps4/roi_raid_foundry_attached_contract.py --native-image PRIVATE_ELF
--tags PRIVATE_BEACON_AND_CHILD_TAGS --output OUTPUT.json.gz` preserves the
beacon-related conditional attachment tree and two actual effect identifiers.
The default export leaves predicates, recipient attribution, stacks and lifetime
unqualified; no positive personal Voltage credit follows from this export.
`--runtime` additionally retains its actual64-target native pattern updater,
source countdown parameters and the F24 getter/authority-echo negative control.
`--conditions` adds the native inclusive four-stack callback, real charged-effect
creation, distinct countdown-expiry flag and attached-identifier match/cleanup
consumers. `--station` includes those passes and the station's native eligibility
check, positive charged-effect predicate and accepted-use cleanup/action sequence.
Its generic criterion-bypass flag remains explicit; ordinary UI caller flags
and personal station attribution need separate evidence. Repeated `--tags`
directories must include the fragment/charged/flag entity closures, property
adapter `80aacb9d` and, for `--station`, the actual station component/entity and
accepted-use pattern. `--validate` runs the station pass against the supplied
source plus eight independently changed source controls and writes their
rejections. See [Foundry effect boundaries](../notes/ps4-raid-foundry-effects.md).
`--punishment` includes those passes plus the expiry flag's lifetime and the
real charge-detonation holder/event/damage resource with native damage dispatch.
It additionally needs `8179ee73`, `8179ee96`, `8179eedf`, `8179eeed` and named
metadata `80aacba2`. Combining `--punishment --validate` checks eleven source
mutations. The original punishment filter assignment remains unrecovered.

`ps4/roi_raid_contact_contract.py` follows the beacon's actual kind26 callback
registration, contact queue update and target-payload consumer. It retains the
empty installed payload list and the still-unqualified personal pickup boundary.
`ps4/roi_raid_named_incident_contract.py --native-image PRIVATE_ELF
--tags PRIVATE_ACCEPTED_USE_AND_INCIDENT_TAGS --network-fields SCHEMA_FIELDS.json
--output OUTPUT.json.gz` joins the station, three Siege sockets and Aksis back
accepted-use actions to the native incident registry and actual player-payload
factory/manager. Aksis1932 uses selector3/player; its2290 companion has selector0
and is explicitly excluded from the player decoder. The source actions precede
the back pattern's context rebind. The native38-byte payload identifies a player
but contains no target sensor or position, so admission/current-life and each
encounter's physical provenance remain serving responsibilities.
`ps4/roi_raid_siege_contract.py` retains the Siege rig/skiff, physical part
assets, carried/released children, complete component endpoint bindings and20
complete executable layout joins. It extracts the distinct installed ten-second
carry countdown and release-effect lifetime, plus three part effect identifiers.
The rig's three child interactables retain their exact accepted-use patterns
whose distinct named-action identifiers match the individual repair parts.
Ordinary use of the map's
hard-named physical parts is reconstructed; the export does not establish a
installed-socket report or native gameplay acceptance. See the
[Siege log](../progress_logs/ps4-port/roi-raid-siege.md).

`ps4/roi_raid_aksis_contract.py` retains Aksis controller/candidate/AI identities
and native gate descriptors. `ps4/roi_raid_aksis_input_contract.py` follows the
chest damageable, weakspot attachment/interactable, reflected native method
tables and empty contact-payload boundary. These exporters generate no gameplay
observations. Usage and acceptance limits are in the
[Aksis log](../progress_logs/ps4-port/roi-raid-aksis.md).

`ps4/roi_raid_aksis_projectile_contract.py --native-image PRIVATE_ELF
--tags PRIVATE_TAGS --output OUTPUT.json.gz` joins the named weapon barrel to
its two native typed resource fields and retains the exact native getters.
The source variants reference distinct Arc/Solar/Void entities. This does not
identify an observed shot, charge duration, projectile allocation or impact.
Add `--damage-labels` for the three actual projectile impulses and their native
225-entry classification dictionary. Add `--hit-producer` for version3, which
also checks the independent hit+28 → context+2e4 → C12+4b copies and compact
codec. Neither joins the script impulse's import to an observed cannon hit.
The native 14-flag, 56-bit decoder is separate from the PS3 shotgun helper;
two source cannon labels also occur in an actual Golden Gun-associated report.
See [the source and seven instruction controls](../progress_logs/ps4-port/roi-raid-aksis-projectile-hit-validation.json).
`--damage-rules` adds version4, the shared Servitor section and actual native
include/exclude rule, overlap and first-match scale consumers. Supply metadata
`80aac4e7` and damage component `8179e486` as additional dependencies. Its rule
accepts types1/2/3 and label3; that rule alone does not enforce element matching
or cannon charge time. Eight instruction/data mutations reject.
`--package-class-report REPORT.txt` adds version5, joining the actual native
global class selector to the installed dictionary. Generate the public metadata
report with `tag_meta -v d1_roi PACKAGES 80aacb82 --same-reference`; exactly one
`808006ba` entry is required. The exporter verifies its GUID/registry, cached
lookup and native type comparison. Seven changed report/instruction controls
reject. This option implies `--hit-producer`; it generates no gameplay fact.

`ps4/roi_raid_managed_object_contract.py --native-image PRIVATE_ELF
--output OUTPUT.json.gz` checks the F4 creation branch's authoritative Source
reference, construction context and fresh entity allocation. This branch does
not adopt an existing autonomous cannon/charge drop. Five actual instruction
controls and the explicit scope limit are in
[the source validation](../progress_logs/ps4-port/roi-raid-managed-object-validation.json).

`ps4/roi_raid_aksis_impact_contract.py --native-image PRIVATE_ELF --tags TAGS
--tags VENT_ENTITY_COMPONENTS --tags SHARED_METADATA --output OUTPUT.json.gz`
retains all seven actual vent damage components, type4-only source rules and
zero-vitality response entities. It also follows the charge contact-created
entity to its numeric action18 registration/indirect dispatch. This supplies no
attributed impact or consumed charge. See
[the source controls](../progress_logs/ps4-port/roi-raid-aksis-impact-validation.json).

`ps4/roi_raid_aksis_carry_contract.py` additionally accepts `--clock-control`
to preserve the shared charge's accepted-use pattern and its native local
countdown-control receiver. Supply the existing carry dependencies plus charge
components `817ec38b`/`817ec38f`, pattern `817ec397`, and adapter `8165e3d0`.
The state byte13 is retained numerically. This path does not produce a BAP
possession, throw or impact receipt; the default version3 export is preserved.

`ps4/roi_raid_aksis_pillar_contract.py --native-image PRIVATE_ELF
--tags PRIVATE_COMPONENTS --source PRIVATE_SCENE.json.gz --volumes VOLUMES.json.gz
--network-fields PRIVATE_SCHEMA_FIELDS.json --output OUTPUT.json.gz` joins the
actual pillar/monitor references, full Aksis controller closure, volume geometry,
native Exclude/Inside consumer and F28 count/echo producer. Repeated `--tags`
directories merge extracted resources. The output is a query source contract;
it does not establish safe floor, a live personal sample or earned survival.

`ps4/trigger_volumes.py` ports scoped F58 geometry through complete native/legacy
typed layout joins and validates declared identities, transforms and bounds.
Its output is source geometry, not safe floor or a live personal monitor event.
See the [Orbis tools guide](ps4/README.md) for required inputs and exact scope.

`tools/ps4/incident_indices.py LEGACY_REPORT ORBIS_REGISTRY OUTPUT
--native-only-output NATIVE_ONLY_OUTPUT` reproduces both the cross-build incident
hash join and the installed native-only identities. The latter retains ordered
compound events in a distinct internal canonical range after the legacy catalog;
it assigns no legacy meaning to an unmatched native hash. The bounded server
contract and source checksums are in
`progress_logs/ps4-port/roi-native-incident-union.json`.

The same `roi_campaign_sources.py` export accepts `--actor-output FILE` with
repeated `--actor-template HEX` and both metadata images. It joins the complete
AI-definition field order from the existing PS3 interface reference to its
native offset, then exports the typed interface name hash and resource checksums.
That identity is distinct from the placed entity name. A matching native combat
report remains necessary to qualify its use as a terminal combatant binding;
`progress_logs/ps4-port/roi-king-stealth-combatant.json` records the King example.

Add repeated `--actor-squad REGISTRY:1:INDEX` to that identity export to retain
all authored member/tier placement arguments and resolve each combatant from its
typed initializer override, falling back to the base interface only on the
empty-name sentinel. The exporter checks the complete old/native initializer and
interface field order. See `notes/fixed-actor-combat-identity.md` for the recovered
producer rule; candidate choice names and display identity remain separate.

The build56578 native F1 quota consumer can be reproduced with
`ps4/squad_feedback_contract.py --image EBOOT --wire-descriptors SCHEMA_FIELDS
--output OUTPUT.json.gz`. It exports the getter, member-removal increment and
generation-reset contract, preserving the distinction between a reference
predicate, consumed quota and a kill. See the
[PS4 tool index](ps4/README.md) for scope and source artifacts.

`ps4/roi_raid_foundry_station_contract.py` joins the installed Foundry station
F27/F58 pairs to the native filtered-volume getter and exact source-F12 player
predicate. It checks the complete97 managed-controller closure for other
explicit references to the borrowed filters; `--validate` rejects five source
mutations. Inputs and reproduction are documented in
`progress_logs/ps4-port/roi-raid-foundry-station-probe.md`. The output qualifies
a bounded occupancy query, with no observed deposit or Voltage ownership claim.

The existing `ps4/roi_raid_foundry_attached_contract.py --ui-callers` additionally
exports the registered25c8 selected-interaction query's flags0 path through the
2ac3 interface, distinct from helper callers passing bypass flags0x3f. It retains
the ordinary input/owner acceptance limit explicitly. Earlier source export
versions remain reproducible without the new option.
Add `--guardian-components PRIVATE_CAPTURE` and the corresponding source tag
directory to qualify the retained owner-guarded Guardian definition80b1a06f
as the source of runtime25c8. The exporter pins that capture's checksum and
exports only its definition/schema/view join and hashes, without private
component addresses. The v7 artifact and mutation controls are documented in
`notes/ps4-raid-foundry-station.md`.

`ps4/damage_status_contract.py` exports the exact56578 native damage getter and
source meter definitions. `ps4/damage_observe.py` consumes that contract for
bounded read-only player or independently source-bound target observation. It
pins process lifetime, fingerprints native functions and validates full entity
and component handles, typed meter arrays and stable before/after state. It has
no write mode. Current/secondary fractions remain separate; unmodified maxima
do not include optional native player-section modifiers. See
`notes/ps4-damage-observation.md` for commands and interpretation limits.
Run its offline controls with
`PYTHONPATH=tools/ps4 python3 -m unittest discover -s tools/ps4 -p test_damage_observe.py`.

`ps4/roi_raid_siege_observation_contract.py` specializes those getter proofs for
the exact installed Siege rig F4:0 and its five independent damage meters. It
accepts `--native-image`, repeated `--tags`, `--player-definition`, the original
`--reference-node-definition`, `--output` and `--validation`. Its compact output
works with the existing read-only observer using managed config `8179f62e` and
trial-owner-qualified full allocation/owner/component handles. It also retains
local expression/device links as source evidence, without assigning turret/core
roles, invoking a setter or converting meter changes into raid progress. See
`progress_logs/ps4-port/roi-raid-siege-ingress.md` for the bounded runbook.

`ps4/vitality_refresh.py` separately provides an explicit, player-only
current-meter0 refill for the source-qualified56578 Hunter. It is read-only by
default and requires the owned PID/start/body plus the damage contract. Add
`--refresh --seconds 60 --output NEW.jsonl` for a bounded window, or `--once`
to stop after the first verified refill. It preserves maxima, secondary rows,
other current meters, death flags and every target/mission resource. Immediate
four-byte readback is separate from later native damage/bookkeeping updates;
uncertain writes or ownership/death changes stop without retry. It does not
restore old damage or generate gameplay activity/credit. See
`notes/ps4-damage-observation.md` for exact source and native proof limits.
Safety controls: `python3 tools/ps4/test_vitality_refresh.py`.

`ps4/renderer_range_controls.py` compiles the supplied original/candidate
`ClampRangeSize` bodies in a bounded standard-library VMA fixture. Expected
assertions throw in that isolated harness; production assertions remain intact.
`ps4/renderer_sharp_fetch_controls.py` compiles supplied actual SharpFetch and
constructor bodies with a controlled IR-word adapter. It reproduces the
baseline mixed-immediate/partial-width promotion errors and checks descriptor
word preservation. Both run offline without a GPU or guest process:

```sh
python3 tools/ps4/renderer_range_controls.py \
  --original PRIVATE_BASE/src/core/memory.cpp \
  --candidate PRIVATE_OBSERVER/src/core/memory.cpp --output-dir PRIVATE_RESULTS/ranges
python3 tools/ps4/renderer_sharp_fetch_controls.py \
  --resource-header PRIVATE_BASE/src/shader_recompiler/resource.h \
  --original PRIVATE_BASE/src/shader_recompiler/ir/passes/resource_patching_pass.cpp \
  --candidate PRIVATE_FIX/src/shader_recompiler/ir/passes/resource_patching_pass.cpp \
  --output-dir PRIVATE_RESULTS/sharp
```

These controls establish source behavior, not native crash attribution. See
`notes/ps4-renderer-ranges.md` and its separate diagnostic/fix patch provenance.

`tools/ps4/roi_raid_carry_dispatch_contract.py` retains the build-56578 local
carry-command receiver and ownership-event producer using installed source,
class metadata, ELF relocations and bounded native instructions. It consumes
the earlier intrinsic carry contract and an independently retained private
owned-Guardian component inventory. Its five source controls reject changed
bindings/handlers; C12 pickup publication and exact allocation remain separate.
See `tools/ps4/README.md` for the reproduction arguments.

The PS4 `tools/ps4/roi_iron_temple_interaction_contract.py` exporter recovers the
three authored brazier availability flags and their character-history slots,
with bounded native consumer proof and five source mutation controls. See
`tools/ps4/README.md` for the private-input command and the distinction between
source bindings, reconstructed availability policy and actual accepted use.

`tools/ps4/roi_iron_temple_use_contract.py` recovers the three placed brazier
accepted-use messages and their selector3 initiating-player payload, and rejects
the prior F4-getter assumption because the installed getter gates are disabled.
Its source contract and nine mutation controls are documented in the PS4 README;
normal native interaction and persisted credit remain distinct evidence.

`ps4/roi_plaguelands_scan_contract.py` joins the opening F63 controller to its
separate unmanaged scenario placement and physical scanner. It preserves the
inherited duration and native scan-progress contract, with eight mutation
controls and an optional independent earned-scan receipt. Private-input usage
and evidence boundaries are documented in `tools/ps4/README.md`.

For arbitrary-coordinate travel on the local PS4 lab client, see
[the shadPS4 placement helper](ps4/README.md#arbitrary-coordinates-within-a-loaded-ps4-map).
