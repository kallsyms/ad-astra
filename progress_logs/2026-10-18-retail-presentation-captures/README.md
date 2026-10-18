# Independent retail presentation evidence — 2026-10-18

This is an extraction and provenance record. Runtime case acceptance belongs to
the [capture regression workers](../2026-10-18-presentation-capture-regressions/README.md),
not the exporter. Expected observations come from original hardware recordings;
no mission implementation supplies expected values.

The inventory covers all 74 metadata-bearing capture directories and all 73
available tracked pcaps. Thirty-eight explicitly `custom-server` runs are
excluded from retail oracles. Of 36 original proxy candidates, 35 pcaps were
reassembled and decrypted with the current capture tool: 30 have original
public BAP server connections, five contain no decoded BAP evidence. The
remaining candidate, `20260911-192704`, has metadata/HTTPS material but no
tracked pcap. Its missing source is not treated as silence.

Strict S05/F5 parsing found **15,780 authority observations with zero decode
failures** across those 35 derivatives. This count includes cold states,
refreshes and repeated lifetimes; it is not a count of lines, triggers, or
passing runtime cases. Fourteen gameplay mission kinds have usable scoped F5
evidence. Tower/Reef, patrol and cinematic-only selections are listed separately
and do not inflate that denominator.

The compact artifacts serve different purposes:

- [capture-inventory.json](capture-inventory.json) records every candidate or
  exclusion, metadata/pcap/derivative hashes, original public server endpoints,
  Director selections and per-connection registry ranges.
- [activity-coverage.md](activity-coverage.md) and
  [activity-coverage.json](activity-coverage.json) map the 14 mission kinds to
  exact recordings, primary output connections, original-input availability,
  bounded fixtures and worker-owned runtime status.
- [ordered-f5-observations.json.gz](ordered-f5-observations.json.gz) preserves
  every decoded F5 observation and the original stream/lifetime boundaries.
  It has no full capture/media/transcript or implementation-derived expectation.
- [bracket-specifications.json](bracket-specifications.json) contains capture
  coordinates used to select the bounded original-byte fixtures in
  [v2/internal/bap/testdata/retail-presentation](../../v2/internal/bap/testdata/retail-presentation/).
  The fixture corpus currently has eight files and 25 segments. Some segments
  are deliberately output oracles with an unresolved causal producer.
- [validation.json](validation.json) pins tool, test, specification and fixture
  hashes plus the focused checks. The coordinator owns coherent integration.

Each fixture source pins both the original pcap and the corrected decrypted
JSONL digest. `derived:<run>/corrected-decrypted_bap.jsonl` is a reproducible
derivative identifier, not a tracked file. Recreate it with
`tools/ps3_decrypt_capture.py --pcap captures/ps3/traffic/<run>/traffic.pcap
--https-log captures/ps3/traffic/<run>/https_flows.jsonl --out-dir <ignored-dir>
--skip-demonware`. Session material and complete decrypted exports remain
ignored and remote. A derivative built with an older TCP overlap/reassembly
policy can have different completeness; its digest must not be substituted.

Use `tools/capture_presentation_timeline.py` on that derivative, with the
matching run's specification list passed as `--bracket-spec`. The master
specification object groups lists by run. Its coordinates come from original
observations, not current JavaScript or Go policy. Source classification and
installed variant joins are separately reviewed against the inventory and
installed catalog. Generated server runs remain excluded even if their output
resembles an original recording.

Input and output scope are distinct. Eye uses public input connection16 and
primary F5 connection14; Spire tower uses public27 and primary24; Chamber scan
uses public12 and primary11. These are paired roles, not connection renumbering.
Original C15 membership/Current context, stream ownership and prior player
observations are retained. Director activity hashes qualify ordinary versus
other variants; a C15 Current ordinal is a different domain and does not change
an activity's Director node or prove a reconstructed insertion policy.

The source is physical PS3 traffic. These fixtures do not fingerprint the
client binary. Installed schema/catalog joins use PS3 1.24/TTK manifest
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
The exact captured activity/type selection and its source SHA remain attached
to each bounded oracle; ordinary, heroic, Taken or quest branches are not
interchanged based on shared registries.

`timestamp_us` is integer Unix capture time. `header_sequence` and F5
`start_tick` remain separate. The selected S02 boundaries retain original
world globals, including `a164000000` in the startup sources; the runtime/native
reader interprets the clock unit. Receipt gaps and travel durations are not
promoted to server timers. Original F16/resource and stream reset boundaries
are retained, and every F5 record in every retained S05 receives an anchor.
First active observations and repeated snapshot marker bytes do not imply
activation. The exporter's `change` describes observed comparison history
within connection/epoch, not a decoded resource lifetime state machine.

Record hashes have explicit byte domains. `record_payload_hex` is MSB-aligned
with zero right padding; `record_sha256` hashes those exact bytes.
`record_integer_sha256` is the older sensor helper's separate right-aligned
integer digest. An initial export incorrectly assigned that older digest to
`record_sha256`; the strict Go loader exposed it. All canonical fixtures were
regenerated from original complete S05 packets, and the Python invariant now
checks both every anchor against its original packet and every retained F5
packet record against its anchor. Raw source bytes did not change.

Client `inner_hex` includes the original four-byte request selector;
`schema_hex` excludes it. `inner_sha256` always hashes the complete emitted
inner bytes. All selected request kinds inside a bracket remain available,
including allocation, retirement and status/keepalive traffic whose causal
role may be unknown. Account admission/profile payloads are excluded. C06's
semantic preview identifies only its first record; the full original batch is
preserved for the ordinary typed adapter.

Known gaps remain explicit: Warmind's earlier mask1 producer, delayed Eye9,
Stranger's later second-sensor line, several Lair stops/voices/music transitions,
reset rearming and full mission replay are not established by the bounded
fixtures. Lair's original missing xx40 stop3615, xx45 start4093 and source-bound
alarm start5181 are retained. Capture absence outside a recorded interval is
not negative evidence. No gameplay code or Go harness was changed by this
extraction lane.

## 2026-10-18 Warmind terminal clarification

The terminal voice is original frame **59173**, not 59164. Its immutable ID is
`s0:c13:f59173:i447:o152152:r0`, resource `82945a01:F5:16`, fresh StartTick 5386 and
publication sequence 5387. Both S05 packets at 59164 contain player/objective
state and no F5 authority. The corrected source and current bounded fixture
already preserved 59173 as a context observation; it is now an explicit
requested boundary beside the later music update. Original source bytes and
the broader inventory are unchanged. The additional regression verifies the
complete original output and this distinction; the focused suite now has
11 passing tests. Exact old/new fixture and source hashes are in
[validation.json](validation.json).
