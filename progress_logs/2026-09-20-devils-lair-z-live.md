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

## Guard clear and Lair checkpoint

Persistent Luna found the covered southwest path and grated descent but aimed
above the Dregs and misreported the visible Sepiks name as mission advancement.
Server phase remained sepiks_guards; no kills were credited until root walked
down the ramp and used three close Striker casts. All10guards cleared, total
93kills/9primary/0deaths, advancing sepiks. Measured player landings now form
`tools/input_examples/routes/devils_lair_guard_approach.json`.

Stopped bounded assistance before deliberate fall. Initial fall attempts were
read-only rejected due steep/flinching camera posture; after backing away,
strict physics validation passed. One guarded z=-100 write caused real death;
its post-write check rejected the now non-playable death camera, so no retry.
First-person recovery occurred at(-6.290,-335.114,18.431), new owner1190887595,
epoch4/sepiks_guards,93kills/9primary/1death and interrupted=false. No sensor
or stats writes. Receipt: `progress_logs/devils-lair-20260918-evidence/lair-z-recovery.json`.
Arena-route replay and final boss/results are still in progress.

## Fast guard clear and second reset limits

Guard approach first7hops replayed. Arena-floor relocation applied, then the
post-write posture check failed under fire; fresh same-owner observation
verified the landing, and normal movement/supers killed all10respawned guards.
Total103kills/1death, but fallen02/04 stayed uncleared: same-packet3+positive
population then explicit0/2 was excluded for Lair guards. Fixed in c36e9e9
with exact Z regression, not yet installed live.

A second deliberate fall recorded death2; this time the client remained on
a black loading screen and state stayed interrupted at epoch4. Server at
14:21:47.732UTC rejected unsupported checkpoint extra state. Investigation
is ongoing; one successful reset does not establish repeated-reset support.

## Corrections and AA build

Repeated reset decoded as Extra schema80800c21 phase1/opaque field1=2;
Goal's separate reference byte remained1. Fixed in cdbd3f0 by latching and
echoing Extra's byte alongside its counter, with within-operation stability.
No guessed enum or monotonic increment policy. Exact Z regression and full
BAP15.686s/game1.936s pass. See
`progress_logs/2026-09-20-checkpoint-repeat-extra-scalar.md`.

Fresh AA installs cdbd3f0 production, including guard population fixc36e9e9.
Binary SHA256`42d65582e59d83f01cae149097d928e0b5777337643dce4b0c4ec631b2655691`
was verified after streaming from a7950x RAM to the isolated a3950x container.
Both PPU/SPU remain LLVM. Z emulator/helpers and trace mirror were stopped;
DB backed up, trace losslessly compressed and verified, completed screenshots
checksum-archived remotely. AA end-to-end verification is ongoing.
