# Fresh character creation, 2026-09-14

Headless custom RPCS3 on a3950x, signed local RPCN authentication, isolated SQLite
DB with `-seed none`. No gameplay memory writes or packet injection were used.
The ELF provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The successful run created the second character in `character.json` entirely
through the game UI. `customization.png` is immediately before Finish;
`cosmodrome-cinematic.png` shows Ghost's opening scene; `playable-intro.png`
shows the first-person player and wall objective. `movement.json` records an
ordinary two-second forward input and read-only actor/camera observations.

`appearance-wire.json` records exact equality of the complete 234-bit appearance
between the live create request, persisted DB profile, selected inventory and
world character resource. Frame numbers refer to the isolated final run trace.
Only these non-secret decoded fields are retained; authentication frames and
complete local traces are deliberately excluded. `transitions.log` records the
live cinematic, admission, spawn and first objective events for the new ID.

This verifies entry into A Guardian Rises, not completion of the mission or the
existing first-gun grant for arbitrary newly created accounts. The latter still
has a capture-specific weapon ID and needs separate generalization.

The normal selector's 3D preview remains incomplete: its visual-summary
initialization is separate from the persisted face data. Frame698 in the wire
check is a cold-client roster reload with identical customization. A separate
captured-summary diagnostic rendered both saved faces, but that diagnostic is
not part of the production implementation or the screenshots above.
