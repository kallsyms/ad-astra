# Client World-Loading Debug and Failure Tripwires

This note records static v1.24 client diagnostics and explicit failure gates
that are useful while bringing up arbitrary activities, slice-sets, and bubble
transitions. Addresses are virtual addresses in `EBOOT.1.24.elf`.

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
| `0x00340194` | `GetWorldControllerStateManager` | Returns the typed controller state manager: current stage, 38 handlers, transition timestamp, and error code. |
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

On an accepted error transition it records a timestamp at world-controller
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

`MapSubsystemFailureToWorldControllerError` at `0x00535ccc` is another useful
pre-localization hook. When its first argument is `2` and its second argument
is below `14`, it maps the input outcome to error codes `0x79`, `0x7a`,
`0xa5..0xab`, or `0x114`, all targeting stage `0x19`. The input outcome names
are not yet recovered, so log both arguments rather than naming them from the
animal error eventually shown by the UI.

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
| `+0x1114` | Registered/allowed slice-set lookup state. |
| `+0x1194` | Per-slice failure state; a failed instantiation marks the requested index. |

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
