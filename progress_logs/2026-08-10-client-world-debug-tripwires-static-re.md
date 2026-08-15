# 2026-08-10 Client World Debug/Failure Tripwires Static RE

## Scope

Continued the static v1.24 Ghidra pass after the Venus fixture-debt audit. The
goal was to find debug strings, deterministic holds, and explicit client error
paths that can classify arbitrary-activity, slice-set, bubble, connection, and
replication failures before more server replay branches are added.

No RPCS3 run was started and no d1-server or v2 source file was edited.

Current-truth documentation is in:

- `notes/client-world-debug-tripwires.md`;
- `notes/client-world-architecture-static-re.md`;
- `notes/venus-world-loading-fixture-audit.md`.

## String and Error Sweep

Searched `EBOOT.1.24.elf` for world-controller, slice-set, bubble, activity,
connection, authority, sensor, replication, and explicit error strings.

High-value families included:

- activity-client bubble state invalid/mismatch/count diagnostics around
  `0x012dc848`;
- world-controller error-state names around `0x012f7278`;
- the spaceflight hold instruction at `0x012fa078`;
- primary BAP start/timeout diagnostics around `0x012fa560`;
- world-transition DLC/permission/completion diagnostics around `0x012fcc20`;
- spawn denial reasons around `0x012feb30`;
- replication allocation and view-signature diagnostics at `0x01351e60` and
  `0x01357b2c`.

Many strings had no ordinary Ghidra xref because PowerPC code constructs their
addresses with split `lis` plus `addi`/`addic`/`ori` immediates and several
functions were truncated at shared register-save stubs. A read-only local ELF
scanner resolved those address constructions and direct `bl` targets. No files
were written by the scanner.

The MCP bridge had inline Ghidra-script execution disabled, so no attempt was
made to change that setting. Relevant executable gaps were disassembled
through normal Ghidra operations and given explicitly named continuation-body
functions after the shared save stubs.

## Central Transition/Error Funnel

Renamed `0x00355d54` to `TransitionWorldControllerState` and recovered its
effective three-argument prototype:

```c
int TransitionWorldControllerState(
    int target_stage,
    int error_code,
    char *detail_message);
```

On accepted transitions it records timestamp/error fields at world-controller
`+0x128/+0x12c`, tears down world/session/replication state, and queues the
target state. Direct failures commonly target stage `0x19`, which the stage
table names `setup:orbit_loading`.

Concrete direct callers:

| Call | Code | Reason |
| ---: | ---: | --- |
| `0x003625d0` | `0x96` | Demonware connection initiation failure. |
| `0x003626b4` | `0xa3` | IP resolution timeout. |
| `0x003626e4` | `0x95` | Demonware lobby timeout. |
| `0x003631e0` | `0xad` | Primary BAP `start_connection` failure. |
| `0x003632b8` | `0xad` | Primary BAP timeout. |
| `0x0036ea38` | `0x17` | World requires DLC. |
| `0x0036ea70` | `0x18` | World requires permissions. |
| `0x0036ebb0` | `0x37` | Transition completed without active activity. |
| `0x0036ebf0` | `0x37` | Transition completed with wrong active activity. |

Created/named `MapSubsystemFailureToWorldControllerError` at `0x00535ccc`.
For input class `2` and outcome below `14`, its switch maps to codes `0x79`,
`0x7a`, `0xa5..0xab`, and `0x114`. The outcome enum names remain unknown.

## Activity World-Transition Completion

Recovered the real body of `TickActivityWorldTransition` at
`0x0036e92c -> 0x0036e934`.

The transition owner holds:

- requested activity identity at `+0x600`, exactly 0x28 bytes;
- adjacent copied fields at `+0x628/+0x630`;
- phase/result bit inputs at `+0x660/+0x668/+0x670`.

The resource side was bounded too. `GetActivityResourceManager` at
`0x00209340` returns singleton `g_activity_resource_manager` at `0x01a27690`.
Its current resource-record pointer is at `+0x04`.
`HasActiveActivityResource` tests byte `+0x00` of that record, while
`IsActivityResourceRequestInFlight` tests record field `+0x290` against idle
sentinel `-1`. The completion equality check uses the first 0x28 bytes of this
current record.

It first rejects unavailable DLC or permissions. After async transition work
finishes, it requires an active activity and compares the requested 0x28 bytes
against the active activity descriptor. Missing and mismatching activities use
different call sites but both transition to stage `0x19`, error `0x37`.

This is a direct way to distinguish:

- a Venus preload that never became active;
- a Tower-derived activity that became active under a Venus-looking launch;
- later failures after the correct activity was selected.

`BeginActivityWorldTransition` at `0x0036e384` copies the requested identity and
constructs large sentinel-initialized activity-state buffers before handing
them to the transition/resource layer.

## Intentional Hold Gate

Recovered `UpdateWorldControllerSpaceflightHoldGate` at
`0x003603e0 -> 0x003603e8` and named BSS byte:

```text
g_world_controller_spaceflight_hold_loop @ 0x01ac0060
```

When nonzero, the branch at `0x00360418` emits `Holding` plus the instruction
to clear `world_controller_spaceflight_hold_loop`, then skips normal transition
work for the tick. This provides a deterministic inspection window without
globally suppressing error teardown.

## Bubble Reconciliation

Recovered `ValidateAndInstallActivityClientBubbleState` at
`0x001d8468 -> 0x001d8470` and its caller
`CommitWorldControllerActivityClientState` at `0x00335dac`.

Concrete object fields:

```text
activity client +0x10    installed flag
activity client +0x14    activity handle; reset to -1 on failure
activity client +0x50b0  host activity state
host state +0x10         bubble count
host state +0x14         selected state-index bytes
activity client +0x640   installed bubble count; reset to 0 on failure
activity client +0x644   bubble records, stride 8
activity client +0x844   current 12-byte summary
activity client +0x850   previous 12-byte summary
```

Exact diagnostic sites were annotated:

- `0x001d871c`: valid state index resolved to state marked invalid;
- `0x001d882c`: more than the supported single state selected;
- `0x001d8850`: state index/count mismatch;
- `0x001d8978`: invalid host activity state;
- `0x001d8998`: host/local bubble count mismatch.

Every failure returns false and clears the installed bubble state. This makes
the diagnostics preferable to a forced-success patch.

## Slice-Set Transition

Recovered `TransitionActivitySliceSet` at `0x0014d738 -> 0x0014d740` and the
world-controller driver at `0x003336dc -> 0x003336e4`.

For nonnegative slice indices, the client checks registered/allowed slice state
under activity `+0x1114`, uses current slice index `+0x110c`, calls
`InstantiateActivitySliceSet` at `0x0014d828`, and marks failed indices under
`+0x1194` when instantiation returns zero. Index `-1` is the unload path.

The driver obtains the chosen slice index from its state object `+0x04` and
passes optional spawn/transition data before dispatching success notification
or cleanup.

## Connection and Preload State Machines

Recovered `UpdatePrimaryOutboundBapConnection` at
`0x00363138 -> 0x00363140`. Owner `+0x34` advances through initialization,
start, waiting, and connected states `0..3`. Both immediate start failure and
timeout call the central funnel with code `0xad`.

Recovered `UpdatePlayerDemonwareConnection` at
`0x0036248c -> 0x00362494`, providing the `0x96`, `0x95`, and `0xa3` failure
sites above.

Recovered `UpdateWorldControllerActivityPreload` at
`0x0036b9c8 -> 0x0036b9d0`. Its owner `+0x522` uses bit `0x40` for preload
requested/in progress and bit `0x80` for preload complete.

Recovered `UpdateWorldTagLoader` at `0x00150928 -> 0x00150930`. Its diagnostics
separate package/resource lifecycle failure from BAP/session failure.

The activity precache routine is now more narrowly identified. It does not
select an arbitrary destination: owner `+0x530 == 0x1a` resolves registered
name `orbit`; all other values resolve `ambient_bootstrap`. Created continuation
bodies for the two resolvers and for the registration-name check. Missing
registration logs at `0x0036ba2c`; failed post-request validation logs at
`0x0036bb48`.

Both failures contain a deliberate no-callback diagnostic trap: `0x0036ba5c`
and `0x0036bb84` store `0x2a` through address `1`. These are not failed return
codes. They were annotated explicitly so a future patch audit does not mistake
NOPing the invalid store for satisfying the resource predicate.

Recovered two later teardown bodies:

- `UpdateWorldControllerMemoryRelease` at `0x0036c3bc -> 0x0036c3c4` uses
  owner `+0x522` bits `0x400/0x800`, resource handle `+0x568`, and timeout
  counter `+0x570`; counter greater than `0x3e9` enters the invalid-write trap
  at `0x0036c600`;
- `UpdatePatchablePackageUnregistration` at
  `0x0036c664 -> 0x0036c66c` uses bits `0x1000/0x2000`; unregistration results
  other than accepted/waiting values `1/3` can enter the trap at `0x0036c78c`.

Recovered the exact 20-value transition-status pointer table at `0x012f7454`
and created `ActivityWorldTransitionStatus`. Its diagnostically useful values
include debug-initiated `5`, teleportation `6`, precache failure `8`, slice
not-found/load/instantiate `13/14/15`, public activity-host mismatch `16`, and
AH session-parameter mismatch `19`.

## Replication Failure States

Recovered `ValidateReplicationViewState` at `0x0092d560 -> 0x0092d568`.
A 16-byte signature mismatch logs `view signature mismatch, no replication`,
resets the view, and stores state `9` at view `+0x28`. Other invalid paths store
states `4`, `5`, or `10`.

Recovered `AllocateReplicationEntityStorage` at
`0x008e1b1c -> 0x008e1b24`. The pool has exactly `0x400` records; exhaustion
calls renamed `SetReplicationDiagnosticFailure`.

## World-Controller Goal-Data Layout

Recovered the fixed-offset top-level registration performed by
`DescribeWorldControllerGoalDataObject` at `0x00910ef0 -> 0x00910ef8` and the
field-size registration at `0x00917ca4 -> 0x00917cac`.

The most useful native fields for live destination bring-up are:

```text
goal data +0x530   desired-activity (registered size 0x44)
goal data +0x768   activity-start-status (0x0c)
goal data +0x858   current activity (0x50)
goal data +0x1618  initial-slice-set-status (0x0c)
goal data +0x1708  network_quality (0x284)
```

The same object also contains active/desired join controls, activity host,
orbit state, remote-join request/result, matchmaking host/messaging/progress,
abort, disband, language, and countdown fields. The complete offset table is
in `notes/client-world-debug-tripwires.md`.

Nested encoder/decoder pairs recovered exact native layouts:

- activity-start-status: optional signed 16-bit value at `+0` (`-1` absent,
  present value encoded in 11 bits), u32 fields at `+4/+8` encoded in 8 and 20
  bits;
- initial-slice-set-status: u32 fields at `+0/+4/+8` encoded in 7, 3, and 20
  bits;
- activity record: `0x38`-byte nested activity descriptor, then fields at
  `+0x38/+0x40/+0x48`, total native size `0x50`.

Created conservative Ghidra types
`WorldControllerActivityStartStatus12`,
`WorldControllerInitialSliceSetStatus12`, and
`WorldControllerActivityRecord80`. Field semantics that cannot yet be proven
were left numeric. The top-level offsets are native object offsets and were
not misrepresented as a packed network packet.

## Ghidra Changes

Added conservative names, prototypes, plate comments, and instruction comments
for all paths above. Shared-save continuation bodies are named as analysis
bodies and explicitly documented as not independently callable.

The Ghidra program was saved after the annotations. No ELF bytes were patched.

## 2026-08-10 Addendum: Schema-Registry Correction and Structification

Further decompilation of `RegisterWorldControllerGoalDataMembersBody` corrected
the “goal-data layout” interpretation above. The object at `r3` is a
`0x1d4c`-byte schema/member registry, not a live goal-value object:

- offsets `+0x000..+0x1708` are variable-size member-descriptor objects;
- `+0x1ce8` is the schema context;
- `+0x1cf0` is a 23-entry pointer table populated with the addresses of those
  descriptors.

Therefore registry `+0x530/+0x768/+0x858/+0x1618/+0x1708` must not be used as
live desired/current/slice watches. The value sizes remain valid because they
come from the separate field registration at `0x00917cac`, and the value
layouts remain valid because they come from the separate serializer bodies.
`notes/client-world-debug-tripwires.md` was corrected rather than preserving
the stale interpretation as current truth.

Created and applied a larger native type hierarchy in `EBOOT.1.24.elf`:

- all 23 world-controller goal values, their common
  `SchemaBitWriterPartial44`, and `WorldControllerGoalSchemaRegistry`;
- activity resource manager/record/identity and the global manager at
  `0x01a27690`;
- world-transition and central state-manager partials, including the typed
  singleton pointer at `0x01abc89c`;
- activity-client host/bubble records, summaries, 64-entry installed table,
  slice state/context, and initial-slice driver state;
- replication view state, the 1024-record `0x58`-stride entity pool at
  `0x01b966a8`, allocation mask at `0x01bac6a8`, and high-water value at
  `0x01bac728`;
- the opaque but exact `SelectedAccountDebugCommand528` used by selected
  account message kind `0x21`.

Applied corresponding prototypes to the serializer bodies and the
world-transition, bubble, slice, resource, and replication functions. Typed
decompilation now resolves direct fields such as
`pOwner->requestedActivityIdentity`,
`pState->dwInstalledBubbleCount`,
`pHostState->stateIndexByBubble[]`,
`pSliceState->nCurrentSliceSetIndex`, and
`pView->nFailureState`.

The complete current type catalog and uncertainty policy are in
`notes/ghidra-world-structs.md`. No server source or ELF bytes were changed.
