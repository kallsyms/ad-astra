# Read-only sensor inspection CLI — 2026-09-18

Added `v2/cmd/d1-sensor-inspect` using the same exported selected-account
request parser and strict sensed-record decoder as BAP. This replaces temporary
in-package audit tests for saved/live JSONL inspection; it does not change
protocol support, running servers, emulator state, or mission policy.

Example:

```sh
go run ./v2/cmd/d1-sensor-inspect -input <decrypted_bap.jsonl> \
  -conn 1 -key 85639451 -variant 1 -index 16 -native-field 7 -history
```

The output identifies the exact last matching raw observation per connection
and full sensor key, with frame order, timestamp, sequence, source line, and
record index. Optional history ignores sequence-only changes. Optional field
presence filtering avoids replacing a known value with a later sparse record
that omits it. There is no reconstructed state, lifetime inference, or sequence
maximum. Ordering uses frame order, timestamp, source line, then record index;
missing ordering values sort first. Failed batches never contribute partial
records, and record filters cannot conceal batch failures. Incomplete final
JSON writes are diagnosed while complete earlier rows remain available.

Validation:

- `go test ./v2/cmd/d1-sensor-inspect -count=1`: pass. Native fixture58431,
  connection/record/field filters, provenance, ordering and sequence reset,
  sparse absence, unknown dynamic schema after37 otherwise valid records,
  malformed/truncated envelopes and JSON, incomplete final JSON, valid JSON
  without newline, read errors, row size limit, and CLI flags are covered.
- Staticcheck0.8.1 on the new command package: pass.
- June16 hardware trace
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, connection13:
  1,253 sensed batches decoded, zero failures. Squad `85639451:1:16` last field7
  observation is frame58735, timestamp1781654425.509019, sequence29, raw value2.
- Read-only N2 live trace snapshot: connection1 had1,701 sensed batches, zero
  failures. Same squad last field7 observation is frame6025,
  timestamp1789725401.8666975, sequence51, raw value2. There were51 matching raw
  observations and19 changes ignoring sequence. This agrees with the earlier
  bounded reinforcement-clear audit and includes the previously unsupported
  initial array value batch now covered by the shared decoder.

Usage and diagnostic exit behavior are documented in `tools/README.md`. No raw
live trace or identity material is included in this commit.


## Direction-filter follow-up — 2026-09-18

Explicit frame directions other than `client_to_server` are now ignored before
counting or decoding ID8 frames. Missing direction remains accepted for legacy
fixtures. A focused test covers server ID8 with an invalid payload, unknown and
empty explicit directions, a genuine client frame, and a legacy frame without
direction; only the latter two count or decode. No other inspection semantics
changed.
