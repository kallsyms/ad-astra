# 2026-09-18: completed Refinery to Blast corridor audit

Read-only July27 primary-connection audit; no controls or runtime edits.
[Compact receipt](devils-lair-20260918-evidence/refinery-corridor-effects.json).

The current `objective.activate/devils_lair_reach_blast` already includes the
connecting patrol in native8412/body163, alongside objective19/controller3:

| Registry4c63792c family1 | Named squad | Desired member vector | Auth fields12/13 |
| --- | --- | --- | --- |
|54|sq_trash02_fallen01|[1,1,1]|2/0|
|55|sq_trash02_fallen02|[1,1,1]|3/1|
|56|sq_trash02_fallen03|[1]|4/2|

These authoritative records were verified byte-identical in I frame7097 by
the previous exit audit. They are not missing trigger-dependent reinforcements.
There are no further NPC, door, or objective authoritative changes strictly
between8420 and8735. Every S05 record there belongs to owned player12:5 or
scoreboard15:0; the former includes captured character identity/progression,
so wholesale copying would not be an appropriate corridor fix.

All138 C06 batches in the bounded8400..8735 range decode successfully. Native
last patrol reports are55 at8552/sequence26/rawstate2,56 at8604/sequence16/
count0/rawstate2,54 at8656/sequence30/count0/rawstate2. Then frame8731 contains
owned incident2665 with the exact49-byte sensor-reference layout, identifying
`3c3ec728:29:47`, `phase03.obj_s1_phase03_m1._player_trigger`. Native8735
retires objective19 and activates objective23/controllerphase4,0.634692s later.
This establishes a concrete arrival-trigger candidate, not proof that every
patrol clear is a prerequisite. Current runtime instead waits for gameplay-ready
Blast arrival before publishing Walker objectives; that is its documented
conservative scene policy, not evidence that a missing patrol blocks entry.

Native8735 also has an unselected58-byte S05 containing hard-wipe globals
`4786c0e0:34:1`,199bits. Its exact payload is already present in the8770 Blast
initial fixture, and `devilsBlastScene`/`guardianBubbleSnapshot` retains this
global. It therefore is not absent from the current completed admission path.
No additional route encounter, door effect or timed replay is justified here.

Sources: trackedJuly27 traffic.pcap; existing minimized encounter-effects and
private-scenes JSONL under `captures/ps3/analysis/20260918-devils-lair/`.
Decode: strict S05 framing plus `d1-sensor-inspect` and existing incident2665
bit layout. Squad authority fields use analysis ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Verification: complete scoped record inventory, zero C06 decode failures,
exact wipe-record equivalence, JSON parse and diff checks.
