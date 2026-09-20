# Walker field8 interface — September 20, 2026

One bounded read-only sample during trial W verified the exact Walker requested
by the live owner: owner `1761312857`, entity definition `80ccb8ee`, squad
`634863c2:1:3 sq_tank`. The [receipt](2026-09-20-walker-field8-binding.json)
contains process PID/start identity, executable UUID, resource generations,
actor/squad/owner relationships, and explicit before/after guards.

The actor interface resolves to table `72516f60`, object `6044adb0`. Its member
pair at table-base `72516f70 + 3a8` is `(01856e30, 0)`, giving getter code
`003b45b0`, the same implementation established by the earlier
[field8 producer audit](2026-09-20-actor-field8-live-binding.md).

**The Walker has an authored override:** resolved config `72ebebbc + 268`
contains hash `8dc9d5f7`, not empty hash `811c9dc5`. Therefore it can take the
getter's optional scalar lookup path through `1fe074`. This sample does not
establish lookup success or scalar value. It does not justify asserting that
this Walker's field8 always equals the fallback normalized body-vitality ratio.
The fallback service still resolves to descriptor `0185d538`, code `0057c090`.

The probe validated PID `1993077`, start identity `142934705`, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a` and activity registry `147`
before and after. Actor handle, owner, entity definition, interface, method,
resolved resource slots and override remained unchanged. No second sample,
live inputs, NPC writes, pause, hooks or guest function calls were performed.
The parent continued combat independently.

Live executable provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
This is a binding/override-presence receipt, not a new alive predicate, damage
formula, health threshold, or retail encounter policy.
