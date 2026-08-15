# Tower Time-of-Day Static RE

Current conclusion: the active `tower-solo-gold` replay freezes a backend
worldserver-time snapshot in selected-account `global_activity_state`.
Generated schema `0x80800b8f` proves the field is a u64 Unix-seconds value,
native state `+0x520`. In the 13-entry Tower wire form it begins at bit
`0x62f` and decodes to `0x6a27b04e`. The formerly identified aligned u32 at
body `+0xca`, `0xd44f609c`, is that value viewed one bit late: it is the
timestamp shifted left plus the first bit of the next field. Across three
fresh June 8 Tower instances the value was sampled about 1.5--2 seconds before
the first response, then remained fixed in that activity state. Related-build
Bungie types call the analogous value `worldserver_time/seconds_since_1970`,
not creation time. This remains the strongest concrete explanation for the
replay repeatedly producing the same dusk-like state.

The worldserver-time value is not itself the already identified 32-bit
world-controller random seed. Static analysis proves that the client also has
a shared instance seed and a host-synchronized activity-relative clock. The
unresolved edge is
whether the global-state time is used directly as the initial world-day phase,
used as entropy for the activity seed, or participates alongside both values.
It is nevertheless an exact server-controlled input which the current replay
holds constant.

The client and captures prove three related mechanisms:

1. selected-account global activity state carries a backend worldserver-time
   snapshot;
2. a serializable world-controller activity record carries a 32-bit random
   seed; and
3. every activity instance has a host-owned clock whose epoch is synchronized
   to joining peers.

The origin is dual-mode rather than exclusively backend or host. A
`WorldChangeCommand6072` has a seed and an explicit-seed flag. The world-load
path copies that seed when the flag is set, but generates four random bytes
locally when it is clear. Session setup can also install an entire initial
goal-state snapshot, so a backend-provided seed remains supported. Once the
instance exists, however, the activity-host side is the producer of the goal
state and joining clients consume it. No D1 static path found here sends a
literal `noon` or `dusk` value. The related-build activity-host startup
response does explicitly return `initial_phase_name` and
`use_phase_bubble_for_spawn`, so a server-selected named phase is now a real
architectural possibility rather than only a content-side guess.

## Confidence-Split Answer

### Established

- A 302-byte Tower `global_activity_state` body contains a schema u64 backend
  worldserver-time value at bits `0x62f..0x66e`; its unit is Unix seconds.
- The active replay value is `0x6a27b04e`, and all 11 copies in the gold
  selected-account stream are identical.
- Fresh Tower captures advance the true field at one second per elapsed
  second, then keep it frozen for the lifetime of that captured activity
  state.
- The client has an activity-relative clock, distinct from system wall time.
- A newly created activity initializes that clock to zero.
- Joining clients synchronize their activity-time offset with the activity
  host using a four-timestamp request/reply exchange.
- Gameplay code can resolve one of six active world controllers by identifier
  and read that controller's synchronized activity time.
- The synchronized world-controller `activity` goal member contains activity
  identity, activity nonce, instance ID, and a 32-bit random seed.
- Host-capable world-controller modes serialize selected goal members; the
  other modes apply received member updates.
- The change-world command carries a seed at `+0x688` and an explicit-seed flag
  at `+0x68c`. Its executor either copies that seed or generates four bytes
  locally into `change_world_options +0x04`.
- The local generator mixes system time in microseconds and milliseconds with
  the current PPU thread ID, then emits bytes with a 32-bit LCG.
- All 1,365 tracked `world_globals_state` bodies are the same five bytes,
  `a164000000`, across 26 capture files.

### Strong inference

The initial Tower sky/lighting variant is chosen deterministically from the
activity definition and instance-scoped inputs now known to include the
backend worldserver time and shared seed, possibly with an initial named phase
and the shared activity clock advancing that result after creation:

```text
sky state = f(activity definition, initial phase, worldserver time,
              instance random seed, activity time)
```

That model explains both observations: different Tower instances can begin at
different apparent times, while all players in one instance see the same
state. It also fits the explicit `host deterministic random` domain in the
client. The fixed global-state time can directly select the initial phase or
seed the downstream random choice. For a launch without an explicit seed, the
static code still shows that the world loader can originate its 32-bit seed
locally; the exact relationship between these two inputs remains open.

### Still unresolved

- Whether ordinary retail Tower launches normally arrive with the
  explicit-seed flag set. Both branches exist, and the stored captures do not
  record the command or visible sky needed to distinguish them.
- Whether native `global_activity_state +0x520` is consumed as an absolute
  world-day time, converted into the world-controller seed, or combined with
  a separately selected initial phase.
- The content/renderer function that maps the seed and activity time to a
  Tower sky preset or solar phase.
- Whether Tower advances continuously through a cycle or mostly selects a
  fixed seeded lighting variant for each instance.
- Which outer transport carries the first complete goal snapshot in every
  retail topology. The client supports both a wholesale session snapshot and
  later per-member host publication.

## The Shared Activity Clock

### Clock storage

The world-controller embeds a partial clock state at `+0x9008`:

```c
struct WorldControllerActivityClockState32 {
    int64_t last_synchronization_local_time; // +0x00 / controller +0x9008
    int64_t unknown_08;                      // +0x08 / controller +0x9010
    uint8_t activity_time_offset_valid;      // +0x10 / controller +0x9018
    uint8_t padding_11[7];
    int64_t activity_time_offset;            // +0x18 / controller +0x9020
};
```

`GetWorldControllerActivityTime` at `0x00902b54` is only:

```text
local monotonic time + world_controller.activity_time_offset
```

`InitializeWorldControllerSessionState` at `0x008f9b24` and
`ResetAndConfigureWorldControllerSessionState` at `0x008fa404` both set:

```text
activity_time_offset_valid = true
activity_time_offset = -local_monotonic_now
```

Consequently a newly created activity begins at activity time zero. This clock
is not PS3 wall-clock time and is not itself the selected-account creation
worldserver time at native `GlobalActivityStateDecoded1624 +0x520`; the two are distinct
instance inputs.

### Peer synchronization

The peer/session message catalog at `0x013504c0` places
`time-synchronize` after host transition/reestablishment and election messages.
`HandleWorldControllerActivityTimeSynchronization` at `0x0090fe0c` provides
the implementation.

The associated 48-byte native structure is now defined in Ghidra as:

```c
struct WorldControllerTimeSynchronization48 {
    uint64_t context;              // +0x00; exact identity still unknown
    int64_t local_send_time;       // +0x08
    int64_t remote_receive_time;   // +0x10
    int64_t remote_send_time;      // +0x18
    int64_t local_receive_time;    // +0x20
    uint32_t phase;                // +0x28; request 0, reply 1
    uint8_t padding_2c[4];
};
```

Producer/host-capable modes `6..9` accept phase `0` and return the 48-byte
sample as internal event `0x1c`. Consumer/joiner modes accept phase `1`, derive
a signed offset from the four timestamps, and call
`SetWorldControllerActivityTimeOffset` at `0x008f9af0`. The handler then records
the local synchronization time at controller `+0x9008`.

The timestamp role names above are the standard interpretation supported by
the request/reply behavior. The exact units and the transport-layer stamping
points remain to be named. The important proven behavior is that the derived
value replaces the offset used by `GetWorldControllerActivityTime`.

`GetActivityTimeForWorldIdentifierBody` at `0x00896f60` is the gameplay-facing
accessor. It searches the six active world-controller slots, checks the
matching controller's valid byte at `+0x9018`, and returns the synchronized
clock (or zero when unavailable). The nearby metadata catalog contains
`activity-time` beside authority/domain fields and `entity-seed`. This proves
the clock is exposed above the peer-session implementation, although the final
content/renderer consumer remains unresolved.

## Seed Origin: Explicit Or Locally Generated

`CreateWorldChangeCommandBody` at `0x00e4d6b0` builds a `0x17b8`-byte command.
The relevant part of the Ghidra structure is:

```c
struct WorldChangeCommand6072 {
    // ... activity name/symbol and other launch data ...
    uint32_t random_seed;              // +0x688
    uint8_t random_seed_explicit;      // +0x68c
    uint8_t padding_68d[3];
    // ... remaining launch data ...
};
```

`ExecuteWorldChangeAndLoadActivity` at `0x003338a0` allocates a `0x2970`-byte
`change_world_options` object and runs this exact branch:

```text
if command.random_seed_explicit:
    change_world_options.random_seed = command.random_seed
else:
    generate_local_pseudo_random_bytes(4,
        &change_world_options.random_seed)
```

The target prefix is now represented in Ghidra as:

```c
struct WorldChangeOptionsSeedPrefix28 {
    uint32_t unknown_00;
    uint32_t random_seed;              // +0x04
    uint64_t unknown_08;
    uint8_t unknown_10[8];
    uint32_t flags;                    // +0x18
};
```

`GenerateLocalPseudoRandomBytesBody` at `0x0011d964` is not a server-fed RNG.
It XORs the following local values into a 32-bit state:

- `sys_time_get_system_time` converted to milliseconds;
- the low 32 bits of raw `sys_time_get_system_time` in microseconds; and
- the low 32 bits of `sys_ppu_thread_get_id`.

It then advances `state = state * 0x19660d + 0x3c6ef35f` for each output byte.
Therefore a world host can originate an unpredictable-per-load seed entirely
locally. The explicit branch still allows the backend, a debug command, or a
preexisting session snapshot to dictate the seed.

## The Shared Instance Seed

World-controller goal member `8`, named `activity`, has native size `0x50` and
uses `EncodeWorldControllerActivityRecordBody` at `0x009125c0`. Its Ghidra
layout is:

```c
struct WorldControllerActivityRecord80 {
    ActivityDescriptor52 activity; // +0x00
    uint8_t padding_34[4];          // +0x34
    uint64_t activity_nonce;        // +0x38
    uint64_t instance_id;           // +0x40
    uint32_t random_seed;           // +0x48
    uint8_t padding_4c[4];          // +0x4c
};
```

The encoder emits the nested activity descriptor, 64-bit activity nonce,
64-bit instance ID, and 32-bit random seed. The field-name catalog at
`0x01355010..0x01355040` independently lists the same sequence:
`activity`, `activity-nonce`, `instance-id`, `random-seed`.

`ApplyWorldControllerGoalMemberUpdateSet` at `0x0091200c` consumes masks for
23 goal members in non-host modes. The paired producer body,
`PublishWorldControllerGoalMemberUpdateBody` at `0x00912258`, serializes
selected members only for the host-capable mode family; its thunk is
`SerializeWorldControllerGoalMemberUpdate` at `0x00912250`. The outer publisher
at `0x0090fd0c` resolves the peer/session slot before calling it. Therefore the
seed is synchronized world-controller state, not a local-only launch option.

The internal world-change debug command reinforces the interpretation.
`FormatWorldChangeDebugCommandBody` at `0x003346b8` formats:

```text
Change world (..., random_seed='%c 0x%08X').
```

Its command object has the 32-bit seed at `+0x688` and an explicit-seed flag at
`+0x68c`. `Change slice-set` is a separate operation. The seed therefore
belongs to activity/world creation, exactly where an instance lighting choice
would be made.

## Initial Snapshot Versus Later Host Publication

`ConfigureWorldControllerGoalStateForSession` at `0x009187d0` copies a complete
`0xb20`-byte initial goal-state snapshot supplied by session setup.
`InstallWorldControllerGoalStateSnapshot` at `0x0091866c` clears the live state
region at controller `+0x8470`, copies in the supplied snapshot, changes the
world-controller mode at `+0x8468`, and updates read/write authority when the
mode family changes.

This supplies the other seed-origin route:

- the main service can construct the initial snapshot or an explicitly seeded
  world-change command; or
- an elected local/remote activity host can take the no-explicit-seed branch,
  generate the seed locally, and publish the live activity member.

What is clear is the ownership after setup: host-capable modes publish the
active goal member, joiner modes apply it, and the peer clock is synchronized
against that activity host. What remains unknown is which input branch retail
normally selects for a Tower launch.

## Capture Result

The tracked capture corpus contains 26 decrypted selected-account files with
1,365 `world_globals_state` rows. Every row is exactly five bytes:

```text
a1 64 00 00 00
```

The command used was:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic --kind 0x02 \
  --tail-len 5 --only-nonempty \
  | rg -o 'tail5=[0-9a-f]+' | sort | uniq -c
```

This rules out a varying literal Tower time-of-day in that row.

### Exact `global_activity_state` worldserver time

The Tower variant of server response kind `0x01`,
`global_activity_state`, has a 302-byte body. Complete generated-schema decode
corrects the earlier byte-aligned interpretation: schema `root.9.4` is a u64
at wire bits `0x62f..0x66e`, decoded to native state `+0x520`.

| No-peer Tower capture | First response (local time) | Aligned bytes `+0xca` | True schema u64 |
| --- | --- | ---: | ---: |
| `20260608-231100` | `2026-06-08 23:12:50.004` | `0xd44f5dc0` | `0x6a27aee0` |
| `20260608-231354` | `2026-06-08 23:15:41.291` | `0xd44f5f16` | `0x6a27af8b` |
| `20260608-231701` (`tower-solo-gold`) | `2026-06-08 23:18:55.780` | `0xd44f609c` | `0x6a27b04e` |

The true values are Unix seconds about 1.5--2 seconds before the first state
response. Their deltas are 171 and 195 seconds for 171.287 and 194.488 seconds
of capture-time separation. Within the gold capture, all 11
`global_activity_state` polls carry the same value. The field is a stable
snapshot, not the current poll time. Capture timing alone previously suggested
"creation time"; the related-build schema name `worldserver_time` is the
better semantic interpretation.

The misleading `Unix * 2` relationship is now explained exactly. Bit `0x62f`
is bit 7 of body byte `0xc5`; the u64 ends after the first seven bits of byte
`0xcd`. Reading aligned bytes `+0xca..+0xcd` therefore returns the low
timestamp bits shifted left once, with the first bit of the following
optional-list count in bit 0. Tower's following count is zero, so the aligned
word is exactly twice the true timestamp.

The selected-account response envelope is 17 bytes before the inner body, but
that does not make the field byte-aligned. The Ghidra wire type is intentionally
just `byte packedSchemaBits[302]`; `GlobalActivityStateDecoded1624` contains
the meaningful native field. See `notes/global-activity-state.md` for the full
wire/native layout.

This is not proof that the renderer reads Unix time directly. It is proof that
the main activity service supplies a stable per-instance time/entropy input
and that blind replay fixes it. Related-build startup schemas also show a
separate server-returned `initial_phase_name`. Captures have no noon/dusk labels, so they
cannot retrospectively distinguish direct phase use from seed derivation.
Peer gameplay streams are also encrypted in the useful host/join captures,
limiting direct recovery of the `time-synchronize` exchange.

### Safe differential experiment

Rewrite only the 64 schema bits beginning at Tower body bit `0x62f`, preserving
the preceding bool and the following optional-list count:

- add `21600` seconds for a six-hour shift;
- add `43200` seconds for a twelve-hour shift; or
- use the current Unix time for a fresh worldserver-time snapshot.

Do not patch aligned u32 `+0xca`; it straddles the timestamp and the next
field. Every repeated kind-`0x01` copy must be changed coherently, not only the
first response. If the sky changes, this confirms the worldserver-time-to-lighting path.
If it does not, the next controlled value is
`WorldControllerActivityRecord80.random_seed`; worldserver time may feed only
instance bookkeeping while the peer-published seed selects the lighting
variant.

## Negative Findings

- The ELF's literal `time of day` at `0x013245a0` is adjacent to a renderer
  opcode jump table. It is not referenced by the dispatcher and is not a
  0x200-byte world-time type descriptor. The previously misleading Ghidra
  handler names were corrected to `HandleRendererCommandOpcode14..24`.
- The other direct clock imports examined are monotonic/system-time wrappers
  used broadly for startup, timeout, and logging work. No path was found that
  feeds PS3 wall-clock time directly into Tower lighting.
- This does not contradict the global-state result: native state `+0x520` is a
  backend Unix time arriving over the selected-account service, not the PS3
  reading its own wall clock in the renderer.
- `c_mock_cheat_advance_time_server_message_component` proves that simulation
  time can be advanced through a server-message component, but it does not
  identify the production Tower sky packet.

## Decisive Runtime Checks

The combined capture/static result suggests narrow experiments rather than
more blind packet replacement:

1. Shift the u64 at Tower wire bits `0x62f..0x66e` by six or twelve hours in
   every repeated gold response and record the initial Tower sky.
2. Hold `WorldControllerActivityRecord80.random_seed` constant across several
   new solo Tower instances. If the initial sky repeats, the seeded-selection
   part of the model is confirmed.
3. Change only the seed and record the initial sky. This can reveal whether the
   mapping is a small preset index or a continuous phase.
4. Join a second client after a controlled delay. If its sky matches the
   progressed host rather than the host's original load frame, the
   activity-clock contribution is confirmed.
5. Break at `0x0033392c` inside the world-change executor and log command
   `+0x68c`, command `+0x688`, and options `+0x04`. Breakpoints at `0x00333938`
   (explicit copy) and `0x0033394c` (local RNG call) then identify the branch
   actually taken without changing behavior.

Useful static/runtime anchors are:

| Address | Use |
| --- | --- |
| `0x00e2e54c` | decode the 302-byte global-state schema into a `0x658` native object |
| `0x002fcddc` | concrete activity-client forwarding callback for global state |
| `0x0092bfbc` | copy decoded global state and dispatch activity-client event `0x17` |
| `0x001d97d0` | event-`0x17` sink; calls state-provider virtual slot `+0x40` |
| `0x00273e04` | obtain installed global-state tail from activity-client storage |
| `0x0011d964` | local system-time/thread-ID-seeded LCG byte generator |
| `0x003338a0` | execute change-world; explicit seed versus local generation |
| `0x003346b8` | world-change debug command; seed `+0x688`, explicit flag `+0x68c` |
| `0x00896f60` | gameplay-facing activity-time lookup by world identifier |
| `0x008f9b24` | initial session creation and activity-time epoch zero |
| `0x008fa404` | session reset/reconfiguration and epoch reset |
| `0x00902b54` | read current activity-relative time |
| `0x0090fe0c` | host/joiner four-timestamp synchronization |
| `0x0091200c` | apply received 23-member goal update set |
| `0x00912258` | host goal-member publisher body (`0x00912250` thunk) |
| `0x009125c0` | encode activity nonce, instance ID, and random seed |
| `0x0091266c` | decode activity record and store the seed at destination `+0x48` |
| `0x00e4d6b0` | create `WorldChangeCommand6072` with seed/present fields |

Do not patch the activity clock to a fixed value until the seed experiment has
separated initial sky selection from clock progression. Freezing the clock can
mask the actual seeded preset while also breaking time-dependent world logic.
Also avoid a stopping runtime breakpoint at `0x0092bfbc` for now: two attempts
with the current custom RPCS3 GDB path terminated RPCS3 in SPU/atomic failures.
Read-only PINE inspection was stable.
