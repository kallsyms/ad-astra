# Static encounter workflow and remaining Crota implementation

Requested scope: extend offline package analysis, document reusable component
semantics, and implement the remaining PS3 1.24 Crota encounters before targeted
native acceptance. Existing uncommitted work is preserved.

## Work list

- [x] Join scoped sensor/controller exports with volumes, entity components,
      AI policies and supported pattern/action definitions; preserve provenance
      and unresolved edges rather than infer behavior from names.
- [x] Document the extraction workflow, known families, native/server ownership
      boundary, evidence requirements and independent static checks.
- [ ] Extract the remaining raid encounter bindings and reconcile original D1
      walkthroughs with the installed package revision.
- [ ] Implement remaining bridge progression, hallway, Deathsinger and Crota
      using native mechanisms and shared server helpers; cover recovery and
      progression gates against soft locks.
- [ ] Run focused/offline integration checks and targeted RPCS3 acceptance;
      record actual outcomes and unresolved behavior without overstating parity.
- [ ] Run applicable quality checks and restore owned trial processes/config.

## Extractor implementation and first result

Added `package_encounter_graph.py`, integrated through the existing catalog's
`--encounter-output`, plus `package_map_approaches.py`. The initial Crota graph
resolved475 controller placements and75 volume definitions. Its explicit
relationships include monitor/trigger sources, holder entities, squad
definitions, AI policy rows, entity components and supported conditional/timer
actions. Untyped tag/sensor matches remain separately labeled candidates.

Independent poison and relic evidence exposed and corrected two parser mistakes
before using it for implementation: attachment entity follows a control word,
and countdown rate is a byte rather than a word. Four new behavioral/invalid
input tests pass, as do all19 package-tool tests. The fixtures contain small
registered metadata records, not game binaries or captured account data.

Static destination-table discovery found all16 lantern instances of810b001e
in810b000a. Their map-derived coordinates match previously observed lamps.
The durable candidate export is under
`captures/ps3/analysis/20261007-encounter-workflow/`. Nearby candidate positions
are not yet floor-verified or accepted teleport routes. The user specifically
requested using this technique to avoid repeated visual traversal.

Technique and known types are documented in
`notes/static-encounter-reconstruction.md`, linked from mission scripting and
the tools README. Headless Ghidra can open the root project; existing imported
no-return metadata truncates decompilation. The first read-only normalization
attempt hit local disk exhaustion. Archive verified older bulk media before
retrying; no game executable or permanent Ghidra program edit was made.

References consulted: DestinyTracker's February 14, 2015 Crota guide and Bungie
forum guide91730331. Guides describe intended gameplay, not wire layouts or
authoritative native timing. Later Age of Triumph/D2 rules are out of scope.

The `rpcs3-control` skill applies to native trials. Local disk has about198MiB
available at start; package analysis, builds and bulk evidence use the existing
isolated a3950x research workspace. No running Ghidra MCP instance was discovered
at start; recover the previous headless/native-analysis tooling before new RE.

### Read-only consumer check and coordinate queries

Recovered local headless capacity by archiving 1,538 old ignored Guardian trial
PNGs (956,420,279 bytes) to the a3950x research workspace. Checksum dry runs
verified the remote copy before removing the redundant local PNGs; associated
logs/JSON remain local. The read-only normalization then completed, confirming
005dd100's true/false target partition and00c0d82c's predicate inversion. The
headless session discarded all analysis changes; no executable was patched.

The approach exporter now also accepts a scoped sensor from the encounter
graph. It follows decoded monitor/trigger volume references, emits outside
bounding-envelope XY approaches and requires independent floor-Z evidence.
This deliberately avoids treating a tall trigger's bottom as walkable terrain.
Nonidentity transforms and absent geometry stay unresolved. Three behavioral
edge-case tests bring the package-tool suite to22 passing tests.

### Native action cohort and map-coordinate trial AM

Read-only Ghidra recovered80802afd's selected-target context and808023fc's
three-property predicate. The exporter preserves those nested actions instead
of flattening Crota's immunity attachment onto its caller. Iterator category1,
the three property names and the immunity trigger remain unresolved. Compact
consumer evidence is tracked in
`captures/ps3/analysis/20261007-encounter-workflow/crota-immunity-consumers.json`.
An additional independent fixture test brings package-tool tests to23 passing.
The refreshed Crota graph contains475 controllers,953 definitions and209
unresolved references at depth4 with the boss/pattern roots selected.

AM used the existing custom LLVM RPCS3 on a3950x, a disposable copy of the raid
DB and the marker-free EBOOT described by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The normal raid was selected in the Director. Entrance plate and native descent
were exercised before the new coordinate probe. Package810b000a placement23
is the first gameplay lamp; placement indices are not lamp ordinals.

The candidate(6,-210,-963.6292) reached the lamp but settled to
(6.0109,-209.9991,-963.8754), outside the existing relocation tolerance. The
write was inspected rather than retried blindly. After checkpoint recovery, the
measured pose passed guarded replay twice. Short ordinary forward movement
produced native illumination1 and a running lamp countdown. Thralls were visible
and attacking. Darkness decrement and survival of the eventual explosion were
not verified in this trial. Combat deaths between probes also exercised the
existing native checkpoint reload; this was not a clean encounter completion.
A120-second player-only damage refresh was attempted for the last probe; it
terminated on loss of playable camera. No enemy health, lamp state or mission
progress was written. Preserve the negative result instead of treating the
attempted assist as invulnerability.

Compact evidence and the reusable route are tracked at
`captures/rpcs3/analysis/20261007-encounter-workflow/lantern-coordinate-trial.json`
and `tools/input_examples/routes/crotas_end_static_first_lantern.json`.
All16 anchors are exported, but only this new approach was investigated.

Owned RPCS3 PID74, the two trial containers and the local trace-stream SSH
process were stopped. Original binary, server start script, client configuration
and launch script were restored and checked against their pre-trial SHA256s.
The task retains no new server encounter implementation yet: bridge defense,
hallway, Deathsinger and finale still need the control/recovery links below.

### Remaining implementation boundary

The scoped remaining-encounter controller/AI subset is retained in
`captures/ps3/analysis/20261007-encounter-workflow/crota-remaining-bindings.json`.
The current-technique note now maps each remaining phase to concrete bindings
and its unresolved activation/recovery requirements. This includes the two
separate Crota controllers, optional chest versus mandatory checkpoint gates,
and the empty-participant monitor edge case.

Read-only normalization of00256e30 confirmed the existing actor command queue
revision/cursor model. The command queue is copied by00287cb4;00288320 tests
completion and00288048 advances the cursor.0028817c/00288398 inspect the
separate value selector for completion/time behavior. These do not yet recover
which command starts Deathsong. The next dispatch target is002879e4, followed by
its per-key native implementation and the boss component bindings. Do not label
ActorHashCommand as a Deathsong trigger from a matching hash alone.

Validation for the workflow changes:23 package-tool behavioral tests passed,
Python compilation passed, the new reusable route passed schema validation,
and git diff --check passed. The trial binary built successfully on a3950x.
No whole-raid completion, later checkpoint, party wipe or raid reward pass was
obtained. The implementation work-list remains open for those items.

Follow-up in the same pass resolved002879e4's branch table012e5ac0. Key1
(the existing ActorHashCommand) selects vtable013e7440. Its slot10 consumer
002893d0 returns the retained key's first word through an output parameter;
it does not itself dispatch a pattern. Slot28 returns15, whose timing context
remains unresolved. The next target is the hash-query caller, not an assumed
Deathsong event. Branch/vtable/OPD evidence is preserved in
`captures/ps3/analysis/20261007-encounter-workflow/actor-command-dispatch.json`.
