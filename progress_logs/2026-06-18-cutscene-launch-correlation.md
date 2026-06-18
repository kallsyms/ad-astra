# 2026-06-18 Cutscene Launch Correlation Pass

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Moon-unlocked comparison capture:
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
- Moon-unlocked comparison run log:
  `captures/ps3/traffic/20260616-172247/LOG`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`

## Work Performed

- Extracted BAP timelines around the Moon mission launch, the logged cutscene
  start, and the comparison-run cutscene skip.
- Compared the main BAP launch handoff against the activity BAP
  selected-account stream in both runs.
- Checked the non-BAP traffic around the same windows in `traffic.pcap`, plus
  decrypted HTTPS and Demonware sidecars.

## Evidence

Primary run `20260616-161919`:

- Run log: `17:18:54 launch to moon for mission "the dark beyond"` and
  `17:19:25 cutscene`.
- Launch packet sequence:
  - `17:18:54.022` C>S `0x2a` len `29`
  - `17:18:54.044` S>C `0x2b` len `191`
  - `17:18:54.522` C>S `0x10` len `8`
  - `17:18:54.544` S>C `0x11` len `18`
  - `17:18:54.957` C>S activity `0x1e` len `128`
  - `17:18:54.979` S>C activity `0x1f` len `130`
  - `17:18:56.625` C>S selected-account `0x08` inner kind `0x03`
  - `17:18:56.772` S>C selected-account `0x09` inner kinds
    `0x04`, `0x05`, `0x00`, and `0x0b`
- Around the logged cutscene time, the only activity BAP traffic is normal
  selected-account polling:
  - `17:19:21.234` C>S `0x08` inner kind `0x0f`
  - `17:19:21.863` S>C `0x09` inner kind `0x05`, body len `6`
  - `17:19:23.235` C>S `0x08` inner kind `0x0f`
  - `17:19:24.878` S>C `0x09` inner kind `0x05`, body len `6`
  - `17:19:25.237` C>S `0x08` inner kind `0x0f`
  - `17:19:27.240` C>S `0x08` inner kind `0x0f`
- Non-BAP traffic in the launch/cutscene window is not a cutscene trigger:
  after excluding BAP TCP ports `7501` and `30001`, the only nearby traffic is
  PSN/TCP `:5223` keepalive/data at `17:19:02` and `17:19:05` plus a DHCP
  renewal at `17:19:06`. The decrypted Demonware sidecar has no rows, and HTTPS
  is limited to startup SignOn/content-manifest traffic.

Comparison run `20260616-172247`:

- Run log: `17:24:37 launch to mission "the dark beyond" on moon`,
  `17:25:10 cutscene`, and `17:25:23 skip cutscene`.
- Launch packet sequence:
  - `17:24:38.390` C>S `0x2a` len `28`
  - `17:24:38.409` S>C `0x2b` len `190`
  - `17:24:38.891` C>S `0x10` len `8`
  - `17:24:38.909` S>C `0x11` len `18`
  - `17:24:39.324` C>S activity `0x1e` len `128`
  - `17:24:39.348` S>C activity `0x1f` len `130`
  - `17:24:40.893` C>S selected-account `0x08` inner kind `0x03`
  - `17:24:41.034` S>C selected-account `0x09` inner kinds
    `0x04`, `0x05`, `0x00`, and `0x0b`
- Around the logged cutscene time:
  - `17:25:08.972` C>S `0x08` inner kind `0x0f`
  - `17:25:10.628` S>C `0x09` inner kind `0x05`, body len `6`
  - `17:25:10.973` C>S `0x08` inner kind `0x0f`
  - `17:25:12.976` C>S `0x08` inner kind `0x0f`
- Around the logged skip time, traffic changes materially after `17:25:23`:
  selected-account responses include `0x12`, large `0x0b` rows, and client
  requests include `0x24`, `0x15`, `0x20`, `0x19`, and `0x1a`.
- Non-BAP traffic in this comparison window is also not a trigger: after
  excluding BAP TCP ports, the only nearby packets are PSN/TCP `:5223`
  keepalive/data at `17:24:44`, `17:24:46`, `17:24:50`, and `17:25:26`.
  Decrypted Demonware is empty and HTTPS is startup-only.

## Current Interpretation

There is no capture-backed standalone packet at the logged Moon cutscene start
that looks like an explicit "play cutscene" command on BAP, Demonware, HTTPS,
or UDP/TCP outside the BAP activity connection. The common trigger surface is
the earlier activity launch and selected-account setup/state stream. The
post-skip burst is best treated as transition/state catch-up after the cutscene
is skipped, not as the start trigger.

For injection, the next useful experiment is to replay or mutate the
`0x2a/0x2b`, `0x10/0x11`, activity `0x1e/0x1f`, and early selected-account
state set for the Moon activity. Sending a single selected-account keepalive or
small `0x05` row at the cutscene timestamp is unlikely to trigger the fly-in.

## Addendum: Full Timeline Window Recheck

- Re-ran `tools/diff_bap_capture.py timeline` over the raw launch/cutscene
  windows so non-generated BAP frames are visible alongside selected-account
  traffic.
- Primary run:
  - `17:18:54.022..17:18:54.979`: main route select, endpoint handoff, and
    activity connection.
  - `17:18:55.290..17:18:57.677`: activity setup (`0x19/0x1a`,
    `0x06/0x07`, selected-account `0x03`, initial `0x04/0x05/0x00/0x0b`,
    then large activity state rows).
  - `17:18:59.694..17:19:29.242`: mostly selected-account `0x0f`
    keepalives, small `0x05` timing/state rows, and ongoing activity state.
    At the logged `17:19:25` cutscene moment specifically, the only nearby
    traffic is client `0x0f` keepalive at `17:19:25.237` and small `0x05`
    rows at `17:19:24.878` and `17:19:27.878`.
- Comparison run:
  - `17:24:38.390..17:24:39.348`: the same main route select, endpoint
    handoff, and activity connection shape.
  - `17:24:39.658..17:24:42.026`: the same activity setup shape, with
    session-specific hashes and context numbers.
  - `17:24:44.063..17:25:23.035`: mostly selected-account keepalives,
    small `0x05` timing/state rows, and occasional activity state. At the
    logged `17:25:10` cutscene moment, the only nearby frames are a client
    `0x0f` keepalive at `17:25:10.973` and a small `0x05` row at
    `17:25:10.628`.
  - The logged `17:25:23` skip is followed by a clear transition burst:
    selected-account `0x12`, large `0x0b`, and client `0x24/0x15/0x20/0x19`
    requests starting at `17:25:24`.

Current update: the recheck makes the packet-only cutscene trigger hypothesis
weaker. There is no unique cutscene-start frame in either run; the only
distinctive state precedes the cutscene by the activity launch/setup window,
and the skip produces post-cutscene transition traffic after the logged skip.

## Addendum: Existing Replay Surface Audit

- Audited the current cleaned research branch after reverting the exploratory
  destination patch from `main`.
- No dedicated cutscene-trigger handler exists in the local server. The
  available test surface is the generic capture replay path:
  `captureReplaySession.framesForClient` matches live client frames to captured
  timeline frames, `0x2a` subtype-3 launch/status can promote deferred launch
  tail frames, and `0x10/0x11` activity handoff can be delayed behind the
  launch subtype when ordering requires it.
- The replay path already has the endpoint rewrites needed for a local Moon
  launch experiment:
  - `-bap-replay-activity-endpoint` rewrites direct `0x11` handoff payloads at
    bytes `0x0a..0x11` to the local activity TCP endpoint.
  - `-bap-replay-peer-udp-endpoint none` can synthesize/drop Demonware peer
    UDP records in `0x2b` so an arbitrary peer is not required.
  - `-bap-replay-activity-state-udp-endpoint` rewrites captured `0x12d`
    world/peer endpoint fields when such frames are present.
  - The wrapper `tools/ps3_custom_server_capture.py` passes those flags through
    and can override the main replay capture plus activity replay capture with
    `--replay-capture`, `--activity-capture`, and `--activity-connection`.
- Concrete positive experiment shape:
  - Use `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`
    as the primary fixture because it has launch, cutscene start, and an
    observed skip/transition burst.
  - Run the server with that capture as both the main replay and, if needed,
    the activity replay corpus, with the activity endpoint rewritten locally
    and peer UDP disabled.
  - From orbit/Director, launch the same Moon activity and check whether the
    client starts the captured fly-in without any cutscene-time injected
    packet.
- Concrete negative control:
  - Do not add a new arbitrary "send cutscene packet" hook for the observed
    `17:25:10` traffic. The only cutscene-time frames are selected-account
    `0x0f` keepalives and small `0x05` status rows, which are already generic
    polling/status traffic in both captures. Replaying only those frames would
    test a hypothesis the capture evidence now makes weak.
- Current deliverable status: packet-triggered cutscene remains unproven. The
  minimum plausible state set is the launch/handoff/activity selected-account
  setup set, not a standalone packet. A live RPCS3 replay run is still needed
  to turn this into positive or negative visual evidence.

## Addendum: Packet-Only Negative Control Made Reproducible

- Rechecked the generic BAP push path on the cleaned research branch. Hex pushes
  are encrypted and written on the same BAP connection whose trigger fired, but
  the old trigger vocabulary only covered NAT, generated-ack, BAP keepalive, and
  Stage20 generated-request boundaries. The Moon cutscene-time activity stream
  uses selected-account BAP `0x08`/`0x09`, not BAP `0xfa` keepalives.
- Added a generic disabled-by-default trigger form:
  `post-id-<bap-id>`, `post-id-<bap-id>-N`, and
  `post-id-<bap-id>-from-N`. The push hook now also runs after replayed frames
  and before dropping unsupported encrypted BAP ids, so it can be used as a
  precise packet probe without adding a cutscene-specific handler.
- Extracted the comparison-run cutscene-time server frame:

  ```sh
  python3 tools/extract_bap_push_hex.py \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
    --frame-order 459 --id 0x09
  ```

  Output:

  ```text
  -bap-push-mode hex -bap-push-hex 0x9:010000f1376a2e08a50000000500000006000000009780
  ```

- Counted activity-connection BAP `0x08` frames in the same fixture with
  `PYTHONPATH=tools` and `diff_bap_capture.load_frames`: frame order `457`
  (`17:25:08.972`) is index `38`; frame order `461` (`17:25:10.973`) is index
  `39`. Therefore the direct-server negative-control probe is:

  ```sh
  CUTSCENE_STATUS=$(
    python3 tools/extract_bap_push_hex.py \
      captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
      --frame-order 459 --id 0x09 --bare
  )
  # Add these args to a direct d1-server run; the wrapper currently forces
  # -bap-push-mode off.
  -bap-push-mode hex \
  -bap-push-hex "$CUTSCENE_STATUS" \
  -bap-push-trigger post-id-0x08-39
  ```

- Expected result remains negative: this replays only the small selected-account
  `0x05` status row near the logged cutscene time, not the launch/handoff/state
  set that capture evidence points to as the real trigger surface.

## Addendum: Capture Wrapper Push Pass-Through

- Updated `tools/ps3_custom_server_capture.py` so the standard capture/server
  wrapper can run the cutscene packet-only negative control without a bespoke
  direct `d1-server` command. New wrapper flags map to the existing server push
  controls:
  `--bap-push-mode`, `--bap-push-hex`, `--bap-push-trigger`,
  `--bap-push-cadence`, `--bap-push-start-delay`, and `--bap-push-delay`.
- `--bap-push-hex` implies server `-bap-push-mode hex` when the wrapper mode is
  otherwise left at `off`. The resolved push settings are written to
  `capture_metadata.json`.
- Updated `tools/README.md` and the deliverables tracker with the standard
  wrapper shape:

  ```sh
  CUTSCENE_STATUS=$(
    python3 tools/extract_bap_push_hex.py \
      captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
      --frame-order 459 --id 0x09 --bare
  )
  sudo python3 tools/ps3_custom_server_capture.py \
    --listen-ip <server-ip> \
    --interface <ps3-facing-interface> \
    --ps3-ip <ps3-or-rpcs3-ip> \
    --bap-push-hex "$CUTSCENE_STATUS" \
    --bap-push-rewrite-selected-account-token \
    --bap-push-trigger post-id-0x08-39
  ```

## Addendum: Selected-Account Token Rewrite For Packet Probe

- Added `-bap-push-rewrite-selected-account-token` to `d1-server` and
  `--bap-push-rewrite-selected-account-token` to the capture wrapper.
- For BAP `0x09` static pushes, this rewrites the captured selected-account
  service token to the current live activity token before encryption. The Moon
  cutscene packet-only negative control should use this flag so a rejection is
  evidence about the packet/state hypothesis rather than a stale service token.

## Addendum: Direct Moon Fixture Live Attempt Is Invalid

Prepared live run directory:

```text
.d1/runlogs/cutscene-packet-only-20260618/
```

Re-extracted the cutscene-time packet-only control:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --frame-order 459 --id 0x09 --bare
```

Output:

```text
0x9:010000f1376a2e08a50000000500000006000000009780
```

Direct server command used the Moon-unlocked `20260616-172247` capture as both
main replay and activity replay fixture:

```sh
.d1/bin/d1-server-current \
  -bap-tcp 127.0.0.1:10000,127.0.0.1:10001 \
  -bap-advertise 127.0.0.1:10000 \
  -bap-replay-capture captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  -bap-replay-activity-endpoint 127.0.0.1:10001 \
  -bap-replay-activity-capture captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  -bap-replay-activity-connection 1 \
  -bap-replay-peer-udp-endpoint none \
  -bap-replay-activity-state-udp-endpoint none \
  -bap-push-mode hex \
  -bap-push-hex 0x9:010000f1376a2e08a50000000500000006000000009780 \
  -bap-push-rewrite-selected-account-token \
  -bap-push-trigger post-id-0x08-39 \
  -bap-trace-jsonl .d1/runlogs/cutscene-packet-only-20260618/decrypted_bap.jsonl
```

RPCS3 started with the custom build
`.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/bin/rpcs3.app`, Destiny
`NPUB31202`, game version `01.24`.

Result: invalid for the cutscene packet-trigger hypothesis. The client never
reached character select/orbit or the activity BAP connection, so the
`post-id-0x08-39` trigger did not fire and the `0x09` packet was never pushed.
The final screenshot
`.d1/runlogs/cutscene-packet-only-20260618/disconnect-current.png` shows
`weasel`.

Main BAP trace boundary:

```text
04:45:47.961 S>C id=0x7b ctx=2 len=28184 seq=0x1af
04:45:50.630 S>C id=0x7b ctx=3 len=179   seq=0x1b0
04:45:51.389 C>S id=0x0a ctx=17 tok=0x00cd len=3
04:45:51.389 C>S id=0xab ctx=18 len=646
04:45:54.101 C>S id=0x17 ctx=19 len=40
04:45:54.106 S>C id=0x18 ctx=19 len=50
04:45:54.136 C>S id=0x0a ctx=20 tok=0x02be len=2403
04:45:54.136 S>C id=0x0b ctx=20 tok=0x02be len=9
04:45:54.254 disconnect
```

The decoded initial selected-character snapshot is valid and contains the
expected Moon-unlocked quest refs such as `0x98ba`, `0x972c`, and `0x98f3`,
but the direct fixture is not replay-compatible enough to reach the activity
stream. Next cutscene proof needs either a compatible Moon launch replay alias
or a deterministic Moon Director launch path on a replay baseline that reaches
orbit and activity selected-account traffic. This run is not evidence that the
single `0x09` cutscene-time status row can or cannot trigger a fly-in.

Cleanup: the input flow was interrupted, RPCS3 was stopped with
`tools/rpcs3ctl.py stop`, the server was interrupted, `tools/rpcs3ctl.py status`
reported no process, and checked local server ports had no listeners.

## Addendum: Valid Tower-Baseline Packet-Only Negative Control

The direct Moon fixture attempt above was invalid because it disconnected before
activity BAP. A cleaner packet-only negative control keeps the known-compatible
Tower replay baseline and injects only the Moon cutscene-time selected-account
status row into the live activity stream. This tests the strong form of the
packet-trigger hypothesis: whether that standalone packet can trigger an
arbitrary fly-in/cutscene even without the Moon launch/activity state.

Run directory:

```text
.d1/runlogs/cutscene-packet-only-towerbase-20260618/
```

Wrapper command shape:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --dns-port 1053 \
  --no-tcpdump \
  --no-timestamped-out-dir \
  --out-dir .d1/runlogs/cutscene-packet-only-towerbase-20260618 \
  --http-port 8080 \
  --https-port 8443 \
  --bap-port 10000 \
  --activity-port 30001 \
  --lobby-port 3074 \
  --stun-ports 3478,3074,3075 \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags \
  --bap-push-hex 0x9:010000f1376a2e08a50000000500000006000000009780 \
  --bap-push-rewrite-selected-account-token \
  --bap-push-trigger post-id-0x08-39 \
  --server-arg=-bap-replay-activity-selected-account-release-responding-24-after-polls \
  --server-arg 10 \
  --server-arg=-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls \
  --server-arg 4
```

The deterministic flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed from title
screen through Tower launch. SignOn, content manifest, main BAP, and activity
BAP all opened successfully. The activity connection was
`127.0.0.1:55687`.

Result:

- At `06:41:37.833`, live selected-account `0x08` context `39` arrived.
- At `06:41:41.780`, after live context `41`, the push plan was built for one
  BAP `0x09` selected-account row, len `23`.
- The pushed payload had its selected-account token rewritten from captured
  `0000f1376a2e08a5` to live `0000f1376a2dc728`.
- The encrypted push was sent successfully at line `430`:
  `payload_tail=c7280000000500000006000000009780`.
- The activity session summary reported
  `pushes_sent="#1:bap=0x9(selected-account)/len=23"`,
  `push_index=1`, and `push_count=1`.

Visual result:

- Screenshot before the push window:
  `.d1/runlogs/cutscene-packet-only-towerbase-20260618/current-after-injection-window.png`
  shows the normal ship/loading scene.
- Screenshot after the push:
  `.d1/runlogs/cutscene-packet-only-towerbase-20260618/current-after-trigger.png`
  shows `porpoise`.
- There was no Moon fly-in, no arbitrary cutscene start, and no visible
  cutscene transition after the standalone cutscene-time `0x05` status row.

Interpretation: this is a valid negative for the single-packet trigger
hypothesis. It does not disprove a launch/state-driven Moon fly-in, because the
run intentionally did not replay the Moon `0x2a/0x2b`, `0x10/0x11`, activity
setup, or Moon selected-account state set. The remaining cutscene work should
focus on a compatible Moon launch/activity replay or state mutation, not on
standalone cutscene-time `0x09` status injection.

Cleanup: RPCS3 was stopped, the wrapper/server was interrupted, and
`tools/rpcs3ctl.py status` reported no running RPCS3 process.

## Addendum: Moon Launch Payload Repeatability And Safer Fixture Shape

Rechecked the exact Moon launch payloads in both independent Moon fly-in runs
with:

```sh
python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --start 17:24:38 --end 17:24:39 --payloads

python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:18:53.8 --end 17:18:54.7 --payloads
```

The comparison run launch sequence is:

- `17:24:38.390` C>S `0x2a`, len `28`, payload
  `080210041895d1acb3d2dbc6a4335a0c08a4e2dee90d10f4b3a6a406`.
- `17:24:38.409` S>C `0x2b`, len `190`.
- `17:24:38.891` C>S `0x10`, len `8`.
- `17:24:38.909` S>C `0x11`, len `18`.

The primary run launch sequence is:

- `17:18:54.022` C>S `0x2a`, len `29`, payload
  `0802100418e7dd94aeeedb82d4e3015a0c08a4e2dee90d10f4b3a6a406`.
- `17:18:54.044` S>C `0x2b`, len `191`.
- `17:18:54.522` C>S `0x10`, len `8`.
- `17:18:54.544` S>C `0x11`, len `18`.

Direct byte comparison of just the two Moon `0x2a`/`0x2b` payload pairs shows:

- Both `0x2a` launch requests share prefix `0802100418`.
- Both `0x2a` launch requests share stable suffix
  `0c08a4e2dee90d10f4b3a6a406` after run-specific route/session bytes.
- Both `0x2b` launch responses differ in the same early route/session area,
  but share a 176-byte tail beginning
  `22ad010a190899a293e7091006181e200...` and ending with the same repeated
  `...3894fae7d50f` coordinate/activity records.

This makes the launch metadata/state bundle a concrete target for the remaining
cutscene work. It also makes the cutscene-time standalone status row weaker:
the repeated, activity-specific material is at launch, not at `17:19:25` or
`17:25:10`.

Also checked the connection boundary for the compact Moon-unlocked fixture:

```sh
python3 tools/diff_bap_traces.py summary \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl
```

Result:

- `conn0`: main BAP, 139 frames, `17:23:51.942..17:26:20.679`.
- `conn1`: activity BAP, 181 frames, 175 selected-account events,
  `17:24:39.324..17:25:35.523`.

Generated the candidate local wrapper/server shape for a safer future live run
that keeps a compatible main/orbit replay baseline and uses the Moon capture
only for activity:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --no-tcpdump \
  --replay-capture tower-solo-gold \
  --activity-capture captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --activity-connection 1 \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags \
  --print-server-command
```

The resulting server command includes `-bap-replay-activity-capture
captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl` and
`-bap-replay-activity-connection 1`, plus local activity endpoint rewrite,
peer UDP disabled, activity-state endpoint disabled, and the compatibility
profile's selected-account flags.

This command was not executed as a live cutscene proof in this pass. It still
needs either a deterministic Moon Director launch path on a compatible
Moon-unlocked main state, or a proper Moon-unlocked main replay alias that does
not hit the all-`20260616-172247` direct-fixture `weasel` boundary.

## Addendum: Subtype-4 Launch Selection Contrast

Added `tools/analyze_bap_activity_launches.py` to parse the protobuf-like
`0x2a/0x2b` director/activity selection envelope and summarize the nested
field-11 request body plus paired `0x2b` response state:

```sh
python3 tools/analyze_bap_activity_launches.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl
```

Important rows from `20260616-161919`:

| LOG event | BAP time | Request selection | `0x2b` state hash | Activity handoff |
| --- | --- | --- | --- | --- |
| Tower launch, `16:24:13` | `16:24:14.575` | `f1=0xfbf5a0f90d`, `f2=0xc8cb80f605` | `d3e69c9f` | no `0x1e` within 3s |
| Old Russia/Earth, `16:29:17` | `16:29:17.233` | `f1=0xc395f3cf0b`, `f2=0xf4b3a6a406` | `465a24eb` | `16:29:18.167`, conn `2` |
| The Dark Within, `16:44:04` | `16:44:02.387` | `f1=0xc295f3cf0b`, `f2=0xf4b3a6a406` | `465a24eb` | `16:44:03.322`, conn `9` |
| Moon/The Dark Beyond, `17:18:54` | `17:18:54.022` | `f1=0xa4e2dee90d`, `f2=0xf4b3a6a406` | `465a24eb` | `17:18:54.957`, conn `23` |

The independent Moon-unlocked comparison run `20260616-172247` has the same
Moon selection tuple at launch:

```text
17:24:38.390 0x2a subtype=4 selection f1=0xa4e2dee90d f2=0xf4b3a6a406
17:24:38.409 0x2b state_sha=465a24eb
17:24:39.324 activity 0x1e conn=1
```

Interpretation: the Moon launch request selection body is now a concrete
destination discriminator. The earlier observation that both Moon launches
share a large `0x2b` response tail is still true, but that response state is
not Moon-specific: Old Russia/Earth and The Dark Within launches in the same
primary capture share `state_sha=465a24eb`. Future cutscene tests should
therefore target the subtype-4 request selection tuple
`a4e2dee90d/f4b3a6a406` plus subsequent activity selected-account state, not a
generic subtype-4 response body alone.
