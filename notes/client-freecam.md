# Client Freecam Static RE

This note records the current static understanding of the camera/director
system in the PS3 v1.24 client. Addresses are virtual addresses in
`EBOOT.1.24.elf` with SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.

## Current Result

The release client still contains a complete flying-camera implementation.
Camera mode `2` is `flying`, and the runtime camera-mode setter has a normal
constructor branch for it. The class update reads local input, maintains its
own position/orientation state, and emits the observer command used to render
the view. It is therefore the strongest retail freecam route; no network
packet is required.

The live patch helper is `tools/d1_freecam_poke.py`. It is intentionally marked
experimental until an isolated RPCS3 run verifies the controls and scene
transitions:

```sh
python3 tools/d1_freecam_poke.py status
python3 tools/d1_freecam_poke.py apply
python3 tools/d1_freecam_poke.py restore
```

`apply` redirects the retail runtime camera-constructor dispatch table to its
existing flying-camera branch. `restore` writes the exact original table back.
Restarting RPCS3 also discards every live poke.

Do not apply this during a run owned by another experiment. Start from a
controllable in-world scene, keep a terminal ready for `restore`, and capture a
screenshot before and after the write. The table is consulted on a camera-mode
transition, so provoke one normal transition after `apply`; the helper does not
call an arbitrary PPC function or claim that the camera changes immediately.

## Camera Mode And Class Evidence

The client retains this consecutive camera-mode vocabulary around
`0x01332924`:

| Mode | Name |
| ---: | --- |
| `0` | `following` |
| `1` | `orbiting` |
| `2` | `flying` |
| `3` | `first person` |
| `4` | `dead` |
| `5` | `killer` |
| `6` | `static` |
| `7` | `scripted` |
| `8` | `cinematic` |
| `9` | `authored` |
| `10` | `respawning` |
| `11` | `animated trick` |
| `12` | `tracked target` |
| `13` | `target aligned` |
| `14` | `game interface` |
| `15` | `linked flying` |
| `16` | `demo` |

The `flying` ordinal also agrees with the inherited Blam camera enum recovered
in newer open-source engine reconstructions; this was useful as a search
heuristic, but the retail PPC evidence below is independently sufficient.

The flying-camera vtable is `0x013eea28`. Its first two virtuals return `2`
and `3`, matching camera type `flying` and its perspective. Important entries
include:

| Slot | Code | Static behavior |
| ---: | ---: | --- |
| `0` | `0x00025ad8` | return camera type `2` |
| `1` | `0x0007fce0` | return perspective `3` |
| `2` | `0x00700378` | update input/state and produce observer command |
| `3` | `0x0073cdfc` | get target |
| `4` | `0x0073ce3c` | set target |
| `5` | `0x007013b8` | position/target-dependent update |
| `6` | `0x0073ceac` | forward/orientation update |
| `7` | `0x00e90d80` | copy a vector to object `+0x40` |
| `8` | `0x00e90dac` | copy object `+0x40` to an output vector |
| `9` | `0x00e90dbc` | return/copy orientation at object `+0x50` |
| `10` | `0x00082034` | store a float at object `+0x58` |
| `11` | `0x00e90de0` | toggle flags word `+0x68` bit `0x08` |
| `12` | `0x00e90e0c` | toggle flags word `+0x68` bit `0x10` |

The player-aware flying-camera constructor is `0x00700270`. It:

1. initializes the common camera target fields through `0x0073cd5c`;
2. installs vtable `0x013eea28`;
3. resolves the director's player index;
4. initializes position at `+0x40` and orientation at `+0x50` from the player;
5. initializes the remaining movement state and writes flags `0x1c` at
   `+0x68`.

The large update at `0x00700378` reads controller/player state, updates the
camera's position and angles, and writes position, forward/up, FOV, and flags
to an observer-command output. This differentiates it from a passive cinematic
camera or an unused name table.

## Director Switch Path

The internal camera-mode setter is `0x006fc678`. Its relevant inputs are the
director object in `r3`, desired camera mode in `r4`, transition/update state,
and a force boolean in `r6`. Wrappers at `0x006fcce0` and `0x006fcd04` call it
with force true and false respectively.

The director embeds its active camera object at `director + 0x10`. The setter
compares that object's virtual camera type to the requested mode, then indexes
the 18-entry dispatch table at `0x0132a020`. Entry `2` branches to
`0x006fc7f8`, which calls the player-aware flying-camera constructor on the
embedded camera.

The director-system global pointer is at `0x01b27fe8`. For the current local
director, the active camera is therefore:

```text
director = read32(0x01b27fe8)
camera   = director + 0x10
```

The cached requested mode is at `director + 0x3d8`. Read-only live inspection
confirmed that it matched the active camera type. The initial factory and the
mode setter are the only relevant readers found in the camera subsystem, so
writing this cache is not treated as a proven activation trigger.

The exact original dispatch entries for modes `0..17` are:

```text
006fc6f4 006fc77c 006fc7f8 006fc814 006fc83c 006fc8c0
006fc8dc 006fc980 006fcbf0 006fc99c 006fc9b0 006fc9cc
006fca48 006fcac0 006fcb38 006fcbb0 006fcbc4 006fcbd8
```

`tools/d1_freecam_poke.py` validates every word against this baseline before
writing. It redirects every entry to `0x006fc7f8`, rather than changing code or
trying to hand-initialize the camera object. On the next ordinary camera-mode
transition, that lets the retail constructor seed the camera from the current
player and keeps later camera-mode requests in flying mode. Redirecting all
modes may interfere with menus or cinematics; that is why the helper has a
verified restore path and remains experimental.

## Eliminated And Secondary Leads

The generated-schema event `player_set_camera_target` is not a rendered-camera
ownership switch. Its setter at `0x00135388` stores a 16-byte target vector at
player `+0x180` and a valid byte at `+0x1a0`. Consumer `0x00134ca8` uses it to
derive a normalized player look/aim target when there is no object target. It
could support a forced look-at experiment, but it is not freecam.

The first-person nondeterministic state initialized at `0x0049b740` contains
four vectors plus a valid flag and is updated from `0x002fded0`. Its observed
consumers fit first-person/viewmodel pose state, not director selection.

Public Blam-Network alpha work exposes Investment message NID `1205`, FNV-1
hash `0x3b43ce9d`, named `cheat_character_set_debug_state`. The retail ELF has
neither that hash nor the recovered name, and the alpha repository has no
message schema or handler tying it to a camera. Treat it as an unrelated or
unproven debug-state lead, not as the retail freecam mechanism.

## Remaining Runtime Work

An isolated RPCS3 run still needs to establish:

- whether PINE can write the read-only dispatch page in the current custom
  build;
- which controller axes/buttons the retail flying update consumes;
- which normal transition is the safest way to invoke the setter after the
  table rewrite;
- which UI/cinematic transitions need narrower per-mode redirection instead
  of redirecting all 18 modes.

Static identification of the class, constructor, update routine, director
storage, and dispatch route is high confidence. Successful interactive
freecam behavior from the live helper is not yet claimed.
