# Squad initialization static audit — 2026-09-17

The v1.24 descriptor for squad authority `8080071e` is at `011d5b1c`, with
18 fields and a `0x7c`-byte object. A bounded metadata-only copy is tracked in
`tools/tests/fixtures/squad-inline124-descriptor.json`.

## Descriptor-label correction

The existing inline tools used the correct type/presence/width cursor but read
location/tag at cursor `+1c/+20/+24`, which belongs to the **next** field.
Current field location/tag precedes the control word at `-c/-8/-4`.
The corrected final field offset is `0x78`, inside the `0x7c` object; the old
output read unrelated metadata after its end. Wire traversal is unchanged.

In particular, field10 is authority `+0x60`, and field11 is `+0x64`.
Two tests against the raw descriptor check all offsets/tags and a field10 delta
consuming the same wire bits. Existing roster-array tests and the available
quest-array test pass; local-ELF-dependent tests skip in this sparse worktree.

## Consumers and bounded annotation candidate

Static code anchors use the same PS3 1.24 ELF as the descriptor research:

- `0020c910/0020c994` copy field10 (`auth+60`) into squad runtime `+354`,
  alongside the AI-objective reference and fields12/13. The update at
  `0020d358..0020d3d0` compares this value, and on change resolves the reference
  and calls `00199a4c`. `0020e510` copies runtime `+354` to `+10c`, called at
  `00243b0c`. This establishes change/acknowledgement behavior associated with
  objective binding, not a named spawn-enable flag. Its full semantic name
  remains unproven; no Field10 API or trial mode was added.
- Field11's separate `auth+64` consumer compares runtime `+110` at
  `0020cebc` and `0020d450`, then iterates members and calls `0021aee4`, which
  sets an actor byte at `+2188`. It must not be mistaken for field10.
- Native field3's short vector is copied from `auth+2c/+30` into runtime
  `+384` at `0020ce80..0020ce90` and `0020d4b0..0020d4c0`.
  `0020c344..0020c3a4` compares those per-entry values against existing counts;
  only a positive deficit reaches `00248704`/`00247300` through
  `0020c43c/0020c44c`. This supports describing field3 as desired member counts.
- Field5 (`auth+44`) is compared with runtime `+108` at `0020cc50`.
  A change resets local state and then stores the new value at `0020cce4`.
  The API retains the neutral name Field5; its broader lifecycle is not proven.

Native Dock frame3640 already demands north2 `[3,2]` and south1 `[2,2]`, both
with field5=1. The current bindings-only probe omits both. A justified next
first-entry probe is these desired counts and field5=1 on those two named
ambient squads, layered on existing objective bindings/vectors. This is an
empirical minimum candidate, not proof that it suffices to spawn every actor.
Keep field6's opaque captured values out of policy; no activation IDs are
invented. Fields12/13 also remain separate unresolved routing inputs.

## Typed annotation implementation

`SquadInitialState` now accepts optional `DesiredMemberCounts *[]int16` and
`Field5 *uint32`. Nil omits a field; an explicit empty vector or zero remains
present. Native wrapper `80805b79` has a four-bit count and `80805ba9` has eight
signed-short slots. The encoder limits demand to eight nonnegative values and
field5 to 31 bits. It preserves all other optional fields at constructor state,
including field6 and field10, and does not replay sensed members.

Focused Go tests decode both actual Dock3640 prefixes and generated north2/
south1 demand, verify absent versus explicit empty/zero through JSON, enforce
bounds, and retain the existing 79-bit binding-only encoding. The focused
member/initialization/replacement tests pass. Root owns the separate opt-in
`members` mode wiring and any live evaluation; this commit does not enable it.


## Field6 consumer follow-up

A later bounded audit resolved a real `auth+48` consumer, separate from the
resource-accessor `+48` loads at20b5a0/20b684. Analysis used local
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No emulator access or runtime change was made.

- `0020e684..0020e718` resolves the squad sensor reference via20f368,
  gets its authority buffer through1de520, and returns field6 with
  `lwz r3,0x48(r31)` at20e710. The callsite passes0x7c, consistent with
  the authority descriptor size;1de520 itself resolves the stored buffer.
- Its sole direct caller,24682c inside246540, saves field6 to stack+90.
  Authored squad configuration byte+11 selects a scoring callback from
  table012e1d58; the loop passes the address of that local seed to each
  candidate callback at246870/246878, stores each float score, and chooses
  the minimum at2468d4..246920. The surrounding function is called from
  spawn-path helpers at246b14,247dc4,248738.
- Selector1 resolves OPD0184fd00 to2489e8. That short function computes
  `seed = seed*1664525 + 1013904223 (mod 2^32)`, writes it back through
  the pointer, and returns the upper16bits scaled by approximately
  `1/65535 * 500`. Thus field6 supplies deterministic candidate-scoring
  randomness. The loop mutates a local copy, not the replicated authority.
- Selector0 resolves OPD0184fcf8 to2487c8 and uses a spatial score; it
  overwrites incomingr5 immediately, so it does not use this seed.

This establishes a seed role, not an activation ID or spawn-enabled flag.
The LCG accepts zero without a sentinel check (first state3c6ef35f), so
there is no supported requirement to copy captured nonzero integers just to
permit candidate selection. This does not prove the schema constructor's
seed value or the authored selector for each named Dock/Warmind squad;
those remain unresolved. If reproducible varied spawn selection is needed,
an explicit mission-owned seed could be appropriate later, but no such
runtime policy was added in this audit.

Compact anchors and algorithm evidence:
`progress_logs/mission-initialization-20260917-evidence/squad-field6-consumer.json`.
Commands used `tools/elf_ppc_refs.py` for direct callers and
`tools/disasm_ppc_elf.py`/Capstone with skip-data for bounded static ranges.


## Constructor and named selector follow-up

Read-only ELF analysis uses the same SHA256 and CA-only patch manifest listed
above. No client access, runtime change, or new initializer policy was made.
Root extracted the two previously missing authored definitions from its
existing package corpus; their content hashes and relevant scalar values are
preserved in `progress_logs/mission-initialization-20260917-evidence/squad-constructor-defaults.json`.
Full proprietary tags remain ignored.

The authority constructor path2785e4 resolves class size and zeroes the
124-byte destination at2786e4, then calls10ed4c at278774. Schema metadata
011d5adc has a relative initializer pointer at+2c resolving to0125c2a8.
10ef58..10ef84 applies that132-byte default program; this class has no
subsequent recursive constructor work (10ef88..10ef94). Its operations write:

- 20 literal bytes at authority0, including two null references.
- Six four-byte hash sentinels at14,18,1c,20,24,28.
- 20 literal bytes at4c, including the field7 hash and two more null references.
- One four-byte hash sentinel at78.

The literal operation80800073 is selected through global018f0ba0 and schema
metadata1181fac;10ebf0..10ec04 copies payload[0] bytes to destination+payload[4].
Repeated operation80800074 uses018f0b9c/schema1166f40;10ec24..10ec54 recurses
with count=payload[8], stride=payload[4], destination+=payload[0]. Reproducing
these bounded operations from the saved132-byte program confirms no write
to field5+44, field6+48, field12+68 or field13+6c: each defaults to logical0.
This is the reset constructor, not a statement about later server authority.

Named north2/south1 configs80cd0077/78 have authored-definition references
80cd006f/70 at component+44 (blob428), offset0 at+48. Both extracted
808012d9 definitions are1888 bytes and have selector byte+11=1, confirming
they use the PRNG candidate scorer described above. Zero is valid input to
that scorer and produces first LCG state3c6ef35f; copying a captured nonzero
seed is not required merely to obtain a valid score. The resulting candidate
ranking need not match retail. Their authored array count2 does not recover
mission desired population counts.

For the first-entry members trial, native north2[3,2]/south1[2,2] andField5=1
remain deliberate capture-backed annotations atop bindings. Constructor
seed0 is a supported deterministic scorer input. Fields12/13 constructor0
are different from captured inactive -1/-1; the separate entry effect sets
both to8/8. Observe the entry effect and actual actor spawning independently:
a missing spawn would not by itself establish a seed requirement. This audit
does not alter those routing fields or claim complete encounter generation.
