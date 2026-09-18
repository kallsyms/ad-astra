# 2026-09-18: authored damage-component class resolved

Follow-up to `2026-09-18-vitality-static-boundary.md`. This adds a concrete
package edge, not an invulnerability implementation. No emulator/controller
access, live memory read/write, new patch, or root source edit occurred.

`80aabd40` is a3403-byte class-definition tag with package reference80800000.
Its embedded names are `bs\object_bs\damage\damage_component.bs`,
`object_bs.damage.damage_component`, and
`object_bs.damage.damage_component.c_damage_component_definition`.
The existing player's entity tag80a6a11f references80800861 and is7201bytes.
These metadata identities ground the previously observed resource as an
actual authored damage component.

Selected property records are reproduced, with relative-string pointers and
following metadata words, in `2026-09-18-vitality-class-properties.json`:

| Authored property | Name-pointer word in class tag | Following type handle | Following metadata word |
| --- | --- | --- | --- |
| prevent_predictive_death |2e8|80800004|305|
| only_show_authoritative_vitality |288|80800004|306|
| flags |208|80804428|c|
| debug_globals_reference |1a8|8080004a|10|
| base_vitality |b8|8080000f|10c|
| damageable_interface |198|80802873|138|
| _native_damage_component_instance_interface |98|808020dd|12c|
| damage_intercepts |128|80804ad0|1bc|

**The metadata words above are not established offsets into the live resource
used by the helper. Do not add them to a component pointer or write them.**
They appear in class-definition property records, while the native base and
instance/interface layout remain unresolved. In particular,
`prevent_predictive_death` does not prove immunity to authoritative death,
damage interception, a debug toggle, or the cause of the H death. Its exact
name deliberately distinguishes prediction; no broader behavior is inferred.

The class header names80802872 at+0c; the interface property records provide
808020dd and80802873. These are more precise native lookup targets than the
script-defined class tag. Fresh read-only headless address-materialization
queries for80802872,808020dd,80802873,80802c31 and80804428 found no direct load.
Static literal/schema-root searches likewise did not resolve their code.
This does not prove absence: registration can use shared bases/indices or
loaded descriptors. No damage/lethal consumer has yet been identified.

## Reproduction and provenance

The existing local `tag_meta` read package metadata successfully but failed
compressed extraction because macOS Oodle was unavailable. The previously used
static a7950x extraction workspace was then reused for exactly two entries,
without touching its emulator/server or the live a3950x client:

```sh
cd /dev/shm/d1-collection-pkg
./target/debug/examples/tag_meta /dev/shm/restoration-packages-20260917 \
  80aabd40 80a6a11f -v d1_ttk -p ps3 \
  --extract-dir /dev/shm/mission-runtime-vitality-class-20260918
```

The source package names, entry/block coordinates, lengths and payload hashes
are in the JSON receipt. Raw extracted game files remain ignored; none is
committed. This narrow evidence preserves strings/record relationships only.

Static ELF `.d1/ps3-capture/EBOOT.1.24.elf` SHA256:
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Manifest: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Ghidra used the root project with `-readOnly -noanalysis`; no project edits were
saved. No code changes or runtime tests were part of this audit.

**Next precise edge:** resolve the loaded native80802872 definition and
808020dd instance-interface registration, including callbacks and instance
layout; then identify which native accessor consumes the named property and
how its result enters the lethal-state path. Until then there is no justified
new write or helper mode. The bounded task stops at this concrete package
finding, leaving the existing guarded diagnostic assistance unchanged.
