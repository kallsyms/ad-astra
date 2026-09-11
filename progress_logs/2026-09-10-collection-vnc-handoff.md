# September 10, 2026: manual collection exploration over VNC

The user supplied a Spinmetal appearance reference and chose to explore manually
via VNC. The earlier route's "silver grass" description was too vague; updated
it to describe the upright, branching metallic plant with curled silver leaves.
The linked reference was downloaded only under the ignored run directory and
viewed; a run-specific Luna route can attach that local image if needed later.

Run C: `.d1/runlogs/collection-handoff-c/`, same baseline custom RPCS3 and
Restoration activity as the previous collection runs. Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
DB cloned from run B; Essential Elements explicitly re-seeded with action add.
Deterministic setup reached orbit and Restoration. The prior timed Director
sequence needed a 0.10-second downward nudge before selecting the mission.
The character arrived at `[47.222626, -738.731384, 10.271240]`, camera mode 4.
A short ordinary X11 keyboard W input moved it, confirming physical keyboard
input works after clearing the remote pad override.

Installed x11vnc inside the owned container `d1-bubble-20260910b` and attached
it to Xvfb :99, binding ONLY 127.0.0.1:5999 on a7950x (container uses host
networking). It has no VNC password and is reached through authenticated SSH:

```sh
ssh -N -L 15999:127.0.0.1:5999 a7950x
```

Connect a viewer to 127.0.0.1:15999 on the computer running that command. The
agent machine also has a local tunnel, but the user is on another computer.
RFB 3.8 negotiation was checked. Default RPCS3 keyboard mappings are WASD,
Delete/PageDown for horizontal look, Home/End for vertical look, X jump,
F sprint, Z interact. No Luna controller ran during the manual handoff.

The user subsequently confirmed enemies on the map, reported dying, and crossed
a load zone accidentally. On reset request the screenshot showed LOADING while
PINE was still running and both activity sockets continued traffic. No new
insertion-reference transition was decoded beyond 56; these references are not
physical bubble numbers. Preserved compact incident evidence and final pose in
`captures/rpcs3/analysis/20260910-collection/manual-exploration-incidents.json`
and the loading screenshot beside it (`manual-load-zone.png`). Full trace
remains under run C. New event groups include [2204,583], [1432],
[606,1484,1662,2184], and [469,2952,174]. Their individual meanings and exact
relation to the reported death are not established. All incident envelopes
parsed without errors. Do not label an ID "death" from co-occurrence alone.

Stopped owned emulator PID 113639 and local server PID 93326, preserving run C.
Created run D (`.d1/runlogs/collection-handoff-d/`) from a SQLite backup of C
for the requested reset. VNC stays on the same display/port so the user's
connection can survive the restart. This run is intentionally left active for
manual exploration, per the user's handoff request.

Reset completed: run D is back at the original Steppes spawn
`[47.222626, -738.731384, 10.271240]`, camera mode 4, Restoration selector
verified, fresh activity traffic and insertion reference 56. Current owned
processes: remote emulator PID 115453, local server PID 93635. Remote pad
state cleared and game window focused for VNC input. Local handoff screenshot
and pose are under run D. Server, emulator and VNC are deliberately running
for the user; no automated game driver is controlling the character.

## Second requested reset after emulator crash

The user reported RPCS3 crashing during run D. Inspection found the game process
paused and a child fatal-error dialog. The log identifies **Emu State Load
Thread** and `compressed_zstd_serialization_file_handler::handle_file_op()` at
`serialization_ext.cpp:942`, with `Verification failed (object: 0x0)` and
`errno=22`. It does not establish what initiated the state load or a server
cause. Saved full local crash tails and screenshot under run D before stopping
owned game PID 115453, its error-dialog child 116593, and server PID 93635.
No save-state restore was attempted by the agent.

Started run E (`.d1/runlogs/collection-handoff-e/`) from a SQLite backup of D,
using normal baseline game boot and the same custom emulator and VNC display.
Compact fatal-error provenance is tracked at
`captures/rpcs3/analysis/20260910-collection/manual-state-load-crash.txt`.
Run E reached the original Steppes spawn with camera mode 4 and fresh activity
traffic. The game view was checked, remote-pad input cleared and the window
focused. Active owned processes for the user's continued VNC session: emulator
PID 116677, server PID 94019. No automated movement controller remains active.
