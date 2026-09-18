# Transition memory sampler — 2026-09-17

Bounded static follow-up to WarmindJ's unresolved black screen. No emulator
control/read was performed by this agent; Warmind owns any live polling.
Existing RPCS3_D1_TRACE rejects LLVM, so it was explicitly withdrawn as a
suggestion. The new helper uses the existing rpcs3ctl.PineClient memory API.

Analysis ELF: `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Manifest: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Owner runtime UUID guard corresponds to
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The analyzed routines have no task-added code patch.

Exact anchors:

- 340194 loads controller pointer from01abc89c. Getter355d1c reads+118.
  Transition355d54 preserves r3/r4 asr26/r25 and conditionally stores pending
  stage+128/error+12c at356120/356128. Entryr5 is not preserved before the
  first call; old documentation calling it a diagnostic parameter was revised.
- The current-stage callback at3561d4 fills24 bytes on the stack.356460 calls
  344af4 with prior stage, error and that buffer.344af4 writes the durable
  global copy at01aa9400: timestamp64, stage32 at+8, error32 at+c, dialoghash
  at+10, diagnostics3x64 at+18/+20/+28 (stores344c0c..344c24).
- Sole direct535ee4 call35f6d8 passes fixed base01abffc8. Writer536044 stores
  the signed16 error at+2;536050 increments count+44;536064 saves raw time+8.
  Consumer536108 copies the processed error to+40. This latch belongs to the
  state-bit32 recovery path and is not assumed to receive every failure.

Sampler validates executable and running/paused lifecycle, reads only these
fields twice, checks controller pointer again, and marks unstable observations.
The Linux CLI verifies SO_PEERCRED against explicit owner PID before/after
sampling. It does not assign units to raw clocks or meanings to diagnostic
words. Owner received the script and bounded polling command; live outcome
will be reported separately.

C15 follow-up: shared strict world-authority parser independently decodes J's
ordinal48 and signed index48 with Shore86308fe4. Ordinal is not a packet
sequence/revision. The message is an authoritative state delta, not a generic
request whose arbitrary echo is known to complete membership/ownership. The
current route policy omits this pair; that supports investigating route state,
not a speculative acknowledgment. Root owns further handoff classification.

Validation: eight unit tests cover signed sentinels, missing/invalid controller,
wrong or changed executable, shutdown/paused reads, concurrent latch changes,
and wrong socket PID. No runtime/server behavior was changed.
