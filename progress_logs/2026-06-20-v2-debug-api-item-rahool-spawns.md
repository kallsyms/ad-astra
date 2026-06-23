# 2026-06-20 V2 Debug API, Item, Rahool, And Spawn Research

## Runtime Capture-Read Audit

Started from the revised deliverables tracker in
`notes/v2-debug-api-tower-items-spawns-deliverables.md`.

Findings:

- The v2 debug REST surface is small: `GET /debug/health`,
  `/debug/sessions`, `/debug/accounts`, `/debug/characters`, `/debug/items`,
  and generic `POST /debug/events`.
- `v2/internal/debugapi/server.go` does not directly read pcap or decrypted BAP
  capture files.
- `POST /debug/events` persists `grant_item`, `equip_item`, and `move_item`
  mutations before dispatching to BAP sessions.
- BAP debug event types `raw_bap`, `selected_account_response`, `app_wrapper`,
  and `set_activity_state` are built from request JSON bytes.
- The live packet-send path still has runtime capture reads through fixture
  helpers:
  `LoadNamedResourceFixture` / `loadResourceFixtureFromCapture`,
  `LoadSelectedAccountBurstFixture`,
  `LoadGeneratedResponseFixtureForOrdinal` plus create/warlock generated
  helpers, `LoadDirectorActivityStatusFixture`, `LoadRetailPrefaceFixture`,
  and `LoadActivityStateFixture`.
- Because `grant_item`, `equip_item`, `move_item`, and template
  `inventory_resource` dispatch through `pushCharacterInventory`, and that
  calls `ProjectCharacterInventory` with fixture use enabled by default, those
  flows still source resource-list packet bodies from tracked
  `decrypted_bap.jsonl` at runtime.

Tracker update:

- Checked off only the audit deliverable.
- Left the replacement/embedding constraint open because these runtime fixture
  reads still need to be removed or explicitly embedded before new debug
  features are considered clean.

## Item Acquisition And Rahool Windows

Anchored analysis to the human LOG in
`captures/ps3/traffic/20260616-161919/LOG`:

- `16:36:54` encrypted engram pickup.
- `16:37:28` mission rewards shown.
- `16:38:18` rewards reportedly shown as received after continuing.
- `17:12:30` talk to Rahool.
- `17:12:40` accept glimmer.
- `17:12:49` decrypt engram.
- `17:17:50` use Sterling Treasure mystery bag.

Commands used:

```sh
python3 tools/diff_bap_capture.py timeline captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 16:36:40 --end 16:38:35
python3 tools/diff_bap_capture.py timeline captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:12:20 --end 17:13:05
python3 tools/diff_bap_capture.py timeline captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:17:35 --end 17:18:15
python3 tools/diff_bap_capture.py timeline captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:12:34 --end 17:12:51 --payloads
python3 tools/analyze_inventory_lifecycle.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:12:30 --end 17:13:05
python3 tools/summarize_runtime_rows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --key 0x60000019d5b19ad0 --key 0x60000019d5b179f9 --key 0x60000019d5b180f4 --key 0x60000019d5a3ede0 --key 0x60000019d5b18807 --show-hex
```

Item acquisition facts:

- The already proven Sterling acquisition bundle is still the strongest
  concrete item-admission shape for `/debug/item_received`: main BAP `0x7b`,
  p4 parent `0x4000000007bad13f`, selected-character `0xeb4b8439` child, and
  matching runtime `0x0eb6ac38` child.
- The reusable fixture is June 16 frame order `85773`, context `755`,
  captured p4 sequence `0x18b`: selected slot `59`, kind `0x954b`, key
  `0x60000019d5b18807`, metadata `1,109,-`; runtime row len `155` and kind
  `0x954b`.
- Prior live runs in `progress_logs/2026-06-18-inventory-selected-ref-seen.md`
  proved this bundle is accepted, changes Materials `4/20 -> 5/20`, and makes
  the inserted `YELLOW CHROMA` stack hoverable.
- The exact transient "item received" toast/feed trigger remains separate.
  The mission reward display noted around `16:38:18` did not have a new
  matching main-BAP item push in the tight packet window; it may be client-side
  presentation of earlier reward state.

Rahool facts:

- `17:12:38.275` main BAP generated request token `0x0385`, payload
  `03859180c6800000003518f33a80`, likely maps to the logged glimmer/vendor
  reward acceptance. Its response is p4 context `688` with `0xb5df2907` and
  `0xeb4b8439`, but no new runtime item child.
- `17:12:47.217` main BAP generated request token `0x0385`, payload
  `0385918071800000003518f33e80`, is the best decryption request. The response
  at `17:12:47.245` is p4 context `690`, sequence `0x15f`, then generated
  status `00c8 0385`.
- Context `690` tombstones the prior engram runtime key
  `0x60000019d5b19ad0` by sending `0x0eb6ac38` len `0`. That engram was
  created at `16:36:47.338`, context `108`, kind `0x87af`, len `155`.
- The same context creates decrypted runtime key `0x60000019d5b179f9`, kind
  `0x8149`, len `155`; selected-character `0xeb4b8439` decodes as slot `74`,
  kind `0x8149`, key `0x60000019d5b179f9`, metadata `-,91,-`.
- `17:12:49.020` selected-account request kind `0x25`, body len `1311`,
  trailer `011c9dc5`, follows the main-BAP mutation and is currently a
  vendor/UI refresh/report candidate rather than the primary decryption
  request.

Tracker update:

- Checked the four Rahool discovery/state-transition boxes.
- Left the v2 constructible decryption response path open.

## Enemy Spawn / Encounter Packet Pass

Added two compact window analyzers so the spawn/encounter search can be rerun
without manually scrolling selected-account timelines:

- `tools/summarize_bap_windows.py`: decoded BAP ids, generated tokens,
  selected-account request/response kinds, and `0x7b` resource-list children.
- `tools/summarize_pcap_windows.py`: raw pcap IPv4 TCP/UDP conversations over
  matching local-clock windows, implemented with stdlib pcap parsing because
  this `tshark` build did not cooperate with timestamp display filters.

Verification:

```sh
python3 -m py_compile tools/summarize_bap_windows.py
python3 -m py_compile tools/summarize_pcap_windows.py
```

Main BAP window command:

```sh
python3 tools/summarize_bap_windows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --examples 1
```

Default windows analyzed:

- `16:30:00..16:31:10` Restoration load/new quest step.
- `16:33:15..16:33:45` darkness-zone entry.
- `16:36:40..16:37:05` engram pickup/end mission.
- `16:53:05..16:53:40` "super charged" help notification.
- `16:54:40..16:55:05` sparrow acquisition.
- `16:56:15..16:56:50` death/respawn.
- `17:06:15..17:06:50` activity rewards.

Extra BAP windows:

```sh
python3 tools/summarize_bap_windows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --examples 1 --window dark_within_launch=16:44:00..16:44:30 --window mission_mid=16:48:30..16:49:15 --window moon_unlock_orbit=17:08:30..17:09:10 --window moon_cutscene_launch=17:18:50..17:19:35
```

BAP findings:

- No discrete server-to-client BAP packet family emerged as a spawn-wave
  command.
- The same selected-account families recur across story load, darkness-zone,
  mid-mission, death/respawn, reward, and cutscene-adjacent windows:
  `0x09` kind `0x05` (`sensor_auth_update`), `0x0b`
  (`replicate_membership`), `0x01`/`0x02` global/world activity state, plus
  client `0x08` kinds `0x06`, `0x12`, `0x15`, `0x24`, `0x25`, and `0x2f`.
- The largest plausible server-side candidates are still generic activity
  state rows: large `sensor_auth_update` and `replicate_membership` bodies
  during activity join/phase changes. They are not unique to combat or spawn
  windows.
- Main BAP generated token `0x02be` and `0x7b` children such as
  `0xe274e8af`, `0xeb4b8439`, and `0xb5df2907` appear at objective/activity
  checkpoints. These look like mission/objective/progression state, not
  per-wave enemy spawn directives.

Pcap/Demonware commands:

```sh
wc -l captures/ps3/traffic/20260616-161919/decrypted/decrypted_demonware210.jsonl
python3 tools/summarize_pcap_windows.py captures/ps3/traffic/20260616-161919/traffic.pcap --top 6
python3 tools/summarize_pcap_windows.py captures/ps3/traffic/20260616-161919/traffic.pcap --top 8 --window udp_peer_window=16:39:00..16:43:30 --window moon_unlock_orbit=17:08:30..17:09:10 --window moon_cutscene_launch=17:18:50..17:19:35
```

Pcap/Demonware findings:

- `decrypted_demonware210.jsonl` is empty.
- The default sampled story/combat/objective windows are TCP-only in the raw
  pcap; no UDP appears in those windows.
- The capture does contain a huge UDP peer/world burst during
  `16:39:00..16:43:30`: 33,679 UDP packets plus 1,773 TCP packets. Top UDP
  conversations include public `:3074` peers and outbound
  `192.168.1.195:1001 -> 3.237.246.205:3074`.
- That UDP burst lines up with post-mission/failed-launch time in the LOG, not
  with the sampled spawn-like story transitions.
- The Moon unlock/orbit window `17:08:30..17:09:10` is TCP-only. The
  Moon launch/cutscene window `17:18:50..17:19:35` is TCP-only except for a
  DHCP exchange.

Current spawn conclusion:

- Enemy waves are most likely client-side activity scripting and local
  selected-account/world state already established for the mission.
- The current packet evidence does not support adding a server endpoint that
  emits an isolated "spawn enemy wave" packet.
- Remaining gap: exact video/recording timestamps for individual enemy waves.
  The human LOG marks mission phases, death, rewards, and notifications, but
  not precise visual wave starts, so the visual-correlation checkbox remains
  open.

Tracker update:

- Checked the June 16 spawn analysis, candidate classification, multi-segment
  comparison, protocol-family check, and negative-criteria boxes.
- Left exact visual wave correlation open.

## Cutscene Debug Endpoint Guardrail

Re-read the cutscene current-truth note and prior cutscene correlation log:

- `notes/quests-cutscenes-inventory-npc-deliverables.md`
- `progress_logs/2026-06-18-cutscene-launch-correlation.md`

The important boundary is unchanged. There is no capture-backed standalone
"play cutscene" server packet at the logged Moon cutscene moments. The valid
Tower-baseline packet-only negative control injected the Moon cutscene-time
selected-account `0x09` / inner `0x05` status row after token rewrite and did
not start a Moon fly-in or arbitrary cutscene. The likely trigger surface is
still the Moon Director/activity launch path: subtype-4 `0x2a/0x2b`, `0x10` /
`0x11` handoff, activity connection setup, and selected-account activity state.

Implemented `POST /debug/cutscene_play` in `v2/internal/debugapi/server.go` as
an explicit unsupported-response endpoint:

- Accepts `cutscene`, `session_id`, and `dry_run`.
- Defaults an empty cutscene to `moon_fly_in`.
- Returns HTTP `422` with `status=unsupported`, `supported=false`, empty
  `packets`, empty `state_mutations`, evidence strings, and the required state
  candidate list.
- Does not dispatch any BAP event and does not mutate persistent character
  state.

Also added `Store.UpdateCharacterProgression` in `v2/internal/db/store.go` for
upcoming quest/destination endpoint work. It merges JSON-object patches into a
character's `progression_json`, deletes keys whose patch value is `nil`, and
returns the refreshed character row.

Tests added:

- `TestDebugAPICutscenePlayUnsupported`
- `TestUpdateCharacterProgressionMergesPatch`

Verification:

```sh
go test ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the cutscene reread/classification box.
- Checked the explicit unsupported `/debug/cutscene_play` box.
- Checked the negative-result documentation box.
- Left the server-initiated packet emitter and supported fixture-constructor
  boxes open because no supported standalone cutscene request exists yet.

## Partial `/debug/item_received` Endpoint

Implemented a conservative first pass of `POST /debug/item_received` in
`v2/internal/debugapi/server.go`.

Request parameters now supported:

- `character_id`, `owner_account_id`
- `runtime_key_hex`, with DB next-key generation when omitted
- `compact_item_kind` or `raw_bap_kind`, accepting decimal JSON numbers or
  hex-like strings such as `"0x954b"` / `"954b"`
- `public_hash`, `name`, `bucket`, `container`, `power_level`, `quantity`,
  `stack_count`, `locked`, and `plugs`
- `dry_run`, `session_id`, and `dispatch_constructed_inventory`

The dry-run response returns:

- `state_mutations`: the `GrantItem` mutation that would be applied.
- `packet_plan`: a constructed BAP `0x7b` resource-list plan with no runtime
  capture-file reads.
- `known_incomplete`: explicit unresolved pieces, currently selected-character
  `0xeb4b8439` reference construction and the visible item-received toast/feed
  trigger.

Added `bap.BuildItemReceivedResourceUpdate` for a minimal constructed runtime
item update. It builds a p4 resource-list parent and one `0x0eb6ac38` runtime
item child with a 155-byte body from the requested runtime key and compact
item kind. This is not yet a full admission bundle; it is deliberately scoped
to the runtime row that is understood.

Added `inventory_resource_constructed` as a BAP debug event. Unlike the older
generic `grant_item` event path, it sends
`ProjectCharacterInventoryWithOptions(...UseFixture:false)` and logs the BAP
id, context, parent/child counts, payload length, SHA-256 hash, and child token
/ key / length summaries. This gives an opt-in fixture-free dispatch path, but
it is still not live-proven to show the item because the selected-reference
child is not constructed yet.

Persistent DB behavior:

- Non-dry-run `/debug/item_received` calls `Store.GrantItem`.
- `Store.NextItemRuntimeKey` exposes the existing item-key allocator for debug
  key generation.
- The endpoint does not use the legacy `grant_item` debug event, avoiding the
  runtime capture-backed inventory projector by default.

Tests added:

- `TestBuildItemReceivedResourceUpdate`
- `TestItemGrantEquipMoveTransactions` now also checks `NextItemRuntimeKey`.
- `TestDebugAPIItemReceivedDryRunDoesNotPersist`
- `TestDebugAPIItemReceivedPersistsAndDispatchesConstructedInventory`

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

## Addendum: Quest P4 Sequence Observation Bug

Compared the older positive raw quest push with the latest v2 p4-only
negative:

```sh
python3 tools/diff_bap_capture.py timeline \
  .d1/runlogs/quest-push-initial-975b-seq107-20260618/decrypted_bap.jsonl \
  --start 14:43:30 --end 14:47:25

python3 tools/diff_bap_capture.py timeline \
  .d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/decrypted_bap.jsonl \
  --start 03:06:15 --end 03:07:42

python3 tools/diff_bap_capture.py compare --limit 80 \
  .d1/runlogs/quest-push-initial-975b-seq107-20260618/decrypted_bap.jsonl \
  .d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/decrypted_bap.jsonl
```

Important trace facts:

- The older positive run sent the quest p4 bundle at order `144`, context `60`,
  parent sequence `0x107`, after the last prior p4 resource sequence `0x106`.
- The v2 p4-only retest sent the same quest bundle shape at order `91`,
  context `41`, parent sequence `0x38`.
- That v2 sequence was stale: the same live session had already received
  replayed p4 fixture resources with sequences `0x39`, `0x3a`, and `0x3b`.
- The immediate client `0x00ab` / `porpoise` therefore cannot be treated as a
  clean negative for the live-next-sequence hypothesis. It proves the client
  rejects the stale/out-of-order p4 push.

Root cause:

- `resourceFixtureMessages` enqueued captured BAP `0x7b` fixture payloads
  without advancing the session's p4 resource sequence cursor.
- `db.NextResourceSequence` inserted the initial seed, but once a sequence row
  existed it ignored a higher seed from the in-memory session cursor.
- After replayed fixture p4s advanced the client-visible resource stream, the
  next debug endpoint allocation still returned the old persistent value.

Implementation:

- `v2/internal/bap/server.go` now observes outgoing `MsgResourceList` payloads
  during enqueue, parses their resource parents, and reserves the session's
  next p4 resource sequence above any observed parent type `4` /
  `0x4000000007bad13f` sequence.
- `v2/internal/db/store.go` now makes `NextResourceSequence` honor a higher
  seed for an existing `(session,parent_type,parent_key)` row, matching the
  existing app-sequence allocator behavior.
- Added `TestDebugQuestProgressionBundleAllocatesAfterObservedFixtureSequence`
  to lock the failed shape down: after observing a fixture p4 with sequence
  `0x3b`, a p4-only debug quest bundle without explicit `sequence` allocates
  `0x3c` instead of stale `0x38`.
- Extended `TestActivitySessionAndSequencePersistence` so resource sequence
  allocation advances to a higher seed when needed.

Verification:

```sh
gofmt -w v2/internal/bap/server.go v2/internal/bap/server_integration_test.go \
  v2/internal/db/store.go v2/internal/db/store_test.go
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker effect:

- The `/debug/quest_progression` live checkbox remains open. The p4-only run
  must be repeated after this fix before drawing conclusions about surrounding
  session state or packet cadence.

## Addendum: `/debug/quest_progression` P4-Only Sequence-Fix Live Positive

Fresh run directory:

```text
.d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/
```

Server:

```sh
go run ./v2/cmd/d1-v2-server serve \
  -db .d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/server.sqlite \
  -http 127.0.0.1:8080 \
  -https 127.0.0.1:8443 \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 \
  -bap-activity 127.0.0.1:30001 \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -world-udp 127.0.0.1:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir .d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/traces \
  -seed tower-solo-gold \
  -https-accept-cleartext
```

Client:

```sh
python3 tools/rpcs3ctl.py start \
  --boot-path "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  --wait-pine 15

uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml \
  --output-dir .d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/flow-select-titan-quests
```

Pre-POST evidence:

- The flow completed successfully to the Quest page.
- `current-quest-page.png` shows `A Titan Rises / Retrieve Your Ship` before
  the POST.
- `/debug/sessions` showed `next_resource_sequence=60` (`0x3c`) and
  `next_app_sequence=48`, confirming the sequence-observation fix advanced
  beyond the replayed p4 fixture sequence range `0x39..0x3b`.

Endpoint call:

```sh
python3 -c 'import json, subprocess, time, urllib.request; data=json.dumps({"marker":"initial_975b_to_98b4","skip_companion_state":True}).encode(); req=urllib.request.Request("http://127.0.0.1:8080/debug/quest_progression", data=data, headers={"Content-Type":"application/json"}, method="POST"); print(urllib.request.urlopen(req, timeout=10).read().decode()); time.sleep(1); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/after-quest-p4only-seqfix-1s.png"], check=False); time.sleep(4); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/after-quest-p4only-seqfix-5s.png"], check=False)'
```

Packet evidence:

```sh
python3 tools/diff_bap_capture.py timeline \
  .d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/traces/decrypted_bap.jsonl \
  --start 03:23:15 --end 03:23:35 --payloads
```

Important frames:

- Server sent BAP `0x7b`, context `51`, p4 parent sequence `0x3c`, payload len
  `5630`, SHA-256
  `d333dc45c2c33faa0657e3500b61966dda32f4f0b2cab2f3eb5e838db9887d09`.
- Children matched the known progression bundle:
  tombstones `0x60000019d4579597` and `0x60000019d45798ec`, objective row
  `0x60000019d42416a9`, new rows `0x60000019d5b18090` and
  `0x60000019d5b1808f`, plus `0xb5df2907` and `0xeb4b8439`.
- Client did not send `0x00ab`. It sent normal generated token `0x02be` on
  context `51`, and the server answered `0x0b` `00c802be18000003b0`.
- The BAP session remained open with keepalives and later `0x02be` polling
  until RPCS3 was intentionally stopped.

Screenshot evidence:

- `after-quest-p4only-seqfix-1s.png`: Quest UI changed to
  `Nothing Left but the Fall / Talk to Zavala` and the visible
  `Nothing Left but the Fall` progression notification is displayed.
- `after-quest-p4only-seqfix-5s.png`: updated Quest page remains stable.

Conclusion:

- `/debug/quest_progression` is live-verified for the already-understood
  `initial_975b_to_98b4` marker with p4-only dispatch, no p0 companion row, and
  no generated completion.
- The previous v2 p4-only negative was caused by stale/out-of-order p4 sequence
  allocation.
- Black Garden remains unsolved because its active runtime row/body and
  selected-reference tuple still need to be discovered.

## Addendum: `/debug/quest_progression` P4-Only Live-Next Retest

Added an opt-in quest progression debug mode to test the earlier successful raw
push shape more directly:

- `POST /debug/quest_progression` accepts `skip_companion_state:true`.
- `quest_progression_bundle` debug events with that flag send only the p4
  `0x7b` bundle, not the p0 companion row.
- When `sequence` is omitted, the live dispatch uses the session's next p4
  resource sequence. The HTTP result now reports
  `live_next_resource_sequence` for non-dry-run omitted sequences instead of
  implying that the template sequence `0x107` was the sent packet.

Added tests:

- `TestDebugAPIQuestProgressionDryRunCanPlanP4OnlyLiveSequence`
- `TestDebugAPIQuestProgressionPersistsP4OnlyLiveSequencePayload`
- `TestDebugQuestProgressionBundleCanUseP4OnlyLiveSequence`

Verification before the live run:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Live run:

- Run directory:
  `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/`
- Server DB:
  `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/server.sqlite`
- RPCS3 ELF:
  `EBOOT.1.24.signon8443.signedmanifest.elf`

The first attempted run with `EBOOT.d1serverbase.elf` was invalid for this
server command shape: that baseline has no local HTTPS port patch and connected
to `127.0.0.1:443`, while v2 was serving HTTPS on `127.0.0.1:8443`. The
validated SignOn-8443 ELF reached SignOn, manifest fetch, main BAP, and the
Quest page.

Before-state proof:

- Flow reached the Quest page successfully.
- `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/current-bap-state.png`
  shows `A Titan Rises / Retrieve Your Ship` and `Legend of the Titan / Early
  Days`.

POST command shape:

```sh
python3 -c 'import json, subprocess, time, urllib.request; data=json.dumps({"marker":"initial_975b_to_98b4","skip_companion_state":True}).encode(); req=urllib.request.Request("http://127.0.0.1:8080/debug/quest_progression", data=data, headers={"Content-Type":"application/json"}, method="POST"); print(urllib.request.urlopen(req, timeout=10).read().decode()); time.sleep(1); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/after-quest-p4only-1s.png"], check=False); time.sleep(4); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/after-quest-p4only-5s.png"], check=False)'
```

Packet evidence:

```sh
python3 tools/diff_bap_capture.py timeline \
  .d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/decrypted_bap.jsonl \
  --around 03:07:36 --seconds 8 --payloads
```

Result:

- v2 sent one p4 BAP `0x7b`, context `41`, live sequence `0x38`, payload len
  `5630`, SHA-256 prefix `153ebc4c`.
- The p4 children were the expected `initial_975b_to_98b4` bundle:
  tombstones `0x60000019d4579597` and `0x60000019d45798ec`, updates
  `0x60000019d42416a9`, creates `0x8dbe` and `0x98b4`, includes
  `0xb5df2907`, and includes selected-character `0xeb4b8439`.
- The client replied with BAP `0x00ab`, context `41`, about `280ms` later.
- Main BAP closed about five seconds later.
- `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/after-quest-p4only-1s.png`
  already shows `porpoise`.

Interpretation:

- The p4-only/live-sequence endpoint path now tests the closest v2 equivalent
  to the earlier successful raw push.
- The live negative rules out the p0 companion row, explicit `0x107` sequence
  jump, and generated completion as sole blockers.
- The remaining gap is likely surrounding replay/session state: the older raw
  success ran against the v1 replay path with a different preceding p4 resource
  history, while current v2 sends the same p4 body shape into its own
  projection/session state and is rejected.

## Addendum: `0x0259` Pickup/Drop Acquisition Model

Reran the June 16 item-family exchange analysis to separate normal-looking
pickup/drop acquisition from the Sterling package and Rahool/vendor families.

Commands:

```sh
python3 tools/diff_bap_capture.py exchange --token 0x0259 --scan-keys \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py exchange --token 0x0196 --scan-keys \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/find_inventory_seen_candidates.py captures/ps3/traffic \
  --token-summary --summary-token 0x0259 --summary-token 0x0196 \
  --creation-summary --totals-only --scan-kind-payloads \
  --kind-hit-window 2.5
```

Results:

- `0x0259` appears nine times in `20260616-161919`, always as a 19-byte
  generated request.
- Eight `0x0259` responses create selected-character runtime item rows. The
  created kinds are `0x87af`, `0x80d0`, `0x87e2`, `0x80e8`, `0x87f0`,
  `0x87ee`, `0x87f1`, and `0x80e5`.
- The response shape is a p4 item-admission bundle with `0xeb4b8439` plus a new
  `0x0eb6ac38` runtime item row, sometimes with p0 `0x30d274d2` and p4
  `0xb5df2907` account/container deltas. Generated completion sequence refs
  track the p4 resource sequence, e.g. `0x43 -> 0x438`, `0xab -> 0xab8`,
  and `0x118 -> 0x1188`.
- `0x0196` appears six times as a 17-byte generated request. Most responses are
  compact progression/reward summary updates, but two contexts create selected
  runtime rows; the `16:36:47` response creates `0x80cf` and `0x87e7` while
  also updating objective row `0x60000019d42416a9`.
- Corpus summary: `0x0196=6[len=17:6]`, `0x0259=9[len=19:9]`;
  creation summary reports four selected rows from `0x0196` and eight from
  `0x0259`.

Interpretation:

- `0x0259` is the best current model for normal item acquisition in this
  corpus, but the evidence still ties it to activity-scripted pickup/drop
  materialization. It is not yet proven to be an arbitrary free-roam world item
  pickup protocol independent of mission state.
- `0x0196` should not be documented as summary-only. It is a broader
  progression/reward acknowledgement or bundle action that can create item rows
  in at least two observed contexts.

## Addendum: Broader Visual Recording Search

Expanded the check for a durable June 16 gameplay recording beyond the repo and
`.d1` screenshots so the enemy-wave visual-correlation deliverable can be
closed only if actual visual timestamps exist.

Commands:

```sh
find /Users/nickgregory/Desktop /Users/nickgregory/Movies \
  /Users/nickgregory/Downloads /Users/nickgregory/Documents -type f \
  \( -iname '*.mp4' -o -iname '*.mov' -o -iname '*.mkv' -o \
     -iname '*.webm' -o -iname '*20260616*' -o -iname '*screen*' \) -print

find /Users/nickgregory/dev -path '*/.git' -prune -o -type f \
  \( -iname '*.mp4' -o -iname '*.mov' -o -iname '*.mkv' -o \
     -iname '*.webm' -o -iname '*20260616*' -o -iname '*screen*' \) -print

find /Users/nickgregory -maxdepth 3 -type f \
  \( -iname '*20260616*' -o -iname '*screen*' -o -iname '*.mp4' -o \
     -iname '*.mov' -o -iname '*.mkv' -o -iname '*.webm' \) -print
```

Result:

- No relevant June 16 gameplay video or screen recording was found in those
  bounded locations.
- The only local visual artifacts sampled for the right date were the ignored
  `.d1/screenshots/rpcs3-20260616-*.png` files, which showed character select,
  orbit, Ghidra, or tooling windows rather than story combat.
- The enemy-spawn visual-correlation checkbox remains open because there is
  still no durable recording or exact human timestamp list for individual wave
  appearances.

## Addendum: Post-Admission Item Notification Candidate Pass

Reran focused BAP summaries around the strongest item admission windows to test
whether the visible item notification is a separate server-to-client packet
after persistent inventory admission.

Commands:

```sh
python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:18:14 --end 17:18:16 --payloads

python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 16:36:46 --end 16:36:49 --payloads

python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:46 --end 17:12:49 --payloads

python3 tools/summarize_bap_windows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --window normal=16:36:46..16:36:49 \
  --window rahool=17:12:46..17:12:49 \
  --window sterling=17:18:14..17:18:16
```

Results:

- Sterling `0x0192` at `17:18:14.951..17:18:15.387`: server sends the p4
  item-admission bundle, then generated completion `00c8 0192`, then only an
  S>C selected-account kind `0x05` before the client emits selected-account
  kind `0x12` incident reports carrying compact kind `0x954b`. No separate
  S>C kind `0x12` or other obvious notification row appears in the tight
  window.
- Rahool `0x0385` at `17:12:47.217..17:12:48.018`: server sends the p4
  tombstone/create bundle, then generated completion `00c8 0385`, then S>C
  selected-account kind `0x05`; the client later emits selected-account
  kind `0x12` carrying compact kind `0x8149`. Again, no separate S>C
  notification row appears.
- Normal `0x0259` acquisition at `16:36:47.311..16:36:47.945`: server sends
  the p4 item-admission bundle plus generated completion and one small S>C
  selected-account kind `0x12` body (`len=89`, SHA prefix `899f6524`), followed
  by client selected-account kind `0x12` incident reports. Because this S>C
  kind `0x12` is absent from the Sterling and Rahool tight windows, it is not a
  universal item-toast trigger by itself.

Interpretation:

- The persistent item admission sequence is well bounded for `0x0192`,
  `0x0259`, and `0x0385`.
- The compact-kind-only client selected-account kind `0x12` incidents are
  consistent post-admission reports, not a server trigger.
- The visible item notification still has not been separated from p4 admission,
  generated completion, activity/UI state, or local client presentation. Leave
  the item-notification and `/debug/item_received` live-proof checkboxes open.

## Addendum: Sterling In-Flow Live Test Boundary

Checked whether the current v2 seed can naturally drive the client into the
real captured `0x0192` package-use path. The answer is not yet: v2 can answer
`0x0192`, but the current minimal Tower seed does not expose the captured
Sterling package/container UI state that makes the client send it.

Evidence commands:

```sh
python3 tools/diff_bap_capture.py exchange --token 0x0195 --scan-keys \
  --start 17:17:30 --end 17:17:45 \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py exchange --token 0x0192 --scan-keys \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:16:30 --end 17:18:25 \
  --timeline --only-created-with-selected-entry \
  --scan-client-key-payloads --scan-client-kind-incidents \
  --scan-selected-key-payloads --summary
```

Findings:

- Immediately before the three Sterling `0x0192` uses, the client sends
  repeated generated `0x0195` claim/container requests with payload
  `01959495000000000000000096158000000100`.
- Those `0x0195` responses are p4 `b5df2907`/`eb4b8439` container deltas and
  do not create new runtime `0x0eb6ac38` item rows.
- The later `0x0192` requests are keyless (`package_key=0`) and carry tails
  `4af14000000180`, `4af14000000100`, and `4af14000000080`.
- No durable capture evidence currently shows a persistent runtime item row
  with compact kind `0x4af1`; in this window `0x4af1` appears in the
  generated request tail, not as an insertable item kind.
- The v2 default seed has only the starter Tower/Titan items (`0x8e17` and
  `0x8e0e`) plus capture-backed projection fixtures; it does not seed the
  Sterling package UI/container state.

Implementation note:

- Added the captured `0x0195` pre-Sterling body to
  `TestGeneratedRequestParsers`, verifying it parses as operation `0x9495`,
  zero item key, and tail `96158000000100`.

Tracker impact:

- The in-flow `0x0192` server response remains the best modeled path, but a
  live-positive proof needs a captured or constructed Sterling package
  container/UI state first. Another idle-orbit `/debug/item_received` push is
  unlikely to add signal.

## Addendum: Item Family Comparison

Compared the remaining item/reward families so the tracker distinguishes
item-admission bundles from container transfer/claim deltas.

Commands:

```sh
python3 tools/diff_bap_capture.py exchange --token 0x0195 --scan-keys \
  captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py exchange --token 0x0195 --scan-keys \
  captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl

python3 tools/find_inventory_seen_candidates.py captures/ps3/traffic \
  --token-summary --summary-token 0x0195 \
  --creation-summary --totals-only

python3 tools/diff_bap_capture.py exchange --token 0x0196 --scan-keys \
  --start 16:36:40 --end 16:37:05 \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 16:38:10 --end 16:38:25 --payloads
```

Findings:

- Vault transfer capture `20260609-154432` has four `0x0195` requests:
  `9a89/60000019d42416a6/80c88000000100`,
  `9a82/60000019d4579372/8e0e8000000100`,
  `9a98/60000019d4579372/8e0e8000000100`, and
  `9a96/60000019d42416a6/80c88000000100`. Each response is p4
  `b5df2907` plus `eb4b8439`, then generated completion; no new runtime item
  child is created.
- Postmaster/claim capture `20260604-192149` uses the same 19-byte `0x0195`
  shape as the pre-Sterling claim/container request:
  `01959495000000000000000096158000000100`, followed by p4
  `b5df2907`/`eb4b8439` and generated completion.
- Corpus summary currently reports seven `0x0195` requests, all len `19`.
  `0x0195` is a transfer/claim/container mutation family, not an item-
  admission family by itself.
- Mission reward materialization at `16:36:47` uses `0x0196`: the server sends
  a p0 `0x30d274d2` row, a p4 bundle with `b5df2907`, `eb4b8439`, objective
  row `0x60000019d42416a9`, and new runtime item rows
  `0x60000019d5b19eee` / `0x60000019d5b19eef`, then a p4 `eb4b8439` summary
  row and generated completion.
- The logged later reward display around `16:38:18` does not contain a new
  item-admission row. The tight `16:38:10..16:38:25` window has a `0x02be`
  state update, p2 `e274e8af`, p4 `eb4b8439`, generated completion, and
  keepalives. This supports the model that some reward presentation is client
  display of already-admitted state.

## Addendum: In-Flow `0x0195` Claim/Container Handler

Fixed the v2 handling boundary for the zero-key claim/container `0x0195`
request that appears before the Sterling `0x0192` package-use requests and in
the postmaster claim capture.

Evidence:

```sh
python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:37 --end 17:17:39 --payloads

python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260604-192149/decrypted/decrypted_bap.jsonl \
  --start 19:24:45 --end 19:24:50 --payloads

python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 85647 --bare
```

Capture model:

- Client request: `01959495000000000000000096158000000100`, parsed as
  generated token `0x0195`, operation `0x9495`, item key `0`, tail
  `96158000000100`.
- Server response: p4 BAP `0x7b`, source frame `85647`, context `751`,
  sequence `0x187`, payload len `530`, children
  `0xb5df2907/0x4000000007bad13f` len `218` and
  `0xeb4b8439/0x200000000ef35ec8` len `255`.
- Generated completion: `00c801951800001870`, i.e. token `0x0195` and
  sequence reference `0x1870`.

Implementation:

- Added `v2/internal/bap/container_claim.go` with
  `IsCapturedContainerClaim0195` and `BuildContainerClaimBundle`.
- Updated `handleGenerated` so the exact zero-key captured claim does not call
  `moveItemByRuntimeKey(..., "vault")`. Instead, it sends the embedded p4
  container claim bundle with live parent key/sequence, followed by generated
  completion `p4_sequence << 4`.
- Added `container_claim_test.go` coverage and
  `TestGeneratedContainerClaimRespondsWithCapturedCadence`.

Verification:

```sh
go test ./v2/internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

## `/debug/item_received` Generated-Completion Cadence Control

Added an opt-in generated-completion cadence to `/debug/item_received` and
tested it live.

Code changes:

- `POST /debug/item_received` accepts `dispatch_generated_completion:true` and
  optional `generated_context`.
- When enabled, the `item_received_bundle` debug event sends the p4
  item-admission BAP `0x7b` first, then appends a BAP `0x0b` generated
  completion for token `0x0192` with payload `00c801921800000000`.
- Dry-run packet plans now show the optional generated-completion packet and
  mark it as an experimental out-of-band use of a captured request cadence.

Tests:

- `TestDebugAPIItemReceivedPersistsAndDispatchesItemBundle` verifies that the
  HTTP endpoint passes `generated_completion` and `generated_context` into the
  debug event payload.
- `TestDebugItemReceivedBundleCanIncludeGeneratedCompletion` verifies the BAP
  dispatcher emits a two-message batch (`0x7b` then `0x0b`) with the expected
  completion payload.

Live run:

```text
.d1/runlogs/v2-debug-live-20260620-item-cadence
```

Procedure:

1. Started v2 with a fresh `tower-solo-gold` DB:

   ```sh
   go run ./v2/cmd/d1-v2-server serve \
     -db .d1/runlogs/v2-debug-live-20260620-item-cadence/server.sqlite \
     -http 127.0.0.1:8080 \
     -https 127.0.0.1:8443 \
     -cert .d1/certs/capture-local/signon-wildcard.crt \
     -key .d1/certs/capture-local/signon-wildcard.key \
     -bap-main 127.0.0.1:10000 \
     -bap-activity 127.0.0.1:30001 \
     -stun 127.0.0.2:3478,127.0.0.2:3074 \
     -world-udp 127.0.0.1:3074 \
     -content-base-url http://127.0.0.1:8080/retail/v1 \
     -trace-dir .d1/runlogs/v2-debug-live-20260620-item-cadence/traces \
     -seed tower-solo-gold \
     -https-accept-cleartext
   ```

2. Booted
   `EBOOT.1.24.signon8443.signedmanifest.elf`.
3. Ran
   `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_orbit.yml`
   and reached orbit.
4. Posted:

   ```json
   {
     "runtime_key_hex": "60000019d5b18807",
     "raw_bap_kind": "0x954b",
     "name": "YELLOW CHROMA generated cadence",
     "bucket": "materials",
     "container": "backpack",
     "quantity": 3,
     "stack_count": 3,
     "dispatch_constructed_inventory": true,
     "dispatch_generated_completion": true,
     "generated_context": 1161
   }
   ```

Observed protocol result:

- Server sent BAP `0x7b`, context `34`, p4 sequence `56`, payload len `518`,
  SHA-256 `f92dc395c471bfde82e1a1cac649f4bbff067d6220c84c0ecb443294e7391cee`.
- Server then sent BAP `0x0b`, context `1161`, token `0x0192`, payload
  `00c801921800000000`.
- The client did not send a follow-up `0x00ab` before disconnecting; main BAP
  closed about `300ms` after the batch.
- Screenshot
  `.d1/runlogs/v2-debug-live-20260620-item-cadence/after-item-cadence-1s.png`
  is a black loading screen.
- Screenshot
  `.d1/runlogs/v2-debug-live-20260620-item-cadence/after-item-cadence-5s.png`
  shows `weasel`.

Conclusion:

- Adding the captured generated-completion packet to the out-of-band endpoint
  is not sufficient to make the client accept the item admission or show the
  transient item toast.
- The real generated-action sequence appears tied to the client having an
  in-flight `0x0192` request and associated UI/session state, not merely to the
  server sending `0x7b` plus `0x0b` in the captured order.
- The in-flow `0x0192` handler remains the best candidate for a live-positive
  Sterling package acquisition test.

## `/debug/last_destination` Moon Projection And Live Relog

Implemented the missing projection layer for the Moon last-destination state.

Code changes:

- Added `ResourceFixtureMoonUnlockedInventory`
  (`moon-unlocked-selected-character-inventory`) in
  `v2/internal/bap/projector.go`.
- The fixture is sourced from
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`, frame
  `153`, payload len `28184`.
- `ProjectCharacterInventory` now chooses the Moon fixture when
  `characters.progression_json.last_destination` or `orbit_background` is
  `"moon"`.
- The Moon fixture is projected as a full coherent selected-inventory list,
  with only the parent sequence rewritten, matching the old positive full-list
  replacement more closely than DB row rewrites.
- `POST /debug/last_destination` now reports
  `live_orbit_background_proven=true` for Moon and returns the projection plan.

Tests:

- `TestProjectCharacterInventoryUsesMoonFixtureForLastDestination` verifies
  that persisted Moon progression selects the Moon fixture.
- `TestDebugAPILastDestinationDryRunDoesNotPersist` and
  `TestDebugAPILastDestinationPersistsProgressionPatch` now expect the
  live-verified Moon projection metadata.

Live run:

```text
.d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection
```

Procedure:

1. Started v2 with a fresh `tower-solo-gold` DB.
2. Called `POST /debug/last_destination` with
   `{"character_id":"titan-light8","destination":"moon"}` before login.
3. Booted `EBOOT.1.24.signon8443.signedmanifest.elf`.
4. Ran `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_orbit.yml`.

Evidence:

- Server sent main BAP `0x7b`, context `2`, payload len `28184` immediately
  after Titan selection, proving the Moon selected-inventory projection fired.
- The flow reached orbit and the main BAP session stayed connected through the
  screenshot.
- Screenshot
  `.d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/orbit-after-moon-projection.png`
  shows the Moon orbit backdrop and matches
  `.d1/runlogs/ref-orbit-set-destination-moon.png`.
- The earlier scalar-only negative
  `.d1/runlogs/v2-debug-live-20260620-lastdestination/orbit-after-moon-set.png`
  still shows the Earth backdrop, confirming the projection layer is what
  changed the live result.

Tracker impact:

- Checked the live Moon orbit-background relog deliverable.
- Non-Moon destination backgrounds remain unverified until equivalent coherent
  selected-inventory/progression snapshots are identified.

## RPCS3 Live `/debug/quest_progression` p0+p4 Retest

After implementing the in-flow `0x0388` handler, I updated the out-of-band
`/debug/quest_progression` debug event to send the captured p0 companion row
immediately before the p4 progression bundle. I then live-tested the endpoint
from orbit.

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-quest-p0p4
```

The server was started with a fresh `tower-solo-gold` DB and trace dir, then
RPCS3 booted `EBOOT.1.24.signon8443.signedmanifest.elf`. The
`tools/input_examples/select_titan_orbit.yml` flow reached orbit successfully.

Live POST plus screenshots:

```sh
python3 -c 'import json, subprocess, time, urllib.request; data=json.dumps({"quest":"A Titan Rises","step":"975b to 98b4","sequence":263}).encode(); req=urllib.request.Request("http://127.0.0.1:8080/debug/quest_progression", data=data, headers={"Content-Type":"application/json"}, method="POST"); print(urllib.request.urlopen(req, timeout=10).read().decode()); time.sleep(1); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p0p4/after-quest-p0p4-1s.png"], check=False); time.sleep(4); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-p0p4/after-quest-p0p4-5s.png"], check=False)'
```

The endpoint persisted `progression_json.quest_progression_debug` and reported
`status=persisted_dispatched`, event id `1`, sequence `263` / `0x107`.

Server send details:

- p0 context `62`, sequence `0x3`, parent count `1`, child count `1`, payload
  len `87`, SHA-256
  `bd585d8168ac4555c2ac434233f930cb3ecbf0d28479c011710f5cb9edf72a47`.
- p4 context `63`, sequence `0x107`, parent count `1`, child count `7`,
  payload len `5630`, SHA-256
  `5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`.

Client/server result:

- Immediately after the p0+p4 send, the client sent encrypted BAP `0x00ab` on
  context `62`.
- Main BAP closed about five seconds later.
- `after-quest-p0p4-1s.png` is a black loading screen.
- `after-quest-p0p4-5s.png` shows the Destiny character-server error code
  `porpoise`.

Conclusion:

- The missing p0 companion row was not the sole blocker for the
  `/debug/quest_progression` endpoint.
- The raw 2026-06-18 quest-push proof remains the positive protocol target,
  but the v2 out-of-band endpoint still lacks some surrounding generated
  request/cadence, session state, selected-account side effect, or other
  high-water state needed for live acceptance.
- The quest live-verification checkbox remains open.

## `/debug/item_received` Selected-Reference Persistence

Closed the DB-side selected-reference persistence gap for
`/debug/item_received`.

Implementation:

- Added `selected_item_references` to `v2/internal/db/migrations.go`.
- Added `db.SelectedItemReference`, `db.SelectedItemReferenceInput`,
  `Store.SelectedItemReference`, and `Store.ListSelectedItemReferences`.
- Extended `db.GrantItemInput` with optional `SelectedRef`; `Store.GrantItem`
  now upserts the selected-reference row in the same transaction as the item
  row and plugs.
- Updated `POST /debug/item_received` to persist the logical selected slot from
  the Sterling fixture: slot `59`, selected count `112`, metadata `1,109,-`,
  source marker `sterling_0x0192_954b`, and the requested runtime key/kind.
- Dry-run responses now list both `grant_item` and
  `upsert_selected_item_reference` state mutations. Non-dry-run responses
  return `selected_reference`.

Tests:

- `TestItemGrantEquipMoveTransactions` now verifies selected-reference upsert,
  list, and item-delete cascade.
- `TestDebugAPIItemReceivedDryRunDoesNotPersist` verifies the dry-run mutation
  list includes `upsert_selected_item_reference`.
- `TestDebugAPIItemReceivedPersistsAndDispatchesItemBundle` verifies the DB
  selected-reference row and endpoint response.

Verification:

```sh
go test ./v2/internal/db ./v2/internal/debugapi ./v2/internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
ok  	github.com/kallsyms/d1-server/v2/internal/bap
```

Tracker impact:

- Checked the persistent `/debug/item_received` server-side character
  inventory-state deliverable.
- Left packet-trigger and live-toast verification deliverables open. This
  change does not affect the current `0x00ab` / `porpoise` result for
  out-of-band orbit pushes.

## Enemy Spawn Visual-Correlation Artifact Check

Rechecked whether the remaining visual-correlation checkbox could be closed
from existing artifacts.

Tracked June 16 material:

- `captures/ps3/traffic/20260616-161919/LOG` marks broad story phases, death,
  rewards, notifications, and mission launches, but not exact enemy-wave
  visual appearances.
- `captures/ps3/traffic/20260616-172247/LOG` only covers selecting the Titan,
  launching "The Dark Beyond", cutscene start/skip, and return to orbit.
- A repo-wide video search found no `.mp4`, `.mov`, `.mkv`, or `.webm` artifact
  to inspect for exact enemy-wave timestamps.

Reran focused packet summaries for the most plausible broad visual windows:

```sh
python3 tools/summarize_bap_windows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --examples 1 \
  --window restoration_deploy_ghost=16:30:45..16:31:10 \
  --window darkness_zone=16:33:15..16:33:45 \
  --window dark_within_midcombat=16:48:30..16:49:15 \
  --window supercharged=16:53:05..16:53:40 \
  --window death_respawn=16:56:15..16:56:50

python3 tools/summarize_pcap_windows.py \
  captures/ps3/traffic/20260616-161919/traffic.pcap \
  --top 8 \
  --window restoration_deploy_ghost=16:30:45..16:31:10 \
  --window darkness_zone=16:33:15..16:33:45 \
  --window dark_within_midcombat=16:48:30..16:49:15 \
  --window supercharged=16:53:05..16:53:40 \
  --window death_respawn=16:56:15..16:56:50
```

Result:

- BAP still shows selected-account `0x09` activity-state families, generated
  `0x02be` checkpoint traffic, and p0/p4 progression/objective resource-list
  changes, not a discrete spawn-wave directive.
- Pcap summaries for these windows are TCP-only; no world/peer UDP appears in
  the sampled broad combat/death/checkpoint windows.
- The exact visual-correlation deliverable remains open because the current
  durable artifacts do not contain individual enemy-wave appearance timestamps.

## Addendum: Local Screenshot Corpus Is Not Enemy-Wave Evidence

Sampled the ignored local RPCS3 screenshot corpus to check whether it could
stand in for the missing June 16 recording. There are many
`.d1/screenshots/rpcs3-20260616-*.png` files, but no video files (`.mp4`,
`.mov`, `.mkv`, `.webm`, `.avi`) anywhere under the repo or `.d1`.

Representative screenshot samples:

- `.d1/screenshots/rpcs3-20260616-093424.png`
- `.d1/screenshots/rpcs3-20260616-094030.png`
- `.d1/screenshots/rpcs3-20260616-100742.png`
- `.d1/screenshots/rpcs3-20260616-163319.png`
- `.d1/screenshots/rpcs3-20260616-165154.png`
- `.d1/screenshots/rpcs3-20260616-173914.png`
- `.d1/screenshots/rpcs3-20260616-191437.png`
- `.d1/screenshots/rpcs3-20260616-210930.png`
- `.d1/screenshots/rpcs3-20260616-213315.png`
- `.d1/screenshots/rpcs3-20260616-215940.png`
- `.d1/screenshots/rpcs3-20260616-224921.png`
- `.d1/screenshots/rpcs3-20260616-235624.png`

These cover both plausible interpretations of the timestamp basis: local
screenshots offset from the capture LOG time, and screenshots read as the same
wall-clock as the LOG. The sampled frames show character select, orbit, or
local Ghidra/tooling windows, not story mission combat. They cannot provide
the missing exact visual appearance times for enemy waves, so the tracker keeps
the visual-correlation checkbox open.

## In-Flow Generated `0x0388` Quest Progression Handler

Rechecked the endpoint's live-negative marker against the original capture
cadence. For the endpoint marker `initial_975b_to_98b4`, the matching generated
request is the `16:26:11` exchange, not the later `16:27:17` `0x98b5` step or
the Xander quest accept:

```sh
python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 16:26:11 --end 16:26:12 --payloads
```

Captured cadence:

- Client BAP `0x0a`, context `85`, generated token `0x0388`, payload
  `038896800180008000004400`.
- Server BAP `0x7b`, context `20`, p0 parent sequence `0x3`, one
  `0x30d274d2/0x200000000ef35ec8` child len `46`.
- Server BAP `0x7b`, context `21`, p4 parent sequence `0x0f`, seven quest
  mutation children from frame `1280`.
- Server BAP `0x0b`, context `85`, generated completion payload
  `00c8038818000000f0`.

The later `16:27:17` `0x0388` exchange confirms the completion sequence rule:
p4 sequence `0x11` produces generated completion sequence `0x110`.

Implemented a narrow v2 in-flow handler:

- `v2/internal/bap/generated.go` adds `GeneratedTokenQuestProgression`
  (`0x0388`) and `ParseQuestProgressionRequest`. Only the exact payload
  `038896800180008000004400` maps to marker `initial_975b_to_98b4`; other
  `0x0388` bodies remain unrecognized and fall through to generic completion.
- `v2/internal/bap/quest_progression.go` adds
  `BuildQuestProgressionCharacterStateBundle` for the frame-`1279` p0
  companion row.
- `v2/internal/bap/server.go` handles the recognized generated request by
  persisting `progression_json.quest_progression_debug`, sending p0 then p4
  resource-list messages, and sending generated completion on the original
  client context with sequence `p4_sequence << 4`.

Added tests:

- `TestGeneratedRequestParsers` covers both the recognized `0x0388` payload
  and an unrecognized later `0x0388` payload.
- `TestBuildQuestProgressionCharacterStateBundleRewritesSequence` verifies the
  p0 resource fixture.
- `TestGeneratedQuestProgressionPersistsAndRespondsWithCapturedCadence`
  verifies p0 context `20`, p4 context `21`, p4 sequence `0x0f`, completion
  sequence `0x0f0`, and persistent DB progression state.

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

This does not close the live endpoint verification checkbox. The HTTP endpoint
still dispatches the p4 bundle out-of-band; this new path answers a real client
generated request.

## In-Flow Generated `0x0385` Rahool Decryption Handler

Implemented the exact Rahool decryption generated-request path from the June
16 capture.

Captured cadence:

- Client BAP `0x0a`, context `1061`, generated token `0x0385`, payload
  `0385918071800000003518f33e80`.

- Server BAP `0x7b`, context `690`, p4 parent sequence `0x15f`, four children:
  tombstone engram row `0x60000019d5b19ad0`, create decoded item row
  `0x60000019d5b179f9` kind `0x8149`, account-container row, and selected-
  character row.
- Server BAP `0x0b`, context `1061`, generated completion payload
  `00c8038518000015f0`.

Implemented:

- `v2/internal/bap/generated.go` adds `GeneratedTokenRahoolDecryption`
  (`0x0385`) and `ParseRahoolDecryptionRequest`. Only the exact decryption
  request maps to marker `rahool_0x0385_engram_to_8149`; the earlier glimmer
  `0x0385` request remains unrecognized and falls through.
- `v2/internal/bap/server.go` handles the recognized generated request by
  deleting runtime key `0x60000019d5b19ad0`, granting
  `0x60000019d5b179f9` kind `0x8149`, writing
  `progression_json.rahool_decryption_debug`, sending the embedded p4 bundle,
  and sending generated completion on the original client context with
  sequence `p4_sequence << 4`.
- `v2/internal/bap/rahool_decryption.go` now has the shared progression patch
  helper used by the in-flow path.

Added tests:

- `TestGeneratedRequestParsers` covers the recognized decryption request and
  the unrecognized glimmer `0x0385` request.
- `TestGeneratedRahoolDecryptionPersistsAndRespondsWithCapturedCadence`
  verifies context `690`, sequence `0x15f`, completion sequence `0x15f0`,
  engram deletion, decoded item persistence, and the progression patch.

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the `/debug/item_received` request-parameter deliverable.
- Left the visible-notification, full selected-reference admission, reconnect
  preservation, and live screenshot verification deliverables open.

## `/debug/last_destination` State Endpoint

Reconstructed the prior orbit-background finding from the reverted WIP
destination branch:

- Commit inspected: `2a649a0 WIP v2 destination research`.
- Main evidence log from that commit:
  `progress_logs/2026-06-14-v2-destination-unlock.md`.
- The positive Moon result came from replacing the full init-time selected-
  character inventory `0x7b` list with
  `moon-unlocked-selected-character-inventory` from
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`,
  frame `153`.

Important reconstruction:

- Positive selected-inventory frame: p4 parent key `0x4000000007bad13f`,
  sequence `0x1af`, `47` children.
- Baseline Tower selected-inventory frame: frame `152`, sequence `0x37`,
  `22` children.
- Moon-positive shared-summary changes: `0xb5df2907` len `12 -> 16`,
  `0xeb4b8439` len `20416 -> 20416` but changed body, and one shared
  `0x0eb6ac38` row changed.
- Moon-positive row-set changes: `28` Moon-only runtime item rows and three
  Tower-only runtime item rows removed.
- Accepted negatives:
  - Moon item rows with Tower `b5df2907` and Tower `eb4b8439` restored did not
    show Moon.
  - Moon `b5df2907` plus Moon `eb4b8439`, with Tower item rows retained, did
    not show Moon.

Conclusion: the prior Moon backdrop/Director result is a coherent selected-
inventory/progression snapshot effect, not a proven standalone scalar or single
packet. The `0xeb4b8439` body appears involved in last-location/orbit backdrop
state, but the isolation probes show it is not sufficient by itself.

Implemented `POST /debug/last_destination` in
`v2/internal/debugapi/server.go`:

- Request: `character_id`, `destination`, `orbit_background`, `dry_run`.
- Destination aliases normalize `the moon` / `luna` to `moon`, and
  `old_russia` / `cosmodrome` to `earth`.
- Dry-run returns the planned persistent progression patch, no packets, the
  evidence list, and `live_orbit_background_proven=false`.
- Non-dry-run uses `Store.UpdateCharacterProgression` to set
  `progression_json.last_destination`, `progression_json.orbit_background`,
  and `progression_json.last_destination_debug_set=true`.
- The response status is `persisted_unverified_live_effect`, deliberately
  preserving the current proof boundary that the scalar field is server-side
  state only until a relog/screenshot pass proves client rendering.

Tests added:

- `TestDebugAPILastDestinationDryRunDoesNotPersist`
- `TestDebugAPILastDestinationPersistsProgressionPatch`

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the prior last-destination reconstruction.
- Checked the persistent server-side field identification, scoped to
  `progression_json.last_destination` / `orbit_background` as v2 state and not
  a proven client-rendering source.
- Checked the `POST /debug/last_destination` endpoint.
- Left live relog verification open.

## `/debug/quest_progression` State Endpoint

Re-read the quest progression proof in
`progress_logs/2026-06-18-quest-progression-notification.md` and the current
quest tracker. The proven live marker is still the state-coherent active Titan
quest transition from captured frame `1280` in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.

Marker summary:

- Client generated request token: `0x0388`.
- Captured server p4 bundle: BAP `0x7b`, frame `1280`, captured sequence
  `0x0f`.
- Live proof rewrote only the p4 parent sequence to `0x107`.
- Old rows tombstoned:
  `0x0eb6ac38/0x60000019d4579597` and
  `0x0eb6ac38/0x60000019d45798ec`.
- Objective/counter row updated:
  `0x0eb6ac38/0x60000019d42416a9`, len `15`, tuple
  `4210/1000/1000`.
- New runtime rows:
  `0x8dbe/0x60000019d5b18090` and
  `0x98b4/0x60000019d5b1808f` with tail selector `0x1b33`.
- Selected-character delta:
  `0xeb4b8439/0x200000000ef35ec8`, len `4670`, slot `278`,
  kind `0x98b4`, key `0x60000019d5b1808f`, metadata `-,59,-`.
- Live UI changed from `A Titan Rises / Retrieve Your Ship` to
  `Nothing Left but the Fall / Talk to Zavala`.

Implemented `POST /debug/quest_progression` in
`v2/internal/debugapi/server.go` as a persistent-state endpoint for marker
`initial_975b_to_98b4` / `975b_to_98b4`.

Current behavior:

- Request: `character_id`, `quest`, `marker`, `step`, `dry_run`.
- Dry-run returns a detailed BAP `0x7b` packet plan and the persistent
  `progression_json` patch it would apply.
- Non-dry-run writes `progression_json.quest_progression_debug` through
  `Store.UpdateCharacterProgression`.
- Response keeps `visible_notification_supported=false`,
  `embedded_fixture=false`, and status `persisted_no_packet_dispatch`.

Reason for the guardrail: the working live proof used a large p4 bundle. The
endpoint should not pretend to emit the visible notification until that bundle
is either embedded as a named protocol fixture with sequence rewriting or
constructed from typed `0xeb4b8439` / `0x0eb6ac38` builders. Black Garden is
also still blocked on the real active runtime kind/body/selected-reference
tuple.

Tests added:

- `TestDebugAPIQuestProgressionDryRunDoesNotPersist`
- `TestDebugAPIQuestProgressionPersistsMarker`

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the quest-marker gathering deliverable.
- Checked the `POST /debug/quest_progression` endpoint deliverable, scoped to
  persistent marker advancement and dry-run packet planning.
- Left visible notification dispatch, embedded/typed p4 fixture construction,
  and live endpoint screenshot verification open.

## `/debug/quest_progression` Embedded Bundle Dispatch

Converted the state-only quest progression endpoint into a real embedded
packet dispatch path for the live-proven marker.

Added `v2/internal/bap/quest_progression.go`:

- Marker: `initial_975b_to_98b4`.
- Source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
  frame `1280`, server-to-client BAP `0x7b`.
- Reconstructs the exact captured payload from an explicit hex prefix, an
  explicit `0x40000000` repeat count (`940`) for the long selected-character
  tail, and a final suffix byte.
- Parses the payload as a `ResourceList`, rewrites only the p4 parent
  sequence, and marshals it back.

Added BAP debug event `quest_progression_bundle`:

- Payload: `marker` and `sequence`.
- Defaults remain REST-side; the live-proven sequence is `0x107`.
- Sends BAP `0x7b` context `2` with the embedded bundle.
- Logs marker, sequence, parent/child counts, payload length, SHA-256, and
  child token/key/body-length summaries.

Updated `POST /debug/quest_progression`:

- Request now accepts `sequence` and `session_id`.
- Dry-run returns `embedded_fixture=true`, `supported_for_dispatch=true`,
  payload len `5630`, SHA-256
  `5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`, and the
  required child list.
- Non-dry-run persists `progression_json.quest_progression_debug` and records /
  dispatches a `quest_progression_bundle` event.
- Status is now `persisted_dispatched` when dispatch succeeds.

Parser-backed child headers for the embedded bundle:

```text
0x0eb6ac38/0x60000019d4579597 len 0
0x0eb6ac38/0x60000019d45798ec len 0
0x0eb6ac38/0x60000019d42416a9 len 15
0x0eb6ac38/0x60000019d5b18090 len 155 kind 0x8dbe
0x0eb6ac38/0x60000019d5b1808f len 155 kind 0x98b4
0xb5df2907/0x4000000007bad13f len 324
0xeb4b8439/0x200000000ef35ec8 len 4844
```

Tests added/updated:

- `TestBuildQuestProgressionBundleRewritesSequence`
- `TestDebugAPIQuestProgressionDryRunDoesNotPersist`
- `TestDebugAPIQuestProgressionPersistsMarker`

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the quest persistent-state plus packet-sequence emission deliverable.
- Checked the embedded fixture/builder deliverable for the proven
  `0x975b -> 0x98b4` marker.
- Left live endpoint screenshot verification open.

## Packet Map / Server Notes Update

Updated current-truth docs with the debug endpoint and quest-bundle findings:

- `notes/bap-packet-map.md` now records the live-proven `0x0388` p4 quest
  progression bundle, the embedded `initial_975b_to_98b4` source frame, the
  child token/key/body-length list, and the v2 rewrite boundary.
- `notes/private-server.md` now lists the current v2 debug endpoints:
  `/debug/item_received`, `/debug/quest_progression`,
  `/debug/last_destination`, and `/debug/cutscene_play`, including their
  current support limits.

Tracker update:

- Checked the `notes/bap-packet-map.md` documentation deliverable.
- Checked the `notes/private-server.md` debug endpoint documentation
  deliverable.

## Tower NPC Timeline Analyzer

Added `tools/summarize_tower_npc_timeline.py` to reproduce the key Rahool and
Xander Tower NPC windows from a decrypted BAP capture without manual packet
filtering.

Default command:

```sh
python3 tools/summarize_tower_npc_timeline.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Default windows:

- `rahool=17:12:30..17:13:00`
- `xander_offer=17:13:00..17:13:10`
- `xander_accept=17:14:00..17:14:10`

The tool classifies:

- Rahool generated `0x0385` requests/responses and the p4 inventory mutation.
- Xander kind-`0x05` `sensor_auth_update` action-vector candidate rows.
- The unique Xander kind-`0x15` selector suffix
  `000000c80200000000000000`.
- The matching kind-`0x0b` offer materializer family
  `0x05401d16/0x40aff800` with tail `030000000040000811c9dc50`.
- The later Xander generated `0x0388` accept response that creates compact
  quest kind `0x972c`.
- Selected-account incident bodies that contain the Rahool/Xander compact kind
  markers after the main mutation.

Verification:

```sh
python3 -m py_compile tools/summarize_tower_npc_timeline.py
python3 tools/summarize_tower_npc_timeline.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Key output anchors:

- Rahool decrypt request: `17:12:47.217`, frame `78638`, generated token
  `0x0385`, payload `0385918071800000003518f33e80`.
- Rahool decrypt response: `17:12:47.245`, frame `78639`, p4 sequence
  `0x15f`, tombstones `0x60000019d5b19ad0`, creates
  `0x60000019d5b179f9` compact kind `0x8149`, updates `0xb5df2907` and
  `0xeb4b8439`.
- Xander final pre-selector state: `17:13:04.261`, frame `79684`,
  selected-account kind `0x05`, len `62`, `w24=0x20000082`,
  `w2c=0x20da0575`.
- Xander selector: `17:13:04.286`, frame `79687`, selected-account kind
  `0x15`, suffix `000000c80200000000000000`.
- Xander offer materializer: `17:13:04.448`, frame `79696`,
  selected-account kind `0x0b`, len `1701`, family
  `0x05401d16/0x40aff800`.
- Xander accept: `17:14:04.663`, frame `83593`, generated token `0x0388`,
  followed by p4 sequence `0x161` creating compact quest kind `0x972c`.

Tracker update:

- Checked the Tower NPC layer-separation deliverable.
- Checked the Tower generic-vs-per-interaction documentation deliverable.
- Checked the Rahool specialized-vendor-path decision deliverable.
- Checked the Tower NPC analyzer deliverable.
- Left reusable v2 selected-account/vendor packet builders open.

## `/debug/rahool_decrypt` Embedded Bundle Dispatch

Added a replayable/embedded v2 Rahool decryption response path for the proven
June 16 generated-token `0x0385` decryption result.

Added `v2/internal/bap/rahool_decryption.go`:

- Marker: `rahool_0x0385_engram_to_8149`.
- Source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
  frame `78639`, timestamp `17:12:47.245`, server-to-client BAP `0x7b`.
- Reconstructs the exact captured payload from an explicit prefix, `938`
  repeats of byte word `04000000`, and suffix `0000`.
- Parses the payload as a `ResourceList`, rewrites only the p4 parent
  sequence, and marshals it back.

Parser-backed child headers:

```text
0x0eb6ac38/0x60000019d5b19ad0 len 0
0x0eb6ac38/0x60000019d5b179f9 len 155 kind 0x8149
0xb5df2907/0x4000000007bad13f len 24
0xeb4b8439/0x200000000ef35ec8 len 4389
```

Default endpoint plan:

- BAP id `0x7b`, debug context `2`.
- Default p4 sequence `0x15f`.
- Payload len `4657`.
- Payload SHA-256:
  `861b7be250785c5da71609d46b363a6bd91c45c39028f1930ac41a29af893ecc`.

Added `POST /debug/rahool_decrypt`:

- Supports dry-run packet planning.
- Non-dry-run deletes/consumes engram runtime key `60000019d5b19ad0`.
- Grants decoded runtime key `60000019d5b179f9`, default raw kind `0x8149`.
- Records `progression_json.rahool_decryption_debug`.
- Dispatches debug event `rahool_decryption_bundle`, which active BAP sessions
  translate into the embedded p4 `0x7b` push.

Added `db.Store.DeleteItemByRuntimeKey` for persistent engram consumption.

Tests added/updated:

- `TestBuildRahoolDecryptionBundleRewritesSequence`
- `TestItemGrantEquipMoveTransactions`
- `TestDebugAPIRahoolDecryptDryRunDoesNotPersist`
- `TestDebugAPIRahoolDecryptPersistsStateAndDispatches`

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Checked the Rahool replayable/constructible v2 decryption path deliverable.
- Updated `notes/private-server.md` and `notes/bap-packet-map.md` with the
  Rahool endpoint and embedded fixture details.
- Left in-flow generated `0x0385` handler integration and live Rahool UI
  verification as explicit limitations.

## General Endpoint Constraint Tracker Pass

After the Rahool endpoint landed, the new debug endpoints share the intended
implementation shape:

- `/debug/item_received` uses a constructed runtime-item p4 builder and no
  capture file reads.
- `/debug/quest_progression` uses the embedded frame-`1280` p4 fixture and no
  runtime capture file reads.
- `/debug/rahool_decrypt` uses the embedded frame-`78639` p4 fixture and no
  runtime capture file reads.
- `/debug/last_destination` mutates only persistent progression state and emits
  no packet.
- `/debug/cutscene_play` is an explicit unsupported/negative endpoint and
  emits no packet.

Verification remains:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
python3 -m py_compile tools/summarize_bap_windows.py \
  tools/summarize_pcap_windows.py tools/summarize_tower_npc_timeline.py
git diff --check
```

Results were clean.

Tracker update:

- Checked the general no-runtime-pcap-read, embedded-fixture provenance,
  debug logging, dry-run, persistent-state, and focused-test constraints for
  the new debug endpoint work.
- Left `/debug/item_received` full persistent-selected-reference and visible
  notification deliverables open because the endpoint still lacks a typed
  `0xeb4b8439` selected-reference builder and live toast proof.

## Item Acquisition Lifecycle Recheck

Re-ran existing inventory lifecycle tooling over the June 16 acquisition
windows to tighten the item-received boundary:

```sh
python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:40 --end 17:18:20 \
  --only-created-with-selected-entry --summary \
  --scan-client-key-payloads --scan-client-kind-incidents \
  --scan-selected-key-payloads --timeline

python3 tools/analyze_inventory_lifecycle.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:30 --end 17:13:00 \
  --only-created-with-selected-entry --summary \
  --scan-client-key-payloads --scan-client-kind-incidents \
  --scan-selected-key-payloads --timeline
```

Sterling package opening:

- `17:17:50.153`, context `753`, key `0x60000019d5b180f4`,
  kind `0x954f`, slot `45`, metadata `1,103,-`.
- `17:18:07.501`, context `754`, key `0x60000019d5a3ede0`,
  kind `0x954b`, slot `58`, metadata `1,106,-`.
- `17:18:14.978`, context `755`, key `0x60000019d5b18807`,
  kind `0x954b`, slot `59`, metadata `1,109,-`.
- Each has a follow-up selected-account kind-`0x12` incident carrying the
  compact kind at body offset `0xcf`, but no client-to-server payload carries
  the new runtime key.

Rahool decryption:

- `17:12:47.245`, context `690`, key `0x60000019d5b179f9`,
  kind `0x8149`, slot `74`, metadata `-,91,-`.
- Follow-up selected-account kind-`0x12` at `17:12:48.018` carries `0x8149`
  at body offset `0xcc`.
- The decoded item runtime key appears later in a normal `0x0193` equip/apply
  request at `17:16:08.522`, not in the immediate decryption notification
  window.

Interpretation:

- Persistent item admission is still the p4 `0x7b` runtime+selected-reference
  bundle.
- Selected-account kind-`0x12` incidents are consistent post-admission reports
  for these examples and carry the compact kind, but they do not carry the new
  runtime key and are not yet proven as the short-lived visible toast trigger.

Tracker update:

- Added the lifecycle evidence to the current item-acquisition section.
- Kept the item-received notification sequence, selected-reference builder, and
  live toast verification deliverables open.

## Conditional Deliverable Audit

Rechecked the remaining conditional cutscene and enemy-spawn boxes against the
current evidence.

Cutscene:

- `progress_logs/2026-06-18-cutscene-launch-correlation.md` and
  `notes/quests-cutscenes-inventory-npc-deliverables.md` already contain the
  live negative for standalone cutscene-time packet injection on a compatible
  Tower baseline.
- `POST /debug/cutscene_play` now returns an explicit unsupported response and
  does not pretend to send a packet.
- No server-initiated arbitrary cutscene sequence is currently proven.

Tracker update:

- Checked the conditional server-initiated cutscene endpoint/constructor
  deliverables as not applicable for current evidence. Future proof of a
  server-initiated sequence should become a new supported target, not a runtime
  capture-file read.

Enemy spawns:

- Current BAP/pcap/Demonware analysis leaves no concrete packet as an
  enemy-spawn command candidate.
- No durable video/recording artifact exists under `captures/` that would let
  exact enemy wave visual timestamps be derived in this pass.

Tracker update:

- Checked the conditional "if candidate packets exist, document structure"
  deliverable as not applicable because no candidate survived the protocol
  audit.
- Left exact visual wave correlation open until there is a durable recording or
  exact human timestamp list for individual enemy waves.

## Embedded Sterling Item-Received Bundle

Reworked `/debug/item_received` from the early one-child constructed runtime
row into an embedded acquisition bundle grounded in the already proven Sterling
Treasure p4 update.

Source row:

- `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- frame order `85773`, timestamp `17:18:14.978`, main BAP `0x7b`
- captured context `755`, parent key `0x4000000007bad13f`, sequence `0x18b`
- payload len `518`
- children:
  - `0xeb4b8439/0x200000000ef35ec8`, body len `306`, selected slot `59`,
    metadata `1,109,-`
  - `0x0eb6ac38/0x60000019d5b18807`, body len `155`, compact kind `0x954b`

Implementation:

- Added `v2/internal/bap/item_received.go`.
- The marker is `sterling_0x0192_954b`.
- The builder parses the embedded resource list, rewrites the p4 parent
  key/sequence, rewrites the runtime `0x0eb6ac38` key and compact kind, and
  rewrites the matching key/kind reference inside the opaque `0xeb4b8439`
  selected-character body.
- Added `rewriteResourceListItemReferenceKeyAndKind` for selected-reference
  bit rewrites where both the source runtime key and source compact kind must
  match before mutation.
- `/debug/item_received` now dispatches `item_received_bundle` when
  `dispatch_constructed_inventory=true`. The historical flag name remains for
  request compatibility, but it now sends the acquisition bundle instead of
  `inventory_resource_constructed`.

Default dry-run packet plan:

- BAP `0x7b`, debug context `2`, sequence `0x18b`
- payload len `518`
- SHA-256 `e11d5e3b0da40f33dde84387a13133661b34e6324351c5465f437c0fdf86d263`
- no runtime capture-file reads

Focused verification:

```sh
go test ./v2/internal/bap ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Remaining limitations:

- The visible item-received toast/feed trigger remains unresolved.
- The `0xeb4b8439` selected-character body is still fixture-backed and opaque
  except for targeted key/kind rewrites.
- Persistent DB state does not yet model selected-reference rows or
  acquisition/history counters separately from the emitted packet fixture.

## Xander Tower Vendor Builders

Added reusable v2 packet constructors for the concrete Xander Tower rows
identified in the June 16 capture.

Selected-account builders:

- `BuildXanderPreSelectorState` embeds frame `79684`: selected-account BAP
  `0x09`, kind `0x05`, context `222`, body len `62`, final pre-selector
  classifier (`w24=0x20000082`, `w2c=0x20da0575`). It accepts the live
  selected-account service token and rebuilds the selected-account response
  envelope with `NewSelectedAccountResponse`.
- `BuildXanderOfferMaterializer` embeds frame `79696`: selected-account BAP
  `0x09`, kind `0x0b`, context `223`, body len `1701`, family
  `0x05401d16/0x40aff800`, offer tail `030000000040000811c9dc50`. It also
  accepts the live selected-account service token.

Selected-character/resource builder:

- `BuildXanderQuestAcceptBundle` embeds frame `83595`: main BAP `0x7b`,
  context `697`, p4 parent `0x4000000007bad13f`, captured sequence `0x161`,
  payload len `4573`, SHA-256
  `cd816ff616e3588e11971a96a4c59adefab3f7e04c3711feeaf94f92288868d2`.
- The marker is `xander_0x0388_accept_972c`.
- The builder reconstructs the long selected-character body with a prefix,
  `939` repeats of `80000000`, and suffix. It can rewrite the parent
  sequence, created runtime quest key, and compact kind in both the
  `0x0eb6ac38` runtime row and the `0xeb4b8439` selected-character reference.

Verification:

```sh
go test ./v2/internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
```

Tracker update:

- Checked the Tower vendor reusable-builder deliverable for the concrete
  Xander/Rahool action families currently understood.
- Left any future generic `/debug/vendor_action` or in-flow selected-account
  selector handling as out of scope for this pass.

## RPCS3 Live `/debug/item_received` Verification

Started a v2 server for live endpoint testing:

```sh
go run ./v2/cmd/d1-v2-server serve -db .d1/runlogs/v2-debug-live-20260620/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-debug-live-20260620/traces -seed tower-solo-gold -https-accept-cleartext
```

Boot/provenance notes:

- Recreated `EBOOT.d1serverbase.elf` from patch manifests first, but that
  boot attempted SignOn against `127.0.0.1:443` and produced the title-screen
  "Destiny servers are not available" error because this v2 run was on local
  HTTPS port `8443`.
- Switched to the already prepared
  `EBOOT.1.24.signon8443.signedmanifest.elf`, which reached the Taken King
  title, local SignOn, local content manifest, main BAP, character select, and
  orbit.
- Useful screenshots from this first run:
  `.d1/runlogs/v2-debug-live-20260620/signon8443-title.png`,
  `.d1/runlogs/v2-debug-live-20260620/post-login-wait.png`,
  `.d1/runlogs/v2-debug-live-20260620/after-pad-clear-cross.png`, and
  `.d1/runlogs/v2-debug-live-20260620/orbit-wait-20s.png`.
- Character select initially appeared input-stuck, but the problem was stale
  remote-pad state/cursor placement. `python3 tools/rpcs3ctl.py pad clear --all`
  followed by a longer remote `cross` press selected the highlighted character
  and reached orbit.

First live endpoint call:

```sh
curl -s -X POST http://127.0.0.1:8080/debug/item_received -H 'Content-Type: application/json' -d '{"raw_bap_kind":"0x954b","name":"Live Debug Sterling","bucket":"primary","container":"backpack","dispatch_constructed_inventory":true}'
```

Result:

- API persisted item key `0x60000019d457b198`, kind `0x954b`, and recorded
  `item_received_bundle` event id `1`.
- Server sent BAP `0x7b` context `2`, payload len `518`, sequence `395`
  (`0x18b`), SHA-256
  `26570ced8a18e3481fb2bdafe4bd1bb7f873375cf138c718b8dc42b2f20201ab`.
- The client immediately sent BAP `0x00ab` and then closed main BAP. Screenshot
  `.d1/runlogs/v2-debug-live-20260620/after-item-received.png` shows
  `porpoise`.

Sequence hypothesis and patch:

- The first run used the captured p4 sequence `0x18b`, while the live session
  snapshot before dispatch showed `next_resource_sequence=56`.
- Patched `/debug/item_received`, `/debug/quest_progression`, and
  `/debug/rahool_decrypt` so omitted live request sequences are recorded as
  `0` in the debug event payload. The BAP session already interprets
  `sequence=0` as "use `nextResourceSeq(ctx)`".
- Dry-run packet plans still use captured defaults (`0x18b`, `0x107`,
  `0x15f`) so deterministic fixture hashes remain stable.

Fresh retest:

- Restarted server with DB/run dir
  `.d1/runlogs/v2-debug-live-20260620-seqfix`.
- RPCS3's explicit boot-path start initially sat in PINE `shutdown`, but the
  default game-id start settled after about 20 seconds and used local SignOn,
  local content manifest, main BAP, character select, and orbit.
- Important screenshots:
  `.d1/runlogs/v2-debug-live-20260620-seqfix/default-start-wait.png`,
  `.d1/runlogs/v2-debug-live-20260620-seqfix/after-content-wait.png`,
  `.d1/runlogs/v2-debug-live-20260620-seqfix/after-titan-cross.png`, and
  `.d1/runlogs/v2-debug-live-20260620-seqfix/orbit-before-item.png`.
- Before the second endpoint call, `/debug/sessions` showed `next_resource_sequence=56`.

Second live endpoint call used the same request shape, now with event
`sequence=0`. Server log confirmed the actual emitted BAP `0x7b` used live
resource sequence `56`, payload len `518`, SHA-256
`7e6cac82cf65c23b20d828678e57b308bb80a677dda6c836f40b9f69ff3da26f`.

Result:

- The sequence fix worked mechanically.
- The client still sent `0x00ab`, closed main BAP, and displayed `porpoise`;
  screenshot
  `.d1/runlogs/v2-debug-live-20260620-seqfix/after-item-seqfix.png`.
- Current interpretation: the remaining live failure is not just parent p4
  sequencing. The embedded `0xeb4b8439` selected-character body is probably not
  coherent with the active orbit session/current selected-reference state, or
  the visible-notification path needs an adjacent selected-account incident or
  generated completion not included in this p4-only injection.

Verification after patch:

```sh
gofmt -w v2/internal/debugapi/server.go v2/internal/debugapi/server_test.go
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Tracker update:

- Left `/debug/item_received` live verification open.
- Updated current notes to record that live p4 sequence is handled but the
  embedded selected-reference/body coherence still causes `porpoise`.

## RPCS3 Live `/debug/item_received` App-Context Retest

Rechecked the item-received live failure after noticing that late constructed
resource pushes still used a low BAP context. The initial context-fix attempt
changed `/debug/item_received`, `/debug/quest_progression`,
`/debug/rahool_decrypt`, and constructed inventory pushes to allocate a context
instead of hardcoding `2`, but the allocator itself still started at `1` and
did not observe normal live BAP contexts.

Patch:

- `v2/internal/bap/server.go`: encrypted inbound contexts and queued encrypted
  outbound contexts now reserve `nextAppSequence` above the highest observed
  context. Debug pushes therefore allocate above the live keepalive/generated
  context range.
- `v2/internal/db/store.go`: `NextAppSequence` now honors the caller's seed
  when the DB row is behind the in-memory session allocator.

Verification:

```sh
gofmt -w v2/internal/bap/server.go v2/internal/db/store.go
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

Live run:

- Run directory: `.d1/runlogs/v2-debug-live-20260620-appseqfix`.
- The patched server reached title, character select, and orbit. The reliable
  character-select path was `tools/rpcs3ctl.py cursor click --x 752 --y 320`.
- At character select, `/debug/sessions` showed `next_app_sequence=18`, proving
  the allocator was no longer stuck at `1`.
- After selecting the Titan and reaching orbit, `/debug/sessions` showed
  `next_resource_sequence=56` and `next_app_sequence=72`.
- `POST /debug/item_received` persisted key `0x60000019d457b198`, kind
  `0x954b`, and dispatched `item_received_bundle`.
- Server log for the dispatch:
  `BAP 0x7b context=83 sequence=56 payload_len=518 sha256=7e6cac82cf65c23b20d828678e57b308bb80a677dda6c836f40b9f69ff3da26f`.
- The client immediately sent encrypted BAP `0x00ab` on context `83`, then
  closed main BAP. Screenshot
  `.d1/runlogs/v2-debug-live-20260620-appseqfix/after-item-immediate.png`
  shows `porpoise`.

Conclusion:

- The low-context hypothesis is ruled out for the current embedded Sterling
  debug item bundle. The server now emits the bundle with a fresh context above
  the live session range, but the client still rejects it.
- Combined with the earlier captured-sequence and live-sequence negatives, the
  remaining gap is the packet/state payload itself: likely selected-character
  `0xeb4b8439` reference-body coherence, acquisition/history counters, an
  adjacent selected-account incident, or a generated-completion/notification
  companion not covered by the p4-only injection.

## RPCS3 Live `/debug/item_received` Captured-Key Control

Ran one more focused control to test whether the app-context failure was caused
by incomplete runtime-key rewriting. The request forced the original captured
Sterling runtime key:

```sh
curl -s -X POST http://127.0.0.1:8080/debug/item_received -H 'Content-Type: application/json' -d '{"runtime_key_hex":"60000019d5b18807","raw_bap_kind":"0x954b","name":"YELLOW CHROMA","bucket":"primary","container":"backpack","quantity":3,"stack_count":3,"dispatch_constructed_inventory":true}'
```

Live run:

- Run directory: `.d1/runlogs/v2-debug-live-20260620-capturedkey`.
- Before dispatch, `/debug/sessions` showed `next_resource_sequence=56` and
  `next_app_sequence=73`.
- The endpoint persisted the original captured runtime key
  `0x60000019d5b18807`, kind `0x954b`, stack count `3`.
- Server log for the dispatch:
  `BAP 0x7b context=82 sequence=56 payload_len=518 sha256=f92dc395c471bfde82e1a1cac649f4bbff067d6220c84c0ecb443294e7391cee`.
- The client immediately sent encrypted BAP `0x00ab` on context `82`, then
  closed main BAP. Screenshot
  `.d1/runlogs/v2-debug-live-20260620-capturedkey/after-captured-key-item.png`
  shows `porpoise`.

Conclusion:

- The generated runtime key rewrite is not the sole blocker. Even the original
  captured key and kind are rejected when that June 16 Sterling bundle is
  injected into the current v2 `tower-solo-gold` orbit state.
- This points to broader state coherence: selected-reference high-water/count,
  sparse-slot neighborhood, current selected-character snapshot, acquisition
  history, or an adjacent selected-account/generated message missing from the
  p4-only debug injection.

## V2 Selected-Reference Builder Port

Ported the narrow sparse selected-character reference encoder from the older
server package into v2:

- Added `v2/internal/bap/selected_reference.go`.
- Added `v2/internal/bap/selected_reference_test.go`.
- The builder emits the known `0xeb4b8439/0x200000000ef35ec8` selected-
  character sparse delta body for the `root.0.3.1` 320-slot array, with the
  observed `0x80000000` count/metadata bias.
- Tests cover the Xander quest slot (`282`, kind `0x972c`), the active quest
  progression slot (`278`, kind `0x98b5`), Sterling slot `59` (`0x954b`), slot
  validation, duplicate rejection, and count overflow.

Verification:

```sh
gofmt -w v2/internal/bap/selected_reference.go v2/internal/bap/selected_reference_test.go
go test ./v2/internal/bap
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
```

Interpretation: this is a reusable typed building block for the remaining
`/debug/item_received` coherence fix, but the endpoint still uses the embedded
Sterling bundle by default. Do not mark live item notification verification
complete until the typed selected-reference state is wired into the packet plan
and accepted by the client.

## RPCS3 Live `/debug/quest_progression` Endpoint Retest

Ran a live v2 endpoint verification for the already-understood active Titan
quest marker after the app-context allocator fix.

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-quest-progress
```

Server command:

```sh
go run ./v2/cmd/d1-v2-server serve -db .d1/runlogs/v2-debug-live-20260620-quest-progress/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-debug-live-20260620-quest-progress/traces -seed tower-solo-gold -https-accept-cleartext
```

The run reached character select and orbit using the same reliable input path
as the item tests:

```sh
python3 tools/rpcs3ctl.py cursor click --x 752 --y 320 --tolerance 45 --samples 2 --click-duration 0.2 --trace .d1/runlogs/v2-debug-live-20260620-quest-progress/titan-click-trace.jsonl
```

Pre-dispatch state:

- Screenshot:
  `.d1/runlogs/v2-debug-live-20260620-quest-progress/orbit-before-quest.png`.
- `/debug/sessions` showed `next_resource_sequence=56` and
  `next_app_sequence=84`.

Endpoint command shape, with the screenshot intentionally taken one second
after the POST:

```sh
python3 -c 'import json, subprocess, time, urllib.request; data=json.dumps({"marker":"initial_975b_to_98b4","sequence":263}).encode(); req=urllib.request.Request("http://127.0.0.1:8080/debug/quest_progression", data=data, headers={"Content-Type":"application/json"}, method="POST"); print(urllib.request.urlopen(req, timeout=10).read().decode()); time.sleep(1); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-quest-progress/after-quest-progression-1s.png"], check=False)'
```

Result:

- The endpoint persisted `progression_json.quest_progression_debug` and
  dispatched event `quest_progression_bundle`.
- Server dispatch log:
  `BAP 0x7b context=89 sequence=263 payload_len=5630 sha256=5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`.
- The client immediately sent encrypted BAP `0x00ab` on context `89`.
- About five seconds later the main BAP session closed.
- Screenshots
  `.d1/runlogs/v2-debug-live-20260620-quest-progress/after-quest-progression-1s.png`
  and
  `.d1/runlogs/v2-debug-live-20260620-quest-progress/after-quest-progression-final.png`
  show `porpoise`.

Conclusion:

- The current v2 endpoint path is not live-accepted despite using the
  previously live-proven marker and sequence `0x107`.
- The older proof in
  `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` remains the target
  protocol evidence: a state-coherent quest push can update the Quest UI and
  keep the client connected.
- The endpoint implementation is missing some surrounding state/cadence from
  that successful run, or the current `tower-solo-gold` orbit state is not the
  same active-quest state as the successful quest-push baseline.
- Leave the live endpoint verification checkbox open.

## `/debug/item_received` Typed Selected-Reference Variant

Wired the selected-reference encoder into `/debug/item_received` as an
explicit A/B option:

- Request fields:
  `selected_reference_mode`, `selected_reference_count`, and `selected_slot`.
- Default `selected_reference_mode` remains `embedded`, preserving the captured
  Sterling `0xeb4b8439` body with targeted key/kind rewrites.
- `selected_reference_mode:"typed_sparse"` replaces the selected-character
  child with a body built by `BuildSelectedReferenceDeltaBody`.
- For the Sterling fixture defaults, the typed selected child is slot `59`,
  count `112`, metadata `1,109,-`.

Implementation updates:

- `v2/internal/bap/item_received.go` now accepts typed selected-reference
  options and constructs the sparse `0xeb4b8439` body when requested.
- `v2/internal/debugapi/server.go` exposes the request fields, includes them
  in dry-run packet plans, and records them into `item_received_bundle` debug
  event payloads.
- `v2/internal/bap/server.go` passes the same fields through live BAP
  dispatch.

Tests added:

- `TestBuildItemReceivedBundleTypedSelectedReference`.
- `TestDebugAPIItemReceivedTypedSelectedReferenceDryRun`.

Verification:

```sh
gofmt -w v2/internal/bap/item_received.go v2/internal/bap/server.go v2/internal/debugapi/server.go v2/internal/bap/projector_test.go v2/internal/debugapi/server_test.go
go test ./v2/internal/bap ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

## RPCS3 Live `/debug/item_received` Typed Selected-Reference Control

Ran a live A/B control to test whether replacing the embedded Sterling
selected-reference body with the typed sparse selected-reference body avoids
the `0x00ab` rejection.

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-typedselected
```

Endpoint command shape, again taking a screenshot one second after the POST:

```sh
python3 -c 'import json, subprocess, time, urllib.request; data=json.dumps({"runtime_key_hex":"60000019d5b18807","raw_bap_kind":"0x954b","name":"YELLOW CHROMA typed selected","bucket":"materials","container":"backpack","quantity":3,"stack_count":3,"selected_reference_mode":"typed_sparse","selected_reference_count":112,"selected_slot":59,"dispatch_constructed_inventory":True}).encode(); req=urllib.request.Request("http://127.0.0.1:8080/debug/item_received", data=data, headers={"Content-Type":"application/json"}, method="POST"); print(urllib.request.urlopen(req, timeout=10).read().decode()); time.sleep(1); subprocess.run(["python3","tools/rpcs3ctl.py","screenshot",".d1/runlogs/v2-debug-live-20260620-typedselected/after-typed-item-1s.png"], check=False)'
```

Pre-dispatch state:

- Screenshot:
  `.d1/runlogs/v2-debug-live-20260620-typedselected/orbit-before-item.png`.
- `/debug/sessions` showed `next_resource_sequence=56` and
  `next_app_sequence=61`.

Dry-run/API packet plan for the same request shape:

- selected-reference mode `typed_sparse`.
- selected child body len `225`.
- runtime child body len `155`.
- deterministic plan sequence `0x18b`, payload len `437`, SHA-256
  `af69a5266ecef70404c11c828ad3292cb263aabb4a77f53ddde0e3cfa6373947`.

Live dispatch result:

- The endpoint persisted the original captured runtime key
  `0x60000019d5b18807`, kind `0x954b`, stack count `3`.
- Server dispatch log:
  `BAP 0x7b context=67 sequence=56 payload_len=437 sha256=27556135ea2ade7756ba6e564918fff57bd5fbbb7d3af458e14d07d0eab2ba7f`.
- The client immediately sent encrypted BAP `0x00ab` on context `67`, then
  closed main BAP.
- Screenshot
  `.d1/runlogs/v2-debug-live-20260620-typedselected/after-typed-item-1s.png`
  shows `porpoise`.

Conclusion:

- The embedded Sterling selected-reference body shape is not the sole blocker.
  A typed sparse selected-reference child with the same slot/key/kind/metadata
  still fails in the current v2 `tower-solo-gold` orbit state.
- Remaining item-received hypotheses are broader state/cadence issues:
  selected-reference DB/persistent count history, acquisition/history counters,
  high-water selected-character fields outside the sparse delta, an adjacent
  selected-account incident, a generated-completion companion, or an orbit
  state mismatch relative to the earlier accepted Sterling proof.

## RPCS3 Live `/debug/last_destination` Scalar Relog Check

Ran a live relog check for the new persistent last-destination state endpoint.

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-lastdestination
```

Before starting RPCS3, called:

```sh
curl -s -X POST http://127.0.0.1:8080/debug/last_destination -H 'Content-Type: application/json' -d '{"character_id":"titan-light8","destination":"moon"}'
```

The endpoint persisted:

```json
{
  "first_run_cinematics_played": true,
  "last_destination": "moon",
  "last_destination_debug_set": true,
  "orbit_background": "moon"
}
```

Then booted RPCS3, selected the Titan, and reached orbit. After relog,
`GET /debug/characters` still showed the Moon values in
`progression_json`, proving the DB state survived the login/load path.

Result:

- Screenshot
  `.d1/runlogs/v2-debug-live-20260620-lastdestination/orbit-after-moon-set.png`
  still shows the normal Earth orbit backdrop.
- The BAP session stayed connected until shutdown; this was not an error-screen
  failure.

Conclusion:

- The scalar fields `progression_json.last_destination` and
  `progression_json.orbit_background` are useful persistent server state, but
  the current client projection does not consume them.
- The earlier Moon backdrop proof still requires a coherent Moon-unlocked
  selected-inventory/progression snapshot. The live relog checkbox remains open
  for a future implementation that projects those fields into the actual
  selected-character/resource rows.

## In-Flow Generated `0x0192` Sterling Handler

Re-read the tight Sterling acquisition window around `17:18:14`:

```sh
python3 tools/diff_bap_capture.py timeline \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:17:35 --end 17:18:25 --payloads
```

The important cadence for the third Sterling `0x954b` item is:

- Client main BAP `0x0a`, context `1161`, generated token `0x0192`, payload
  `019200000000000000004af14000000080`.
- Server main BAP `0x7b`, context `755`, p4 parent sequence `0x18b`, children
  `0xeb4b8439/0x200000000ef35ec8` len `306` and
  `0x0eb6ac38/0x60000019d5b18807` len `155`, kind `0x954b`.
- Server main BAP `0x0b`, context `1161`, generated completion payload
  `00c801921800000000`.
- Follow-up selected-account kind-`0x12` incident bodies carry the compact kind
  but not the new runtime key.

This strongly suggests the current out-of-band `/debug/item_received` orbit
push is missing the live generated-request/completion cadence, even though it
uses the same p4 admission bundle.

Implemented the first in-flow version in v2:

- `v2/internal/bap/generated.go` adds `GeneratedTokenUseRewardPackage`
  (`0x0192`) and `ParseUseRewardPackageRequest`.
- `v2/internal/bap/server.go` handles `GeneratedTokenUseRewardPackage` by
  allocating/persisting a debug Sterling `0x954b` item, building the embedded
  Sterling item-admission bundle with the live p4 sequence, enqueueing BAP
  `0x7b` first, and enqueueing the captured-shape zero-sequence generated
  completion second on the original client request context.
- This is intentionally separate from `/debug/item_received`: it only fires
  when the client performs a real `0x0192` package-use action.

Added tests:

- `TestGeneratedRequestParsers` now locks down the captured
  `019200000000000000004af14000000080` request body.
- `TestGeneratedUseRewardPackagePersistsAndRespondsWithItemBundle` seeds
  capture-matching app/resource sequences, calls `handleGenerated`, verifies a
  two-message response batch (`0x7b` then `0x0b`), checks p4 sequence `0x18b`,
  checks runtime kind `0x954b`, and confirms the new runtime item persisted in
  the DB.

Verification:

```sh
go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

Result:

```text
ok  	github.com/kallsyms/d1-server/v2/internal/bap
ok  	github.com/kallsyms/d1-server/v2/internal/db
ok  	github.com/kallsyms/d1-server/v2/internal/debugapi
```

## Addendum: `0x0192` Corpus Shape And In-Flow Persistence

Tightened the generated-exchange tooling and reran the item-family corpus
checks.

Commands:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic \
  --token-summary --summary-token 0x0192 --summary-token 0x0385 \
  --summary-token 0x0388 --creation-summary --totals-only \
  --scan-kind-payloads --kind-hit-window 2.5

python3 tools/diff_bap_capture.py exchange --token 0x0192 --scan-keys \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py exchange --token 0x0385 --scan-keys \
  --start 17:12:30 --end 17:12:55 \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl

python3 tools/diff_bap_capture.py exchange --token 0x0388 --scan-keys \
  --start 16:26:00 --end 16:26:20 \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Results:

- The durable corpus currently has exactly three `0x0192` generated requests,
  all in the June 16 Sterling window, all len `17`, all `package_key=0`.
- The three `0x0192` tails are `4af14000000180`, `4af14000000100`, and
  `4af14000000080`.
- Each `0x0192` request is answered by a p4 `0x7b` selected-character
  item-admission bundle followed by generated status `00c8 0192` with sequence
  reference `0`.
- Rahool's decryption completion uses sequence reference `0x15f0` for p4
  sequence `0x15f`; the quest `0x0388` completion uses `0x0f0` for p4 sequence
  `0x0f`.
- The three Sterling-created rows still have zero later runtime-key client
  hits and three compact-kind-only selected-account kind-`0x12` incident hits.

Implementation follow-up:

- `tools/diff_bap_capture.py exchange` now prints decoded `0x0192` package
  key/tail, known `0x0385`/`0x0388` markers, and explicit generated-completion
  sequence refs instead of `seq=*`.
- The v2 in-flow `GeneratedTokenUseRewardPackage` handler now persists the
  same selected-reference sidecar used by `/debug/item_received`: slot `59`,
  selected count `112`, metadata `1,109,-`, source
  `sterling_0x0192_954b`.
- `TestGeneratedUseRewardPackagePersistsAndRespondsWithItemBundle` now asserts
  the selected-reference sidecar along with the runtime item row and two-message
  response batch.

Verification:

```sh
python3 -m py_compile tools/diff_bap_capture.py \
  tools/summarize_bap_windows.py tools/summarize_pcap_windows.py \
  tools/summarize_tower_npc_timeline.py

go test ./v2/internal/bap ./v2/internal/db ./v2/internal/debugapi
```

## Addendum: `/debug/item_received` Sequence-Fix Live Positive

After the quest retest exposed stale p4 resource-sequence allocation, I reran
the out-of-band item admission endpoint. The earlier item negatives reused p4
sequence `0x38` / decimal `56` after replayed fixture resources had already
advanced the client-visible p4 stream.

Run directory:

```text
.d1/runlogs/v2-debug-live-20260620-item-seqfix/
```

Procedure:

- Started v2 with a fresh `tower-solo-gold` DB, SignOn HTTPS on `8443`, and
  trace dir `.d1/runlogs/v2-debug-live-20260620-item-seqfix/traces`.
- Booted
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- Ran
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml`
  and reached the Quest page.
- Before the POST, `/debug/sessions` showed `next_resource_sequence=60`
  (`0x3c`) and `next_app_sequence=79`.
- Posted `/debug/item_received` with `raw_bap_kind=0x954b`,
  `name="YELLOW CHROMA seqfix"`, `bucket=materials`, `container=backpack`,
  `quantity=3`, `stack_count=3`, and `dispatch_constructed_inventory=true`.

Protocol evidence:

```sh
python3 tools/diff_bap_capture.py timeline \
  .d1/runlogs/v2-debug-live-20260620-item-seqfix/traces/decrypted_bap.jsonl \
  --around 03:34:26 --seconds 12 --payloads
```

- Server sent BAP `0x7b`, context `83`, payload len `518`, SHA-256
  `57fb7b513a3d36767a58fd4806f6a3fb7a45f7fb6ea5116be500423673c5c541`.
- The p4 parent was `0x4000000007bad13f`, sequence `0x3c`, flags `0`, with
  `0xeb4b8439/0x200000000ef35ec8` len `306` and
  `0x0eb6ac38/0x60000019d457b198` len `155`.
- The runtime child decoded as compact kind `0x954b`.
- The client did not send `0x00ab`; it kept polling normally.

Screenshot and state evidence:

- `current-before-item.png` shows the Quest page before the POST.
- `after-item-seqfix-1s.png` shows the right-side item feed containing
  `Yellow Chroma`.
- `after-item-seqfix-5s.png` shows the feed faded and the Quest page stable.
- After two `R1` presses, `after-item-seqfix-inventory.png` shows the new
  `Yellow Chroma` in Materials as stack `3`.
- SQLite row:
  `60000019d457b198|38219|YELLOW CHROMA seqfix|materials|backpack|3`.

Reload persistence proof:

- Reused the same SQLite DB and restarted the server with trace dir
  `.d1/runlogs/v2-debug-live-20260620-item-seqfix-reload/traces`.
- Booted the same ELF and reran
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml`
  into `.d1/runlogs/v2-debug-live-20260620-item-seqfix-reload/flow-select-titan-quests`.
- The flow completed successfully, and
  `inventory-after-reload.png` shows the Yellow Chroma material still present
  after reconnect/reload. The DB row still records stack count `3`; the grid
  screenshot itself is not a reliable count proof after reload because stack
  count text is not shown clearly on that material slot.

Implementation cleanup:

- `POST /debug/item_received` now reports omitted non-dry-run sequences like
  `/debug/quest_progression`: the response uses
  `live_next_resource_sequence`, records the deterministic template sequence
  separately, and marks the live payload hash as sequence-dependent.
- `known_incomplete` now says notification-only behavior without inventory
  admission has not been separated.
- `TestDebugAPIItemReceivedPersistsAndDispatchesItemBundle` now asserts the
  live-allocation response metadata.

Conclusion:

- `/debug/item_received` is live-verified for the embedded Sterling-style
  `0x954b` marker. The accepted minimum is a coherent p4 `0x7b` admission
  bundle (`0xeb4b8439` selected-reference plus `0x0eb6ac38` runtime item) sent
  with a fresh p4 sequence and backed by persisted DB item/selected-reference
  state.
- A separate notification-only packet/row has not been found. The live result
  proves the visible feed can be produced by the same admission bundle that
  makes inventory coherent.

## Addendum: Enemy-Wave Visual Correlation Closed Negative

Re-audited the remaining open spawn deliverable. The tracker still asked for
correlation against "the recording", but the durable capture directory contains
no recording artifact:

```sh
find captures/ps3/traffic/20260616-161919 -maxdepth 3 -type f | sort
```

Files present are the LOG, metadata, pcap, decrypted BAP/Demonware JSONL, DNS
and HTTPS logs, and capture certificates. `capture_metadata.json` names only
network/log outputs; it has no video/screenshot field.

Broader local search:

```sh
find /Users/nickgregory \
  -path /Users/nickgregory/Library -prune -o \
  -path /Users/nickgregory/dev/d1/.git -prune -o \
  -type f \( -iname '*.mp4' -o -iname '*.mov' -o -iname '*.mkv' \
    -o -iname '*.webm' -o -iname '*.avi' -o -iname '*.m4v' \) -print

mdfind '((kMDItemContentTypeTree == "public.movie") || (kMDItemContentTypeTree == "public.image")) && (kMDItemFSName == "*20260616*" || kMDItemFSName == "*2026-06-16*" || kMDItemFSName == "*Destiny*" || kMDItemFSName == "*RPCS3*" || kMDItemFSName == "*rpcs3*")'
```

Result:

- The only movie files found outside `~/Library` were VS Code extension demo
  videos, not gameplay recordings.
- The local ignored `.d1/screenshots/rpcs3-20260616-*.png` corpus has many
  still images, but representative samples around the capture-clock windows
  are not story combat:
  - `.d1/screenshots/rpcs3-20260616-163319.png`: character select.
  - `.d1/screenshots/rpcs3-20260616-163839.png`: character select.
  - `.d1/screenshots/rpcs3-20260616-164445.png`: character select.
  - `.d1/screenshots/rpcs3-20260616-165154.png`: character select/log-in UI.
- There is no `16:48` screenshot for the broad mid-mission combat window, and
  no local still sequence that can identify individual enemy wave appearances.

Conclusion:

- The exact visual-correlation deliverable cannot be performed against the
  current artifacts because the required recording or exact wave timestamp list
  does not exist locally.
- This closes the deliverable as a negative/not-applicable result rather than a
  pending packet-analysis task. The packet-side spawn conclusion remains
  unchanged: sampled BAP/pcap windows show no discrete server-mediated enemy
  wave command, and client-side activity scripting is the best current model.
