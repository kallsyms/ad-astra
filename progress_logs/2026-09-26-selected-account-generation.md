# Selected-account generation — September 26, 2026

## R8/shared admission checkpoint

The runtime `capturedTowerAdmission` reader is removed. Tower bubble snapshots
now construct player/scoreboard/lifetime/timer/new-user/cinematic records and
combine them with existing authored package sensor definitions/defaults. The
common registry has30 authored player sensors; live membership has20 slots and
Tower admission policy currently permits16. These are separate capacities.
Crossings retain existing common-lifetime omission so entering another Tower
area does not reset activity-wide controllers. Solo snapshots bind the validated
`resourceJoin` character; shared snapshots bind the current room's members.

Added typed layouts in `player_sensor_state.go`, `activity_scoreboard.go` and
`activity_admission_state.go`; their native field/API handoff is in
`notes/capture-replacement-plan.md`. Player projection parses records and replaces
owned fields, preserving native vectors and independent sensed-state reset.
Scoreboard projection follows all six optional roots instead of cutting at an
assumed bit899 and appending a nonexistent sensed-state flag.

RE used read-only/noanalysis Ghidra `destiny`/`EBOOT.1.24.elf`, CA-only image
SHA256`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
provenance `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Descriptor extraction was cross-checked with Ghidra scalar/reference/address-load
searches for808022a5,8080254d,80802aef,80800725,808008a3 and roots0117d6bc,
0116ac04,01194508,01182784,011ce8e8. Direct references/address loads did not
resolve application consumers. The apparent scalar2aef hit004038d0 was an
unrelated constant initializer, not evidence of sensor intent. Decompiled
001df644 and002785ec confirm separate schema reset/auth/sense framing and
native constructor initialization. Unresolved fields retain native offsets;
no guessed gameplay name was inferred from one captured value.

The exporter missed optional array wrappers8080411e(capacity12,stride4),
80804e78(capacity32,stride20),80804c98(capacity16,stride4). Native descriptor
headers at01171748,01159c58,0117d1e0 establish their cardinalities/element sizes.
Correcting metadata makes the complete1662-bit Tower scoreboard parse exactly;
its previously unexplained763-bit tail was a decoder error. New-user auth is
73bits plus its41-bit independent sensed reset, not an invented114-bit auth.
Player authority consumes243bits including wrapper; optional observed reset
brings a full initial player to520bits. Timer228, lifetime341 and cinematic169
bits also match the complete native record boundaries.

One-off parity instantiated the historical inputs from hardware Tower frame917
(`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`) and matched
all retained records byte for byte, including all30 player sensors. These whole
record assertions and temporary evidence reader were then removed. This proves
codec fidelity, **not** equality or gameplay acceptance of newly generated defaults.

Generated state intentionally differs in ownership/time: it starts unassigned
slots empty, uses only current member character keys, zero current statistics,
new sensed sequence0 and lifetime+4c4 value0 rather than captured4432. Optional
scoreboard+4460 has presence semantics and an unresolved signed+00/u64+08 pair;
it is omitted because no owned meaning was established. In particular the u64
has native type10 and was not assumed to be a service token. This omission and
fresh lifetime defaults are explicit risks for the orchestrator's remote
scoreboard/player admission trials; no emulator acceptance is claimed here.

The remaining R1 fixture/bootstrap/control generators and C08 migration are
still in progress. R8's file reader removal does not claim that every initial
selected-account fixture stream has been converted.

## Native C08 and core generation checkpoint

C08 now uses the native +21 body and +17 UnknownHeader throughout production;
C09 retains +17. The legacy shifted view, inverse nativeEnvelope adapter, and
raw SelectedAccountSetup03Body are removed. Tests using old hand-authored
vectors have a test-only historical-parts constructor. Typed JoinResult
80800a58 replaces the misleading 234-byte echo/u32 status/160-byte tail model:
optional profile fields alter all later wire positions. Full-profile Tower,
Venus primary and auxiliary one-off parity passed. Sparse profiles and zero
auxiliary connection identities have behavior coverage. World authority shares
the existing JoinProfile wire codec; its legacy map storage remains a boundary.
Native tail Unknown196/198 copy to selected-account+6ba8/+6bac; bounded consumer
RE at0033aed0 shows a recent-activity time gate but not a narrower safe name.

Resource admission now latches primary/current-world/target-world role. Valid
auxiliary zero identities are retained, but cannot replace primary bindings,
reset readiness, or publish primary preparation. Tests exercise zero and
nonzero auxiliary joins after an already prepared primary admission.

GlobalActivityState now models every80800b8f field and supported dynamic value
variant. One-off roundtrip parity passed every registered S01 fixture and the
complete Moon/Mars source rows. CharacterActivityGlobals reads only explicit
per-character Boolean assignments from ProgressionJSON. It does not infer
quest conditions from destination, level, or another captured character.
Absent inputs are provisionally omitted. Re-decompiled001da7b0 replaces the
complete1624-byte object;001d9f34 initializes map count0 and50 empty entries.
Thus omission cannot retain the preceding authoritative map, but script lookup
defaults and exact quest predicates remain unresolved. Remote progression
trials must validate this policy, and regressions require further work.

A static registry pairing correction recovered S02: pointer01aabed0 at012ea9b8
pairs with the **following** hash102ec619, not previous10231ba8. Known S01
01aabec0→following283eb223 confirms the pairing. Static descriptor0115b858
has native stride8, wrapper80800dc1@0115b898, body80800d68@011e2150. Fields
are bool+00 and float32+04. Previous76-byte type was an inferred stack extent.
All captured S02 bodies decode true/100; generated typed defaults reproduce
all checked fixtures. Bridge0012f3e8 forwards through+1b0 without semantic
clues, so fields remain Unknown00/Unknown04. Ghidra queries were read-only on
the same CA-only1.24 ELF and provenance manifest recorded above.

Shared Tower guest admission now uses native live join/profile, owned initial
100-entity allocation, current membership and epoch, and fresh host join-result
state. It no longer loads TowerSoloSetup. Whole initial membership parity with
captured inputs passed once; repeated live admission tests do not keep giant
goldens. The old epoch bit-offset rewrite now parses native JoinResult, so it
works with sparse profiles.

The new selectedAccountCore currently serves Tower admission, world publication,
preparation, pre-world authority reconciliation, allocations, liveness, player
identity updates, and inspiration-refresh bookkeeping. Publication is idempotent
per admitted stream. Global/world/ownership/admission scenes are generated.
Fresh generated rows bypass transitional capture projections individually;
legacy mission streams do not inherit that bypass. Active outgoing membership
merges back into core state, so repeated joins retain current ownership/epoch.
Tower C06 and refresh use typed current player observations and authored ambient
authority. Refresh sends non-reset records. Ambient actor/squad generations
remain server-owned authored values, not client sense counters. This policy
needs explicit remote checks: NPC appearance and device interaction, crossing
and authority stability, repeated refresh with no registry reset, and player
content/readiness retention. It is not a claim of historical script parity.

C30's old gold fixture associated request310 with incident2426 at311. A corpus
scan showed the opposite ordering almost everywhere else: e.g. Venus872→873,
shared Tower862→863, June8other306→307 (incident→C30). Requests decode signed
zero. A bounded Ghidra immediate search for2426 found no native consumer; only
the refresh_inspirations name was present as a string. The request→captured
incident association has been removed. The implementation currently owns no
inspiration entries and emits no invented incident; it records the typed
refresh scalar. Incident2426's independent producer and58-byte payload remain
unresolved for the later mission/event audit.

Validation at this checkpoint: full bap tests passed18.987s, focused Tower /
selected-native / auxiliary / sense suites passed; capture-free core tests
check varying account/character/profile shapes, fresh world time, missing
unowned globals, duplicate publication/allocation, live epoch preservation,
and rejection of another character on an admitted stream. One-off S01/S02 /
complete membership comparisons passed9.739s. No emulator trial yet.

Outstanding: finish auditing Tower terminal/telemetry fallthrough and explicit
heartbeat schema parsing; migrate all destination and auxiliary core variants,
replace setup/request matching and remaining core fixture schedules; reconcile
BAP host/client transport identity with STUN; then later mission agents replace
R9–R13 effects/scenes. R1 remains open. No commit or push performed.

## Final shared/Tower boundary and next-agent handoff

The orchestrator split the remaining destination/transport work into a fresh
sequential task. This stage finishes R8 and the coherent shared/Tower portion
of R1; it does **not** claim all selected-account replay is gone.

The Tower handler now intercepts every request after owned admission, including
terminal and telemetry requests. Ownership is latched for the connection even
when its main session changes Director selection or the activity departs.
Departure clears admission and cancels pending bubble timers; a subsequent
heartbeat cannot recreate its world. Unknown late request kinds cannot select
an ordinal fixture. C24 accepts only increasing acknowledgements at or below
the owned membership revision. C2f has a bounded nine-word report with unresolved
field names; it is retained as telemetry, not used to advance a phase. C30's
four-byte biased signed scalar is retained with no invented incident response.
C25 still uses its event as an idempotent publication trigger without decoding
its unused telemetry body; this remaining structural-validation task is explicit.

Shared guest refresh previously rebuilt reset-bearing admission records. It now
uses `towerCurrentSensorSnapshot` with the current bubble and overlays live
`towerInstance` membership and player sense. Player-only deltas clear reset on
both player and scoreboard authority. Refresh preserves the current sensor
epoch and increments the owned sequence. Solo refresh has the same non-reset
policy. Initial scene publication still intentionally initializes these records.
Ambient defaults remain authored authority; client sense counters are not
substituted for server activation generations. Remote NPC/device interactions,
player readiness, transition stability and repeated refresh need validation.

Behavior tests run without capture files cover varying account/character/profile
shapes, owned allocation and fresh clock, repeated publication/admission, current
epoch, foreign-character rejection, observed player retention, shared membership
and sensed readiness, stream/record reset absence, repeat/truncated C30, stale
and future C24, truncated C2f, departure and late-request ownership. The final
suite caught one old whole-retail-vector test expecting a reset bit on a player
update. It was replaced with current membership deduplication and preservation
of controller state; the initial-record one-off parity work remains separate.

Final validation on this tree:

- `go test ./v2/internal/bap ./internal/bapwire`: passed, BAP 18.547 seconds.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/bap ./internal/bapwire`:
  passed with no diagnostics.
- Go formatting and `git diff --check`: passed.
- No emulator/remote gameplay run, commit or push in this stage. Root owns final
  whole-repository checks and a3950x/a7950x dynamic acceptance after all sites.

The exact remaining reader/startup/projector map is in
`notes/capture-replacement-plan.md`, section “Shared/Tower handoff”. In particular,
`app/server.go` still prewarms Venus reservation variants and Oasis override
fixtures, and `server.go` retains non-Tower destination phases plus mission
fixture dispatch. These cannot survive final capture-free startup. The normal
owned Tower path does not call them. Legacy outbound account/activity/authority/
identity/sensor scrubbers remain reachable for still-captured rows; generated
Tower and resource messages bypass only their own obsolete projections.

The next destination/STUN agent should reuse native Join/Identity/Profile,
JoinResult, GlobalActivityState/ActivityGlobalDefinition, WorldGlobalsState,
WorldAuthorityExtra/Goal/LoadReference/MembershipLoadState and stream-role APIs.
It must generalize Tower-specific publication before enabling core handling for
other selections, resolve the missing Moon world checksum, audit Patrol global
variables, and replace ordinal/bootstrap/deadline/setup rewriting. R9–R13 agents
then replace their mission effects and scenes using the shared seven admission
family codecs, retaining current player/lifetime state rather than captured
clocks or default keys.

Transport code was not edited. Bounded read-only Ghidra exploration found actual
producer bodies often begin eight bytes after the existing thunk. QoS producer
008ac718 copies the 60-byte peer record's security ID into its publication
envelope and serializes activity probe data obtained through a virtual builder.
This does not establish the inner probe Unknown fields. The captured peer-state
Unknown08 value df283afb matches the known Tower public activity hash, an
observation that still needs consumer validation. Fresh host identity must be
reconciled with live client and other-participant identities across BAP and
STUN; cb270b4d732282da must not be blindly replaced as if it were old host
36e86051aba87a95. Preserve existing STUN locking/tag/endpoint/pacing fixes.
