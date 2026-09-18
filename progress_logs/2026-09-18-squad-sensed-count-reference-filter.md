# 2026-09-18: squad sensed count uses a reference filter

Follow-up to [Refinery population witnesses](2026-09-18-devils-lair-refinery-population.md)
and [iterator filter bounds](2026-09-18-squad-iterator-filter-boundary.md).
No gameplay, decoder, or target-selector change is justified by this audit.
No emulator control or memory writes were performed.

The parent reported trial H stage1c with 20 kills: squad27 clear/count0,
squad32 raw state4/count1 at sequence133, while the read-only squad member
list contained three actors. That report motivated this static audit; the
three live actors' auxiliary reference values were not sampled here.

## Exact counted subset

The sensed field3 producer at `20d668` traverses the squad with iterator mask
`0xf` (`20d694`). Each actor is tested by `21c20c` (`20d6e0`); true increments
the count (`20d6ec`), stored at squad runtime `+0x114` (`20d6fc`). The sensed
buffer returned at `20d7d8` starts at runtime `+0x108`. Schema `80800357`
field3 is the optional six-bit scalar at buffer `+0x0c`.

For actor A, the predicate is structurally:

```text
B = lookup(registry 0x01a1e1e0, U32(A + 0x2c))
if B == null: return true
if U32(A + 0x24) == 0xffffffff: return true
S = resolve_resource(U32(A + 0x24), U32(A + 0x28))
return U32(B + 0x124) == U32(S + 0x1d4)
```

Anchors: registry/actor handle `21c220..21c22c`; default-true branches
`21c234..21c248`; resource resolution `21c24c..21c2a8`; compared words
`21c290` and `21c2ac`; equality result `21c2b0..21c2b8`.
The outer iterator's mask includes all valid members across its bit0/resource
presence alternatives. Neither this predicate nor that mask compares vitality.

## Reference provenance and limits

Squad `+0x1d4` is reset to `-1` at `20cf34`, then installed at `20cf54` from
`212520` resolving authoritative schema `8080071e` field0, the reference at
its authority buffer `+8` (`20cf2c..20cf50`). Existing named squad annotations
bind that field to AI-objective sensors. `20d328..20d354` repeats this path;
routing changes can replace the same stored reference at `20e460`.

There is also a concrete copy path into the compared actor-side word:
`219e24` receives the auxiliary record in r3 (saved as r29 at `219e40`) and
actor handle in r4. It resolves the actor's owning squad and loads squad
`+0x1d4` into r28 at `219edc`. Conditional paths through `222f30` or the
vector result of `1c6e58` reach `21a104`, storing r28 into auxiliary `+0x124`.
Those conditions were not assigned semantic names. The copy is conditional,
so membership alone does not establish equality at any particular instant.

Thus field3 is a count accepted by this reference predicate, not the raw
member-list length, a demonstrated living-enemy total, or a generic authority
count. H's three-versus-one observation is compatible with this filter but
not a per-actor proof of why two were excluded. Existing encounter policy
still requires the separate raw-state and population history guards; this
finding does not establish a new completion predicate or an NPC alive filter.

## Provenance

Static ELF: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch manifest:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Exact PPC instructions were read from the existing disassembly; relevant
ranges are `20cf28..20cf54`, `20d668..20d7d8`, `219e24..21a14c`, and
`21c20c..21c2c0`. No new binary extraction or patch was required.
