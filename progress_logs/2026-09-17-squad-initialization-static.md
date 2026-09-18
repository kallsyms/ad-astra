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
