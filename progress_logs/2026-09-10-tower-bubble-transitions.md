# Tower bubble transitions, 2026-09-10

## Reference and failure model

Found the requested Amanda/Hangar round trip in
`captures/ps3/traffic/20260616-161919/LOG` and its
`decrypted/decrypted_bap.jsonl`. The recording includes the outbound crossing,
Amanda/ship interaction, and return toward Zavala. The selected-account
connection survives both crossings. The precise frame timeline and schema
model are now in `notes/bubble-transitions.md`.

The v2 server's Tower path selected response fixtures by request kind/ordinal
and selected body matches. There was no live handler for abdication `0x20`,
abandonment `0x19`, or purge `0x1a`. Generic minimal-status/silent fallbacks do
not complete the entity authority handoff. Reusing bootstrap membership on
later polls also cannot describe the new current/requested bubble or advance
the authority epoch for the return trip.

## Implementation

Added a per-session Tower handoff handler ahead of fixture resolution. It
decodes live reference deltas, retains the bootstrap member records, generates
membership revisions, coalesces release masks, and replies with claim/purge
epochs. It takes over at the pre-crossing state-3 update after bootstrap.
The reference-pair response deliberately omits the client's state field,
matching both captured directions. State 2 then emits the reconciled 40-member
array with only the current bubble ready. Recurring Tower polls no longer
reintroduce bootstrap fixture state after takeover.

The codecs use the schema body's leading presence bit. Another key boundary
is the four-byte request selector: despite the old parser's `Trailer` name,
the extra word precedes the schema body. The handler adapts that split locally,
preserving the existing parser and other destination paths.

Scope is the solo Tower global-state fingerprint (five bubbles, 302-byte
carrier, checksum `df967705`). Mission/patrol flows keep their existing path.
The 100 ms mask coalescing delay is a server choice, not a protocol constant.
Unsupported schema extensions are not inferred. No new client patches were
made.

## Automated verification

- Generated short memberships match the tracked capture byte for byte.
- Generated full membership matches frames 1132 and 1460, including all 40
  records and the readiness change in opposite directions.
- The session test activates through the real state-3 request and completes
  two out-and-back trips, including abdication-only returns, mask unions,
  purge replies, changed tokens/contexts, and epochs through 8.
- Scope, unsupported/truncated schema data, member capacity, and leave with
  an already scheduled release callback are covered.
- `go test ./...` passed, including the legacy and v2 packages.
- The focused bubble tests passed under `go test -race` before the final scope
  and leave tests were added; the final race result is recorded below.

## Headless RPCS3 setup

Used `tools/rpcs3ctl.py` with the custom build
`.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app/Contents/MacOS/rpcs3`
and `--headless`, as requested. Enabled the temporary
`/tmp/d1-rpcs3-headless-vulkan-v2` marker. The local split-loopback alias
`127.0.0.2` was absent initially and was added for STUN binding; the two earlier
partial server starts were stopped before retrying.

The baseline ELF was `EBOOT.1.24.signon8443.signedmanifest.elf`, with provenance
in `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`
(SHA-256 `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`).
An initial raw-manifest ELF attempt produced Nightingale against the captured
signed-manifest server; that run is not transition evidence. Its provenance
is `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.

The old-server baseline reached Tower but had severe rendering corruption.
The first patched-server launch used the maintained MoltenVK ICD plus
`D1_RPCS3_FORCE_LEGACY_SHADER_RECOMPILER=1` and
`D1_RPCS3_EMULATE_MVK_PRIMITIVE_RESTART=1`. It reached orbit and the Tower join,
then reported Baboon before crossing-handler activation. Its last normal
authority writes were the initial 13-byte reference and two-byte state 4;
no boundary abdication/purge occurred. This is not a live verdict on the new
handoff. A retry and final verification are recorded below.

Local screenshots, temporary databases, and traces are under
`.d1/runlogs/bubble-transitions-20260910/`. They are working evidence, not
dependencies of the implementation or its tests; the tests use the durable
hardware capture above.

## Earlier takeover after the live retry

The retry reached Tower, then sent a 13-byte requested-reference update
(`a803a2c815ff00000000c40940`). The legacy path left it unanswered. Membership
stayed at revision 6 and the client subsequently reconnected, without ever
reaching the original state-3 takeover condition. This exposed why waiting
until the boundary was too late.

Moved takeover to the first valid current-reference update after the initial
40-member membership (capture 916 after 896). Added exact comparisons for
916→931, 975→977 and 994→995 before the two round trips. All passed. These
preparatory full memberships also establish that superseded pending index 0
must be removed when index 16 is requested, and that the optional request byte
is mirrored in each member's group-0 version (2 then 3). Reconciliation now
keeps only current/requested entries, so the earlier general capacity guard and
its test are superseded by the fixed two-reference construction and capture
tests for replacement. State 3 no longer serves as the activation gate.

The revised implementation passed `go test ./...` and
`go test -race ./v2/internal/bap -run TestTowerBubble -count=1`. The latter now
covers the preparatory sequence and two full round trips, with leave cleanup
and unsupported-input checks. No test is dependent on the local RPCS3 run.

## Sensor snapshot correction

The earlier takeover run accepted the generated membership and continued
keepalives, but remained in Tower fly-in. Comparing its trace with the baseline
showed that intercepting the first current-reference update had removed the
old handler's 10800-byte initial sensor snapshot. The capture also contains a
9127-byte Hangar snapshot at frame 1110 and a 10924-byte returning Plaza
snapshot at 1410. Authority/membership alone are not sufficient.

Added `bubble_sensors.go` to load those two destination snapshots and the
initial Plaza snapshot at 917, project the token, and give every emitted
snapshot a fresh sensor sequence. These streams are explicitly preserved
capture data, not decoded entity serializers. Initial Tower sensor-delta
fixtures are retained while stripping their stale membership/global rows;
after a crossing those Plaza deltas are suppressed. Transport keepalives
continue through the existing BAP path.

Read-only PINE resolution identified the sensor bridge's current vtable entry
as `0x2fcd10`, forwarding through `0x92bba4` and the queued consumer at
`0x92bc40` to `0x1d9440`. Static disassembly of that consumer proves the header:
8-bit replication epoch, optional-map bit, then (when absent) a 32-bit sequence
at bit 9. It checks the epoch against runtime state `+0x11`, sends the sequence
to `0x1da358`, and passes the remaining stream to `0x1df644`. No memory writes
or additional client patches were used.

Expanded the repeated-trip test to require the corresponding sensor snapshot
on initial load and every crossing, comparing bytes after normalizing only
the generated sequence. The sensor-inclusive implementation passed the full
Go suite and focused race check. The final live run is recorded below.

## Idle traffic and final-build verification

The sensor-inclusive retry reached Tower and produced normal `0x06` traffic.
Its requested index-0 update at local frame 456 received the correct full
membership at 457 (revision 7), fixing the previously unanswered request.
That run then reconnected after the scene traffic went quiet. It used the
binary built before the idle-response adjustment.

Activity `0x0f` polls now receive the established six-byte empty sensor update
with a fresh sensor sequence. Added a keepalive assertion after each leg of
the two-round-trip session test. The final source passed `go test ./...` and
`go test -race ./v2/internal/bap -run TestTowerBubble -count=1` again, then was
rebuilt for the last headless run. The earlier quiet-connection run cannot
validate this final branch.

## Final live result

The final binary reached Tower on its first launch after a missed early title
Cross was retried. The activity connection remained open for 474.964 seconds
at the final summary, with no reconnect. It processed the new initial sensor
snapshot at local frame 233, received membership revision 6 at 234, sent the
index-0 preparatory update at 289 and received revision 7 at 290. Walking then
produced the Hangar index-16 request at 364, acknowledged by revision 8 at 365.
Empty sensor replies continued with fresh sequences while walking and idle.

Several short camera/movement attempts were made through remote pad. The
existing renderer corruption obscured most of the route with opaque white
geometry; no `0x20` abdication or `0x1a` purge occurred. Therefore this run
validates join/preload and connection stability only. It does **not** establish
that the destination NPCs appeared or that an actual return crossing completed.
Those transition payloads are covered by the capture-backed handler tests.

Durable, non-secret summary including source hashes:
`progress_logs/2026-09-10-tower-bubble-smoke.json`. Local raw traces and native
screenshots remain working evidence under the run directory described above.

Cleanup completed: RPCS3 reports no running process, the final server PID was
stopped, and the test TCP listeners are closed. The temporary headless marker
was moved to `/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260910-bubble-transitions`.
The loopback alias added for this task was removed, restoring the initial
interface state. Network redirection settings and the custom emulator build
were not changed. No files were committed.
