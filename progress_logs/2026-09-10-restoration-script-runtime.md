# September 10 — shared Restoration state and JavaScript mission runtime

Built on `1e9dbfc`, preserving the unrelated pre-existing edit to
`notes/client-world-debug-tripwires.md`.

## Protocol findings

Read the June 14 `notes/game-encounter-scripting-spec.md`. Its useful core is a
Go-owned activity instance with disposable/rebindable goja handlers and durable
JSON state, rather than trying to persist a JavaScript VM heap.

Inspected the native schema dispatcher and live registry using the existing
custom headless RPCS3 on `a7950x`, container `d1-bubble-20260910b`. The binary
was `/run/bin/rpcs3`, SHA256
`4e8bd1020965cb16fbced0326bc745af007c7ed02e6309d8744b7ed965cca6cd`.
Game patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new game or emulator patch was needed. Local working disassemblies were
under `.d1/runlogs/restoration-script-runtime/`; durable findings are in
`notes/bap-schema-bitstream.md` and `notes/story-mission-survey.md`.

- Dispatcher `0xe30738`, table `0x1898778`, type-34 descriptor `0x18517f8`,
  function `0xe45604`: reads the schema obtained from `**0x18f0b88`, then
  dynamically decodes its payload at object+0x10. Runtime chain was
  `0x18f0b88 -> 0x1bc9128 -> 0x80800046`.
- `80800046` encodes an optional 32-bit schema handle. Ghost's family-4 report
  has `80802021` (true, biased int32 zero), then `80802a74` (three pairs of
  zero integers, floats 1/0/0). The full sensed sequence is 2 at bit 585.
- Incident schema `8080097d` uses 5-bit event count, 12-bit IDs, optional
  5-bit argument count with uint32 arguments, 9-bit byte length and bytes.
  The observed Ghost IDs are 2934 and 2805; payload lengths 13 and 58.
  Event-specific payload fields remain opaque.
- The earlier Python generic incident attempt was misaligned by a presence
  bit for a zero-count non-array descriptor wrapper. Type 35 also selects
  runtime schemas; its old 64-bit Python fallback is only observation-specific.

Go tests decode the actual reference bytes, reject every truncation, unknown
schema handles and bad padding, and handle coalesced family-4 records. The
adapter never partially applies unsupported mixed-family batches.

## Implementation

`v2/internal/bap/activity.go` owns the two activity sockets, per-role replication
streams and one `game.Instance`. Launch IDs are unique; retransmission of the
same Director context reuses the current launch. New launches retire the old
instance while existing sockets retain their original binding. Third-host and
resume admission remain explicit unsupported cases. The existing server is a
single selected-account server, not a multiplayer membership service.

`v2/internal/game` embeds the event-based Restoration script through goja.
Handlers correlate all three pieces of Ghost evidence, transition once, and
emit named objective commands. Go validates inputs/commands and performs wire
projection. SQLite stores state, seen event IDs, pending output commands and an
append-only revision/event log atomically. Failed sends keep output pending;
network delivery is at least once. Tests cover recovering evidence in a new VM,
revision conflicts, handler/reload deadlines and rollback, duplicate inputs,
wrong role, independent launches and monotonically rebased stream sequences.
The runtime is for trusted repo-authored scripts; it is not an arbitrary-code
memory sandbox. Combat, rewards, async coroutine/timer APIs and automatic
network/process resume are outside this slice.

Capture-backed output serializers use narrow S05 state rows from primary
2642/2646/2652 and secondary 2644, then primary 2840. The loader initially used
a nonexistent per-frame `conn_index` in this hardware file; the fixture test
caught that. It now counts the zero-based `bap_connection` sections. All live
tokens, epochs, contexts and outer sequence numbers are rebased. Membership,
authority handoffs and whole timed request/response exchanges are not replayed
as script commands.

## First live run

RPCS3 PID 101396, server PID 85825, local directory
`.d1/runlogs/restoration-script-runtime/`. Deterministic title/Titan/orbit and
Restoration menu inputs, with the same explicitly documented Amanda/Zavala
quest-bundle bypass because normal vendor interaction was renderer-blocked.
No visual agent was needed for this revisit.

The three measured hops passed in 25.79 seconds. Holding Square for five seconds
produced the same complete Ghost sensed body, followed by six authoritative
state rows and exactly two committed script commands. SQLite reached revision
7 with no pending commands. Navigation mode confirmed **ACCESS COSMODROME
NETWORK**, with the instruction to descend into the tunnels and link Ghost to
the information hub. This corrected the provisional internal name
`find_warp_drive`; the final script uses `access_cosmodrome_network`.

Durable evidence:
- `captures/rpcs3/analysis/20260910-story/restoration-script-transition.json`
- `captures/rpcs3/analysis/20260910-story/restoration-access-network.png`

Measured player position at objective activation remained
`[-79.35233306884766, -653.9296264648438, 6.629633903503418]`, yaw/pitch
`[2.282482862472534, 1.9270316897745943e-7]`. This is the crashed ship, not a
validated landing at the next marker. The initial run continued sending live
activity requests well after the objective changed. Both owned processes were
stopped before the independent verification run.

The first script immediately activates the next objective. The retail capture
waits about 31 seconds between clearing the old marker and activating the next;
scan/dialogue completion scheduling is still not implemented. No combat,
enemy activation, mission completion or reward is claimed by this transition.

## Independent scripted verification

Fresh RPCS3 PID 102985 and a fresh server database/traces under
`.d1/runlogs/restoration-script-verify/`. The checked-in
`tools/input_examples/routes/restoration_ghost_transition.json` passed all four
hops in **100.71 seconds**, including a 60-second dwell after Ghost deployment
and OCR of **ACCESS COSMODROME NETWORK**. Both activity sockets remained open,
with roles 1 and 2 and the same activity instance ID. SQLite revision 7 contains
one correlated interaction, two delivered objective commands and an empty
outbox. The repeated test uses the final observed objective name. Evidence is
included as `fresh_verification` in `restoration-script-transition.json`.

Authored route button holds now allow up to eight seconds, so the known-good
five-second Square hold can be checked in. The visual driver's default remains
four seconds; tests verify both limits. Menus stayed deterministic and this
verification needed no visual-agent turn.

Validation: `go test ./...`; focused `go test -race` for Restoration, shared
story state, decoders, persistence and scripting; all 16 Python tests with
Pillow/NumPy; route validation; `git diff --check`. Both live runs reached the
new objective. Owned emulator/server processes were stopped after preserving
evidence. No generated binary, raw database, private key or full trace was added.
