# 2026-09-18: squad iterator filters are not yet an alive predicate

Bounded follow-up to [squad member positions](2026-09-18-strike-squad-member-positions.md).
No runtime/tool filtering change, live control, or memory write was made.

## Exact filter

At `24540c`, the iterator first validates/resolves an entry through `bee188`.
The latter uses the actor storage registry and generation handle, not entity
position or health. For a valid actor A, the iterator accepts the entry if any
of these alternatives holds (all offsets hexadecimal):

| Filter mask | Predicate |
|---|---|
| 8 | `(U16(A+0) & 1) != 0` |
| 4 | `(U16(A+0) & 1) == 0` |
| 2 | `U32(A+40) != ffffffff` |
| 1 | `U32(A+40) == ffffffff` |

Anchors: `245490` loads the halfword; `245498` loads `+40`; branch cluster
`2454ac..2454e8` reaches `2454ec` on a match. The function returns zero for an
accepted member; iterator advance `245504` skips while the result is nonzero.
Consequently mask `0xf`, used by squad authority consumer `20cee4`, includes
all valid members. It is not a living-member selector.

## Producer bounds

- `21b054` is a reversible setter for halfword bit0. It records timestamps
  at actor `+114` when set and `+118` when cleared, using `12fc8c`, and calls
  `15cc24`. Only two direct executable callers were found: initialization
  `21bb58` passes true and paired teardown `21bc3c` passes false.
- `+40` is an optional **resource handle**, paired with offset `+44`;
  `21c15c..21c1c4` resolves it through the generic resource tables and calls
  `2587bc`. Therefore `+40 != -1` is a binding-presence check, not a numeric
  health comparison. Its specific resource semantics remain unresolved.
- `21c120` checks bit `0x20`, performs actor/squad callbacks, then at
  `21c1e8..21c1f4` sets bit `0x20` and clears bit0. Its direct callers are
  `2483ec` (squad removal wrapper `2483b4`) and `3b5664` (event consumer
  `3b5568`). Removal also invokes it, so this is insufficient to call bit
  `0x20` a death-only flag.
- No comparison against a vitality float was found on these bounded paths.
  No player vitality component offset was applied to NPCs.

A useful future live correlation is to record `U16(actor+0)`, `U32(actor+40)`,
and the exact actor/entity generation handles before and after an independently
confirmed kill. Bit `0x20` is a candidate retirement/lifecycle observation, not
an implemented alive/dead predicate. Check the living idle case and scene
removal as well as death before adopting a filter.

## Provenance and checked scope

Static ELF `.d1/ps3-capture/EBOOT.1.24.elf`, SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Read-only/no-analysis `GhidraDecompileFunction.java` was attempted for
`24540c`/`bee188`, but the current project's save-register helper annotations
truncate those decompilations. Exact PPC instructions were used instead:
`disasm_ppc_elf.py` ranges `24540c..245638`, `21a000..225000`,
`248340..248470`, `3b54c0..3b56c0`, and `15bbd0..15bca0`.
`elf_ppc_refs.py` checked direct callers of `21b054`, `21c120`, and `21bb68`.
This is a bounded negative semantic result, not a complete actor lifecycle RE.
