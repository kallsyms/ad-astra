# 2026-09-18 checkpoint source-slot versus purge-kind correction

The earlier checkpoint receipt used `source` for two distinct fields whose
captured Blast values both happened to be2. This audit separates them. It does
not enable another scene or claim a live checkpoint passed.

## Descriptor and capture evidence

S18 handler e2eda0 loads descriptor registry pointer018dee00 at e2ee4c and
schema descriptor+4 at e2ee5c. Registry slot01aabe50 maps through the static
lookup row012ecef8 to token768a74a1. Its embedded schema80800d10 is01170a38:
field0 type3/width3/bias1 at object+0; field1 type7/width8/bias0 at+1;
field2 mask808043a7 at+4. Raw2 therefore decodes numeric1, independently of
any map slot. No semantic enum label was recovered.

S17 registry018dedf8→01aabe30 maps through012eaa50 to token12c4ab5f,
schema80800d58 at0115c304: epoch8 at+0, mask at+4, then enum type3/width3/
bias1 at+0x604. Its native trailing raw5 decodes4. Existing unrelated code
comments describing this as decoded1/bias4 are not supported by this descriptor;
this bounded change does not rewrite those other transport paths.

The [compact receipt](devils-lair-20260918-evidence/checkpoint-source-kind.json)
compares July27 primary source release and server replies:

| Situation | C20/C19 source | Subsequent authority path |
| --- | --- | --- |
| Refinery152 → Blast16,8756/8758 |19 (`152>>3`) |8761 S17 epoch1/raw5;8765 C1a raw5;8780 S18 raw5/epoch2 |
| Blast16 reload,9818/9820 |2 (`16>>3`) |9823 S18 raw2/epoch3 directly; no intervening S17/C1a |

C19 trailing raw4 occurs in both cases. This is not the outgoing S18 raw kind.
Mask digests retain comparison evidence without player identities. The receipt
also preserves the two small July29 Refinery controller/wipe authorities.

## Narrow change

`devilsCheckpointRelease` validates the C20/C19 source byte against the live
sensor ownership slot (range0..64), and checks both requests retain that slot.
Its direct S18 codec uses separately named
`devilsCheckpointCapturedPurgeKind = 2`, the captured Blast reload policy.
It no longer requires the slot to fit three bits or serializes the slot as the
kind. Existing Blast bytes are unchanged. Tests include source19 derived from
Index152, source21 from168, wrong live slot, a changed slot, invalid65, mask
union and exact native Blast reply. These larger-slot codec tests do not
establish a Refinery/Lair reload policy.

## Minimal remaining scene work

- Session Arm and planner still require Blast/Walker/current16/f70c9918.
  Keep those restrictions until a new scene policy is deliberately enabled.
- `checkpointSceneLifecycle` currently validates controller root3=4. The
  July29 primary2396 Refinery entry has the same341-bit empty-variable-map
  controller shape, but root3=1, root0 raw4 (decoded3). Its reset/resume candidate
  would preserve the scene's own opaque tail, set root0 raw1 then4, and require
  the expected root3=1 for a restart at the console. A current wave's controller
  must not be silently relabeled; explicitly resetting to entry is an inferred
  checkpoint policy, not a captured Refinery checkpoint.
- 2396 also includes global4786c0e0:34:1,199-bit wipe idle authority. The scene
  builder should validate both globals and restore only Refinery4c63792c local
  records plus deliberate lifecycle/objective globals, excluding captured
  player/stats state. The existing `strike.checkpoint.retry` Refinery branch
  already returns to barrier interaction; its new scene epoch is necessary
  before that event, with fresh encounter observations afterward.
- The current generated `devilsSepiksScene` contains neither lifecycle global;
  passing it to `checkpointSceneLifecycle` fails closed. Lair additionally needs
  an explicit own-controller baseline and restart-at-guards policy; no native
  Lair controller checkpoint baseline is available.
- The live membership/identity preservation, solo validator, cancellable
  countdown, Extra/Goal exchange, scene epoch/retry event, exact pending-batch
  retry, ownership withdrawal/acquisition and fresh game witnesses are reusable.
  There is still no verified live Blast reload, player placement recovery, party
  wipe policy or process-restart reconstruction. Do not infer those from the
  pure codec tests. Refinery's normal departure S17/C1a path is not proof that
  its same-scene reload must use that path.

Static image: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only descriptor inspection used `ElfImageClient`/`read_fields` from existing
tools; source capture paths and exact frames are in the receipt. No live access,
emulator controls or game-memory writes were used.
