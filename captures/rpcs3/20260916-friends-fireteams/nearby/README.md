# Roster → Game → Join Fireteam

Two independent Tower occupants on a3950x, using the custom headless RPCS3
build and `tools/rpcs3ctl.py`. RPCN friendship was removed before the test.
The host enabled Public privacy through the native roster menu while the guest
kept player details open. `privacy-before.png` and `02` show the button changing
from disabled to enabled without reopening that menu.

- `01` shows one guest fireteam member, an empty Friends column, and the other
  player selected in Game.
- `02` shows the enabled Join Fireteam action for that player.
- `03` and `04` show the resulting two-member fireteam on both clients.
- `05`/`06` show the host observing guest controller movement; `07` shows the
  guest rendering the host with a green teammate nameplate. `08` shows the host
  after moving toward the guest; `09`/`10` show responsive gameplay after
  reopening and closing the roster more than three minutes after joining.
- `controller.jsonl` contains the corresponding timed controller actions.
- `trace-summary.json` preserves join-target lookup, reservation release, the
  new activity admission and fresh Plaza reports. It excludes peer credentials.

The final trial retained fresh guest activity traffic for 225.54 seconds after
rejoining, with no leave request or disconnect, and responsive controller
movement after closing the roster. The host remained in its original world.

An earlier trial formed the fireteam but later froze in the guest roster after
144.77 seconds; `first-run-summary.json` records that separate run. Its cause is
not established. The final trial did not reproduce it. See the progress log
for the investigation and the reservation cleanup found during that retry.

No memory writes or gameplay/roster patches were used in this clean trial.
The certificate/manifest compatibility binary's provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Current explanation: `notes/friends-and-fireteams.md`.
Run history: `progress_logs/2026-09-16-nearby-fireteam-join.md`.

`cleanup-summary.json` additionally records the host releasing the guest's final
reservation after the guest emulator was stopped, while continuing its own
activity traffic without leaving. This is separate from the live formation test.
