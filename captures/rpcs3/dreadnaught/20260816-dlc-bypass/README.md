# Dreadnaught Node-272 Owned-Content Compatibility Run

This evidence set records the 2026-08-16 server-driven Dreadnaught retry. The
ordinary unlocked Ishtar Collective card remained the client-side carrier;
the server projected `mission_touchdown` (`0x368a1501`) and the active
Activity-node short ID `272` (public activity `0xbe2a2b4d`). No Dreadnaught
Director destination was exposed.

The local RPCS3 profile had only the base NPUB31202 RAP. With the user's
explicit approval for an owned-content compatibility workaround,
`tools/patch_eboot.py --patch-world-transition-dlc-rejection` now applies two
scoped controls: it takes the existing admitted branch at VA `0x0036ea24`,
and a code-cave shim returns true only for runtime account-offer operand
`0x138b` (The Taken King) while preserving the retail evaluator for every
other operand. Patch provenance is in
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.ttk-license-bypass-20260816.patches.json`.

Results:

- `node272-license-bypass-urchin.png` and
  `node272-license-bypass-activity-bap.jsonl`: the same node-272 launch that
  previously showed DLC error `0x17` (`banana`) reached permission error
  `0x18` (`urchin`). This proves that the narrow patch passed the DLC boundary
  while preserving the independent activity-admission check.
- `node272-slot879-value7-urchin.png` and its activity trace: setting actual
  selected-character source slot `879` to `7` did not satisfy admission.
- `node272-level40-slot879-character-select.png` shows the first server level
  projection in the generated roster. The projection was then extended to the
  full p0 `0x30d274d2` character snapshot;
  `node272-character-state-level40-orbit.png` proves that both character select
  and orbit rendered level 40/light 42.
- `node272-ttk-shim-late-level-resend-activity-bap.jsonl` is the activity-side
  trace from the final retry. The activity connection still closed during
  admission, before world transport began.

Static re-analysis of the exact active node-272 record found node offset
`0x10b7c` and native field `+0x48 = 28`. The client obtains a
character-derived scalar through `0x00c38970` and evaluates it against this
field in the permission predicate family. This proves a required scalar of 28,
but not that it is the only failing predicate. PPU breakpoint attempts froze
the emulation clock, so no live per-predicate result is claimed.

Read-only PINE inspection identified that next boundary. `0x00c38970` resolves
the selected character and reads a float from a derived-state array at
`state + 0x4004 + index*4`. In the final run the first four values were
`10.1885557`, `10.1885557`, `8.4`, and `42`; the first two remained raw
`0x41230453` even after the server sent and resent p0 level-40 fields. Static
RE shows that `0x00c34478` rebuilds this array through `0x00c50910` from the
selected inventory/progression model rather than copying the visible p0 level
summary. The late resend therefore did not invalidate or replace the actual
permission input.

The `*-activity-bap.jsonl` files are the activity-connection portions of the
decrypted traces. This is not evidence of a completed Dreadnaught world load;
it records successful arbitrary identity substitution, a passed local TTK
license boundary, and a now-observed derived-character-state boundary.
