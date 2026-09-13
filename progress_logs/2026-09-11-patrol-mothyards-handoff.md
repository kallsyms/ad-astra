# 2026-09-11: native Patrol Mothyards handoff integration

The user's VNC walk in run V reached Mothyards but remained at Loading.
The client continued keepalives: this was not an emulator crash. Native
Patrol's handler stopped at initial Steppes admission and never called the
shared Mothyards handoff used by Restoration. Its activity admission also
explicitly rejected a third host. The successful earlier Mothyards tests
therefore did not cover native Patrol.

Durable client authority evidence:
`captures/rpcs3/analysis/20260911-collection/patrol-mothyards-stall.json`.
Both live streams requested ordinal/index 48, hash a9276ae3, then reported
state 3 and state 4. No preparation response or third host followed. The
stuck camera was (-185.080765,-723.165894,-2.407875). Screenshots and full
traces are local under `.d1/runlogs/patrol-handoff-v`.

The implementation routes Patrol requests through the same Mothyards
preparation, continuation and ownership-transfer helpers, using Patrol's
own completed initial phases as prerequisites. The existing response sender
was extracted from Restoration so descriptor preservation, revision mapping,
peer/token projection and response ordering remain shared. Third-host admission
still requires a sent preparation and matching request; later Patrol hosts
remain unsupported. The third host receives the Mothyards locator.

Added a regression for both Patrol readiness gates, rejection before
preparation, admission after preparation, the host locator, and rejection of a
fourth host. Focused Patrol/Mothyards/Restoration tests and `go test -p 1 ./...`
passed. The initial build failed for disk space; old reproducible pip cache
files freed approximately 1 GB, and the retry passed. User data and captures
were preserved.

Run W (`.d1/runlogs/patrol-mothyards-w`) uses a SQLite backup of V and
`.d1/bin/d1-v2-patrol-mothyards`. V's owned emulator 244998 and server 51016
were stopped. W's emulator is 246068 in a7950x/d1-bubble-20260910b, using the
same /run/bin/rpcs3 on Xvfb :99 with the existing Qt plugin environment and
64 MB stack limit. No game/emulator patches changed. Provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

`tools/input_examples/routes/cosmodrome_patrol_mothyards_entry.json` is a
native-selector variant of the measured two-hop Restoration route, including
a 30-second destination dwell. Format validation passed. Runtime validation
is recorded below when complete; this route makes no collection assertion.

## W outcome

The complete two-hop native Patrol route passed in 46.721 seconds, including
30 seconds at the Mothyards aircraft field. Camera mode remained 4. All nine
wire checks passed: three destination references, live entity claim and purge,
three destination scenes and monotonic sensor sequences. Screenshot inspection
shows the aircraft wreck field and playable HUD with no central Loading overlay.
This verifies the first forward entry only, not return travel or resource awards.

Durable evidence under `captures/rpcs3/analysis/20260911-collection/`:
`patrol-mothyards-handoff-verification.json`,
`patrol-mothyards-route-verification.json`, and `patrol-mothyards-destination.png`.
Cleared overrides and focused the game window for VNC. Owned server 51655 and
emulator 246068 remain running at the user's request. No automated driver is
active. Existing VNC tunnel/password configuration is unchanged.


## X reset after user-reported Baboon

The user reported moving too far back and receiving Baboon, then requested
another reset. Preserved W's traces and save, stopped only its owned emulator
246068/server 51655, and created X (`.d1/runlogs/patrol-mothyards-x`) from a
SQLite backup. Same server binary, client, config and patch provenance; no
implementation changes. Emulator PID 247629. Reusing deterministic menu
inputs and the native Patrol two-hop route for the VNC handoff. The prior
successful first entry remains distinct from unsupported return travel;
this reset does not claim to fix the reported Baboon.

X completed the native two-hop route in 46.714 seconds, including the 30-second
destination dwell. All nine handoff checks passed again. The final screenshot
shows the aircraft wreck field with no Loading overlay. Cleared remote pad
overrides and focused game window 2097159. Server 52071 and emulator 247629
are deliberately left running for VNC; no automated driver remains active.
Detailed evidence remains under the X run directory. No implementation change
or additional return-travel claim was made in this reset.
