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
