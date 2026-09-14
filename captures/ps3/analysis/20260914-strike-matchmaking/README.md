# Devils' Lair matchmaking references

`devils-lair-startup.jsonl` is a bounded decrypted BAP extract from
`captures/ps3/traffic/20260729-221514/traffic.pcap`, decrypted with that run's
HTTPS log using `tools/ps3_decrypt_capture.py`. It retains connection indices,
timestamps, frame orders, message IDs, contexts, and payloads. It excludes
HTTPS authentication exchanges and the rest of the play session.
Main C10/S11 handoff messages are included so the timing can also be reproduced
directly from this extract.

Selection frame1649 is The Devils' Lair, level8/Normal:
activity hash4227723344, activity-type hash4110605575. Main connection0 has
the search; activity connections2/3 bootstrap the private strike and public
Rocketyard. Selected-account fixture definitions in `v2/internal/bap/strike.go`
name the exact request/response anchors. No combat or completion script is
replayed from this extract.

`search-timing.json` compares this attempt with
`captures/ps3/traffic/20260727-105633/traffic.pcap` (selection934). Both proceed
to main C10 handoff60.562seconds after selection, without another player.
Search poll timing differs, but both use the same sixty-second configuration.
The peer-bearing responses in these attempts name the capturing player itself;
they are not evidence of a successfully matchmade fireteam.

Reproduce the timing summary after decryption:

```sh
python3 tools/analyze_strike_matchmaking.py path/to/decrypted_bap.jsonl
```

Response field3.field2 varies100/200/300/400 between these captures. Its exact
semantics remain unresolved; do not interpret it as a joined-player count.
