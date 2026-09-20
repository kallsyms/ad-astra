# Actor field8 concrete vitality getter — September 20, 2026

The unresolved dynamic binding in the September18 actor-producer audit is now
resolved on loaded Refinery actors. **The sampled generic getter publishes a
normalized body-vitality fraction when its authored override is empty.** This
is useful evidence for reading actor C06 field8; it does not recover Riksis or
Sepiks reinforcement thresholds, timing, or a complete retail encounter policy.
No gameplay code changed.

[Normalized evidence](2026-09-20-actor-field8-live-binding.json) includes the
final successful same-lifetime sample, explicit before/after actor and object
identity words, table/method/service bindings, formula and provenance. Earlier
bounded reads also resolved the same target on members of squads42/43/47.
The final sample is a member of `4c63792c:1:32`, owner2063302723. Root continued
ordinary combat; no pause, hook, controller action, memory write or server
mutation was performed by this audit.

## Closed dynamic edge

The known sensed updater258164 calls95ec50 and writes its float to resource
+144 (sensed+3c, schema808005d9 field8). Actor+68 provides the six-word interface
reference. Its +8 word is the table handle; +12/+16 provide object handle and
offset. **Static handles require the producer's signed table-index arithmetic**:
with `s=uint32(int32(handle)>>13)`, the index is `s & ((s>>18)|0x3ff)`.
Using only the dynamic low10-bit table index does not resolve809de8c7 correctly.

The live table handle809de8c7 resolves T=728884d0. B=T+U32(T+10). The pair at
B+3a8/+3ac is descriptor01856e30, adjustment0; its entrypoint is **003b45b0**.
Actor generation/full owner, resource resolution metadata, interface words and
member pair were checked again after reading. The final record also retains
explicit after-values and verifies object+1c equals the actor's full owner.
PID1950293/start142600798, UUID, PINE peer and activity registry147 remained
identical at both boundaries.

## Concrete default path and caveats

3b45b0 starts from zero. The owner predicate4319b8 can retain that zero. Otherwise
it checks an authored override hash at `resolve(U32(O))+U32(O+4)+268`. A nonempty
hash can retrieve a value through1fe074 and bypass damage aggregation. The
sampled actor has the empty hash811c9dc5, selecting the fallback:

`service01897c80 → vtable+0c → descriptor0185d538 →57c090 →431b70 →437078`.

57c090 returns aggregate output+4. The adjacent service+10 getter57c0d8 returns
output+18, a different category. The live interface80802c0d lookup selects the
owner's damage component; missing lookup returns zero.

437078 walks the component chain at+45c and authored `damage_sections`
(definition+110, class808029bc, stride140). For sections whose signed byte+6c
is0, it computes:

`clamp01(sum(baseAmount_i * currentPoolScalar_i) / sum(baseAmount_i))`.

The denominator must exceed float32 bits38d1b717 (about0.0001); otherwise the
zero-initialized output remains. Instructions4373c8..4373ec divide and clamp
the category0 result into output+4. Category1 goes to output+18 independently.

44a614 obtains each base amount from the applicable runtime limit+24 or+9c
according to meter flags, or from meter-definition+4 multiplied by the runtime
component+2b0 factor. An optional modifier can further scale it. 44a78c uses
the same base calculation and multiplies by the cached pool scalar at
`component + U32(component+290) + 2a0 + 4*meterIndex`. The latter's full producer
was not reconstructed here; this formula describes the proven consumer.

The existing player damage definition80a6a11f provides an independent authored
control: its section at0xac0 has hash4542380a (`shield` FNV1 preimage), category1,
meter0; section0xb4c has hash6dfe676d (`body`), category0, meter1. The class's
actual `damage_sections`, `damage_meter_definitions`, and `base_vitality`
property offsets match the native consumer (see September18 class receipt).
This establishes body versus shield aggregation; it is not a damage-pool write
recipe or an NPC life predicate.

## Wire precision and policy limit

Existing quantizer proof (`2026-09-18-restoration-actor-threshold-candidate.md`)
remains applicable: field8's four-bit code0 decodes to0, code15 to1, and interior
code `n` decodes to `(n-0.5)/14`. Thus raw14 reconstructs0.964286, raw10 reconstructs
0.678571, and raw6 reconstructs0.392857. These are quantized representatives,
not exact server comparison thresholds. The original fractions are not simply
`raw/15`.

The generic interface binding is proven on sampled actors, not every boss.
Before relying on a particular boss's field8, preserve its interface binding
and check whether definition+268 specifies an override. No exact Riksis,
Walker or Sepiks override was inspected here. Existing native support-clear
and boss-alive ordering constraints still apply; no timer or threshold policy
is justified solely by this result.

## Provenance and validation

Read-only PINE used the existing tools in `/run/devils-lair-20260918/tools`,
`rpcs3ctl.py`/custom RPCS3, `rpcs3_sensor_catalog.catalog`, and guarded
`rpcs3_squad_targets.read_squad`. Live patch manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Static disassembly used the clean update ELF
`.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`, SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`, through
`tools/disasm_ppc_elf.py`; no Ghidra database or patched executable was written.
Package80a6a11f provenance remains in
`2026-09-18-vitality-class-properties.json`. JSON assertions verified matching
before/after identities and entrypoints. No build or runtime test was required.
