# First usable Khvostov: live server evidence

A Guardian Rises, isolated `guardian-intro` seed, September 11 AC run. The fresh
captured Titan began unarmed. Normal server handlers drove the mission through
Ghost, lighting and pickup; no debug packet injection in this run.

- `pickup-wire.jsonl`: live C12 pickup incident and subsequent resource messages.
- `grant-evidence.json`: independent wire/SQLite verification. Its usability
  field remains false because this checker does not observe firing.
- `before-fire.png` / `after-fire.png`: 25/184 then 24/184 after a 0.2-second R1 input.
- `demo-evidence.json`: reviewed firing proof, input timings and measured poses.

Executable provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The full mission was not completed. The saved coordinate route is
`tools/input_examples/routes/guardian_first_weapon.json`.


The `replay-*` artifacts record fresh run AD: all 24 measured route hops passed
in 337.09 seconds, with no visual driving or debug packet injection. The loaded
magazine changed from 25 to 24 after R1. Reserve ammunition was 293 in this run;
its initialization is not established by this demo. `replay-evidence.json`
contains the compact hop/check record and independent visual confirmation.
