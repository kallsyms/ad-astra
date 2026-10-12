# 2026-10-08 fixed actor combat identity audit

Static RE isolated the ordinary Undying Cyclops final rifle report's identity
mismatch. Its C12 actor `+04=4a7bc317` differs from the server binding's previous
candidate name `19dc003e`; `+10=bffbe674` equals the exact authored fixed member.
The actor retirement/body-zero snapshots were retained as context, not accepted
as terminal evidence.

The complete native constructor/getter/report chain proves that C12 actor `+04`
is initializer `80801333+10`, with sentinel `811c9dc5` falling back to the typed
AI interface `808013f3+04`. A separate getter consumes initializer `+14` and its
interface `+08` fallback. The exact wrapper runtime `+20` adjustment closes the
field mapping; neither candidate name nor `+14` is interchangeable with the
report combatant name.

The manifest-selected audit covered 32 controller definitions, 33 members and
99 placement initializers. Every fixed binding resolves consistently across
all three authored tiers; the one extra unbound Necromancer squad member was
preserved but its base AI interface was not extracted. Nine actors had binding
data drawn from another identity role: Cyclops, Taken Necromancer, Goliath,
Nexus, Aksor, Darkblade, both Shield brothers and the Shield tank. The destination
owners received exact corrections and primary fixture paths; production changes
remain their ownership.

Approved extraction used the read-only manifest-selected package view on
`a3950x` with `verify_package_tag_blocks.py` before scoped `tag_meta` extraction.
Resource entry tables and compressed block source/SHA1 provenance are preserved
per fixture. The evidence was exported from canonical PS3 1.24 ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Ghidra used a coordinated lease with `readOnly` and `noanalysis`; every batch
discarded in-memory changes. No emulator controls, live writes, server edits,
commits or pushes were made in this lane.

The terminal reviewer received native unit-kind12/13 classification exports,
the static class hash initializer/list, the full applied source builder and
bounded publisher. These identify the report's victim `Unknown01` branch,
but do not independently map numeric tag `2279` to a terminal condition. The
reviewer subsequently recovered the true damage trigger under their lease;
their terminal conclusion and shared resolver changes remain separate.

Current model and evidence are linked in
[notes/fixed-actor-combat-identity.md](../notes/fixed-actor-combat-identity.md).
The adjacent capture validator checks the preserved raw initializer/schema and
AI interface bytes against the named fixture fields, independently of server
factory constants. JSON parsing, fixture validation and scoped diff whitespace
review passed.

The parent then extended the audit to all nonzero family 1
`QuestCombatantHash` bindings. The repository contains four: Morgath and three
Sword wardens. All four used initializer `+14`; the generic AI producer requires
Morgath `915f60d2`, Thracu `8f65f880`, Heolstor `10a02858`, Adleg `66425c1f`.
The twelve authored placements were extracted independently through the same
manifest-selected view after checking four tags/two compressed blocks with no
issues. The new quest fixture preserves the primary schema/initializer byte
spans and package provenance. Owners received exact source hashes and values.
The validator now covers all 111 preserved placement initializers.
