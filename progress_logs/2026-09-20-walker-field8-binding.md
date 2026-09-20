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

## Bounded static follow-up after the actual W kill

The parent reported that this Walker genuinely cleared after a close slam and
the game advanced to `reach_lair`. No further live reads were made; its retired
owner was not reused for damage inspection. Baseline killability after checkpoint
is established by that live result, not by an inferred health value here.

Clean ELF inspection narrows the override source without identifying its authored
semantic name. At `3b4678..3b4698`, the getter passes the full owner plus override
hash to `1fe074`; successful lookup returns a 16-byte vector and the getter uses
its first float. `1fdf14` enumerates owner-linked components through `1fbfd0`,
using the type provider loaded from `018df104 → 01aae210`. That provider's runtime
contents lie outside the static image. `1fde3c` looks up the hash in the selected
component's authored table (count at definition+80, relative rows at+84,
stride12, result index at row+8). Successful `1fe074` resolves the component and
copies cached value `component + U32(component+34) + 44 + index*16`.

These anchors show that `8dc9d5f7` selects an owner-linked cached vector value;
they do not identify its name, expression, damage aggregation, or live value.
The exact remaining edge is the provider/type and its matching authored hash
row/expression. No independent Walker body-vitality sample was obtained before
the live kill. Stop here rather than interpret the screenshot or the nonempty
hash as evidence of a damage bug.

Static source: clean update ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`,
read with `tools/disasm_ppc_elf.py`. No binary, runtime, controller or package
state was changed.
