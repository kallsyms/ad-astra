# A Guardian Rises protocol references

`reassembled-through-first-weapon.jsonl` is a bounded, corrected derivative of
`captures/ps3/traffic/20260528-235922/traffic.pcap` and its `https_flows.jsonl`.
It retains connections 0 and 1, through zero-based pcap frame 1240 inclusive.
Frame orders remain references into that original pcap.

Regenerate with `tools/ps3_decrypt_capture.py`, then retain the two connections
and the frame-order bound. The September 11 TCP-overlap correction is required:
the historical `decrypted/decrypted_bap.jsonl` silently truncated intro server
traffic at stream offset 30349. Full reassembly recovers 655 S09 messages on
connection 1 (before bounding this extract), versus 32 in the old derivative.
The original derivative is preserved, not treated as complete ground truth.
Frame timestamps use receipt of the complete TCP prefix through the frame end;
wire offsets break ties. Sorting only by the first-byte packet timestamp can
put contexts out of order when TCP segments arrive out of order.

This extract includes captured protocol data, not capture keys or game binaries.

`reassembled-full-mission.jsonl` uses the same corrected reassembly, retaining
frame rows from connections 0 and 1 through frame 3500. This covers the Breach,
Divide, Dock 13, ship departure, results, and the deferred Arcadia Class Jumpship inventory
transfer. Connection indices are explicit on each row; connection headers are
omitted. The underlying capture and frame numbering are unchanged. Regenerate
with `tools/ps3_decrypt_capture.py` before applying that connection/frame filter.
This extends the available protocol reference; it is not itself evidence that
the private server can complete the mission.

`waypoint-targets.json` is the compact output of the existing family-32
waypoint decoder for this bounded capture. It preserves three nonempty marker
target changes and one clearing update. These are server marker coordinates,
not safe player teleport landing coordinates; 39 other family-32 deltas are
explicitly unsupported by that decoder.

`trigger-volumes.json` contains separately derived package metadata from the
PS3 1.24 Cosmodrome activity package, not captured player positions. Breach
definition `80cb8215` has 240-byte volume records starting at `0x880`; Divide
definition `80cb8423` starts at `0x7a0`. A record's relative name pointer is at
`+0`, condition ID at `+12` (low16), and XYZ bounds at `+0xa0/+0xb0` (big-endian
floats). Divide sensor resources `80cb842b..80cb8434` associate their family29
IDs with those family58 conditions. Bounds enclose polygon volumes: they are
navigation clues, not guaranteed safe landing points or exact inside tests.

`mission-waypoints.json` extends the family32 field8 marker-target analysis
through Dock13 and the ship. Marker targets remain distinct from the measured
player poses in `tools/input_examples/routes/guardian_complete.json`.

`divide-dropship-auth.json` records the family2 vehicle and family1 NPC command
fields involved in the two Divide troop deployments. These records include
the sensor wrapper's reset/presence bits; they are not bare auth-schema blobs.
The matching live reports and server responses are documented in
`notes/guardian-intro.md` and tested against this full-mission extract.

`ship-movie-events.jsonl` contains only full-mission frames3375,3390,3393:
movie29 started, ended and retired. The automated completion verifier uses
these exact C12 observations as its offline lifecycle test.

`reassembled-city-arrival.jsonl` is the adjacent, separate activity from the
same corrected reassembly. It retains connection2 frame rows and connection0
frames3480..3825, with explicit connection indices and no connection headers
or capture keys. It covers public activity1856964953, its two City arrival
movies, and the following Tower selection. This reference is retained for the
remaining arrival implementation; it is not used as a server replay fixture.
