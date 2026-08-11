# 2026-08-11 Tower Time-of-Day Static RE

Investigated whether the Tower's apparent time of day is selected by the main
service, randomized by the activity host, or independently selected by each
client. This was a static Ghidra and tracked-capture pass only; no server source
was changed.

## Static findings

- Recovered `GetWorldControllerActivityTime` at `0x00902b54`. It returns local
  monotonic time plus the signed world-controller offset at `+0x9020`.
- `InitializeWorldControllerSessionState` (`0x008f9b24`) and
  `ResetAndConfigureWorldControllerSessionState` (`0x008fa404`) set the offset
  to negative local monotonic time, making activity time zero at creation.
- Recovered the 48-byte time synchronization handler at `0x0090fe0c`. Host
  modes return a phase-0 four-timestamp sample as event `0x1c`; joiner modes
  accept phase 1, derive an offset, and install it at `+0x9020`.
- Confirmed the peer protocol catalog contains `time-synchronize` after host
  transition/reestablishment and election messages.
- Refined `WorldControllerActivityRecord80` to name `activity`,
  `activity_nonce`, `instance_id`, and `random_seed`. Its encoder at
  `0x009125c0` emits the seed as a 32-bit value at native offset `+0x48`.
- Recovered the paired 23-member goal-state paths: non-host modes apply member
  masks at `0x0091200c`; host-capable modes serialize selected members at
  `PublishWorldControllerGoalMemberUpdateBody` (`0x00912258`), reached through
  the peer/session-aware publisher at
  `0x0090fd0c`.
- Recovered wholesale goal-state installation: `0x009187d0` copies a
  `0xb20`-byte initial snapshot and `0x0091866c` installs it into the live
  world-controller state. This preserves a backend-supplied seed route; the
  later world-loader trace establishes local generation as the alternative.
- Confirmed the internal world-change command carries an optional 32-bit seed
  at command `+0x688`, with the explicit-seed flag at `+0x68c`.
- Recovered `ExecuteWorldChangeAndLoadActivity` (`0x003338a0`). It copies the
  command seed to `change_world_options +0x04` when the explicit flag is set;
  otherwise it generates four bytes locally at the same destination.
- Applied `WorldChangeCommand6072 *` to the command locals in the executor and
  constructor. The executor decompile now renders the seed branch directly as
  `bRandomSeedExplicit`, `dwRandomSeed`, `qwUnknown690`, and the named option
  flags instead of raw offsets.
- Recovered `GenerateLocalPseudoRandomBytesBody` (`0x0011d964`). It seeds a
  32-bit LCG from PS3 system time in microseconds and milliseconds plus the low
  32 bits of the current PPU thread ID. The no-explicit-seed branch therefore
  does not require a backend value.
- Recovered `GetActivityTimeForWorldIdentifierBody` (`0x00896f60`) and
  `FindWorldControllerByIdentifierBody` (`0x00905d58`). Gameplay code can find
  one of six active controllers by identifier and read its synchronized clock.
- Corrected a false no-return flow override on the 32-bit bit-reader call in
  `DecodeWorldControllerActivityRecordBody` (`0x0091266c`). The complete
  decompile now visibly stores the decoded seed at `+0x48` and returns reader
  status.

## Capture check

Ran the selected-account row analyzer across `captures/ps3/traffic/`.

```text
world_globals_state: 26 capture files, 1,365 rows
all bodies: a164000000

global_activity_state: 26 capture files, 1,385 rows
lengths: 195, 302, 342, 351, 367, 383 bytes
```

The constant five-byte `world_globals_state` body cannot be a varying literal
Tower time-of-day value. The captures lack visual noon/dusk annotations, so no
retrospective seed-to-sky correlation was possible.

## Ghidra changes

Created/refined structures:

- `WorldControllerActivityRecord80`
- `WorldControllerTimeSynchronization48`
- `WorldControllerActivityClockState32`
- `WorldChangeCommand6072`
- `WorldChangeOptionsSeedPrefix28`

Named or refined the following functions:

- `GetWorldControllerActivityTime`
- `SetWorldControllerActivityTimeOffset`
- `HandleWorldControllerActivityTimeSynchronization`
- `InitializeWorldControllerSessionState`
- `ResetAndConfigureWorldControllerSessionState`
- `ApplyWorldControllerGoalMemberUpdateSet`
- `SerializeWorldControllerGoalMemberUpdate` (thunk)
- `PublishWorldControllerGoalMemberUpdateBody`
- `ConfigureWorldControllerGoalStateForSession`
- `InstallWorldControllerGoalStateSnapshot`
- `RegisterMockCheatAdvanceTimeServerMessageComponent`
- `ExecuteWorldChangeAndLoadActivity`
- `CreateWorldChangeCommandBody`
- `GenerateLocalPseudoRandomBytesBody`
- `GetActivityTimeForWorldIdentifierBody`
- `FindWorldControllerByIdentifierBody`
- `DecodeWorldControllerActivityRecordBody`

Corrected a false lead around the literal `time of day` at `0x013245a0`. The
adjacent entries are renderer command opcode handlers, not a world-time class.
The dispatcher and handlers are now named accordingly, with a plate comment
recording the limitation.

## Working model

The most useful implementation hypothesis is:

```text
Tower sky = f(activity definition, shared random seed, shared activity time)
```

The activity-host/world-controller layer owns and synchronizes the live clock
and publishes the active goal state. The main service may provide an explicit
seed or an initial seeded snapshot; if it does not, the world loader generates
one locally. The loader seed and published activity seed are structurally
consistent, but the exact copy between them has not yet been recovered. No
semantic noon/dusk field was found in the main selected-account world-globals
row. The next decisive test is to log the explicit flag during a
retail-equivalent Tower launch, then force a fixed activity seed across repeated
loads while leaving the activity clock unmodified.

## Addendum: exact replayed backend epoch

Followed up on the observation that the active replay consistently produces
the same dusk-like Tower visuals. The active `tower-solo-gold` alias was
confirmed as:

```text
captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
```

Extracted every selected-account server response kind `0x01` and compared the
302-byte Tower variant across the three same-day no-peer captures. A
big-endian u32 at body `+0xca` is an exact Unix epoch in half-second ticks:

| Capture | First response | Value | Difference from `floor(timestamp * 2)` |
| --- | --- | ---: | ---: |
| `20260608-231100` | `23:12:50.004` | `0xd44f5dc0` | `-4` |
| `20260608-231354` | `23:15:41.291` | `0xd44f5f16` | `-4` |
| `20260608-231701` | `23:18:55.780` | `0xd44f609c` | `-3` |

The first-to-second value delta is 342 half-seconds over 171.287 seconds; the
second-to-third delta is 390 half-seconds over 194.488 seconds. The field is
therefore created from backend wall time immediately before the first state
response. It is not a poll timestamp: every one of the 11 global-state rows in
the gold capture is byte-identical and retains `0xd44f609c`.

The selected-account envelope has a 17-byte prefix, placing the same scalar at
complete response `+0xdb..+0xde`. Searching the gold selected-account messages
found that byte sequence only at that location in the 11 kind-`0x01` rows.
The earlier same-day byte diff reported only changed byte `+0xcd` because the
upper three bytes of the scalar happened to match. Other captures with newly
created activity bodies usually show the same `timestamp * 2 - 3/-4` relation;
older deltas occur where a connection receives a reused instance body, which
supports the creation-epoch interpretation.

This materially revises the working model. The gold replay holds a concrete
server-provided instance time/entropy input constant. It does not yet prove
whether the renderer uses the epoch directly, derives the world-controller
random seed from it, or combines it with the host-synchronized activity clock.
The smallest follow-up is to change body `+0xca` coherently in every repeated
302-byte row by `0x0000a8c0` (six hours) or `0x00015180` (twelve hours) and
record the initial sky.

## Addendum: generated schema and application path

Used safe read-only PINE memory inspection to resolve the live schema objects:

- `g_GlobalActivityStateSchemaCodec` at `0x01aabec0` is 16 bytes and contained
  root handle `0x80800e76`, descriptor `0x01160b38`, runtime state
  `0x01bd3028`, and context `0x018e08f8`.
- Root handle `0x80800e76` resolves to wrapper `0x01160b78`; its nested handle
  `0x80800b8f` resolves to body schema `0x0118f5ac` with exact native stride
  `0x658`.
- The activity-client interface at `0x01897c44` resolves to object
  `0x01ab9d7c`, vtable `0x013e7cf0`, and slot `+0x1ac` OPD `0x01854100`.
  Its code target is `0x002fcddc`, which forwards to the state-copy body at
  `0x0092bfbc`; that body dispatches activity-client event `0x17`.
- The dynamic-schema selector codec at `0x01bc9128` had root handle
  `0x80800046`. Its type-41 handler decodes the runtime-selected schema handle
  and then decodes that selected payload.

Created and applied these Ghidra structures:

- `SelectedAccountGlobalActivityStateWire302`, with
  `dwBackendUnixHalfSecondEpoch` at `+0xca`;
- `GeneratedSchemaCodec16`, applied to
  `g_GlobalActivityStateSchemaCodec`.

Named and commented the global-state forwarding/copy/event chain, schema-object
traversal, dynamic selector, bool/u32/type-24 scalar decoders, and the MSB-first
up-to-64-bit reader. This connects the capture row to a real generated schema
and activity-client state application, although the expanded destination field
and renderer consumer still need to be traced.

Two stopping breakpoint attempts at `0x0092bfbc` closed the GDB remote and
terminated RPCS3 with SPU/atomic failures. Temporary probe changes were
reverted; the breakpoint is not currently a reliable tracing point. The v2
server and RPCS3 processes used for that check were stopped. No server source
was edited during this work.

## Addendum: offline schema-walker boundary

Ran the static schema resolver against handle `0x80800b8f`. It independently
reported root `0x0118f5ac`, 10 top-level fields, and stride/bit span `0x658`.
Feeding the captured 302-byte body to the generic bitstream diagnostic did not
produce a valid field walk: the tool currently treats generated type `2` as a
zero-width unknown, while the recovered client handler proves type `2`
consumes one boolean bit. The same schema later uses runtime-selected type
`41`, which the offline tool also does not yet model. The resulting residual
and values are intentionally not promoted as packet fields. The exact handler
semantics and this tooling limitation are recorded in
`notes/bap-schema-bitstream.md`.
