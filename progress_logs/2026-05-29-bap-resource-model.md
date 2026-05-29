# 2026-05-29 BAP Resource Model

Goal: begin moving the BAP server away from blind capture JSON replay toward
structured response generation.

Source references used:

- `notes/bap-packet-map.md`
- `notes/bap-schema-bitstream.md`
- `notes/auth-flow.md`
- `notes/ps3-capture-20260527-bap-insights.md`
- `progress_logs/packet-re-20260528.md`
- `tools/analyze_bap7b_capture.py`
- `tools/mutate_bap7b_capture.py`
- `tools/resolve_bap7b_descriptors.py`

Changes:

- Added `internal/bap/resource.go` with `ResourceList`, `ResourceParent`, and
  `ResourceChild` models for BAP `0x7b` resource pushes.
- Added marshal/parse support for the observed `0x7b` parent/child framing:
  parent count, parent type/key/sequence/flags/child count, child token/key/body
  length, and opaque child schema body.
- Added `internal/bap/schema_bits.go` with MSB-first schema bitstream
  read/write helpers. This is the shared foundation for replacing opaque child
  bodies with schema-specific row builders.
- Refactored synthetic `0x7b` push helpers in `internal/bap/server.go` to build
  payloads through `ResourceList` instead of manual byte offsets.
- Updated capture replay to parse real server `0x7b` frames into `ResourceList`
  and regenerate wire payloads from the structured model before sending.
  Historical synthetic replay tests still use short marker payloads, so invalid
  `0x7b` snippets remain raw.

Verification:

- `go test ./internal/bap -run 'Test(ResourceList|ParseResourceList|CaptureReplayParses|SchemaBit)'`
- `go test ./internal/bap`
- `go test ./...`

The child bodies remain mostly opaque bytes. That is intentional for this
slice: the outer packet/resource framing is now typed and round-tripped against
the hardware PS3 capture, while individual row schemas can be lifted into
entity-specific encoders one at a time.
