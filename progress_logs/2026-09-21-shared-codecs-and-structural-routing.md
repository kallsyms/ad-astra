# Shared codecs and structural routing — 2026-09-21

Follow-up to `progress_logs/2026-09-21-server-api-code-review.md`, on the working
tree based on `a6688bb`. Existing unrelated emulator/tooling changes were
preserved. No commit, push, deployment, or emulator trial was performed.

## Consolidation

- Removed the duplicate v2 wire, Demonware and manifest packages. Both server
  generations import the existing implementations under `internal/`.
- Moved the shared schema bit reader/writer to `internal/bitstream` and BAP
  resource framing and crypto primitives to `internal/bapwire`. Local BAP
  adapters retain their session ownership and replay/runtime policies. The
  application challenge and login record now share the CBC/HMAC envelope;
  callers still choose their own padding and IV policies.
- SignOn response construction now lives in `internal/signon`. The v2 adapter
  supplies live timestamps, expiry, refresh and root-flag overrides. Legacy
  defaults remain explicit in the shared options/codec; consolidation does not
  silently change legacy replay timestamps.
- Mission statistics use the existing single-record sensor envelope builder.
- Added one investment item resolver used by API equipment, inventory,
  definition expansion and transaction mutation. A nonzero stored public hash
  takes precedence; raw kind is a fallback only when the public hash is absent.
  Character and progression endpoints now share the level-percentage helper,
  consuming the typed live counters instead of JSON marshal/unmarshal coercion.

## Director

`DirectorSelection` decodes activity hash and activity type. Routing and
matchmaking compare this identity, so protobuf field order no longer determines
which activity launches or whether two players share a matchmaking queue.
Activity difficulty remains part of the activity hash.

Duplicate, missing, zero, overflowing, wrongly typed and unknown selection
fields are rejected. A nonempty malformed selection is rejected before changing
session/registry state. An absent selection retains the existing no-selection
behavior. Tests include an independent retail strike selector, reordered
selections, queue compatibility and rejection before mutation.

## Selected-account sense handling

The existing schema decoder handles all 17 Tower request fixtures and the
Guardian combined-acknowledgment examples. It now also retains present nested
schema fields. This is necessary: actor38 reports can share all scalar fields
while differing in a nested counter.

The historical envelope's `Trailer` is part of the sense bitstream: it includes
the end of the final record's sequence and padding. Matching now validates the
whole stream, including all nested fields, record identities, sequences,
terminator and padding. Complete records from distinct sensors can be reordered;
extra or duplicate records are not silently discarded.

Removed the 128-byte and 25-byte prefix matchers and the production byte-pattern
catalog. Known replay compatibility remains an explicitly separate policy in
`selected_sense_replay.go`, expressed using schema field indices and decoded
sensor states. Unknown field meanings have not been invented. Original byte
samples remain independent test evidence, including the former 182-byte literal.

The Guardian fallback that skipped individual observed auxiliary prefixes was
removed: the common schema reader decodes the existing mixed-record captures.
Venus authority matching uses the existing world-authority decoder and checks
its requested reference, flags and state.

### Venus coalescing evidence

Hardware source:
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`, frame 14079.

Small local sense streams were extracted from the preserved resume163,
resume169 and resume173 traces and retained without their transport/session
headers in `v2/internal/bap/testdata/venus-prelude-senses.json`. The earlier
workflow and trials are described in
`progress_logs/2026-08-06-venus-mission-load-resume.md`.

All three forms contain player sensor `eaaf16e2/12/0`, sequence 2:

- Compact: only the player record.
- Former 56-byte body: player plus squad `b9d50318/1/31`, sequence 9, scalar
  fields 6=1, 7=3, 8=0, 9=1.
- Former 57-byte body: player plus that squad, sequence 8, scalar fields
  3=5, 6=1, 7=1, 8=0, 9=1.

These are coalesced records, not different player epochs or opaque lengths.
The gate validates those complete records and the player's phase sequence;
later player reports must not be swallowed by the already-sent-prelude path.
Tests cover the real streams, reordering and truncation. The previous
prefix-plus-zero-filled synthetic inputs are now rejected.

## Validation and limits

- `go test -p 2 ./...`: passed.
- Focused legacy/v2 BAP, SignOn, investment, database and API suites: passed.
- Workflow-pinned staticcheck v0.8.1: passed.
- Formatting of all existing tracked and new Go files, and `git diff --check`:
  passed.
- Inventory model tests: all nine passed.
- PostgreSQL checks could not start: installed `initdb` belongs to the libpq
  client package and cannot find a PostgreSQL server binary; Docker is not
  running.
- Inventory browser checks could not start: Playwright 1.63.0 installed, but
  all Chromium headless-shell download attempts timed out.

This establishes capture/unit/integration behavior, not a live-playthrough
pass. Replay phase rules are still reconstructed policy; their structural
conversion does not establish every field's gameplay meaning. The broader
review's mission lifecycle, reward, eligibility and experimental timing-policy
questions require separate work rather than merging behaviors that merely
look similar.
