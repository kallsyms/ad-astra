# Z repeated checkpoint Extra scalar — 2026-09-20

Z's first Lair checkpoint completed; its second failed at
2026-09-20T14:21:47.732Z with `unsupported checkpoint extra state`. This was a
codec restriction, not missing gameplay readiness. Server source1a286fb and
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The exact primary C15 bodies are in
`v2/internal/bap/testdata/devils_lair_z_checkpoint_repeat.json`.

First reset: frames11504..11554 carry Extra's middle byte1 and raw counter
2147550425, completing phases2/3/4/0. Second reset frame12517 at
1789914107.7089646 carries Extra phase1, middle byte**2**, raw counter2147557106.
Goal phase1 in that same packet retains its separate reference byte**1**, owned
index168/hash37565730, and the same raw counter. The previous hardcoded Extra
`k!=1` check rejected this valid packet before planning the next phase.

Clean ELF SHA256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`
with `tools/decode_bap_schema_bits.py`, address delta0x10000, confirms:

- Extra is schema80800c21/root01179dd0: three mandatory scalar fields of3,8,32
  bits at object offsets0,1,4. The middle byte has no bias, presence bit, array
  metadata or narrower range. It is **not an array count**.
- Goal is schema80800d9e/root011833ec. Its nested reference is
  80800e0a/root0117d048, whose distinct field0 is the8-bit reference byte.
- Counter raw80011ef2 decodes signed73458; the existing protocol comparisons
  retain its raw32-bit representation. No counter interpretation changes.

Retain Extra field1 as an opaque byte for the current begun operation and echo
it in the phase2 acknowledgement. Reject any within-operation change to either
this byte or the existing counter. A freshly armed operation starts without
either value. All256 byte values are representable; do not invent a zero
exclusion, sequential-increment requirement or semantic generation enum.
Goal's existing reference validation remains unchanged. Phase order, scene and
member ownership, release/purge, fresh player admission and ready gates remain.

Validation uses exact Z12517 as a red-before regression. The complete captured
first cycle is replayed, then its shape is reused for the actual second opening
and an explicitly **synthetic** successful continuation. Further synthetic
operations exercise nonsequential173,255,0 values. Tests inspect actual serialized
membership acknowledgements, repeated input idempotence, one retry per lifetime,
fresh-operation state, changed-byte/counter rejection, truncation, phase bounds,
nonzero padding, and all256 scalar round trips. The first-operation native
fixture encoding remains byte-identical. This is not a claim that Z completed
its second checkpoint; the old server disconnected first.

Only local trace/static reads and isolated a7950x RAM tests/builds were used.
No emulator, controller, memory, live database or deployed server was changed.

Remote validation on current root02964e5 (productionc36e9e9) plus this patch:
exact red-before fails with the recorded error; focused new tests pass0.074s;
full BAP passes15.686s and game passes1.936s. Held boss-routing candidate excluded.
