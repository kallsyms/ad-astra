# 2026-09-18 actor field8 interface follow-up

The bounded static revisit did not resolve a concrete getter or prove that
sensed actor field8 is vitality/health. The earlier
[producer receipt](2026-09-18-restoration-actor-producer.md) and
[joint timing constraints](2026-09-18-restoration-replenishment-joint-state.md)
remain the current limits. No mission policy, client state, or live process was
changed; no additional live memory read was performed.

One concrete initialization edge is now recorded. Initializer21f284 has one
direct caller, wrapper21ede4. Instruction21edf0 adds0x20 to its argument before
21edf4 calls21f284. Function descriptor184fa00 points to21ede4, and static
metadata at135b3d0 contains that descriptor pointer followed by words0,
67774671,02000000. This makes inner-component versus wrapper-relative offsets
important when searching installations; it does not prove that any particular
whole-resource+860 store installs the interface returned by21f6cc.

The exact accessor95ec50 has only one direct branch caller in the executable
sections,258164, already the sensed producer. There is no independent direct
HUD caller that establishes a health name. This negative result does not exclude
indirect calls or separately inlined equivalents.

The unresolved edge can be stated precisely. At95ec50 the resolved two-word
argument is table resource T and object pointer O. It reads:

- B = T + U32(T+10), using32-bit address arithmetic;
- member descriptor P = U32(B+3a8), object adjustment = U32(B+3ac);
- A = O + adjustment;
- if P is odd, D = U32(U32(A)+P−1); otherwise D=P;
- entrypoint = U32(D), called at95eca8 with A as the object argument.

Offsets in that recipe are hexadecimal. A concrete T/O binding or a proven
installation/registration path is needed before following a specific method
implementation. Matching arbitrary+840/+860 stores, an unrelated member pair,
or a generic registry entry would not close that edge. Bounded instruction
inspection and read-only Ghidra address-materialization searches found no such
binding. Do not turn the native raw10/raw6 timing correlations or approximately
17-second support-clear intervals into a health threshold or timer policy.

Compact anchors and checked scope:
[restoration-actor-interface-boundary.json](mission-initialization-20260917-evidence/restoration-actor-interface-boundary.json).
Static ELF was local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with patch
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Tools: `elf_ppc_refs.py`, `disasm_ppc_elf.py`, and read-only/no-analysis
`GhidraFindAddressLoads.java`. JSON/whitespace checks apply; no runtime tests are
needed for this documentation-only result.
