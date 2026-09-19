# 2026-09-18 — P checkpoint ordering and player reset

P runs server00ad3cf. Its owned primary completed C11 unload at1720
(ordinal−1), new C11 at1734 (ordinal19), and reacquired scene1737. It reported
Extra3 at1740; server1741 acknowledged Load2/phase0 at revision24, and client1742
acknowledged revision24. Client1745 then reported Extra4 while the adapter was
still at step4 awaiting a fresh player C06. This triggered the first primary
error at00:53:39.681Z: `out-of-order checkpoint phase: step=4 extra=4 goal=0`.
Later public-host admission errors followed this disconnect, not its cause.

The compact exact primary C15 receipts are
`v2/internal/bap/testdata/devils_lair_p_checkpoint_authority.json`, extracted
from the local decrypted P trace. They retain frame/time/schema metadata only.
The same client binary is documented by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new remote control or writes were performed in this audit.

The planner now admits this early Extra4 only after a delivered Extra3 ready
acknowledgement, with the same operation counter, scene/reference and generation
guards. It retains/acknowledges Extra4 while keeping Load2 and never dispatching
retry without player admission. Once the player is ready, it emits the ordered
Load3 → generated player/controller resume → Load4. Actual serialized response
order is covered in session tests, not just planner action order.

There is **no C06 after the reacquired reset1737 in P before the failure**.
The last C06,1717, contains NPC reports after the first reset1711; neither reset
is followed by a fresh player-core report. Thus this ordering correction alone is
not a claim to resolve the absent first-player report. O likewise lacked a fresh
player report. The separate sensed-reset branch of native S05 is being checked.

## Same-session sensed reset — static proof and generated implementation

The S05 consumer at `1df7b0` keeps authority and sensed reset branches separate.
It loads the authority schema from sensor+0x0c (`1df7c4`) and sensed schema from
sensor+0x08 (`1df7cc`). The authority reset uses buffer accessor `1de520` and
constructor dispatcher `1dbcbc` at `1df818`. At `1df88c` an absent sensed branch
jumps to `1df950`, bypassing its reset entirely. The present branch reads a
separate flag at `1df8a0` (stored at sensor+0x16; meaning unresolved), then a
sensed-reset bit at `1df8ac`. It obtains the sensed buffer via `1de558`, resets
it through `1dbcbc` at `1df8e8`, optionally reads schema data via `1db34c` at
`1df920`, and installs its separately transmitted sequence at `1df93c/1df940`.
Thus the prior 244-bit authority-only reset cannot initialize an existing
player's sensed state or sequence.

Static provenance: local `EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, described by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Reproduce the bounded range with
`uv run --offline --with capstone tools/disasm_ppc_elf.py <ELF> 0x1df7b0 0x1df9f0`.

July27 primary9799 and9839 supply exactly520 bits for both owned and empty
player slots:243 authority bits, sensed-present1, separate flag0, sensed-reset1,
body-present1,241 schema bits and sequence0 (32 bits). Schema80802c30's neutral
sensed value is identical in both slots: root0 invalid ordinal/811c9dc5/core05;
root1 empty adjustments, zero level/flags; root2 zero character/member, team0,
empty object tokens; root3 false/zero; root4 invalid. These values are encoded
field-by-field. No captured player identity, dead core, position or NPC sense
is reused. The live character key remains only in the owned authority slot.
The existing244-bit resume remains authority-only, preserving the fresh client
report that its admission gate requires.

Exact full520-bit native comparisons cover both player kinds; generated-roster
tests cover alternate live identity, zero sensed identity/sequence, current
statistics and all16 slots. Session tests also preserve Load3 → resume → Load4
serialization with buffered Extra4. This is an evidence-backed reset correction;
no new live checkpoint recovery is claimed by these tests.
