> Historical implementation/run record from June 2026. Replay-era requirements and status below are obsolete. See [current server direction](../notes/private-server.md) and the current `notes/` references for supported behavior and deployment.

# Destiny 1 v2 Stateful Server Implementation Plan

This checklist tracks the new `v2` server effort. The first milestone is a
stateful, request/response-oriented Go server that can drive RPCS3 into the
Tower path without relying on the old capture replay cursor.

## Summary

- [x] Create a top-level `v2/` server tree with command
  `go run ./v2/cmd/d1-v2-server`.
- [x] Keep v2 runtime state-machine driven, not capture-replay driven.
- [x] Use SQLite for domain-shaped state: accounts, characters, items, plugs,
  containers, equipment, activity sessions, and debug events.
- [x] Target first milestone: an RPCS3 client reaches Tower via the canonical
  Tower YAML flow.

## Scope Requirements

- [x] Build v2 as a new Go server directory rather than folding the new design
  into the existing replay-focused server package.
- [x] Copy/fork useful legacy code into `v2/` where needed, especially custom
  TLS, SignOn/content helpers, STUN/NAT handling, BAP crypto/framing, and trace
  writing.
- [x] Do not require backwards compatibility with existing v1 flags; keep only
  the listener, certificate, content, trace, and seed controls v2 needs.
- [x] Use a proper streaming client/server architecture with independent reader
  and writer paths, live per-connection state, dynamic packet contexts, and
  server-push support.
- [x] Use the packet struct notes in `notes/packet-structs/` as the source for
  typed decode/encode helpers where packet structure is understood.
- [x] Populate dynamic responses from DB state, existing server behavior, RE
  notes, and capture-backed fixtures at named unknown boundaries.
- [x] Store gameplay state in SQLite using domain-shaped tables, not wire blob
  tables: characters expose class/race/gender/power fields, items expose
  runtime ID/hash/power/container, and plugs are modeled as socket rows.
- [x] Include a debug API that can enqueue experimental events such as item
  grants, equips, activity/world-state pushes, selected-account responses,
  app-wrapper pushes, and raw BAP payloads.
- [x] Ensure debug-injected events still get server-populated context numbers,
  selected-account tokens, app/resource sequence numbers, and encryption.
- [x] Produce full per-run and per-connection BAP event JSONL traces compatible
  with existing tools so debugging does not require decoding pcaps.

## Implementation Checklist

- [x] Copy or fork low-level v1 pieces into `v2/internal/...`: legacy TLS,
  SignOn/content/Demonware auth, STUN/world UDP, BAP frame crypto, wire
  varints, resource-list framing, and trace JSONL.
- [x] Build streaming BAP sessions: reader loop, writer/event loop, outbound
  queue, per-connection state, session registry, and handlers keyed by BAP
  packet ID.
- [x] Add typed packet structs from `notes/packet-structs/` for `0x08/0x09`,
  `0x0a/0x0b`, `0x7b`, `0x2a/0x2b`, `0x10/0x11`, `0x12c/0x12d`, and simple
  status pairs.
- [x] Implement dynamic handlers for login, service-select, identity lookup,
  generated item/character tokens, no-peer director activity, activity handoff,
  keepalive, and NAT/status stubs.
- [x] Add kind+ordinal selected-account fixture dispatch for the current
  response-bearing `tower-solo-gold` Tower bursts, including keepalive,
  heartbeat, refresh, authoritative update, membership ack, peer leave, and
  kind-`0x06` activity/session rows.
- [x] Add selected-account no-response semantics for current `tower-solo-gold`
  request kind/ordinal pairs so known retail-silent polls do not receive
  fabricated fallback statuses.
- [x] Add multi-fixture selected-account dispatch so one live request can
  dynamically emit multiple named response bursts when capture evidence shows
  a composite client request, while still routing through the streaming writer.
- [x] Validate selected-account Tower phase coverage with RPCS3 and replace any
  remaining unknown fallback statuses with decoded state generation or named
  fixture boundaries. Current validation reaches Tower briefly, then exposes an
  activity/world state termination path with main `0xab` `NO CONNECTION`.
- [x] Add a resource projector from SQLite domain rows to `0x7b` children,
  using typed builders where known and named opaque fixtures plus dynamic
  rewrites where schemas are incomplete.
- [x] Add HTTP JSON debug API: health, sessions, accounts, characters, items,
  and event enqueue for item grants, equips, moves, activity-state pushes, raw
  BAP, selected-account responses, and app-wrapper events.
- [x] Ensure debug-injected packets always get server-filled BAP context, app
  sequence, resource sequence, selected-account token, and encryption.
- [x] Write aggregate and per-connection BAP JSONL traces compatible with
  existing tools, plus ignorable `debug_event` and `state_event` records.
- [x] Emit selected-account resolution `state_event` rows that record request
  kind, ordinal, body length, trailer, fixture candidates, response row shapes,
  and whether v2 answered with a fixture burst, a minimal status, or silence.

## Packet And Schema Checklist

- [x] Implement BAP streaming frames: outer `{kind,len,body}`, plaintext
  `{id,context,payload}`, encrypted open/seal, buffering, and parse errors.
- [x] Implement clear login/session handling: `0x1e -> 0x1f` retail preface
  and `0x19 -> 0x1a` session crypto setup.
- [x] Implement generated request parsers and status builders for `0x0193`
  equip, `0x0195` transfer/vault-like operation, `0x01f5` create character,
  `0x01f8` select character, and `0x01f9` change character.
- [x] Implement `0x17 -> 0x18` identity lookup from DB account/character
  state instead of replayed identities.
- [x] Implement `0x06 -> 0x07` service select with live locator, service
  token, and NUL-padded locator field.
- [x] Implement selected-account `0x08/0x09` envelope parse/build with live
  service-token rewrite and row-kind dispatch.
- [x] Add capture-backed selected-account request/response constructors and
  typed body helpers for `0x30` scalar bodies, `0x0e` peer-leave terminal
  bodies, and row-kind `0x05` status bodies.
- [x] Add capture-backed selected-account setup `0x03` body struct helpers and
  `0x15` client-authoritative selector/tail helpers, then route setup rewrite
  code through the typed setup parser rather than hard-coded body offsets.
- [x] Add capture-backed selected-account helpers for common small control
  request bodies: `0x0f` one-byte keepalive, `0x11` eight-byte state refresh,
  `0x13` and `0x24` u32 bodies, `0x23` u32-pair connectivity reports, and the
  40-byte `0x16` client-identity update body.
- [x] Add a `0x25` heartbeat body helper with the known dynamic counter spans
  and require heartbeat fixtures to pass content-normalized matching instead of
  dispatching by kind/ordinal alone.
- [x] Add a conservative `0x06` sensor/sense update body helper that preserves
  the opaque body while exposing word0, body length, prefix, and tail accessors;
  route the existing narrow kind-`0x06` fixture matchers through it without
  broadening content-keyed dispatch.
- [x] Implement `0x2a/0x2b` director/activity protobuf-varint helpers for
  no-peer reservation, launch-gate, activity-handle responses, and the
  capture-backed subtype-4 Director selection bootstrap with live token rewrite.
- [x] Implement `0x10/0x11` activity endpoint handoff and app-wrapper
  `{variant, appID, appLen, sequence, payload}` builders.
- [x] Implement small concrete status pairs for `0x0c/0x0d`, `0x0e/0x0f`,
  `0x12/0x13`, `0x15/0x16`, `0x12e/0x12f`, `0x20/0x21`, `0x79/0x7a`,
  and `0xfa/0xfb`.
- [x] Keep per-session crypto, BAP context, server push sequence, selected
  account token, resource sequence, and app sequence dynamic.
- [x] Rewrite live `0x7b` item row keys, raw item kind bits, known fixture item
  references, resource sequence, and DB-only appended item rows from SQLite.
- [x] Finish the current `0x7b` parent key/parent sequence model,
  tombstone/zero-length child presence, and known cross-child item references.
  The outer resource envelope now has shared high-value token constants,
  explicit opaque bitstream and zero-length update body types, token-specific
  child builders from `notes/packet-structs/0x7b-resource-list.md`, capture
  coverage for the 20260601 change-character tombstone frames, dynamic parent
  sequence/key rewriting in fixture-backed inventory projection, and DB-driven
  runtime item plus selected-character reference rewrites. Remaining unknown
  child fields stay opaque until their schemas are decoded.

## Fixture Boundary Checklist

- [x] Name every capture-derived fixture by source capture and packet purpose.
- [x] Add named `0x7b` character inventory fixtures from
  `tower-solo-gold`/current hardware comparator captures with fallback behavior.
- [x] Add named selected-account setup, heartbeat, refresh, keepalive,
  authoritative-update, membership-ack, peer-leave, and kind-`0x06` burst
  fixtures with live service-token rewrites.
- [x] Add named generated `0x0b` fixtures for current known large/opaque
  `0x01f7`, `0x00ce`, and both ordinal `0x00cd` responses.
- [x] Add create-flow fixtures for `0x01f5`: the create resource burst,
  post-create `0x00ce`, early post-create generated resources, and the
  current pre-create/create-slot `0x00ce` UI boundary for no-character DBs.
- [x] Add capture-backed retail `0x1f` preface handling from
  `tower-solo-gold` before falling back to the synthetic v2 preface.
- [x] Add capture-backed pre-character-select bootstrap `0x7b` server push
  after the `0x0c` gate and fill the live `0x15/0x16` status response.
- [x] Preserve compact generated status behavior and retail-like sequence
  range for active compact Tower tokens such as `0x01f8`, `0x02be`, and
  `0x0068`.
- [x] Add capture-backed generated-resource side effects around the Director
  transition: `0x02be` first resource, two ACK-gated `0x7b` bursts, deferred
  `0x02be` resources, the small `0x0068`/Director resource push, and the
  post-Director map resources.
- [x] Keep selected-account large row bodies fixture-backed until schemas are
  understood, especially row kinds `0x00`, `0x01`, `0x02`, `0x04`, `0x05`,
  `0x12`, `0x17`, `0x18`, `0x25`, `0x26`, and `0x27`. The active
  `tower-solo-gold` fixture set currently covers `0x00`, `0x01`, `0x02`,
  `0x04`, `0x05`, `0x12`, and `0x17`; the guardrail includes the later
  listed kinds so future captures stay fixture-backed until decoded. The only
  synthetic selected-account fallback remains the six-byte minimal `0x05`
  status.
- [x] Keep `0x12d` activity-state response fixture-backed with endpoint
  rewrites until the 116-byte body is fully modeled.
- [x] Keep `0x1c/0x1d` challenge bodies and opaque `0x1e/0x1f` tails
  capture-backed. v2 now has strict length-prefixed opaque challenge structs for
  `0x1c/0x1d`, capture round-trip tests for the May 29 challenge/response pair,
  strict retail-preface request/response parsers, and June 8 capture tests that
  preserve the 120-byte opaque `0x1e`/`0x1f` material. The active server still
  sends the captured `0x1f` fixture on the clear preface path and does not
  synthesize large challenge bodies.
- [x] Prefer fixtures from `tower-solo-gold` and the current no-peer Tower
  captures for the primary Tower path, not peerful Tower traffic. This is now
  guarded for selected-account, generated, retail preface, director status,
  character-inventory, bootstrap, and named Tower resource fixtures; the
  `0x12d` activity-state and 20260609 inventory fallback sources remain explicit
  non-Tower/vault exceptions until better schemas or no-peer captures replace
  them.

## Data Model Checklist

- [x] Add embedded SQLite migrations using `database/sql` and
  `modernc.org/sqlite`.
- [x] Enable WAL and foreign keys during DB open.
- [x] Add `accounts` with durable account identity fields and selected
  character linkage.
- [x] Add `characters` with domain columns including
  `class CHECK(class IN ('titan','hunter','warlock'))`, race/species, gender,
  level, light/power, appearance, and progression fields.
- [x] Add `items` with runtime item key, public hash when known, raw BAP kind,
  power level, bucket/container, stack count, lock state, and owner links.
- [x] Add `item_plugs` with one row per plug/socket rather than encoding plugs
  as a flat wire blob.
- [x] Add `containers` and `character_equipment` for vault, postmaster,
  backpack, equipped slots, and transfer operations.
- [x] Add `activity_sessions` for main/activity BAP session state, no-peer
  Tower phase, endpoint, selected-account token, and resource sequence cursors.
- [x] Seed an empty DB with a default Titan based on the current
  `titan-light8`/Tower no-peer evidence, unless `-seed none` is provided.
- [x] Allow `-seed none` to bootstrap only the default account/session state,
  then persist the first created character and starter loadout as structured DB
  rows.

## Public Interfaces

- [x] CLI command:
  `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite`.
- [x] CLI listener flags:
  `-http`, `-https`, `-cert`, `-key`, `-bap-main`, `-bap-activity`, `-stun`,
  `-world-udp`, `-trace-dir`, and `-seed`.
- [x] CLI content flags:
  `-content-manifest-file`, `-package-dir`, `-content-base-url`, and
  `-content-path`.
- [x] Default SignOn retail content base to local HTTP
  `http://127.0.0.1:<http-port>/retail/v1` when the HTTP listener is enabled,
  matching the known RPCS3 replay path and avoiding post-SignOn HTTPS
  certificate rejection on `127.0.0.1`.
- [x] Preserve the legacy TLS configuration needed by the client, including
  TLS 1.0 and RSA cipher suites.
- [x] Debug API endpoints:
  `GET /debug/health`, `GET /debug/sessions`, `GET /debug/accounts`,
  `GET /debug/characters`, `GET /debug/items`, and `POST /debug/events`.
- [x] Debug event types:
  `grant_item`, `equip_item`, `move_item`, `set_activity_state`, `raw_bap`,
  `selected_account_response`, `app_wrapper`, and template-backed experimental
  events.

## Test Plan Checklist

- [x] Unit-test packet parse/marshal against packet-note examples and selected
  capture rows.
- [x] Unit-test selected-account request marshal and the `0x30`, `0x0e`, and
  row-kind `0x05` body helpers against June 8 no-peer Tower capture rows.
- [x] Unit-test selected-account setup `0x03` body spans and `0x15`
  client-authoritative selector/no-selector body forms against June 8 no-peer
  Tower capture rows.
- [x] Unit-test selected-account `0x0f`, `0x11`, `0x13`, `0x24`, `0x23`, and
  `0x16` request body helpers against June 8 and June 9 selected-account
  capture rows.
- [x] Unit-test selected-account `0x25` heartbeat body normalization and fixture
  dispatch guardrails for service-token drift, known dynamic span drift, stable
  byte drift, word drift, and trailer drift.
- [x] Unit-test the selected-account `0x06` sensor/sense update helper against
  capture-backed kind-`0x06` rows, including request round-trip, prefix/tail
  access, wrong-kind rejection, and short-body rejection.
- [x] Unit-test BAP crypto/login, frame buffering, encrypted writer sequencing,
  resource-list round trips, selected-account envelopes, generated-token
  parsers, and activity endpoint builders.
- [x] Unit-test SQLite migrations and domain transactions for grant item, equip
  item, vault transfer, character selection, and activity session updates.
- [x] Unit-test character creation persistence from an empty DB, all
  titan/hunter/warlock starter loadouts, create-status encoding, create
  fixture loading, and the exact live Titan `0x01f5` payload parser.
- [x] Unit-test debug HTTP event enqueue and live-session dispatch with dynamic
  sequence/context filling.
- [x] Unit-test v2 SignOn content URL selection so RPCS3 runs use local HTTP
  content by default instead of `https://127.0.0.1`.
- [x] Unit-test selected-account composite kind-`0x06` fixture matching,
  including the combined `c0a007e027/c12000b4` branch and the
  `c0a001e1124a` plus `c1200074` tail family, and the
  `c0a007e027/c0e009a240` smoke50 composite branch.
- [x] Unit-test phase-sensitive short kind-`0x06` trailer matching for the
  exact `c0a00620256080` body so early trailers can still receive the captured
  `0x05/45` status while later repeated trailers stay silent.
- [x] Unit-test the smoke52 `c0a006220094` composite kind-`0x06` matcher:
  captured `c0a006220094`/`00000800` maps a live 29-byte prefix-plus-tail
  request with trailer `0000001c` to the gold `0x05/62` status, while mutated
  tails and wrong trailers stay silent.
- [x] Unit-test the smoke55 `c0a00161124a` 57-byte kind-`0x06` world-state
  sibling matcher: exact `0000000c` trailer plus the observed `0x20`, `0x24`,
  or `0x28` scalar variant maps to the gold `c0a001e1124a`
  `0x05/63 + 0x0b/1691` fixture burst, while mutated bodies and wrong trailers
  stay silent.
- [x] Integration-test a fake BAP client through login, encrypted service
  select, character select `0x01f8`, inventory `0x7b`, no-peer `0x2a/0x2b`,
  `0x10/0x11`, and activity selected-account phases.
- [x] Verify v2 trace JSONL loads in existing summary/diff tools.
- [x] Run `go test ./v2/...` and `go test ./...`.

## RPCS3 Tower Validation

- [x] Use the `rpcs3-control` workflow: inspect with
  `python3 tools/rpcs3ctl.py discover` and
  `python3 tools/rpcs3ctl.py status` before changing emulator state.
- [x] Use the repo custom RPCS3 build and deterministic remote-pad flow, not
  manual input.
- [x] Configure DNS/IP redirection for the local v2 server using
  `tools/rpcs3ctl.py network`; keep current split-STUN guidance from
  `notes/private-server.md`.
- [x] Start v2 with an explicit run directory, for example:

  ```sh
  RUN=.d1/runlogs/v2-rpcs3-<run-id>
  go run ./v2/cmd/d1-v2-server serve \
    -db .d1/v2/server.sqlite \
    -http 127.0.0.1:8080 \
    -https 127.0.0.1:8443 \
    -cert .d1/certs/capture-local/signon-wildcard.crt \
    -key .d1/certs/capture-local/signon-wildcard.key \
    -bap-main 127.0.0.1:10000 \
    -bap-activity 127.0.0.1:30001 \
    -stun 127.0.0.2:3478,127.0.0.2:3074 \
    -world-udp 127.0.0.1:3074 \
    -content-base-url http://127.0.0.1:8080/retail/v1 \
    -trace-dir "$RUN" \
    -seed tower-solo-gold
  ```

- [ ] When matching capture parity requires it, also test `-bap-main
  127.0.0.1:7501`.
- [ ] Apply the local loopback alias if needed:

  ```sh
  sudo ifconfig lo0 alias 127.0.0.2 255.255.255.255
  ```

- [x] Configure RPCS3 DNS/IP redirection with the v2 target mappings:

  ```sh
  python3 tools/rpcs3ctl.py network \
    --bind-address 0.0.0.0 \
    --swap-list 'dev-stun.demonware.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1'
  ```

  Verified before `v2-rpcs3-20260613-smoke54`: RPCS3 `DNS address` was
  `127.0.0.1`, `Internet enabled` was `Connected`, `PSN status` was `RPCN`,
  and the active swap list routed Demonware/STUN hostnames to `127.0.0.1` or
  `127.0.0.2` as required.

- [x] Boot the working patched RPCS3 ELF/cert pairing noted in
  `notes/private-server.md` when using local HTTPS on `8443`; do not use the
  default `EBOOT.BIN` for these v2 SignOn smokes. Current validated command
  shape:

  ```sh
  uv run tools/rpcs3ctl.py start \
    --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
    --log "$RUN/rpcs3.log" \
    --wait-pine 60
  ```

- [ ] Enable `Video: Write Color Buffers = true`; use a clean cache run when
  validating Tower entry.
- [x] Run
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/<v2-run-id>`.
- [x] Replace the character-select stick choreography in the canonical Tower
  flow with a feedback `click` on the validated Titan hover/log-in coordinate
  (`x=752`, `y=320`, tolerance `45`, samples `2`). This avoids smoke39's
  failure mode where the full-screen continuation moved the cursor away from
  the Titan card and avoids smoke42's stale-center overshoot from the older
  `x=842`, `y=390` target.
- [x] Require evidence that the flow selected Titan, opened Director, selected
  Tower, launched, opened activity BAP, and reached Tower or a known later
  in-world HUD/radar state. Smoke48 reached an in-world HUD/radar/XP-bar
  state with partial Tower geometry in
  `.d1/runlogs/v2-rpcs3-20260613-smoke48/final-live.png`; stable Tower HUD
  remains open.
- [x] Save v2 server logs, BAP JSONL trace, flow summary, and post-launch
  screenshots under `.d1/runlogs/<v2-run-id>/`.
- [x] Character-create smoke `v2-rpcs3-20260613-create1`: started v2 with
  `-seed none`, reached character creation, sent `0x01f5`, received the
  create resource burst plus create completion, and dropped into the intro
  cinematic. This run used the pre-fix class parser, so the live result proved
  the create path but also exposed the Titan class decode bug now covered by
  tests.
- [x] Character-create smoke `v2-rpcs3-20260614-create3`: re-ran creation
  after the parser fix with `-seed none`, selected Titan, submitted defaults,
  received the `0x01f5` create response path, entered the intro cinematic, and
  persisted one Titan plus 12 starter items in SQLite.
- [x] Relaunch persistence smoke `v2-rpcs3-20260614-create3-relaunch2`:
  restarted v2 against the same SQLite DB and verified the created Titan
  appeared on the next launch. The first relaunch exposed a fixture-only
  Warlock row from the Tower-solo `0x00ce` fixture; v2 now routes BAP-created
  selected characters through the create-flow roster fixture, and the second
  relaunch showed one Titan plus the empty create slot.
- [x] Smoke result `v2-rpcs3-20260613-smoke4`: fixed the earlier SignOn
  content TLS failure, downloaded
  `captures/ps3/content/cdn-manifest-51273.pb` over local HTTP, opened the main
  BAP connection, and wrote compatible aggregate/per-connection JSONL traces.
- [x] Resolve `v2-rpcs3-20260613-smoke4` blocker: client reports
  `chicken` after a 24-frame main BAP exchange and disconnects before
  character select, selected-account, Director, activity handoff, or Tower.
- [x] Smoke result `v2-rpcs3-20260613-smoke5`: capture-backed `0x1f` alone did
  not resolve the 24-frame `chicken` disconnect.
- [x] Smoke result `v2-rpcs3-20260613-smoke6`: capture-backed `0x1f`, the
  post-`0x0c` bootstrap `0x7b`, and `0x15/0x16` status advanced RPCS3 to
  character select with compatible BAP JSONL traces.
- [x] Resolve `v2-rpcs3-20260613-smoke6` automation blocker by running the
  deterministic flow without the brittle full-screen screenshot path.
- [x] Smoke result `v2-rpcs3-20260613-smoke7`: flow selected the character but
  returned to character select after `0xab`; trace showed an extra DB-only
  seeded item made the selected-character `0x7b` longer than capture.
- [x] Smoke result `v2-rpcs3-20260613-smoke8`: seed data now uses only
  capture-backed items; selected-character `0x7b` length matched capture
  (`23905`) but still closed/re-signed after `0xab`.
- [x] Smoke result `v2-rpcs3-20260613-smoke9`: selected-character `0x7b` now
  matches `tower-solo-gold`; diff-of-diffs showed the five-byte discrepancy
  was a v1 replay substitution, not a v2 defect. The client got past `0xab`
  and reached orbit, but no selected-account/activity BAP opened.
- [x] Smoke result `v2-rpcs3-20260613-smoke10`: first generated-resource
  side-effect pass regressed because the second `0x02be` completion was
  deferred until after ACK-gated resources.
- [x] Smoke result `v2-rpcs3-20260613-smoke11`: fixed `0x02be`/ACK resource
  ordering. The Tower flow completed its input script and ended in orbit with
  103 main-connection frames, eight server `0x7b` pushes, and no selected
  account events. Diff now points at the later `0x20`/`0x12`/ctx8 ordering.
- [x] Implement deferred `0x20` handling for the post-ACK Director transition:
  hold the second `0x20` response until the paired `0x12` arrives, then send
  `0x21`, ctx8 `0x7b`, and `0x13` in replay order.
- [x] Resolve the smoke12/smoke13 environmental sign-in failure by booting the
  patched SignOn `8443` ELF explicitly. Those failed smokes used the default
  `EBOOT.BIN`, produced zero BAP frames, no SignOn HTTP, and no RPCS3
  DNS/connect log entries while the server only saw Demonware NAT probes.
- [x] Validate the deferred Director `0x20`/`0x0068`/`0x12` ordering with a
  clean RPCS3 run. Smoke17 sent the batch in gold order:
  `0x21 ctx=23`, ctx8 `0x7b`, `0x0b token=0x0068 ctx=24`,
  `0x13 ctx=25`.
- [x] Smoke result `v2-rpcs3-20260613-smoke14`: patched ELF boot restored
  SignOn/content/main-BAP traffic, but the async writer allowed the client
  `0x0068` request to interleave before the deferred ctx8 `0x7b` batch.
- [x] Smoke result `v2-rpcs3-20260613-smoke15`: outbound batching fixed the
  server write interleaving, but the client sent `0x0068` before the paired
  `0x12`; v2 answered `0x0068` too early and the client closed/re-signed.
- [x] Smoke result `v2-rpcs3-20260613-smoke16`: deferring `0x0068` until the
  `0x12` batch kept the client on the no-peer/gold client-order branch, but
  v2 sent `0x13` before the `0x0068` completion; gold sends the `0x0068`
  completion first.
- [x] Smoke result `v2-rpcs3-20260613-smoke17`: v2 now matches the
  gold-order Director batch and stays on the main connection. The flow still
  returns from the black Director load to orbit with no selected-account
  events, no activity BAP connection, and final screenshot
  `.d1/runlogs/v2-rpcs3-20260613-smoke17/046-screenshot.png`.
- [x] Resolve the post-smoke17 post-Director blocker: after the black Director load,
  the client returns to orbit and later scripted launch inputs occur on the
  orbit `SET DESTINATION` screen. Smoke20 and later resolved this by adding the
  post-Director `0x02be` ctx9/ctx10 map resources and the capture-backed
  subtype-4 `0x2b` Director selection response.
- [x] Raise the Tower-flow `SET DESTINATION` image threshold from `0.84` to
  `0.93`; smoke18 showed the old threshold could accept the black spinner as a
  false positive.
- [x] Smoke result `v2-rpcs3-20260613-smoke20`: capture-backed subtype-4
  Director selection advanced the client through `0x10/0x11` and opened the
  activity BAP connection, but conn1 stopped after the initial selected-account
  setup burst and the final screen was `elderberry`.
- [x] Smoke result `v2-rpcs3-20260613-smoke22`: selected-account setup response
  contexts now match gold (`0,1,2,3`), but token-only setup rewrites still left
  conn1 stopping after setup.
- [x] Smoke result `v2-rpcs3-20260613-smoke23`: selected-account setup
  request-span and derived-value rewrites advanced conn1 to 91 selected-account
  requests and 100 selected-account responses after an extra 60 seconds. The
  final screen is long flight/loading, not `elderberry`.
- [x] Smoke result `v2-rpcs3-20260613-smoke24`: suppressing late
  selected-account keepalive fallback rows let the client leave the long flight
  instead of receiving fabricated `0x09` statuses forever. Activity conn1 still
  closed after 130 frames and the post-wait screenshot ended in orbit with
  `baboon`.
- [x] Smoke result `v2-rpcs3-20260613-smoke25`: setup response rewriting now
  mirrors RPCS3's live zero-identity span at setup body `+0x10`, and
  selected-account `0x0c`/`0x0d` peer-reservation probes no longer receive
  generic fallback rows. The client still sends the probe branch, activity
  conn1 closes after 134 frames, and the post-wait screenshot ends in orbit
  with `baboon`.
- [x] Smoke result `v2-rpcs3-20260613-smoke26`: selected-account setup
  identity/bit rewrites removed the post-`03 11 25` `0x0c`/`0x0d` branch and
  made the first `0x25` heartbeat response match the v1 zero-identity shape.
  The client reached a Tower Plaza loading/title screen but opened a retry
  activity connection and did not reach a stable Tower HUD.
- [x] Smoke result `v2-rpcs3-20260613-smoke27`: shape-aware selected-account
  auth-update dispatch suppressed the extra local `0x15` len-10 response and
  shifted later fixtures onto the gold/v1 request branch. The trace now
  progresses through later `0x24`, `0x13`, `0x15`, and many `0x06` selected
  account requests, but the final valid screenshot remained long flight and
  RPCS3 exited after the activity session closed.
- [x] Add content-keyed selected-account kind `0x06` fixture dispatch. Short
  rows match on declared kind/body and ignore live service token/trailer drift;
  large no-peer rows match on stable prefix plus compatible trailer class until
  the large body schema is decoded.
- [x] Smoke result `v2-rpcs3-20260613-smoke28`: content-keyed `0x06` dispatch
  kept v2 in the launch/activity path and reached flight/loading screenshots,
  but not a stable Tower HUD. The final trace has 413 frames: main conn0,
  activity conn1 with 178 selected-account events, and two shorter retry
  activity connections while the client stayed on black loading.
- [x] Smoke result `v2-rpcs3-20260613-smoke29`: default DB seed now uses the
  current `tower-solo-gold` selected-account service token
  `0000f1376a2dc728`. This kept the selected-account activity path alive for
  314 total frames and 161 selected-account events, but the final screenshot
  remained flight/loading geometry rather than Tower HUD.
- [x] Smoke result `v2-rpcs3-20260613-smoke30`: provisional pre-refresh
  diagnostic handling sent the captured `0x09 kind=0x12` refresh response when
  the client polled with the first `0x0f` after heartbeat two. The row landed
  and byte-diffed as the expected 62-byte `0x12` body, but the client still did
  not send the gold/v1 `0x30` request and the run ended in dark loading
  geometry after 254 frames.
- [x] Remove the smoke30 pre-refresh diagnostic from the normal v2
  selected-account path. Default v2 request handling is now kind-strict again:
  a keepalive `0x0f` no longer consumes or receives the refresh `0x30` fixture.
- [x] Align the default v2 service-select locator with the current
  `tower-solo-gold`/v1 replay path:
  `Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431`. The encrypted
  service-select integration test now asserts the padded locator bytes.
- [x] Smoke result `v2-rpcs3-20260613-smoke31`: the Tower flow completed and
  wrote main plus activity BAP JSONL traces. The locator fix changed the early
  activity selected-account branch from smoke30's
  `03 11 25 15 25 0f ...` to `03 11 25 15 25 15 0f ...`, matching the v1
  replay through the extra local `0x15` but still missing the following
  v1/gold `0x30`. The final screenshot remained black loading with spinner,
  not stable Tower HUD.
- [x] Add the capture-backed main activity-prep resource push from
  `tower-solo-gold`: when activity selected-account heartbeat two lands, v2 now
  pushes main-session `0x7b` resource contexts `11..14` using gold frame orders
  `302`, `303`, `305`, and `307`.
- [x] Smoke result `v2-rpcs3-20260613-smoke32`: the activity-prep resource push
  fixed the early branch. The live selected-account prefix now includes
  `03 11 25 15 25 15 30 ...`, the `0x30` receives the exact captured
  `0x09 kind=0x12` 62-byte response, and the four main `0x7b` contexts match
  gold byte hashes. The run still ended on black loading with spinner, not a
  stable Tower HUD.
- [x] Smoke result `v2-rpcs3-20260613-smoke33`: shifted the fourth
  selected-account keepalive fixture from raw keepalive ordinal 4 to the live
  RPCS3/v1-aligned ordinal 6, leaving ordinal 4 silent. This removed the
  wrong-timed early `0x09 kind=0x05 len=22` response and moved the response to
  the post-membership/auth cadence. The run still ended on black loading with
  spinner, not a stable Tower HUD.
- [x] Smoke result `v2-rpcs3-20260613-smoke34`: tested broad per-session
  one-shot suppression for reused content-keyed `0x06` fixtures and rejected
  it. The stream shortened/regressed and inserted an extra early `0x06` before
  the first `0x24`; the rule was reverted and should not be used generically
  without stronger phase/state information.
- [x] Content-gate selected-account kind `0x06` fixture dispatch. Matched
  content still receives the named capture-backed response, but unmatched live
  `0x06` requests no longer fall back to ordinal fixtures that were captured
  for different request bodies.
- [x] Smoke result `v2-rpcs3-20260613-smoke35`: content-gated `0x06` dispatch
  improved the runtime result to the Tower Plaza title/loading screen with
  partial geometry in the final scripted screenshot, but an extra 60-second
  wait returned to orbit with `baboon`. This is progress over the black spinner
  path, not a stable Tower HUD.
- [x] Add a narrow selected-account kind `0x06` content-family matcher for the
  late smoke35 candidate near gold's `0x06 decl=110 -> 0x09 kind=0x05 len=63`
  response. The matcher only maps captured body length `110` with trailer
  `00000008` to a live body length `116` with trailer `00000040` when the
  stable 25-byte `a002/621094` header matches; it is not ordinal fallback.
- [x] Smoke result `v2-rpcs3-20260613-smoke36`: invalid protocol evidence. The
  run hit shader/window/full-screen automation issues and produced zero BAP
  frames, so do not use it for packet conclusions.
- [x] Smoke result `v2-rpcs3-20260613-smoke37`: valid deterministic Tower flow,
  but the final scripted screenshot and an extra 60-second wait stayed on black
  loading/spinner while retry activity sessions opened. This run followed a
  v1-like late branch and did not emit the live 116-byte `a002/621094` kind
  `0x06` body, so the new matcher was not exercised and Tower HUD remains
  unchecked.
- [x] Re-evaluate and retire the phase-gated late selected-account poll status
  path for the default Tower branch. The session still records when v2 has sent
  a Tower world-state `0x0b` response with the known 1691-byte body, but
  smoke45/v1 comparison showed primary v1 activity keeps later `0x0f` polls
  silent; automatic minimal `0x05/6` statuses were candidate-only.
- [x] Smoke result `v2-rpcs3-20260613-smoke38`: invalid protocol evidence. The
  run used the default game boot path, stayed on CONNECTING, and produced zero
  BAP frames.
- [x] Smoke result `v2-rpcs3-20260613-smoke39`: valid pre-character-select
  protocol evidence only. Retrying with
  `EBOOT.1.24.signon8443.signedmanifest.elf` reached SignOn, content manifest,
  main BAP, and the visible character-select screen, but the full-screen image
  gate did not advance and later remote-pad/keyboard attempts did not select
  the Titan. Trace summary: 273 main-connection frames, zero selected-account
  events. Do not use this run to judge the late-poll status change.
- [x] Smoke result `v2-rpcs3-20260613-smoke40`: the canonical Tower flow's
  cursor click selected the Titan and produced generated request `0x01f8` at
  `conn0 ctx=60`. The client sent live character key
  `0x200000000ef38648` while the seeded DB character remains
  `0x200000000ef35ec8`; v2 closed the stream with `character runtime key ...
  not found`. This is valid evidence that the smoke39 blocker was input
  automation and that the next blocker was server-side stale/live runtime-key
  handling before selected-account.
- [x] Resolve the smoke40 stale runtime-key blocker: generated character
  selection now accepts an exact DB runtime-key match first, then falls back to
  the selected DB character or sole local character instead of terminating the
  BAP stream. The fallback is logged with both requested and selected runtime
  keys, and `TestSelectCharacterFallsBackForStaleRuntimeKey` covers the
  observed `0x200000000ef38648` request.
- [x] Smoke result `v2-rpcs3-20260613-smoke41`: validated the stale runtime-key
  fix under RPCS3. The canonical flow produced `0x01f8` with live key
  `0x200000000ef38648`; v2 logged the fallback to `titan-light8`, pushed the
  selected-character inventory `0x7b`, and reached orbit/Director/Tower launch
  UI. The run did not launch Tower: the final trace was main connection only
  (`503` frames, zero selected-account events), with no `0x2a/0x2b`,
  `0x10/0x11`, activity BAP, or `0x08/0x09`. Treat smoke41 as character-select
  and stale-key validation only, not Tower evidence.
- [x] Smoke result `v2-rpcs3-20260613-smoke42`: invalid Tower protocol
  evidence. Re-running the canonical flow without interruption showed the old
  character-select click target could enter the Titan hover/log-in state but
  then keep driving toward the stale center target. The run was stopped before
  Tower/selected-account. Treat it as input-tooling evidence only.
- [x] Update the canonical Tower flow's character-select click target to the
  observed hover/log-in point (`x=752`, `y=320`, `tolerance=45`). This makes
  the click complete once the Titan row is selected instead of overshooting
  inside the card.
- [x] Smoke result `v2-rpcs3-20260613-smoke43`: validated the new click target
  but exposed stale persisted wire cursor state. The client selected exact DB
  character key `0x200000000ef35ec8`; v2 sent the selected-character `0x7b`
  with resource sequence `0x38` because `.d1/v2/server.sqlite` retained
  `resource_sequences` from earlier smokes. The client skipped the expected
  post-selection `0x02be`/`0x00cd` bootstrap and hit `porpoise` after
  `0xab`. Treat this as evidence that BAP resource cursors are per-session
  wire state, not durable character/item state.
- [x] Resolve the smoke43 stale resource-cursor blocker: activity-session
  upsert now clears `resource_sequences` for the new session id so fresh RPCS3
  runs restart selected-character resource pushes at captured sequence `0x37`
  while keeping character and item domain state persistent. `go test
  ./v2/internal/db ./v2/internal/bap` covers the reset.
- [x] Smoke result `v2-rpcs3-20260613-smoke44`: validated the click target and
  resource-cursor reset under RPCS3. The canonical Tower flow completed all 40
  steps, launched Tower, opened activity BAP, and reached selected-account
  traffic. The 45-second post-launch screenshot stayed on black loading/spinner
  rather than Tower HUD. Trace summary: `254` frames total; main conn0 had
  `127` frames including five `0x2a/0x2b` requests and the `0x10/0x11`
  activity handoff; activity conn1 had `127` frames, `93` selected-account
  events, and selected-account client kinds
  `03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 24 13 15 ... 06 12 06 15 06 06`.
  This validates launch/activity entry again, not Tower HUD.
- [x] Smoke result `v2-rpcs3-20260613-smoke45`: extended validation left v2
  and RPCS3 running for roughly 60 seconds after the normal 45-second
  post-launch screenshot window. The canonical flow completed all 40 steps and
  activity selected-account continued to `175` events / `115` client
  selected-account requests before the main and activity BAP sessions closed
  by themselves. The run still did not reach Tower HUD: in-flow screenshots
  stayed in flight/loading geometry, and the post-close
  `extended-plus60.png` captured the foreground desktop after RPCS3 exited, so
  it is invalid visual evidence. This run proves smoke44 was partly a short
  observation window and validates the existing narrow `0x06` A002/621094
  family matcher: v2 emitted the gold `0x09 kind=0x05 len=63` row. The active
  blocker is now the late selected-account tail: many extra `0x0f` polls and
  minimal `0x05/6` statuses, only one `0x0b/1691` world-state row where gold
  has multiple large/short `0x0b` rows, transition into a `0x2f` branch, and
  session close.
- [x] Suppress selected-account `0x2f` fallback and generic late-poll minimal
  statuses. Smoke45/v1 primary-connection comparison showed `0x2f` is a silent
  high-water boundary in this branch, and v1 primary does not answer the later
  `0x0f` polls with `0x05/6`. The v2 session still records the
  `0x0b/1691` world-state marker for diagnostics, but default Tower
  selected-account continuation stays silent unless a future explicit retry or
  debug path enables minimal statuses.
- [x] Smoke result `v2-rpcs3-20260613-smoke46`: canonical Tower flow completed
  all 40 steps and launched activity BAP, but the live final screenshot ended
  in orbit with Bungie error code `baboon`, not Tower HUD. Final trace summary:
  `502` frames total; primary activity conn1 had `188` frames and `134`
  selected-account events, followed by retry selected-account connections
  conn2/conn3/conn4. The intended protocol change worked: `0x2f` received no
  fallback response and late `0x0f` polls no longer produced candidate-only
  minimal `0x05/6` spam. The remaining blocker moved earlier into branch/state
  modeling around the late kind-`0x06` request family and missing or
  phase-shifted gold world-state response bursts.
- [x] Broaden the narrow A002/621094 kind-`0x06` content-family matcher for the
  smoke46 live shape. The captured fixture still must have body length `110`,
  trailer `00000008`, and the stable 25-byte `a002/621094` body prefix, but it
  can now match live body length `115` with trailer `00000030` as well as the
  earlier smoke35 body length `116` with trailer `00000040`. This remains a
  semantic-header match, not ordinal fallback.
- [x] Add a writer-acknowledged selected-account fixture response path. Smoke47
  showed the reader could process the next client frame before the writer
  flushed the `0x30 -> 0x09 kind=0x12` response, causing a terminal
  `0x0e`/`porpoise` branch. Selected-account fixture bursts now still go
  through the writer goroutine, but the handler waits until the burst is
  written before reading the next frame.
- [x] Smoke result `v2-rpcs3-20260613-smoke47`: regression evidence for the
  queued-writer race. The canonical flow completed all 40 steps and opened
  activity BAP, but selected-account stopped at
  `03 11 25 15 25 30 25 0e`; the `0x30` refresh response appeared only after
  the next `0x25`, and the final live screenshot was `porpoise`.
- [x] Smoke result `v2-rpcs3-20260613-smoke48`: writer-acknowledged
  selected-account fixture bursts fixed the smoke47 ordering regression. The
  primary activity stream returned to the long branch with `133`
  selected-account events, the `0x30` response landed in-order, the smoke46
  A002/621094 `115`/`00000030` candidate produced exact gold
  `0x09 kind=0x05 len=63`, and final visual evidence reached an in-world
  HUD/radar/XP-bar state with partial geometry. Stable Tower HUD is still not
  proven.
- [x] Add a narrow composite selected-account kind-`0x06` matcher for the
  35-byte live body that combines `c0a007e027` with `c12000b4`. It emits the
  named `c12000b4` response burst (`0x01/302`, `0x02/5`) followed by the
  `c0a007e027` burst (`0x05/45`) as one writer-acknowledged batch.
- [x] Add a second narrow selected-account kind-`0x06` content-family matcher
  for the `c0a001e1124a` world-state prefix plus a live `c1200074` tail. It
  maps the smoke49 78-byte live shape back to gold's 57-byte fixture only when
  the live body starts with the captured prefix and has the exact 21-byte
  `c1200074` tail.
- [x] Smoke result `v2-rpcs3-20260613-smoke49`: canonical Tower flow completed
  and activity BAP opened, but the final live screenshot stayed on black
  loading/spinner and an extra 60-second wait ended at `baboon`, not Tower HUD.
  The new 35-byte composite matcher was not exercised. The run identified the
  78-byte `c0a001e1124a + c1200074` shape and showed the separate
  `c12000b4 -> 0x01/302,0x02/5` and `c0a007e027 -> 0x05/45` requests still
  occur independently in that branch.
- [x] Smoke result `v2-rpcs3-20260613-smoke50`: canonical Tower flow again
  completed and activity BAP opened, but the visual result remained black
  loading followed by `baboon`. The smoke49 `c0a001e1124a + c1200074` matcher
  was not exercised; this branch produced alternate live kind-`0x06` shapes
  around declared lengths `182`, `85`, `22`, and `32`, including separate
  `c1200074`, `c12000b4`, and `c0a007e027/c0e009a240` content.
- [x] Add a narrow composite selected-account kind-`0x06` matcher for the
  smoke50 32-byte `c0a007e027/c0e009a240` body. It only matches the exact
  `c0a007e027` prefix plus `c0e009a240...0000020420` child and trailer
  `000000a0`, then emits the existing `c0a007e027` `0x05/45` status fixture.
- [x] Smoke result `v2-rpcs3-20260613-smoke51`: canonical Tower flow completed
  and activity BAP opened. The flow briefly reached an in-world HUD/radar/XP
  state with partial geometry, then an extra wait returned to orbit with
  Bungie error `baboon`. Final trace summary: `509` BAP frames; main conn0
  had `115` frames, primary activity conn1 had `227` frames and `163`
  selected-account events, and retry activity conns 2/3/4 opened afterward.
  The new `c0a007e027/c0e009a240` composite matcher was not exercised in this
  run because the branch split into separate `c0e009a240` and `c0a007e027`
  requests; the exact `c0a007e027` request still produced the expected
  `0x05/45` row.
- [x] Add phase-sensitive trailer dispatch for the exact short kind-`0x06`
  `c0a00620256080` body. Gold and v1 show this body can legitimately receive
  `0x05/45` early, but later repeats with different trailers are silent; v2
  now accepts only the known early trailers `00000180` and `00000200` for this
  body instead of treating every repeated body as response-bearing.
- [x] Smoke result `v2-rpcs3-20260613-smoke52`: canonical Tower flow completed
  and activity BAP opened, but the scripted final screenshot was black loading
  with spinner and the final live screenshot was orbit with Bungie error
  `baboon`. Final trace summary after the completed run flushed retry
  sessions: `461` BAP frames; main conn0 had `129`
  frames, primary activity conn1 had `194` frames and `138`
  selected-account events, and retry activity conns 2/3/4 opened afterward,
  with conn4 reaching `57` frames.
  The new phase-sensitive `c0a00620256080` rule worked: the early
  `00000200` instance still emitted `0x05/45`, while later repeats such as
  `00000380` and `00000600` stayed silent. This removed stale duplicate status
  rows, but did not stabilize Tower.
- [x] Add a narrow composite selected-account kind-`0x06` matcher for the
  smoke52 `c0a006220094` prefix-plus-tail request. It matches the gold
  captured 16-byte `c0a006220094` body with trailer `00000800` only when the
  live body is exactly the captured prefix plus tail
  `00000ac6618a1b028019882250` and the live trailer is `0000001c`, then emits
  the existing `0x05/62` status fixture.
- [x] Smoke result `v2-rpcs3-20260613-smoke53`: canonical Tower flow completed
  and activity BAP opened. The normal final screenshot reached an in-world
  HUD/radar/XP-bar state with broken/incomplete geometry, then an extra
  60-second wait returned to orbit with Bungie error `baboon`; stable Tower
  HUD is still not proven. Final trace summary: `457` BAP frames; main conn0
  had `133` frames, primary activity conn1 had `194` frames and `138`
  selected-account events, retry conn2 had `42` frames/`24` selected events,
  conn3 had `39` frames/`23` selected events, and conn4 had `49` frames/`12`
  selected events. The new `c0a006220094` composite matcher was not exercised:
  smoke53 emitted `c0a006220894` with trailer `00000800` at conn1/order `299`,
  while smoke52 had the `c0a006220094` composite at that order. Gold has
  `c0a006220894`/`00000600` followed by
  `c0a006220094`/`00000800 -> 0x05/62`; the v1 replay has
  `c0a006220894`/`00000800` followed by
  `c0a006202560c0 -> 0x05/53` and
  `c0a006220094`/`00000a00 -> 0x05/62`. This leaves the next target at the
  branch condition that makes v2 skip the follow-up `c0a006220094` request.
- [x] Smoke result `v2-rpcs3-20260613-smoke54`: canonical Tower flow completed
  and activity BAP opened. This no-code rerun disproved a stable smoke53
  branch regression: the primary selected-account stream followed the v1-like
  early sequence `03 11 25 15 25 15 30 ...` with exact-prefix score `32`
  against the v1 replay baseline. It exercised the late
  `c0a006220094 -> 0x05/62` path at conn1/order `256`, while still not
  stabilizing Tower. The 25-second post-launch screenshot was still ship
  flight, and the 45-second screenshot was black loading with spinner. Final
  trace summary: `341` BAP frames; main conn0 had `179` frames, primary
  activity conn1 had `144` frames and `138` selected-account events, and retry
  conn2 had `18` frames/`14` selected events. Diff-of-diffs still marks the
  second selected-account heartbeat as candidate-only by one body byte
  (`0x2e0` vs gold/v1 `0x2a0`), but smoke54 proves the early packet ordering
  itself is timing/branch-variable rather than deterministically wrong.
- [x] Smoke result `v2-rpcs3-20260613-smoke55`: canonical Tower flow completed,
  reached Tower/in-world HUD briefly, then returned to orbit with Bungie error
  `baboon`. The failure-window trace summary before the extra post-error
  keepalive tail was `462` BAP frames; main conn0 had `137` frames, primary
  activity conn1 had `191` frames / `137` selected-account events, and retry
  activity conns 2/3/4 opened afterward. The primary activity session closed
  client-side at `07:29:51` after v2 stayed silent on the
  non-gold `c0a000e1124a` `210`-byte/trailer-`00000500` and
  `c0a00161124a` `57`-byte/trailer-`0000000c` pair, later emitted only one
  branch-shifted `0x0b/1691`, then drained into silent `0x2f`/`0x0f`/`0x06`
  polling. The later main `0xab` status report at context `102` has payload
  length `2364` and contains `127.0.0.1:30001` plus repeated `NO CONNECTION`,
  confirming an activity/world connection failure rather than a graphics-only
  issue. Because RPCS3 was left running after the visible error, the aggregate
  trace later grew to `632` frames from post-failure main keepalives and retry
  traffic; use the activity close plus the main `0xab` as the failure boundary.
- [x] Resolve the smoke55 30-45s activity termination: added a guarded
  `c0a00161124a` 57-byte sibling matcher for the same world-state burst as
  gold's `c0a001e1124a` request, then reran the canonical Tower flow as
  `v2-rpcs3-20260613-smoke56`. The smoke56 run took a gold-like
  `c0a001e1124a` branch and emitted
  `tower-solo-gold-selected-account-kind-06-20` at request context `57`,
  returning `0x05/63 + 0x0b/1691`, followed by the expected
  `0x01/302 + 0x02/5` at context `58`. The primary activity connection stayed
  open from `07:53:31.655` to `07:55:19.366`, with `201` frames and `145`
  selected-account events, so the original 30-45s close was moved past the
  requested 60-second window. The later post-threshold failure remains:
  activity retry sessions opened afterward, and main `0xab` context `99`
  contains `127.0.0.1:30001` plus repeated `NO CONNECTION`.
- [ ] Resolve the current Tower blocker: smoke32 proves the missing early
  `0x30`/`0x12` branch is no longer the blocker, smoke33 fixed the next
  wrong-timed keepalive response, smoke35 proves ordinal-mismatched `0x06`
  responses should stay silent, smoke37 proves one narrow late family match is
  branch-dependent, smoke38/smoke39 did not reach selected-account, smoke40
  reached `0x01f8` but stopped before inventory/Director until stale
  runtime-key handling was fixed, smoke41 validated that fix but was
  interrupted before a clean launch, smoke43 exposed stale persisted resource
  cursors, smoke44 validates the clean launch/activity path again, smoke45
  proves the missing `0x05/63` row can be reached with the existing matcher,
  smoke46 proves `0x2f`/late `0x0f` should stay silent on the default primary
  branch, and smoke48 proves v2 can reach an in-world HUD/radar state after
  the writer-ack and A002/621094 fixes. Smokes49/50 prove the next late
  kind-`0x06` composite matchers are branch-dependent and do not by themselves
  stabilize Tower, smoke51 proves the `c0a007e027/c0e009a240` branch can
  split back into separate requests while still ending in `baboon`, and
  smoke52 proves trailer-phase suppression for repeated `c0a00620256080`
  status rows is necessary but insufficient, and smoke53 shows the
  `c0a006220094` composite matcher is branch-dependent: the run instead took a
  `c0a006220894`/`00000800` path and skipped the follow-up
  `c0a006220094` request. Smoke54 shows that branch is not stable: a no-code
  rerun took the v1-like early ordering and exercised `c0a006220094 -> 0x05/62`
  while still black-loading by the 45-second screenshot. Smoke55 proves Tower
  entry but also proves the remaining blocker is holding the activity/world
  session: the client reports main `0xab` `NO CONNECTION` after missing or
  phase-shifted late selected-account state rows. Smoke56 resolves the
  immediate 30-45s world-state burst gap and keeps primary activity alive for
  roughly `108` seconds, but the later activity close/retry path still ends in
  the same main `0xab` `NO CONNECTION` report. Model or safely fixture-dispatch
  those post-threshold `0x06`, `0x05`, `0x0b`, `0x12`, `0x24`, reconnect, and
  state rows without broad cross-kind replay, broad one-shot fixture
  suppression, automatic minimal late-poll
  statuses, or ordinal fallback for content-keyed `0x06` requests.

## Diff-Based Debugging

- [x] Add executable `tools/diff_bap_traces.py diff-of-diffs` support and
  document its v2-vs-replay-vs-gold usage.
- [x] Run initial packet-ID sequence comparison for
  `.d1/runlogs/v2-rpcs3-20260613-smoke4/decrypted_bap.jsonl` against
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` and
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl`
  using `tools/diff_bap_traces.py summary`, `compare`, and `diff-of-diffs`.
- [x] Run initial byte-level diffs with `tools/diff_bap_traces.py bytes` for
  the pre-selected-account main connection.
- [x] Re-run packet-ID diff and diff-of-diffs after smoke6; confirm v2 now emits
  the early bootstrap `0x7b`, `0x20/0x21`, and `0x15/0x16`, and that later
  gold/replay `0x01f8` traffic was not reached because the YAML flow stopped at
  character-select matching.
- [x] Re-run byte-level and diff-of-diffs checks after smoke8/smoke9; confirm
  the selected-character `0x7b` is capture-backed and that the only remaining
  five-byte selected-character delta was introduced by the v1 replay server.
- [x] Re-run packet-ID sequence comparisons after smoke10/smoke11; confirm the
  `0x02be` resource-side-effect ordering now matches v1 through ctx8 and the
  next mismatch is the `0x20`/`0x12` transition before selected-account.
- [x] Re-run packet-ID and byte-level diffing after smoke14-smoke17; confirm
  smoke17 matches gold ordering for the deferred Director batch and that the
  remaining divergence is after returning from the black Director load to
  orbit.
- [x] Diff repeated post-smoke17 `0x02be` generated requests against gold and
  v1 replay; v2 currently remains in an orbit keepalive loop and answers those
  requests with compact statuses instead of reaching launch/selected-account.
  The fix added post-Director `0x02be` resource pushes and subtype-4 `0x2b`.
- [x] Re-run packet-ID and byte-level diffs after v2 reaches selected-account,
  especially
  selected-account `0x08/0x09`, generated `0x0a/0x0b`, `0x7b`, `0x2a/0x2b`,
  `0x10/0x11`, and `0x12d`.
- [x] Re-run packet-ID and diff-of-diffs checks after smoke26/smoke27; confirm
  the `0x0c`/`0x0d` probe branch is gone, the extra local `0x15` len-10
  request is retail-silent, and v2 now reaches the later selected-account
  `0x06` activity/session burst area before closing.
- [x] Re-run packet-ID, byte-level selected-account diffs, and diff-of-diffs
  after smoke28; confirm the next v2-specific early divergence is missing
  gold/v1 `0x30` plus `0x09 kind=0x12`, while later `0x06` cadence and
  response sizes still diverge from gold.
- [x] Re-run packet-ID and diff-of-diffs after smoke29/smoke30; confirm the
  provisional `0x12` row now appears in v2, but diff-of-diffs still marks
  gold's client `0x30` as candidate-missing while v1 has it exactly.
- [x] Re-run selected-account comparison after smoke31; confirm the v2 live
  branch now aligns with v1 through `03 11 25 15 25 15`, but still lacks v1's
  next `0x30` and matching `0x09 kind=0x12`.
- [x] Re-run selected-account comparison after smoke32; confirm v2 now reaches
  the v1 `0x30` branch and matches through the `0x09 kind=0x12` refresh row.
  At wider limits, the next v2-vs-v1 mismatch is later in the activity burst:
  v2 sends `... 11 15 06 06 06 06 24 ...` where v1 sends
  `... 11 15 06 06 24 06 ...`.
- [x] Re-run selected-account comparison after smoke33/smoke34; confirm the
  wrong-timed keepalive-four response was the first post-`0x30` cadence
  divergence and that shifting it to ordinal 6 improves the branch to
  `... 11 15 06 06 06 24 ...`. The broad one-shot fixture experiment in
  smoke34 regressed to `... 11 15 06 06 06 06 24 ...` and was reverted.
- [x] Re-run selected-account comparison after smoke35; confirm content-gated
  `0x06` dispatch removes mismatched ordinal `0x06` responses, reaches Tower
  Plaza loading, and exposes the next missing/phase-shifted selected-account
  area around gold's later `0x06 decl=110 -> 0x09 kind=0x05 len=63` response
  and subsequent terminal/baboon rows.
- [x] Re-run selected-account comparison after smoke37; confirm the valid run
  did not exercise the smoke35 116-byte `a002/621094` candidate, instead
  following a v1-like late branch around the first large kind `0x06` response.
  Keep using packet-ID sequence diffs, byte-level selected-account diffs, and
  diff-of-diffs to distinguish server regressions from branch variance and
  overly hard-coded replay substitutions.
- [x] Re-run packet-ID, byte-level selected-account diff, and diff-of-diffs
  after smoke44. The run aligns with v1/gold through launch/activity setup and
  reaches the v1-like selected-account branch again. Diff-of-diffs marks many
  early selected-account deltas as shared with the v1 replay baseline, while
  still exposing candidate-specific and hard-coded areas: first heartbeat
  `0x25` is candidate-only with a one-byte body delta, later `0x06` cadence
  diverges around gold's `0x06 decl=65/128/110` cluster, and gold's
  `0x09 kind=0x05 len=63` row is still missing/shifted.
- [x] Re-run packet-ID, byte-level selected-account diff, and diff-of-diffs
  after smoke45. The longer observation produced `175` selected-account events
  and reached an exact candidate match for gold's `0x09 kind=0x05 len=63` row,
  so that row is not the active missing fixture. The remaining candidate-only
  area is the late-poll/minimal-status-heavy branch: extra `0x0f` polls,
  repeated minimal `0x05/6` responses, too few `0x0b` world-state rows, a
  `0x2f` request branch, and session close. Diff-of-diffs totals were
  `both-exact=51`, `candidate-only=5`, `baseline-only=4`, `shared=57`, and
  `different=46`, with many early deltas still shared with v1 replay.
- [x] Re-run packet-ID and diff-of-diffs after smoke46. The final stopped run
  produced `502` BAP frames and `134` selected-account events on the primary
  activity connection before retry connections. The primary branch now matches
  v1 semantics for the `0x2f` high-water request and late `0x0f` polls: v2
  leaves them silent instead of sending candidate-only `0x05/6` statuses.
  Diff-of-diffs still shows the real gap around the late `0x06` family and
  missing gold response bursts, especially gold's repeated `0x05/63`,
  `0x0b/1691`, `0x01/302`, `0x02/5`, and short `0x0b/18` world-state rows.
- [x] Re-run packet-ID and diff-of-diffs after smoke47/smoke48. Smoke47
  exposed a queue-ordering regression where the `0x30` refresh response was
  written after the next `0x25` request and the client terminaled with
  `porpoise`. Smoke48 validated the writer-ack fix: `0x30` received
  `0x12/62` in-order, the selected-account sequence returned to the long
  smoke46-like branch, and the A002/621094 `115`/`00000030` request matched
  gold's `0x05/63`. Diff-of-diffs totals were `both-exact=53`,
  `candidate-only=3`, `baseline-only=19`, `shared=14`, and `different=74`;
  the current gap has moved to later selected-account state/fixture semantics
  after partial in-world HUD/radar entry.
- [x] Re-run packet-ID, byte-level selected-account diffing, and diff-of-diffs
  after smoke49/smoke50. Smoke49 produced `478` BAP frames, primary activity
  conn1 with `136` selected-account events, and diff-of-diffs totals
  `both-exact=52`, `candidate-only=4`, `baseline-only=13`, `shared=16`, and
  `different=78`; it exposed the 78-byte `c0a001e1124a + c1200074` family but
  did not exercise the 35-byte composite matcher. Smoke50 produced `446` BAP
  frames, primary activity conn1 with `142` selected-account events, and
  diff-of-diffs totals `both-exact=54`, `candidate-only=2`,
  `baseline-only=4`, `shared=57`, and `different=46`; it followed an alternate
  late branch with different kind-`0x06` composite shapes and still ended in
  black loading plus `baboon`.
- [x] Re-run packet-ID, byte-level selected-account diffing, and diff-of-diffs
  after smoke51. The final trace produced `509` BAP frames and primary
  activity conn1 with `163` selected-account events. Direct selected-account
  compare against `tower-solo-gold` reported `matched=109`, `replaced=49`,
  `deleted=21`, and `inserted=30`; raw byte diffing reported
  `equal_packets=73`, `changed_packets=36`, `unmatched_packets=0`, and
  `total_byte_diffs=911`. Diff-of-diffs against the v1 replay and gold
  reported `both-exact=52`, `candidate-only=4`, `baseline-only=21`,
  `shared=26`, and `different=60`, with the current evidence still pointing at
  late selected-account `0x06`/`0x0f`/`0x2f` branch semantics rather than a
  solved Tower path.
- [x] Re-run packet-ID summary, byte-level selected-account diffing, and
  diff-of-diffs after smoke52/smoke53. Smoke52's completed trace now totals
  `461` frames, with conn1 still at `194` frames and `138` selected events.
  Smoke53 totals `457` frames, again with conn1 at `194` frames and `138`
  selected events, but it ends in broken in-world geometry followed by
  `baboon`. Direct compare of smoke53 conn1 against `tower-solo-gold` reported
  `matched=95`, `replaced=22`, `deleted=24`, `inserted=54`. Diff-of-diffs
  against v1 replay/gold reported `both-exact=50`, `candidate-only=6`,
  `baseline-only=5`, `shared=65`, and `different=37`. Exact search shows the
  new `c0a006220094` matcher was not exercised in smoke53; the run emitted
  `c0a006220894`/`00000800` at conn1/order `299` instead.
- [x] Re-run selected-account prefix analysis and trace summaries after
  smoke55/smoke56. Smoke55 identified the missing world-state burst around
  `c0a000e1124a`/`c0a00161124a` and main `0xab` `NO CONNECTION`; smoke56
  confirmed the `0x05/63 + 0x0b/1691` burst is now sent before the original
  failure window, while the remaining disconnect has moved to the later
  post-`07:55:19` activity retry path.
- [x] Use `tools/analyze_selected_account.py --compare --events` for
  selected-account kind sequences and response burst alignment.
- [x] Extend `tools/analyze_selected_account.py` with `--live-jsonl` so v2 BAP
  event JSONL traces can be compared directly as the live side without a
  separate text server log.
- [x] Extend `tools/analyze_selected_account.py` with `--prefix-family` and
  `--prefix-only` so late selected-account kind-`0x06` body families can be
  inspected with nearby request/response windows across v2, v1 replay, and
  gold captures before adding new fixture mappings.
- [x] Use "diff of diffs": compare `(v2 vs gold)` against
  `(v1 replay vs gold)` to identify where v1 progress depends on hard-coded
  replay substitutions that v2 should model semantically.
- [x] Treat broad cross-kind replay behavior as suspect unless the diff of
  diffs shows it matches gold packet semantics. v2 selected-account fixture
  resolution is guarded to reject cross-kind fixture consumption; only same-kind
  ordinal shifts and content-keyed kind `0x06` family matches are allowed.
- [x] Re-test the late Tower activity termination after smoke82/smoke83.
  Smoke82 proved that the post-Auth heartbeat bridge moved but did not solve
  the failure: the activity stream still retried after silent late kind `0x06`
  polls. Diffing against `rpcs3-tower-20260611-currentpass` showed the old
  successful branch kept activity alive by sending compact `0x05/6` statuses to
  late unmatched kind `0x06` polls after Auth9 and heartbeat. Smoke83 validates
  the narrowed v2 policy: main conn0 stayed alive `485.6s`, primary activity
  conn1 stayed alive `287.2s`, no retry activity sockets opened, and no
  post-launch `baboon`/world-loss report appeared.

## Assumptions

- [x] `v2/` stays inside the current Go module, not a nested module.
- [x] Use pure-Go SQLite via `modernc.org/sqlite`.
- [x] v2 may use capture-derived fixtures for unknown bodies, but runtime flow
  is state-machine driven and DB-backed.
- [x] v1 remains untouched except for docs/progress references to the new v2
  server.
