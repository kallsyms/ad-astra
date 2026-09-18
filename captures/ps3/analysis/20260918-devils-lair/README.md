# Devils' Lair encounter research fixtures

`refinery-transition.jsonl` is a bounded BAP extract from tracked hardware
capture `captures/ps3/traffic/20260729-221514/traffic.pcap`, decrypted using the
existing capture tooling. It retains only selected-account requests/responses
at the eight explicitly named primary/public-source transition anchors in
`v2/internal/bap/devils_lair_travel.go`. Original connection indices2/3, frame
orders, contexts and payloads are preserved; no HTTPS authentication exchanges
are included. Native scene2396 initializes the private Refinery and scene2386
releases the public-source residency. Live ownership masks, peer identity,
request generations and stream counters are synthesized by the private travel
adapter, not replayed as player actions.

This does not establish later strike completion, Sepiks state or checkpoint
policy. See `progress_logs/2026-09-19-strike-authored-map.md` for coverage limits.

`private-scenes.jsonl` preserves July27 primary connection1 frame8770's first
Blast S05 only (11983-byte body), from `captures/ps3/traffic/20260727-105633/traffic.pcap`.
The runtime strips ownership headers, previous encounter registries and player
state/statistics before applying the 23 captured Blast locals (matching the authored registry). This is a first-entry
snapshot, not a recording of a completed Walker or Sepiks encounter.
