# Tower departure and migration reference

Source: `captures/ps3/traffic/20260911-214510/traffic.pcap` and its decrypted
BAP/P2P material. Connection numbers here follow the normalized BAP stream
order, starting at zero.

- `guest-teardown.jsonl`: Tower connection 1, peer loss while remote slot 5
  remains world owner. Frames 2084–2186 reset/query/reconcile entity authority.
- `release-request.json`: frame 15953, host C0d with sequence, timestamp and
  the old owner's MAC. The host must send this before its reservation is freed.
- `reservation-release.json`: frame 2086 clears the reserved identity and
  restores empty authority defaults after the invalidation in frame 2084.
- `world-migration.jsonl`: Tower connection 2, frames 15865–15935. Frame 15889
  changes world owner from remote slot 5 to local slot 0, increments the group
  generation, and promotes local role 2 to 3. The activity TCP stream continues.
- `join-result-epochs.json`: server-only 160-byte tails of S04 frames 658 and
  13167. Their root field 7 epochs are 0x6b and 0x7b, immediately preceding
  S2a epochs 0x6c and 0x7c. Client echo/security fields are excluded.

The full keyed P2P decode authenticated 13,659 of 13,659 data packets across
four directional streams. This confirms decoding, not migration by itself;
the BAP world-owner change and continuing connection establish migration.

`v2/internal/bap/tower_retail_recovery_test.go` validates the minimized rows,
authority clear, ownership/claim relationships, and join epoch bit offset.

Reproducing the keyed decode requires the private ignored prerequisite
`.d1/runlogs/strict-transport-20260927/retail-20260911-session-keys.bin`
(SHA256 `f22b7d65cb7559a1710270661fbe0e53700b835c1992676bc4ac273b1f3d9170`).
It is not capture data to include in builds or version control. The strict
codec audit is recorded in
`progress_logs/2026-09-27-strict-transport-handshake.md`.
