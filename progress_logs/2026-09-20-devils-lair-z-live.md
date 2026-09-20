# Devils’ Lair Z live trial

Server1a286fb, binary SHA256
`fc061cde51880ba87184d7aea3d9fbf69ed10ee61e9f0818f8211a0e3f31751f`,
custom a3950x headless RPCS3 with PPU/SPU LLVM. EBOOT provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

All three Refinery layers cleared at83kills/9primary/0precision/0deaths.
Fresh reused squad reports and final major clear advanced reach_blast.
The exit route passed in129.94s. Blast approach passed in77.02s and
walker-open-floor in12.94s. Actual super casts and two fired rockets killed
the Walker; fresh4→2 advanced reach_lair without an ordinary kill increment.
The exit route passed in12.36s. No enemy health or mission state was written.
Receipt: `progress_logs/devils-lair-20260918-evidence/z-refinery-walker.json`.

The new Blast-entry route is not fully validated. Early exposed landings
failed standing-height checks while looking steeply down; normal movement
and bounded right-stick leveling restored the strict physics check. Last
landing93.934,-200.468,8.463 already triggered Blast admission and pool
compaction before its post-write check; no blind retry occurred. Fresh same
owner284917770 and new component1614219200 agreed on position/physics in
Blast. Future route should cross from farther back with actual movement.

Lair initialization, guards, Sepiks and results remain pending at this entry.

## Lair admission verified

Full14-hop Lair approach passed167.68s, including the revised normal
South/East boundary crossing. The44 initializer records all have
initial_pending=false/update_pending=false. Fresh client reports admitted
Lair epoch3 and activated sepiks_guards. Read-only squad16 inspection found
three native actor/entity members in the arena. Normal controller movement
passed the upper doorway to(-3.922,-373.814,23.109); persistent Luna
conversation resumed to explore the arena. This validates the stream-start
fix; it does not yet establish guard clear, Sepiks victory or results.
Receipt: `progress_logs/devils-lair-20260918-evidence/lair-z-initial-consumed.json`.
