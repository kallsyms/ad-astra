# Director Replay Alignment Notes - 2026-05-29

This note records observed BAP replay ordering failures around character select
and Director load. It is intentionally a progress log, not a source-of-truth
packet map.

Primary capture reference:

- `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl`

Runtime references from the debugging session:

- `.d1/runlogs/server-current-director-repro4.log`
- `.d1/runlogs/server-current-director-repro5.log`
- `.d1/runlogs/server-current-director-repro6.log`
- `.d1/runlogs/repro5-after-select.png`
- `.d1/runlogs/repro6-after-select-8s.png`
- `.d1/runlogs/repro6-after-set-destination.png`

## Post-Select 0x20 / 0x0068 / 0x12 Cluster

Captured PS3 order:

1. Client `0x20` (`unknown-20-request`), empty payload, captured context `18`.
2. Client `0x0a` (`generated-completion-request`) token `0x0068`, captured context `19`.
3. Client `0x12` (`unknown-12-request`) payload `004c5486fb7e3c00`, captured context `20`.
4. Server `0x21` (`unknown-21-status`) for `0x20`, context `18`.
5. Server `0x7b` (`record-list`) context `8`, 61 byte payload.
6. Server `0x0b` (`generated-completion-response`) for token `0x0068`, context `19`.
7. Server `0x13` (`unknown-13-status`) for `0x12`, context `20`.

Observed RPCS3 live order in `server-current-director-repro4.log`:

1. Client `0x20`, live context `20`.
2. Client `0x12`, live context `21`.
3. Client `0x0a` token `0x0068`, live context `22`.

Observed failure mode before order-tolerant handling:

- Replay matched `0x20` and deferred it.
- Replay matched live `0x12` by searching forward over the captured `0x0068`.
- Server sent `0x21`, `0x7b`, and `0x13`.
- The captured `0x0b` response for `0x0068` was dropped because there was no live-context rewrite for captured context `19` yet.
- When the live `0x0068` arrived afterward, replay missed it.
- On screen, Director UI shell partially appeared, including the destinations button, but the background did not fully load. The game showed persistent "contacting Destiny servers" and eventually disconnected with `weasel`.

Working hypothesis:

- `0x0068` looks like a small generated-completion/state ack in the Director-load handoff. Missing its `0x0b` response does not immediately kill the BAP session, but leaves the client polling or waiting on a state transition after the Director shell starts.

## Earlier 0x20 Context-Shift Failure

Observed before allowing empty `0x20` context shifts:

- Captured `0x20` context was `18`, but live contexts shifted later.
- Because `0x20` has an empty payload, strict context matching caused replay to miss it.
- The following `0x0068` / `0x12` cluster could not align correctly.
- Behavior was an immediate post-selection disconnect before meaningful Director progress.

Working hypothesis:

- `0x20` is part of the same Director transition cluster and must tolerate live context drift, similar to keepalive-style empty requests.

## Later 0x02be / 0x0c / 0xab Boundary

Captured PS3 order after identity lookup and character select:

1. Client `0x17` identity-key lookup.
2. Server `0x18` identity-key status.
3. Client `0x0c` ack request, captured context `15`.
4. Client `0x0c` ack request, captured context `16`.
5. Server `0x0d` for context `15`.
6. Server `0x0d` for context `16`.
7. Server `0x7b` context `4`.
8. Server `0x7b` context `5`.
9. Client `0x0a` token `0x02be`, captured context `17`.
10. Server `0x7b` context `6`.
11. Server `0x7b` context `7`.
12. Server `0x0b` for `0x02be`, context `17`.

Observed RPCS3 live order in `server-current-director-repro5.log`:

1. Client `0x17` identity-key lookup, live context `15`.
2. Server synthetic `0x18` sent and replay consumed the captured lookup.
3. Client `0x0a` token `0x02be`, live context `16`.
4. Client `0x0c`, live context `17`.
5. Client `0x0c`, live context `18`.

Observed behavior:

- Replay answered the live `0x02be` immediately, sending captured `0x7b` contexts `6` and `7`, then `0x0b`.
- The captured order expects the two `0x0d` ack responses and `0x7b` contexts `4` and `5` before that `0x02be` response group.
- The game reached the Director background/star-map render more completely than the previous run, but then sent a dynamic client `0xab` with protobuf-like payload including repeated `NO CONNECTION` strings and local endpoint/status data.
- Replay missed this later `0xab`.
- The client disconnected shortly afterward and the screen showed error code `porpoise`.

Working hypothesis:

- The `0x02be` generated request after identity lookup should be deferred if the captured timeline still has pending `0x0c` ack requests ahead of it. Sending its response group too early appears to corrupt the Director-load state progression.
- The later `0xab` is probably a client status/container report rather than a direct request needing a server response. Its `NO CONNECTION` fields may be a symptom of the earlier out-of-order replay, not the root packet that needs handling.

Implemented fix:

- When a live `0x02be` generated-completion request searches forward over captured `0x0c` ack requests, replay now defers the matched `0x02be` response group and appends it behind the queued `0x0c` responses. This preserves the captured server order:
  - `0x0d`
  - `0x0d`
  - `0x7b`
  - `0x7b`
  - delayed `0x02be` `0x7b`
  - delayed `0x02be` `0x7b`
  - delayed `0x02be` `0x0b`

## Repro6 Director Milestone

Run:

- Server log: `.d1/runlogs/server-current-director-repro6.log`
- Flow log/output directory: `.d1/runlogs/flow-select-titan-repro6/`
- Initial Director screenshot: `.d1/runlogs/repro6-after-select-8s.png`
- Set Destination screenshot: `.d1/runlogs/repro6-after-set-destination.png`

Result:

- Automated Titan selection completed successfully.
- The post-identity `0x02be` response was deferred until after the two pending `0x0c` ack responses, matching the PS3 capture ordering.
- The later Director transition cluster matched in captured order:
  - live `0x20` context `19`
  - live `0x0068` context `20`
  - live `0x12` context `21`
  - replay sent `0x21` context `19`
  - replay sent `0x7b` context `8`
  - replay sent `0x0b` context `20`
  - replay sent `0x13` context `21`
- The game reached the Director shell and stayed there for about a minute before "Contacting Destiny Servers..." messages appeared.
- The Director shell included the visible player tile and "Set Destination" affordance. Cross on "Set Destination" opened its hover/selection panel instead of immediately disconnecting.
- User manually selected Tower and clicked Launch while intermittent "Contacting Destiny Servers..." messages were present.
- Launch progressed past the Director selection UI but eventually disconnected with `weasel`.

Updated boundary:

- The server can now replay far enough for a basic Director demo and destination selection interaction.
- The remaining blocker is no longer the immediate character-select to Director handoff. The next boundary is the state required after destination selection / activity launch, likely the next generated-completion or activity/session bootstrap sequence after the currently captured Director-idle replay tail is exhausted.
- `server-current-director-repro6.log` shows a later repeated `0x02be` poll at live context `39` missed replay (`bap 0x0a response disabled`) after the captured repeated Director-idle tail was consumed. That may be harmless during idle but is a useful marker for when the current replay data stops covering live behavior.

## Useful Packet Interpretation Clues

- `0x0a` / `0x0b` generated-completion pairs are token-keyed. Token `0x0068` is small and appears in the Director transition cluster; token `0x02be` is large and appears in repeated generated-completion exchanges.
- `0x0c` / `0x0d` ack pairs gate following `0x7b` record-list pushes in the captured ordering.
- `0x20` / `0x21` participates in the Director transition cluster and has an empty request payload.
- `0x12` / `0x13` follows the `0x0068` completion in the PS3 capture and carries payload `004c5486fb7e3c00` in this path.
- Client `0xab` payloads are protobuf-like status/container messages. They can be observed in successful PS3 captures without direct server responses, so a live `0xab` miss should be interpreted in context rather than assumed to be the primary missing response.

## Repeated 0x02be Status Fallback

Run:

- Server build: `.d1/bin/d1-server-current`
- Flow output: `.d1/runlogs/flow-repeat-02be-status-20260529-2310/`
- Director shell screenshot: `.d1/runlogs/repeat-02be-after-first-fallback.png`
- Successful destination-map screenshot: `.d1/runlogs/repeat-02be-after-set-destination-select.png`

Result:

- After the captured post-Director `0x02be` exchange was consumed, live RPCS3 kept polling with the same large `0x02be` generated-completion request.
- Previous behavior missed those repeated polls after the replay tail was exhausted and eventually dropped back to title.
- The replay session now remembers the last successful `0x02be` `0x0b` status payload and, when the capture has no later matching `0x02be`, repeats only that `0x0b` status with the live context.
- This avoided the previous repeated-poll miss at live contexts `42`, `52`, and `62`.
- The top-level Director shell still initially renders with a mostly black background, but selecting "Set Destination" now reaches the proper Solar System map with Earth/Tower visible.
