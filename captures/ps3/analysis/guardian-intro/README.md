# A Guardian Rises through the first weapon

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

`waypoint-targets.json` is the compact output of the existing family-32
waypoint decoder for this bounded capture. It preserves three nonempty marker
target changes and one clearing update. These are server marker coordinates,
not safe player teleport landing coordinates; 39 other family-32 deltas are
explicitly unsupported by that decoder.
