# Closed evidence and fresh server traces

The point-in-time read-only audit is [trial-launch-preflight-audit.json](trial-launch-preflight-audit.json). Existing launchers use `set -euo pipefail`, but four did not refuse an existing trace directory. Environment's Guardian-003 launcher already has an existence refusal. No active launcher, controller or run was changed by this audit. Each owner received the following pattern for the next stopped boundary.

First stop the owned server and retain the closed original trace, screenshots, request/receipt files and DB backup under immutable case-specific paths. Verify their expected original hashes before making a snapshot. A renamed directory alone is not a verified snapshot. Never reuse a source path that an accepted result still references.

Perform all preparation and startup in the same fail-closed shell script. Bind the exact intended DB and a new run label. For an existing disposable DB copy, use this small pattern before the existing server command:

```bash
set -euo pipefail
DB_PATH=/run/server/server-next-owned-run.sqlite
TRACE_DIR=/run/evidence/next-owned-run/server/traces-run-001
test -f "$DB_PATH"
test ! -L "$DB_PATH"
mkdir -p -- "$(dirname -- "$TRACE_DIR")"
mkdir -- "$TRACE_DIR"
# Existing server command: pass exactly -db "$DB_PATH" -trace-dir "$TRACE_DIR".
```

The last `mkdir` atomically claims the new directory and fails if it already exists. Keep it immediately before the existing `exec`; do not use `mkdir -p` for that final component or suppress failure. A failed copy, cross-filesystem move, address setup or directory claim must terminate the script before server execution. If preparation succeeds but startup fails, preserve the claimed directory and choose another run label rather than making retry erase evidence. Confirm the selected launcher hash and actual DB/trace bindings in the startup receipt; a stale launcher can still be syntactically valid.

This is a startup evidence guard, not a gameplay or semantic verification result. The ordinary server may write within its newly claimed directory. Accepted originals are retained separately and are not the active write target.

The NAS export exposes daily read-only ZFS snapshots. The latest available snapshot at this audit was `auto-2026-10-26_00-00`; the lost Guardian-002 trace was absent there. No usable snapshot recovery was found, and missing wire evidence remains unavailable.

## Reused client display and import preflight, 2026-10-27

A stopped client container can retain `/tmp/.X99-lock` and
`/tmp/.X11-unix/X99` after its Xvfb process exits. Actors and equipment both
correctly refused RPCS3 startup at this boundary. Container liveness, a retained
socket path or a successful background-shell launch does not qualify the display.

Before the existing owned `start-game.sh`, use the lane's existing
`prepare-client.sh`/display preparation route and record these actual checks:

1. Resolve the exact client namespace and display from its lease. Inspect the
   lock's claimed PID, the real Xvfb command line and ownership of the filesystem
   or abstract X99 listener. An absent PID alone is insufficient to remove a
   socket that another live process owns.
2. With the owned game stopped, the owner may archive only the two exact X99
   nodes after proving no matching display process/listener remains. Actors
   retained both under `.stale-crota-shield001` suffixes. Keep the first refusal
   and repair receipt; preserve unrelated displays and processes.
3. Start the display/window-manager commands already configured by that lane.
   Check the actual Xvfb PID, socket owner, `xdpyinfo` geometry and running window
   manager. Check required executables before launching them: equipment's first
   partial repair discovered a missing `matchbox-window-manager` only after Xvfb
   started. The owner installed that configured dependency in its own container
   and retained the failed attempt; no gameplay cause was inferred.
4. Verify imports with the exact interpreter, module paths and environment that
   the planned helpers will use, before RPCS3 starts. Equipment's existing
   preparation repaired Pillow; `/usr/bin/python3` then loaded it from the owned
   image's system packages. Its qualified case command was:

   ```sh
   docker exec -e DISPLAY=:99 -e XDG_CONFIG_HOME=/run/client \
     -e PYTHONPATH=/run/tools:/run/evidence "$TRIAL_CLIENT" \
     python3 -c 'import PIL,yaml,read_owned_stat_source,rpcs3ctl; print(PIL.__file__)'
   ```

   `TRIAL_CLIENT` must be the exact leased client. `read_owned_stat_source` is
   this equipment case's reader, not a dependency for other lanes; check each
   trial's actual helper imports. Then use the normal `rpcs3ctl.py`
   `discover`/`status` checks and the existing qualified game launcher.

Actor refusal originals are retained on NAS at
`actors/trial-001/probe/b8-crota-shield001/{display-refusal.json,failed-display-startup.stdout}`.
Equipment's owned case is
`equipment/evidence/cases/eq-world-stat-source-001/{display-recovery-planned.json,display-recovery-receipt.json,stale-X99-lock.original,window-manager-deps.log}`
under its native lane root. The final equipment receipt checks the Xvfb PID's
open socket inode and the configured window manager; it explicitly preserves the
first partial repair's missing final journal. These are startup qualifications,
not gameplay or semantic results. Infrastructure documented the route without
changing a serving binary, launcher, client or shared process.

## Copied account identity preflight, 2026-10-27

When an explicit local account binding is used, the frozen server sets the
session's online name from that account's `DisplayName`. Its ordinary identity
lookup returns the account key only for a matching requested online name. A
copied donor account can therefore send a correct selected-character P4 while
returning a zero identity key to the owned client's different RPCN name.

Before qualifying a copied fixture, compare the bound account name with the
actual authenticated/requested owned identity. Preserve donor provenance and
make any approved fixture correction on a disposable copy with an exact cell
diff. Then require a nonzero self-lookup key, the expected P0/P2 subscriptions and
received full resources, and the native Orbit display. P4's level/Light values
alone do not qualify the downstream display or activity-selection route.

The actor build8 differential found selected P4 already carried 40/300 while
identity lookup returned zero and the later subscriptions were absent. The
name-binding branches match the frozen source; no projection-code or binary
defect was established. The same-binary, single-cell fixture correction is a
separate qualification attempt, not a semantic result.

## Planned activity availability preflight, 2026-10-27

Qualify the actual Director card and ordinary admission route for the planned
activity before treating an item, level or native HUD check as a usable combat
fixture. Equipment's held Titan level 20/Light 1 fixture qualified its item and
display but still had a gray Lair card. That prevented the planned real-hit
calibration; it did not establish a weapon-stat effect or a server defect.

If an approved setup prerequisite is needed, prepare it on a fresh disposable
baseline through the existing source-qualified helper. Retain the exact DB and
history delta, disclose it before A, hold it across A/B/A2, and recheck the full
native World projection. Do not infer earned mission progress from that setup.
Runtime input and recovery remain with the lane's controller owner.

## Case-derived launcher paths, 2026-10-27

Before title input, compare the complete selected launcher and the actual owned
process with the new case contract. Checking only the server binary and source
hash misses stale paths. Phase002 preparation caught a leftover audio001 path
before login; the owner corrected it with zero BAP or field writes.

Check the DB, trace and probe/request paths; `XDG_CONFIG_HOME` and runtime log;
Pulse socket, runtime directory and any audio capture output; and stdout/stderr
destinations for both client and server. Explicitly distinguish intentionally
shared baseline/profile paths from case-specific outputs. Claim fresh trace,
capture and journal directories before startup, and refuse an unintended old
case path rather than silently reusing it.

After startup, verify the actual process executable, arguments, the relevant
whitelisted path environment variables, and stdout/stderr file descriptors in
the owned namespace. Retain those path-only checks without dumping credentials
or the full environment. Resolve any mismatch before title input through the
owner's existing launcher repair route. This check adds no controller ownership
and does not qualify a semantic effect.

Equipment A003 also caught a root-owned private request directory before
publication. The actual host execution UID must be able to create a temporary
request file and atomically replace the destination there; readable files and
an existing path are insufficient. Check that operation in the owned directory
before a request. If it refuses, preserve the refusal and establish that no
journal entry or publication occurred before an authorized retry. An uncertain
write must not be retried.
