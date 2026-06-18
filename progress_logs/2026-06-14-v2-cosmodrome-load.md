# 2026-06-14 v2 Cosmodrome load profile

## Goal

Prove the v2 request/response server is not over-specialized for the Tower by
loading a non-Tower destination path. The useful previous capture was the
first-mission/Cosmodrome run:

- `captures/ps3/traffic/20260528-235922/LOG`
- `captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`

The LOG marks `00:57 select titan`, `02:15 first movement`,
`04:05 khvostov picked up`, `08:48 level up`, and `11:50 tower load`.

## Implementation

Added v2 `-destination-profile cosmodrome`, also configurable through
`D1_V2_DESTINATION_PROFILE`. The profile switches the capture-backed fixtures
for bootstrap resources, selected-character resources, pre-director resources,
director selection, post-director resources, activity-prep resources, and early
selected-account activity bursts to the May 28 first-mission capture.

Important profile values:

- Tower director selector: `08fbf5a0f90d10c8cb80f605`
- Cosmodrome director selector: `0889ddb6f00610f4b3a6a406`
- Director peer-setup handle used by both active profiles: `0x01f11b18`
- Local `0x10 -> 0x11` handoff now echoes the request token and writes the
  local activity endpoint as `127.0.0.1:30001`, producing
  `00c800000000000000007f00000100007531` for the zero-token local case.

The Cosmodrome first-mission bootstrap resource must come from May 28 frame
`374` (`0x7b` payload length `17271`). Using the Tower/synthetic bootstrap
caused the client to reject the later Cosmodrome selected-character resource and
send `0xab`/error early.

Cosmodrome selected-account kind `0x30` is silent in the May 28 branch. v2 now
suppresses the synthetic minimal fallback for this kind in the Cosmodrome
profile. This was unit-tested but not live-verified because the second RPCS3
attempt booted the stock `443` EBOOT after a GUI confirmation.

## RPCS3 runs

### Failed bootstrap mix

Trace:
`.d1/runlogs/v2-cosmodrome-fullprofile-20260614-0330/decrypted_bap.jsonl`

The server sent the Tower/synthetic bootstrap resource, then May 28
Cosmodrome selected-character data. The client sent `0xab` and ended in
`porpoise`.

Screenshot:
`.d1/runlogs/v2-cosmodrome-fullprofile-0330-after-fail.png`

### Bootstrap fixed

Trace:
`.d1/runlogs/v2-cosmodrome-bootstrap-20260614-0340/decrypted_bap.jsonl`

The client accepted `0x01f8` and the first `0x02be`, then reached the
first-mission cinematic. Manual `start`/`circle` advanced farther, but the
activity handoff response was wrong:

```text
00c8ac613875000075317f00000100007531
```

The captured endpoint bytes were being written into the echoed request-token
slot, so the activity BAP socket did not open.

Screenshots:

- `.d1/runlogs/v2-cosmodrome-bootstrap-0340-after-30s.png`
- `.d1/runlogs/v2-cosmodrome-bootstrap-0340-after-handoff-close.png`

### Handoff fixed

Trace:
`.d1/runlogs/v2-cosmodrome-handoff-20260614-0403/decrypted_bap.jsonl`

The server sent the correct local `0x11` payload:

```text
00c800000000000000007f00000100007531
```

The activity BAP connection opened on `127.0.0.1:30001` and exchanged
`0x06/0x07` plus early selected-account `0x08/0x09` rows. The run still ended
in `porpoise` after the early activity selected-account stream.

Screenshots:

- `.d1/runlogs/v2-cosmodrome-handoff-0403-after-start.png`
- `.d1/runlogs/v2-cosmodrome-handoff-0403-after-circle-30s.png`
- `.d1/runlogs/v2-cosmodrome-handoff-0403-after-activity-close.png`

### Patched-ELF verification

Trace:
`.d1/runlogs/v2-cosmodrome-verify-20260614-0419/decrypted_bap.jsonl`

Input script:
`tools/input_examples/select_titan_only.yml`

RPCS3 had to be launched with the patched ELF:

```sh
python3 tools/rpcs3ctl.py start --gui --wait-pine 5 --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
```

The GUI then needed the Destiny row double-clicked and, on one attempt, a
Return key to start the selected boot target. A later retry accidentally
accepted RPCS3's "boot another game" confirmation and relaunched the stock row,
which connected to SignOn port `443`; discard that run as emulator-launch
noise.

Results:

- The patched run used SignOn port `8443` and content port `8080`.
- The script reached title, selected the Titan, and entered the first-mission
  cinematic.
- Manual `start`/`circle` advanced through director/handoff.
- Main BAP sent `0x10` and received the corrected `0x11`.
- Activity BAP connected on `127.0.0.1:30001`.
- Final visible result was `baboon` after the activity selected-account stream
  closed.

Screenshots:

- `.d1/runlogs/v2-cosmodrome-verify-20260614-0419-after-02be.png`
- `.d1/runlogs/v2-cosmodrome-verify-20260614-0419-after-skip-wait.png`

Selected-account comparison against May 28:

```text
live:  03 11 25 15 25 30 15 0f 25 15 24 15 0f ...
gold:  03 11 25 15 25 30 25 15 24 15 24 15 24 ...
```

The active blocker is branch-correct activity-session `0x08/0x09` state and
fixture generation. Destination selection, main-session pre-director resources,
post-director resources, and `0x10/0x11` activity handoff are no longer the
blocking layer for this non-Tower profile.

## Verification

```sh
go test ./v2/...
```

Passed after the Cosmodrome profile and selected-account `0x30` suppression
changes.

## Fresh rerun

Run directory:
`.d1/runlogs/v2-cosmodrome-rerun-20260614-verify/`

Server command used `-destination-profile cosmodrome` with the patched 1.24
ELF:

```sh
go run ./v2/cmd/d1-v2-server serve \
  -db .d1/runlogs/v2-cosmodrome-rerun-20260614-verify/server.sqlite \
  -http 127.0.0.1:8080 \
  -https 127.0.0.1:8443 \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 \
  -bap-activity 127.0.0.1:30001 \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -world-udp 127.0.0.1:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir .d1/runlogs/v2-cosmodrome-rerun-20260614-verify \
  -seed tower-solo-gold \
  -destination-profile cosmodrome
```

Input:

- `tools/input_examples/select_titan_only.yml`
- manual skip sequence: `start`, then `circle`

Fresh evidence:

- `flow-select-titan/007-screenshot.png` shows the first-mission ship
  cinematic, proving a non-Tower destination load path.
- `after-activity-close-settled.png` shows the eventual `baboon` after the
  activity stream closes.
- `decrypted_bap.jsonl` shows main-session Cosmodrome Director selection
  `0x2a -> 0x2b`, local handoff `0x10 -> 0x11`, and a second/activity BAP
  connection on `127.0.0.1:30001`.

The activity selected-account sequence still diverges after the shared prefix:

```text
live: 03 11 25 15 25 30 15 0f 25 24 15 15 0f ...
gold: 03 11 25 15 25 30 25 15 24 15 24 15 24 ...
```

Useful diff commands from the rerun:

```sh
python3 tools/diff_bap_traces.py compare \
  captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/v2-cosmodrome-rerun-20260614-verify/decrypted_bap.jsonl \
  --left-label gold-may28 --right-label live-v2 \
  --focus selected --left-conn 1 --right-conn 1
```

```sh
python3 tools/diff_bap_traces.py compare \
  captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/v2-cosmodrome-rerun-20260614-verify/decrypted_bap.jsonl \
  --left-label gold-may28 --right-label live-v2 \
  --focus conn --left-conn 0 --right-conn 0 \
  --start-id 0x2a --start-direction c2s --start-nth 1
```

The main-connection diff confirms the non-Tower Director selector
`0889ddb6f00610f4b3a6a406` and the expected local-only `0x11` endpoint rewrite
from captured `172.97.56.117:30001` to `127.0.0.1:30001`.
