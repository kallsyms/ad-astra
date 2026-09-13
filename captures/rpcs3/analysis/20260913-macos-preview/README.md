# Inventory character preview: Linux versus Mac after depth fix

Fresh September 13 sessions opened the Character screen from orbit with the
same level-2 Exo Titan and equipment. Mac includes the Tower depth-readback
fix. Mac ran headlessly, using native renderer screenshots, with no desktop
login. Linux used the existing a7950x custom RPCS3 in Xvfb/container
`d1-bubble-20260910b`.

## Result

The depth fix does **not** eliminate the Mac preview corruption. Its chest
contains a rainbow pattern absent from Linux. The pattern remains after
rotation away and back, and after eight additional back-and-forth sweeps.
Neither run developed the previously reported whole-body drift toward red
within this test. That historical progressive failure is not reproduced by
these screenshots; it is not proven fixed either.

Both previews are dark in this setup. This comparison establishes the residual
Mac chest difference; it is not a hardware PS3 validation of every material's
absolute color. No new shader/renderer fix was made in this comparison.

## Evidence

| Checkpoint | Linux | Mac with depth correction |
| --- | --- | --- |
| First preview | [Image](linux-initial.png) | [Image](mac-initial.png) |
| Rotate away/back, wait 30 seconds | [Image](linux-returned30.png) | [Image](mac-returned30.png) |
| Eight further sweeps, wait 30 seconds | [Image](linux-sweep8-idle30.png) | [Image](mac-sweep8-idle30.png) |

`input-sequence.json` records the controller inputs and waits. The four `.log`
files contain actual screenshot checkpoint timestamps. Screenshots are native
1280 × 720; separate frames contain idle animation differences. Wall-clock
stick durations do not guarantee identical angles at different frame rates.

## Configuration and provenance

- Mac Apple M2/MoltenVK driver 0.2.161; custom RPCS3 base
  `8c36f4a682cb985e93f5d4c8dbc7862625c7a4dd`, with the installed
  `macos-normalized-depth-readback.diff` implementation and prior local changes.
  Forced legacy synchronous shader recompiler, matching the Tower validation.
- Linux RTX 3060 Ti/NVIDIA 580.173.2, existing `/run/bin/rpcs3`, async shader
  recompiler. No diagnostic environment flags or `/tmp/d1*` shader markers.
- Both: Read Color Buffers=true, Write Color Buffers=true, Read Depth=false,
  Write Depth=false, resolution scale=100%, MSAA=Auto, strict rendering=false.
- Mac's old material YAML workaround and shader-rewrite markers remain disabled.
  Linux reports `VK_EXT_attachment_feedback_loop_layout`; the active Mac driver
  does not. This is a backend difference, not a new causal isolation of the
  residual preview bug.
- Same Destiny 1.24 local-server ELF; provenance:
  [`EBOOT patch manifest`](../../../../progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
- Mac server: prior `d1-v2-script-final`, previous Tower DB; Linux server:
  previous Tower comparison's v2 build and DB. Both select the matching Titan;
  this is not a byte-identical server-stream comparison.

The working logs and complete intermediate sequence remain ignored under
`.d1/runlogs/macos-preview-20260913/`. Both emulators and the two task-owned
servers were stopped afterward. The headless marker was disabled again.
