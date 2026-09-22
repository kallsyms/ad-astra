# Destiny 1.24: 60 FPS feasibility research

Updated September 20, 2026. A three-write native RPCS3 prototype now uncaps
presentation while retaining the nominal 30 Hz game clock. It is **not yet a
validated 60 FPS gameplay mod**: the available fallback host cannot render
the Tower at 30 FPS, so the requested 30-vs-60 movement comparison remains
outstanding. Inventory cursor movement has a useful 30-vs-45 FPS comparison.

The September 15 static investigation used read-only headless Ghidra 12.0.4.
September 20 added live LLVM/LLVM trials on A3950X and further assembly tracing.
No ELF was rewritten for the frame-rate experiments. The prototype and its
measured limits are described below; the static sections retain the original
RE image provenance.

## Native prototype and measured results

Patch: [`60fps_experimental_patch.yml`](../patches/destiny/60fps_experimental_patch.yml).
Instructions: [`patch README`](../patches/destiny/README.md).
Evidence: [`trial summaries and cursor comparison`](../captures/rpcs3/analysis/60fps-20260920/README.md).

| Guest VA | Original | Patched | Purpose |
| --- | --- | --- | --- |
| `0x002bb3e4` | `3c6041ad` | `3c6040a0` | High half of minimum-interval float |
| `0x002bb3f0` | `60697777` | `60690000` | Low half: together 21.6833 ms becomes 5 ms |
| `0x01899a1c` | `01` | `00` | Use elapsed-time accumulation instead of one tick per frame |

The nominal interval remains 33366 us, simulation substep 33333 us, integer
rate 30, scheduling mode 2, and GCM buffer-age threshold 4. This is an empirical
prototype, not proof that 5 ms is optimal or that these are the final minimal
patches. Do not halve the nominal interval: the accumulator also reads it.

Use **PPU/SPU LLVM**, normal clock scale, Vblank Rate 60, **Frame limit Infinite**
and **Second Frame Limit 60**. In the tested RPCS3 build, `Infinite` posts an
additional RSX VBlank event on Display Queue (`sys_rsx.cpp`, package `0x103`);
`Off` does not. With `Off`, the completed-buffer sequence could advance at
60/sec while actual flip requests stayed near 30/sec. Counting that sequence
alone gave a misleading result. Lowering buffer age or doubling VBlank rate
did not fix it and neither is included in the patch. Runtime inspection
confirmed the game uses firmware GCM/LLE, not the HLE GCM implementation.

Headless display choice matters: under Xvfb, the Vulkan present path copied
images through `xcb_put_image` into the X server. An isolated NVIDIA Xorg
server removed that bottleneck. The same uncapped patched title screen rose
from about 34 to 66 FPS. This is a title-screen result, not a gameplay claim.
`tools/rpcs3_headless_xorg.py` reproduces the tested display setup.

The final A/B uses the same A3950X container, custom RPCS3 0.0.42-19737,
RTX 2060 SUPER, GPU-backed Xorg, 720p, server and seeded level-2 Titan.
Core/Video configurations match exactly between each pair. Inputs begin at
2 seconds; screenshots are scheduled every 0.2 seconds and memory telemetry
every 0.01 seconds. All scheduled screenshots were captured. Flip-request
counts are sampled lower bounds, also checked against the on-screen FPS.

| Trial | Stock flip requests/sec | Patched flip requests/sec | Stock ticks/sec | Patched ticks/sec |
| --- | ---: | ---: | ---: | ---: |
| Inventory cursor | 30.26 | 45.49 | 30.06 | 29.86 |
| Tower jump | 20.90 | 19.40 | 20.78 | 29.79 |
| Tower turn | 21.03 | 19.52 | 21.03 | 29.91 |
| Tower walk | 21.28 | 19.02 | 21.28 | 29.91 |

The 0.6-second cursor input reaches approximately the same location at the
same wall time; screenshot pairs show no frame-rate-proportional speedup.
This is visual evidence, not an exact cursor-position measurement or a test
of hover attraction/hold-to-confirm in all menus. The two-second turn changes
yaw by 0.30678 radians stock versus 0.30903 patched (about 0.7% difference).
Jump head-height peaks are 1.39220 versus 1.38637 world units. The patched
jump executes faster in wall time because stock simulation itself slows
with the sub-30 FPS renderer. Walking displacement is 7.45 versus 10.05 units;
the patched route reaches the stairs. These are low-frame-rate diagnostics,
**not** an equal-speed 30-vs-60 gameplay pass.

Further tracing connects camera update `0x00737928` to caller `0x0032fa40`:
`0x0032fb14..0x0032fb24` passes published tick count, actual frame elapsed,
and substep elapsed. It is gated by the first-frame flag at update-record
`+0x29`. This supports a time-aware camera path, but smooth interpolation
on zero-tick render frames still needs an in-world >30 FPS measurement.
Combat, vehicles, weapon cadence, mixed-rate multiplayer, mission timing and
long sessions remain untested. A7950X remained unreachable after repeated
SSH retries; A3950X had only the trial's one live RPCS3, with other entries
being zombies rather than competing emulator workloads.

## Image and evidence

Addresses below are PPU virtual addresses in the analyzed `EBOOT.1.24.elf`:

```text
SHA256 c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8
```

Ghidra's executable metadata matches this local ELF. Both nonempty PT_LOAD
segments have `VA = file offset + 0x10000`. This is an image-specific mapping.
Do not confuse this hash with the different stock/decrypted or local networking
images documented elsewhere, or with RPCS3's PPU patch key.

Small durable extracts:

- [Ghidra bytes and provenance](../captures/ps3/analysis/60fps-re-20260915/evidence.json)
- [Selected PPU instructions](../captures/ps3/analysis/60fps-re-20260915/instructions.txt)

Seventeen Ghidra byte ranges were compared against the ELF. Function names
below are descriptive labels for this report unless an existing symbol is
explicitly quoted. Ghidra often incorrectly marks PPC register-save helpers
and forwarding functions as non-returning; decompilation from the body after
the save helpers and assembly checks were necessary. In particular, do not
trust decompiled `void` return types for floating-point clock accessors.

## Presentation and frame scheduling

`0x006025f8` initializes the GCM presentation path. At `0x00602718` it passes
**1** to `cellGcmSetFlipMode` (`0x00602724`). In the inspected RPCS3 source,
1 is `CELL_GCM_DISPLAY_HSYNC`, not VSYNC. Changing this call from VSYNC to
HSYNC would therefore not unlock this build: it already requests HSYNC.

The same initializer registers:

| Role | Code | OPD |
| --- | --- | --- |
| VBlank callback | `0x006014f8` | `0x0185fdb8` |
| Flip callback | `0x006018e4` | `0x0185fdc0` |

The VBlank callback has three modes selected by `u32[0x0189b330]`, initially
2. Mode 2 queues completed buffers, reads timebase timestamps and frame
records, and eventually calls `cellGcmSetFlipImmediate`. The flip callback
releases buffer labels and updates the presentation state. These are real
producer/consumer synchronization paths, not disposable sleeps.

`u32[0x0189b350]` initially equals 4. It is compared against a buffer's age
expressed in approximately VBlank periods, with a separate bounded deferral
counter. The period uses `0x00106428` (returns 79800) times `1001/60` timebase
ticks. **The 4 is an age threshold, not evidence of a 15 FPS divisor.** Preserve
buffer ownership and timestamp accounting when experimenting here.

The more useful first patch surface is the central scheduler:

| Function | Finding |
| --- | --- |
| `0x002bb3a8` | Constructs initial timing configuration; `li r3,30` at `0x002bb3b8` feeds more than one field. |
| `0x002bbfa8` | Copies configuration to the allocation pointed to by `0x01ab675c`; converts millisecond fields to integer microseconds. |
| `0x002bc3f0` | Scheduler body at `0x002bc400`: reads system microseconds, computes the next start, checks job completion, and schedules work. |
| `0x002bb684` | Creates the next fiber frame-time record and the simulation/render job dependencies. |
| `0x002bcd54` | Receives presentation feedback and records system time at `0x01ab6770`. |

The scheduler's initial configuration, reconstructed from the constructor
instructions and copy function, includes:

| Runtime offset in `*0x01ab675c` | Initial meaning/value |
| --- | --- |
| `+0x00` | Scheduling mode 2 |
| `+0x08` | Nominal frame interval, `1001/30` ms, converted to microseconds |
| `+0x10` | 15 ms periodic maintenance interval |
| `+0x18` | Phase/window value: -13 ms adjusted by the VBlank period |
| `+0x20` | Phase/window value: -9 ms adjusted by the VBlank period |
| `+0x28` | Approximately 16.6833 ms VBlank period |
| `+0x30` | Approximately 21.6833 ms minimum scheduling interval |
| `+0x38` | Integer 30, copied from the same constructor register |
| `+0x40` | `1000/30` ms substep interval |

Mode 2 uses the minimum interval and VBlank-relative windows to choose a
deadline. Other modes use the nominal interval. This explains why replacing
one `30` or disabling an emulator frame limiter cannot be assumed to produce
correct 60 FPS: several independently consumed fields remain.

The exact minimal set of pacing changes requires a later measurement. Static
analysis identifies candidates; it does not prove which gate dominates a
particular live scene.

## Game ticks and the dangerous override

Game-time globals are allocated by `0x002baa64`, reached through the pointer
at `0x01ab6710`. Initialization at `0x002bab60` reads the activity/game
configuration returned by `0x0071a338` (`*0x01b28860 + 8`):

```text
game_time +0x04: integer ticks/second
game_time +0x08: float seconds/tick = 1 / ticks_per_second
game_time +0x0c: integer tick counter
```

`0x002b9e0c` returns seconds/tick; `0x002ba4e0` returns ticks/second.
The helpers at `0x002ba558`, `0x002ba570`, and `0x002ba598` convert seconds
to ticks; `0x002b9d80` converts tick units to seconds. There are many consumers
throughout gameplay. This is a strong reason to preserve the established
simulation rate for the first experiment.

`0x002b9f20` computes elapsed simulation time and tick counts. Its body has an
accumulator, fractional carry, pause/time-scale handling, and catch-up limits.
However, the branch beginning at `0x002ba338` checks byte `0x01899a1c`, which
is **1 in this image**. At approximately unit time scale, while not paused,
any positive incoming frame delta causes this output pair to become:

```text
game elapsed = game_time.seconds_per_tick
game tick count = 1
```

It overrides the accumulator result for that pair. A second diagnostic flag,
`0x01ab6718`, can force the other output pair to a single nominal step.
The two pairs must not be conflated.

`0x002ba690` calls this calculator at `0x002ba8b8` with elapsed frame seconds.
The following instructions consume the first pair, store elapsed simulation
microseconds and remaining ticks, and publish a double-buffered update record
at `0x01aba380`, stride `0x38`, selected by `0x01aba3f0`.

Consequently, increasing that frame path from 30 to 60 while preserving a
1/30-second game tick would advance about two seconds of game time per real
second. This is a conditional consequence of the traced code, not an observed
60 FPS trial.

There is an additional coupling: the accumulator gets its conversion rate
from `0x002bb650`, which returns `1e6 / timing_config.nominal_frame_us`.
Its companion `0x002bb618` returns that interval in seconds. Thus changing
the scheduler's nominal interval also changes the accumulator's tick budget.
Disabling the override and halving that interval does **not** by itself
preserve the original game tick rate.

## Physics and camera

The `physics_update` worker is created at `0x0025d654`; its entry is
`0x0025d81c`, which waits for a semaphore and invokes `0x001b20d0`.
In that update:

```text
0x001b2144: call 0x0012e2fc
0x001b2148..0x001b214c: set integer arguments; preserve f1
0x001b2150: call 0x0004f624
```

`0x0012e2fc` calls activity-client interface slot `+0x28`. The known concrete
interface uses vtable `0x013e7cf0`, whose slot points through OPD `0x01853de8`
to `0x002fb464`. That forwards to **`0x002b9e0c`, the seconds-per-tick getter**.
The resulting float is carried into the Havok update dispatch at `0x0004f624`.
This establishes an explicit game-timestep input to physics. It does not prove
that every constraint, character controller, vehicle, cloth/SPU job or collision
substep is safe at a different tick rate. Preserving physics tick frequency is
the lower-risk initial design.

The known look-state pointer is `0x01b294c4`; each player occupies `0x1a0`
bytes, with yaw/pitch at `+0x38/+0x3c`.

`0x0072c868` (body `0x0072c878`) reads those angles and:

- divides input angular deltas by a timestep, guarding tiny denominators;
- limits angular-velocity changes using acceleration multiplied by timestep;
- multiplies the resulting velocities by timestep before calling
  `0x0072ba30` to apply the angular movement;
- computes wrapped angular deltas afterward.

`0x00731310` also uses seconds/tick for an input scaling/fade timer, while
`0x0072f3f8` and `0x0072e6c8` receive timing arguments and perform timer/smoothing
work. The camera path is therefore substantially time-aware. Its complete
sampling frequency, recoil/aim-assist paths and render interpolation are not
certified by this trace. In particular, two rendered frames of the same camera
pose would not demonstrate a useful 60 FPS improvement.

## UI: partial result, not a cursor guarantee

`0x0074596c` implements stick-to-direction repeat handling. It compares a
supplied timestamp against stored timestamps, using thresholds 325, 500 and
100, rather than counting UI update calls. It also has an analog threshold of
15000. This supports time-based repeat behavior; timestamp units should be
confirmed from the caller before calling those numbers milliseconds.

Controller globals are initialized at `0x0074515c`, and per-controller state
is returned by `0x00740c24` (`0x01b2c7f8 + index*0x5d0`). These are useful
starting points for the next trace.

**The freely moving circular inventory/Director cursor was not positively
identified.** Direction-repeat handling is not the cursor position integrator.
Cursor speed, acceleration, friction, hover attraction and hold-to-confirm
timing therefore remain explicit acceptance criteria, not established-safe
subsystems. This also applies to package-driven UI animation code that may
consume a different clock.

## Native RPCS3 patch design and remaining validation

The inspected custom RPCS3 source is based on commit
`8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`. Its native patch engine supports
format version 1.2, `byte`, `be32`, `bef32`, `alloc`, `calloc`, `jump`, and
`jumpl` operations. See `Utilities/bin_patch.h` and `Utilities/bin_patch.cpp`
in the local source. These are sufficient to express static data changes and
PPU instruction hooks/trampolines without an emulator modification. There is
no need to ship a permanently modified ELF for this approach.

The prospective mod must select the exact executable's **RPCS3 PPU hash**, and
use separate matching entries for supported retail and local bootstrap images.
The ELF SHA256 above is provenance, not the YAML PPU key. Heap timing globals
are recreated at initialization; patch their constructors or readers rather
than depending on a one-off write to an allocated object.

The preferred first experiment is **60 Hz presentation with the existing
simulation rate**:

1. Adjust the scheduler's presentation deadline/window controls while retaining
   RSX label/fence ownership and a normal emulated wall clock/VBlank cadence.
2. Bypass the one-tick-per-frame override and keep the accumulator tied to the
   game tick rate, including nominal-step and substep consistency.
3. Confirm the published zero-tick/multi-tick records actually gate physics and
   game logic correctly. Verify that rendering/camera interpolation can consume
   the intervening frames smoothly.
4. Trace and measure the free cursor; apply a localized delta-time correction
   only if that path needs it.

If the render pipeline cannot interpolate between 30 Hz ticks, a 60 Hz
simulation is a separate, larger project. It would require auditing tick-based
timers, Havok/SPU work, weapons, network replication and mixed-rate peers, not
just changing the reciprocal timestep.

A future trial should compare equal wall-clock input sequences at 30 FPS,
60 FPS and an intentionally slower/uneven rate: movement distance, jump arc,
turn angle, cursor travel/settling, menu repeat/hold duration, weapon cadence,
recoil, animation duration and mission timers. Count unique presented frames
and physics/game ticks separately. Then test combat, deaths, zone transitions
and a shared Tower with an unmodified 30 FPS peer. The complete validation
matrix remains outstanding; the limited September 20 trials are described above.
