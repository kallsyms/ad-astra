# 2026-06-13 v2 Character Creation

Goal: get the v2 server handling Destiny 1 character creation as a stateful
mutation rather than replaying a fixed roster forever.

## Capture Evidence

- `captures/ps3/traffic/20260528-235221/LOG` records the successful create-new
  guardian flow: create screen at `23:54:06`, Warlock selected at `23:54:18`,
  finish at `23:55:40`, then first-run cinematic/cosmodrome flow.
- Decrypted the capture with:

```sh
python3 tools/ps3_decrypt_capture.py \
  --pcap captures/ps3/traffic/20260528-235221/traffic.pcap \
  --https-log captures/ps3/traffic/20260528-235221/https_flows.jsonl \
  --out-dir .d1/analysis/20260528-235221-create-decrypted
```

- Stored the durable decrypted BAP output at
  `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl`.
- Also decrypted the next-launch Warlock selection capture and stored it at
  `captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl`.

## Findings

- Generated token `0x01f5` is the character-create finish request. In the
  Warlock capture it is frame order `363`, context `30`, payload length `52`.
- The request body is still mostly opaque. The first-pass parser guessed the
  wrong class offset; a live Titan create request from
  `v2-rpcs3-20260613-create1` disproved it. The current parser strips the
  two-byte generated token, then reads MSB-first fields from the body:
  class at bit `16` length `2`, race at bit `20` length `2`, and gender at
  bit `22` length `1`. Observed class mapping is `0=warlock`, `1=titan`,
  `2=hunter`; the captured Warlock request decodes to `warlock` and the live
  Titan request decodes to `titan`.
- The server response sequence after `0x01f5` is:
  - p4 `0x7b` resource burst at frame order `364` for character key
    `0x200000000ef38648`, including starter runtime item rows.
  - nonstandard 17-byte `0x0b` response at frame order `380`:
    `00c801f5180000023200000000ef386480`.
  - second `0x00ce` roster response at frame order `389`, length `4177`.
- The 17-byte create completion carries the usual status/token/sequence prefix
  followed by `(character_key & 0xffffffff) << 4`.
- The pre-create `0x00ce` fixture currently used for an empty no-seed DB is a
  UI-unblocking boundary, not a fully understood empty roster. It exposes the
  create slot, but still contains the capture's visible Titan card material.
  v2 does not persist that fixture card when the DB has no characters.

## Implementation

- Added structured DB character creation in `v2/internal/db`:
  - creates a `characters` row with `class`, `race`, `gender`, level/power
    defaults, raw create payload in `appearance_json`, and default subclass in
    `progression_json`;
  - persists a starter loadout as structured `items`;
  - selects the new character on the account.
- Added no-seed account bootstrap: an empty DB can service login/session setup
  with `local-account`, no selected character, and then persist the first
  created character.
- Added BAP generated-token parsing for `0x01f5`.
- Added capture-backed resource projection for the create burst, rewriting the
  captured character key and starter item runtime keys to the newly persisted
  DB state.
- Added empty-roster/create-slot fixture dispatch for the first `0x00ce` when
  `Store.ListCharacters` returns zero rows.
- Added a create-flow branch in the v2 BAP session for `0x01f5`, immediate
  post-create `0x00ce`, the first few create-flow generated resource updates
  (`0x02be`, `0x0069`, `0x0068`), and the create-specific two-message
  `0x0c` ACK-gate resource push after the second `0x02be`.
- Fixed no-seed BAP session persistence so resource sequence cursors are
  attached to an `activity_sessions` row even before any character exists.

## Verification

```sh
go test ./v2/...
go test ./...
```

Both passed on 2026-06-13.

Live RPCS3 run `v2-rpcs3-20260613-create1` used `-seed none`, reached the
create flow, sent generated `0x01f5`, received the create `0x7b` burst, the
17-byte `0x01f5` completion, post-create `0x00ce`, and `0x02be`, then dropped
into the intro cinematic. The useful trace evidence:

- `0x01f5` live Titan request payload:
  `01f5c06070104870501051109113d111b11cb11cd11cefffeffff116510e702393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00`.
- `after-01f5.png` in the run directory shows the first-run cinematic.
- The run persisted a character row and 12 starter items, but it was run before
  the parser fix above, so the persisted class was incorrectly `warlock` for
  the Titan selection. That bad live result is why the class bit parser was
  corrected and guarded by the exact live-payload test
  `TestGeneratedCreateCharacterLiveTitanPayloadPersistsTitan`.

Post-fix rerun attempt `v2-rpcs3-20260614-create2` did not reach Destiny or
BAP: no-GUI and GUI launches stayed in RPCS3 `shutdown`, and headless aborted
with RPCS3's `Headless mode can not be used with this music handler. Current
handler: Qt` fatal. This is an emulator launch validation blocker, not a server
protocol failure.

Follow-up run `v2-rpcs3-20260614-create3` showed the blocker was just the slow
RPCS3 startup path; after waiting about two minutes, PINE moved from
`shutdown` to `running` and the title screen appeared. This run used the
post-fix parser and `-seed none`:

- The empty DB had zero characters and zero items before creation.
- The client reached character creation, selected Titan, submitted defaults,
  and sent `0x01f5` at frame order `513`, context `256`, payload
  `01f5c16070104690301030f7b0fc30fb10fd4fffefffefffefffeffff0f4502393b8ae96861e9d9efdbe5e1e5586ae4eaf1eac00`.
- v2 replied with the create `0x7b` burst, 17-byte `0x01f5` completion
  `00c801f5180000037000000000ef386480`, post-create `0x00ce`, and `0x02be`.
- The client entered the intro cinematic; screenshot
  `.d1/runlogs/v2-rpcs3-20260614-create3/after-finish-press.png` shows the
  Mars intro scene.
- The SQLite DB persisted exactly one character,
  `character-200000000ef38648`, class `titan`, race `human`, gender
  `masculine`, runtime key `200000000ef38648`, plus 12 starter item rows. The
  progression JSON recorded default subclass `striker`.

Relaunch validation used the same SQLite DB after stopping and restarting v2:

- `v2-rpcs3-20260614-create3-relaunch` proved the created Titan appeared on a
  fresh launch, but also exposed a non-DB Warlock row from the generic
  Tower-solo `0x00ce` fixture.
- The server now routes the first `0x00ce` for BAP-created selected
  characters through the create-flow roster boundary instead. Regression test
  `TestGeneratedRosterForPersistedCreateUsesCreateFixture` covers this.
- `v2-rpcs3-20260614-create3-relaunch2` then showed the corrected roster:
  one Titan card plus the empty create slot, no fixture-only Warlock row. The
  first `0x00ce` response length was `2149` bytes instead of the Tower
  fixture's `4177`.

## Open Limits

- Hunter create requests still need live RPCS3 validation. The DB and parser
  paths support all three classes; Warlock is capture-grounded and Titan is now
  live-validated by `v2-rpcs3-20260614-create3`.
- The roster card class/appearance fields inside generated `0x00ce` remain
  mostly opaque. The v2 server uses capture-backed roster bodies and a narrow
  BAP-created-character fixture route until the roster schema is decoded.
- Full Cosmodrome first mission continuity is not complete; this pass covers
  successful create mutation, persistence, and the initial create response path.
