# Restoration actor normalized-field producer — September 18, 2026

The exact store feeding sensed block offset `+0x3c` is now located. This is a
bounded follow-up to the parent audit in
`2026-09-18-restoration-actor-threshold-candidate.md`; it does **not** establish
a semantic health name or a retail reinforcement condition. No runtime policy
or live state changed.

Getter `0x2581e0` calls updater `0x257e88` and publishes a data reference to
resource `+0x108` at `0x258274`. The updater calls accessor `0x95ec50` and stores
its float result at resource `+0x144` (`0x258164/0x258168`), exactly sensed
`+0x3c`, the descriptor offset of schema808005d9 field8. The adjacent normalized
field9 at `+0x40` comes from a **different** service virtual call at `0x258184`,
stored at `0x258188`. The getter uses schema-provider slot `0x018e92d8`, pointing
to runtime-initialized `0x01bbd480`; that provider value was not read live.

The field8 source is an actor interface: getter `0x21ad40` copies actor
`+0x68..0x7c`; initialization `0x21b710..0x21b744` copies this reference from
component `+0x840` (getter `0x21f6cc`). After resolving its resource handles,
`0x95ec50` dispatches the member-function pair at interface table
`+0x3a8/+0x3ac`, including the normal indirect virtual-member case. That final
runtime method target remains unresolved. The method pair is not itself a
health definition.

There is a concrete fallback: when the actor handle is absent and authoritative
byte `+6` is nonzero, `0x258190..0x2581cc` writes both normalized scalars to1.0
when sensed byte `+0x44` is false, or0.0 when true. Constants at
`0x257e7c/0x257e80` are exactly1.0/0.0. This supports investigating a vitality
channel, but does not prove one. Field1 instead uses accessor `0x95d704` and is
upper-clamped to2048 at `0x258118..0x25812c`; do not substitute it for field8.

Native field8=10 before command4518 and field8=6 before4898 remain useful leads,
not gates. Native kills all three initial supports before the first refresh,
and all three second supports before the next. Live Q killed the boss before
initial supports. Thus Q's13 kills/565 combat XP does not establish that retail
would always spawn the six later supports, nor a mandatory19-kill private route.
The three public-route native kills account for a separate75 XP. Health,
boss-alive, support-clear, and possible respawn timing conditions remain apart.

Compact anchors and provenance are in
`mission-initialization-20260917-evidence/restoration-actor-field8-producer.json`.
Static inspection used `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Tools were `disasm_ppc_elf.py`, `elf_ppc_refs.py`, descriptor metadata, and
read-only/no-analysis Ghidra decompilation. The updater decompilation failed
at an incorrectly inferred non-returning prologue helper; instruction-level
inspection provides the anchors above. JSON validation and `git diff --check`
passed; no runtime tests apply to this documentation-only audit.
