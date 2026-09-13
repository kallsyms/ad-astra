# 2026-09-11: PS3 Spinmetal pickup and paired emulator locations

User found and collected Spinmetal on PS3, then positioned the emulator at
corresponding spots. Read-only screenshots, camera and guarded actor snapshots
were taken without controller inputs or memory writes. User retains VNC control;
X server/emulator and the separate PS3 capture remain running.

The deployment directory `.d1/runlogs/ps3-p2p-capture-20260911-192616`
points to actual capture `captures/ps3/traffic/20260911-192704/`.
PS3 provenance is
`progress_logs/patch_manifests/ps3-capture-update-ca/EBOOT.1.24.ca.p2p-keylog-20260911.patches.json`.
RPCS3 provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
A copy of the live PCAP at Unix 1789181829.095381 had one incomplete trailing
byte; a separate complete-record copy excluded it, without altering the active
capture. Existing decryption tooling decoded 4202 BAP frame records. Session
secrets and full temporary output remain ignored.

## Locations

Under `captures/rpcs3/analysis/20260911-collection/`, paired JSON/PNG files:

- `mothyards-spinmetal-ps3-reference`: rusty metal panels, root
  (-277.603577,-685.633667,7.413209), yaw/pitch (3.683840,0.416117).
- `mothyards-spinmetal-ps3-reference-02`: rusty cargo truck, root
  (-371.199188,-718.945374,-0.690481), yaw/pitch (3.738956,0.406971).

Neither emulator view has a recognized Spinmetal node/harvest prompt. These
are player-root and view references, not exact resource-object coordinates.
`tools/input_examples/routes/cosmodrome_patrol_ps3_spinmetal.json` appends both
to the previously verified native entry. All four hops pass format validation;
the complete route has not been replayed and makes no harvest assertion.

## First pickup window

The user reported collection roughly two minutes before their follow-up and
suggested checking the preceding 20 seconds because the node glowed strongly.
A correlated candidate at local time 19:54:11.449089, connection 4/frame 6696,
is C12 with events [1504,2677]. Main connection 0/frame 6697 at
19:54:11.587309 follows 138.220 ms later with a 296-byte 0x7b update, containing
one p4 eb4b8439 selected-character child (255 bytes). No 0x0259 generated
request was observed in this time window. C12 event 2280 follows at frame 6702;
its role here is not assigned.

The existing static schema decoder consumes the 255-byte child with one pad
bit remaining. In root.0.3.1[9], field 2 becomes 14 and field 3 becomes 363.
The earlier full character row (frame 993) has compact kind 1594/0x063a,
runtime key zero, field 2 = 13, field 3 = 362. This is consistent with one
stackable material being added, but the compact-kind name and quantity-field
semantics have not been independently mapped in this pass. No new 0eb6ac38
runtime-item row accompanies the pickup update. Do not conflate it with the
generic loot-component 0x0259 path from the earlier static trace.

Within the 20 seconds before that candidate, connection 4/frame 6633 at
19:54:01.476992 contains two S05 updates: a2f66e1a/3/24 (74 bits) and
 a2f66e1a/3/21 (67 bits). A C06 beginning with a2f66e1a/3/21 follows at
19:54:01.903703. Primary connection 2/frame 6631 at 19:54:00.683308 also
updates bdf3e29c/17/30. These are temporal candidates only: no spawn/glow
meaning has been established. Other reports in the window include numerous
C06 first identifiers from a2f66e1a and 358ebae1, plus regular time-like S05
updates. C06 payloads are not fully decoded by the first-identifier helper.

Small durable wire evidence:
`captures/ps3/analysis/20260911-spinmetal/pickup-and-preceding-sensors.json`.
It retains the incident envelopes, candidate sensor bodies, and character
update with explicit interpretation limits. The active capture was not
stopped or modified; no P2P/session-key retrieval was needed for this BAP
comparison. No inference of world-server authority is made from seeing no
other players. No server behavior, game binary, or emulator configuration
was changed in this observation pass.
