# 2026-09-17 — Package rosters and native initial-state experiments

Follow-up to `2026-09-17-package-sensor-state.md`. User requested empirical
trials of package-derived initialization, annotated defaults, Tower travel and
translation to the Guardian intro. No game executable changes were made.

## Environment and provenance

Headless custom RPCS3 on a7950x, container d1-tower-pair-2-20260913, PINE/remote
pad through `tools/rpcs3ctl.py`. RPCS3 build 0.0.42-1-8c36f4a6,
fix/nv0039-destiny-gather-cfg-validation. Executable UUID
PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Private local servers bound 192.168.1.196, isolated SQLite databases, explicit
test seeds. Public RPCN was necessary because the emulator requires protocol32
and the local test RPCN advertised30. Credentials are not included here.

Raw extracts, full traces and screenshots stayed in ignored
`.d1/runlogs/generated-bubbles-20260917/`. Static schema decoding used
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8,
with existing manifest
`progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.ps3capture.elf.patches.json`.

## Static expansion

Resolved scenario80c7a005 and intro scenario80cb800d through scene entries and
three resource-list groups. The prior guessed parent field is an entity-table
reference, not sensor inheritance. Combatants can implicitly register squad
sensors; the family1 schema pair is an explicit annotation. Empty indirect
placements are patched out and do not imply unresolved sensors.

Exact scene/registry comparisons and dependency hashes are preserved in
`captures/ps3/analysis/sensor-catalog-20260917/complete-scene-comparison.json`
and `complete-scene-sources.json`. These are static metadata and read-only
emulator observations, not new hardware captures. Six scene comparisons have
identical key/family/index sets and schema pairs: Plaza109, Hangar115,
Breach249, Divide136, Dock121, departure movie22.

## Tower trials

1. Unmodified server: fresh Plaza109, no initial-pending sensors.
2. Native resets for placed scene resources (common admission preserved):
   Plaza109 and Hangar115 both reached zero initial-pending sensors. Amanda
   was absent. Stayed connected in Hangar for roughly140seconds. The return
   was stopped before a complete purge/dwell, so it is not a round-trip pass.
3. Minimal actor generation/enabled fields: Amanda appeared, standing. Enabling
   every actor also enabled authored inactive alternatives. This is why the
   final defaults are explicit per named actor, not “enable all”.
4. Active/inactive actor policy plus family40 task/state/serial defaults:
   Amanda seated in her normal pose. Full automatic Plaza→Hangar→Plaza route
   passed in150.44seconds, both NPC labels recognized and both 60-second dwells.
   This still used the captured roster, with generated scene values.
5. Fully package-generated roster: Hangar loaded and Amanda appeared, but
   return produced bird. The first return diff showed three added object
   activation records. Removing those did not fix it. A second comparison
   exposed that common player/cinematic records from initial Plaza were also
   being reset on Hangar arrival, unlike the captured Hangar state. Record
   order differed too; identity sets did not.
6. Destination-only initialization: leave activity-wide common and cinematic
   registries alone during crossings. The per-client bootstrap still supplies
   those records, and shared player admission remains explicitly projected.
   Live result is recorded below after completion.

The typed object encoder matches the native auth prefix, but the object
activation trial is not accepted as an end-to-end device-state implementation.
Reset-only devices stay inactive. Actor and performance defaults are the
validated social subset; package names alone do not choose animation tasks.

Automation needed an independent correctness fix: Tower return can clear the
player's primary +DC transform handle while +440 remains current. The social
camera path now accepts that documented null-primary case only after validating
its secondary table generation and camera proximity. First-person dual-handle
checks remain unchanged. Social physics history uses the capsule center,
not the third-person camera's height. Eight actor-control tests pass. OCR uses
a wider NPC-label region and a multiline crop mode; optional review records a
miss without falsely labelling it a visual pass.

### Fully generated scenes and the ownership correction

Trial6 completed: `generated3-roundtrip` passed Plaza→Hangar→Plaza in150.08s,
with both NPC OCR checks and60-second dwells. The changed package record order
was therefore not the bird cause. Common admission has an activity lifetime;
it must not be reset with each destination's placed resources.

The same build entered previously uncaptured Tower North (wire0/map0): all 100
package-listed sensors existed, none pending,17 NPC units. Eva Levante was
visually identified at[-68.983,41.926,-6.496]. North actors used explicit
inferred active/inactive annotations rather than a North capture. Returning to
Plaza reached109 initialized sensors and stayed connected, but had zero NPC
units. Initialization completeness is not an NPC-spawn assertion.

Native owner-handler RE resolved the problem: `001d92b4` compares ownership
slots with the CURRENT map slice-set returned by `0014dcf4`. Debug strings call
this `authority-over-current-slice-set`;64 is the separate global domain.
Sensor+0x3c carries the same map index. The old mapping from destination to
owner slot was backwards: slot3 when traveling Plaza→Hangar refers to the
SOURCE Plaza, and slot2 for Hangar→Plaza refers to the source Hangar. North→Plaza
must retire0, not2. The generalized rule is source wire index >>3, limited to
map slots 0..63. It also preserves native Guardian Breach→Divide slot3 and
Divide→Dock slot12. Durable disassembly/string evidence is
`captures/ps3/analysis/sensor-catalog-20260917/native-owner-excerpts.txt`.

Build5 restores the three annotated Plaza device defaults while preserving
common admission on crossings, and uses the source-derived owner rule. A first
boot stopped with Marionberry before any BAP stream; fresh RPCS3 boot reached
orbit with the same server. One earlier SPU LLVM boot stalled before orbit;
SPU Interpreter(fast) was used temporarily for these later trials. This is a
test-container setting, not a change to the committed player configuration.

Build5 results: initial North route stopped after returning because the
read-only actor inspector caught a transient camera-owner mismatch. It succeeded
on retry without any guard relaxation. A manual Rahool inspection showed his
model and label; Plaza had109 sensors,0pending. The driver now retries only that
specific read-only arrival race for up to15s; it never retries a failed write.

The subsequent strict Hangar route passed in150.14s, both NPC labels and both
60-second dwells. The next North round trip completed in158.61s with both labels
and dwells. Its original offline verifier reported unverified solely because it
required snapshots >1000bytes: the new North initialization has75 records in
991bytes. Reanalysis decoding record framing instead of the size heuristic
passes all seven protocol checks, including source slot0 reacquisition. The
original driver verdict is preserved in the compact evidence. This session
visited North twice, Hangar once, and returned to a populated Plaza each time.

Compact verdicts and three screenshots are durable under
`captures/rpcs3/analysis/20260917-generated-bubbles/`; these are emulator/private-
server evidence, not hardware captures. Restored Plaza object defaults did not
reproduce bird, but individual ball/device interactions were not tested.

## Guardian reset / trigger experiment

An opt-in research hook replaced authoritative initial values for local area
resources, preserving mission992bb471, music3c2f5ed5 and common4786c0e0. This
first experiment changes values in the existing admission roster; it does not
claim to replace all Guardian admission/control envelopes. The embedded static
catalog independently supplies each complete scene roster.

Both intro cinematics retired normally. At11:06:25 local time the outdoor
scene had139 registered sensors, zero initial-pending and zero update-pending,
but remained on a black loading screen (camera mode5). The existing gameplay
spawn continuation requires the `ecf574b5:29:31` encounter-loaded event. Native
reset leaves that player trigger disabled. The setup helper timed out while
waiting for a playable camera; no gameplay movement had been sent.

At11:08:29, sent four package-identified outdoor player-trigger defaults using
schema `80800463`: enabled=true, signed time-like field0. They are the named
`pt_bubble`, `pt_ab`, `pt_ab_1`, `pt_ab_2`; their encoded auth record is35bits
`f000000000`. At11:08:30.844 the server handled gameplay-spawn and the client
became playable (camera 4). The roster still had139 sensors, 0 pending. This is a
causal server-state intervention without a client patch or position write.
It tests the four-record bundle; the existing event decoder identifies
`pt_bubble` as the event gating the spawn continuation.

Subsequent local scene initialization uses the same typed enabled trigger
policy, while other local families remain reset-only. The known24-hop route
then started from the outdoor spawn, using guarded physics relocation and
ordinary controller inputs at boundaries and interactions.

### Guardian outcome and limits

The trigger-enabled Breach had249 sensors, 0 pending. The 24-hop route passed in
368.90s: normal pickup granted the Khvostov and equipped it, ammo25 appeared,
then R1 reduced it to24. The next four measured hops passed in57.17s, including
signals `fc0e45a3:29:108`,109,110,118. A controller-driven turn showed a level1
Dreg approaching and attacking at close range. A damage-pool scale 100 assist
was applied only after the rifle trial, then restored successfully before
stopping the emulator. Existing mission commands still produced the lights,
weapon sequence and encounter activation; this was not a package-generated
mission script. Actor-table entries alone were not treated as enemy proof.

The Guardian hook changes local initial VALUES in the existing admission
rosters. The package-only complete roster comparison is a separate result,
now exact for all nine listed Tower/intro scenes, including the freshly observed
139-sensor outdoor and 24-sensor opening-movie registries. The normal Guardian
adapters retain their existing captured gameplay values after this experiment.
No late mission, ambient animation equivalence, player death/revisit, or new
multiplayer trial was conducted with these generated defaults.

### Reproducing the temporary state experiment

The research hook is preserved in
`progress_logs/research_patches/20260917-sensor-initialization-probe.patch` and
is NOT compiled into the normal server. `git apply --check` passes after its
removal. Apply in an isolated checkout, build the server, and use one owned
headless RPCS3 client with a fresh `guardian-intro` database:

```sh
git apply progress_logs/research_patches/20260917-sensor-initialization-probe.patch
go build -o .d1/bin/d1-sensor-experiment ./v2/cmd/d1-v2-server
```

Set `D1_GUARDIAN_INITIAL_MODE_FILE` to an ignored text file containing `reset`
or `triggers`; the latter enables local schema `80800463` player triggers and
leaves other local families at native reset. Mission/music/common admission
is excluded. `D1_SENSOR_PROBE_FILE` optionally points to a JSON file with exact
keys `ID` and `BodyHex`. A new ID sends that strictly parsed initial-sensor body
once, in place of an empty S05 keepalive, with its live epoch/sequence. It does
not accept ownership headers or inventory messages. The hook is intentionally
single-client research tooling, not an operator or production API.

For the successful outdoor intervention, the following prepares the four
package-selected trigger records (no network I/O itself):

```python
import json, sys
from pathlib import Path
sys.path.insert(0, 'tools')
from patrol_sensor_probe import encode_records
catalog = json.loads(Path('v2/internal/bap/content/guardian_sensor_catalog.json').read_text())
scene = next(s for s in catalog['scenario']['scenes'] if s['state_hash'] == 'da43c5ad')
records = [dict(key=s['key'], variant=s['variant'], index=s['index'],
                bits=35, payload_hex='f000000000')
           for s in scene['sensors']
           if s['key'] == 'ecf574b5' and s['auth_schema'] == '80800463']
request = dict(ID='outdoor-enabled-triggers',
               BodyHex=encode_records(records, stream_start=False).hex())
# Write atomically to the ignored file configured by D1_SENSOR_PROBE_FILE.
```

Use `rpcs3_guardian_intro.py` with a generous `--timeout 900`; the first-time
setup pages and unskipped cinematics take several minutes. The reset-only trial
intentionally does not reach its playable-camera checkpoint until the trigger
intervention. After a validated camera 4 actor appears, use
`rpcs3_mission_route.py replay tools/input_examples/routes/guardian_first_weapon.json`.
The encounter subset is hops 24..27 of `guardian_complete.json` (zero-based).
For the Tower proof use `rpcs3_memory_drive.py` with the Amanda and Eva routes;
require both NPC checks and the protocol checks, including the 60-second dwells.

### Final cleanup and verification

Removed the research hooks and left only their replayable patch. Stopped the
owned RPCS3 and local server, restored the test container's original network,
RPCN and SPU configuration, and confirmed RPCS3 was no longer running. No
production deployment or unrelated emulator processes were changed.

Production-code verification passed: `go test -p 1 ./...`, staticcheck for
`./v2/internal/bap/...`, and34 focused Python tests (catalog extraction,
actor guards and bubble-driving verification). The final Go run initially
failed during linking because the Mac had only a few hundred MiB free. Clearing
the rebuildable Go cache freed roughly4GiB; the clean serial rerun passed.
`git diff --check` and research-patch application checks also passed.
