# Tower admission and reservation excerpts

`tower-admission.jsonl` contains selected-account rows from
`captures/ps3/traffic/20260911-214510/traffic.pcap`, decrypted using that
capture's SignOn HTTPS log. Connection 1 is the occupied Tower join, frames
through 1400; connection 4 is the later solo Tower, frames through 24530.
The capture's LOG distinguishes those visits. The separately captured P2P keys
were not copied into this extract.

`peer-reservation.jsonl` contains frames 1256 and 1283 from
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`.
The host requests a reservation for one 40-byte identity; the response mirrors
it into membership slot 1 and changes the second 20-bit mask to 3. The adjacent
authority update changes identity field 7 and is coalesced into that response.

These are codec/admission evidence, not a complete replay script. The Go tests
round-trip every extracted membership byte-for-byte and compare the reserved
identity against the server's slot update.

`player-readiness.json` isolates the first guest player sensor, its C06 sense,
and the matching S05 auth response (frames1291/1317/1335). `common-players.json`
contains frame1291's common activity player vector. Both come from the same
September11 occupied Tower connection; they contain no session decryption keys.
