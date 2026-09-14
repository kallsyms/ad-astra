# 2026-09-14: static strike admission follow-up

User requested continued multiplayer admission work through static Ghidra RE.
Started at commit `8414292` with a clean tree. No emulator or game server was
started during this pass; existing remote configs and services were untouched.

Read the current strike/Tower and native structure notes and the prior pair
trial. Ghidra MCP reported no running instance. Used read-only headless Ghidra
on the root `destiny` project, program `EBOOT.1.24.elf`.

Initial decompilation of `275690` and `271174` was truncated at GCC register-save
helpers. Used a local analysis-only prologue-normalization script to inspect
function bodies, with `-readOnly` discarding all changes. Cross-checked the
decisive branches using the original ELF through `disasm_ppc_elf.py` and the
tracked `GhidraForceDisasmDump.java` helper. No ELF output or client patch was
created. The durable native instruction subset and SHA256 provenance are in
`captures/ps3/analysis/20260914-strike-admission/`; the current explanation is
`notes/strike-admission.md`.

Confirmed native C0c's first word is the membership generation: `273ff8`
addresses membership, `13db80` loads its word at +4. The stalled pair requests
generation 1 even though the last S0b revision is 2. `1dac78` checks the reserved
mask and compares the eight-byte peer identity. `33b844` uses that result to
set a participant bit passed to `913cd0`; its local pending cache suppresses
repeated C0c sends. `337b38` separately checks connected membership and a -1
word at peer-identity pointer +188 (semantic name not established here), which
supports keeping reservation and actual connection as separate stages.

Decoded the pair trace's 171-byte identity-only C15 immediately after C0c.
The codec already handles it, but the strike dispatcher ignored it. Added
host-side reservation/release handling and identity replication, per private
and public stream. Subsequent captured rows preserve this state. Added live
membership revision rebasing and bootstrap-ack mapping; otherwise inserted
reservation/identity deltas would let an acknowledgement of live revision 9
incorrectly skip the old phase 7.

Tests use the real Devils' Lair bootstrap and deterministic peer identities;
the 171-byte authority request is generated with the exact observed field
shape, without embedding live peer transport material. Coverage includes
generation versus revision, three-slot capacity, atomic overflow rejection,
network-identity collisions, duplicate reservations, release/reuse, preserved
host peer data, immutable fixtures, monotonic revision/ack translation, real
dispatcher responses, separate private/public state and the experimental gate.
The phase test drives C24 through the actual handler and verifies phase 7 runs
without prematurely running phase 9.

Full Go suite, staticcheck and focused race tests passed. Joint guest C03
admission and shared scene/entity projection remain unimplemented and are
called out in the current notes; this pass does not claim a new live insertion
result. The existing experimental flag remains required.
