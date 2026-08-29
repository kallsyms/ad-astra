# 2026-08-16 Dreadnaught DLC Compatibility And Admission Boundary

## Goal

Retry the server-driven Dreadnaught `mission_touchdown` load after determining
whether RPCS3 has a profile ownership switch or usable local Taken King RAP.
The user confirmed ownership of Taken King and explicitly allowed a narrow
EBOOT license-check bypass if the original add-on license could not be found.

## RPCS3 License Finding

The profile contains only the base-game RAP:

```text
dev_hdd0/home/00000001/exdata/
  UP0002-NPUB31202_00-DESTINYTHEGAME01.rap
```

RPCS3 does not expose a generic profile checkbox that manufactures NPDRM DLC
ownership. Its supported UI path installs actual package/RAP/EDAT material,
and its local NPDRM availability path searches for real license data. The live
Destiny run validated the base `destiny.edat` and did not issue a missing Taken
King RAP lookup. Static and live client work instead located D1's expansion
decision in its local `account_offer` state, populated from the platform/local
entitlement path.

## Narrow Client Compatibility Patch

`tools/patch_eboot.py` gained
`--patch-world-transition-dlc-rejection`. It changes only the existing
world-transition admitted/rejected branch:

```text
VA 0x0036ea24
old 41 82 00 1c    beq 0x0036ea40
new 48 00 00 1c    b   0x0036ea40
```

The DLC predicate call is retained, as are the projected activity identity,
permission predicate, resource transition, and completed-identity check. The
patch is deliberately not a general permission or destination bypass.

Source ELF SHA-256:
`0fc5445e090c0ff5f82b69b1dd5ea4da3448e3072e79482ea032709b60bb95fc`

Output ELF SHA-256:
`43713723c5a81345c9720f828cd1a8a2c8447c9831ca1d4a04b93c2884397dfd`

Tracked provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.dlc-bypass-20260816.patches.json`

## Live Runs

All launches retained the ordinary unlocked Ishtar Collective card and used
the server's `-activity-authority-override dreadnaught-touchdown`. That mode
projects `mission_touchdown`, hash `0x368a1501`, and active Activity-node short
ID `272`; it does not unlock or expose Dreadnaught in the Director.

### Baseline Character

With the narrow patch and the baseline level-10 Titan, the same node-272
transition that previously returned DLC error `0x17` (`banana`) returned
permission error `0x18` (`urchin`). The activity BAP connection opened with
the projected identity. This is a clean positive result for the DLC branch and
a clean negative result for the independent admission branch.

### Direct Requirement Slot

The debug selected-character projection set actual source slot `879` to `7`.
The client accepted the row but node 272 still returned `urchin`. The direct
slot is insufficient by itself for activity admission, matching its earlier
failure to materialize the Dreadnaught Director destination.

### Roster Level 40

The server was restarted with `-roster-level-override 40`, retaining source
slot `879 = 7`. Character select rendered the Titan as level 40, but orbit
continued to display the actual level 10 and launch again returned `urchin`.
The existing roster override is presentation data and does not feed the
admission consumer.

Durable screenshots and activity traces are under
`captures/rpcs3/dreadnaught/20260816-dlc-bypass/`.

## Static Admission Result

The permission caller `0x0046db2c` obtains a character-derived scalar through
`0x00c38970`, then calls `0x00c36d4c`. That evaluator applies:

- scalar/rank predicate `0x00c39ecc`;
- possibility predicate `0x00c39a94`;
- requirements predicate `0x00c3987c`.

The exact active node-272 record is index `0x8f0`, node offset `0x10b7c`,
public hash `0xbe2a2b4d`, and native `node+0x48 = 0x0000001c` (28).
`0x00c39ecc` compares the character-derived scalar against activity field
`+0x48` through `0x00c38d10`. This establishes an exact required scalar of 28
for the corrected Dreadnaught node.

Attempts to record individual predicate results with the RPCS3 GDB preset were
not usable: arming a PPU breakpoint stops the emulation clock in this custom
build, including when attached immediately before launch. This matches the
known debugger limitation recorded in
`progress_logs/2026-06-24-quest-character-load-encoding.md`. Therefore the
required value 28 is a static result; this run does not claim that the scalar
predicate is the only failure.

## Current Boundary

The Taken King compatibility branch is no longer the immediate blocker in the
patched owner test. The next server task is to identify and project the actual
selected-character progression/admission scalar read through `0x00c38970`.
Changing presentation roster level or the obvious direct requirement slot is
not enough. Possibility and requirement predicate inputs should remain intact
until they can be observed independently.

## Cleanup And Verification

The test server and RPCS3 process were stopped. The installed RPCS3
`EBOOT.BIN` was restored from the pre-run backup and verified at SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
The temporary RPCS3 GDB setting was restored to empty, and the headless Vulkan
marker was disabled as
`/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260816-dreadnaught-dlc`.

Verification completed successfully:

```text
python3 -m py_compile tools/patch_eboot.py
python3 -m unittest tools/test_augment_content_manifest.py  # 4 passed
go test ./...                                               # passed
git diff --check                                            # passed
```

## Addendum: TTK-Specific Shim And Live Derived-Level Boundary

The later user-authorized retry kept the branch bypass above and added a
narrow hook at `0x00c5be34`, the common runtime-unlock evaluator. A code-cave
shim at `0x010d8ec0` returns true only for operand `0x138b` (The Taken King)
and branches back to the original evaluator for every other operand. The
durable combined manifest is:

`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest.ttk-license-bypass-20260816.patches.json`

This was required because the Dreadnaught patrol requirement graph evaluates
the same TTK operand again after the outer DLC branch. The RPCS3 profile still
contained only the base NPUB31202 RAP; no generic owned-DLC profile flag was
found.

The server's level projection was extended from the generated roster to the
full p0 `0x30d274d2/0x200000000ef35ec8` character row. Schema
`0x80801954 -> 0x80801755` puts the integer and two fractional level values at
bits `0x14a`, `0x16b`, and `0x18c`. Rewriting them to 40 made the client render
level 40/light 42 in both character select and orbit. The node-272 activity
still closed during admission.

Read-only PINE inspection then found the actual value used by
`0x00c38970`. The global selected-character service resolved a derived state
at `0x600a1b98`; its first four floats at `state+0x4004` were:

```text
0x600a5b9c  0x41230453  10.1885557
0x600a5ba0  0x41230453  10.1885557
0x600a5ba4  0x41066666   8.4
0x600a5ba8  0x42280000  42.0
```

The first value exactly matches the original capture's fractional level. A
temporary diagnostic resent the rewritten full p0 row from the main session
immediately after the activity's first selected-account response. The resend
was logged and carried level 40, but the memory array remained byte-identical
and the activity connection closed. The temporary resend hook was reverted.

Static follow-up explains why direct summary mutation failed. `0x00c38970`
selects a short index, obtains the derived state through `0x00c3467c`, and
loads `state+0x4004+index*4`. Rebuild helper `0x00c34478` calls `0x00c50910`
over the selected-character inventory/progression model and static investment
rows before publishing the derived array. The full selected-character
`0xeb4b8439` row contains the corresponding large model; its nested block at
runtime offset `+0x2900` is a 16-entry table with 11 active records, not a
single serialized character-level scalar. The next server-side task is to map
the coherent progression/item inputs to `0x00c50910` (not keep resending the
p0 summary).

Durable evidence was added under
`captures/rpcs3/dreadnaught/20260816-dlc-bypass/`, including the orbit
level-40 render and the final activity-side trace. No Dreadnaught world or UI
render occurred; arbitrary activity identity and the TTK license boundary are
working, but derived character admission remains unresolved.

Final cleanup for the combined-shim run restored the installed RPCS3 EBOOT to
SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
left `Core: GDB Server` empty, and disabled the run marker as
`/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260816-dreadnaught-ttk-derived-cache`.
RPCS3 and the temporary v2 server were both stopped. The same Go, Python, and
diff verification listed above passed again after the addendum changes.

## 2026-08-18 Correction: Invalid Static Progression Attribution

The live memory observation in the addendum above remains valid: a derived
array existed at `0x600a1b98 + 0x4004` and did not change after resending the
rewritten p0 row. The static explanation attached to it is invalid.

Rechecking the real 1.24 EBOOT shows that `0x00c34478`, `0x00c3467c`,
`0x00c38970`, `0x00c36d4c`, `0x00c39ecc`, and `0x00c50910` are in CRI
movie/audio middleware, not Destiny character progression or activity
admission logic. Do not use those addresses as evidence for a progression
rebuild chain, scalar/rank evaluator, or the meaning of the observed array.
The Dreadnaught load still failed after the visible level rewrite, but the
actual admission evaluator and source of the derived array remain unresolved.
