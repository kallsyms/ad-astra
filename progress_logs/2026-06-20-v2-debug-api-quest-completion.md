# 2026-06-20 v2 Quest Debug Generated-Completion Control

Context:

- The captured `0x0388` quest progression cadence is p0 `0x7b`, p4 `0x7b`,
  then generated completion `0x0b` on the original client request context.
- The previous `/debug/quest_progression` live retest sent p0+p4 out of band
  and still produced client `0x00ab`/`porpoise`, so the endpoint was missing at
  least the optional completion part of the captured response cadence.

Implementation:

- Added `dispatch_generated_completion` and `generated_context` to
  `POST /debug/quest_progression`.
- The debug event payload now carries `generated_completion` and optional
  `generated_context`.
- `quest_progression_bundle` dispatch can now enqueue three messages:
  p0 `0x7b`, p4 `0x7b`, then generated completion `0x0b`.
- The completion is constructed as `NewGeneratedStatus(0x0388, p4_sequence <<
  4)`, matching the captured `0x0f -> 0x0f0` and `0x15f -> 0x15f0` patterns.
  For the default debug p4 sequence `0x107`, the completion payload is
  `00c803881800001070`.

Tests:

- `TestDebugAPIQuestProgressionPersistsMarker` now verifies the HTTP dispatch
  payload includes `generated_completion=true` and `generated_context=85` when
  requested.
- `TestDebugQuestProgressionBundleCanIncludeGeneratedCompletion` verifies the
  outbound debug batch order and the `0x1070` completion sequence reference.

Verification:

```sh
gofmt -w v2/internal/debugapi/server.go v2/internal/debugapi/server_test.go \
  v2/internal/bap/server.go v2/internal/bap/server_integration_test.go

go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Status:

- This is a mechanical endpoint/cadence improvement, not a live-positive quest
  notification proof.
- The next live A/B test should call `/debug/quest_progression` with
  `dispatch_generated_completion:true` and a caller-controlled
  `generated_context`; if it still fails, the remaining blocker is not missing
  completion cadence alone and is likely the absence of a real in-flight client
  `0x0388` request/session state.

## Live A/B Result

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-quest-p0p4completion
```

Setup:

- Started v2 from current `main` with the run's SQLite DB and trace directory.
- Booted RPCS3 with
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- Ran:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_orbit.yml \
  --output-dir .d1/runlogs/v2-debug-live-20260620-quest-p0p4completion/flow-orbit
```

The deterministic flow completed with `status: ok` and reached orbit.

Then sent the debug request and captured screenshots in the same command:

```sh
curl -s -o .d1/runlogs/v2-debug-live-20260620-quest-p0p4completion/quest_response.json \
  -w '%{http_code}\n' \
  -X POST http://127.0.0.1:8080/debug/quest_progression \
  -H 'Content-Type: application/json' \
  -d '{"marker":"initial_975b_to_98b4","sequence":263,"dispatch_generated_completion":true,"generated_context":85}'
```

Result:

- HTTP status was `202`.
- `quest_response.json` records `dispatch.sent=true`,
  `generated_completion=true`, `generated_context=85`, and completion payload
  `00c803881800001070`.
- Server emitted:
  - p0 `0x7b` context `32`, sequence `0x3`, payload len `87`, SHA-256
    `bd585d8168ac4555c2ac434233f930cb3ecbf0d28479c011710f5cb9edf72a47`;
  - p4 `0x7b` context `33`, sequence `0x107`, payload len `5630`, SHA-256
    `5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`;
  - generated completion `0x0b` context `85`, token `0x0388`, sequence ref
    `0x1070`, payload len `9`, SHA-256
    `d9eff691540170c3f607ca421e03797c5e70d4300b3b575fc023e1fe7b49c4d6`.
- Main BAP session `main-1` closed about `200ms` after the three-message batch.
- `after-quest-p0p4completion-1s.png` is a black loading screen.
- `after-quest-p0p4completion-5s.png` shows `weasel`.

Conclusion:

- Adding the captured-shape generated completion to the debug endpoint is still
  not enough for live acceptance.
- The remaining blocker is not missing p0, p4, or generated-completion cadence
  alone. The likely gap is that these rows must answer a real in-flight client
  `0x0388` request, or require surrounding client/session state not present
  during idle orbit.
