# Client World-Loading Debug and Failure Tripwires

This note records static v1.24 client diagnostics and explicit failure gates
that are useful while bringing up arbitrary activities, slice-sets, and bubble
transitions. Addresses are virtual addresses in `EBOOT.1.24.elf`.

For numeric codes, animal names and failure translation tables, see
[Client error codes](client-error-codes.md) and `tools/client_error_catalog.py`.

The important distinction is between:

- a diagnostic point that exposes the first failed predicate;
- a deterministic hold that is useful for inspection; and
- a teardown/error path whose suppression only hides the symptom.

No client patches are prescribed here. Use these locations first as
breakpoints or tracepoints, and repair the state that caused the branch before
considering a narrow diagnostic bypass.

## Highest-Value Breakpoints

| Address | Ghidra name / site | What it reveals |
| ---: | --- | --- |
| `0x00355d54` | `TransitionWorldControllerState` | Central transition/error funnel. At entry: `r3=target stage`, `r4=error code`, `r5=optional detail string`. |
| `0x0036e934` | `ContinueProcessActivityWorldTransition` | Activity world-transition phase, requested activity identity, DLC/permission results, active-activity completion check. |
| `0x0036ebb0` | no-active-activity error | Async transition completed but no active activity exists. |
| `0x0036ebf0` | wrong-active-activity error | Requested and active 0x28-byte activity descriptors do not match. |
| `0x00360418` | spaceflight hold branch | Intentional deterministic world-controller pause controlled by `g_world_controller_spaceflight_hold_loop`. |
| `0x00340194` | `GetWorldControllerStateManager` | Returns the typed controller state manager: current stage, 38 handlers, requested stage, and error code. |
| `0x001d8468` | `ValidateAndInstallActivityClientBubbleState` | Host/local bubble count and state-index reconciliation. |
| `0x001d871c`, `0x001d882c`, `0x001d8850`, `0x001d8978`, `0x001d8998` | bubble diagnostics | Exact bubble validation failure before client state is reset. |
| `0x0014d828` | `InstantiateActivitySliceSet` call | New slice index, previous slice index, spawn/transition selector, and local instantiation result. |
| `0x003631e0`, `0x003632b8` | primary BAP failures | Immediate start failure versus configured connection timeout. |
| `0x0036ba5c`, `0x0036bb84` | activity precache fatal traps | Missing registered shell activity versus failed preload validation; both deliberately store through address 1 in the no-callback diagnostic path. |
| `0x0036c600`, `0x0036c78c` | teardown fatal traps | System-memory-container release timeout versus patchable-package unregistration failure. |
| `0x0092d7a4` | replication signature failure | A view signature mismatch that disables replication. |
| `0x008e1c64` | replication storage exhaustion | The client exhausted its 1024-record replication entity pool. |

## Central World-Controller Error Funnel

`TransitionWorldControllerState` at `0x00355d54` has the effective ABI:

```c
int TransitionWorldControllerState(
    int target_stage,
    int error_code,
    char *detail_message);
```

On an accepted error transition it queues the target stage at world-controller
offset `+0x128`, records the numeric error at `+0x12c`, tears down activity,
session, replication, and related state, and queues the target stage. The
common failure target is stage `0x19`/25, `setup:orbit_loading`. That is why
many unrelated low-level failures converge on an orbit/loading recovery and a
localized animal error code.

This function is the best single diagnostic hook for a failed run. Capture the
three argument registers before localization and teardown destroy the useful
context. A blanket return patch is not a fix: the function is called after a
specific subsystem has already failed, and skipping it leaves that subsystem
invalid.

### Statically named callers

| Call site | Error | Detail / predicate |
| ---: | ---: | --- |
| `0x003625d0` | `0x96` | `failed to initiate DW connection for player '%s'` |
| `0x003626b4` | `0xa3` | IP resolution timeout. |
| `0x003626e4` | `0x95` | Demonware lobby did not reach connected state before timeout. |
| `0x003631e0` | `0xad` | `Primary outbound BAP connection failed during start_connection` |
| `0x003632b8` | `0xad` | `BAP connection failed due to hitting timeout '%lld'ms` |
| `0x0036ea38` | `0x17` | `World-transition requires DLC.` |
| `0x0036ea70` | `0x18` | `World-transition requires permissions.` |
| `0x0036ebb0` | `0x37` | `Transition completed, but we don't have an active activity.` |
| `0x0036ebf0` | `0x37` | `Transition completed, but was not correct.` |

`MapSubsystemFailureToWorldControllerError` starts at `0x00535cc8`
(`0x00535ccc` is its second instruction, despite the old Ghidra entry label).
It is another useful
pre-localization hook. When its first argument is `2` and its second argument
is below `14`, it maps the input outcome to error codes `0x79`, `0x7a`,
`0xa5..0xab`, or `0x114`, all targeting stage `0x19`. These are boot-flow/SignOn results: the startup state handler translates HTTP
and decoded response outcomes before this mapper. Log both arguments; see
`notes/client-errors-controller.md` and `tools/data/client_error_re/auth.json`
for the upstream mappings and unresolved server-reason enum names.

## Activity World-Transition Identity Gate

`TickActivityWorldTransition` at `0x0036e92c`, with its real body at
`0x0036e934`, is more concrete than the old assumption that a launch only
needed a destination or activity hash.

The transition owner contains:

| Offset | Static role |
| ---: | --- |
| `+0x600` | Requested activity descriptor/identity, exactly `0x28` bytes. |
| `+0x628` | Adjacent copied activity field. |
| `+0x630` | Adjacent copied 8-byte activity field. |
| `+0x660`, `+0x668`, `+0x670` | Three bit-0 transition-result/phase inputs; their exact enum names remain unknown. |

Before completion, the routine checks local DLC and permission predicates. On
completion it waits for transition/resource work to finish and then requires:

1. an active activity from the activity resource/manager path; and
2. byte equality between the active activity descriptor and the requested
   0x28 bytes at `+0x600`.

The active predicate is now statically bounded as well:

- `GetActivityResourceManager` at `0x00209340` returns singleton
  `g_activity_resource_manager` at `0x01a27690`;
- the current resource-record pointer is stored at manager `+0x04`;
- `HasActiveActivityResource` at `0x002093ac` tests byte `+0x00` of that
  record;
- `IsActivityResourceRequestInFlight` at `0x002093e8` tests whether record
  field `+0x290` differs from idle sentinel `-1`;
- the descriptor equality check uses the first `0x28` bytes of the current
  resource record.

This provides a compact live watch set: manager `+0x04`, current record
`+0x00/+0x290`, and transition owner `+0x600`.

The DLC pre-completion check is bounded: it calls `0x00470384` ->
`0x004701b8` and reports `0x17` at `0x0036ea38` when the active activity
dependency graph fails. A distinct later permission failure reports `0x18` at
`0x0036ea70`, but its evaluator is not currently identified. Earlier labels
that routed it through `0x00c38970`/`0x00c36d4c` were based on the wrong code
domain; those addresses are CRI movie/audio middleware.

The corrected 2026-08-15 server-driven Dreadnaught carrier run reached the DLC
branch after the client accepted server-selected authority state and opened
activity BAP. Dreadnaught patrol/Activity-node short ID `91` showed `banana`;
the real public Dreadnaught activity at short ID `272`, paired with
`mission_touchdown`, also showed `banana`. A level-1 Prelude-node (`229`)
diagnostic with no direct simple node requirements did the same. Do not
interpret this animal error as a Director-selector mismatch.

The exact conditional branch is at `0x0036ea24`; `0x0036ea38` is the later
error-`0x17` report site. In the explicitly authorized 2026-08-16
owned-content compatibility test, changing `beq 0x0036ea40` to
`b 0x0036ea40` moved the correct node-272 run past `banana`. The final patch
also accepts only runtime unlock operand `0x138b` (The Taken King) in the later
requirement expression and preserves the retail evaluator for every other
operand. The independent permission branch at `0x0036ea70` remains live. See
the tracked patch manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.ttk-license-bypass-20260816.patches.json`.

The exact native node-272 Activity-node record is index `0x8f0`, node offset
`0x10b7c`, public hash `0xbe2a2b4d`, with `node+0x48 = 28`. Setting source
slot `879` to `7` did not pass the later permission check. A server projection
also changed both the roster and full p0 character snapshot so level 40/light
42 rendered in orbit, yet admission still failed. A PINE probe observed
`0x41230453` (`10.1885557`) in an array at `0x600a1b98 + 0x4004`, and a late
p0 resend left that array unchanged, but its owner and relevance are unknown.

The previous progression call chain was false: `0x00c34478`, `0x00c3467c`,
`0x00c38970`, `0x00c36d4c`, `0x00c39ecc`, and `0x00c50910` resolve to CRI
movie/audio code in the real EBOOT. Treat `node+0x48 = 28`, the visible-level
negative control, and the unchanged live array as separate observations. Do
not describe 28 as a proven required scalar or claim a rank-only failure until
the real permission evaluator is recovered.

An earlier `mission_touchdown` / short-ID `83` run showed `urchin`, but active
ID `83` is public activity `0x670ac18a`, The Summoning Pits. The package-local
hiveship root ordinal had been mistaken for an Activity-node short ID. The
three permission predicates, selected-character slot-85 probe, and proposed
level gate from that run are scoped to the mismatched Moon-strike node, not
the Dreadnaught. Active ID `272` is public activity `0xbe2a2b4d`, The
Dreadnaught.

For unpatched patrol, the dependency failure reduces to local account ownership. The
live account-offer object was `0x600e3b58`, with 253 status bytes at `+0x4f80`;
slot `248`, public offer `0x78e1f4b5` (`The Taken King`), had value `1`, while
the Boolean predicate requires `2`. Selected-character BAP projection and
content-manifest entitlement rewrites do not populate this object. A remote
host/fireteam path would still reach the same local DLC and permission checks.

Missing the active activity and mismatching the descriptor both force stage
`0x19`, error `0x37`, but have different diagnostic strings and call sites.
This gives Venus work a sharp split:

- `0x0036ebb0` means the preload/activation pipeline never produced an active
  activity;
- `0x0036ebf0` means it produced one, but the requested world identity was not
  the same activity.

`BeginActivityWorldTransition` at `0x0036e384` copies this request identity and
constructs the large activity state passed into the transition/resource layer.
Its initialization includes the same 50 records at stride `0x18` and sentinel
`0x811c9dc5` already observed in `global_activity_state`. That ties the local
world transition directly to the server-synchronized activity globals rather
than treating them as unrelated replay rows.

## Intentional Spaceflight Hold

`UpdateWorldControllerSpaceflightHoldGate` at `0x003603e0` checks the BSS byte:

```text
g_world_controller_spaceflight_hold_loop @ 0x01ac0060
```

When nonzero, the function prints:

```text
Holding
Enter 'world_controller_spaceflight_hold_loop 0' to continue
```

and skips the normal transition work for that tick. The uninitialized/BSS
default is zero. This is a much safer diagnostic aid than suppressing the
central error funnel: set it live before the target boundary, inspect manager
and packet-derived state while the transition is held, then clear it to
continue. A permanent nonzero patch will intentionally hang progress.

## Bubble-State Reconciliation Gate

`CommitWorldControllerActivityClientState` at `0x00335dac` installs state for
up to two activity-client roles and calls
`ValidateAndInstallActivityClientBubbleState` at `0x001d8468`.

The latter exposes these concrete object fields:

| Object/offset | Role |
| --- | --- |
| activity client `+0x10` | Installed/valid flag. |
| activity client `+0x14` | Current encoded activity handle; reset to `-1` on failure. |
| activity client `+0x50b0` | Host activity state object. |
| host activity state `+0x10` | Bubble count. |
| host activity state `+0x14...` | Per-bubble selected state-index bytes. |
| activity client `+0x640` | Installed bubble count; reset to zero on failure. |
| activity client `+0x644` | Installed bubble records, stride 8. |
| activity client `+0x844` / `+0x850` | Current/previous 12-byte bubble-state summaries. |

The failure diagnostics are not generic assertions. They correspond to
different predicates:

| Site | Diagnostic |
| ---: | --- |
| `0x001d871c` | `activity client bubble state index was valid, but state itself was invalid` |
| `0x001d882c` | `activity client bubble state > 1 chosen` |
| `0x001d8850` | `activity client bubble state mismatch` |
| `0x001d8978` | `invalid host activity state` |
| `0x001d8998` | `activity client bubble count mismatch` |

Every failure returns false and clears the installed bubble state. Forcing the
return to true would preserve stale or empty records. The useful experiment is
to stop at the specific diagnostic and compare the host state at client
`+0x50b0` against the locally resolved activity/slice definition.

This is the first concrete static gate that can explain why a foreign
`global_activity_state` or membership fixture appears to decode yet cannot
support the requested Venus bubble topology.

## Slice-Set Load and Failure Memory

`TransitionActivitySliceSet` at `0x0014d738` accepts `-1` as the unload path.
For a nonnegative slice index it checks the activity's registered/allowed
slice-set state before calling `InstantiateActivitySliceSet`:

| Activity-object offset | Role |
| ---: | --- |
| `+0x110c` | Current activity slice-set index. |
| `+0x1110` | Slice-set index whose load is currently in progress. |
| `+0x1114` | Registered/allowed slice-set lookup state. |
| `+0x1154` | Resolver state set that maps to status `6`. |
| `+0x1194` | Per-slice failure state; a failed instantiation marks the requested index. |

`ResolveActivitySliceSetStatus` at `0x0014db90` returns an exact status after
first validating the ordinal range and its eight-byte resource-table entry:

| Status | Proven predicate |
| ---: | --- |
| `1` | Resource entry exists, but none of the following current/loading/set predicates match. |
| `2` | `+0x1110` equals the requested ordinal. |
| `3` | The requested ordinal is present in the registered/allowed set at `+0x1114`. |
| `4` | `+0x110c` equals the requested ordinal. |
| `5` | Invalid ordinal, missing backing activity, or missing resource-table entry. |
| `6` | The requested ordinal is present in the bitset at `+0x1154`. |
| `7` | The requested ordinal is present in the failure set at `+0x1194`. |

The checks occur in the order `entry`, `+0x1154`, `+0x1194`, current,
loading, registered. The native world-controller producer at `0x00354144`
continues to task submission only for status `3`. The later activity-resource
machine at `0x00532e20` instead starts a load with `0x0014cbb4` for status
`1`, waits for status `2`, submits slot 2 for status `3`, and treats the other
statuses as failure. This explains why the same ordinal can be accepted by the
later loader yet fail to drive the earlier world-controller producer.

The call at `0x0014d828` has the recovered logical arguments:

```text
activity/context, definition context,
new slice-set index, previous slice-set index,
-1, spawn/transition selector
```

Check the return at `0x0014d82c`. Zero is followed by failure marking under
`+0x1194`; success proceeds to the activity-client notification path.
`ProcessWorldControllerInitialSliceSetLoad` at `0x003336dc` supplies the
world-controller's selected slice index and optional spawn/transition data,
then dispatches success notification or cleanup.

The retail binary also preserves a useful spawn-denial vocabulary:

- FAH or GAH not instantiated;
- no slice-set loaded, or a cinematic slice-set is active;
- gear still loading;
- no simulation player;
- awaiting faction assignment;
- no player sensor assigned;
- hard wipe active;
- player object creation failed;
- invalid player blueprint or character-class handle;
- no character sheet;
- spawn override points blocked;
- no valid spawn points, including an activity-mode mismatch;
- no player spawn policy, including failed activity-globals import;
- waiting for the activity spawn lock.

Most of those strings have no resolved direct code xref in the stripped retail
ELF, so they are diagnostic vocabulary rather than proven live branch sites.
Together they show that reaching `activity:physics_join` requires substantially
more than loading geometry.

## Activity Transition Status Vocabulary

A contiguous pointer table at `0x012f7454` gives the exact ordinal-to-string
mapping for the local activity-world transition status. Ghidra now contains
the `ActivityWorldTransitionStatus` enum:

| Value | Status |
| ---: | --- |
| `0` | `idle` |
| `1` | `transitioning:SENTINEL` |
| `2` | `transitioning:initial_slice_set` |
| `3` | `transitioning:normal_z_leg` |
| `4` | `transitioning:repair` |
| `5` | `transitioning:debug_initiated` |
| `6` | `transitioning:teleportation` |
| `7` | `error:SENTINEL` |
| `8` | `error:precaching_failed` |
| `9` | `error:matchmaking_failed` |
| `10` | `error:starting_public_current_activity_instance` |
| `11` | `error:starting_public_target_activity_instance` |
| `12` | `error:citizen_join_failed` |
| `13` | `error:slice_set_not_found` |
| `14` | `error:slice_set_failed_to_load` |
| `15` | `error:slice_set_failed_to_instantiate` |
| `16` | `error:public_activity_host_mismatch` |
| `17` | `error:lost_public_current_activity_instance` |
| `18` | `error:lost_public_target_activity_instance` |
| `19` | `error:ah_session_parameter_mismatch` |

This is a local transition-status enum, distinct from the larger
world-controller stage number passed to `TransitionWorldControllerState`.
The `debug_initiated` and `teleportation` states prove that the retail state
machine retained explicit non-normal transition modes, although their command
entry points are not yet recovered.

## Connection, Preload, and World-Tag Gates

`UpdatePrimaryOutboundBapConnection` at `0x00363138` keeps a small state machine
at owner `+0x34`:

```text
0 -> initialize
1 -> call start_connection
2 -> wait for connected state or timeout
3 -> connected/completed
```

The two code-`0xad` call sites distinguish immediate startup failure from a
timeout. This is useful because both can display the same final UI family.

`UpdateWorldControllerActivityPreload` at `0x0036b9c8` is specifically a
shell/fallback precache step, not the arbitrary-destination activity selector.
`AdvanceActivityPrecacheBody` at `0x0036b9d0` reads the world-controller field
at `+0x530`: value `0x1a` resolves the registered activity name `orbit`; every
other value resolves `ambient_bootstrap`. The two resolvers return null unless
`IsActivityResourceRegisteredByName` accepts the name.

The same routine uses owner flag word `+0x522`:

- bit `0x40`: preload requested/in progress;
- bit `0x80`: preload completed.

If neither shell activity is registered, it reports `Could not find any
activity to load (could not find a registered Orbit or bootstrap map).` At
`0x0036ba5c`, the no-diagnostic-callback fallback deliberately stores `0x2a`
through address `1`. Failed post-request validation reports `Failed to pre-load
next activity '%s'.` and uses the same deliberate fault shape at
`0x0036bb84`.

These are valuable stop sites because they identify two different causes:

- no local `orbit`/`ambient_bootstrap` registration; or
- a resource request completed without validating as the requested activity.

NOPing either invalid write only resumes with no valid resource. Watching the
flags still splits “precache was never issued,” “request still active,” and
“request completed but no active activity” from the later descriptor mismatch.

`UpdateWorldTagLoader` at `0x00150928` tracks local package/resource work. Its
strong diagnostic is:

```text
world tag loader only allows failure during load, but resourcerer failed
during unload with status ...
```

A hit here points at local content/resource lifecycle, not missing BAP traffic.

### Teardown traps that can masquerade as loading failure

`UpdateWorldControllerMemoryRelease` at `0x0036c3bc`, with body at
`0x0036c3c4`, uses more bits in the same owner `+0x522` phase word:

- `0x400` begins a resource-release phase and saves its handle at `+0x568`;
- `0x800` records that release completing;
- `+0x570` counts ticks waiting for system memory container type `0x0d`.

When that counter exceeds `0x3e9`, the routine logs `Waited too long to release
system memory container!` and the no-callback path deliberately faults at
`0x0036c600`. This is a teardown blocker before the next world, not a missing
destination packet.

`UpdatePatchablePackageUnregistration` at `0x0036c664`, body `0x0036c66c`,
uses flags `0x1000/0x2000` for request/teardown phases. Completion result `3`
continues waiting and result `1` is accepted. Other results can log `Patchable
package unregistration failed...` and fault at `0x0036c78c`. These two sites
should be checked when a run stalls between activities even though the desired
activity and slice status look correct.

## Replication Tripwires

`ValidateReplicationViewState` at `0x0092d560` compares a 16-byte view
signature. On mismatch it logs:

```text
view signature mismatch, no replication, see logs for possible causes
```

then resets the view and stores failure state `9` at view `+0x28`. Other
invalid state transitions in the same routine store `4`, `5`, or `10`. A world
can therefore render local content but never stabilize if session/view
identity is incoherent.

`AllocateReplicationEntityStorage` at `0x008e1b1c` proves a hard capacity of
`0x400`/1024 entity-storage records. Exhaustion calls
`SetReplicationDiagnosticFailure` with:

```text
replication entity storage allocation failure
```

This is unlikely to be the first Venus blocker, but it is a clean distinction
between malformed authority/allocation state and ordinary missing entities.

## World-Controller Goal Schema Registry

`DescribeWorldControllerGoalDataObject` at `0x00910ef0` enters
`RegisterWorldControllerGoalDataMembersBody` at `0x00910ef8`. The object in
`r3` is a `0x1d4c`-byte schema registry, now typed in Ghidra as
`WorldControllerGoalSchemaRegistry`. It contains 23 variable-size member
descriptor objects followed by a schema-context pointer and a 23-entry
descriptor-pointer table at `+0x1cf0`.

This corrects the earlier watch-surface interpretation: registry `+0x530`,
`+0x858`, and `+0x1618` are the addresses of the descriptors named
`desired-activity`, `activity`, and `initial-slice-set-status`. They are
not live instances of those values and must not be used as runtime watches.

| Registry offset | Member descriptor | Value type/size registered separately |
| ---: | --- | ---: |
| `+0x000` | world-controller-goal-data | `WorldControllerGoalRoot12` / `0x0c` |
| `+0x0f0` | active-join-controls | `WorldControllerActiveJoinControls7` / 7 |
| `+0x1d0` | atomic-cascade-join-data | `WorldControllerAtomicCascadeJoinData72` / `0x48` |
| `+0x338` | activity-host | `WorldControllerActivityHost32` / `0x20` |
| `+0x450` | orbit | `WorldControllerOrbit4` / 4 |
| `+0x530` | desired-activity | `WorldControllerDesiredActivity68` / `0x44` |
| `+0x690` | desired-roster-join-activity | `WorldControllerDesiredRosterJoinActivity2` / 2 |
| `+0x768` | activity-start-status | `WorldControllerActivityStartStatus12` / `0x0c` |
| `+0x858` | activity | `WorldControllerActivityRecord80` / `0x50` |
| `+0x9d0` | user-join-controls | `WorldControllerUserJoinControls2` / 2 |
| `+0xaa8` | desired-join-controls | `WorldControllerDesiredJoinControls4` / 4 |
| `+0xb88` | language | `WorldControllerLanguage4` / 4 |
| `+0xc68` | countdown-timer | `WorldControllerCountdownTimer28` / `0x1c` |
| `+0xd78`, `+0xf10` | requested/accepted remote-join-data | `WorldControllerRemoteJoinData96` / `0x60` |
| `+0x10a8` | remote-join-result | `WorldControllerRemoteJoinResult16` / `0x10` |
| `+0x11a0`, `+0x1368` | host-selected / abort-requested | `WorldControllerBoolean1` / 1 |
| `+0x1278` | matchmaking-messaging | `WorldControllerMatchmakingMessaging12` / `0x0c` |
| `+0x1440` | session-disband-reason | `WorldControllerSessionDisbandReason4` / 4 |
| `+0x1520` | matchmaking-progress | `WorldControllerMatchmakingProgress16` / `0x10` |
| `+0x1618` | initial-slice-set-status | `WorldControllerInitialSliceSetStatus12` / `0x0c` |
| `+0x1708` | network_quality | `WorldControllerNetworkQuality644` / `0x284` |

The value sizes and layouts come from the separately registered serializers,
not from spacing between registry descriptors. They are native decoded-value
layouts, not packed packet layouts. The nested serializers reveal, among the
other newly typed values, these exact records:

```c
struct WorldControllerActivityStartStatus12 {
    int16_t  optional_status;  // -1 means absent; present value encodes in 11 bits
    uint16_t padding02;
    uint32_t field04_bits8;    // encoded in 8 bits
    uint32_t field08_bits20;   // encoded in 20 bits
};

struct WorldControllerInitialSliceSetStatus12 {
    uint32_t field00_bits7;    // encoded in 7 bits
    uint32_t field04_bits3;    // encoded in 3 bits
    uint32_t field08_bits20;   // encoded in 20 bits
};
```

The `activity` record is `0x50` bytes: the shared 52-byte
`ActivityDescriptor52` at `+0x00`, four bytes of native padding at `+0x34`,
an 8-byte/64-bit field at `+0x38`, a 64-bit field at `+0x40`, a 32-bit field
at `+0x48`, and four bytes of native tail padding. The desired-activity and
activity codecs both use the same descriptor schema pointer; the earlier
separate 56-byte-descriptor interpretation was wrong.

The shared descriptor separates a 40-byte durable activity identifier at
`+0x05` and its hash at `+0x30` from resolver state at `+0x00..+0x04`.
`CopyCurrentActivityIdentifierToDesiredGoalBody` at `0x0035a224` constructs a
default desired value and copies only those identity/hash fields. A server can
therefore preserve activity identity while allowing the client to resolve its
local index and flags; blindly transplanting resolver bytes from another
activity is not justified.
Ghidra now contains conservative named types for all 23 registered values and
applies them to their encoder bodies. Numeric fields whose semantics cannot
yet be proven remain named by native offset and encoded bit width. See
`notes/ghidra-world-structs.md` for the full catalog and runtime-object types.

The useful live watches are instead the independently proven runtime objects:
the activity resource manager/record, transition owner, world-controller state
manager, activity-client bubble state, slice state, and replication view.

For the current Plains/Oasis bootstrap-pair experiment, Run 382 gives the
exact resolver timeline to use when interpreting these watches. The fifth
target global row is the transition epoch. Ordinal `0x48` has table entry
`0x80d00042/0x000004bc`, remains status `2` through about five seconds, and is
status `3` by about ten seconds. The final ready bitset contains only `0x48`,
yet `0x00354240` is absent. A trace taken only at Launch-script completion can
therefore be pre-target, and a trace taken at the target setter sees a real
load that is not ready soon enough for the first world-controller decision.
Trigger rapid reads from the exact fifth-row server event and retain the run
for at least 25 seconds before concluding that readiness failed.

Run 383 adds a negative trigger boundary. The server sent one additional exact
target global after the resolver had been status `3` for 2.41 seconds. No
second `0x0036ebf8` target handler or `0x00352294` setter occurred, so the
response was suppressed before those tripwires; `0x00354240` also remained
absent. When investigating the retry path, instrument the caller/scheduler of
the function beginning near `0x00354144` and the world-controller goal-member
update machinery rather than adding another delay to the same global row.

Native Run 385 identifies that caller dynamically and statically. Entry
`0x00354144` had 23 launch-only hits, all with LR `0x00355754` and the same
outer-controller pointer. The direct call is at `0x00355750`. Its immediate
gates require caller object byte `+0x89 < 7` and completion latch `+0x80 == 0`.
Native Mars calls the resolver body 22 times between its state-2 setter and
first producer, proving status-`2` returns are normally retried rather than
being intrinsically one-shot. A target trace should first add only
`0x00354144`; do not yet add all internal branch PCs without a valid staged
positive control.

Matched Plains/Oasis Run 387 is that target-side discriminator. All target
lifecycle and resolver gates passed, including setter `r4=0x48/r28=2`, status
`2` through five seconds, status `3` by ten seconds, and final ready set
exactly `[0x48]`. The passive trace nevertheless recorded zero calls to
`0x00354144`, versus 23 same-caller calls in native Run 385. This places the
divergence before the direct call at `0x00355750`. The next useful static or
dynamic boundary is the caller's update-byte/latch scheduling state and the
goal-member application that sets it; tracing internal resolver branches is
not yet justified.

Run 391 subsequently reproduced the exact native control without either
immediate-writer PC. Runs 393--395 then explored phases `0x00354578` and
`0x00354acc` under an incorrect assumption that their bit-`0x40` writers
admitted the final poll. Preserve those runs as earlier-stage evidence only.

Run 397 is the valid entry-memory control. Its 21 captures at `0x00354144`
all contained latch `+0x80=0`, signed phase `+0x89` equal to 2 or 6, and local
flags `+0x8a=0x80`. The final group at `0x00355624` tests bit `0x80` of the
replicated controller byte, not bit `0x40`. This falsifies the former mapping.

The matching local writer is `0x0035164c`/`0x00351650` in function
`0x0035149c`. It resolves the secondary ordinal from outer `+0x130`, requires
status 3 on its promotion path, checks additional local fields, sets
`+0x8a |= 0x80`, and calls the state-transition helper with phase 7. Its direct
caller is `0x00351de0` in `0x00351a20`; the scheduler reaches that function at
`0x00353ce8`. For the target, first sample the outer controller's
`+0x80..+0x8f` and `+0x130` read-only across the already validated fifth-row
epoch. Do not trace the immediate writer until those snapshots show that the
target reaches the relevant status/gate boundary.

Run 398 completed that snapshot with a valid target lifecycle. The outer
secondary ordinal stayed `0x48` through resolver status 2 and 3, while
`+0x88=1`, signed `+0x89=2`, and latch `+0x80=0`. Flags were `0x04` for the
three loading samples and `0x00` for both ready samples; bit `0x80` never
appeared. This places the live target before the `0x0035149c` promotion, not
in local-to-replicated propagation or the final caller. Snapshot the simple
fields read by `0x0035149c` at ready epochs before adding a trace PC to this
potentially high-frequency scheduler path.

Run 399 shows that none of the directly stored ready-epoch fields explains
the missing promotion. Its coherent +10-second snapshot had `+0x1d2=4`,
`+0x13c/+0x141=0/0`, `+0x8a=0`, and `+0x490=-1`. The current tripwires are
the backing values for helpers `0x0034b030(2,0)`, `0x0033502c(1,1)`, and
`0x00336410(0,0)`. Do not infer their returns from the outer fields.

For a read-only helper snapshot, resolve absolute pointer slots
`0x01abca14` (activity manager), `0x01abc8a4` (activity-slot base), and
`0x01abc79c` (slot-index table). For `0x0033502c(1,1)`, read the index at
`table+0x0c` and the selected record's `+0x4e0` word, with record stride
`0x170`. For `0x00336410(0,0)`, use the index at `table+0x00`, then read
record `+0x4e0/+0x550`; fallback mode comes from `0x01abff04`, and handle
resolution uses base/stride words `0x01a20b78/0x01a20b7c`. For
`0x0034b030(2,0)`, derive record base `manager+2*0x12208`, select the bank via
its `+0x08` word and `(selector ^ 1)*0x9100`, then read the predicate word at
bank `+0x8478`. Validate every pointer/index before a derived read.

Run 400 proves the manager helper is not the target rejection:
`0x0034b030(2,0)=0`. The slot helpers remain unresolved because the watcher
incorrectly excluded stable index-table allocation `0x601548e0`. For RPCS3
read-only probes, do not assume all valid game allocations are `0x30......`;
the resolver backing is also successfully read at `0x60155c80`. Admit only
the known `0x30......` and `0x60......` allocation bands, retain small signed-
index and derived-address checks, and require matching early/late pointers and
indices before classifying either slot helper.

Run 402 verified that corrected probe mechanics work, but not the branch:
early/late pointers and indices matched and raw helper returns were
`0`, `-1`, and nonzero respectively, while request order failed the strict
lifecycle gate. Do not join Run402's raw memory to another run's protocol
validity. Exact target repeats are exhausted; compare retained `+0x13c` and
the helper backing on a valid native Mars lifecycle next.

Run 403 shows why a fixed late native snapshot is insufficient. It was
lifecycle-invalid, but its passive trace had already completed one native
poll/producer phase before later coherent samples found `+0x13c=0` and a
nonzero selected-object helper. The relevant tripwire is transition order:
sample resolver status, outer bit `0x80`, slot-0 state/handle, slot-1 state,
and the three helper returns as a read-only change log from activity connect.
Never assign a later selected-object value to the earlier writer decision.

Run 407 supplies the valid native order and falsifies that timing explanation:
the selected role-0 object was nonzero from the first coherent activity-window
row and remained nonzero when ready ordinal `0x91` acquired outer bit `0x80`.
The writer has a path around `0x00336410`. If outer `+0x490` is
not `-1` and byte `+0x1d0` equals the derived byte at
`outer + *(outer+0x3b4) + 0x4c8`, control branches directly toward
`0x0035164c`; otherwise it calls the selected-object helper and a nonzero
return branches away. Strict-valid Run409 records those inputs in the same
batched frame: at the first bit-`0x80` gain, native Mars has `+0x490=145`,
`+0x1d0=1`, and derived byte `1`, with no same-row input change. Target
Run399's `+0x490=-1` establishes the opposite side. Treat this as the proven
branch split when diagnosing arbitrary-load promotion.

The corresponding producer tripwire is `0x00351df0`. It scans 40 `0xd8`-byte
records at selected-object `+0x2e50` and copies a matching secondary record to
outer `+0x490`. The match requires record identity `+0` equal outer `+0x138`
and record byte `+0x38 + *(outer+0x3b4)` equal outer `+0x1d0`. Inspect those
source records before treating `+0x490` as a standalone gate or trying to
force it: target `-1` likely reflects missing/mismatched activity-object state.

Watcher arithmetic must match the PPC sequence. `lwz +0x3b4` can yield the
sentinel `0xffffffff`; `addc` followed by `clrldi ...,32` deliberately reduces
`outer + offset` modulo `2^32`, after which `lbz +0x4c8` is applied. Run408
incorrectly rejected that initial sentinel as overflow and collected no
ordinary rows. Validate the final modular address rather than banning the
intermediate carry.

The source-record tripwire is on selected-account row kind `0x0b`, not merely
on a local controller. Kind `0x0b` schema-materializes the 40 member-like
`0xd8` records scanned at membership wrapper `+0x2e50`. For an arbitrary
target, compare the projected kind-`0x01` identity ultimately stored at outer
`+0x138` against every decoded kind-`0x0b` member leading word and compare the
current `+0x1d0` byte against member `+0x38 + +0x3b4`. A carrier-only match
explains a persistent target `+0x490=-1` without any client patch.

Run409 confirms the positive control for that tripwire: native membership
populates `+0x490` at about +10.984 seconds and its equality bypass remains
coherent through the +24.802-second bit-`0x80` transition. For the next target
experiment, inspect or project the kind-`0x0b` source record itself. Do not
write `+0x490`, alter the client, or repeat the native timing comparator.

The key-only target comparator projects kind-`0x0b` biased secondary key
`0x80000091` to `0x80000048` at capture-proven body offsets while preserving
the complete captured member payload. Interpret its live result in this order:
`+0x490=0x48` proves the correct keyed record was selected; if the derived byte
then differs from `+0x1d0`, decode/project that indexed state rather than adding
another client-side gate. If `+0x490` remains `-1`, the key occurrence or
membership phase is still incomplete. Only a strict-valid lifecycle may select
either conclusion.

Run411 hit the positive raw path: `+0x490` populated with `0x48`, the indexed
byte matched `+0x1d0=1`, bit `0x80` appeared, the resolver moved status
2 -> 3 -> 4 for ordinal `0x48`, and polling/producer/kind `0x20` followed. Its
first-six request prefix failed the preregistered lifecycle gate, so retain the
formal `D/RAW_ONLY` label. When repeating this comparator, gate on the
coherent status-2 to status-3 event; do not require the final ready set to
retain an ordinal after status 4/current has consumed it. This mirrors strict
native Run409 and prevents classifying successful downstream advancement as a
resolver regression.

Run413 proves the next tripwire is post-current. About 0.43 seconds after
current `0x48`, the activity client sends its peer-leave sequence and closes;
`lobster` is visible by +5 seconds while RPCS3 and both servers remain healthy.
In the passive trace, the first target role-2 setter/poll/producer path is
coherent, but the later role-6 setter carries ordinal `0x91`. At the protocol
edge, the terminal large kind-`0x20` body begins with state `0x09`, compared
with native Run409's `0x12`. Before adding a new runtime tripwire, identify the
indirect role-6 setter caller/source in the annotated database and correlate it
with the server-authored role/authority row. A peer-leave response or timeout
extension does not test that inconsistency.

Run415 orders the two discrepancies and removes the role-6 carrier from the
upstream tripwire. The terminal helper passes and `0x00339440` stores state 6
before target `0x48` is installed or produced; only afterward does the
event-record path at LR `0x003ae068` queue `0x91` for the role-6 setter. The
next tripwire is therefore helper `0x0027284c` itself: compare its transport,
aux status/readiness, `+0x6442`, and `+0x0128&0x0100` gates in a valid native
Mars run at the same lifecycle phase. Do not mutate the later queue or role-6
setter based on Run415.

Run416 shows that native Mars takes the same helper-success/state-6 prefix.
The next discriminating tripwire is instead the second call to producer
`0x00354240`: native reaches it after setting role 6 to its ready/current
ordinal `0x91`; target sets role 6 to stale source `0x91` while only `0x48` is
ready/current, skips the producer, and enters peer leave. Future probes should
observe the event-record ingress and selected-ordinal resolver status around
that second role stage. The normal helper prefix is no longer a target failure
gate.

Run417 shows how not to instrument that ingress: adapter `0x0057c4b0` and
inner entry `0x003adf8c` are per-frame hot paths (560 hits each in the run),
so they overwrite the 128-hit ordered ring and exceed the 512-hit per-PC
history. The useful one-shot tripwire is `0x003adfe0`, the destination-state-0
copy branch. Capture incoming `r4` and destination `r30` there, then order that
single hit with target runtime/setter/producer, `0x003ae064`, `0x0035097c`,
the role-6 setter, and peer leave. Do not require input state `1`; the observed
input was state `2` while the destination was state `0` before installation.

Run418 validates that tripwire with a complete 13-hit ring. The order is join
sender -> Mars-shaped state-2 copy -> target runtime -> `0x48`/role-2 setter
and producer -> target transition -> state-1 `0x91` queue -> role-6 setter ->
peer leave. The next useful tripwire is the writer/constructor of the incoming
record before the copy, not another consumer after `0x003adfe0`.

Native reinspection on 2026-09-29 corrects the earlier slot interpretation:
`0x00354acc` calls `0x00340c08(2)` to read matchmaking/controller slot 2
(stride `0x6368`), not world-controller goal member 2. The getter reads
search configuration and slot flags; the phase accepts status 2 or 3 on
its bit-`0x40` path. Search-unavailable status 5 or the local fallback gates
call `0x00340930(2)` and can create a local world session. This remains an
earlier stage, not the final polling explanation. See
`captures/ps3/analysis/peer-parity-20260929/native-role.txt`.

## Recommended Diagnostic Order

For the next Venus run, instrument in this order:

1. Hold at `g_world_controller_spaceflight_hold_loop` if a deterministic
   pre-transition inspection window is needed.
2. Watch `g_activity_resource_manager` at `0x01a27690`, its
   `pCurrentRecord`, and transition-owner fields
   `requestedActivityIdentity/wPhaseFlags`.
3. Trace `TransitionWorldControllerState`; log `r3/r4/r5` and the typed
   `WorldControllerStateManagerPartial` for every hit.
4. Break on `0x0036ebb0` and `0x0036ebf0` to split missing active activity from
   wrong activity identity.
5. If the run stops or crashes earlier, check the four deliberate fault sites
   at `0x0036ba5c`, `0x0036bb84`, `0x0036c600`, and `0x0036c78c`.
6. If world identity succeeds, trace `0x0014d828` and its return to prove the
   exact slice-set and local instantiation result.
7. If instantiation succeeds, trace the five bubble diagnostic sites and dump
   the host activity state at activity-client `+0x50b0`.
8. If the world renders but simulation does not stabilize, trace replication
   signature failure at `0x0092d7a4` and the existing `0x12d` activity-client
   key resolver.

This sequence classifies the failure by subsystem without changing server
packet ordering or globally suppressing client safety checks.
