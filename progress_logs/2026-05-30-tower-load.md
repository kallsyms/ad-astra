# Tower Load Progress - 2026-05-30

This progress log tracks the next private-server milestone: selecting the Titan,
opening the Director, selecting Tower, clicking Launch, and loading into the
Tower. It is a work log, not a source-of-truth packet map.

## Goals

- [x] Create a deterministic YAML input flow that extends Titan select through
  Tower launch.
  - Start from `tools/input_examples/select_titan_two_chars.yml`.
  - Use screen references already captured for title, character select,
    Director shell, and Solar System map.
  - Use concrete timed stick inputs for cursor movement. Do not use
    `cursor goto`/`move_cursor`, because it is too fragile on the black Director
    shell.
  - Required flow: select Titan, move to Set Destination, press Cross, wait for
    Solar System map, press Cross again while the cursor defaults over Tower,
    move to Launch, press Cross.
- [x] Review PS3 captures that reached Tower.
  - Start from `captures/2026-05-28_captures.md`.
  - Read each capture-local `LOG`.
  - Identify captures that enter Tower or interact with Zavala.
  - Compare BAP packet order and payload classes around destination selection
    and launch.
  - Note what appears request/response-gated versus tolerant of out-of-order
    replay.
- [ ] Implement server/replay findings.
  - Prefer concrete decoded handlers or generated response builders when the
    packet meaning is clear.
  - Keep blind replay only where packet structure is still unknown.
  - Add focused tests for ordering/fallback behavior.
  - [x] Rewrite captured BAP activity endpoint records to the local
    `127.0.0.1:30001` listener.
  - [x] Add `-bap-replay-peer-udp-endpoint none` so captured BAP peer endpoint
    records keep their response shape while advertising no usable P2P sockaddrs.
  - [x] Reuse the last captured `0x2b` response per `0x2a` subtype when the
    live client repeats the same peer/status query after the capture timeline
    has no exact match.
  - [ ] Continue Tower-load work from the no-P2P path by aligning the
    post-launch BAP/activity/session responses after the Tower launch click.
- [ ] Iterate in RPCS3.
  - Run the deterministic YAML against the current server build.
  - Capture screenshots at Director shell, Solar System map, Launch selected,
    loading screen, and Tower result/error.
  - Use server logs to identify the next missing packet boundary.
  - Repeat until the game loads into Tower, even if NPCs are absent or broken.

## Current Baseline

- The current server can reach the Director shell.
- Selecting "Set Destination" reaches the proper Solar System map.
- The replay session now repeats the last successful `0x02be` `0x0b` status
  when later repeated `0x02be` polls arrive after the capture tail is exhausted.
- The deterministic Tower-launch YAML is:
  `tools/input_examples/select_titan_launch_tower.yml`.
- Screenshot proving Director destination map render:
  `.d1/runlogs/repeat-02be-after-set-destination-select.png`.
- Calibrated Director-shell cursor movement without `move_cursor`:
  three holds of left stick `x=-0.55,y=0.25,duration=0.55`, then one hold
  `x=-0.55,y=0.50,duration=0.45`, then one correction hold
  `x=-0.55,y=0.45,duration=0.35` reached the Set Destination hover state in
  the current RPCS3 run.
- Calibrated Tower details launch movement:
  left stick `x=1.00,y=0.10,duration=0.45`, then `x=0.00,y=1.00,duration=0.35`,
  then `x=1.00,y=0.00,duration=0.30` reached the Launch button from the Tower
  details panel in the current RPCS3 run.
- Current Tower-load runs should use `-bap-replay-peer-udp-endpoint none`.
  With that flag, the client preserves the BAP launch path but does not start
  the peer-traffic branch; the remaining Tower blocker is activity/session
  state rather than bringing up peer traffic.

## 2026-05-30 Tower Boundary

- Latest local run: `.d1/runlogs/server-tower-20260530-0006.log`.
- Manual route reached Director with the background rendered, opened the Solar
  System map, selected Tower, hovered Launch, and clicked Launch.
- Result after Launch: `porpoise`, not the earlier Director `weasel`.
- Captured PS3 Tower-launch order after the launch click is:
  `0x12 -> 0x2a subtype4 -> 0x2a subtype2 -> 0x2a subtype1 -> 0x02be`,
  then `0x17 -> 0x2a subtype3 -> four 0x0c ACKs -> 0x10 -> 0x11 activity
  endpoint`, followed by a second BAP TCP connection. Current local runs
  intentionally neutralize the later peer endpoints with
  `-bap-replay-peer-udp-endpoint none`.
- Local replay matched through the first cluster and sent the `0x02be`
  response, but live then sent client `0xab`. The replay incorrectly jumped to
  a later captured `0xab`, skipping the captured `0x17`/`0x2a`/`0x0c`/`0x10`
  launch bootstrap and therefore never sent the `0x11` activity endpoint.
- Added a replay guard so early `0xab` status reports cannot advance across
  pending non-keepalive captured client requests. Next test should show whether
  the client proceeds to the `0x2a subtype3`, `0x0c`, and `0x10` endpoint
  requests naturally.

## 2026-05-30 No-P2P Endpoint Hypothesis

- The captured Tower P2P targets are advertised by BAP `0x2b` responses to
  `0x2a subtype=1`, not by the BAP `0x10 -> 0x11` activity TCP handoff.
- In `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap_titan_light8_tower_merge.jsonl`,
  `0x2b ctx=80` and `ctx=127` contain a 60-byte Demonware peer/security
  record with:
  - `bdSecurityID` `cb270b4d732282da`;
  - private endpoint `192.168.0.248:3074`;
  - public endpoint `66.44.24.102:3074`;
  - probable `bdSecurityKey` `41f4a260cc5968903ed83ec371bcc00f`.
- Added replay controls for testing whether the client can proceed without
  Demonware P2P:
  - `-bap-replay-peer-udp-endpoint none` zeroes both private/public sockaddrs
    inside peer-record-bearing `0x2b` replies while preserving the rest of the
    response.
  - `-bap-replay-peer-udp-endpoint drop` suppresses peer-record-bearing `0x2b`
    replies entirely.
- Keep `-bap-replay-activity-endpoint 127.0.0.1:30001` enabled during this
  test; that `0x11` path starts the second BAP TCP/activity connection and is a
  separate boundary from peer endpoint neutralization.
- `none` test:
  - Server log: `.d1/runlogs/server-tower-20260530-no-p2p-none.log`.
  - Flow log/screenshots: `.d1/runlogs/flow-tower-20260530-no-p2p-none`.
  - Result screenshot: `.d1/runlogs/no-p2p-none-after-wait.png`.
  - The flow reached Tower launch. Two peer-record `0x2b` responses were sent
    with `peer_udp_endpoint_rewritten=true`.
  - No peer session negotiation started after launch; only NAT traversal
    keepalives/responses remained.
  - Result was still `porpoise`, so removing usable peer endpoints avoids the
    peer-traffic branch but does not satisfy activity/session state by itself.
- `drop` test:
  - Server log: `.d1/runlogs/server-tower-20260530-no-p2p-drop.log`.
  - Flow log/screenshots: `.d1/runlogs/flow-tower-20260530-no-p2p-drop`.
  - Result screenshot: `.d1/runlogs/no-p2p-drop-after-wait.png`.
  - The server suppressed the first peer-record `0x2b` response at context 34.
  - The main BAP connection disconnected almost immediately after suppression,
    before activity endpoint handoff, and the game showed `weasel`.
  - Conclusion: keep a subtype-1 `0x2b` response, but zero/neutralize the
    embedded peer sockaddrs rather than omitting the response.

## 2026-05-31 No-Peer Tower Retests

- Added a guarded selected-account replay fallback for the no-peer activity
  path: if live activity BAP sends selected-account kind `0x0e` while the
  capture has only selected-account-only `0x24`/`0x13`/`0x15`/`0x25` requests
  before the next `0x09` burst, replay that burst instead of leaving the live
  terminal request unanswered. Test coverage:
  `TestCaptureReplaySelectedAccountNoPeerTerminalPromotesCollapsedCapturedBurst`.
- Focused verification passed:
  `go test ./internal/bap ./cmd/d1-server`.
- Retest with main `tower-launch-20260529`, activity
  `tower-launch-20260529` connection 1, and
  `-bap-replay-peer-udp-endpoint none`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-no-p2p-collapsed0e.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-no-p2p-collapsed0e/`.
  - Result screenshot:
    `.d1/runlogs/collapsed0e-30s-after-flow.png`.
  - Result remained `porpoise`.
  - The flow did launch Tower; step 23 shows the Tower countdown, and the
    post-flow screenshot is the loading screen before the later error.
  - Activity connection 1 in `tower-launch-20260529` has no captured
    selected-account kind `0x0e`. The live activity connection sends kind
    `0x0e` after kind `0x25`; the fallback answered from the next captured
    `0x24` burst, then the activity connection disconnected. This is useful
    evidence but not a clean semantic match.
- Retest with main `tower-launch-20260529`, activity
  `tower-load-20260528` connection 2, and
  `-bap-replay-peer-udp-endpoint none`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-no-p2p-towerload2-aftercollapse.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-no-p2p-towerload2-aftercollapse/`.
  - Result screenshot:
    `.d1/runlogs/towerload2-aftercollapse-30s-after-flow.png`.
  - Result remained `porpoise`.
  - This activity capture has a terminal selected-account kind `0x0e` whose
    stable selector matches the live request, and the server sent the terminal
    `0x09` burst (`ctx=20/21`) instead of the unrelated `0x24` burst. The main
    BAP connection still disconnected after the post-activity `0x2a subtype=3`
    response.
- Current concrete boundary with BAP peer set to `none`:
  - Main BAP reaches the Tower launch countdown, starts loading, advertises the
    activity TCP endpoint, opens the activity BAP connection, and gets through
    selected-account activity setup far enough to answer live kind `0x0e`.
  - Main then receives early `0xab`, gets the promoted post-activity state
    frames, sends `0x2a subtype=3`, receives the captured/replayed `0x2b`
    subtype-3 response plus associated state frames, and disconnects with
    `porpoise` a few seconds later.
  - The next likely question is whether `-bap-replay-peer-udp-endpoint none`
    removes a world/session endpoint that the retail client still requires for
    Tower load, or whether the main replay is still too desynced after the
    early `0xab`/`0x2a subtype=3` collapse.

## Runtime Commands

Server baseline:

```sh
.d1/bin/d1-server-current -https-accept-cleartext \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -signon-feature-flags 0 \
  -lobby-tcp 127.0.0.1:3074 \
  -stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075 \
  -bap-push-mode off \
  -bap-0a-response off \
  -signon-retail-content-config \
  -signon-retail-content-base-url http://127.0.0.1:8080/retail/v1 \
  -content-manifest-file captures/ps3/content/cdn-manifest-51273.pb \
  -bap-tcp 127.0.0.1:7501 \
  -bap-advertise 127.0.0.1:7501 \
  -bap-replay-capture titan-light8 \
  -bap-replay-peer-udp-endpoint none
```

RPCS3 baseline:

```sh
uv run tools/rpcs3ctl.py start \
  --boot-path "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  --wait-pine 10
```

## 2026-05-31 Addendum: BAP Peer None And 0x1c Probe

- Goal: continue Tower-load work with `-bap-replay-peer-udp-endpoint none`
  after identifying that Tower captures contain a later all-zero `0x10`
  activity endpoint exchange that includes server `0x1c` followed by client
  `0x1d`.
- Implemented a replay alignment improvement for synthetic/order-correct
  captures: if an all-zero activity endpoint request is about to be answered
  from an older queued `0x10 -> 0x11` exchange, the queued exchange can yield
  to a later timeline exchange that contains `0x1c`. Added tests:
  - `TestCaptureReplayZeroActivityEndpointPrefersApplicationChallenge`
  - `TestCaptureReplayQueuedZeroActivityEndpointYieldsToApplicationChallenge`
- Verification passed:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Retest with normal `none` mode and no forced `0x1c`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-no-p2p-yield-1c.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-no-p2p-yield-1c/`.
  - Result: still `porpoise`. Main BAP reached `0x10 -> 0x11`, opened the
    activity connection, progressed through activity selected-account setup,
    then disconnected after post-activity `0xab` and `0x2a subtype=3`.
- Experimentally forced the later capture-wide `0x10 -> 0x11 + 0x1c` branch:
  - Server log:
    `.d1/runlogs/server-tower-20260531-no-p2p-force-1c.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-no-p2p-force-1c/`.
  - Result: worse. Server sent `0x11` and `0x1c`, but the client did not reply
    with `0x1d`; it closed the BAP connection and later surfaced `weasel`.
  - That force path was removed. The likely reason is replay-state mismatch:
    the real `0x1c` branch is not just a standalone challenge; in the hardware
    capture it occurs at a later branch after specific preceding record/state
    pushes. Sending `0x1c` without reaching that branch appears invalid to the
    client.
- Current conclusion:
  - `none` mode successfully avoids bdDTLS/P2P startup, but Tower still fails
    after the activity handoff.
  - The next useful work is not to blindly send `0x1c`; it is to align the main
    replay to the later Tower branch that naturally leads to `0x1c/0x1d`, or
    to decode the post-activity `0xab` and `0x2a subtype=3` payloads enough to
    synthesize the equivalent state transition.

## 2026-05-31 Addendum: Scripted Flow And Activity Terminal Boundary

- Use the deterministic YAML flow for Tower iterations:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input should be reserved for calibrating or recovering the flow, not
  for judging server behavior.
- Fixed the no-peer activity-endpoint bypass wiring: CLI value `none`
  normalizes to peer endpoint mode `empty`, so server-side checks must compare
  against `empty`, not the literal string `none`. After this fix, a no-peer
  all-zero `0x10` request reaches the expected `0x11` activity endpoint plus
  post-launch `0x7b` state burst.
- Verification passed after the replay/server changes:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Retest with main `tower-launch-20260529`, activity
  `tower-load-20260528` connection 2, peer endpoint `none`, main terminal mode
  `minimal`, and activity terminal mode `capture`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-nopeer-activity-capture-terminal.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-nopeer-activity-capture-terminal/`.
  - Main BAP reached Tower launch and sent the no-peer `0x10 -> 0x11`
    activity endpoint response. The activity BAP connection opened on
    `127.0.0.1:30001`.
  - Activity selected-account then diverged from the hardware capture. Live
    sent selected-account kind `0x0e` at context 11 after two repeated
    kind-`0x25` requests were deferred; in the captured activity connection,
    the matching terminal kind `0x0e` is much later at context 61 after many
    additional selected-account request/response bursts.
  - In activity terminal `capture` mode, the server began sending the captured
    terminal response batch (`0x09` contexts 20 and 21 after renumbering), but
    the client reset the TCP connection during the write. This strongly
    suggests the captured terminal batch is not valid for the live no-peer
    terminal request as-is.
  - In prior activity terminal `minimal` mode, the client survived longer but
    still errored after loading/Contacting Servers. The blocker is therefore
    not just "large captured terminal batch crashes client"; the activity
    selected-account state is still semantically incomplete.
- Quick diagnostic with activity terminal mode `drop-0b`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-nopeer-activity-drop0b-terminal.log`.
  - Result: this run failed earlier on the main BAP connection with `weasel`,
    before reaching character select. The live client sent a second `0x02be`
    generated-completion request before the two generated ACKs that precede it
    in the capture. The replay deferred that `0x02be`, later emitted the ACK
    responses plus four queued `0x7b` frames and the deferred `0x0b`, and the
    client disconnected immediately.
  - Treat this as a separate replay-order fragility. It does not prove
    `drop-0b` is good or bad for the activity terminal boundary because the
    activity connection was never reached in that run.
- Current concrete blockers:
  - Main replay is still order-fragile around the character-select `0x02be`
    / generated-ACK boundary when the client emits requests in a slightly
    different order than the capture.
  - When main replay reaches Tower launch, activity replay is not handling the
    selected-account request stream semantically. The live no-peer branch asks
    for terminal kind `0x0e` far earlier and with different tail fields than
    the hardware capture. Replaying the captured terminal batch or a one-frame
    minimal terminal response is insufficient.

## 2026-05-31 Addendum: Scripted Tower Retest And Terminal `0x0e`

- Driver policy for these runs: use the YAML flow, not manual input, for any
  server behavior verdict:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual pad/cursor input should only be used to calibrate or recover the YAML
  flow and should be called out separately when it happens.
- Fixed the early generated-completion ordering problem from the prior
  `drop-0b` diagnostic. When live sends generated request `0x02be` before the
  capture's intervening generated ACKs, replay now promotes the skipped server
  burst for that `0x02be` immediately instead of deferring it behind the ACKs.
  Verification:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Tightened selected-account replay alignment:
  - Selected-account kind `0x25` is now treated as a fallback-shaped request,
    alongside the existing `0x0c`, `0x0d`, and `0x15` families.
  - The fallback scan now stops at intervening selected-account requests with
    the same id but nonmatching payloads, preventing a live fallback request
    from skipping too far forward in the captured activity timeline.
  - If live sends selected-account terminal kind `0x0e` early, replay can scan
    forward to the later captured terminal `0x0e` with matching stable bytes
    and apply the configured terminal response policy from that point.
- Retest with main `tower-launch-20260529`, activity
  `tower-load-20260528` connection 2, peer endpoint `none`, main terminal mode
  `minimal`, activity terminal mode `minimal`, activity pacing enabled:
  - Server log:
    `.d1/runlogs/server-tower-20260531-084350-reachability.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-084350-reachability/`.
  - Result: scripted flow selected the Titan, reached the Director, launched
    the Tower, opened the activity BAP connection, then ended in `porpoise`.
  - Activity selected-account replay now got through repeated live `0x25`
    requests and returned responses up to context 29. The final live terminal
    kind `0x0e` still received no response in this first run, so the client
    disconnected.
- Retest after adding future-terminal `0x0e` fallback:
  - Server log:
    `.d1/runlogs/server-tower-20260531-085317-terminal-fallback.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-085317-terminal-fallback/`.
  - Result: scripted flow again reached Tower launch and activity BAP, then
    ended in `porpoise`.
  - Activity selected-account now answered live terminal kind `0x0e`, but in
    `minimal` mode the selected response was a 23-byte `0x05` frame. The
    client reset the activity TCP connection immediately after receiving that
    frame.
- Attempted to test activity terminal mode `first`, but input gating became
  the limiting factor rather than server behavior:
  - `.d1/runlogs/server-tower-20260531-090010-terminal-first.log` used the
    normal YAML flow, but the stale Director-card image assertion failed after
    the visible card changed to level 2/light 8. Tower was not launched.
  - `.d1/runlogs/server-tower-20260531-090615-terminal-first-nogate.log` used
    a temporary no-card-gate flow, but the flow pressed through the Director
    too early and did not open the destination map. Tower was not launched.
  - These runs are input-calibration evidence only. They do not prove whether
    activity terminal mode `first` is accepted or rejected.
- Current concrete blocker:
  - The main replay can now reach Tower launch with peer endpoint `none`, and
    the activity BAP selected-account stream gets past the repeated `0x25`
    boundary.
  - The live no-peer branch reaches selected-account terminal kind `0x0e` much
    earlier than the hardware capture and with different trailing payload
    fields. A minimal 23-byte `0x05` response is not accepted; the client
    resets the activity TCP connection. The next useful step is either to make
    the YAML Tower-launch flow robust enough to test the captured terminal
    `first` response mode, or to decode/generate the terminal `0x0e` response
    fields for the live no-peer request.

## 2026-05-31 Addendum: Post-`0xab` Main Branch Alignment

- Fixed the deterministic Tower YAML gate that waited on the mutable top-right
  Director player card. It now waits on the stable `SET DESTINATION` label
  region, so Tower-launch verdicts should use:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
- Retest with activity terminal mode `first`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-1010-terminal-first-flowfix.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-1010-terminal-first-flowfix/`.
  - Result: scripted flow launched Tower and ended in `porpoise`.
  - Activity selected-account reached live terminal kind `0x0e` and accepted
    the first longer captured terminal kind-`0x05` response enough for the main
    BAP connection to continue. This moves the primary blocker away from the
    activity terminal write.
- Retest with activity terminal mode `drop-0b`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-1040-terminal-drop0b-flowfix.log`.
  - Result: still `porpoise`, with the same main tail as terminal mode
    `first`. Dropping terminal `0x0b` frames is not the decisive fix.
- Diagnostic `0x1c` preference:
  - Added `-bap-replay-prefer-nopeer-1c` to expose the existing no-peer
    challenge preference as a CLI switch.
  - Server log:
    `.d1/runlogs/server-tower-20260531-1030-prefer-nopeer-1c.log`.
  - Result: worse in the normal May 29 main branch. The server sent `0x11`
    plus captured `0x1c`, but the client never sent `0x1d` and disconnected
    with `weasel`.
- Suppressing launch-promotion did not fix the core issue:
  - Server log:
    `.d1/runlogs/server-tower-20260531-1052-terminal-first-suppress-launch-retry.log`.
  - Result: scripted flow launched Tower and still ended in `porpoise`.
  - The main BAP tail was `0xab -> 0x7b ctx47 -> 0x2a subtype=3 -> 0x2b`,
    then disconnect. The large future launch-push burst was gone, so the
    remaining failure is not just over-promotion of skipped server frames.
- Temporary hybrid replay experiment:
  - Built an ignored local replay file at
    `.d1/runlogs/hybrid-0529-pre-0528-tail/decrypted/decrypted_bap_hybrid_0529_pre_0528_tail_no00cd.jsonl`.
  - It keeps the May 29 Director/launch prefix through the first activity
    endpoint burst, then grafts the May 28 Tower-load main tail starting at the
    post-activity `0xab`, omitting the stale captured `0x00cd` response that
    answered a request absent from the live branch.
  - Without `-bap-replay-prefer-nopeer-1c`:
    - Server log:
      `.d1/runlogs/server-tower-20260531-1130-hybrid-0528-tail.log`.
    - Result: `porpoise`, but the branch changed. After the grafted `0xab`
      response, the client sent `0x20`, `0x0068`, `0x12`, `0x2a subtype=4`,
      `0x2a subtype=2`, repeated `0x2a subtype=1`, and then `0x10`. This
      strongly suggests the post-`0xab` record content controls whether the
      client enters the later Tower-load/no-peer branch.
    - The run still used the stale pre-tail `0x10 -> 0x11` endpoint exchange,
      then later missed a `0x2a subtype=3` request.
  - With `-bap-replay-prefer-nopeer-1c`:
    - Server log:
      `.d1/runlogs/server-tower-20260531-1145-hybrid-0528-tail-prefer1c.log`.
    - Result: `weasel`.
    - The server sent the later no-peer `0x10 -> 0x11 + 0x1c` exchange, but
      the client opened the activity TCP socket and immediately closed it,
      then closed main BAP without sending `0x1d`.
- Current concrete blocker:
  - The activity terminal response is no longer the best primary blocker.
  - The main blocker is synthesizing or correctly replaying the post-activity
    `0xab` state and the following no-peer `0x1c/0x1d` application challenge
    path. The May 28 tail graft proves the branch can be steered, but captured
    `0x1c` is not accepted as-is in the live replay.

## 2026-05-31 Addendum: YAML-Driven No-Peer Activity Alignment

- Driver policy reinforced after the manual-run ambiguity: Tower-launch
  verdicts in this addendum used only the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input should not be used to judge protocol behavior unless the log
  explicitly says it was a calibration-only run.
- Added synthetic selected-account status handling for live no-peer activity
  requests `0x0c` and `0x0d`. These produce a one-frame `0x09` kind-`0x05`
  status using the live selected-account token and do not advance the captured
  activity timeline. This prevents the no-peer-only probes from draining
  unrelated captured request/response bursts.
- Relaxed non-terminal selected-account request matching so requests with the
  same stable selector bytes can match across length changes. Terminal
  selected-account request kind `0x0e` remains strict because its tail fields
  appear to select the terminal response branch.
- Verification passed:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run with synthetic `0x0c`/`0x0d` before relaxed length matching:
  - Server log: `.d1/runlogs/server-tower-20260531-synth-0c0d.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260531-synth-0c0d/`.
  - Result screenshot: `.d1/runlogs/synth-0c0d-35s-after-flow.png`.
  - Result remained `porpoise`. Activity no longer consumed capture entries
    for `0x0c`/`0x0d`, but the later live `0x15`/`0x25`/`0x0e` stream still
    reached the terminal boundary too early.
- Scripted run after relaxed non-terminal matching:
  - Server log: `.d1/runlogs/server-tower-20260531-synth-0c0d-lenmatch.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260531-synth-0c0d-lenmatch/`.
  - Result screenshot:
    `.d1/runlogs/synth-0c0d-lenmatch-35s-after-flow.png`.
  - Result remained `porpoise`.
  - Live no-peer activity sequence now aligns somewhat better through the
    non-terminal selected-account requests, but it still reaches terminal
    kind `0x0e` much earlier than the hardware Tower-load activity capture.
  - The live terminal tail ended in `...040000000000000000ca9e9751`, while
    the May 28 hardware terminal tail used a different captured branch. Replay
    then sent a partial/wrong terminal response batch (`0x09` contexts
    19/20/21), the activity socket disconnected, and main BAP ended after
    `0xab -> 0x2a subtype=3 -> 0x2b`.
- Current concrete blocker:
  - Input automation is not the blocker; the YAML flow reliably selects Titan,
    opens Director, selects Tower, and clicks Launch.
  - The remaining failure is activity/main BAP semantic alignment in the
    no-peer branch. We are still replaying hardware activity traffic captured
    under real session/peer conditions, while the live no-peer branch emits
    extra `0x0c`/`0x0d`, reaches terminal `0x0e` early, and uses different
    terminal tail fields.
  - Next useful work is to stop treating terminal `0x0e` as a generic replay
    fallback and either synthesize the correct terminal response for the live
    no-peer request or capture/derive a no-peer-compatible terminal branch.

## 2026-05-31 Addendum: Deterministic Retest After Post-`0xab` Alignment

- Driver policy: this run used the deterministic YAML flow, not manual input:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260531-115115-postab-cross`.
  The flow summary is `status: ok`; it selected Titan, opened Set Destination,
  selected Tower, moved to Launch, and pressed Cross.
- Added a targeted replay alignment fix for the post-launch path: when launch
  promotion stops at a stale captured `0x10` activity endpoint boundary, a later
  live `0xab` can cross the promoted endpoint tail to the next captured `0xab`
  instead of stalling on skipped endpoint/challenge scaffolding. Test coverage:
  `TestCaptureReplayPostLaunchStatusReportCrossesPromotedEndpointTail`.
- Verification passed:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-115115-postab-cross.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-115115-postab-cross/`.
  - Final screenshot:
    `.d1/runlogs/select-titan-launch-tower-final.png`.
  - Observed result: black loading screen with repeated "Contacting Destiny
    Servers" messages for roughly 15 seconds, then `weasel`.
- New boundary:
  - The previous replay miss is gone. Main BAP reaches `0x10 -> 0x11`, opens
    the activity BAP connection, and activity selected-account receives a
    terminal `0x0e` response burst (`0x09` contexts 19/20/21).
  - The activity connection then closes quickly. Main BAP receives an early
    post-activity `0xab`, then `0x2a subtype=3`; replay sends `0x12d`
    activity-state plus a large `0x7b` burst and finally `0x2b`, then the
    client disconnects.
  - In the hardware May 29 Tower-launch path, the client does not send this
    immediate main `0xab` at the same point; it keeps the activity
    selected-account stream alive and continues with periodic main
    keepalives/`0x0a` polls. That makes the current blocker activity/main BAP
    semantic alignment, not input automation.

## 2026-05-31 Addendum: YAML-Driven No-Peer Endpoint/Tail Retests

- User-visible run context: a manual observation reported a black loading
  screen with repeated "Contacting Destiny Servers" and then a disconnect. All
  retests in this addendum used the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  The flow summaries were `status: ok`; no manual input was used for protocol
  verdicts.
- The screenshot from the scripted retests showed `porpoise`, not `weasel`.
- Implemented a narrower launch replay option:
  `-bap-replay-suppress-launch-skipped-promotion`.
  Intended behavior: do not send stale skipped server-only frames before a
  live `0x2a subtype=3` response, but still allow later launch-tail pushes to
  be sent after the matching `0x2b`.
- First corrected two-listener run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-123259-suppress-skipped-drop0b-bothbap.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-123259-suppress-skipped-drop0b-bothbap/`.
  - Result: `porpoise`.
  - The activity listener was up, but the client never opened activity BAP.
    Main sent an all-zero live `0x10`; replay answered with a nonzero captured
    endpoint token (`f1346a30ca847f`). This appears to gate the client from
    opening the activity socket in this alignment.
- Zero-token run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-123817-zero-token-suppress-skipped-drop0b.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-123817-zero-token-suppress-skipped-drop0b/`.
  - Result: `porpoise`.
  - Adding `-bap-replay-preserve-zero-activity-token=false` restored the
    `127.0.0.1:30001` activity connection, but it closed before sending BAP
    preface because replay sent same-exchange launch-tail `0x7b` records
    immediately after `0x11`, before activity had initialized.
- Added endpoint-tail deferral for this no-peer/skipped-prefix mode:
  - On the no-peer all-zero `0x10 -> 0x11` activity endpoint handoff, same
    exchange `0x7b`/`0x12d` launch-tail records are deferred.
  - The deferred tail is appended after the later live `0x2a subtype=3`
    `0x2b` response.
  - Test coverage: `TestNoPeerEndpointDefersSameExchangeLaunchTail`.
  - Verification passed:
    - `go test ./internal/bap ./cmd/d1-server`
    - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Deferred-tail run with activity terminal `drop-0b`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-124624-defer-endpoint-tail.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-124624-defer-endpoint-tail/`.
  - Result: `porpoise`.
  - This restored the useful activity path: the activity BAP connection sent
    preface/login/service-select, progressed through selected-account requests,
    and reached terminal kind `0x0e`.
  - After the terminal `0x0e` response burst, main sent post-activity `0xab`
    and `0x2a subtype=3`; replay answered `0x2b` then the deferred and future
    launch-tail `0x7b` records. The activity socket closed shortly afterward.
- Deferred-tail run with full activity terminal `capture`:
  - Server log:
    `.d1/runlogs/server-tower-20260531-125141-defer-tail-terminal-capture.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-125141-defer-tail-terminal-capture/`.
  - Result: `porpoise`.
  - Full terminal replay did not fix the boundary. It sent much more captured
    selected-account terminal data, including the omitted `0x0b`-family bursts,
    but the activity socket still closed immediately after the terminal burst
    while main continued to the same post-activity `0xab -> 0x2a subtype=3`
    collapse.
- Current concrete blocker:
  - The input script is not the blocker; it reliably drives Titan select,
    Director, Tower select, and Launch.
  - Main/activity handoff mechanics are now cleaner: use the live zero endpoint
    token and defer endpoint launch-tail records until post-activity subtype 3.
  - The remaining blocker is semantic selected-account/activity completion:
    replayed terminal `0x0e` responses, whether `drop-0b` or full capture, do
    not satisfy the live no-peer branch. The client then collapses back to main
    `0xab -> 0x2a subtype=3` and ultimately `porpoise`.
  - Next useful work is to decode the selected-account terminal `0x0e` request
    and response fields enough to synthesize the no-peer-compatible terminal
    completion, instead of replaying captured terminal bursts from a different
    branch.

## 2026-05-31 Addendum: Clean YAML-Only Activity-Terminal-First Run

- Re-ran the Tower launch path using only the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260531-activity-terminal-first-clean`.
  The flow completed with `status: ok`; it selected Titan, opened the Director,
  selected Tower, moved to Launch, and pressed Cross.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260531-activity-terminal-first-clean.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-activity-terminal-first-clean/`.
  - Final screenshot:
    `.d1/runlogs/activity-terminal-first-clean-after-wait.png`.
- Observed result: final screen was `porpoise` after the Tower launch attempt,
  not an input-flow failure.
- Server mode used `-bap-replay-activity-selected-account-terminal first`,
  with peer UDP suppressed and endpoint-tail deferral active.
- BAP sequence summary:
  - Main BAP received the live all-zero `0x10` activity endpoint request and
    replay rewrote the `0x11` response to `127.0.0.1:30001`.
  - Activity BAP opened and progressed through the selected-account stream.
  - The activity terminal `0x0e` request carried the live no-peer selector/tail,
    not the same terminal branch as the captured hardware terminal requests.
  - In `first` mode the server sent only the first terminal `0x09` response,
    then the activity stream continued briefly with another `0x15` and a small
    response burst before the activity connection disconnected.
  - Main BAP then sent post-activity `0xab`, followed by `0x2a subtype=3`;
    replay answered with `0x2b` and launch-tail `0x7b` records, then the client
    stayed alive briefly and disconnected.
- Conclusion: the deterministic input script is reliable enough for verdict
  runs. The remaining Tower-load failure is still the selected-account/activity
  terminal semantics in the no-peer branch, especially the live terminal `0x0e`
  tail values and the response data that should complete that branch.

## 2026-05-31 Addendum: Activity-Connection And Hybrid No-Peer Retests

- Driver policy: all verdicts in this addendum used the deterministic YAML
  flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input was not used for these runs.
- Added a small replay fallback for live `0x2a subtype=3` requests: if no
  captured subtype-3 `0x2b` response is available, synthesize a simple success
  `0x2b` using the live request token and release any deferred endpoint launch
  tail. Focused verification passed:
  `go test ./internal/bap -run 'TwoB|NoPeer|SelectedAccount|PostLaunch' -count=1`.
- Normal main replay, activity connection `2`, terminal `first`:
  - Server log: `.d1/runlogs/server-tower-20260531-synth2b-normal.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260531-synth2b-normal/`.
  - Screenshot: `.d1/runlogs/synth2b-normal-current.png`.
  - Result: black loading/contacting-server period followed by disconnect.
    BAP reached main `0xab -> 0x2a subtype=3`, answered `0x2b`, sent launch
    `0x7b` records, then disconnected.
- Activity capture `tower-load-20260528` with `-bap-replay-activity-connection
  last`:
  - Server log: `.d1/runlogs/server-tower-20260531-activity-last.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260531-activity-last/`.
  - Screenshot: `.d1/runlogs/activity-last-after-wait.png`.
  - Result: `porpoise`.
  - This selected the later activity service token `f1346a30ca1a`, but it did
    not fix the branch. The actual selected `last` connection has no captured
    terminal kind-`0x0e` completion; terminal replay deferred and the activity
    stream still closed.
- Activity `last` plus full terminal capture:
  - Server log:
    `.d1/runlogs/server-tower-20260531-activity-last-terminal-capture.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-activity-last-terminal-capture/`.
  - Screenshot:
    `.d1/runlogs/activity-last-terminal-capture-after-wait.png`.
  - Result: `porpoise`; no improvement over `last`/`first`.
- Hybrid main replay
  `.d1/runlogs/hybrid-0529-pre-0528-tail/decrypted/decrypted_bap_hybrid_0529_pre_0528_tail_no00cd.jsonl`
  with activity connection `2`, terminal `first`:
  - Server log: `.d1/runlogs/server-tower-20260531-synth2b-hybrid.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260531-synth2b-hybrid/`.
  - Screenshot: `.d1/runlogs/synth2b-hybrid-after-wait.png`.
  - Result: `porpoise`.
  - The synthetic subtype-3 `0x2b` fallback fired, but the client still
    disconnected after the post-activity `0xab -> 0x2a subtype=3` path.
- Hybrid main replay with activity connection `2` and full terminal capture:
  - Server log: `.d1/runlogs/server-tower-20260531-hybrid-terminal-capture.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-hybrid-terminal-capture/`.
  - Screenshot: `.d1/runlogs/hybrid-terminal-capture-after-wait.png`.
  - Result: `porpoise`.
  - The activity terminal kind-`0x0e` received the full captured five-frame
    response burst (`0x09` kind `0x05`, `0x0b`, `0x17`, `0x01`, `0x02`), not
    just the first frame. This still did not satisfy the no-peer branch.
- Current blocker after these runs:
  - The input script is not the cause; it drove every attempt successfully.
  - Activity connection `last` is not the answer; connection `2` is the only
    May 28 activity replay with the captured terminal `0x0e` burst.
  - Blindly replaying the peer-branch terminal burst is insufficient when
    `-bap-replay-peer-udp-endpoint none` changes the live terminal `0x0e` tail.
    The live no-peer terminal request carries a different tail than the
    captured hardware request, and the terminal responses are not being
    semantically rewritten enough to make the client continue into the real May
    28 post-terminal path.
  - Next useful work is focused decode/RE of selected-account terminal
    kind-`0x0e` and the associated `0x09` response kinds, especially the fields
    derived from the request tail and peer/session state. More replay
    permutations are low value until that terminal response can be synthesized
    for the no-peer branch.

## 2026-05-31 Addendum: Terminal-Status Probe And Structured YAML Verdict

- Driver policy remains unchanged: Tower verdicts must use the deterministic
  YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input is only for calibration or UI inspection.
- Added structured logging for selected-account `0x08` requests and `0x09`
  responses. Logs now include the selected-account token, request/response
  kind, declared/body length, stable body head/tail, and trailer bytes. This is
  intended to make terminal `0x0e` differential analysis possible without
  dumping full encrypted frame payloads into the working notes.
- Static disassembly of `.d1/ps3-capture/EBOOT.elf` confirms the current
  selected-account envelope model:
  - BAP `0x09` with payload byte `1` routes into the selected-account helper.
  - The selected-account service token is read from payload offset `1`.
  - The response kind is read as a u32 from payload offset `9`.
  - The response body length is read from payload offset `13`, and the body
    starts at offset `0x11`.
  - The client dispatches the body to a selected-account handler based on that
    response kind.
- Tested a new activity terminal mode, `terminal-status`, that answers a live
  terminal `0x0e` mismatch with one synthetic kind-`0x05` status response using
  the live selected-account token and the tail bytes from the captured terminal
  status frame.
  - Server log:
    `.d1/runlogs/server-tower-20260531-terminal-status.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-terminal-status/`.
  - Result: regression. The scripted flow failed waiting for the Director UI
    and remained at character select with a spinner. This indicates the
    non-`0x05` terminal frames are required somewhere in the live path; a
    one-frame terminal status is not a viable replacement.
- Tried attaching the selected-account GDB probe, but the attach workflow left
  RPCS3 paused before the YAML flow could take its first screenshot. The probe
  script now has selected-account dispatch breakpoints, but the dynamic attach
  workflow still needs adjustment before it can provide useful data.
- Final structured no-GDB run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-full-terminal-structured.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-full-terminal-structured/`.
  - The flow summary is `status: ok`, proving the Titan select, Director,
    Tower selection, and Launch click were YAML-driven.
  - Main BAP reached `0x10 -> 0x11` and advertised the local activity endpoint
    `127.0.0.1:30001`.
  - Activity BAP opened and received the full captured terminal burst for the
    live terminal `0x0e` branch: selected-account response kinds `0x05`,
    `0x0b`, `0x17`, `0x01`, and `0x02`.
  - The activity socket then disconnected. Main BAP sent the post-activity
    `0xab`, then `0x2a subtype=3`; replay answered `0x2b` and launch-tail
    state frames, then the client eventually disconnected.
  - The post-flow screenshot after roughly 20 seconds showed `porpoise`.
- Current conclusion:
  - Input automation is not the blocker for the current Tower verdicts.
  - `terminal-status` is too small and full captured terminal replay is still
    not semantically correct for the live no-peer branch.
  - The next useful work is selected-account terminal `0x0e` RE and response
    synthesis keyed to the live request tail, not more blind replay
    permutations or controller timing work.

## 2026-05-31 Addendum: Post-Terminal Replay Cleanup Retest

- One run in this batch was invalid for protocol conclusions: RPCS3 was first
  booted with the plain game ID instead of the patched 1.24 EBOOT, so it failed
  at the title/SignOn screen. Treat
  `.d1/runlogs/flow-tower-20260531-postterminal-filter/` as a boot-path mistake,
  not a server verdict.
- Added replay cleanup after selected-account terminal responses:
  - Once a live selected-account terminal kind `0x0e` receives a response, stale
    pending selected-account exchanges are dropped instead of being replayed
    later.
  - Post-terminal live selected-account `0x0f`/`0x15` probes receive a minimal
    synthetic kind-`0x05` status rather than draining captured pre-terminal
    bursts.
  - Test coverage:
    `TestCaptureReplaySelectedAccountTerminalDropsSkippedSelectedAccountBursts`.
- Verification passed:
  - `go test ./internal/bap`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Correct patched-EBOOT scripted run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-postterminal-filter-patchedboot.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-postterminal-filter-patchedboot/`.
  - Post-wait screenshot:
    `.d1/runlogs/flow-tower-20260531-postterminal-filter-patchedboot/after-extra-40s.png`.
  - Flow summary was `status: ok`; the YAML selected Titan, opened Director,
    selected Tower, moved to Launch, and pressed Cross.
  - Result remained `porpoise`.
- Evidence from this run:
  - The stale post-terminal selected-account burst is no longer being dumped
    after the terminal response.
  - Activity BAP still disconnects shortly after the terminal burst, and main
    BAP then proceeds to the same post-activity collapse.
- Conclusion:
  - The stale post-terminal queue was a replay bug worth fixing, but it is not
    the primary Tower-load blocker.
  - The active blocker remains semantic selected-account terminal `0x0e`
    response generation for the live no-peer branch.

## 2026-05-31 Addendum: YAML-Driven 0x25 Alignment Retest

- Driver policy for this run: use only the deterministic YAML flow for the
  Tower verdict:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260531-175407-sa25-align`.
  The flow summary was `status: ok`; it selected Titan, opened Director,
  selected Tower, moved to Launch, and pressed Cross. No manual input was used
  for the verdict.
- Added targeted selected-account alignment for live no-peer kind `0x25`.
  If replay has already passed a captured selected-account kind-`0x12` burst
  before reaching the matching captured `0x25`, the live `0x25` can skip that
  stale pre-terminal burst and align to the matching `0x25` response. This is
  deliberately narrow: skipped `0x15`/other bursts are still treated as
  meaningful and are not crossed by this helper.
- Test coverage:
  `TestCaptureReplaySelectedAccount25SkipsUnrelatedPreTerminalBurst`.
- Verification passed:
  - `go test ./internal/bap -run 'SelectedAccount25|SelectedAccountTimelineMatchRenumbersSkippedTail|SelectedAccountTerminal|SelectedAccountNoPeer' -count=1`
  - `go test ./internal/bap`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260531-175407-sa25-align.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-175407-sa25-align/`.
  - Post-wait screenshots:
    `.d1/runlogs/tower-20260531-175407-sa25-align-after45.png` and
    `.d1/runlogs/tower-20260531-175407-sa25-align-current.png`.
- Observed result: the scripted flow reached Tower launch and the black loading
  screen, then the game showed `porpoise` ("connection to Destiny character
  servers has been lost"). The visible screen was not `weasel`.
- Evidence from the server log:
  - Activity BAP opened on the `127.0.0.1:30001` listener.
  - Activity selected-account reached terminal kind `0x0e` and received the
    full captured terminal burst in `capture` mode: response kinds `0x05`,
    `0x0b`, `0x17`, `0x01`, and `0x02`.
  - The activity socket then disconnected at `17:57:35`.
  - Main BAP continued briefly, sent the post-activity keepalives/tail, then
    disconnected at `17:57:47`.
- Conclusion:
  - The `0x25` stale-preterminal alignment issue was real enough to cover with
    a narrow replay helper, but fixing it did not change the Tower outcome.
  - Input automation is not the blocker for this run; the YAML driver completed
    the launch sequence. The active blocker remains selected-account/activity
    terminal semantics for the live no-peer branch, followed by the main BAP
    post-activity collapse.

## 2026-05-31 Addendum: Retain Skipped 0x12 Burst Before Terminal

- User-observed run symptom: the game sat on black loading/contacting-server
  state for a short period and then errored. Future Tower verdicts should stay
  YAML-driven so packet timing and input sequence remain comparable; manual
  input is only for calibration or UI inspection.
- Implemented a narrower follow-up to the `0x25` alignment helper:
  - When a live selected-account kind `0x25` skips a captured kind `0x12`
    server burst to align with the future captured `0x25`, retain the skipped
    `0x12` `0x09` frames.
  - On the later selected-account terminal kind `0x0e`, prepend those retained
    frames before the terminal burst, then renumber selected-account contexts.
  - Test coverage:
    `TestCaptureReplaySelectedAccount25DefersSkippedPreTerminalBurst`.
- Verification passed:
  - `go test ./internal/bap -run 'SelectedAccount25|SelectedAccountTerminal|SelectedAccountNoPeer|TimelineMatch' -count=1`
  - `go test ./internal/bap`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted retest:
  - Server log:
    `.d1/runlogs/server-tower-20260531-181536-prefix-retain.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-181536-prefix-retain/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260531-181536-prefix-retain-after45.png`.
  - Flow summary was `status: ok`; Titan select, Director, Tower selection,
    and Launch were driven by
    `tools/input_examples/select_titan_launch_tower.yml`.
- Result: still `porpoise`.
- Evidence:
  - Activity connection opened against `tower-load-20260528` connection 2.
  - Live terminal request was selected-account kind `0x0e` with body tail
    `...000000050000000000000000` and trailer `ca9e9751`.
  - Server sent retained pre-terminal selected-account kind `0x05` frames at
    contexts `32..35`, then the captured terminal burst at contexts `36..40`
    (`0x05`, `0x0b`, `0x17`, `0x01`, `0x02`).
  - Activity BAP disconnected immediately after that burst, and main BAP later
    disconnected after keepalives, matching the prior `porpoise` boundary.
- Interpretation:
  - Dropping the skipped `0x12` burst was a real replay loss, but restoring it
    is not enough. The blocker remains semantic mismatch in the activity
    selected-account terminal/no-peer branch, not controller input.
- Probe attempt:
  - Tried `tools/rpcs3_rsp_probe.py selected-account --trace-only` before the
    YAML flow (`.d1/runlogs/rsp-selected-account-20260531-182109-trace.log`).
  - This was not a useful protocol run: the game stayed at the title screen,
    the YAML failed waiting for character select, and trace hit counts were all
    zero. Do not treat that trace as selected-account evidence. A future trace
    should arm after the YAML has advanced past the title/initial login, or use
    a probe workflow that does not perturb the first Cross press.

## 2026-05-31 Addendum: Selected-Account Continuity Retests

- Driver policy remained YAML-only for protocol verdicts:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Both verdict flows completed with `status: ok`; Titan select, Director,
  Tower selection, and Launch were driven by the script.
- Added an experimental selected-account terminal mode, `continuity`, to test
  whether the live no-peer branch needs skipped captured selected-account
  `0x09` frames to be delivered before or with the terminal completion instead
  of deferred/dropped.
- Broad continuity run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-184821-continuity.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-184821-continuity/`.
  - Result screenshot:
    `.d1/runlogs/tower-20260531-184821-continuity-after45.png`.
  - Result: `porpoise`.
  - This mode was too aggressive. It promoted a large backlog of skipped
    selected-account frames on live pre-terminal `0x0f` polls, then the client
    reset during the terminal write. Treat this as evidence that skipped
    selected-account rows cannot be blindly drained just because a live
    selected-account request skipped over them.
- Narrowed continuity run:
  - Server log:
    `.d1/runlogs/server-tower-20260531-185426-continuity25.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260531-185426-continuity25/`.
  - Result screenshot:
    `.d1/runlogs/tower-20260531-185426-continuity25-after45.png`.
  - Result: `porpoise`.
  - The narrowed mode only promotes skipped selected-account frames on live
    kind `0x25` and terminal kind `0x0e`. Activity BAP still reached terminal
    kind `0x0e`, received selected-account response kinds including the
    retained pre-terminal `0x05` frames plus captured terminal `0x05`, `0x0b`,
    `0x17`, `0x01`, and `0x02`, then disconnected. Main BAP remained alive for
    keepalives and later disconnected, matching the black loading/contacting
    servers period before the final `porpoise`.
- Verification after narrowing continuity:
  - `go test ./internal/bap -run 'SelectedAccount25|SelectedAccountTerminal|SelectedAccountNoPeer|TimelineMatch' -count=1`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Conclusion:
  - The deterministic input flow is not the current blocker.
  - Restoring skipped selected-account continuity is not sufficient and broad
    promotion is actively harmful.
  - The active Tower blocker remains field-level semantics for the live
    no-peer selected-account terminal `0x0e` branch and the associated main BAP
    post-activity collapse. More blind replay-permutation work is lower value
    than decoding/synthesizing the terminal response from the live request
    fields and session/no-peer state.

## 2026-05-31 Addendum: Deferred Post-Terminal 0x15 Retest

- Verified the verdict run used the deterministic YAML input flow, not manual
  input:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-0000-defer-post15`.
  Flow summary was `status: ok`, and review screenshots were saved for steps
  `001..032`.
- Compared hardware selected-account terminal requests with the live no-peer
  terminal:
  - May 28 Tower activity connection 2 terminal body:
    `00000000000000000000001400248d7586d40000`, trailer `03cfbb27`.
  - May 29 Tower-launch activity connection 2 terminal body:
    `00000003000000000000004500248d7586d40000`, trailer `37cfafb9`.
  - Latest live no-peer terminal body:
    `0000000000000000000000080000000000000000`, trailer `ca9e9751`.
  - The differing body fields and trailer are not copied verbatim into the
    captured terminal response burst, so a simple byte-rewrite of the captured
    terminal frames is not enough.
- Static disassembly of the updated 1.24 ELF around `0x0042a498` confirmed this
  is a selected-account dispatcher:
  - It reads the selected-account request kind from payload offset `+9`.
  - It calls through the selected-account handler vtable with the kind, body
    pointer, body length, and target object.
  - The useful next RE target is therefore the concrete handler behavior for
    terminal response kind `0x05`/`0x0b` etc., not the outer dispatcher.
- Implemented a small, evidence-backed replay change: after a selected-account
  terminal `0x0e` response has been sent, live kind `0x15` is now handled as
  deferred/no-response instead of fabricating a synthetic kind-`0x05` status.
  May 29 hardware shows a terminal `0x0e` followed by client kind `0x15`
  without an immediate server `0x09`.
- Verification passed:
  - `go test ./internal/bap -run 'SelectedAccountTerminalDrops|SelectedAccount25|SelectedAccountTerminal|SelectedAccountNoPeer|TimelineMatch' -count=1`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted retest:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0000-defer-post15.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0000-defer-post15/`.
  - Final screenshot:
    `.d1/runlogs/tower-20260601-0000-defer-post15-final.png`.
  - Result: final screen was `porpoise`.
- Evidence:
  - Activity BAP reached selected-account terminal kind `0x0e` with live body
    tail `000000080000000000000000`.
  - The server attempted to send the first terminal kind-`0x05` response at
    selected-account context `36`.
  - The activity TCP socket reset during that write:
    `write tcp 127.0.0.1:30001->127.0.0.1:54870: write: broken pipe`.
  - Because the activity socket closed on the first terminal response write,
    the new post-terminal kind-`0x15` deferral was not exercised in this run.
- Current interpretation:
  - Input automation is not the blocker; the YAML flow drove character select,
    Director, Tower selection, and Launch successfully.
  - The active protocol blocker is still the selected-account/activity terminal
    `0x0e` response for the live no-peer branch. The latest run failed earlier
    than the post-terminal tail, at the first terminal response frame.

## 2026-05-31 Addendum: Selected-Account RSP Trace During YAML Run

- Ran the same deterministic YAML flow with non-stopping selected-account RSP
  tracepoints armed for the whole run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0015-rsp-selected.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0015-rsp-selected/`.
  - RSP trace:
    `.d1/runlogs/rsp-selected-account-20260601-0015-trace.log`.
  - Final screenshot:
    `.d1/runlogs/tower-20260601-0015-rsp-selected-final.png`.
- Flow result was again `status: ok`; the scripted driver selected the Titan,
  navigated Director/Tower/Launch, and the final screen was `porpoise`.
- RSP trace result:
  - `0x0051c2ec` (`0x09` selected-account handler parsed payload) hit count was
    `0`.
  - The selected-account helper probes at `0x00305484`, `0x003054d0`,
    `0x003054fc`, and `0x00305500` also hit `0`.
  - The broader `0x0042a498`/`0x0042a4f4` dispatcher probes hit, but the
    recorded values were generic dispatcher traffic and did not show terminal
    response kind `0x05` being processed.
- Server evidence from the same run:
  - Activity BAP reached live terminal kind `0x0e` at context `21` with body
    tail `000000080000000000000000`.
  - The server attempted to write the first terminal kind-`0x05` response at
    selected-account context `36`.
  - The write failed immediately with `broken pipe`, and the read side reported
    `connection reset by peer`.
- Interpretation:
  - The client did not parse and reject the terminal `0x05` response in this
    run; the selected-account response parser did not see it.
  - The live terminal `0x0e` request is likely being sent as part of an already
    failing activity/no-peer state, with the TCP reset happening before the
    captured terminal response can matter.
  - Next work should move one step earlier: identify what main/activity state
    before activity terminal causes the no-peer branch to self-close, rather
    than continuing to permute the terminal response burst itself.

## 2026-05-31 Addendum: Clean YAML Reproduction And Close-Trace Caveat

- Reconfirmed the Tower-launch path with the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-0035-yaml-normal`.
  The flow summary was `status: ok`; no manual pad/cursor input was used.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0035-yaml-normal.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0035-yaml-normal/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0035-yaml-normal-after45.png`.
- Result: after Tower launch, the screen reached the black loading/contacting
  state and then showed `porpoise`.
- Server evidence:
  - Main BAP reached the no-peer activity endpoint handoff and sent `0x11`.
  - Activity BAP opened on `127.0.0.1:30001` and progressed through the
    selected-account stream to live terminal kind `0x0e`.
  - Live terminal body tail was `00000000000000080000000000000000` with
    trailer `ca9e9751`.
  - The server attempted to send selected-account response kind `0x05` at
    context `36`, body tail `0000000000000000000000000001f600`.
  - The activity socket reset during that first terminal response write:
    `write tcp 127.0.0.1:30001->127.0.0.1:55247: write: broken pipe`.
  - Main BAP stayed alive briefly for keepalives and disconnected about twelve
    seconds later.
- Trace caveat:
  - A broad `bap-close-source` non-stopping RSP trace was attempted before the
    clean run:
    `.d1/runlogs/rsp-bap-close-source-20260601-0030-trace.log`.
  - It is not protocol evidence. RPCS3 exited immediately with SPU fatal
    errors before the YAML flow ran.
- Current interpretation:
  - Input automation is not the blocker. The Tower verdict path is being driven
    by `tools/input_examples/select_titan_launch_tower.yml`.
  - The active blocker remains before or at activity selected-account terminal
    completion in the no-peer branch. The client resets activity BAP before it
    can consume the first terminal response, then main BAP times out into the
    user-visible character-server error.

## 2026-05-31 Addendum: Selected-Account 0x30 Promotion

- Compared the clean YAML run against the May 28 Tower hardware activity
  stream and found one earlier divergence before activity terminal:
  - Live activity selected-account sent kind `0x30` before kind `0x25`.
  - The replay previously deferred unmatched kind `0x30`.
  - Hardware has a nonterminal selected-account response burst in the same
    phase before the final terminal kind `0x0e`.
- Implemented selected-account kind `0x30` as a nonterminal fallback/promoted
  request, matching the existing no-peer handling for kinds `0x0c`, `0x0d`,
  `0x15`, and `0x25`.
- Verification passed:
  - `go test ./internal/bap -run 'SelectedAccountNoPeer|SelectedAccountTerminal|SelectedAccount25|TimelineMatch' -count=1`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted retest used the deterministic YAML driver:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-0045-sa30-fallback`.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0045-sa30-fallback.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0045-sa30-fallback/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0045-sa30-fallback-after45.png`.
- Result: the final screen was still `porpoise`, but the failure moved later.
- Evidence:
  - Flow summary was `status: ok`; no manual input was needed.
  - Activity BAP opened on `127.0.0.1:30001` as remote
    `127.0.0.1:55368`.
  - Activity selected-account reached terminal kind `0x0e` at context `21`,
    body tail `00000000000000060000000000000000`, trailer `ca9e9751`.
  - The server successfully sent the terminal response burst:
    response kinds `0x05`, `0x0b`, `0x17`, `0x01`, and `0x02` at selected
    account contexts `36..40`.
  - The next activity client request was selected-account kind `0x15` at
    context `22`, then activity BAP disconnected about `0.37s` later.
  - Main BAP continued for about twelve seconds after activity BAP closed,
    sending many `0x7b` record-list frames and one `0x12d` activity-state
    frame before the user-visible character-server error.
- Current interpretation:
  - The previous immediate broken-pipe boundary was caused, at least in part,
    by being behind the selected-account stream around kind `0x30`.
  - The current blocker is later: activity selected-account completes enough
    terminal data for the main stream to start pushing activity-state records,
    but the activity side still closes immediately after the post-terminal
    kind `0x15`.
  - Next work should compare the captured and live post-terminal activity
    selected-account sequence around terminal `0x0e` and following `0x15`,
    including whether the no-peer branch needs a different terminal tail or a
    response/ack after that `0x15`.

## 2026-05-31 Addendum: Activity Minimal Terminal Retest

- Retested the same deterministic YAML flow with
  `-bap-replay-activity-selected-account-terminal minimal` while keeping the
  selected-account `0x30` promotion.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0055-sa30-activity-minimal.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0055-sa30-activity-minimal/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0055-sa30-activity-minimal-after45.png`.
- Result: the final screen was still `porpoise`.
- Evidence:
  - Flow summary was `status: ok`; the Titan select, Director open, Tower
    select, and Launch click were all driven by
    `tools/input_examples/select_titan_launch_tower.yml`.
  - Activity selected-account reached terminal kind `0x0e` at context `20`,
    body tail `00000000000000040000000000000000`, trailer `ca9e9751`.
  - The server sent the minimal terminal kind-`0x05` response at context `24`,
    body `000000001580`.
  - Activity BAP disconnected about `0.13s` later, before any logged
    post-terminal live selected-account `0x15`.
  - Main BAP continued for about twelve seconds, sent repeated `0x7b` records
    plus one `0x12d` activity-state frame, then disconnected into the
    user-visible character-server error.
- Current interpretation:
  - `continuity` is the better terminal policy for now because it at least
    keeps activity BAP alive long enough to elicit a post-terminal `0x15`.
  - `minimal` fails earlier and should not become the default Tower-load
    activity terminal mode.
  - The remaining blocker is still selected-account no-peer terminal and
    post-terminal semantics, not the input driver.

## 2026-05-31 Addendum: Activity Defer Terminal Retest

- Retested the deterministic YAML flow with
  `-bap-replay-activity-selected-account-terminal defer` while keeping
  selected-account `0x30` promotion.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0115-sa30-activity-defer.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0115-sa30-activity-defer/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0115-sa30-activity-defer-after45.png`.
- Result: the final screen was again `porpoise`.
- Evidence:
  - Flow summary was `status: ok`; every menu action was driven by
    `tools/input_examples/select_titan_launch_tower.yml`.
  - Activity selected-account reached terminal kind `0x0e` at context `21`,
    body tail `00000000000000050000000000000000`, trailer `ca9e9751`.
  - Because terminal mode was `defer`, the server sent no terminal response
    burst.
  - Activity BAP closed about `0.11s` after the terminal request and did not
    reach a logged post-terminal kind `0x15`.
- Current interpretation:
  - `defer` behaves worse than `continuity`; the May 29-style no-immediate-
    response branch does not keep local no-peer activity BAP alive.
  - Keep `continuity` as the current best activity terminal policy for Tower
    attempts, because it reaches the terminal response burst and then a
    post-terminal kind `0x15`.

## 2026-05-31 Addendum: YAML Continuity Reproduction

- Re-ran the Tower verdict path with the deterministic YAML input driver:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-0240-yaml-continuity`.
- Server command used `-bap-replay-peer-udp-endpoint none`,
  `-bap-replay-selected-account-terminal minimal`, and
  `-bap-replay-activity-selected-account-terminal continuity`.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0240-yaml-continuity.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0240-yaml-continuity/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0240-yaml-continuity-after45.png`.
- Result:
  - Flow summary was `status: ok`; no manual controller/cursor input was used.
  - The final screenshot showed the Destiny character-server error with code
    `porpoise`.
- Server evidence:
  - Activity BAP opened on `127.0.0.1:30001` as remote
    `127.0.0.1:55877` and selected `tower-load-20260528` connection `2`.
  - Activity selected-account reached kind `0x0e` at context `20`, body tail
    `00000000000000050000000000000000`, trailer `ca9e9751`.
  - The server sent the captured terminal response burst: response kinds
    `0x05`, `0x0b`, `0x17`, `0x01`, and `0x02` at selected-account contexts
    `28..32`.
  - Activity BAP disconnected about `0.37s` after that terminal burst. This
    run did not log a post-terminal selected-account `0x15` before the close.
  - Main BAP continued replaying the launch tail, including repeated `0x7b`
    record-list frames and one `0x12d` activity-state frame, then disconnected
    about twelve seconds later.
- Current interpretation:
  - The input script is not the blocker; it reproducibly drives Titan select,
    Director, Tower select, and Launch.
  - The active protocol blocker remains the no-peer activity selected-account
    terminal/post-terminal branch. Different runs vary between closing
    immediately after the terminal burst and sending one post-terminal `0x15`,
    but neither path currently satisfies the activity session.

## 2026-06-01 Addendum: YAML Run After 0x1c And Launch-Tail Cleanup

- Re-ran the Tower verdict path with the deterministic YAML input driver:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-no-standalone-1c`.
- Server mode was unchanged from the current no-peer Tower baseline except for
  suppressing generic replay promotion of captured standalone `0x1c` frames:
  `tower-launch-20260529`, activity `tower-load-20260528` connection `2`,
  `-bap-replay-peer-udp-endpoint none`,
  `-bap-replay-preserve-zero-activity-token=false`,
  `-bap-replay-suppress-launch-skipped-promotion`,
  `-bap-replay-selected-account-terminal minimal`, and
  `-bap-replay-activity-selected-account-terminal continuity-post15-status`.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-no-standalone-1c.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-no-standalone-1c/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-no-standalone-1c-after45.png`.
- Result:
  - Flow summary was `status: ok`; the input script selected Titan, opened
    Director, selected Tower, clicked Launch, and reached the black Tower
    loading screen.
  - Final screen was still `porpoise`.
- Server evidence:
  - Generic replay no longer sent the stale standalone `0x1c` after post-launch
    `0xab`; this removes the previously observed invalid challenge branch.
  - Activity BAP opened and progressed through the selected-account stream.
  - Main BAP still sent repeated captured launch-tail `0x7b` frames around the
    post-activity `0xab -> 0x2a subtype=3` collapse.
- Follow-up cleanup:
  - Added replay tracking so deferred/promoted captured server pushes are not
    promoted a second time after already being sent.
  - Added tests:
    `TestSubtype3DoesNotPromoteStandaloneApplicationChallenge` and
    `TestNoPeerDeferredLaunchTailDoesNotPromoteTwiceForStatusReport`.
  - Verification passed:
    `go test ./internal/bap -count=1` and
    `go build -o .d1/bin/d1-server-current ./cmd/d1-server`.
- Re-ran the same YAML verdict with launch-tail de-duplication:
  - Server log:
    `.d1/runlogs/server-tower-20260601-no-standalone-1c-dedup.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-no-standalone-1c-dedup/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-no-standalone-1c-dedup-after45.png`.
  - Result remained `porpoise`.
- Current interpretation:
  - The deterministic input driver is confirmed reliable for this boundary.
    It should remain the only Tower verdict driver unless explicitly testing
    the input tool itself.
  - Removing stale `0x1c` promotion and duplicate launch-tail replay makes the
    main BAP timeline cleaner, but it does not satisfy the activity session.
  - The active blocker remains the no-peer activity selected-account terminal:
    the live terminal kind `0x0e` request has body tail
    `00000000000000080000000000000000` and trailer `ca9e9751` in the latest
    run, while the captured hardware terminal burst still does not keep the
    activity BAP connection alive.

## 2026-06-01 Addendum: May 29 Activity Connection 2 YAML Probe

- Re-ran the Tower verdict path with the deterministic YAML input driver:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-may29-activity-conn2`.
- Server mode changed only the activity replay source from the current May 28
  Tower-load activity capture to May 29 Tower-launch connection `2`:
  `-bap-replay-activity-capture tower-launch-20260529` and
  `-bap-replay-activity-connection 2`.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-may29-activity-conn2.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-may29-activity-conn2/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-may29-activity-conn2-after45.png`.
- Result:
  - Flow summary was `status: ok`; no manual input was used.
  - Final screen was still the Destiny character-server error `porpoise`.
- Server evidence:
  - Activity selected-account progressed through the May 29 connection 2 stream
    and reached live terminal kind `0x0e` at context `25`.
  - The terminal body tail was
    `000000000000003f0000000000000000`, trailer `ca9e9751`.
  - Because the May 29 hardware terminal branch has no immediate server frames
    after its captured terminal `0x0e`, replay deferred the live terminal
    request rather than sending a terminal response burst.
  - Activity BAP disconnected about `0.13s` later without a logged
    post-terminal selected-account `0x15` or `0x23`.
- Current interpretation:
  - May 29 connection 2 is not a drop-in replacement for the May 28 activity
    stream under `-bap-replay-peer-udp-endpoint none`.
  - The no-peer branch still needs a synthesized selected-account terminal
    completion keyed to the live `0x0e` request shape, or deeper RE of why the
    client self-closes before consuming a peer-branch terminal replay.

## 2026-06-01 Addendum: Peer-Zero Dead End And YAML Baseline Recheck

- Driver policy rechecked after the user asked why manual input was being used:
  the current Tower verdict path must use
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual pad/cursor input is only for calibration or visual inspection.
- Peer-zero probe:
  - Server log: `.d1/runlogs/server-tower-20260601-peerzero.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260601-peerzero/`.
  - Flow summary was `status: ok`; the input script selected Titan, opened
    Director, selected Tower, and clicked Launch.
  - Result was worse than `none`: `zero` preserved the captured Demonware peer
    record shape with zeroed sockaddrs, so the main BAP stream stayed in the
    peer/NAT query branch and never opened the local activity BAP socket.
  - Conclusion: do not use `zero` for the current no-P2P Tower baseline.
- Re-ran the baseline with peer endpoint `none` and the deterministic YAML:
  - Server log: `.d1/runlogs/server-tower-20260601-none-rerun.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260601-none-rerun/`.
  - Post-wait screenshot: `.d1/runlogs/tower-20260601-none-rerun-after45.png`.
  - Flow summary was `status: ok`; no manual controller/cursor input was used
    for the verdict.
  - Activity BAP opened on `127.0.0.1:30001` and selected
    `tower-load-20260528` connection `2`.
  - Activity selected-account reached terminal kind `0x0e` at context `21`,
    body tail `00000000000000060000000000000000`, trailer `ca9e9751`.
  - The server sent the captured terminal response burst at selected-account
    contexts `36..40`: response kinds `0x05`, `0x0b`, `0x17`, `0x01`, and
    `0x02`.
  - The client immediately sent post-terminal selected-account kind `0x15` at
    context `22`; the server answered with the current synthetic minimal
    kind-`0x05` status, then activity BAP disconnected about `0.35s` later.
  - Main BAP stayed up for about twelve more seconds, sent launch-tail `0x7b`
    and `0x12d` frames, and then disconnected. The visible result was the
    character-server error (`porpoise` in the scripted screenshot; the user's
    observed manual run surfaced as `weasel`).
- Current interpretation:
  - The input script is not the blocker for this boundary.
  - `none` remains the only useful no-peer mode because it reaches activity
    BAP.
  - The active blocker is selected-account/activity terminal semantics after
    live terminal `0x0e`, especially the live post-terminal kind `0x15` and the
    fact that captured peer-branch terminal responses are not enough to keep
    activity BAP alive.

## 2026-06-01 Addendum: Plain Continuity Post-`0x15` Control

- Ran one controlled YAML-only check to test whether the synthetic
  post-terminal kind-`0x15` status from `continuity-post15-status` was causing
  the activity close.
- Server mode was the current no-peer baseline, except activity terminal mode
  was changed to plain `continuity`:
  - `-bap-replay-capture tower-launch-20260529`
  - `-bap-replay-activity-capture tower-load-20260528`
  - `-bap-replay-activity-connection 2`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-selected-account-terminal continuity`
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-continuity-post15-defer.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-continuity-post15-defer/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-continuity-post15-defer-after45.png`.
- Result:
  - Flow summary was `status: ok`; no manual input was used.
  - Final screenshot was still the character-server error `porpoise`.
- Server evidence:
  - Activity BAP opened on `127.0.0.1:30001`.
  - Activity selected-account reached terminal kind `0x0e` at context `21`,
    body tail `00000000000000080000000000000000`, trailer `ca9e9751`.
  - The activity socket reset during the first terminal response write:
    `write tcp 127.0.0.1:30001->127.0.0.1:57479: write: broken pipe`.
  - Because the close happened during the first terminal response write, this
    run never reached a logged post-terminal kind `0x15`.
- Interpretation:
  - The synthetic post-terminal kind-`0x15` status is not the primary blocker.
    Removing it can regress to the earlier terminal-write reset depending on
    the live terminal branch.
  - The live no-peer terminal request varies between small branch words such as
    `0x06` and `0x08`; the captured peer-branch terminal burst is only
    sometimes accepted far enough to elicit post-terminal `0x15`.
  - Next useful work remains one step earlier than post-`0x15`: identify which
    activity selected-account/main state controls the live terminal branch and
    synthesize a no-peer-compatible terminal completion rather than replaying a
    peer-branch terminal burst.

## 2026-06-01 Addendum: Early `0x0f` Poll Experiment Reverted

- User-visible symptom remained the same class of failure: after Tower launch,
  the game sat at a black loading/contacting-server state for a short period
  and then disconnected. The controlled RPCS3 verdicts in this batch used the
  deterministic YAML driver:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input was not used for the protocol verdict.
- Tested an experimental change that answered live pre-terminal selected-account
  kind `0x0f` polls with a synthetic minimal kind-`0x05` status. Hardware
  captures do not support this as a broad rule: early `0x0f` polls are often
  silent, and later `0x0f` polls receive specific short status bodies such as
  tails `5980` and `6880`.
- Scripted experiment artifacts:
  - Server log: `.d1/runlogs/server-tower-20260601-sa0f-status.log`.
  - Flow output: `.d1/runlogs/flow-tower-20260601-sa0f-status/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-sa0f-status-after45.png`.
  - Result: `porpoise`.
  - The server answered five pre-terminal live `0x0f` polls with synthetic
    kind-`0x05` statuses. The client still closed activity BAP immediately
    after the later terminal kind-`0x0e` response burst.
- Reverted that experiment back to the safer baseline: accept/defer early
  selected-account `0x0f` polls without advancing replay state, while retaining
  the existing post-terminal `0x0f`/`0x15` handling.
- Verification after revert:
  - `go test ./internal/bap -run 'SelectedAccount.*0x0f|SelectedAccountEarlyPoll|SelectedAccountNoPeer|SelectedAccountTerminal|SelectedAccount25|TimelineMatch' -count=1`
  - `go test ./internal/bap ./cmd/d1-server -count=1`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted rerun after revert:
  - Server log:
    `.d1/runlogs/server-tower-20260601-0f-defer-rerun.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-0f-defer-rerun/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-0f-defer-rerun-after45.png`.
  - Result: `porpoise`.
  - The YAML flow completed with `status: ok`; it selected Titan, opened the
    Director, selected Tower, and clicked Launch.
  - Activity BAP opened on `127.0.0.1:30001`, deferred the five pre-terminal
    `0x0f` polls, reached terminal selected-account kind `0x0e` with body tail
    `00000000000000060000000000000000`, and received the captured terminal
    burst (`0x05`, `0x0b`, `0x17`, `0x01`, `0x02`).
  - Activity BAP disconnected immediately after the terminal burst. Main BAP
    continued for roughly twelve seconds with keepalives and launch-tail state,
    then disconnected into the user-visible character-server error.
- Current interpretation:
  - The input script is not the blocker; it is the standard driver for Tower
    verdicts and works reliably.
  - Pre-terminal `0x0f` synthetic statuses are not a useful default.
  - The active blocker remains selected-account/activity terminal semantics in
    the no-peer branch: the client accepts enough state to reach terminal
    kind `0x0e`, but the replayed peer-branch terminal burst does not complete
    the local no-peer activity session.

## 2026-06-01 Addendum: v1.24 Selected-Account Trace Correction

- Responding to the user-observed symptom: the game sat on black loading with
  repeated "Contacting Destiny Servers" messages for roughly 15 seconds, then
  disconnected. Controlled Tower verdicts should remain YAML-driven; the latest
  controlled run used:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-v124-selected-trace`.
- Flow evidence:
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-v124-selected-trace/`.
  - Flow summary:
    `.d1/runlogs/flow-tower-20260601-v124-selected-trace/flow-summary.json`.
  - Status was `ok` across 32 steps; no manual controller/cursor input was
    used for the protocol verdict.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-v124-selected-trace.log`.
  - RSP trace:
    `.d1/runlogs/rsp-selected-account-v124-20260601-trace.log`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-v124-selected-trace-after-trace.png`.
- Important RE correction:
  - `.d1/ps3-capture/EBOOT.elf` is stale for the current 1.24 client
    (`e14e1ced...`, 24,853,536 bytes).
  - `.d1/ps3-capture/EBOOT.1.24.elf` is the current clean 1.24 ELF
    (`c0961b92...`, 26,181,096 bytes); the RPCS3 boot ELF is patched from
    this family.
  - The old selected-account trace addresses `0x0042a498`, `0x0042a4f4`, and
    `0x0051c2ec` are therefore stale for the booted client. The current 1.24
    anchors are `0x0048e93c` selected-account apply helper,
    `0x0048e998` response-kind dispatch, and `0x005b3ca0` BAP `0x09`
    selected-account parsed-payload entry.
  - Added `selected-account-v124` to `tools/rpcs3_rsp_probe.py` and verified
    it with `python3 -m py_compile tools/rpcs3_rsp_probe.py`.
- Trace evidence:
  - RSP trace hit counts were `0x0048e93c=38`, `0x0048e998=38`, and
    `0x005b3ca0=38`.
  - At `0x0048e998`, registers match the selected-account envelope model:
    handler object in `r3`, selected-account token in `r4`, response kind in
    `r5`, body pointer in `r6`, body length in `r7`.
  - All observed selected-account responses dispatched through virtual target
    `0x00272ca4`.
  - The traced response sequence included the terminal burst:
    kind `0x05` length `47`, kind `0x0b` length `1692`, kind `0x17` length
    `1538`, kind `0x01` length `367`, and kind `0x02` length `5`.
- Server evidence:
  - Activity BAP opened on `127.0.0.1:30001` as remote `127.0.0.1:58276`.
  - Activity selected-account reached live terminal kind `0x0e` with the local
    no-peer terminal body/trailer shape.
  - The server sent the terminal response burst above. The activity socket then
    disconnected at `05:49:09.870`.
  - Main BAP remained alive after activity close, sent keepalives/launch-tail
    records, and disconnected later at `05:51:11.393`.
- Updated interpretation:
  - The earlier trace conclusion that the client did not parse the terminal
    response was invalid because it used stale old-version addresses.
  - The client does dispatch the terminal response burst in this corrected
    v1.24 trace; the failure is later activity/session semantics, not input
    automation and not simply "terminal bytes never reached the parser."
  - Next useful work is focused RE around the 1.24 selected-account virtual
    dispatch target `0x00272ca4` and the concrete response-kind handlers,
    especially how the live no-peer terminal `0x0e` tail should affect
    terminal/post-terminal completion.

## 2026-06-01 Addendum: Scripted Hybrid Tail Retest

- User-visible symptom: after Tower launch, the game sat on black loading with
  "Contacting Destiny Servers" messages for roughly 15 seconds, then
  disconnected. This batch used the deterministic YAML driver for protocol
  verdicts, not manual controller input.
- Control run with the existing May 29 prelaunch plus May 28 Tower-load tail
  hybrid replay:
  - Main replay:
    `.d1/runlogs/hybrid-0529-pre-0528-tail/decrypted/decrypted_bap_hybrid_0529_pre_0528_tail_no00cd.jsonl`.
  - Activity replay: alias `tower-load-20260528`, connection `2`.
  - Server log:
    `.d1/runlogs/server-tower-20260601-hybrid-tail-current.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-hybrid-tail-current/`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-hybrid-tail-current-after45.png`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
- Implemented a narrow replay improvement in `internal/bap/replay.go`: when a
  live `0x2a subtype=3` request falls back to a synthetic `0x2b` status and
  there is no already-deferred endpoint launch tail, the replay now tries the
  same future launch-tail promotion used by other fallback paths.
- Added focused coverage in
  `TestCaptureReplaySyntheticSubtypeThreePromotesFutureLaunchTail`, proving
  that a synthetic subtype-3 fallback can promote following server-only `0x7b`
  records while preserving the later `0x10 -> 0x11` endpoint match.
- Verification:
  - `go test ./internal/bap -run 'SyntheticSubtypeThree|NoPeer|SelectedAccount|TimelineMatch' -count=1`
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted retest after the code change:
  - Server log:
    `.d1/runlogs/server-tower-20260601-synth-subtype3-tail.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-synth-subtype3-tail/`.
  - Flow summary:
    `.d1/runlogs/flow-tower-20260601-synth-subtype3-tail/flow-summary.json`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-synth-subtype3-tail-after45.png`.
  - Result: YAML flow `status: ok`, final game result still `porpoise`.
- Runtime evidence from the retest:
  - Main BAP sent post-activity `0xab` at live context `42`; the server sent
    one May 28 tail `0x7b` at context `172`.
  - Main then immediately sent `0x2a subtype=3` at live context `43`.
  - The server answered only the synthetic `0x2b` status for context `43`; no
    additional promoted `0x7b` tail was emitted by the new fallback path.
  - Activity BAP disconnected immediately after the selected-account terminal
    burst. Main BAP continued with keepalives for a short period, then
    disconnected into the visible error.
- Interpretation:
  - The YAML input script is working and should remain the default Tower-load
    verdict path.
  - The new synthetic subtype-3 tail-promotion helper works in isolation, but
    the live hybrid replay state does not currently satisfy its search window.
  - The active blocker is still post-activity replay/session alignment around
    the `0xab -> 0x2a subtype=3` boundary and the activity selected-account
    terminal semantics, not cursor/input automation.
  - Next useful implementation step is to instrument replay `eventIndex` and
    forced-response state at post-activity `0xab`/subtype-3 time, or replace
    the generic future-tail search with an explicit post-`0xab` branch state
    derived from the May 28 Tower-load capture.

## 2026-06-01 Addendum: Post-Activity Subtype-3 Alignment

- Root cause of the previous failed subtype-3 promotion:
  - The live post-activity `0x2a subtype=3` was not using the synthetic
    fallback path; it was being consumed by a stale pending captured subtype-3
    exchange left over from the no-peer endpoint bypass/status-report skip.
  - That stale exchange returned only a cached `0x2b`, masking the future
    May 28 launch-tail promotion.
- Code changes:
  - `repeatedTwoBStatus` now tries future launch-tail promotion when there is
    no already-deferred endpoint tail, matching the synthetic subtype-3 path.
  - When a no-peer endpoint bypass plus suppressed launch-skip mode crosses a
    post-endpoint `0xab` status report, stale skipped launch-subtype exchanges
    are dropped and remembered only as reusable `0x2b` templates.
  - Future-promoted subtype-3 state records are now sent before the fallback
    `0x2b`, matching the skipped capture ordering more closely.
- Added focused tests:
  - `TestCaptureReplayRepeatedSubtypeThreePromotesFutureLaunchTail`
  - `TestNoPeerStatusReportDropsSkippedLaunchSubtypeForFutureTail`
- Verification used local Go temp/cache directories because the default Go temp
  path hit a local "no space left on device" condition:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'NoPeer|SubtypeThree|TimelineMatch|SelectedAccount' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run after repeated subtype-3 future-tail support but before stale
  exchange dropping:
  - Server log:
    `.d1/runlogs/server-tower-20260601-repeated-subtype3-tail.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-repeated-subtype3-tail/`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-repeated-subtype3-tail-after45.png`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
  - The stale pending subtype-3 exchange still masked the new future-tail
    fallback, so the server emitted only the `0x2b` at the post-activity
    subtype-3 boundary.
- Scripted run after dropping stale skipped launch-subtype exchanges:
  - Server log:
    `.d1/runlogs/server-tower-20260601-drop-stale-subtype3.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-drop-stale-subtype3/`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-drop-stale-subtype3-after45.png`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
  - Main BAP now emitted post-activity `0xab -> 0x7b ctx=172`, then live
    `0x2a subtype=3 -> 0x2b ctx=44` plus promoted May 28 `0x7b`
    contexts `173`, `174`, `175`, and `176`.
- Scripted run after prefixing future-promoted subtype-3 state before `0x2b`:
  - Server log:
    `.d1/runlogs/server-tower-20260601-prefix-subtype3-tail.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-prefix-subtype3-tail/`.
  - Review screenshot:
    `.d1/runlogs/tower-20260601-prefix-subtype3-tail-after45.png`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
  - Main BAP emitted post-activity `0xab -> 0x7b ctx=172`, then live
    `0x2a subtype=3 -> 0x7b ctx=173..176 -> 0x2b ctx=43`, then only
    keepalives before disconnect.
- Updated interpretation:
  - The input script is not involved in this failure. All verdict runs in this
    batch were driven by `tools/input_examples/select_titan_launch_tower.yml`.
  - Main replay alignment is better: the post-activity subtype-3 boundary can
    now promote the May 28 state tail instead of being masked by stale replay
    state.
  - Promoting/reordering those state records is still insufficient. The client
    does not continue into the captured `0x12/0068/.../0x10` sequence after
    the post-activity subtype-3 response.
  - The active blocker is now likely activity/no-peer session completion or the
    field-level meaning of the selected-account terminal/post-terminal records,
    not merely a main replay cursor bug.

## 2026-06-01 Addendum: YAML Verdicts With Activity Connection 3

- Controller/input correction:
  - All verdicts in this batch were driven by
    `tools/input_examples/select_titan_launch_tower.yml` via
    `uv run tools/rpcs3ctl.py flow ... --output-dir ...`.
  - The script completed with `status: ok` in both trials and clicked through
    title, Titan select, Destinations, Tower, and Launch. The failure is not a
    cursor or manual-input issue.
- Code ordering adjustment carried into these runs:
  - The post-activity/future launch subtype-3 tail now answers live
    `0x2a subtype=3` with `0x2b` first, followed by promoted May 28 `0x7b`
    contexts `173` through `176`. This matches the analogous May 28 hardware
    ordering better than the previous `0x7b... -> 0x2b` ordering.
- Scripted run using May 28 activity connection `3`:
  - Server log:
    `.d1/runlogs/server-tower-20260601-activity-conn3.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-activity-conn3/`.
  - Screenshots:
    `.d1/screenshots/rpcs3-20260601-072534.png` showed the Tower launch
    countdown; `.d1/screenshots/rpcs3-20260601-072643.png` showed final
    `porpoise`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
  - Main BAP progressed through the captured post-activity branch:
    `0x00cd`, `0x0068`, `0x12`, repeated `0x2a`, `0x10 -> 0x11`, then a
    second activity socket opened.
  - Activity BAP replay on connection `3` reached selected-account kind
    `0x25`, then terminal kind `0x0e`, then a post-terminal kind `0x15`.
    Activity BAP closed immediately after the terminal/post-terminal response
    burst. Main BAP then sent post-activity `0xab`, `0x2a`, and the May 28
    `0x7b ctx=172..176` tail before keepalives and `porpoise`.
- Scripted run with the same settings plus `-bap-replay-prefer-nopeer-1c`:
  - Server log:
    `.d1/runlogs/server-tower-20260601-activity-conn3-prefer1c.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-activity-conn3-prefer1c/`.
  - Screenshot:
    `.d1/screenshots/rpcs3-20260601-073240.png` showed final `porpoise`.
  - Result: YAML flow `status: ok`, final game result `porpoise`.
  - This mode did not improve the result. The main socket still emitted only
    `0x10 -> 0x11` at the handoff, not a live `0x1c/0x1d` exchange in this
    run, and the activity selected-account socket again closed after the
    terminal/post-terminal burst.
- Current interpretation:
  - Activity capture connection `3` is the better Tower-load activity source
    than connection `2` for this no-peer path because it gets the client into
    the later selected-account loop instead of stopping at the earlier
    post-activity bridge.
  - The old blocker "client never reaches `0x12/0068/.../0x10`" is no longer
    the current boundary for the `conn3` run.
  - The active blocker is the activity/no-peer selected-account terminal and
    post-terminal response semantics. The live no-peer terminal request carries
    the zero peer/session fields and `ca9e9751` trailer documented in
    `notes/bap-packet-map.md`; replaying peer-branch captured response bursts
    is not enough to keep activity BAP alive.

## 2026-06-01 Addendum: Deferred Post-Terminal Replay State

- User-visible symptom:
  - The scripted Tower launch reached the black loading screen, showed
    "Contacting Destiny Servers" messages for roughly fifteen seconds, and then
    showed the character-server error `porpoise`.
  - This was a YAML-driven verdict run, not manual input:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-defer-post-terminal15`.
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-defer-post-terminal15.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-defer-post-terminal15/`.
  - Final screenshot:
    `.d1/screenshots/rpcs3-20260601-074951.png`.
- Code change:
  - Replay now records that a live selected-account terminal kind `0x0e` was
    seen even when terminal mode defers response frames.
  - That prevents the following post-terminal kind `0x15` from falling through
    into stale captured `0x0b`/`0x01`/`0x02` responses from the wrong branch.
  - Added a regression in
    `TestCaptureReplaySelectedAccountTailMismatchDefersInsteadOfPromotingCapturedTail`
    so deferred terminal `0x0e` followed by post-terminal `0x15` returns no
    frames instead of consuming stale replay.
- Verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'SelectedAccountTailMismatch|SelectedAccountTerminalDrops|SelectedAccountNoPeer|SelectedAccountContinuityPost15' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
- Result:
  - Flow summary was `status: ok`; the input script clicked through title,
    Titan select, Destinations, Tower, and Launch.
  - Activity BAP on May 28 connection `3` reached terminal kind `0x0e`, then
    live post-terminal kind `0x15`.
  - The server deferred that post-terminal `0x15`; the previous stale
    `0x0b`/`0x01`/`0x02` burst was no longer sent.
  - Activity BAP still closed immediately after the deferred post-terminal
    request. Unlike the May 29 hardware no-peer branch, this local run did not
    proceed to a live selected-account kind `0x23`.
  - Main BAP then emitted post-activity `0xab`, `0x2a subtype=3`, May 28
    `0x7b ctx=173..176`, and keepalives before the visible `porpoise`.
- Current interpretation:
  - The input driver is not the blocker; the scripted flow is reliable for
    Tower verdicts and should remain the default.
  - The stale post-terminal replay burst was a real alignment bug and is now
    fixed, but fixing it did not satisfy the activity session.
  - The next protocol boundary is why the local activity stream closes after
    terminal `0x0e` plus post-terminal `0x15` instead of continuing to the
    captured no-peer-style follow-up, especially selected-account kind `0x23`.

## 2026-06-01 Addendum: May 29 Activity Connection 3 And Minimal Terminal Fallback

- Controller/input correction:
  - This run was driven by the deterministic YAML flow, not manual input:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-may29-activity-conn3-minterminal`.
  - Flow summary:
    `.d1/runlogs/flow-tower-20260601-may29-activity-conn3-minterminal/flow-summary.json`.
  - The flow completed with `status: ok` and clicked through title, Titan
    select, Destinations, Tower, Launch, and the post-launch confirmation.
- Baseline before the code change:
  - Server log:
    `.d1/runlogs/server-tower-20260601-may29-activity-conn3.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-may29-activity-conn3/`.
  - Result: black Tower loading screen, then final character-server error
    `porpoise`.
  - Activity replay used `tower-launch-20260529` connection `3`. It aligned
    better than the May 28 activity source through a richer selected-account
    preterminal branch, but eventually deferred live kind `0x30`, deferred
    live kind `0x25`, deferred terminal kind `0x0e`, and closed.
- Code change:
  - `minimal` and `terminal-status` selected-account terminal modes now emit a
    synthetic minimal terminal kind-`0x05` response even when the selected
    capture source has no captured terminal response burst.
  - Added regression coverage in
    `TestCaptureReplaySelectedAccountMinimalTerminalFallbackWithoutCapturedBurst`.
  - Verification:
    `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'MinimalTerminalFallback|TailMismatch|SelectedAccountNoPeer|SelectedAccountTerminal' -count=1`.
  - Verification:
    `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`.
- Retest after the code change:
  - Server log:
    `.d1/runlogs/server-tower-20260601-may29-activity-conn3-minterminal.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-may29-activity-conn3-minterminal/`.
  - User-visible result: the game sat at black Tower loading, showed
    "Contacting Destiny Servers" for roughly fifteen seconds, then surfaced a
    character-server error. The saved automated screenshots show the same
    failure class as `porpoise`.
  - Activity selected-account tail:
    `0x30` deferred, `0x25` deferred, terminal `0x0e` with body tail
    `000000000000004e0000000000000000` and trailer `ca9e9751`, synthetic
    minimal terminal response kind `0x05` with body `000000001580`,
    post-terminal `0x15` with body `00000000ee01400811c9dc57ffffff`, then
    activity TCP reset by the client.
  - Main BAP stayed alive after the activity reset, continued keepalives and
    launch-tail state, then disconnected roughly sixteen seconds later.
- Current interpretation:
  - May 29 activity connection `3` is the better activity replay corpus for
    this no-peer Tower path because it gets through more of the selected-
    account preterminal branch before the terminal boundary.
  - The minimal terminal fallback is real progress because terminal `0x0e` no
    longer has to defer just because the source capture lacks an immediate
    terminal response burst.
  - It is still not sufficient. The active boundary has moved to the live
    post-terminal kind `0x15`: the local client does not continue into the
    captured no-peer-style kind `0x23` path after receiving the minimal
    terminal completion.
  - More input tuning is not indicated. The failure occurs after the scripted
    launch path completes and after the activity BAP stream reaches terminal
    selected-account state.

## 2026-06-01 Addendum: Kind-Strict Selected-Account Fallback

- Driver policy/correction:
  - This verdict used the deterministic YAML flow, not manual input:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-kindstrict-minterminal`.
  - Flow summary:
    `.d1/runlogs/flow-tower-20260601-kindstrict-minterminal/flow-summary.json`.
  - The flow completed with `status: ok` across 32 steps and clicked through
    title, Titan select, Destinations, Tower, Launch, and the post-launch
    confirmation.
- Code change:
  - Tightened selected-account fallback so a live request can only consume a
    future captured response burst when the captured client request kind
    matches the live request kind.
  - Preserved the one known compatibility exception: live kind `0x25` may still
    consume a captured kind-`0x15` burst.
  - This prevents live `0x15`/`0x25` requests from draining unrelated future
    captured bursts that actually belong to kinds such as `0x30`, `0x23`,
    `0x0f`, or `0x2c`.
  - Added regression coverage:
    `TestCaptureReplaySelectedAccountFallbackDoesNotConsumeDifferentKindBurst`,
    and updated the nonterminal fallback expectations for the stricter policy.
- Verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'TimelineMatchRenumbersSkippedTail|FallbackDoesNotConsumeDifferentKindBurst|NoPeerMissPromotesNonterminalBursts|MinimalTerminalFallback|TailMismatch|SelectedAccountNoPeer|SelectedAccountTerminal' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-kindstrict-minterminal.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-kindstrict-minterminal/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-kindstrict-minterminal-after45.png`.
- Result:
  - The visible result was still the Destiny character-server error
    `porpoise` after the black Tower loading/contacting-server period.
  - The stricter fallback improved replay hygiene: the local activity stream no
    longer burns the future captured `0x30`/`0x23`/`0x0f`/`0x2c` bursts just
    because a live `0x15` or `0x25` arrived.
  - Activity selected-account on May 29 connection `3` now reaches live kind
    `0x30` and receives the matching captured kind-`0x12`/`0x05`/`0x0b`/`0x01`
    /`0x02`/`0x05` burst, then later defers kind `0x25`, reaches terminal
    kind `0x0e`, receives the synthetic minimal terminal kind-`0x05`, defers
    post-terminal kind `0x15`, and closes.
  - In this run the terminal `0x0e` body tail was
    `000000000000004b0000000000000000`, trailer `ca9e9751`.
  - Main BAP stayed alive briefly after the activity close, emitted post-
    activity state/keepalives, and then disconnected into the same visible
    error.
- Current interpretation:
  - The input script is not the blocker; the YAML flow is the standard driver
    and completed the full Tower launch sequence in this run.
  - The previous overly broad selected-account fallback was a real replay
    alignment bug and is now fixed.
  - The active blocker remains activity/no-peer selected-account semantics:
    after a cleaner preterminal path, the live no-peer branch still closes
    after terminal `0x0e` plus post-terminal `0x15` instead of continuing into
    the captured follow-up path such as kind `0x23`.

## 2026-06-01 Addendum: `0x30` Selector Rewrite Probe

- Hardware comparison:
  - May 29 activity connection `3` sends selected-account kind `0x30` with
    body selector `00000003`, then continues with client kinds `0x12`, `0x06`,
    `0x23`, `0x0f`, `0x2c`, and `0x23`.
  - The local no-peer run sends kind `0x30` with body selector `00000000`.
    Replaying the captured `0x30` response burst without carrying that live
    selector is therefore suspicious.
- Code change:
  - The generic selected-account fallback path now annotates replayed `0x09`
    frames with the captured and live `0x08` requests, matching the exact-
    match/future-match paths.
  - Added a targeted semantic rewrite span for selected-account kind `0x30`'s
    4-byte body selector. This covers `00000003 -> 00000000` changes that a
    naive byte-diff span sees as only a one-byte difference.
  - Regression coverage is in
    `TestCaptureReplaySelectedAccountFallbackDoesNotConsumeDifferentKindBurst`.
- Verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'FallbackDoesNotConsumeDifferentKindBurst|NoPeerMissPromotesNonterminalBursts|MinimalTerminalFallback|TailMismatch|SelectedAccountNoPeer|SelectedAccountTerminal' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted retest:
  - Server log:
    `.d1/runlogs/server-tower-20260601-kindstrict-selector-rewrite.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-kindstrict-selector-rewrite/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-kindstrict-selector-rewrite-after45.png`.
  - The flow summary was `status: ok`; no manual input was used.
- Result:
  - Final screen remained `porpoise`.
  - The `0x30` fallback burst was sent, and selected-account rewrite triggered
    on at least part of that burst, but the client still sent kind `0x25`,
    terminal kind `0x0e`, then post-terminal kind `0x15` and closed activity
    BAP.
  - The terminal body tail remained the local no-peer shape
    `000000000000004b0000000000000000`, trailer `ca9e9751`.
- Interpretation:
  - The selector rewrite was a correctness fix for fallback replay hygiene, but
    not enough to make the client follow the May 29 captured post-`0x30`
    sequence.
  - The remaining problem is likely not a simple selector substitution in the
    captured `0x30` response burst. It points back to field-level generation of
    selected-account/activity state for the no-peer branch, or to earlier state
    that decides why the live branch asks for `0x25 -> 0x0e -> 0x15` instead
    of the captured `0x12/0x06/0x23/...` path.

## 2026-06-01 Addendum: Post-`0x30` Captured Branch Probes

- Goal:
  - Test whether the live no-peer branch after selected-account kind `0x30`
    can be kept closer to the May 29 connection-3 hardware branch by replaying
    the response-bearing captured requests the local client skipped.
- Code changes:
  - After a selected-account `0x30` response burst has been promoted, a live
    kind `0x25` may consume the next captured kind-`0x23` response burst.
  - After that promoted `0x23` burst, the normal early `0x0f` poll deferral is
    lifted so the captured `0x0f` burst remains reachable.
  - If live terminal `0x0e` arrives before those captured `0x0f`/`0x2c`
    requests, replay prepends the missed captured `0x0f` and `0x2c` state
    bursts before the synthetic minimal terminal kind-`0x05`.
  - If live sends post-terminal kind `0x25` after that path, replay answers a
    minimal kind-`0x05` status instead of deferring it.
  - Regression coverage:
    `TestCaptureReplaySelectedAccount25After30CanConsumeCaptured23Burst` and
    `TestCaptureReplaySelectedAccountTerminalAfterPromoted23PrependsMissedState`.
- Verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run '25After30|TerminalAfterPromoted23|FallbackDoesNotConsumeDifferentKindBurst|NoPeerMissPromotesNonterminalBursts|SelectedAccountTerminal|TailMismatch' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run after `0x25 -> captured 0x23` compatibility:
  - Server log:
    `.d1/runlogs/server-tower-20260601-after30-25to23.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-after30-25to23/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-after30-25to23-after45.png`.
  - Result: still `porpoise`.
  - Activity did move: live kind `0x25` after `0x30` received the captured
    `0x23` burst (`0x09` kind `0x05` contexts `20..23`). The client then sent
    terminal `0x0e`, post-terminal `0x15`, another `0x25`, and closed.
- Scripted run after prepending missed `0x0f`/`0x2c` state before terminal:
  - Server log:
    `.d1/runlogs/server-tower-20260601-preterminal-after23.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-preterminal-after23/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-preterminal-after23-after45.png`.
  - Result: still `porpoise`.
  - Activity terminal `0x0e` received the captured `0x0f`/`0x2c` state burst
    (`0x09` kinds `0x05`, `0x05`, `0x05`, `0x2a`, `0x01`, `0x02`, `0x0b`)
    plus minimal terminal `0x05`. The client then sent post-terminal kind
    `0x25`, got no response, and closed.
- Scripted run after post-terminal `0x25` minimal status:
  - Server log:
    `.d1/runlogs/server-tower-20260601-postterminal-25-status.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-postterminal-25-status/`.
  - Post-wait screenshot:
    `.d1/runlogs/tower-20260601-postterminal-25-status-after45.png`.
  - Result: still `porpoise`.
  - Activity got the post-terminal kind-`0x25` minimal status at context `32`,
    then closed without sending another selected-account request.
- Interpretation:
  - These targeted replay branches moved the activity BAP boundary forward
    several small steps, but still did not satisfy the activity session.
  - The current local tail is now: `0x30` response burst, live `0x25` gets
    captured `0x23` burst, live terminal `0x0e` gets captured `0x0f`/`0x2c`
    state plus minimal terminal, live `0x15` deferred, live `0x25` gets minimal
    status, then activity close.
  - Further blind replay branch filling is likely lower value. The next useful
    work is RE of the v1.24 selected-account response handlers, especially why
    the client closes activity after this post-terminal status and what state
    should be set for a no-peer Tower activity session.

## 2026-06-01 Addendum: Long YAML Flow And Terminal-Defer Control

- User-observed behavior:
  - Tower launch sits on a black loading/contacting screen for roughly 15
    seconds, then surfaces a character-server error.
  - The visible error is delayed relative to the protocol failure: activity BAP
    closes first, then main BAP continues on keepalives until the UI times out.
- Input-flow cleanup:
  - Extended `tools/input_examples/select_titan_launch_tower.yml` to capture
    screenshots at 5, 25, and 45 seconds after the Tower launch confirmation.
  - Dry-run validation passed:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --dry-run`.
  - The Tower flow should remain the canonical driver for future retests; do
    not mix manual cursor movement into protocol verdicts.
- Control run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-terminal-defer-longflow.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-terminal-defer-longflow/`.
  - Flags differed from the current baseline only by using
    `-bap-replay-selected-account-terminal defer` and
    `-bap-replay-activity-selected-account-terminal defer`.
- Result:
  - The YAML flow completed with `status: ok`; no manual input was used.
  - 5s and 25s post-launch screenshots were black loading screens; the 45s
    screenshot showed `porpoise`.
  - Activity selected-account tail was:
    `0x30 -> 0x25 -> 0x0e -> 0x15 -> 0x25 -> close`.
  - Deferring terminal `0x0e` did not make the client naturally send the
    hardware capture's later `0x23` tail. The post-terminal `0x25` still got
    only the generic minimal `0x05` status, then activity BAP closed.
- Interpretation:
  - The black screen/contacting timeout is not an input-script problem.
  - The next blocker remains the no-peer activity selected-account state,
    especially why local no-peer terminal/post-terminal traffic asks for
    `0x25` where the closest hardware branch proceeds through `0x23` or carries
    nonzero terminal/session fields.

## 2026-06-01 Addendum: Selected-Account Fallback Scan Fix

- Driver policy: Tower-load verdicts in this addendum used the deterministic
  YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input was not used for the valid protocol verdict.
- Fixed a replay scanner bug in `selectedAccountFallbackFrames`. The loop used
  a `for i++` shape while also consuming whole captured server bursts inside
  the loop, so after skipping a nonmatching burst it advanced one extra event
  and skipped the next captured client request. In the May 29 activity
  connection this skipped the captured second `0x25` immediately after the
  skipped `0x0f` burst.
- Added focused coverage:
  `TestCaptureReplaySelectedAccountFallbackScansPastNonmatchingBurst`.
- Verification passed:
  - `go test ./internal/bap ./cmd/d1-server`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run after the scan fix:
  - Server log:
    `.d1/runlogs/server-tower-20260601-fallback-scan-fix.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-fallback-scan-fix/`.
  - Post-launch screenshots:
    `.d1/runlogs/tower-20260601-fallback-scan-fix-after5.png`,
    `.d1/runlogs/tower-20260601-fallback-scan-fix-after25.png`,
    `.d1/runlogs/tower-20260601-fallback-scan-fix-after45.png`.
  - Result: still `porpoise`.
- Effect:
  - The local activity stream now receives the missing captured second `0x25`
    response burst (`0x09` kinds `0x0b`, `0x01`, `0x02`) instead of deferring
    that request.
  - After that improvement, the activity tail still ends in the same broad
    failure shape: deferred `0x15`/later `0x25` traffic, activity close, main
    BAP `0xab -> 0x2a subtype=3`, several launch-tail `0x7b` records, then
    eventual timeout/error.
- Inconclusive diagnostic:
  - A follow-up run added `-bap-replay-suppress-launch-promotion`, but it
    stalled before character selection with the screen still on the loading
    spinner. Because the flag should not affect that early path, treat
    `.d1/runlogs/server-tower-20260601-fallback-scan-no-launch-promo.log` as
    an emulator/startup-stall artifact, not a Tower-load verdict.
- Current boundary:
  - The input script is not the blocker; the YAML flow completed and launched
    Tower on the valid run.
  - The replay scanner bug was real and fixed a missed captured response, but
    it did not satisfy the activity session.
  - The next useful work remains semantic RE/generation for the no-peer
    selected-account terminal/post-terminal branch and the main post-activity
    `0xab` / `0x2a subtype=3` transition, not more manual input tuning.

## 2026-06-01 Addendum: Post-Terminal 0x25 Deferral

- Changed the post-terminal selected-account kind `0x25` handling after the
  promoted `0x23` branch. Instead of fabricating a minimal kind-`0x05` status,
  the server now accepts/defer-handles that request with no immediate response.
  The closest hardware activity tail does not show an immediate selected-
  account response after the comparable follow-up, so this is a cleaner
  baseline than inventing a status row.
- Verification passed:
  - `go test ./internal/bap -run 'PostTerminal|TerminalAfterPromoted23|25After30|FallbackScansPastNonmatchingBurst' -count=1`
  - `go test ./internal/bap ./cmd/d1-server -count=1`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-postterminal25-defer.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-postterminal25-defer/`.
  - Post-launch screenshots:
    `.d1/runlogs/tower-20260601-postterminal25-defer-after5.png`,
    `.d1/runlogs/tower-20260601-postterminal25-defer-after25.png`,
    `.d1/runlogs/tower-20260601-postterminal25-defer-after45.png`.
  - Result: still `porpoise`.
- Effect:
  - The YAML flow completed and launched Tower; no manual input was used for
    this verdict.
  - Activity BAP deferred live post-terminal `0x15` at context `24`, deferred
    live post-terminal `0x25` at context `25`, then the activity socket closed
    about `0.05s` later.
  - Main BAP stayed alive until roughly `16s` after the activity close, then
    disconnected after keepalives/post-activity replay, matching the visible
    black loading/contacting screen before the character-server error.
- Interpretation:
  - The fabricated minimal post-terminal `0x25` status was not the primary
    blocker. Removing it did not change the broad failure shape.
  - The next useful target is still the semantic no-peer selected-account
    completion state: terminal `0x0e`, the immediately following `0x15`/`0x25`
    probes, and how that activity result feeds the main `0xab` /
    `0x2a subtype=3` post-activity transition.

## 2026-06-01 Addendum: Activity Conn2 Control And Inner Handler Trace

- Driver policy/correction:
  - Tower verdicts in this addendum used the deterministic YAML flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  - The user-visible symptom remains: black Tower loading/contacting-server
    state for a short period, then a character-server error. This is no longer
    an input-script/cursor question for controlled runs.
- May 29 activity connection `2` control with current code:
  - Server log:
    `.d1/runlogs/server-tower-20260601-conn2-current.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-conn2-current/`.
  - Flow summary was `status: ok`; Titan select, Director, Tower selection,
    Launch, and post-launch confirmation were script-driven.
  - Result: final scripted screenshot was the character-server error
    `porpoise`.
  - Activity selected-account reached terminal kind `0x0e` at context `24`;
    the terminal body tail was `00000000000000420000000000000000`, trailer
    `ca9e9751`.
  - The server sent only the synthetic minimal terminal kind-`0x05` body
    `000000001580`; live then sent post-terminal kind `0x15`, and the activity
    socket closed shortly afterward.
  - Interpretation: May 29 activity connection `2` is still worse than
    connection `3` for the no-peer Tower path. It does not provide the missing
    selected-account continuation.
- Added focused v1.24 selected-account inner tracepoints to
  `tools/rpcs3_rsp_probe.py`:
  - `0x00272cec`: inner selected-account kind dispatch inside the common
    virtual target.
  - `0x00272cf4`: return from the concrete selected-account handler.
  - Verification:
    `python3 -m py_compile tools/rpcs3_rsp_probe.py`.
- RSP traced YAML run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-innertrace.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-innertrace/`.
  - RSP trace:
    `.d1/runlogs/rsp-selected-account-v124-inner-20260601-trace.log`.
  - Flow summary was `status: ok`; no manual input was used for the verdict.
  - Result: final scripted screenshot was still `porpoise`.
- Trace result:
  - The trace count line reported hits at `0x00272cec`, `0x00272cf4`,
    `0x0048e93c`, `0x0048e998`, and `0x005b3ca0`. The detailed dump contains
    26 inner dispatch records and 26 inner returns; all detailed inner returns
    had `r3=1`.
  - At outer dispatch `0x0048e998`, the common target remains `0x00272ca4`.
  - At inner dispatch `0x00272cec`, the concrete response-kind handler target
    is in `r6`, table kind in `r9`, body pointer in `r4`, and body length in
    `r5`.
  - Observed concrete handlers:
    - response kind `0x05` -> `0x00276300`
    - response kind `0x0b` -> `0x00271618`
    - response kind `0x01` -> `0x00e2e54c`
    - response kind `0x02` -> `0x00e2e6f4`
    - response kind `0x12` -> `0x00e2e9ec`
    - response kind `0x2a` -> `0x00e2f390`
- Current interpretation:
  - The v1.24 client is parsing and applying the selected-account response
    rows; the Tower failure happens after those handlers run.
  - The next high-value RE targets are `0x00276300` for response kind `0x05`
    and `0x00271618` for response kind `0x0b`, because they handle the short
    terminal/status rows and large selected-account completion blobs that most
    directly affect the no-peer activity terminal/post-terminal state.

## 2026-06-01 Addendum: Narrow `0x30` Selector Rewrite Control

- User-visible symptom remained unchanged: after Tower launch, the game sat on
  the black loading/contacting-server state for a short period, then surfaced
  the character-server error `porpoise`.
- This verdict used the deterministic YAML flow, not manual input:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-no-broad-05-selector-rewrite`.
  Flow summary was `status: ok`; the script clicked through title, Titan
  select, Destinations, Tower, Launch, and the post-launch confirmation.
- Code change:
  - The selected-account `0x30` request body selector rewrite is now limited to
    response kind `0x12`.
  - The previous semantic rewrite replaced every captured `00000003` occurrence
    in replayed response bodies with the live no-peer `00000000` selector. In
    the May 29 activity connection `3` `0x30` burst, that broad replacement
    only visibly fired on the large kind-`0x05` state body, which contains many
    incidental `00000003` words.
  - Added regression coverage:
    `TestRewriteCaptureReplaySelectedAccountPayloadDoesNotBroadlyRewriteStateBodySelector`.
- Verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'RewriteCaptureReplaySelectedAccountPayload|FallbackDoesNotConsumeDifferentKindBurst|25After30|TerminalAfterPromoted23' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./... -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Run artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-no-broad-05-selector-rewrite.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-no-broad-05-selector-rewrite/`.
  - Final screenshot:
    `.d1/runlogs/flow-tower-20260601-no-broad-05-selector-rewrite/036-screenshot.png`.
- Result:
  - The large `0x30` response kind-`0x05` state body no longer logged
    `selected_account_rewritten=true`; the small response kind `0x12` also did
    not rewrite because the captured payload does not contain the exact
    4-byte selector word.
  - The activity stream still followed the same failure class:
    `0x30 -> 0x25 -> 0x0e -> 0x15 -> 0x25 -> close`. Main BAP continued with
    keepalives and the post-activity `0xab -> 0x2a subtype=3` tail, then the
    visible screen ended in `porpoise`.
- Interpretation:
  - The broad `0x30` selector rewrite was unsafe replay hygiene and is now
    narrowed, but it was not the Tower-load blocker.
  - The active blocker remains field-level no-peer selected-account/activity
    completion. The local no-peer activity branch still closes after terminal
    and post-terminal selected-account traffic instead of continuing into the
    captured kind-`0x23`/later activity path.
  - Further blind selected-account replay permutations are lower value than
    understanding what state those handlers write and how the live no-peer
    terminal `0x0e` tail should drive the terminal response.

## 2026-06-01 Addendum: Post-Terminal 0x25 Status Control

- Added an isolated selected-account terminal mode:
  `continuity-post15-25-status`.
  - It preserves the `continuity-post15-status` behavior.
  - It additionally allows a synthetic minimal selected-account response
    kind `0x05` for a live post-terminal kind `0x25`.
  - Existing modes remain unchanged so this failed experiment is opt-in.
- Test/build verification:
  - `python3 -m py_compile tools/rpcs3_rsp_probe.py`
  - `GOTMPDIR=.d1/gotmp GOCACHE=.d1/gocache go test ./internal/bap`
  - `GOTMPDIR=.d1/gotmp GOCACHE=.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdict run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-post1525-status.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-post1525-status/`.
  - Command used the canonical YAML flow, not manual driving:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-post1525-status`.
  - Flow summary was `status: ok`; Titan select, Director, Tower selection,
    Launch, post-launch confirm, and 5s/25s/45s screenshots were all driven by
    the input script.
  - Result screenshots:
    - `032-screenshot.png`: black Tower loading spinner at 5s.
    - `034-screenshot.png`: black loading screen at 25s.
    - `036-screenshot.png`: character-server error `porpoise` at 45s.
- Packet boundary:
  - Activity connection remote `127.0.0.1:60596`.
  - The run reached the long selected-account activity stream and got through:
    `0x30` response burst, live `0x25` answered with captured kind-`0x05`
    rows, and terminal kind `0x0e` answered with the captured terminal-state
    burst plus the minimal terminal `0x05`.
  - The live post-terminal kind `0x25` at context `24` was answered with the
    synthetic minimal kind-`0x05` status at server context `35`.
  - The activity socket closed about `57ms` later; main BAP survived for
    keepalives until `10:37:16.687`, then disconnected and produced the visible
    `porpoise`.
- Interpretation:
  - Forcing a minimal response to post-terminal `0x25` is not enough. The
    current blocker is still semantic selected-account/activity completion
    state, not input automation and not merely a missing post-terminal status.
  - Next work should prioritize field-level decode/generation of selected-
    account kind `0x05` and `0x0b` state, especially what the v1.24 handlers
    at `0x00276300` and `0x00271618` write for the terminal and post-terminal
    rows.

## 2026-06-01 Addendum: Preterminal 0x0f Poll Status Control

- Added another isolated activity selected-account terminal mode:
  `continuity-poll-post15-status`.
  - It preserves the continuity/post-`0x15` behavior.
  - It additionally answers preterminal selected-account kind `0x0f` polls
    with a synthetic minimal kind-`0x05` status without advancing the captured
    replay timeline.
  - Default behavior remains unchanged: early `0x0f` polls still defer in
    normal/capture modes so they do not consume future captured bursts.
- Test/build verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./...`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdict run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-poll-post15-status.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-poll-post15-status/`.
  - Command used the canonical YAML flow, not manual driving:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-poll-post15-status`.
  - Flow summary was `status: ok`; the script selected the Titan, opened the
    Director, selected Tower, clicked Launch, confirmed launch, and recorded
    the 5s/25s/45s post-launch screenshots.
  - Result screenshots:
    - `032-screenshot.png`: black Tower loading spinner at 5s.
    - `034-screenshot.png`: black loading screen at 25s.
    - `036-screenshot.png`: character-server error `porpoise` at 45s.
- Packet boundary:
  - Activity connection remote `127.0.0.1:60709`.
  - The new mode answered five preterminal live `0x0f` polls at client
    contexts `13..17` with minimal kind-`0x05` statuses at server contexts
    `17..21`.
  - The stream then reached live `0x30`; replay sent the captured
    `0x12`/large `0x05`/`0x0b`/`0x01`/`0x02`/`0x05` burst.
  - Live `0x25` after `0x30` received the captured four kind-`0x05` rows.
  - Live terminal `0x0e` received the promoted captured terminal-state burst
    plus the synthetic minimal terminal `0x05`.
  - Live post-terminal `0x15` received the synthetic minimal kind-`0x05`
    status, then live post-terminal `0x25` was deferred. The activity socket
    closed about `49ms` later; main BAP stayed alive briefly and then the
    client showed `porpoise`.
- Capture comparison:
  - May 29 activity connection `3` after captured `0x30` continues with
    `0x12`, `0x06`, `0x23`, `0x0f`, `0x2c`, and more `0x23` traffic.
  - The local no-peer branch still goes through
    `0x25 -> 0x0e -> 0x15 -> 0x25 -> close` even after preterminal `0x0f`
    polls are answered. This means the poll starvation hypothesis is not the
    primary blocker.
- Static RE note:
  - The Ghidra MCP did not have functions defined at the runtime handler
    addresses, but local Capstone disassembly of
    `.d1/ps3-capture/EBOOT.1.24.elf` confirms:
    - `0x00276300` is code for the selected-account kind-`0x05` handler. It
      tests bit `0x0200` at handler-object offset `0x128`, calls a virtual
      accessor, then calls `0x0012f264(body_ptr, body_len)`; on failure it sets
      that bit and still returns success.
    - `0x00271618` is a thin wrapper over `0x00271494`, the kind-`0x0b`
      handler. That path builds a large stack state buffer, parses the blob via
      `0x001db34c`, installs/updates selected-account state with helpers around
      `0x002765d4`, `0x0012f474`, and `0x002765f8`, and sets bit `0x0100` at
      handler-object offset `0x128`.
- Interpretation:
  - This control reproduced the user's observed black loading/contacting phase
    and final character-server `porpoise`, but with deterministic scripted
    input.
  - The active blocker remains semantic no-peer activity completion state.
    Further blind replay/status filling is now lower value than decoding or
    generating the selected-account `0x05`/`0x0b` rows that make the
    no-peer terminal branch complete.

## 2026-06-01 Addendum: Manual Observation And Driver Correction

- User-visible symptom from the latest observation: after Tower launch, the
  client sat on the black loading screen with repeated "Contacting Destiny
  Servers" messages for roughly fifteen seconds, then surfaced a
  character-server error (`weasel` in the manual observation; recent scripted
  screenshots usually show the same failure class as `porpoise`).
- The server-side boundary remains earlier than the visible UI error:
  activity BAP reaches selected-account terminal/post-terminal traffic, closes,
  and main BAP survives briefly on keepalives and post-activity replay before
  the UI reports the character-server failure.
- Driver rule: protocol verdicts must be run with the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  Manual input/screen observation is acceptable for diagnosis or calibration
  only, and should not be treated as the verdict unless called out explicitly.
- Current interpretation: the latest symptom is not an input-script failure.
  It is consistent with the existing no-peer activity selected-account blocker:
  the local branch still reaches `0x30 -> 0x25 -> 0x0e -> 0x15/0x25 -> close`
  instead of continuing into the hardware follow-up path.

## 2026-06-01 Addendum: Trace Anchor Caveat

- Rechecked the v1.24 selected-account trace labels against static disassembly
  of both `.d1/ps3-capture/EBOOT.1.24.elf` and the patched RPCS3 boot ELF
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- The two files have identical bytes at the currently documented selected-
  account trace anchors, so this is not a patch-shift issue.
- Several labels in `tools/rpcs3_rsp_probe.py` are too strong:
  - `0x0048e998` disassembles as a `blr` in the local ELF, not a clean
    response-kind dispatch entry.
  - `0x00272cec` / `0x00272cf4` are in a stack-clearing region inside the
    function starting near `0x00272c60`, not a concrete selected-account
    handler call/return boundary.
  - `0x00276300` and `0x00271494` are inside broader functions; they should
    not be treated as verified standalone handlers for response kinds `0x05`
    and `0x0b`.
- The existing traces remain useful as selected-account envelope/payload
  snapshots because registers and memory at those breakpoints match BAP `0x09`
  rows. The handler-target mapping is provisional, though.
- Updated `notes/bap-packet-map.md` and `notes/private-server.md` to downgrade
  the handler mapping and record that the next RE step is remapping the
  selected-account dispatch before making field-level handler claims.

## 2026-06-01 Addendum: Handler Trace State Interpretation

- Reviewed the existing v1.24 selected-account handler trace:
  `.d1/runlogs/rsp-selected-account-v124-handlers-20260601-trace.log`.
- The trace reinforces that selected-account response kind `0x0b` is not a
  simple status/ack. The `0x00271494` core handler writes state under the
  selected-account handler object:
  - `+0xe00` carried branch/state words that advanced through `0x4b`,
    `0x4d`, `0x4e`, and `0x4f`.
  - `+0x6440` became populated with the session id `fc0fe6dbe7350000` and
    endpoint-like entries including `00248d92fc0a0000`,
    `00248d7586d40000`, and `00248df694270000`.
- Kind `0x05` at `0x00276300` accepts both large state/status rows and tiny
  status rows such as `000000001580`, but the tiny rows do not install the
  same `+0xe00`/`+0x6440` activity state.
- Interpretation:
  - The replayed rows are reaching real v1.24 handlers.
  - The current local failure is likely missing or wrong no-peer-compatible
    `0x0b`/activity-state content, not merely a missing `0x05` terminal
    status.
  - Next implementation should avoid more broad "respond with minimal status"
    experiments and instead derive/generate the selected-account state rows
    needed by the local no-peer terminal branch.

## 2026-06-01 Addendum: Selected-Account 0x2f Promotion Control

- Corrected the latest test setup after one invalid boot used the default
  EBOOT path and therefore attempted SignOn on port `443`. The valid Tower
  replay verdicts must boot the patched 1.24 SignOn-8443 EBOOT and then use
  the deterministic YAML flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
- Added replay handling for a selected-account kind `0x2f` boundary that was
  previously easy to skip:
  - Kind `0x2f` is now allowed as a selected-account fallback request kind.
  - If an exact timeline match for live `0x2f` produces no immediate server
    frames, replay scans forward to a future captured `0x2f` request with a
    response burst and promotes that burst.
  - After a `0x2f` burst is promoted, later selected-account `0x0f` polls are
    allowed to use captured responses instead of being forced into the minimal
    synthetic poll status path.
- Test/build verification:
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'FallbackAllows2F|PollUsesCaptureAfter2F|2FSkipsEmptyCapturedMatch|Post15State|MinimalPollPost15|TerminalAfterPromoted23|25After30|FallbackScansPastNonmatchingBurst' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdict run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-force-2f-burst.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-force-2f-burst/`.
  - The flow completed through Titan select, Director, destination select,
    Tower launch, and post-launch wait/capture steps. This was not manual
    controller driving.
  - User-visible result remained black Tower loading/contacting-server for a
    while, then the client disconnected from BAP and surfaced the same
    character-server failure class.
- Packet boundary:
  - Activity selected-account connection `127.0.0.1:61623` now reaches live
    kind sequence including `0x2f` at selected-account context `45`, and replay
    sends the captured `0x2f` response burst: `05/62`, `05/96`, `05/40`,
    `05/40`, `05/77`, `0b/1691`, `05/59`, `05/40`, `0b/1691`, `05/43`, plus
    one additional response.
  - Post-`0x2f` live `0x25` and `0x0f` traffic receives richer captured
    selected-account rows through context `54`; after that, live `0x0f` polls
    defer because the selected capture has no further immediate response rows.
  - Main BAP continued past this selected-account reset and sent additional
    generated-completion `0x02be` responses, `0xab` status/report payloads,
    and a late captured `0x7b` record burst before disconnecting.
- Interpretation:
  - The latest black-screen/contacting timeout is not caused by the input
    driver. The YAML flow did what it was supposed to do.
  - The `0x2f` replay hole is fixed, but it did not make Tower load. The active
    blocker remains semantic activity/no-peer completion: selected-account
    eventually runs out of captured follow-up rows and closes, while main BAP
    continues briefly with post-activity/generated-completion traffic.
  - Next useful work should focus on decoding/generating the no-peer selected-
    account continuation rows after the `0x2f`/post-`0x2f` burst, and on the
    main-connection `0x02be`/`0xab` completion state that appears just before
    final disconnect.

## 2026-06-01 Addendum: Clean Scripted Post-`0x2f` Control

- Corrected the driver after a diagnostic flow with `--output-dir` aborted on
  local RPCS3 window-bounds capture after character select. The clean control
  reran the same deterministic YAML without per-step review capture:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml`.
  The flow completed with `status: ok`; no manual cursor continuation was used.
- Follow-up tooling fix: `tools/rpcs3ctl.py` now treats successful-step review
  screenshots as best-effort. If `--output-dir` cannot capture a review
  screenshot because RPCS3 window bounds are temporarily unavailable, the flow
  records `review_screenshot_error` in `flow-summary.json` instead of aborting
  the actual input sequence.
- Server command was the current no-peer Tower setup with
  `-bap-replay-peer-udp-endpoint none`,
  `-bap-replay-activity-capture tower-launch-20260529`,
  `-bap-replay-activity-connection 1`, and
  `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`.
- Artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-scripted-clean-post2f.log`.
  - Post-launch screenshots:
    `.d1/runlogs/select-titan-launch-tower-after-launch-5s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-25s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-45s.png`,
    `.d1/runlogs/scripted-clean-post2f-after-extra60.png`, and
    `.d1/runlogs/scripted-clean-post2f-live-now.png`.
- User-visible result:
  - Black Tower loading screen. The user observed roughly 15 seconds of
    "Contacting Destiny Servers" before the final `weasel` error.
- Packet boundary:
  - Activity selected-account stayed alive much longer than earlier terminal
    tests and repeatedly cycled through live
    `0x2f -> 0x0f... -> 0x25 -> 0x0f...`.
  - The first promoted `0x2f` burst was sent at selected-account context `47`;
    later repeats occurred at contexts `78`, `109`, and `140`.
  - Post-`0x2f` `0x0f` polls received captured rows such as
    `05/77 05/99 0b/1691`, `05/62 05/74`, and later
    `2a/2 01/302 02/5 0b/17`, then fell back to tiny `05/6` poll statuses.
  - The live no-peer branch still does not naturally advance into the hardware
    Tower capture's later `0x23`-heavy selected-account sequence.
- Interpretation:
  - The active blocker is not the input driver. The deterministic YAML can drive
    Titan select, Director, Tower selection, and Launch reliably enough for
    protocol verdicts.
  - The post-`0x2f` capture promotion is another alignment improvement, but it is
    still replaying/grafting state rows rather than generating the exact
    no-peer selected-account/activity state the client expects.
  - Next work should stay focused on selected-account field semantics around
    the repeated `0x2f`/`0x25`/`0x0f` loop and on why the local branch never
    emits the capture's follow-up `0x23` requests.
- Tool verification:
  - `uv run python -m py_compile tools/rpcs3ctl.py`
  - `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --dry-run --output-dir .d1/runlogs/flow-dryrun-review-best-effort`

## 2026-06-01 Addendum: Post-`0x2f` Poll Drain Retest

- Replay change:
  - The first attempt preserved a captured post-`0x2f` selected-account kind
    `0x25` boundary, but the live no-peer branch never sent the corresponding
    `0x25` and instead stayed in `0x0f` polling.
  - Updated post-`0x2f` poll handling so live selected-account `0x0f` polls may
    drain captured continuation bursts including `0x25`, then continue into the
    following captured rows.
  - Added `TestCaptureReplaySelectedAccountPost2FPollDrainsCaptured25`.
- Verification before the run:
  - `gofmt -w internal/bap/replay.go internal/bap/replay_test.go`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap -run 'Post2FPollDrainsCaptured25|PollDrainsContinuationBurstsAfter2F|PollUsesCaptureAfter2F|PollUsesMinimalStatusAfter2FCaptureExhausted|PollDefersAfter2FCaptureExhausted|2FSkipsEmptyCapturedMatch' -count=1`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go test ./internal/bap ./cmd/d1-server -count=1`
  - `uv run python -m py_compile tools/rpcs3ctl.py`
  - `GOTMPDIR=/Users/nickgregory/dev/d1/.d1/gotmp GOCACHE=/Users/nickgregory/dev/d1/.d1/gocache go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdict run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-post2f-drain25.log`.
  - YAML flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-post2f-drain25`.
  - Flow summary was `status: ok`; it selected Titan, opened Director, selected
    Tower, moved to Launch, pressed Cross, confirmed Launch, and captured the
    post-launch checkpoints. No manual input was used for the verdict.
  - Screenshots:
    `.d1/runlogs/select-titan-launch-tower-after-launch-5s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-25s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-45s.png`, and
    `.d1/runlogs/tower-20260601-post2f-drain25-final.png`.
- User-visible result:
  - All post-launch screenshots remained black. The final screenshot after the
    scripted flow was still black; this local run was stopped before waiting for
    a later visible error.
- Packet boundary:
  - The activity selected-account connection made 65 selected-account requests.
  - It reached live kind `0x2f` at selected-account context `0x2c`, then live
    kind `0x25` at context `0x2d`, followed by repeated live kind `0x0f`.
  - Post-`0x2f` rows now drained farther than the preserve-`0x25` experiment:
    after the `0x2f` burst, the live `0x25` received captured
    `05/59 05/59 0b/1691 01/302 02/5 05/40 0b/1700`; following `0x0f` polls
    drained captured rows through `2a/2 01/302 02/5 0b/17`.
  - After that, the stream fell back to tiny `05/6` poll statuses. The live
    branch still did not emit the hardware Tower capture's later `0x23`
    follow-up request sequence.
- Interpretation:
  - The deterministic input script is not the blocker for this result. It
    completed the full Tower launch path and produced review artifacts.
  - The post-`0x2f` replay alignment is better, but the active failure remains
    semantic activity/no-peer selected-account state. Blindly draining captured
    rows can keep the activity socket alive longer, but it still does not make
    the client transition to the captured `0x23`-heavy branch or render Tower.

## 2026-06-01 Addendum: Post-`0x25` Poll Continuation And `0x2f` Anti-Wrap

- Rejected hypothesis:
  - A first attempt assumed the leading word of selected-account `0x05` response
    bodies was a live request selector that should be rewritten. Comparing the
    hardware activity capture showed it is an advancing row/state id
    (`00000002...`, `00000003...`, `00000004...`), so that patch was backed out.
- Replay changes:
  - Added `selectedAccountPromoted25` so an activity selected-account `0x25`
    promotion lets later live `0x0f` polls drain captured continuation rows,
    not only post-`0x2f` polls.
  - When post-`0x25` captured continuation rows are exhausted and the terminal
    policy allows minimal poll statuses, `0x0f` now receives the same tiny
    `05/6` status used after exhausted post-`0x2f` rows instead of being
    deferred forever.
  - Added a guard so a second `0x2f` after a promoted `0x2f` cannot wrap
    backward to stale prior capture rows if no future captured `0x2f` exists.
- Tests added:
  - `TestCaptureReplaySelectedAccountPollUsesCaptureAfter25Promotion`
  - `TestCaptureReplaySelectedAccountPollUsesMinimalStatusAfter25CaptureExhausted`
  - `TestCaptureReplaySelectedAccountSecond2FDoesNotWrapToPriorCapture`
- Verification:
  - `go test ./internal/bap -run 'SelectedAccountPollUsesCaptureAfter25|SelectedAccountPollUsesMinimalStatusAfter25|SelectedAccountSecond2FDoesNotWrap|SelectedAccountPollUsesMinimalStatusAfter2F|SelectedAccountPollDefersAfter2F|SelectedAccountPollDrainsContinuation|Post2FPollDrainsCaptured25|SelectedAccount2FSkipsEmptyCapturedMatch' -count=1`
  - `go test ./internal/bap ./cmd/d1-server -count=1`
  - `uv run python -m py_compile tools/rpcs3ctl.py`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdicts:
  - `.d1/runlogs/server-tower-20260601-25poll-continuation.log`
  - `.d1/runlogs/server-tower-20260601-25poll-minimal-after-exhaust.log`
  - `.d1/runlogs/server-tower-20260601-25poll-minimal-antiwrap.log`
  - `.d1/runlogs/flow-tower-20260601-25poll-continuation/`
  - `.d1/runlogs/flow-tower-20260601-25poll-minimal-after-exhaust/`
  - `.d1/runlogs/flow-tower-20260601-25poll-minimal-antiwrap/`
- User-visible result:
  - All verdicts used `tools/input_examples/select_titan_launch_tower.yml`.
    Manual input was not used for the verdicts.
  - The flow selected Titan, opened Director, selected Tower, launched, and
    captured the post-launch screenshots. The game still stayed on a black Tower
    loading screen at the 45-second checkpoint.
- Packet boundary:
  - The first fix eliminated the old immediate post-`0x25` `0x0f` deferral: the
    activity selected-account stream now drains captured rows through the
    `2a/2 01/302 02/5 0b/17` tail and then answers repeated `0x0f` polls with
    minimal `05/6` status rows.
  - The remaining live branch still diverges from hardware. Instead of reaching
    the hardware activity connection's late `0x23` sequence, the local no-peer
    client continues into repeated `0x25`, `0x0f`, and `0x2f` cycles.
  - In the anti-wrap verdict, the observed live `0x2f` at selected-account
    context `0x30` still matched a future captured `0x2f`, so the anti-wrap guard
    did not change the 45-second visible result. It prevents only stale backward
    replay after a promoted `0x2f`.
- Interpretation:
  - The input script is working. The blocker is now semantic activity
    selected-account/no-peer state, not automation.
  - The server is still grafting captured state rows onto a local branch whose
    request sequence does not match the hardware Tower branch. Next work should
    decode or model the selected-account request kinds around `0x23`, `0x25`,
    `0x2f`, and the repeated `0x0f` poll statuses so the server can generate the
    state transition that makes the client leave black loading.

## 2026-06-01 Addendum: Selected-Account Replay Provenance Run

- Code/tooling changes:
  - Selected-account replay frames now retain captured/live request provenance
    even when the captured request and live request differ in length. The
    send-time payload rewrite still only runs for equal-length requests.
  - `bap capture replay encrypted sent` logs now include selected-account
    captured/live request kind, length, body length, body head/tail, and equality
    booleans.
  - `tools/analyze_selected_account.py` now parses and prints that provenance as
    compact response annotations such as `05/44(23>0f)`.
- Verification:
  - `go test ./internal/bap`
  - `python3 -m py_compile tools/analyze_selected_account.py`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`
- Scripted verdict:
  - Server log:
    `.d1/runlogs/server-tower-20260601-provenance.log`
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-provenance/`
  - Flow script:
    `tools/input_examples/select_titan_launch_tower.yml`
  - Extra observation screenshot:
    `.d1/runlogs/select-titan-launch-tower-after-launch-75s.png`
- User-visible result:
  - The YAML flow completed with `status: ok`; no manual cursor/input driving was
    used for the verdict.
  - It selected Titan, opened Director, selected Tower, clicked Launch, and
    captured the scripted 5s/25s/45s post-launch screenshots.
  - The 45s and extra 75s screenshots were still a plain black loading screen,
    with no Tower scene and no visible error text at the captured instants.
- Packet boundary:
  - The activity selected-account connection stayed alive until the local run was
    stopped, rather than closing immediately after launch.
  - The live selected-account sequence started as:
    `03 11 25 15 25 0f 0f ...`
    and did not follow the hardware Tower connection's early
    `03 11 25 16 15 0f 0f 25 15 30 ...` branch.
  - Around the middle of the run, live `0x25` and `0x15` requests still consumed
    same-kind captured response bursts. Later, repeated live `0x0f` polls
    consumed remaining captured `0x0f` rows.
  - Once that segment ran low, the provenance logs showed incompatible fallback
    consumption: live `0x0f` polls received response bursts captured after
    selected-account kind `0x23`, e.g. analyzer annotations `05/44(23>0f)`,
    `05/98(23>0f)`, and `05/40(23>0f)`.
- Interpretation:
  - This run directly answers the input-script concern: the reproducible Tower
    verdict is now YAML-driven, and the script completed.
  - The failure is not the old immediate post-launch input/timing issue and not a
    missing keepalive response. The server can keep both BAP sides alive while
    the client remains black-screened.
  - The concrete blocker is selected-account branch semantics. Replay is still
    substituting captured rows from a hardware branch containing `0x23` requests
    into a local no-peer branch that is polling with `0x0f`; that keeps the
    socket moving but does not produce the no-peer state transition that renders
    Tower.

## 2026-06-01 Addendum: Repeated-`0x2f` Guard And Input Clarification

- Driver clarification:
  - The latest Tower verdict used the deterministic YAML flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-repeated2f`.
  - The flow summary was `status: ok`; it selected Titan, opened Director,
    selected Tower, clicked Launch, confirmed Launch, and captured the 5s/25s/45s
    post-launch screenshots. Input automation is not the blocker for this run.
- Code/replay change:
  - Added a guard for repeated live selected-account kind `0x2f` after an
    earlier promoted `0x2f`. If no future captured `0x2f` burst exists and the
    active terminal policy allows minimal poll statuses, the second `0x2f` gets
    a synthetic minimal kind-`0x05` status instead of wrapping backward to stale
    captured rows.
  - Verification passed for the focused selected-account tests and
    `go test ./internal/bap`; the current server binary rebuilt at
    `.d1/bin/d1-server-current`.
- User-visible result:
  - The game reached black Tower loading. The user observed repeated
    "Contacting Destiny Servers" messages for roughly 15 seconds, then a final
    `weasel` error.
- Packet boundary:
  - The old immediate repeated-`0x2f` deferral did not trigger in this run
    because the activity replay still found a future captured `0x2f` burst.
  - After the captured `0x2f` and post-`0x2f` rows were consumed, activity
    selected-account degraded into repeated live `0x0f`/`0x25`/`0x2f` polling
    answered mostly by tiny kind-`0x05` statuses.
  - Main BAP also continued answering later `0x02be` polls with the remembered
    short status `00c802be1800000c00`.
- Interpretation:
  - Keep using the YAML input flow for all Tower verdicts. Manual input should
    only be used for calibration or recovery and must be called out explicitly.
  - The current blocker remains semantic activity/no-peer selected-account
    completion. The server can keep the client alive at a black loading screen,
    but it is not generating the state transition that makes the client leave
    the repeated polling branch and render Tower.

## 2026-06-01 Addendum: `0x25`/`0x23` Alignment And Connection-2 Control

- Driver policy:
  - Both verdict runs in this addendum used the deterministic YAML flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir <dir>`.
  - No manual controller/cursor input was used for the verdicts.
- Replay change:
  - Allowed a live selected-account kind `0x25` request to consume a captured
    kind `0x23` burst after either a promoted `0x30` or a promoted `0x2f`.
  - This targets the local no-peer branch where the client keeps sending large
    periodic `0x25` requests while the May 29 hardware Tower branch has later
    `0x23` request boundaries.
  - Added focused coverage:
    `TestCaptureReplaySelectedAccount25CanConsumeCaptured23After2F`.
- Verification:
  - Focused selected-account tests passed.
  - `go test ./internal/bap ./cmd/d1-server -count=1` passed.
  - `uv run python -m py_compile tools/rpcs3ctl.py tools/analyze_selected_account.py` passed.
  - Rebuilt `.d1/bin/d1-server-current`.
- Connection-1 scripted run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-25to23-after2f.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-25to23-after2f/`.
  - Result: flow `status: ok`; post-launch 5s/25s/45s screenshots stayed black.
  - Activity selected-account still diverged after the shared
    `03 11 25` prefix. The live branch mostly cycled through
    `0x15`/`0x25`/`0x0f`, while the closest hardware branches contain
    `0x16`, `0x30`, `0x24`, `0x06`, `0x12`, and `0x23` boundaries.
  - The new `0x25 -> captured 0x23` rule did not solve the load because the
    stream had already consumed incompatible captured rows before reaching the
    intended late `0x23` boundary.
- Connection-2 scripted control:
  - Retested with the same no-peer flags but
    `-bap-replay-activity-connection 2`.
  - Server log:
    `.d1/runlogs/server-tower-20260601-conn2-25to23-after2f.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-conn2-25to23-after2f/`.
  - Result: flow `status: ok`; post-launch 5s/25s/45s screenshots again stayed
    black.
  - Analyzer summary for activity selected-account:
    live `03 11 25 15 25 0f...2f 0f 0f`;
    closest capture connection 2
    `03 11 25 16 0f 15 0f 25 15 30...23 23 15 23...0e 15 23`.
  - Connection 2 therefore did not improve the branch mismatch. It still starts
    with the same exact prefix length of three selected-account requests and
    then substitutes captured rows across incompatible request kinds, including
    live `0x25` consuming captured `0x15` bursts.
- Interpretation:
  - The input automation is working and should remain the canonical way to
    produce Tower verdicts. The complaint about manual driving is valid as a
    process issue; verdict runs should reference their flow output directory.
  - The blocker is not Tower click timing. The blocker is that the local no-peer
    activity selected-account branch does not naturally emit the hardware
    branch's `0x30`/`0x23` state progression, and the current replay matcher is
    papering over that by draining captured responses across different request
    kinds.
  - Next useful work should tighten or replace selected-account replay with
    generated no-peer state responses. Continuing to add broader cross-kind
    replay substitutions is unlikely to make Tower render and makes the traces
    harder to reason about.

## 2026-06-01 Addendum: Strict `0x25`/`0x23` Gate And Scripted Conn3 Rerun

- Process correction:
  - The first strict run was interrupted while checking artifacts. That run had
    actually reached the Tower-map screen in the YAML flow, so it should not be
    treated as a protocol verdict.
  - The clean rerun used only the deterministic input flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-no25to23-conn3-rerun`.
  - The flow summary was `status: ok`; it selected Titan, opened Director,
    selected Tower, clicked Launch, confirmed Launch, and captured the
    post-launch screenshots. Manual cursor/controller driving was not used for
    this verdict.
- Replay/code change:
  - Moved the live selected-account `0x25 -> captured 0x23` fallback behind the
    explicit diagnostic flag
    `-bap-replay-selected-account-allow-25-to-23`.
  - The flag defaults to false, and replay logs now include
    `selected_account_allow_25_to_23`.
  - This keeps the Tower baseline from silently consuming captured `0x23`
    branch rows for a local no-peer `0x25` request.
- Verification:
  - `uv run python -m py_compile tools/analyze_selected_account.py tools/rpcs3ctl.py`
    passed.
  - `go test ./internal/bap -run 'SelectedAccount|CaptureReplaySessionOptions' -count=1`
    passed with the local `.d1` Go cache/temp settings.
  - `go test ./internal/bap ./cmd/d1-server -count=1` passed with the local
    `.d1` Go cache/temp settings.
  - Rebuilt `.d1/bin/d1-server-current`.
- Artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-no25to23-conn3-rerun.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-no25to23-conn3-rerun/`.
  - Analyzer output:
    `.d1/runlogs/analyze-selected-no25to23-conn3-rerun.txt`.
  - Post-launch screenshots:
    `.d1/runlogs/select-titan-launch-tower-after-launch-5s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-25s.png`, and
    `.d1/runlogs/select-titan-launch-tower-after-launch-45s.png`.
- User-visible result:
  - The scripted flow reached black Tower loading. The user observed black
    screen plus "Contacting Destiny Servers" messages for about 15 seconds,
    then a final `weasel`.
  - The saved 45s screenshot and an additional plus-20s screenshot were black.
- Packet boundary:
  - Activity replay loaded with
    `selected_account_allow_25_to_23=false` and activity connection `3`.
  - The live selected-account sequence was:
    `03 11 25 0c 0d 0d 0d 0d 25 15 0f 0f 0f 0f 0f 25 13 15 0f 0f 15 0f 0f 15 0f...2f...0f...`.
  - The analyzer's closest hardware paths still only share an exact selected-
    account prefix of three requests. The closest May 29 branches continue into
    `0x16`/`0x15`/`0x30`/`0x23`-heavy traffic, while the local no-peer branch
    inserts `0x0c`/`0x0d` probes and then falls into long `0x0f` polling.
  - The live `0x2f` at selected-account context `44` was deferred because no
    exact captured `0x2f` burst remained for the strict position. The stream
    then continued on repeated live `0x0f` polls answered by synthetic minimal
    kind-`0x05` statuses until disconnect.
- Interpretation:
  - This directly addresses the input-script concern: the clean verdict was
    YAML-driven and reproducible, and input timing was not the failure mode.
  - Disabling `0x25 -> 0x23` by default gives a cleaner trace but does not load
    Tower. It removes fake cross-kind progress and exposes the real boundary:
    the local no-peer selected-account branch diverges almost immediately after
    `03 11 25` and never receives or generates the state transition that makes
    the client enter the captured `0x30`/`0x23` progression.
  - Next work should be selected-account RE/generation for the no-peer branch.
    More broad replay substitutions are likely to obscure the blocker rather
    than fix it.

## 2026-06-01 Addendum: Strict Post-`0x2f` Poll Gate And YAML Correction

- Input/process correction:
  - A strict replay attempt with only one Cross after highlighting the Titan
    stalled at character select even though the Titan was highlighted and the
    `X Log In` prompt was visible. Treat that as an input-flow flake, not a
    protocol verdict.
  - Updated `tools/input_examples/select_titan_launch_tower.yml` to press Cross
    a second time after a 1s wait on character select.
  - The valid rerun used only the deterministic YAML flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-tower-20260601-no-post2f-cross-conn1-8443`.
  - Flow summary was `status: ok`; it passed title, character select, Director,
    Set Destination, Tower selection, Launch, and the 5s/25s/45s post-launch
    screenshot checkpoints. No manual input was used for the verdict.
- Replay/code change:
  - Moved post-`0x2f` selected-account live `0x0f` draining of captured
    `0x15`/`0x2d` continuation rows behind the explicit diagnostic flag
    `-bap-replay-selected-account-allow-post-2f-poll-continuation`.
  - The flag defaults to false. Activity replay logs now include
    `selected_account_allow_post_2f_poll_continuation=false` for the default
    Tower baseline.
  - The previous broader live `0x25 -> captured 0x15`/`0x23` style progress is
    intentionally not part of the strict baseline.
- Verification:
  - `uv run python -m py_compile tools/analyze_selected_account.py tools/rpcs3ctl.py`
    passed.
  - Focused selected-account tests for post-`0x2f` poll behavior passed with the
    local `.d1` Go cache/temp settings.
  - `go test ./internal/bap ./cmd/d1-server -count=1` passed with the local
    `.d1` Go cache/temp settings.
  - Rebuilt `.d1/bin/d1-server-current`.
- Artifacts:
  - Server log:
    `.d1/runlogs/server-tower-20260601-no-post2f-cross-conn1-8443.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-no-post2f-cross-conn1-8443/`.
  - Analyzer output:
    `.d1/runlogs/analyze-selected-no-post2f-cross-conn1-8443.txt`.
  - Current observation screenshot:
    `.d1/runlogs/flow-tower-20260601-no-post2f-cross-current.png`.
- User-visible result:
  - The game reached the black Tower loading state. The user observed repeated
    "Contacting Destiny Servers" messages for roughly 15 seconds and then a
    final `weasel`.
  - The captured current screenshot was a plain black RPCS3 window.
- Packet boundary:
  - Activity connection used May 29 Tower activity connection `1` with
    `-bap-replay-peer-udp-endpoint none`,
    `-bap-replay-selected-account-terminal minimal`, and
    `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`.
  - Activity replay loaded with
    `selected_account_allow_25_to_23=false` and
    `selected_account_allow_post_2f_poll_continuation=false`.
  - Live activity selected-account kinds were:
    `03 11 25 0c 0d 0d 0d 15 25 0f 0f 0f 0f 0f 25 13 15 25 0d 0f 25 0f 15 0f 0f 15 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 25`.
  - Analyzer comparison still found only a tiny common prefix with hardware
    Tower branches: exact prefix `3` against May 29 connection `2`, exact
    prefix `3` against connection `1`, and exact prefix `2` against connection
    `3` despite its lower edit-distance score. Hardware then continues into
    `0x16`/`0x15`/`0x30`/`0x23`-heavy state traffic, while the local no-peer
    branch inserts `0x0c`/`0x0d` probes and repeated `0x0f` polling.
- Interpretation:
  - The Tower verdict is now driven by the YAML input script. The reason the
    previous observation looked manual/timing-sensitive is that the old one-
    Cross character-select flow could leave the game at character select; the
    flow has been corrected.
  - The black/contacting/`weasel` result is a server-state problem, not an
    input automation problem. The strict replay baseline removes more fake
    cross-kind progress and exposes the same blocker: the local no-peer
    selected-account branch does not generate the state transition that makes
    Tower render.

## 2026-06-01 Addendum: Scripted Baseline Rerun After Input-Driver Check

- Input correction:
  - Increased the character-select `wait_image` timeout in
    `tools/input_examples/select_titan_launch_tower.yml` from 180s to 300s.
    The valid rerun reached character select after 86.674s; the earlier
    `probe-defer` attempt timed out while still on a black spinner and is not a
    Tower verdict.
- Valid scripted rerun:
  - Server log:
    `.d1/runlogs/server-tower-20260601-scripted-baseline-rerun-8443.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-scripted-baseline-rerun-8443/`.
  - Analyzer output:
    `.d1/runlogs/analyze-selected-scripted-baseline-rerun-8443.txt`.
  - Current screenshot:
    `.d1/runlogs/scripted-baseline-rerun-current-after-flow.png`.
  - Flow summary was `status: ok`; no manual input was used. The flow reached
    title, character select, Director, destination map, Tower Launch, and the
    5s/25s/45s post-launch screenshot checkpoints.
- Result:
  - The 45s and post-flow screenshots remained black. Tower did not render.
  - The user-visible result remained black loading/contacting-server behavior
    followed by `weasel`.
- Packet boundary:
  - Main BAP advertised the rewritten activity endpoint and rewrote peer UDP
    endpoint pushes to `none` as expected.
  - Activity BAP connected and stayed alive into the selected-account loop.
  - Live selected-account kinds were:
    `03 11 25 0c 0d 0d 0d 15 25 15 0f 0f 0f 0f 0f 25 13 15 25 0d 0f 25 0f 15 0f 0f 15 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 25 0f 0f 0f 0f 0f 0f 0f 2f 0f 0f 0f 0f 0f 0f 0f 25 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 25 0f 0f 0f`.
  - Analyzer best match was still weak: May 29 connection 1 with exact prefix
    `3` and edit-distance score `38`. Hardware then proceeds into
    `0x16`/`0x15`/`0x30`/`0x23`-heavy state traffic, while the local no-peer
    branch inserts `0x0c`/`0x0d` probes and collapses into repeated `0x0f`
    polling with periodic `0x25`.
- Interpretation:
  - Input automation is not the current blocker. The deterministic YAML flow is
    able to select Titan, open destinations, choose Tower, and launch.
  - The active blocker remains semantic selected-account/no-peer activity
    state generation. Broad replay grafting keeps the sockets alive longer but
    still does not produce the client state transition needed for Tower render.

## 2026-06-01 Addendum: Selected-Account `0x16` Direction And Probe-Defer Control

- Direction check:
  - The Tower-branch selected-account `0x16` discussed in analyzer sequences is
    a client `0x08` request kind, not a server-initiated `0x09` response kind.
  - In May 29 Tower activity connection 1 and 2, the early sequence is
    `03 11 25 16 ...`, and the `0x16` request has no immediate server response
    burst.
  - This is separate from top-level BAP packet ID `0x16`, which is the normal
    server reply ID for top-level BAP `0x15`.
- Clean probe-defer run:
  - Server log:
    `.d1/runlogs/server-tower-20260601-probe-defer-clean-8443.log`.
  - Flow output:
    `.d1/runlogs/flow-tower-20260601-probe-defer-clean-8443/`.
  - Analyzer output:
    `.d1/runlogs/analyze-selected-probe-defer-clean-8443.txt`.
  - Current screenshot:
    `.d1/runlogs/probe-defer-clean-current-after-flow.png`.
  - The deterministic YAML flow completed with `status: ok` and reached Tower
    Launch plus the 5s/25s/45s post-launch screenshots.
- Result:
  - Deferring `0x0c`/`0x0d` selected-account probe responses did not make the
    client emit the hardware `0x16` request. The local activity sequence was:
    `03 11 25 0c 0d 0d 0d 15 25 15 0f 0f 0f 0f 0f 25 13 15 25 0d 25 0f 0f 15 0f 0f 15 0f 0f 0f 0f 0f 0f 0f 0f 25 0f 0f 0f 0f`.
  - The current screenshot remained a plain black loading screen.
- Interpretation:
  - Timed injection of selected-account `0x16` is not supported by capture
    evidence: the client is expected to generate that request after earlier
    state, and the server should not send it as an unsolicited `0x09` row.
  - The first local divergence still happens immediately after the early
    `0x25` response. Because that same `0x25` response shape is replayed in
    both hardware and local runs, the likely missing input is earlier/session
    state affected by the no-peer endpoint rewrite, not the minimal probe
    statuses themselves.
  - Next useful work is to compare the exact state/endpoint fields that precede
    the hardware `0x16` request against the local no-peer `0x0c`/`0x0d` probe
    bodies, then synthesize a no-peer-compatible selected-account state row
    rather than force a client request kind from the server.

## 2026-06-01 Addendum: Packet Diff Tooling Masking Risks

- Reviewed `tools/analyze_selected_account.py` and `tools/diff_bap_capture.py`
  after asking where trace diffing could hide a real divergence.
- Fixed selected-account request/response parsing in
  `tools/analyze_selected_account.py`:
  - The old parser treated every byte after offset 17 as body bytes.
  - In practice selected-account rows have a declared body length followed by a
    four-byte trailer. Many rows were therefore shown as `body_len =
    declared_len + 4`, hiding selector/trailer drift.
  - The analyzer now prints declared body length, body hash/head/tail, trailer
    length, and trailer bytes separately.
- Added `--events` to `tools/analyze_selected_account.py`:
  - The normal view still groups server `0x09` rows under the most recent
    client `0x08` request for convenience.
  - The new event view prints chronological `0x08`/`0x09` rows without
    inferring request/response ownership, so delayed bursts or unsolicited rows
    are visible.
- Fixed default capture compare behavior in `tools/diff_bap_capture.py`:
  - The old `HEARTBEAT_IDS` set included selected-account `0x08`/`0x09`, so
    `compare` omitted the current Tower branch-controlling traffic unless
    `--include-heartbeats` was manually passed.
  - `compare` now excludes only `0xfa`/`0xfb` keepalives by default and includes
    selected-account rows unless `--exclude-selected-account` is passed.
  - Strict signatures now include payload hashes/heads for non-`0x7b`/`0x0a`
    packets such as `0x2a`, `0x2b`, and `0xab`; previously same-id/same-length
    packets could compare equal even when their bodies differed.
  - Count diffs now include selected-account request/response kind counters.
- Verification/artifacts:
  - `uv run python -m py_compile tools/analyze_selected_account.py tools/diff_bap_capture.py`
    passed.
  - Updated selected-account compare:
    `.d1/runlogs/analyze-selected-probe-defer-clean-8443.v2.txt`.
  - Chronological selected-account event view:
    `.d1/runlogs/analyze-selected-probe-defer-clean-8443.events.txt`.
- Immediate observation from the v2 analyzer:
  - The clean probe-defer run still has kind and shape prefix `3` against May
    29 Tower activity connections 1 and 2, then diverges into local
    `0x0c`/`0x0d` probe rows instead of hardware client request `0x16`.
  - The new body/trailer split makes it clearer that many low-level selectors
    live in the four-byte trailer, not the declared body.

## 2026-06-01 Addendum: Physical PS3 Porpoise and Activity-State Endpoint Leak

- Ran the custom local-server path on physical PS3 using the new capture helper.
  The run landed in `captures/ps3/traffic/20260601-194301`.
- User-visible result:
  - Real hardware showed full director/menu graphics, including the background
    and ship animation, before failing with Porpoise.
  - This differs from the local RPCS3 black-background/hang behavior and makes
    the black rendering path look emulator-specific rather than a definitive
    server-state signal.
- Network evidence:
  - The server log showed `peer_udp_endpoint_rewritten=true` for the launch
    subtype-1 `0x2b`, so the no-peer rewrite did apply at that boundary.
  - The replayed `0x12d` activity-state payloads still contained captured bytes
    `03 ed f6 cd`, which is `3.237.246.205`.
  - The pcap showed the PS3 sending repeated UDP traffic to
    `3.237.246.205:3074` with no inbound replies.
  - The final client `0xab` report contained repeated `NO CONNECTION` text.
- Interpretation:
  - The current Tower blocker is not just `0x2b` peer-record shape. At least
    one world/peer endpoint is also carried in direct `0x12d` activity-state
    pushes, so no-peer mode must neutralize those fields too.
- Code change:
  - Extended `rewriteCaptureReplayPeerUDPEndpoint` to handle captured 116-byte
    `0x12d` activity-state payloads.
  - Concrete `-bap-replay-peer-udp-endpoint ip:port` rewrites the two
    endpoint-looking socket fields plus the tail IP.
  - `none`/`empty`/`zero` clears those fields so captured external UDP
    endpoints do not leak into local-server runs.
  - Added the same rewrite to the forced replay send path and logged
    `peer_udp_endpoint_rewritten` there.
- Verification:
  - `go test ./internal/bap`
  - `go test ./...`
- Next hardware check:
  - Re-run the physical PS3 custom-server capture.
  - Confirm `peer_udp_endpoint_rewritten=true` on replayed `0x12d`
    activity-state frames.
  - Confirm the pcap no longer contains PS3 UDP to `3.237.246.205:3074`.

## 2026-06-01 Addendum: Physical PS3 No-World Follow-Up

- Follow-up custom local-server run landed in
  `captures/ps3/traffic/20260601-195619`.
- Server command:
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-endpoint 192.168.1.196:30001`
  - `-bap-replay-activity-capture tower-launch-20260529`
  - `-bap-replay-activity-connection 1`
  - `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`
- Endpoint rewrite result:
  - Main BAP replayed three direct `0x12d` activity-state frames with
    `peer_udp_endpoint_rewritten=true`.
  - Their payload tails changed from captured `03edf6cd` to `00000000`.
  - `tools/probe_udp_capture.py` showed no UDP conversation with
    `3.237.246.205:3074`.
- Pcap result:
  - 73 UDP packets total.
  - Only local DNS, multicast, and local Demonware/NAT keepalive traffic
    remained.
  - Non-DNS/non-multicast UDP was limited to:
    - `192.168.1.195:3074 <-> 192.168.1.196:3074`
    - `192.168.1.195:3074 <-> 192.168.1.196:3075`
  - There was no client attempt to start a world/bdDTLS UDP stream after the
    zeroed activity-state endpoint.
- Visible/user result:
  - Real PS3 still failed with Porpoise at the same visual spot.
- Main BAP status reports:
  - Client sent `0xab` status reports containing `NO CONNECTION`.
  - The later report referenced `192.168.1.196:7501`, not the old AWS
    endpoint, which supports that this is now a no-usable-connection state
    rather than a stale endpoint leak.
- Activity BAP result:
  - Activity connection selected port `30001` and replay connection index `1`.
  - The selected-account stream reached the hardware-like early branch:
    `03 11 25 0d 0d 16 15 25 0f...`.
  - This differs from the older RPCS3 no-peer runs that failed to emit kind
    `0x16`, so the missing-`0x16` divergence is not the physical PS3 blocker.
- Interpretation:
  - The `0x12d` endpoint rewrite fix worked.
  - `none` mode suppresses the stale worldserver endpoint but does not cause
    the client to become or find a world host.
  - The remaining Tower blocker is stateful world/activity session setup after
    endpoint selection. Either the server must provide a valid world endpoint
    and implement enough UDP/bdDTLS/world traffic, or the replay/state layer
    must synthesize a no-world/no-peer activity state that the retail client
    accepts without a live world connection.

### 2026-06-01 addendum: split player peers from activity/world endpoint

- Clarified endpoint ownership:
  - Captured `0x2b` peer records represent player/NAT-punched P2P endpoints,
    not the observed AWS world endpoint.
  - The AWS-like endpoint `3.237.246.205:3074` appears in replayed `0x12d`
    activity-state payloads.
- Updated the server and PS3 custom-server capture helper so the policies are
  independent:
  - `-bap-replay-peer-udp-endpoint none` suppresses only `0x2b` player peer
    records.
  - `-bap-replay-activity-state-udp-endpoint <listen-ip>:3074` rewrites the
    `0x12d` activity/world endpoint to the Mac.
- Verified the dry-run command for `listen-ip=192.168.1.196` now launches
  `.d1/bin/d1-server-current` with both flags in that hybrid configuration and
  includes `192.168.1.196:3074` in the local UDP listeners.

### 2026-06-01 addendum: world UDP reaches local listener

- Hardware run landed in `captures/ps3/traffic/20260601-201147`.
- Server command used the intended hybrid endpoint mode:
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-state-udp-endpoint 192.168.1.196:3074`
- Result:
  - The pcap contains 45 packets from `192.168.1.195:1001` to
    `192.168.1.196:3074`, all 78 bytes, with no replies.
  - These log as `stun packet ignored` only because the current local listener
    on `3074` is the STUN/NAT stub.
  - The 78-byte payloads are not STUN and are distinct from the low-entropy
    Demonware NAT traversal keepalives from `192.168.1.195:3074`.
- Strong correlation:
  - The first rewritten `0x12d` activity-state frame has payload tail
    `... c0 a8 01 c4 50 ca aa 8d`, and the first UDP payload starts with
    `50 ca aa 8d`.
  - A later rewritten `0x12d` has payload tail
    `... c0 a8 01 c4 be f7 de d7`, and the repeated UDP payloads start with
    `be f7 de d7` followed by an incrementing byte.
- Interpretation:
  - Rewriting the `0x12d` activity/world endpoint successfully redirected the
    client to the Mac.
  - `0x12d` appears to carry both the world UDP IP and per-flow token/cookie
    material used by the client's first UDP packets.
  - Next work should use a dedicated world UDP listener/parser instead of
    routing this port through the STUN stub, then compare against retail Tower
    captures to identify the required server response.

### 2026-06-01 addendum: world UDP listener and peer bdDTLS probe mode

- Added `-world-udp` to `cmd/d1-server`.
  - The listener uses the existing UDP/Demonware handler but labels the socket
    as `world/udp`.
  - Tokenized 78-byte `0x12d` activity/world packets are now logged as
    `world activity udp packet` with token, counter byte, payload hash, head,
    tail, and full hex.
  - Known Demonware NAT traversal and bdDTLS packets still fall back to the
    existing handler on the same socket.
- Updated `tools/ps3_custom_server_capture.py`:
  - The local `0x12d` world UDP port is removed from generic `-stun`.
  - The server command now passes `-world-udp <listen-ip>:3074`.
  - Added `--peer-bddtls-probe`, which rewrites `0x2b` player peer endpoints
    to the local `0x12d` world UDP endpoint instead of using the default
    `0x2b none` policy.
- Intended next hardware run:
  - Default mode remains useful for no-peer Tower replay and world-token
    logging.
  - `--peer-bddtls-probe` is the focused key-exchange diagnostic. It should make
    the real PS3 send the known Demonware `0x0d`/`0x28`/`0x01`/`0x03` peer
    handshake to the Mac. Watch for `demonware bddtls init ack`,
    `demonware bddtls cookie ack`, `demonware bddtls key candidates derived`,
    and possibly `demonware bddtls data decrypted`.
- Verification:
  - `go test ./internal/stun ./cmd/d1-server`
  - `python3 -m py_compile tools/ps3_custom_server_capture.py`
  - Dry-run command for `--peer-bddtls-probe` showed `-stun
    192.168.1.196:3478,192.168.1.196:3075`, `-world-udp
    192.168.1.196:3074`, and `-bap-replay-peer-udp-endpoint
    192.168.1.196:3074`.
  - Rebuilt `.d1/bin/d1-server-current`.

### 2026-06-01 addendum: remove 0x2b probe conflation

- Corrected the diagnostic direction:
  - The AWS-like world endpoint is observed in `0x12d` activity-state payloads,
    not in captured `0x2b` peer records.
  - Captured `0x2b` records should stay suppressed with
    `-bap-replay-peer-udp-endpoint none` for the current Tower/world work.
- Removed `--peer-bddtls-probe` from `tools/ps3_custom_server_capture.py` so the
  helper no longer provides a shortcut that rewrites `0x2b` to the local world
  endpoint.
- Kept `-world-udp <listen-ip>:3074` and
  `-bap-replay-activity-state-udp-endpoint <listen-ip>:3074`; those are the
  relevant knobs for capturing the `0x12d` tokenized world UDP traffic.

### 2026-06-01 addendum: world UDP listener capture

- Hardware run landed in `captures/ps3/traffic/20260601-202630`.
- Server command used the corrected split:
  - `-stun 192.168.1.196:3478,192.168.1.196:3075`
  - `-world-udp 192.168.1.196:3074`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-state-udp-endpoint 192.168.1.196:3074`
- Listener setup:
  - Log shows `scheme=world/udp addr=192.168.1.196:3074`.
  - No `unsupported message type 0xbef7`/STUN misclassification appeared.
- BAP activity-state rewrite:
  - Three replayed `0x12d` activity-state frames had
    `peer_udp_endpoint_rewritten=true`.
  - Context 46 tail ended in local IP plus token `50caaa8d`.
  - Context 68 tail ended in local IP plus token `fc6c8d16`.
  - Context 79 tail ended in local IP plus token `bef7ded7`.
- Pcap result from `tools/probe_udp_capture.py`:
  - 42 UDP packets total.
  - `192.168.1.195:1001 <-> 192.168.1.196:3074`: 30 packets, all PS3-to-Mac,
    2340 bytes, first `20:28:41.022`, last `20:28:55.536`.
  - `192.168.1.195:3074 <-> 192.168.1.196:3074`: 10 low-entropy Demonware NAT
    traversal keepalives, all PS3-to-Mac.
  - Local DNS had only one query, for `www2.signon.gravityshavings.net`.
- World UDP shape:
  - The first 78-byte world packet starts with `50caaa8d` and follows the
    context-46 `0x12d` token.
  - The repeated 78-byte stream starts with `bef7ded7`, then an incrementing
    byte from `0x45` upward at roughly 500 ms cadence.
  - The repeated packets have stable bytes after the counter:
    `a706413f59cdf0`.
  - No packet for token `fc6c8d16` was observed.
- Disconnect:
  - The activity BAP client disconnected at `20:28:46.093`, about five seconds
    after the repeated `bef7ded7` stream began.
  - UDP packets continued after the BAP disconnect through at least
    `20:28:55.536`, so the client keeps sending the world-token flow briefly
    even after closing BAP.
- Interpretation:
  - The corrected `0x2b none` plus `0x12d` local world rewrite is working.
  - This is not a `0x2b`/player-peer problem in this run.
  - The current blocker is that the local world UDP listener only logs the
    tokenized activity packets; it does not generate the expected response or
    derive/decrypt any world-session traffic yet.

### 2026-06-01 addendum: solo Tower replay profile

- Re-examined retail capture `captures/ps3/traffic/20260601-195044` around the
  second Tower load at roughly `19:54`.
- Key differential:
  - The first Tower attempt in the capture advertises a peer and opens external
    UDP.
  - The later Tower attempt has endpoint-free subtype-1 `0x2b` statuses, no
    `0x12d` activity-state endpoint, no external UDP, an all-zero main BAP
    `0x10` handoff request, and a fresh activity BAP connection that starts
    with `0x06/0x07`.
- Added derived replay
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`.
  It keeps main connection events through frame order `233`, drops the first
  peerful Tower/activity branch, resumes main connection at frame order `2207`,
  and keeps the original second activity connection.
- Added aliases:
  - `tower-solo-20260601` for the derived no-external-UDP Tower branch.
  - `tower-solo-raw-20260601` for the unfiltered retail capture.
- Updated `tools/ps3_custom_server_capture.py` defaults to use
  `tower-solo-20260601` for both main and activity replay, with activity
  connection `1`. Keep `-bap-replay-peer-udp-endpoint none`.
- Interpretation:
  - Current Tower work should replay the concrete retail zero-token branch
    instead of trying to mutate the older May 29 peerful branch into solo/world
    mode.

### 2026-06-01 addendum: custom-server solo branch died before activity BAP setup

- Hardware custom-server run landed in `captures/ps3/traffic/20260601-205520`.
- The helper command used the intended new replay inputs:
  - `-bap-replay-capture tower-solo-20260601`
  - `-bap-replay-activity-capture tower-solo-20260601`
  - `-bap-replay-activity-connection 1`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-state-udp-endpoint 192.168.1.196:3074`
  - `-world-udp 192.168.1.196:3074`
- Pcap result:
  - The PS3 opened the rewritten local activity TCP endpoint
    `192.168.1.196:30001` at `20:57:11.370`.
  - It sent no TCP payload on that socket and closed it at `20:57:11.402`.
  - No external/world UDP packets were observed in this run; UDP was limited to
    local 29-byte Demonware/NAT keepalives plus DNS.
- Main BAP ordering in the failed run:
  - At `20:57:11.269`, the client sent the all-zero `0x10` endpoint request.
  - The server replied `0x11` with the local activity endpoint and immediately
    sent four main-connection `0x7b` record-list frames.
  - After the activity socket closed, the client sent a main `0xab` status
    report containing `NO CONNECTION` and the local endpoint address.
- Retail solo-branch comparison from
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`:
  - Main BAP `0x10 -> 0x11` occurs around `19:54:01.556`.
  - The activity connection then performs `0x1e/0x1f`, `0x19/0x1a`, and
    `0x06/0x07`.
  - The nearby main-connection `0x7b` tail is delayed until after the activity
    connection has started, around `19:54:04.219`.
- Interpretation:
  - This failure is not the stale AWS/world-UDP issue; the client reached our
    local activity TCP endpoint.
  - The likely blocker is cross-connection replay ordering. The local server
    sent the post-handoff main `0x7b` tail too early, before activity BAP setup.
  - Updated `tools/ps3_custom_server_capture.py` to pass
    `-bap-replay-suppress-launch-skipped-promotion` by default. This reuses the
    existing replay behavior that defers the post-`0x11` `0x7b`/`0x12d` tail
    until the later launch poll/status boundary.

### 2026-06-01 addendum: activity BAP starts, but deferred main tail is too late

- Hardware custom-server run landed in `captures/ps3/traffic/20260601-210340`.
- Server command included:
  - `-bap-replay-capture tower-solo-20260601`
  - `-bap-replay-activity-capture tower-solo-20260601`
  - `-bap-replay-activity-connection 1`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-suppress-launch-skipped-promotion`
- Result:
  - The PS3 got past the previous failure. Activity TCP `192.168.1.196:30001`
    opened and carried clear BAP preface/login, encrypted `0x06/0x07`, and a
    large selected-account `0x08/0x09` stream.
  - The pcap had no world UDP beyond local 29-byte Demonware/NAT keepalives.
  - The failure became main BAP `0xab` with `NO CONNECTION`, followed by
    porpoise. This matches the user's visual report that the first ship
    animation finished before the disconnect.
- Retail comparison:
  - In `captures/ps3/traffic/20260601-195044`, the solo branch sends main
    `0x10 -> 0x11`, then activity preface/login, `0x06/0x07`, and early
    selected-account setup.
  - Retail then sends main `0x7b` contexts `32` through `35` during that
    activity setup window.
  - Retail keeps context `36` paired with the later main `0x02be`/`0x0b`
    response.
- Local divergence:
  - The previous fix held contexts `32` through `35`, but released them only
    when the later main `0x02be` arrived.
  - That made the local server send contexts `32` through `36` together roughly
    nine seconds after `0x11`, instead of sending `32` through `35` early and
    preserving `36` for the `0x02be` response.
- Change:
  - Added `-bap-replay-endpoint-launch-tail-delay`.
  - When non-zero, the main replay takes the deferred post-`0x11` launch tail
    and sends it by timer as server-initiated encrypted frames.
  - Updated `tools/ps3_custom_server_capture.py` to pass
    `-bap-replay-endpoint-launch-tail-delay 2500ms` by default.
  - Rebuilt `.d1/bin/d1-server-current`.
- Verification:
  - Added a regression test that the timer can take the deferred launch tail
    before a later `0x02be`, leaving that `0x02be` with only its own `0x0b`.
  - `python3 -m py_compile tools/ps3_custom_server_capture.py`
  - `go test ./internal/bap`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`

### 2026-06-01 addendum: fixed endpoint-tail timer regressed hardware runs

- Hardware custom-server runs inspected:
  - `captures/ps3/traffic/20260601-211244`
  - `captures/ps3/traffic/20260601-211448`
- Both runs used the new default `-bap-replay-endpoint-launch-tail-delay 2500ms`.
- `20260601-211244` observations:
  - Main BAP `0x10` arrived at `21:14:29.746`; the server replied `0x11` and
    scheduled a 2.5s deferred endpoint launch tail.
  - The timer fired at `21:14:32.248` and sent only contexts `32` through `35`
    as intended.
  - The client sent a main `0xab` status report containing `NO CONNECTION` at
    `21:14:32.383`, about 135 ms after the timer release.
  - Activity TCP carried preface/login, `0x06/0x07`, and selected-account
    traffic, but the stream ended around context `11`, far short of the context
    `21` reached in `20260601-210340`.
  - UDP remained negative evidence: only local 29-byte Demonware/NAT keepalives
    plus DNS, with no world UDP handshake.
- `20260601-211448` repeated the same timer/failure shape:
  - Timer scheduled at `21:16:34.873`.
  - Contexts `32` through `35` sent at `21:16:37.376`.
  - Activity socket closed at `21:16:37.675`; main BAP later disconnected after
    the same `NO CONNECTION` status path.
- Interpretation:
  - The timer implementation works mechanically, but fixed-time release is too
    brittle to be the default baseline. Depending on run timing, it can fire
    before the activity selected-account stream reaches the retail-matching
    phase and produces an earlier `NO CONNECTION` collapse.
  - Keep `-bap-replay-endpoint-launch-tail-delay` available as an opt-in probe,
    but leave it disabled by default in `tools/ps3_custom_server_capture.py`.
  - The likely durable fix is event-driven cross-connection coordination:
    release main contexts `32` through `35` when activity BAP reaches a known
    selected-account progress marker, not a wall-clock delay after `0x11`.
- Change:
  - Changed `DEFAULT_ENDPOINT_LAUNCH_TAIL_DELAY` in
    `tools/ps3_custom_server_capture.py` from `2500ms` to `0`.
  - Updated `tools/README.md`, `notes/private-server.md`, and
    `notes/network-observations.md` so the timer is documented as opt-in only.

### 2026-06-01 addendum: event-driven cross-connection launch-tail ordering

- Implemented a shared BAP replay coordinator for the default no-peer Tower
  path.
- Code changes:
  - Added `internal/bap/replay_coordinator.go`.
  - `cmd/d1-server` now creates one `bap.ReplayCoordinator` and passes it to
    every BAP TCP listener, so the main `7501` and activity `30001` sockets can
    coordinate replay ordering.
  - Main BAP no longer needs a fixed timer to release the post-`0x11` launch
    tail. When the main connection sends `0x11`, it takes the deferred
    `ctx32`-`ctx35` frames and registers them with the coordinator.
  - Activity BAP releases that pending main tail when the early
    selected-account stream reaches the retail marker: a small response kind
    `0x0b` followed by response kind `0x02`. In the retail solo branch, this is
    the point immediately before the main tail appears and before the later
    selected-account `0x12`/client `0x30` phase.
  - If that marker never arrives, the coordinator falls back to releasing at
    the older main `0x02be`/launch-status poll boundary.
- Expected next-run log markers:
  - `bap capture replay coordinated endpoint launch tail registered`
  - `bap capture replay coordinated endpoint launch tail released`
    with `reason=activity-selected-account-marker`
  - replayed main frames with `send_reason=activity-selected-account-ordering`
- Verification:
  - `go test ./internal/bap`
  - `go test ./...`
  - `go build -o .d1/bin/d1-server-current ./cmd/d1-server`

### 2026-06-01 addendum: event-driven tail release still early-porpoises

- Hardware custom-server run inspected:
  - `captures/ps3/traffic/20260601-212932`
- Metadata confirmed the intended default command:
  - `.d1/bin/d1-server-current`
  - `-bap-replay-capture tower-solo-20260601`
  - `-bap-replay-activity-capture tower-solo-20260601`
  - `-bap-replay-activity-connection 1`
  - `-bap-replay-peer-udp-endpoint none`
  - `-bap-replay-activity-state-udp-endpoint 192.168.1.196:3074`
  - `-bap-replay-suppress-launch-skipped-promotion`
  - no fixed `-bap-replay-endpoint-launch-tail-delay`
- Main BAP observations:
  - Main connection `192.168.1.195:50386` sent `0x10` at `21:31:15.503`.
  - Server replied `0x11` at `21:31:15.504` and registered four deferred tail
    frames.
- Activity BAP observations:
  - Activity connection `192.168.1.195:50385` opened at `21:31:15.608`.
  - It progressed through clear preface/login, `0x06/0x07`, and
    selected-account traffic.
  - It emitted a selected-account `0x16` request at `21:31:16.805`; the server
    deferred it, matching the expected no-response shape.
  - The activity marker fired at `21:31:16.874` after the small kind-`0x0b`
    row and following kind-`0x02` row.
- Coordinator behavior:
  - Log marker `bap capture replay coordinated endpoint launch tail released`
    had `reason=activity-selected-account-marker`, `selected_account_context=12`.
  - The main connection immediately sent tail contexts `32` through `35` with
    `send_reason=activity-selected-account-ordering`.
- Failure:
  - Main BAP received client `0xab` context `32` at `21:31:17.006`, about
    `130ms` after the coordinated tail. The plaintext includes `NO CONNECTION`.
  - Activity BAP was still progressing briefly at the same time, including
    selected-account kind `0x30`, `0x25`, and `0x0e` requests.
  - The activity socket closed at `21:31:17.170`; main BAP disconnected at
    `21:31:22.009`.
- UDP check:
  - `tools/probe_udp_capture.py` reported only nine UDP packets: seven local
    29-byte Demonware/NAT keepalives from PS3 `3074` to Mac `3074`, plus DNS.
  - There was no world/activity UDP attempt in the failure window.
- Interpretation:
  - The cross-connection ordering fix works mechanically and no longer blocks
    the activity selected-account stream before `0x16`.
  - The remaining early porpoise is likely triggered by the content or state
    alignment of the main tail frames `ctx32`-`ctx35`, not by timer placement
    or missing UDP.
- Diagnostic change:
  - Added `-bap-replay-endpoint-launch-tail-frame-limit`.
  - Added `--endpoint-launch-tail-frame-limit` to
    `tools/ps3_custom_server_capture.py`.
  - `-1` sends all deferred tail frames, `0` drops them, positive values send
    only the first `N` frames. This supports hardware bisection of contexts
    `32`-`35`.

### 2026-06-01 addendum: tail-frame bisection isolated early trigger

- Hardware custom-server runs inspected:
  - `captures/ps3/traffic/20260601-213956`
  - `captures/ps3/traffic/20260601-214219`
- `20260601-213956` used `--endpoint-launch-tail-frame-limit 0`.
  - Main `0x10 -> 0x11` happened at `21:41:39.239`.
  - Server logged `bap capture replay deferred endpoint launch tail dropped by
    frame limit` with `frame_count=4`.
  - Activity BAP progressed far past the early marker, reaching
    selected-account requests through context `20`.
  - Main later sent generated-completion request token `0x02be` at
    `21:41:48.049`; server replied with replay `ctx36` plus generated
    completion response.
  - Main then sent `0xab` `NO CONNECTION` at `21:41:48.183`, and the activity
    socket closed shortly afterward. This matches the user's visual report:
    not the immediate/early porpoise, but a later black-screen failure after
    the first ship animation.
- `20260601-214219` used `--endpoint-launch-tail-frame-limit 1`.
  - Main `0x10 -> 0x11` happened at `21:44:10.427`.
  - The tail limiter kept only the first deferred frame.
  - Activity released the coordinated tail at `21:44:11.798`.
  - Server sent only main `ctx32` with `send_reason=activity-selected-account-
    ordering`.
  - Main sent `0xab` `NO CONNECTION` at `21:44:11.930`, about `130ms` later,
    reproducing the early porpoise branch.
- `0x7b` resource analysis of the derived solo Tower branch:
  - `ctx32` is parent type `2`, parent key `0x4000000007bad13f`, sequence
    `0x35`, flags `0`, one child.
  - Child is `token=0xe274e8af`, `key=0x200000000ef35ec8`, body length `3`,
    body bytes `600040`, SHA prefix `f065bd48`.
  - Nearby type-2 sequence values in the replay are:
    - `ctx26` seq `0x32`: body `5fffc0`
    - `ctx28` seq `0x33`: body `0e161500`
    - `ctx30` seq `0x34`: body `0e020104`
    - `ctx32` seq `0x35`: body `600040`
    - `ctx38` seq `0x36`: body `0e161500`
    - `ctx41` seq `0x37`: body `0e020104`
    - `ctx43` seq `0x38`: body `5fffc0`
    - `ctx45` seq `0x39`: body `0e161500`
- Interpretation:
  - The immediate early porpoise is specifically tied to replaying `ctx32`, not
    to the mere existence of the activity BAP handoff or world UDP.
  - Dropping the whole tail buys progress but leaves a later state mismatch.
  - The next diagnostic should skip `ctx32` while still sending `ctx33`-`ctx35`
    at the activity marker.
- Change:
  - Added `-bap-replay-endpoint-launch-tail-frame-skip`.
  - Added `--endpoint-launch-tail-frame-skip` to
    `tools/ps3_custom_server_capture.py`.
  - Use `--endpoint-launch-tail-frame-skip 1` for the next hardware run.

### 2026-06-01 addendum: skip-1 still early-porpoises

- Hardware custom-server run inspected:
  - `captures/ps3/traffic/20260601-215237`
- Capture metadata:
  - `--endpoint-launch-tail-frame-skip 1`
  - default/unlimited `--endpoint-launch-tail-frame-limit` (`-1`)
  - `--endpoint-launch-tail-delay 0`
  - `--peer-udp-endpoint none`
  - activity state UDP endpoint rewritten to `192.168.1.196:3074`
- Result:
  - User reported early `porpoise`; the first ship animation did not finish.
  - The pcap again contains no world/activity UDP attempt, only the local
    29-byte Demonware/NAT keepalives plus DNS.
  - The coordinator released the deferred launch tail at
    `21:54:21.169` with `frame_count=3` and
    `reason=activity-selected-account-marker`.
  - Because `skip=1`, the server sent main `ctx33`, `ctx34`, and `ctx35`, not
    `ctx32`.
  - Main BAP sent client `0xab` context `32` at `21:54:21.301`, about `130ms`
    later. The plaintext status report includes `NO CONNECTION`.
- Interpretation:
  - The previous `limit=1` run proved `ctx32` is sufficient to trigger the
    early branch, but this run disproves `ctx32` as the exclusive cause.
  - No tested non-empty subset of the deferred activity-marker launch tail is
    safe so far.
  - The clean forward-progress configuration remains
    `--endpoint-launch-tail-frame-limit 0`, which avoids the early branch and
    exposes the later main `0x02be`/black-screen state mismatch.
  - If continuing bisection, test the later frames individually:
    `skip=1,limit=1` for only `ctx33`; `skip=2,limit=1` for only `ctx34`;
    `skip=3,limit=1` for only `ctx35`.

### 2026-06-01 addendum: schema/Ghidra RE of unsafe launch tail

- Added a local static-schema helper:
  `tools/decode_bap_schema_bits.py`.
  - It reads v1.24 inline schema metadata from `.d1/ps3-capture/EBOOT.1.24.elf`
    through the existing `ElfImageClient`.
  - It can decode a direct `--payload-hex` or select `0x7b` children from a
    decrypted BAP JSONL by `--context` and `--child-token`.
  - It prints field paths, row offsets, presence bits, scalar values, and
    bias-decoded signed values.
- Decoded the derived solo Tower branch:
  `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`.
- Launch-tail schema results:
  - `ctx32` child `0xe274e8af`, key `0x200000000ef35ec8`, maps to schema
    `0x80801810`. Body `600040` sets field `1` at row offset `0x0a` to signed
    value `1`. Nearby sibling bodies set that same field to `-1` or update a
    four-byte nested state vector.
  - `ctx33` child `0xeb4b8439`, key `0x200000000ef35ec8`, maps to
    `0x80801743 -> 0x80801714`. It updates broad selected-character/activity
    state, including nested values `1`, `-1`, `-1`, `0`, selected-account-like
    key `0xf1346a31cbca`, and a nested state value `0x1399`.
  - `ctx34`/`ctx35` child `0xb5df2907`, key `0x4000000007bad13f`, maps to
    `0x80801803 -> 0x808018c7`. These update broad account/root state fields:
    `ctx34` touches fields `23`, `24`, and `25`; `ctx35` touches only field
    `25`.
- Ghidra RE results:
  - `FUN_0047dc04` is the v1.24 `0x7b` child/resource apply path.
  - After schema decode and row-key verification, it emits internal
    notification events `0x0a` and sometimes `0x0b`.
  - `NO CONNECTION` is referenced from the status-report path at `0x00414650`.
- Interpretation:
  - The unsafe tail frames are valid row deltas, not malformed packets.
  - Replaying them at the local no-peer activity marker likely tells the client
    that an activity/session transition is complete before the matching
    activity/world state exists. The row notifications then drive connection
    validation and the client reports `NO CONNECTION`.
  - The progress configuration remains
    `--endpoint-launch-tail-frame-limit 0`; that avoids the immediate branch
    and exposes the later main `0x02be` mismatch.
  - Future bisection of `ctx33`/`ctx34`/`ctx35` is still useful for attribution,
    but the higher-value work is to synthesize or correctly gate these state
    rows rather than replaying any non-empty tail blindly.

### 2026-06-01 addendum: selected-account 0x16 branch mismatch

- Re-ran selected-account comparisons for the cleanest forward-progress custom
  server path:
  - `uv run tools/analyze_selected_account.py
    captures/ps3/traffic/20260601-213956/d1-server.log
    captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl
    --compare --events --limit 45`
  - `uv run tools/analyze_selected_account.py
    captures/ps3/traffic/20260601-213956/d1-server.log
    captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl
    --compare --events --limit 45`
- `20260601-213956` is the `--endpoint-launch-tail-frame-limit 0` hardware run
  that avoided the immediate launch-tail `NO CONNECTION` branch and failed
  later around the main `0x02be`/black-screen boundary.
- Selected-account branch comparison:
  - Local activity sequence:
    `03 11 25 16 15 25 15 0f 0f 0f 25 24 25 15 24 25 0e 15`
  - Derived solo activity branch (`decrypted_bap_solo_tower_branch.jsonl`,
    `conn1`):
    `03 11 25 15 25 30 0f 0f 0f 25 24 13 15 24 15 ...`
  - Raw retail first Tower activity branch
    (`20260601-195044/decrypted/decrypted_bap.jsonl`, `conn1`):
    `03 11 25 16 15 0f 25 15 30 0f 0f 25 24 13 15 ...`
- Interpretation:
  - The live local client is not inventing `0x16`; `0x16` appears in real
    retail Tower activity branches and has no direct server response in the
    analyzed captures.
  - The local run matches raw `conn1` for the first five selected-account
    kinds, but it is not receiving raw `conn1` responses. The current derived
    solo replay answers the first selected-account `0x25` with
    `0x01`, `0x02`, and `0x05/115`, whereas raw `conn1` answers the same branch
    point with only `0x01`/`0x02` before the client sends `0x16`.
  - That means the current `frame-limit=0` failure is likely a branch-state
    crossing: live client behavior follows the `0x16` branch, while response
    rows come from the no-`0x16` solo branch.
- Local `0x16` body example from `20260601-213956`:
  `0000000000248d7586d40000e397cf994ae9e8e84000000007bad13f200000000ef35ec8a55363e1`
  with trailer `65583a7e`.
  - The body carries the selected account key `0x00248d7586d4`, account/root
    key `0x4000000007bad13f`, character/activity key
    `0x200000000ef35ec8`, and a live per-run selector/trailer.
- Ghidra check:
  - Rechecked old selected-account trace labels. The old
    `selected-account-v124` labels remain provisional; several addresses are
    table/envelope helpers or broad functions, not verified concrete semantic
    handlers.
  - `FUN_0025b8b4` reads the selected-account inner kind from payload offset
    `+9` and explicitly recognizes kinds including `0x16`, `0x25`, `0x2c`,
    and `0x2d`; this supports the analyzer's fixed-inner-kind model and does
    not make `0x16` special/error-only.
  - The apparent `0x0051c2ec` helper only checks the leading payload byte and
    calls a broader helper path; it should not be treated as a decoded row-kind
    semantic handler.
- Next useful experiment:
  - Use branch-consistent activity selected-account replay as a diagnostic:
    either replay raw `20260601-195044` activity `conn1` responses for the
    `0x16` branch, or generate the small early response differences before
    trying to synthesize the later no-peer branch.
  - The helper can express that diagnostic without new code. Keep main replay
    on the derived solo branch, switch only activity replay to the raw first
    activity connection, and keep the launch tail dropped:
    `uv run tools/ps3_custom_server_capture.py --listen-ip <mac-ip>
    --interface <ps3-facing-iface> --activity-capture tower-solo-raw-20260601
    --activity-connection 1 --endpoint-launch-tail-frame-limit 0`.
  - Do not spend more cycles on endpoint-tail timers or UDP/world-server probes
    for this specific `frame-limit=0` black-screen failure until the
    selected-account branch crossing is tested.

### 2026-06-01 addendum: raw 0x16 branch hardware retest

- Hardware run:
  `captures/ps3/traffic/20260601-223345`.
- Capture command options from `capture_metadata.json`:
  - Main replay: `tower-solo-20260601`.
  - Activity replay: `tower-solo-raw-20260601`, connection `1`.
  - Peer UDP endpoint rewrite: `none`.
  - Activity selected-account terminal mode:
    `minimal-poll-post15-state`.
  - Endpoint launch tail frame limit: `0`.
- User-visible result:
  - Later than the earlier raw-branch/control runs: the ship flew off, then the
    client hit `porpoise` before the second loading animation.
- Pcap result:
  - No world/activity UDP handshake was visible before the capture truncation.
  - UDP contained local Demonware/NAT keepalives and DNS. This keeps the
    immediate blocker on BAP selected-account/activity state, not on a missing
    world UDP responder for this run.
- Selected-account activity stream:
  - Live sequence:
    `03 11 25 0d 16 15 25 0f 0f 0f 25 13 25 15 25 0e 15 25`.
  - The first `0x25` now receives the raw-branch `0x01/302`, `0x02/5`
    response instead of the derived branch's extra `0x05/115`. That confirms
    the raw activity replay is a useful diagnostic.
  - Local still inserts an unmatched `0x0d` probe before `0x16`, answered with
    the synthetic minimal `0x05/6`.
  - The terminal request was live selector `0x0d`:
    `00000000000000000000000d00248d7586d40000`, trailer `ca9e9751`.
    Replay matched a captured terminal prototype with selector `0x1f` and then
    reduced the response to minimal kind `0x05/6`.
  - After terminal `0x0e`, live sent post-terminal `0x15` with body
    `00000000ee01400811c9dc57ffffff`, trailer `f5200900`, then
    post-terminal `0x25`. Both were accepted/deferred with no immediate
    response, and the activity socket closed about `0.13s` later.
- Main BAP status:
  - Main sent a later `0xab` report containing local endpoints
    `192.168.1.196:7501` and `192.168.1.196:30001` plus `NO CONNECTION`.
  - Raw retail `20260601-195044` `0xab` reports also include `NO CONNECTION`
    strings, so the string alone is not the verdict. The sharper local failure
    is the unanswered activity post-terminal `0x15`/`0x25` sequence and socket
    close.
- Code change from this run:
  - `minimal-*-post15-state` terminal modes now allow generated compact
    post-terminal `0x15` state after any successful selected-account `0x25`
    promotion, not only after the older `0x30 -> 0x23` replay path.
  - The following post-terminal `0x25` is still accepted/deferred rather than
    answering with stale captured rows.
  - Added
    `TestCaptureReplaySelectedAccountMinimalPollPost15StateAfter25`.
- Verification:
  - `go test ./internal/bap -run 'SelectedAccountMinimalPollPost15State|SelectedAccountPostTerminal|SelectedAccountTerminal' -count=1`
    passed.
- Next hardware retest:
  - Re-run the same command shape as `20260601-223345`; no wrapper change is
    required because `--activity-selected-account-terminal` already defaults to
    `minimal-poll-post15-state`.

### 2026-06-01 addendum: 224501 stale-binary retest and capture helper hardening

- Hardware run:
  `captures/ps3/traffic/20260601-224501`.
- Capture command options matched the intended raw-branch diagnostic:
  - Main replay: `tower-solo-20260601`.
  - Activity replay: `tower-solo-raw-20260601`, connection `1`.
  - Peer UDP endpoint rewrite: `none`.
  - Activity selected-account terminal mode:
    `minimal-poll-post15-state`.
  - Endpoint launch tail frame limit: `0`.
- User-visible result:
  - Late `porpoise`.
- Important validity caveat:
  - The run used stale `.d1/bin/d1-server-current`.
  - `stat` showed the binary timestamp was `2026-06-01 21:47:50`, while the
    post-terminal selected-account replay code had changed at
    `2026-06-01 22:41:07`.
  - Therefore this run did not exercise
    `selectedAccountPostTerminalStateAllowed()` and should not be used to judge
    that patch.
- Packet observations:
  - Activity selected-account sequence:
    `03 11 25 0d 16 15 25 15 0f 0f 0f 25 13 15 25 25 0e 25`.
  - The stream again reached the terminal boundary. Terminal `0x0e` used live
    selector `0x0e`:
    `00000000000000000000000e00248d7586d40000`, trailer `ca9e9751`.
  - The stale server answered terminal `0x0e` with minimal `0x05/6`.
  - Live then sent post-terminal `0x25`, replay logged it as deferred, and the
    activity socket closed roughly `0.065s` later.
  - The pcap again showed only DNS plus local 29-byte Demonware/NAT keepalives;
    no world/activity UDP handshake was visible.
- Operational fix:
  - Rebuilt `.d1/bin/d1-server-current` after this analysis.
  - Updated `tools/ps3_custom_server_capture.py` to auto-build the default
    `.d1/bin/d1-server-current` when repo Go sources are newer than the binary.
  - The helper skips auto-build for explicit `--server-bin`, `--no-server`,
    `--print-server-command`, and `--no-rebuild-server`.
  - When running under `sudo`, it attempts to build as `SUDO_USER` via
    `sudo -u <user> -H env PATH=... go build ...` to avoid root-owned local
    artifacts.
  - Capture metadata now includes `server_bin` and `server_bin_mtime`.
- Next hardware retest:
  - Re-run the same `20260601-224501` command shape after the rebuild/helper
    change. The next capture metadata should show a server binary mtime after
    `2026-06-01 22:48:22`.

### 2026-06-01 addendum: 225012 rebuilt-server retest

- Hardware run:
  `captures/ps3/traffic/20260601-225012`.
- Capture metadata:
  - Server binary: `.d1/bin/d1-server-current`.
  - `server_bin_mtime`: `2026-06-01T22:48:22.252812`, so this did exercise the
    rebuilt server after the post-terminal gate change.
  - Main replay: `tower-solo-20260601`.
  - Activity replay: `tower-solo-raw-20260601`, connection `1`.
  - Peer UDP endpoint rewrite: `none`.
  - Activity/world UDP endpoint rewrite: `192.168.1.196:3074`.
  - Activity selected-account terminal mode: `minimal-poll-post15-state`.
  - Endpoint launch tail frame limit: `0`.
- User-visible result:
  - First run errored right after character select.
  - Second run reached the late path and hit `porpoise` after the first ship
    fly animation.
- First run packet result:
  - Main BAP remote `192.168.1.195:50362` never opened an activity BAP
    connection.
  - The main sequence stopped after `0x0a(token 0x02be) -> 0xab` and then
    disconnected. Treat this as a separate main replay/character-select hiccup,
    not a Tower-load activity verdict.
- Second run packet result:
  - Main BAP remote `192.168.1.195:50359` reached the usual late Tower path.
  - Activity BAP remote `192.168.1.195:50358` selected-account sequence:
    `03 11 25 0d 16 15 25 0f 0f 0f 25 13 15 25 25 0e 25`.
  - The first `0x25` received the raw-branch `0x01/302`, `0x02/5` response.
  - Local still inserted an unmatched `0x0d` probe before the retail-valid
    `0x16`; replay answered the probe with minimal `0x05/6`.
  - The second `0x25` received the raw captured
    `0x05/11029`, `0x01/302`, `0x02/5`, `0x0b/57`, `0x01/302`, `0x02/5` burst.
  - Later `0x0f` polls and `0x25` requests drained captured/minimal state rows,
    including a large `0x0b/1711`, then live reached terminal `0x0e`.
  - Terminal `0x0e` used selector `0x0d` and was reduced to minimal `0x05/6`.
  - The live tail then sent post-terminal `0x25` directly; there was no
    post-terminal `0x15`, so the new generated `0x15` state row was not tested.
  - Replay logged the post-terminal `0x25` as deferred and the activity socket
    closed about `0.03s` later.
- Pcap result:
  - UDP showed only DNS plus 29-byte local Demonware/NAT keepalives from
    `192.168.1.195:3074` to `192.168.1.196:3074`.
  - No activity/world UDP handshake appeared, despite advertising the local
    `0x12d` UDP endpoint.
- Interpretation:
  - The rebuilt-server run rules out the stale-binary caveat from `224501`.
  - It does not validate or invalidate the generated post-terminal `0x15` state
    row, because this run did not send post-terminal `0x15`.
  - The successful solo Tower capture does not collapse into terminal `0x0e`;
    it continues into long `0x24`/`0x06`/`0x12` selected-account traffic.
  - The next blocker remains branch-state synthesis before terminal: determine
    what selected-account rows make the no-peer/local branch continue past the
    early `0x25`/`0x0f` section instead of falling into `0x0e`.

### 2026-06-02 addendum: whole-source raw replay with activity `next`

- Goal:
  - Test whether the derived `tower-solo-20260601` splice itself was causing
    the Tower-load divergence by replaying the full raw
    `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`
    trace instead.
  - Add a replay selection mode that can consume multiple captured activity
    connections from one raw capture in order.
- Code changes:
  - Added replay alias `tower-solo-whole-20260601`, pointing at the raw
    `20260601-195044` decrypted BAP JSONL.
  - Added `-bap-replay-activity-connection next`/`sequence`.
  - The shared `ReplayCoordinator` now advances activity connection selection
    by captured server port, so the first activity accept for `:30001` selects
    raw connection index `1`, the next selects index `2`, and later accepts
    reuse the last matching branch.
  - The selection head resets when a fresh main BAP replay session starts, so a
    new emulator/hardware run in the same server process starts at branch `1`.
- Verification:
  - Focused tests passed:
    `go test ./internal/bap -run 'TestCaptureReplayActivityConnectionNextPolicyAdvancesAcrossSessions|TestTowerSoloWholeReplayNextActivityConnectionWalksBranches|TestCaptureReplaySelectsConnectionByCapturedServerPort|TestTowerSoloReplayActivityConnectionStartsWithCapturedSixSevenHandshake'`.
  - Rebuilt `.d1/bin/d1-server-current`.
  - Full `go test ./internal/bap` is still red from existing selected-account
    replay tests unrelated to the new selector:
    `TestCaptureReplaySelectedAccount25DoesNotConsumeCaptured15BurstWithoutPending24`,
    `TestCaptureReplaySelectedAccountExactNoResponse30PromotesPremature25ToPolls`,
    `TestCaptureReplaySelectedAccountExactNoResponse30PromotesPremature25ToContinuation15`,
    `TestCaptureReplaySelectedAccount25CanConsumeResponding24AfterPromotion`,
    and `TestCaptureReplaySelectedAccount25DoesNotCrossPending24To15AfterLive15Seen`.
- RPCS3 run:
  - Server command used raw whole-source replay on both main and activity:
    `-bap-replay-capture tower-solo-whole-20260601`,
    `-bap-replay-activity-capture tower-solo-whole-20260601`,
    `-bap-replay-activity-connection next`,
    `-bap-replay-peer-udp-endpoint none`,
    `-bap-replay-activity-state-udp-endpoint none`, and
    `-bap-replay-suppress-launch-skipped-promotion`.
  - RPCS3 boot path:
    `EBOOT.1.24.signon8443.signedmanifest.elf`.
  - Input flow:
    `tools/input_examples/select_titan_launch_tower.yml`, review output under
    `.d1/runlogs/whole-source-next-20260602-1345/`.
- Result:
  - The flow reached character select, Director, Tower launch, and the activity
    BAP handoff.
  - The activity listener logged
    `bap capture replay selected next activity connection` with
    `occurrence=0 selected_connection_index=1`.
  - The activity connection progressed through `0x06/0x07` and selected-account
    `0x08/0x09`, then the live client sent terminal kind `0x0e` and closed the
    activity socket.
  - The main BAP connection then sent `0xab`, received a miss, sent `0x2a`, and
    disconnected. The final screen was `porpoise`.
- Interpretation:
  - This rules out the derived second-branch splice as the only cause. The raw
    first branch, replayed in source order and selected by the new `next`
    policy, still collapses into terminal selected-account activity traffic and
    `porpoise`.
  - The next productive line remains selected-account branch-state semantics:
    identify what makes the successful retail solo path continue into long
    `0x24`/`0x06`/`0x12` traffic rather than falling into terminal `0x0e`.

### 2026-06-02 addendum: RPCS3 activity-state trace

- Goal:
  - Use the custom RPCS3 GDB trace-ring support to determine which
    `object+0x04e0 = 6` writer fires in the local Tower `porpoise` path.
- Runtime setup:
  - Server was run from source with the current raw-activity diagnostic flags:
    main replay `tower-solo-20260601`, activity replay
    `tower-solo-raw-20260601`, activity connection `1`,
    `-bap-replay-peer-udp-endpoint none`,
    `-bap-replay-endpoint-launch-tail-frame-limit 0`, and
    `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`.
  - Important setup correction: the local server must use
    `.d1/certs/capture-local/signon-wildcard.crt`/`.key`, not
    `.d1/certs/d1-local.crt`/`.key`, because the patched 1.24 EBOOT trusts the
    `D1 PS3 Capture CA`.
  - `EBOOT.1.24.signon8443.signedmanifest.elf` was the working RPCS3 boot path.
    `EBOOT.1.24.localbootstrap8443.elf` accepted TLS but hit `nightingale`
    after the manifest fetch in this configuration.
  - Input flow:
    `tools/input_examples/select_titan_launch_tower.yml`; review output under
    `.d1/runlogs/flow-rpcs3-activity-state-debug-signedmanifest/`.
- Tracepoints:
  - Added `activity-state-v124` to `tools/rpcs3_rsp_probe.py`, covering
    `0x0033535c`, `0x00338010`, `0x0033925c`, `0x00339440`,
    `0x003351fc`, `0x003352bc`, `0x00335620`, `0x00335754`,
    `0x0071aba4`, `0x0071abec`, and `0x0091cccc`.
  - RPCS3 was launched with `RPCS3_D1_TRACE`/`RPCS3_D1_TRACE_MEM` prearmed so
    the game did not stop on breakpoints.
- Result:
  - Final trace counts:
    `0x00339440=1`, `0x00335754=1`, `0x00335620=21`,
    `0x0071aba4=187572`; all other state-6 writers/setters above were `0`.
  - At `0x00339440`, the slot base was `r23=0x3073db40`; captured
    `r23+0x04e0` was `5` before the store, and `r3` held `6`.
  - The selected-account object was `r30=0x33ba9300`, containing
    `PRIVATE CURRENT`; live memory after the transition showed
    `selected_account+0x6442 == 1`.
  - At `0x00335754`, the same slot had `slot+0x04e0 == 6`, and `r3/r31`
    pointed to the selected-account object. This is the leave emitter that
    leads to selected-account request kind `0x0e`.
  - The activity BAP connection then closed after kind `0x0e`; the main BAP
    connection continued with keepalives briefly and ended at visible
    `porpoise`.
- Interpretation:
  - The failing local run is not taking the direct world predicate path
    (`0x0071aba4`/`0x0091cccc`/`0x0033535c`).
  - It is taking the state-5 handler path through `0x00339440`, i.e. helper
    `0x0027284c` decides selected-account transport/session state is terminal
    ready, advances the activity slot from `5` to `6`, and the leave emitter
    sends the terminal `0x0e`.
  - Next useful RE/capture comparison: trace helper `0x0027284c` with wider
    captures of `selected_account+0x0128` and `+0x6440`, and compare local
    replay against a successful retail solo Tower trace at the same state-5
    boundary.

## 2026-06-02 addendum: `0x25` heartbeat body and helper trace attempt

- Capture/body analysis:
  - Selected-account kind `0x25` is named `send_client_heartbeat` by the string
    table in `notes/selected-account-activity-messages.md`.
  - In `captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
    the successful solo Tower branch is raw activity `conn=2`. Its observed
    `0x25` bodies all have first word `00000000`; the derived
    `decrypted_bap_solo_tower_branch.jsonl` preserves the same rows.
  - The raw first activity branch has early `0x25` first word `00000001`, then
    later returns to `00000000`. Local replay mismatches were pairing live
    `word0=0` heartbeats with response bursts from that `word0=1` branch.
  - Conclusion: the byte/word is not a simple success/readiness flag to force.
    It is branch/phase state within the heartbeat; word 2 and word 3 also vary
    at the mismatching rows, so replay alignment is the higher-value fix.
- RPCS3 instrumentation:
  - Extended `tools/rpcs3_rsp_probe.py` so `activity-state-v124` now captures
    helper `0x0027284c`, adjacent helper `0x002727dc`, and `0x00272c1c`, with
    selected-account memory windows at `+0x0120`, `+0x0df0`, `+0x6440`, and
    `+0x8460`.
  - Added narrower preset `activity-terminal-helper-v124` for future helper
    runs without the very hot `0x0071aba4` predicate tracepoint.
  - Broad live trace arming via
    `.d1/runlogs/rpcs3-helper-27284c-arm.log` proved too invasive during
    startup; the hot predicate filled trace hits immediately and RPCS3 later
    logged SPU fatal errors.
  - A second run using environment-prearmed narrow tracepoints reached SignOn,
    manifest fetch, main BAP login, and main `0x02be` launch status before
    sitting at black loading. The activity selected-account connection did not
    open before the run was stopped.
  - I attempted to query counts with `--trace-counts-only`, but that flag is
    not passive unless combined with `--trace-dump-only`; it entered active
    breakpoint mode and failed at `Z0,002727dc,4 -> E03`. Future passive queries
    should use `--trace-dump-only --trace-counts-only`.

## 2026-06-02 addendum: strict selected-account `0x25` replay attempt

- Replay change:
  - Tightened selected-account capture matching for kind `0x25`
    (`send_client_heartbeat`) so same-kind fallback bursts also compare the
    request body branch signature instead of matching only on packet kind.
  - The matcher now compares variant/kind/declared-length plus the first four
    body words when the body is complete enough. This prevents a live
    `word0=0` heartbeat from consuming a captured response burst from a
    different `word0=1` branch.
  - Added focused regression coverage in `internal/bap/replay_test.go`,
    including a fixture where a mismatched `0x25` burst appears before the
    matching burst.
- Verification:
  - Focused selected-account replay tests passed with:
    `go test ./internal/bap -run 'TestCaptureReplaySelectedAccount(RequiresShapeMatch|25SkipsMismatchedBranchBurst|PollUsesMinimalStatusAfter25CaptureExhausted|Unmatched25UsesMinimalStatusAfterPromotion|25DefersSkippedPreTerminalBurst|25ContinuityReturnsSkippedBurstImmediately|NoPeerMissPromotesNonterminalBursts|Post2FPollDoesNotConsumeCaptured25)'`
  - Full `go test ./internal/bap` still fails in the broader selected-account
    promotion tests that were already unstable in this worktree; those failures
    are not resolved by the stricter `0x25` matching.
- RPCS3 replay run:
  - Server log:
    `.d1/runlogs/server-rpcs3-25-strict.log`
  - Input flow:
    `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/flow-rpcs3-25-strict`
  - Flow completed successfully through character select, destination select,
    Tower select, and launch.
  - Screenshots show black loading at 5s/25s and a final `porpoise` error at
    45s:
    `.d1/runlogs/select-titan-launch-tower-after-launch-5s.png`,
    `.d1/runlogs/select-titan-launch-tower-after-launch-25s.png`, and
    `.d1/runlogs/select-titan-launch-tower-after-launch-45s.png`.
- Result:
  - Main BAP reached the launch handoff path and stayed alive with keepalives
    until visible `porpoise`.
  - The activity selected-account connection is now the clear failure surface.
    It sent post-launch `0x25` heartbeats including bodies beginning
    `00000000 c04017a8 200001be 0007dac` and
    `00000000 c04017a8 200001c6 0007dac`, then sent terminal kind `0x0e`
    with body `00000000 00000000 0000000c 00000000 ... ca9e9751`.
  - The server deferred at that terminal `0x0e` and the activity
    selected-account connection closed after only 12 `0x9` responses. The main
    connection then continued briefly with keepalives and ended at `porpoise`.
- Interpretation:
  - Strict `0x25` matching did not load Tower, but it stopped hiding branch
    mismatches by consuming the wrong captured response burst.
  - Next useful work is on the activity selected-account tail: compare these
    live post-launch `0x25`/`0x0e` variants against the successful solo capture
    activity connection and either find the matching branch or synthesize the
    minimal selected-account responses needed to avoid the terminal leave path.

## 2026-06-02 addendum: RPCS3 control fix and selected-account continuation replay

- RPCS3 control:
  - Fixed the local RPCS3 remote-pad overlay so analog stick commands carry the
    correct `CELL_PAD_BTN_OFFSET_ANALOG_*` offsets.
  - Rebuilt the custom RPCS3 tree at
    `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off`.
  - `tools/input_examples/select_titan_launch_tower.yml` now reliably drives
    Titan selection, destination select, Tower select, and launch. The repeated
    runs below completed the YAML flow and produced the normal 5s/25s/45s
    screenshots.
- STUN/Demonware local bind fix:
  - Changed the STUN alternate-source socket to bind an OS-assigned port on the
    same IP instead of `primary_port+1`.
  - This avoids colliding with RPCS3's local UDP `*:3075` bind during
    Demonware NAT traversal. The working server setup is still
    `-stun 127.0.0.2:3478,127.0.0.2:3074`; do not add a fixed
    `127.0.0.2:3075` listener.
- Selected-account request rewrite:
  - Extended `request-spans` rewriting so replayed selected-account responses
    also rewrite the captured session id word copied from the request body.
  - Before this, the replayed kind `0x04` selected-account response still
    carried the captured session id (`76bb1c67` in the source trace) even when
    the live request used a new session id. Targeted regression test:
    `TestRewriteCaptureReplaySelectedAccountPayloadRequestSpansRewritesSplitSessionID`.
- Run `server-rpcs3-derived-activity-25cross8.log`:
  - Server flags used the solo activity capture:
    `-bap-replay-capture tower-solo-20260601`,
    `-bap-replay-activity-capture tower-solo-20260601`,
    `-bap-replay-activity-connection 1`,
    `-bap-replay-peer-udp-endpoint none`,
    `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state-drain-continuation`,
    `-bap-replay-selected-account-allow-25-across-24-to-15`,
    `-bap-replay-selected-account-allow-25-across-24-to-15-after-seen15`,
    and `-bap-replay-selected-account-25-cross-continuation-exchange-limit 8`.
  - The `0x25` bridge fired:
    `bap capture replay selected-account appended 0x25-cross continuation`.
  - The terminal drain also fired, but only after the live client had already
    sent terminal kind `0x0e`.
  - Visible result stayed `porpoise`. Activity selected-account sequence,
    ignoring probes, was:
    `03 11 25 15 25 25 13 15 25 0e`.
- Early-drain experiment:
  - Added diagnostic behavior for the drain terminal mode: when a live `0x25`
    bridges across the captured no-response `0x24 -> 0x15` boundary, append
    the captured selected-account continuation response frames immediately,
    stopping at the captured terminal `0x0e` boundary.
  - Targeted regression test:
    `TestCaptureReplaySelectedAccount25CrossDrainModeAppendsContinuationBeforeTerminal`.
  - Targeted test command passed:
    `go test ./internal/bap -run 'TestCaptureReplaySelectedAccount25Cross(CanAppendNextContinuationExchange|DrainModeAppendsContinuationBeforeTerminal)|TestCaptureReplaySelectedAccountDrainContinuationBeforeTerminal|TestRewriteCaptureReplaySelectedAccountPayloadRequestSpansRewritesSplitSessionID'`.
- Run `server-rpcs3-derived-activity-25cross-drain-early.log`:
  - The early drain fired at the post-branch live `0x25`:
    `bap capture replay selected-account appended 0x25-cross terminal-continuation`
    with `continuation_requests=74`, `response_frame_count=30`, and
    `captured_terminal_event_index=173`.
  - This sent the large solo continuation response set before the live terminal
    request. The client still sent terminal kind `0x0e`, then sent a
    post-terminal kind `0x15`, then a post-terminal kind `0x25`, which the
    server deferred before the activity connection closed.
  - Visible result stayed `porpoise`.
  - Analyzer summary for the activity selected-account connection:
    `03 11 25 15 25 15 25 13 15 25 0e 15 25` after ignoring probes.
- Interpretation:
  - Moving continuation responses earlier changes the failure shape and proves
    the replay can inject the solo continuation payloads, but it does not stop
    the client from deciding to leave the selected-account activity session.
  - The remaining blocker is no longer just "we failed to send continuation
    data"; the client-side state machine is entering the terminal `0x0e`
    branch anyway. The useful next step is focused RE around the condition that
    decides to emit `send_peer_disconnect`/kind `0x0e`, especially how the
    preceding `send_client_heartbeat`/kind `0x25` fields and selected-account
    session state drive that transition.

## 2026-06-06 addendum: June 4 solo captures and latest RPCS3 replay state

- Durable captures added for the June 1 and June 4 Tower work:
  - June 1 custom-server and retail Tower attempts under
    `captures/ps3/traffic/20260601-*`.
  - Clean June 4 solo Tower captures:
    `captures/ps3/traffic/20260604-192149/` and
    `captures/ps3/traffic/20260604-192525/`.
- Input/tooling state:
  - The custom RPCS3 remote-pad patch now sets explicit analog stick offsets for
    all four axes.
  - `tools/rpcs3ctl.py flow` keeps pad state neutral between actions with a
    preconnect/neutral TTL, which made scripted Tower launch attempts reliable
    enough for repeated protocol testing.
  - `tools/input_examples/select_titan_launch_tower.yml` reliably drives from
    title screen through Titan selection, Director, Tower destination selection,
    and Launch. The latest run completed all 42 YAML steps successfully.
- Latest replay run:
  - Server log:
    `.d1/runlogs/server-20260605-main192525-activity192149-post25status-no-post15promote-rerun-anyaddr.log`.
  - Flow output:
    `.d1/runlogs/flow-20260605-no-post15promote-launch-rerun/`.
  - Main replay used
    `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl`.
  - Activity replay used
    `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`.
  - Key flags included:
    `-bap-replay-peer-udp-endpoint none`,
    `-bap-replay-activity-state-udp-endpoint drop`,
    `-bap-replay-selected-account-rewrite-mode request-spans`,
    `-bap-replay-selected-account-probe-mode defer`,
    `-bap-replay-selected-account-promote-post-probe-25`,
    `-bap-replay-selected-account-promote-post-probe-15`,
    `-bap-replay-selected-account-allow-post-2f-poll-continuation`,
    `-bap-replay-selected-account-allow-post-25-poll-continuation`,
    `-bap-replay-selected-account-post-25-poll-status-only`, and
    `-bap-replay-activity-selected-account-terminal minimal-poll-post15-state`.
- Code/replay change validated by the latest run:
  - Added a status-only guard so post-`0x25` live selected-account `0x0f` polls
    do not consume a future large non-status captured `0x15` branch.
  - This prevented the previous bad behavior where repeated live polls stole the
    large `0x15` continuation branch before the client reached the matching live
    request.
  - Focused replay tests passed for the new status-only guard and related
    post-`0x25` poll cases.
- Latest behavior:
  - RPCS3 reached the activity BAP connection and stayed alive after Tower
    launch, but the visible game stayed on a plain black post-launch loading
    screen rather than loading Tower or showing an immediate error.
  - The successful June 4 solo source activity stream starts:
    `03 11 25 15 25 30 0f 0f 0f 25 24 13 15 24 15 24 ...`, then continues
    into long `0x06`/`0x24`/`0x12` selected-account state traffic.
  - The latest RPCS3 live stream starts:
    `03 11 25 0c 0d 15 25 15 30 0f 0f 0f 0f 0f 25 13 15 ...`, then degrades
    into repeated `0x0f` polls with periodic `0x2f`.
  - The exact/shape prefix against the June 4 solo activity capture is only the
    first three selected-account requests (`03 11 25`).
- Interpretation:
  - The current blocker is selected-account branch-state semantics, not input
    automation and not the basic BAP/activity TCP handoff.
  - The client is not being given, or is not accepting, the state rows that make
    the solo capture continue into the long `0x24`/`0x06`/`0x12` Tower state
    stream.
  - Blindly sending minimal `0x05/6` poll statuses keeps the activity connection
    alive longer than older terminal-`0x0e` runs, but it does not advance the
    client into the successful solo branch.

## 2026-06-06 addendum: stop mixing June 4 captures for Tower replay

- Hardware custom-server run `captures/ps3/traffic/20260605-233003/` used main
  replay from `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl`
  and activity replay from
  `captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl`.
- Visual result on physical PS3:
  - Character selection and Tower launch progressed through the first ship
    fly-off animation.
  - The second ship loading animation appeared, then never finished.
  - The client eventually errored with `porpoise`.
- Log divergence:
  - The activity BAP connection sent selected-account kind `0x15` with
    three-byte body `000000`.
  - Because the activity replay corpus came from the other June 4 capture, the
    server fell back to generated minimal `0x05/6` status.
  - The PS3 closed the activity TCP socket immediately after that boundary, then
    the main BAP connection later reported status/error traffic and closed.
- Differential result:
  - The exact `0x15 body=000000` request exists in
    `20260604-192525` activity connection `1`.
  - Retail answered it there with selected-account response burst
    `0x0b`/`0x01`/`0x02`.
  - This supports using one coherent gold capture for both main and activity
    replay instead of splicing the two June 4 captures.
- Code/default update:
  - Added replay alias `tower-solo-gold-20260604` for
    `captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl`.
  - Changed `tools/ps3_custom_server_capture.py` default replay capture to that
    alias. Since `--activity-capture` defaults to the same value, default PS3
    custom-server captures now use the same gold capture for both listeners.

## 2026-06-06 addendum: selected-account 0x09 selector rewrite

- Follow-up analysis of hardware custom-server run
  `captures/ps3/traffic/20260605-234852/` showed that the coherent gold replay
  still answered several live selected-account `0x15`/`0x25` requests with
  captured `0x09` rows whose request-derived selector words were not rewritten.
- The account used for capture and replay is believed to be the same, so treat
  these differences as selected-account branch/session selectors rather than as
  account identity.
- Code change:
  - Narrowed selected-account `request-spans` rewriting to known-safe setup
    traffic: current code only mirrors live request/session fields for
    selected-account setup kind `0x03`.
  - Preserved captured state handles in later selected-account responses,
    especially the nonzero `00000002`/`00000006` selectors seen in `0x15`,
    `0x25`, and `0x30` state traffic. Rewriting those to the live all-zero
    selector kept the client polling the wrong branch.
  - Changed the short-`0x15` synthetic minimal-status fallback to look for a
    compatible future capture request, not just an exact one. This prevents a
    live `0x15` with the same shape but a different selector/trailer word from
    getting a generated `0x05/6` response when the gold capture has a real
    `0x0b`/`0x01`/`0x02` burst ahead.
- Verification:
  - Focused selected-account replay tests passed:
    `go test ./internal/bap -run 'TestRewriteCaptureReplaySelectedAccountPayload|TestSyntheticSelectedAccountShort15StatusDefersToCompatibleFutureCapture|TestTowerSoloGold20260604ActivityHasFinalShort15ResponseBurst'`.
  - Full `go test ./internal/bap` remains red from the existing broader replay
    alignment tests around no-peer endpoint bypass and selected-account `0x25`
    fallback behavior.

## 2026-06-08 addendum: RE of `0x0027284c` / `0x00339440` leave-state transition

- Used the 1.24 headless Ghidra project at `.d1/ghidra-v124-headless/destiny_v124`
  because the live MCP `EBOOT.elf` program is still the stale pre-1.24 layout.
- Ghidra artifacts for this pass are local run logs under `.d1/runlogs/`:
  - `ghidra-v124-state5-helper-branch-20260608.log`
  - `ghidra-v124-helper-272844-27284c-20260608.log`
  - `ghidra-v124-force-leave-response-handlers-20260608.log`
  - `ghidra-v124-aux-df4-response-decomp-20260608.log`
  - `ghidra-v124-terminal-helper-refs-20260608.log`
- Findings:
  - `0x00339440` is a single-call-site state-5-to-state-6 write inside
    `0x003388b8`. It is reached only when `0x0027284c(selected_account)`
    returns nonzero.
  - `0x00272844` is just `lbz selected_account+0x6442`. If it is zero, the
    state-5 handler starts/continues timeout state `0x1b`; it does not take the
    immediate leave-state path.
  - `0x0027284c` requires selected-account transport readiness, `+0x6442 != 0`,
    `+0x0128 & 0x0100`, and a ready aux object behind
    `selected_account+0x0df4`.
  - The aux helpers are tiny: `0x001d9010` returns the pointer stored at
    `aux+8`, `0x001da7a0` reads byte `unwrapped_aux+0x50a8`, and `0x001da240`
    returns the status struct at `unwrapped_aux+0x50b0`.
  - The `+0x50b0` status check accepts byte `+0 != 0` and either byte `+1 == 0`
    or word `+0x10 > 0`.
  - The `+0x0128 & 0x0100` gate is not the leave sender's flag. Response kind
    `0x0b` sets that bit through `0x00271618 -> 0x00271494`
    (`0x002715c8..0x002715d4`), so it is likely a normal snapshot/materialized
    state bit.
  - The actual `peer_leave_request` sender path from `0x00335620` checks
    `slot+0x04e0 == 6`, then `selected_account+0x0128 & 0x0008`, then
    transport helper `0x002727dc`, before calling `0x002743fc` at `0x00335754`
    and storing state `7`.
- Interpretation:
  - The prior local RPCS3 trace hitting `0x00339440` means the client was not
    simply reacting to the normal `0x0b` snapshot bit. It also believed the aux
    session/status path under `+0x0df4` was ready.
  - Next useful comparison is local replay versus a successful solo Tower trace
    at `0x0027284c` return: record selected-account `+0x128`, `+0x6442`,
    `+0xdf0`, `+0xdf4`, and aux fields `+0x50a8`/`+0x50b0`. If the successful
    trace keeps the aux readiness byte or status struct clear until later, the
    server should focus on which selected-account responses/launch records are
    causing that aux state to mature too early.
- Updated `notes/selected-account-activity-messages.md` with the corrected
  source-of-truth model.
