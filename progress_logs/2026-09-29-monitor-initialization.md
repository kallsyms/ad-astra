# September29: bounded ambient player-monitor initialization

The native full-record classification isolated family28 from the remaining
Ishtar local snapshot differences. Its mandatory authority schema808006eb
(native0119bac0) contains a55-bit SensorReference and biased signed32 at+08;
sensed schema808005c3 (011f99bc) contains two booleans and two biased signed32
values. The complete observed initial record is191bits, including independent
reset/presence/sequence metadata. Fields remain named by native offset.

A strict offline survey found284 record observations in three runs: June16
97 (95 inactive, two active), July28 37 (36 inactive, one active), July30 150
(all inactive). These are repeated observations, not284 independent objects or
lifetimes. All observed fresh sensed blocks had false/false/0/0, reset=true,
UnknownFlag=false, sequence0. Active authority contains a non-null object-filter
reference and+08=1; it must not be overwritten by inactive defaults.

Monitor-specific native constructor values were not recovered. Native002785e4
zeroes the runtime footprint and conditionally invokes0010ed4c's schema-specific
initialization program;0010eb68 interprets its copy/scalar/nested initializer
operations. The static wire roots do not themselves provide those constructor
programs. No generic initialization VM or opaque native-state serving blob was
added. The new policy is explicitly a reconstruction of fresh initialization
from independent observations, not universal constructor equivalence.

## Implementation and lifetime

`player_monitor_state.go` provides typed authority/sensed serialization.
`public_world_state.go` creates monitor authority and a known initial sensed
buffer once per retained public scene. Existing authority and earlier C06
observations take precedence. All eligible monitor keys in the current Venus
and Patrol catalogs are local, unique per slice (62 and102 respectively), with
no shared/global monitors. A scope invariant test protects this assumption.

`destination_sensors.go` emits the known fresh buffer at full client
initialization. Fully decoded, lease/scene-authorized C06 invalidates that
buffer in the retained world. Replacement sockets cannot recreate zeros from
an empty connection-local senses map. Refresh and known-live new-manager
initialization omit unresolved sensed metadata; complete live sensed-state
restoration remains open. Normal tests exercise actual C06 before and after
scene creation, active authority retention, and replacement admission.

Full191-bit fixture equality is opt-in offlineaudit only. Independent expected
records are June16 frame1932 key4e11ec55:28:4 and July30 frame2790
992bb471:28:33 (identical inactive body), plus June16 frame45482
 a2f66e1a:28:37 (explicit active binding). The active check is serialization
coverage, not a recovered causal activation producer.

The existing handoff oracle's later Ishtar target14277 improves17/89 to26/89
complete exact records, including all nine monitors. Expected target never
initializes them. Authored key set stays89/89. First preload remains16/17;
Patrol preload stays136/148. Whole response windows still fail: batching,
contexts, clocks and the other local families remain open. No gameplay pass is
inferred from the record improvement.

## Native initialization barrier

Native001df644 initializes sensed-success totrue. Absent sensed presence leaves
it true; a present sensed block without reset while sensor+15 is pending makes
it false. With valid authority reset and successful parse, the final two-success
branch sets+42, stores+16 and clears+15/decrements manager+618. Native001df358
waits on+15 only for the current/global registration scope. Thus absence of a
sensed block alone does not explain loading; no generic forced sensed reset was
introduced. Original ELF SHA256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Ghidra analysis-only save-thunk/no-return corrections remain separate from the
original ELF; no gameplay binary was modified for this work.

## Checks

Production implementation checked with full BAP19.406s, affected/shared/offline
race29.217s, pinned staticcheck0.8.1 (Go1.26.8), and the bounded handoff audit.
Checked implementation/test tree1211:
`e2ea8f8d320623b37e5116efba1b1f025f9230646a40b2779b4f42f603e39abb`.
Final source1212:
`da86f1d0b439deaafc6c931592c8b57edbad279b602a66b0a687371bae2e930f`.
Final delta moves whole-record assertions behind offlineaudit, replaces ordinary
length checks with decoded presence/authority checks, and documents tool usage.
Focused race/offline/static follow-up recorded below; unchanged broad suite was
not restarted. Manifest includes internal/v2/tools/go.*, workflows/Docker/deploy;
notes/progress logs are separately reviewed documentation.

Remote base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Logs: `monitor-initial-{full,race,static,handoff-audit}.log`, and
`monitor-initial-delivery-{followup,static}.log`. Source archive:
`source-monitor-initial-delivery.tar.gz`; checkout `check-peer-parity`.
The first focused lifetime run failed in fixture setup (nil authority map),
then passed after allocating the test map. It is not a production counterfactual.

Final follow-up: staticcheck initially flagged repeated `r.bit()` expressions
in the test's short-circuit assertion (SA4000). Reading the two distinct fields
into named reset/present variables removes both ambiguity and short-circuit
consumption. Final1212-file checked manifest:
`64a05dcb6a2bf7ea69526a957bfb2b03b300865094dd781437c50cf6501dcbd8`.
Archive `source-monitor-initial-checked.tar.gz`; focused race/offline5.263s and
pinned offlineaudit staticcheck both pass in
`monitor-initial-checked-{followup,static}.log`. Production unchanged from the
full/race tree above. Formatting and diff checks clean;686 Go files before the
offline split,687 after. No PostgreSQL/UI/full-repo or gameplay repeat at this
static checkpoint.

ENOSPC mitigation preserved two owned September26 decoded logs and23 owned
September29 trial PNGs remotely under `local-evidence-preserved-20260929`, with
every SHA256 compared before removing local copies. The trial subdirectories
retain their names. No unrelated emulator/Ghidra state or captures were removed.
