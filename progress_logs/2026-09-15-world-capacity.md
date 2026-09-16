# September 15: world-capacity audit and enforcement

The requested cap had not been implemented for shared Tower discovery. It used
one registry pointer and admitted unlimited main sessions; native reservations
only failed after exhausting twenty schema slots. Strike matchmaking and native
admission already used three-player bounds. Other destination launch paths were
account-isolated, not public pools.

Read the existing admission/migration handlers and tests. Inspected the local
Bungie manifest's `DestinyActivityDefinition.maxPlayers` and joined the active
PS3 Activity index: Tower 16, Vestian Outpost 9, Patrol Cosmodrome 3 (fireteam,
not public-world population), Devils' Lair 3. A direct first-128-byte scan of
337 joined package node headers did not identify a common max-player field.
The durable derived input record is
`captures/ps3/analysis/20260915-world-capacity/activity-limits.json`; it contains
input SHA-256 hashes, package indices and representative manifest fields.

Implemented an ordered Tower room pool with atomic Director admission. The
seventeenth player creates a new world. Retries remain bound to their existing
room, disconnected native reservations remain counted until release, and
retirement removes just the corresponding room. The native reservation builder
now enforces the gameplay limit independently of its twenty-slot schema and
deduplicates identities within a batch. A shared world-capacity policy records
Tower/fallback 16 and Reef/patrol 9; the latter destinations remain solo today.

Tests exercise sequential and concurrent overflow, native reservation limits,
duplicate requests, slot release/reuse, migrated host slots and multi-world
retirement. Current findings, source links and scope are in
`notes/world-capacity.md`. No client patch or emulator modification was needed.

Validation passed: `go test ./...`,
`go test -race ./v2/internal/bap -run 'Tower|WorldPlayerLimits|StrikeReservation'`,
staticcheck v0.8.1 for `./v2/internal/bap`, and `git diff --check`.
