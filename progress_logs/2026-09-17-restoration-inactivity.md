# Restoration M inactivity audit

The owner reported the retail “STILL THERE?” inactivity return to Orbit while
the navigation agent was still walking and turning. Read-only journal and
static inspection found a matching client input-watchdog explanation. No
emulator control, live memory access, client patch, or server mutation was used.

Available M journals show the last digital action as Select, released at
2026-09-18T05:15:14.333393Z. M-drive2 subsequently contains only `face` and
`stick` actions; its last motion ends at05:29:57.109468Z. The first Orbit-related
main request is05:30:14.331Z,899.997607 seconds after the button release and
17.221532 seconds after the last motion. Activity streams close at
05:30:14.562Z and05:30:14.564Z. This closely matches a15-minute button-side
inactivity interval despite recent stick activity.

Small normalized source evidence:
`progress_logs/mission-input-20260917-evidence/restoration-m-inactivity.json`.
The source journals are the owner's M-drive1/M-drive2 input records and M server
log; these are observations of saved automation inputs, not a complete capture
of every possible OS input. No actual watchdog fields were sampled during M.

## Concrete native path

Existing error catalog entry `0x012` is controller predicate1's gameplay
stage36 inactivity path. `35eb34..35ec44` checks controller-stage elapsed and
selected-platform-user elapsed. The latter is returned by `8b373c`: read the
selected user's timestamp at `01b6b178 + user*0x140` and subtract it from the
local/system clock (`01a1d678` when its ready byte is set, otherwise`106618`).
It does not read the mission's S05 sequence or family12 player statistics.

The concrete input updater at`8b37b8` keeps two timestamps:

- `8b3918..8b3960` compares normalized digital input state and updates
  `01b6b160 + user*0x140` when it changes.
- `8b3990..8b3ab4` categorizes the two analog-stick pairs with dead-zone/
  hysteresis thresholds; `8b3ab8..8b3b00` updates
  `01b6b170 + user*0x140` when those categories change.
- `8b3b04..8b3b24` chooses the **minimum** of the two timestamps in controller
  stage36. Other stages choose the maximum at`8b3b28..8b3b38`.
  `8b3b3c..8b3b50` keeps the combined timestamp monotonic and stores it at
  `01b6b178 + user*0x140`.

Thus stick-only navigation does not continually refresh the gameplay watchdog
if digital state remains unchanged. The minimum is explicit unsigned compare
and selection in the binary, not an inference from the failure alone. The
selected-user index comes from `*( *(01897c48) + 33c )` (`130604`). Thresholds
come from `*(01a1d2e4)+30e0` (`126e64`): stage minimum at+7c, user thresholds
at+94/+98/+9c chosen by player substate. Their actual M values were not read;
900 seconds is the journal-supported elapsed interval.

The bounded response is to use normal, purposeful button actions during active
navigation, such as checking NavMode, alongside walking. Neither suppressing
the client watchdog nor inventing server activity updates is justified by this
evidence. Pausing might affect elapsed time, but it is unnecessary to explain
this result and no pause-specific fault is established.

Static provenance: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The owner journals report UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`; that run's client provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
