# Moon Solo-Authority Replay Resume

Date: 2026-08-14

## Goal

Resume destination-load work with a Moon capture where the captured console is
the activity authority, compare it with Tower and the peer-hosted Venus load,
and build a server-driven Moon replay without a destination-selection ELF
patch.

## Corrected Starting Point

The prior `-activity-key 0x07c2bdb2` experiment did not select
`patrol_plains_com01`. It changed five late selected-account membership rows,
but every earlier destination-bearing surface remained Ishtar-native:

- Director subtype-4 request/response;
- selected-character launch resources;
- service locator;
- primary/world/mission-host activity topology;
- Director peer reservation and bdDTLS corpus; and
- opened activity packages.

The user's later clean render identified the transient scene as Venus. The old
claim that arbitrary activity selection was proven is withdrawn. The projected
key is server-writable membership metadata, but changing it alone is not
sufficient to choose world content or a slice set.

## Moon Host Capture Selection

The clean source is `captures/ps3/traffic/20260616-172247`:

- LOG: Titan selected at `17:24:03`, The Dark Beyond launched at `17:24:37`,
  cutscene at `17:25:10`, skipped at `17:25:23`, manual return to orbit at
  `17:25:35`.
- Launch window `17:24:20..17:25:40`: 406 pcap packets, all TCP.
- One activity BAP session, `conn=1`, beginning at `17:24:39.324`.
- No peer/world UDP and no second or third activity socket.

The longer independent corpus `captures/ps3/traffic/20260616-161919` shows the
same Moon selector and a TCP-only launch window (apart from DHCP). These are
strong, independent indicators that the captured console is the solo/local
activity authority rather than joining another console.

Selected-account authority/abdication rows still occur. They are entity-slot
authority transitions inside the one activity session and should not be
mistaken for evidence of a remote console host.

## Tower / Moon / Venus Launch Comparison

`tools/analyze_bap_activity_launches.py` gives:

| Launch | selector field 1 | selector field 2 | response-state SHA | activity topology |
| --- | --- | --- | --- | --- |
| Tower solo | `0xfbf5a0f90d` | `0xc8cb80f605` | `d3e69c9f` | one activity TCP, no peer UDP |
| Moon/The Dark Beyond | `0xa4e2dee90d` | `0xf4b3a6a406` | `465a24eb` | one activity TCP, no peer UDP |
| Venus/Ishtar | `0xcbfc95d50c` | `0xf4b3a6a406` | `465a24eb` | primary + world + mission-host TCP and peer bdDTLS UDP |

Moon request frame `245` carries raw selector
`08a4e2dee90d10f4b3a6a406`; response frame `246` is 190 bytes. The activity
service locator is
`Tue_06162026_123249_718304@x64@tiger.service@N15C04VM0431`.

Meaning:

- Selector field 1 is the strongest exact activity/destination discriminator
  seen here.
- Field 2 plus the response state appears to select a broader world/story
  launch family shared by Moon and Venus.
- Content selection and host topology are separate axes. Moon is content-flow
  adjacent to Venus but authority/topology adjacent to solo Tower.
- The previous v2 rule, “any non-Tower selector means Venus world mission,”
  collapsed these axes and was incorrect.

## Server Implementation

The v2 server now:

- defines capture source `20260616-172247` and a Moon subtype-4 fixture at
  frame `246`;
- recognizes the exact Moon selector independently from Tower and Venus;
- records `moonMissionSelected` separately from `worldMissionSelected`;
- projects the captured Moon service locator to the activity session; and
- deliberately leaves the Venus secondary-world, mission-host, peer
  reservation, application-challenge, and bdDTLS branches disabled for Moon.

The existing `moon_full_companions` destination projection already maps the
Tower pre/post-Director and four activity-prep fixture names onto Moon capture
frames. A new diagnostic `-bap-activity external` mode leaves the default
`127.0.0.1:30001` handoff advertised but does not bind the v2 activity
listener. This allows the established capture replayer to own that port and
replay Moon activity `conn=1` while v2 supplies the compatible login/orbit and
Moon Director state.

The intended two-server shape is:

```sh
.d1/bin/d1-v2-server-moon serve \
  -db .d1/runlogs/<run>/server.sqlite \
  -http 127.0.0.1:8080 -https 127.0.0.1:8443 \
  -cert /Users/nickgregory/dev/d1/.d1/certs/capture-local/signon-wildcard.crt \
  -key /Users/nickgregory/dev/d1/.d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 -bap-activity external \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir .d1/runlogs/<run>/traces -seed tower-solo-gold

.d1/bin/d1-server-moon-activity \
  -http 127.0.0.1:18080 -no-https -no-stun -no-lobby \
  -bap-tcp 127.0.0.1:30001 \
  -bap-replay-capture tower-solo-gold \
  -bap-replay-activity-endpoint 127.0.0.1:30001 \
  -bap-replay-activity-capture \
    captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  -bap-replay-activity-connection 1 \
  -bap-replay-peer-udp-endpoint none \
  -bap-replay-activity-state-udp-endpoint none
```

Before login, persist:

```json
{"character_id":"titan-light8","destination":"moon","projection_mode":"moon_full_companions"}
```

The test ELF was
`EBOOT.1.24.signon8443.signedmanifest.elf`. It has the existing SignOn/manifest
compatibility only; no activity, selector, slice, or destination-force patch
was used.

## Verification

Added tests verify:

- the Moon fixture source/frame/subtype/length;
- registry propagation of Moon selection and the Moon service locator;
- Moon does not activate the Venus world-mission flag; and
- an exact Moon subtype-4 request receives the captured Moon response with its
  live token projected.

`go test ./...` passed after implementation.

## Live Attempt And Environment Boundary

Run directories:

- `.d1/runlogs/moon-dark-beyond-hybrid-20260814/`
- `.d1/runlogs/moon-dark-beyond-hybrid2-20260814/`

The local network setup initially lacked the loopback aliases needed by the
documented STUN split. After adding `127.0.0.2` and the adjacent alternate
response address `127.0.0.3`, and setting RPCS3 `Bind address=127.0.0.1`, the
client completed both SignOn NAT probes:

```text
primary:   local 127.0.0.2:3074 -> client 127.0.0.1:3074
alternate: source 127.0.0.3:3074 -> client 127.0.0.1:3074
```

The current macOS execution session has no logged-in display server
(`/dev/console` owner was `root`, launch domain `Background`). Normal RPCS3
aborted with `Cannot create window: no screens available`. Null-renderer
headless mode reached NAT keepalives and accepted PINE remote-pad state, but
Destiny did not advance through the title UI to SignOn/BAP. A marker-gated
headless-Vulkan diagnostic reached MoltenVK but confirmed that the headless
application lacks the GUI frame/surface callbacks required by `VKGSRender`;
it was removed, its marker was disabled, and the custom RPCS3 baseline was
rebuilt. Consequently this pass produced no Moon activity connection and is
neither a positive nor a negative protocol verdict.

## Next Live Step

With an active macOS desktop session:

1. Start the two listeners above and persist `moon_full_companions`.
2. Boot the signed-manifest ELF with the custom RPCS3 build through
   `tools/rpcs3ctl.py`.
3. Select the Titan, open the Moon Director detail, and launch The Dark Beyond.
4. Confirm main BAP sends selector `08a4e2dee90d10f4b3a6a406` and receives the
   Moon frame-246 state.
5. Confirm exactly one activity TCP session reaches Moon selected-account setup
   and that no peer/world UDP starts.
6. Compare the first live selected-account divergence with Moon `conn=1` before
   enabling any replay compatibility flags.

## Addendum: Live Moon Load Proven (2026-08-14)

The display boundary above was overcome with a marker-gated headless Vulkan
surface in the custom RPCS3 build. Simulated PSN also needed a parser-valid
synthetic NP ticket so the unmodified SignOn request path could proceed. These
are emulator/environment compatibility changes, not Destiny destination
patches. The game booted
`EBOOT.1.24.signon8443.signedmanifest.elf`; it contains the established local
SignOn/manifest compatibility only.

Three live comparisons isolated the activity-state requirements:

1. With ordinary `request-spans` selected-account rewriting, the local client
   diverged after `03 11 25` into `0x0c/0x0d` peer reservation and repeated
   `0x0f`, then returned `baboon`. Copying the captured console identity made
   the local client act like a joiner even though the Moon capture has no peer.
2. With `request-spans-zero-identity` and silent activity probes, `0x0c/0x0d`
   disappeared and the client followed the solo-authority path through `0x24`
   membership acknowledgements. A genuine Moon fly-in rendered, but the run
   lacked the activity `0x30` transition and eventually exhausted the replay.
3. The retail main trace publishes four Moon activity-prep `0x7b` rows after
   selection (capture orders `308/309/311/313`, contexts `12..15`, lengths
   `44/89/71/49`, +3.143..+3.330 seconds). With v2's activity listener external,
   the activity heartbeat could not trigger the normal registry hook. v2 now
   schedules this one-shot batch 3.1 seconds after recognizing the exact Moon
   selector. Live rows landed at +3.216 seconds, and a repeat landed at +3.128
   seconds. The activity client immediately restored kind `0x30`.

The primary activity connection in the prep-fixed run contained 123 total
frames and 67 client selected-account requests. Its kind sequence began:

```text
03 11 25 15 25 15 30 0f ... 25 24 15 15 24 15 24 ...
11 20 11 15 15 24 11 15 24 06 24 ... 06 12 ... 25 ... 2f ... 12
```

RPCS3 reached the captured Moon fly-in/cinematic path. The finite activity
capture later exhausted and retry connections ended in `weasel`; this is not a
stable gameplay replay, but the requested Moon destination load is proven. A
second launch in the same server session produced the clearest lunar frame at
about eight seconds, showing the ship over cratered Moon terrain.

Durable evidence:

- `captures/rpcs3/moon/20260814-dark-beyond-local-authority/moon-flyin.png`
  (SHA-256 `3ac65139863276d510b3e12f5bbe83e131e47b2287cd00a5952f544c80f7b689`)
- `captures/rpcs3/moon/20260814-dark-beyond-local-authority/dark-beyond-launch-card.png`
  (SHA-256 `9184e1ef2bf5b1ed809040a9825bd718c87317821055502def92f9c9b5fdef17`)
- `captures/rpcs3/moon/20260814-dark-beyond-local-authority/main-bap.jsonl`
  (SHA-256 `9733de4385d9288aac008f42ecc9b4e45f806cd8dce6955374faac90f8facd19`)
- `captures/rpcs3/moon/20260814-dark-beyond-local-authority/activity-bap.jsonl`
  (SHA-256 `4236b675b420b3d14451876bd255a77311ec1c7ae4233f416798d870d5f46417`)

The traces contain two launches. Main frames `129/130` and `277/278` are the
exact Moon `0x2a/0x2b` exchanges. Each is followed by post-selection resources
at contexts `9..11` and the scheduled prep resources at contexts `12..15`.
Activity connection `0` is the prep-fixed primary run; later connections are
capture exhaustion/retry or the second visual-evidence launch.

### Meaning For Destination Control

Tower, Moon, and Venus use the same top-level launch grammar:
`0x2a/0x2b`, resource publication, `0x10/0x11` handoff, then activity
`0x1e/0x1f` and `0x08/0x09` selected-account traffic. They are not wholly
different packet protocols. What differs is the coherent state selected at
each layer:

- exact subtype-4 selector and resource family: destination/activity content;
- selected-account identity and authority rows: local host versus joiner;
- number and role of activity sockets plus peer bdDTLS: instance topology; and
- timed main-BAP activity-prep resources: cross-session world-init progress.

Moon is the useful counterexample: it shares Venus's field-2 and `0x2b` state
family but Tower's one-TCP/no-peer topology. This proves that response-state
family is not the destination by itself and that non-Tower does not imply a
peer-hosted world. It also proves that a release activity already registered in
the client can be selected and loaded entirely by coherent server state. Truly
arbitrary `activity + slice_set` control remains unproven: the requested
activity/slice must exist in installed manifest/package data, and its selector
plus all destination-bearing resources and activity state must be identified.
The `-activity-key` mutation alone cannot do that.
