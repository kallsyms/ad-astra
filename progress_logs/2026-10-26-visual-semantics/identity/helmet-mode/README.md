# Helmet mode: native roster A/B/A

The native setting switches the roster model between a bare Exo face (mode 1)
and its closed Lightmail helmet (mode 2), then restores the face. The same armed
Titan, gear, appearance selectors, level, Light, scene and centered menu cursor
remain in use. Character-screen head bloom is excluded from this inference.

| Control A: mode 1 | Treatment B: mode 2 | Restored A: mode 1 |
| --- | --- | --- |
| ![Bare Exo face](../canary-roster.png) | ![Closed helmet](B-helmet2.png) | ![Bare Exo face restored](A-restored-helmet1.png) |

The original C02bd preference bodies are 1,090 bytes. Frames 214 → 326 → 635
change only body bits 8614 and 8615: native `80801716.1.1.8` raw values
1 → 2 → 1. Native settings text changes between “Off in Non-Combat Zones” and
“Always On”. The SQLite preference and character appearance were observed at
the corresponding values. Appearance bytes 0–28 remain identical; the final
byte changes `40 → 80 → 40`, including zero transport padding.

The [receipt](receipt.json) retains original preference bodies, exact changed
bits, DB observations, native select/change requests, all 14 outgoing appearance
rows and image hashes. P0 and P4 transmit mode 2 at frames 328/329 and mode 1 at
637/638. Native Change Character requests at frames 486/685 lead to roster
mode 2 at frame 493 and restored mode 1 at frame 692. The equipped fixture is
unchanged. These are actual controller/settings paths, with no DB or guest
memory mutation.

Runtime, server, boot and source hashes are in the parent
[canary receipt](../canary-receipt.json). The server uses insecure local auth and
an unearned seed fixture. This case qualifies the two setting values and native
roster geometry/persistence; combat and in-world social visibility, cold login,
other appearances and palette accuracy remain separate. The shared 234-bit
codec is an explicit static alias, not proof of every consumer or lifetime gate.
