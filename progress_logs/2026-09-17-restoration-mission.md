# 2026-09-17 Restoration implementation and live verification

Dedicated worktree `work/restoration-20260917`; exclusive emulator container
`a7950x:d1-tower-pair-2-20260913`. Local server bound to 192.168.1.196 ports
8080/8443/10000/30001 and UDP 3478/3074. Other agents use separate hosts,
processes and databases. Shared captures are read-only.

Used the RPCS3 control skill and `tools/rpcs3ctl.py`. Custom emulator is
`/run/guardian-full-20260916/cycle-l/rpcs3`, SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`.
Runtime log confirms both PPU and SPU Recompiler (LLVM). Game provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay client patches, NPC-health edits or completion-flag memory writes.

Walkthrough consulted:
https://www.gamerguides.com/destiny/guide/walkthrough/earth/restoration
The authored mission sequence is ship scan, network scan, Dock 13 Fallen,
Riksis and support, Warp Drive/results.

Package extraction merged read-only base and update package roots before
following the Restoration scenario, scene/resource roots, placed objects and
configuration tags. A base-only initial extraction was stale; replaced only
private extracted tags with current update versions. Final catalog extraction
has zero missing dependencies. Warmind's separate scenario was also exported
for its assigned agent. No raw package assets are committed.

Implemented the named objective/encounter adapter and native private Dock
admission. The hardware progression test consumes real Ghost incidents and
squad state reports sorted by captured frame order. It validates completion at
5315 after the final supporting Vandal group, not at Riksis death 5133.
Shared reward integration comes from the parent: 1800 mission XP, history42,
activity163/value2, Scoutmail arms and Calcutta-LR1 special weapon staged until
Continue; a matching owned quest can separately advance for 500 XP.

Live run A cloned the previous Titan demo DB through SQLite backup. The
client reached Earth Director but showed gray mission nodes. Run B uses a
fresh explicit tower-solo-gold seed, level40 test progression and the normal
Flashbang upgrade/tutorial sequence. No native history or eligibility flags
were changed. The fresh demo has identical native history to the original
clone. Gray mission nodes remain after all tutorial overlays are cleared;
parent is investigating normal Tower quest prerequisites. This is not live
mission-completion evidence.

Experimental package initialization builds all 96 Dock scene sensors with
constructor defaults, one typed trigger annotation and retained instance
values. Native admission contains 100 sensors and an authority map; the four
extra sensors are resident timer/response state. Baseline still uses captured
initial values, and the generated candidate is not yet activated live.

Follow-up: complete `go test ./v2/internal/game ./v2/internal/bap
./v2/internal/db` passes after adding a real owned Store to the old story
socket test and updating the shared Warmind reward expectation. Explicit
Restoration combat permission now permits the measured Riksis award of 250;
the shared classifier verifies all 22 retail kills total 850 combat XP.

The old `/debug/events` route returned HTTP404 and applied no bundle. An
isolated, backed-up prerequisite comparison instead changes only native
character history entries154/691 from1 to3, matching Amanda/Zavala evidence.
These are test prerequisites, not normal quest-completion proof. Run C uses
the same DB, updated mission binary, and confirmed PPU/SPU LLVM. The exact
edit is recorded in `progress_logs/restoration-20260917-evidence/prerequisite-history-test.json`.

Character-history-only comparison did not restore Director nodes. Restored
154/691 to1. Run D temporarily preserves account investment field10 in the
local login sanitizer, leaving all character history unchanged. This is an
uncommitted diagnostic; it will be reverted after the comparison.

The generated Dock candidate now retains only currently provided globals
that are declared by the same scenario. The four extra native keys resolve
to `obj_placement_ch4_m03._object_filter`,
`amb_hive_small_cave01._respawn_timer`,
`amb_fallen_snowyhall01._respawn_timer`, and
`wave_encounter_fallen_blast_transition._respawn_timer`. The complete candidate
is96 records without retained residents, or100 with those four; no neighboring
local placements are initialized. Constructor-only candidate is1096 bytes,
versus9588 for native admission with current state and authority header.
