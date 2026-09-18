# September 15: Destiny 1.24 60 FPS static research

Requested scope: investigate a native RPCS3 60 FPS patch, including renderer,
physics and cursor/input timing. RE only; defer a proof of concept.

Read the current server/protocol/patching notes and Ghidra workflow, then used
the existing `destiny` Ghidra project and `EBOOT.1.24.elf` with
`-readOnly -noanalysis`. No emulator or server was started for this work.
No ELF, RPCS3 source, runtime memory, native patch YAML or persistent Ghidra
annotations were changed.

The current findings and exact function chains are in
[notes/rpcs3-60fps-re.md](../notes/rpcs3-60fps-re.md).
Durable byte/provenance evidence and selected assembly are under
[captures/ps3/analysis/60fps-re-20260915/](../captures/ps3/analysis/60fps-re-20260915/).
The Ghidra input hash was checked against the local ELF, and 17 selected byte
ranges were checked against Ghidra memory. The selected assembly words were
also checked against that ELF. This matters because other notes refer to
different decrypted/local bootstrap images.

Main findings:

- GCM initialization already selects HSYNC (argument 1). There is a custom
  VBlank/flip queue and a separate microsecond scheduler; this is not a simple
  VSYNC-to-HSYNC substitution.
- Scheduler constructor `0x002bb3a8` creates nominal 30 Hz timing and several
  independent VBlank-relative window/minimum-interval values.
- Game time has an integer tick rate and its reciprocal timestep.
- An image-default-enabled byte at `0x01899a1c` makes the game-time calculator
  force one tick on each positive frame delta at unit speed. The existing
  accumulator is therefore not sufficient without handling this override.
- The accumulator itself uses the scheduler's nominal interval; changing that
  interval also changes the tick budget. Keep both clock domains consistent.
- Physics dispatch receives seconds/tick through activity-client vtable slot
  `+0x28`, forwarding through `0x002fb464` to `0x002b9e0c`.
- Camera angular acceleration/integration uses a timestep. Menu directional
  stick repeat uses timestamp differences. Neither establishes correctness of
  every input subsystem; free-moving cursor integration remains unidentified.
- The local RPCS3 native patch engine supports the required write and hook
  primitives. This establishes representation feasibility, not correct 60 FPS
  behavior or sufficient hardware performance.

Useful headless command shape (repeat functions as needed):

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath tools \
  -postScript GhidraDecompileFunction.java \
    0x002b9f30 0x002bb618 0x002bb650 0x002bc400 \
    0x00601500 0x0072c878 0x002fb464 0x0074596c \
  -log /dev/null
```

These include body addresses after register-save helper calls. Ghidra marks
some helpers and forwarding functions as no-return, truncating several normal
functions. Check the actual PPC instructions, floating-point argument
registers and call continuations. A `void` decompilation of a float-returning
forwarder is not evidence that it returns no timestep. Similarly, decompilation
of `0x002ba690` lost output-pointer effects from a poorly typed callee; its
post-call assembly preserves the tick count and elapsed-time outputs.

Ignored scratch decompilations were written beneath
`.d1/runlogs/60fps-re-20260915/`. Their necessary conclusions and minimized
evidence are in the tracked paths above; the scratch directory is not required
to understand the result. No patch manifest was created because no patch was
made. No runtime tests were performed, as requested. Static evidence checks
and `git diff --check` passed.

Recommendation: proceed later with an isolated 60 Hz presentation experiment
that retains the existing simulation rate, with explicit game-tick counts,
camera interpolation checks and cursor measurement. Do not present a simple
30-to-60 constant substitution as safe. Native zero-tick frame behavior,
interpolation, free cursor, complete physics/SPU behavior and network timing
are still validation/research items.

Unrelated Tower/bootstrap edits present in the workspace were left alone.
