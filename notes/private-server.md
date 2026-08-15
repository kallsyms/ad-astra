# Local Private Server

The Go server module is `github.com/kallsyms/d1-server`.

This note is the current server reference. Old Stage20 synthetic-bootstrap
iteration notes were removed from the live reference set; use the capture and
replay notes for current protocol direction.

For current local RPCS3 rendering corruption work, see
`notes/rpcs3-graphics.md`.

## Development Run

Default unprivileged run:

```sh
go run ./cmd/d1-server
```

Default listeners:

- HTTP: `127.0.0.1:8080`
- HTTPS: `127.0.0.1:8443`
- STUN/UDP: `127.0.0.1:3478`, `127.0.0.1:3074`

For RPCS3 or PS3 capture paths that redirect real game HTTPS to local port
443, use privileged ports:

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key
```

Do not bind UDP `3658` in the server. RPCS3 needs that port for its P2P socket
and can pause with `SYS_NET_EADDRINUSE` if the local server owns it first.

## Split Loopback NAT Layout

For local RPCS3 NAT/STUN testing, keep fake STUN separate from the game socket:

```sh
sudo ifconfig lo0 alias 127.0.0.2 255.255.255.255
python3 tools/rpcs3ctl.py network --bind-address 0.0.0.0 --swap-list 'dev-stun.demonware.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1'
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074
```

Do not leave RPCS3's global `Net: Bind address` forced to `127.0.0.1`; that
can break RPCN login. Use `0.0.0.0` unless deliberately testing bind behavior.

## Implemented Surfaces

The server currently handles or stubs:

- Bungie SignOn binary response
- Demonware bdAuth JSON response, with client-side auth validation patched in
  current local workflows
- STUN binding requests
- Demonware NAT type discovery packets
- Demonware NAT traversal keepalive logging/swallowing
- Demonware lobby TCP 210 header/client-auth/auth-done handshake
- BAP clear preface/login/session setup enough to support capture replay
- BAP capture replay/minimization modes
- `motd`, `version`, `manifest`, `content`, `ticket_drop`, and unknown HTTP
  path discovery stubs

Unexpected HTTP requests are logged with host, path, query, content type, and a
small body hex dump. Treat those logs and the real PS3 capture as the next-route
source of truth.

## Current Direction

The current goal is no longer blind synthetic Stage20 payload guessing. The
updated 1.24/Taken King client reaches character selection when driven by the
real PS3 capture/replay path.

Current reference inputs:

- PS3 replay baseline: `captures/ps3/traffic/20260529-003132`
- decrypted BAP JSONL: `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl`
- built-in replay alias: `-bap-replay-capture titan-light8`
- captured content manifest: `captures/ps3/content/cdn-manifest-51273.pb`
- replay milestone: `progress_logs/bap-replay-character-select-20260528.md`
- packet map/current RE: `notes/bap-packet-map.md`
- schema bitstream: `notes/bap-schema-bitstream.md`

Current v2 seeds:

- `tower-solo-gold` remains the capture-backed minimal baseline.
- `d1-showcase` layers 14 iconic weapons and seven major quest steps onto a
  fresh baseline database for demos. Package oddities, exact public/raw IDs,
  caveats, and the reproducible manifest scan are documented in
  `notes/package-item-quest-showcase.md`.
- `none` creates only the schema.

Current v2 debug HTTP endpoints:

- `GET /debug/unlock_flags`: lists the 1,628 selected-character unlock-flag
  definitions from active investment row `0x80a5f249` in
  `ps3_investment_globals_012f_4`. Each result includes the source slot/record
  index, public hash, and runtime ID in numeric and hex forms. The endpoint
  reports package/tag/reference/SHA provenance and explicitly reports that the
  source table has no names. Evidence-qualified `name`, `usage_count`, and
  structured `usages` fields are derived from active Director expressions,
  node requirements, and public-manifest consumers; they mean "used by," not
  "exclusively controls." Live Venus/Reef, Mars, and Dreadnaught conclusions
  remain separate RE annotations. Exact `source_slot`, `public_hash`, and
  `runtime_id` query filters, `used_only=true`, and a `q` search over names and
  usage evidence are supported. The generated readable index is
  `notes/director-unlock-slot-catalog.md`.
- `GET /debug/character_unlock_flags` and
  `POST /debug/character_unlock_flags`: inspect and mutate per-character
  selected-character unlock statuses. GET returns the effective projected
  three-bit value plus whether a persistent override exists for each row; use
  `character_id`, the same exact ID filters as the registry endpoint, and
  `explicit_only=true` as needed. POST selects one canonical row by any
  consistent combination of `source_slot`, `public_hash`, or `runtime_id` and
  requires the raw integer `value` in the inclusive range `0..7`. It does not
  accept or coerce a Boolean `enabled` value: all three serialized bits remain
  directly controllable for RE work.
  `action:"clear"` removes the override and restores the underlying captured
  fixture/destination projection value. Overrides live under
  `progression_json.unlock_flags` and are applied last to either known full
  selected-character body layout. They take effect on the next selected-
  character inventory projection, normally character select or relog; this
  endpoint does not synthesize an immediate live BAP push.

  ```sh
  curl 'http://127.0.0.1:8080/debug/unlock_flags?source_slot=70'
  curl 'http://127.0.0.1:8080/debug/unlock_flags?used_only=true&q=regicide'
  curl 'http://127.0.0.1:8080/debug/character_unlock_flags?source_slot=70'
  curl -X POST http://127.0.0.1:8080/debug/character_unlock_flags \
    -H 'Content-Type: application/json' \
    -d '{"source_slot":70,"value":5}'
  curl -X POST http://127.0.0.1:8080/debug/character_unlock_flags \
    -H 'Content-Type: application/json' \
    -d '{"action":"clear","source_slot":70}'
  ```
- `POST /debug/item_received`: live-verified item grant/feed path. It supports
  dry-run, persistent DB item creation, selected-reference persistence,
  deterministic runtime-key generation, and an opt-in `item_received_bundle`
  dispatch using the embedded June 16 Sterling acquisition p4 `0x7b` bundle.
  The packet path covers the runtime `0x0eb6ac38` row plus targeted key/kind
  rewrites inside the `0xeb4b8439` selected-character reference body, without
  runtime capture reads. It also supports
  `selected_reference_mode:"typed_sparse"` to replace the embedded
  `0xeb4b8439` body with the v2 sparse selected-reference builder for A/B
  tests, but that typed variant is not live-accepted yet. After fixing p4
  resource sequence observation, the 2026-06-20 live run sent the embedded
  bundle out-of-band with live p4 sequence `0x3c`, BAP context `83`, payload
  len `518`, and SHA-256
  `57fb7b513a3d36767a58fd4806f6a3fb7a45f7fb6ea5116be500423673c5c541`; the
  client stayed connected, showed the right-side feed containing
  `Yellow Chroma`, and displayed the item in Materials. A fresh reload against
  the same SQLite DB still showed the material, while the DB retained
  `stack_count=3`. The endpoint still lacks proven independent
  acquisition/history counters and has not separated notification-only behavior
  from inventory admission. Separately, main BAP now has an in-flow
  generated `0x0192` package-use handler for the captured Sterling cadence:
  when the client sends `019200000000000000004af14000000080` (package key
  `0`, tail `4af14000000080`), v2 persists a new `0x954b` item plus the same
  selected-reference sidecar used by `/debug/item_received`, sends the
  item-admission p4 bundle first, then sends the zero-sequence generated
  completion on the client request context. The durable corpus only has three
  `0x0192` requests, all keyless Sterling opens with 17-byte payloads. This
  path is mechanically tested but not yet live-proven to show the transient
  toast. The current v2 seed also does not expose the Sterling package UI
  state that makes the client send `0x0192`; the capture shows repeated
  `0x0195` claim/container requests before the keyless `0x0192` requests, and
  `0x4af1` appears in the generated request tail rather than as a proven
  insertable runtime item row. v2 now recognizes that exact zero-key `0x0195`
  claim/container shape (`operation=0x9495`, tail `96158000000100`) and answers
  with the embedded p4 `b5df2907`/`eb4b8439` container delta plus generated
  completion instead of routing it through the generic vault item-move path.
  `/debug/item_received` also has an experimental
  `dispatch_generated_completion` flag that appends the captured `0x0192`
  completion to the out-of-band push; the 2026-06-20 live run still closed
  main BAP and showed `weasel`, so this does not replace the missing real
  client request context.
- `POST /debug/quest_progression`: supports the live-proven
  `initial_975b_to_98b4` marker. It persists
  `progression_json.quest_progression_debug` and dispatches the embedded p4
  BAP `0x7b` bundle from June 16 frame `1280`, with parent sequence defaulted
  to `0x107` for dry-run/template plans and overrideable through `sequence`;
  live dispatch with no `sequence` uses the session's next p4 resource
  sequence. Debug dispatch normally sends the captured p0 companion row before
  p4, and `skip_companion_state:true` reproduces the earlier p4-only raw push
  shape. The raw marker is proven by the
  earlier `.d1/runlogs/quest-push-initial-975b-seq107-20260618/` run, but the
  current v2 endpoint retests in
  `.d1/runlogs/v2-debug-live-20260620-quest-progress/` and
  `.d1/runlogs/v2-debug-live-20260620-quest-p0p4/` both got client `0x00ab`
  and ended in `porpoise`. The closest v2 retest to the earlier raw push,
  `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/`, reached the
  Quest page, sent p4-only context `41` with live sequence `0x38`, got client
  `0x00ab` on context `41`, and showed `porpoise` within one second. Later
  trace comparison showed that run used a stale p4 sequence: replayed fixture
  resources had already sent p4 sequences `0x39`, `0x3a`, and `0x3b`. v2 now
  observes outbound p4 `0x7b` fixture sequences and makes resource allocation
  honor higher seeds, so omitted debug sequences allocate after the latest
  client-visible p4. The fixed retest in
  `.d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/` is positive:
  v2 sent p4-only context `51`, sequence `0x3c`, payload len `5630`,
  SHA-256 `d333dc45c2c33faa0657e3500b61966dda32f4f0b2cab2f3eb5e838db9887d09`;
  the client sent a normal `0x02be` poll instead of `0x00ab`, stayed
  connected, and the Quest UI advanced to `Nothing Left but the Fall / Talk to
  Zavala` with the visible progression notification. Treat the endpoint as
  live-accepted for this known marker, but still not solved for Black Garden.
  Separately, main
  BAP now has a narrow in-flow generated `0x0388` handler for request
  `038896800180008000004400`: it persists the same progression patch, sends
  the captured p0 companion row, sends the p4 quest bundle, and finishes with
  a generated completion sequence derived from the p4 sequence. The debug
  endpoint can now append the same completion with
  `dispatch_generated_completion:true` and optional `generated_context`; this
  is mechanically tested, but the 2026-06-20 live p0+p4+completion A/B run
  still closed main BAP about `200ms` after dispatch and showed `weasel`.
- `GET /debug/quests` and `POST /debug/quests`: generic persisted quest-step
  debug surface. `GET` lists quest rows currently represented in v2 as
  inventory-like `items` plus `selected_item_references`. `POST` supports
  `action:"add"`, `action:"delete"`, and `action:"next_step"`. Adds can resolve
  known quest `public_hash` values through the active `0x80a5f241` kind table,
  or accept an explicit `wire_id`/`raw_bap_kind` plus optional
  `tail_selector`; `next_step` finds an existing quest by runtime key, selected
  slot, public hash, name, or wire kind, then creates a replacement runtime row
  with `wire_id + 1`. Generic dispatch uses a constructed p4 BAP `0x7b` bundle
  under `0x4000000007bad13f`: optional old `0x0eb6ac38` tombstone, new
  155-byte quest runtime row with compact kind and known/overridden tail
  selector at `0x6b..0x6c`, and a sparse
  `0xeb4b8439/0x200000000ef35ec8` selected-reference slot update. For the
  known June 16 `0x98b9 -> 0x98ba` shape, `next_step` now uses an embedded
  capture-backed p4 template with the real quest runtime row bytes and full
  4368-byte selected-character body. Deletes persistently remove the item row
  and send the runtime tombstone; explicit selected-slot clearing is still
  unproven. The endpoint does not synthesize objective/counter rows except
  where an embedded template already carries the observed state, so it is a
  quest-step row debugger rather than a complete progression simulator.
  Persisted quest rows are also consumed by
  selected-character inventory projection before login: a 2026-06-25 RPCS3
  run with SQLite mutated before boot rewrote runtime key
  `0x60000019d45798ec` from `0x98b9` to `0x98ba`, emitted the initial
  selected-character `0x7b` with quest tail `0x1b6b` plus selected slot `278`,
  and the Quest tab loaded as `Nothing Left but the Fall / The Last Array`.
  The earlier 2026-06-25 live RPCS3 test of generic sparse
  `next_step` for `0x98b9 -> 0x98ba` sent the constructed p4-only context `58`,
  sequence `0x3c`, payload len `453`, received client `0x00ab`, then main BAP
  closed and the client showed `pony`. The capture-backed retest in
  `.d1/runlogs/v2-runtime-quest-update-capturebacked-20260625-150103/` sent
  context `46`, sequence `0x3c`, payload len `4596`; the only byte difference
  from June 16 frame `85521` was the parent sequence, RPCS3 stayed connected,
  and the Quest tab advanced from `6 Talk to Ikora` to `7 The Last Array`.
  Treat only that captured `0x98b9 -> 0x98ba` runtime update as live-accepted;
  other generic `/debug/quests` dispatches still need equivalent templates or
  more schema coverage.
- `POST /debug/rahool_decrypt`: supports the proven
  `rahool_0x0385_engram_to_8149` marker. It persists the decryption state by
  deleting the engram row, granting the decoded `0x8149` item, recording
  `progression_json.rahool_decryption_debug`, and dispatching the embedded p4
  BAP `0x7b` bundle from June 16 frame `78639`. Main BAP also has a narrow
  in-flow generated `0x0385` handler for request
  `0385918071800000003518f33e80`; it applies the same state mutation, sends
  the p4 bundle, then sends generated completion with sequence
  `p4_sequence << 4`.
- `POST /debug/last_destination`: persistent state knob for
  `progression_json.last_destination` / `orbit_background`. For `moon`, v2 now
  consumes that state during the next selected-character inventory projection
  and sends the coherent Moon-unlocked selected-inventory `0x7b` snapshot from
  `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl` frame
  `153`. The 2026-06-20 scalar-only relog stayed on the Earth backdrop, but the
  later Moon-projection relog sent payload len `28184` and rendered the Moon
  orbit backdrop. A 2026-06-25 clean hardware login/select-Titan bootstrap with
  Moon-unlocked state contained no `0x2a/0x2b` Director exchange, but that
  capture likely did not open the Director, so it only rules out an eager
  login/select fetch. Live RPCS3 bisection on 2026-06-26 then pinned the
  Director Moon unlock to the coherent selected-character `0x98c1` /
  `The Dark Beyond` quest-progress pair: a `0x0eb6ac38` runtime row keyed by
  `0x60000019d5b18597` plus the matching `0xeb4b8439` selected-reference slot
  `280`. Mode `moon_selected_98c1` unlocked the active Moon node
  (`OCEAN OF STORMS, MOON` tooltip) while the negative control
  `moon_selected_destrows` projected `0x87e*`, `0x8dbe`, and `0x8dc9` rows/refs
  but left the Moon node locked/absent. Treat standalone Director fixtures,
  scalar `last_destination` writes, and the earlier destination-looking support
  rows as insufficient for map unlocks. The narrow `0x98c1` unlock does not
  repaint the orbit backdrop, so keep backdrop and Director availability as
  separate debug effects. The clean 2026-06-26 post-`The Dark Beyond` hardware
  Director-open capture `captures/ps3/traffic/20260626-112811` contains no
  `0x2a/0x2b` packets at all; its selected-character init instead replaces the
  previous Moon slot `0x98c1` / `The Dark Beyond` with `0x98c3` / `The World's
  Grave` at the same high selected-ref bit (`0xc775`) plus matching runtime key
  `0x60000019d60feaba`. A narrow synthetic v2 projection that rewrote only the
  proven `0x98c1` selected reference into `0x98c3` was a live negative: the
  selected-character init reached the client, but the Moon node remained
  absent. v2 now has a separate full post-Dark-Beyond fixture mode
  `moon_worldsgrave_inventory` / `worlds_grave`, backed by
  `captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl`. A
  2026-06-26 live retry with that full fixture sent selected-character
  `0x007b context=2 payload_len=27500`; the client exposed the Moon destination
  and the Moon detail map showed both `PATROL THE MOON` and a quest/mission LZ.
  Screenshot evidence:
  `captures/rpcs3/destinations/20260626-worldsgrave/moon-lz-confirmed.png`.
  This proves the full captured World's Grave selected-character state, not a
  minimal quest-only row, because the earlier synthetic `0x98c3` row rewrite was
  negative. A follow-up selected-inventory bisection narrowed the additional
  full-Director/LZ requirement to a coherent pair of opaque runtime rows in the
  same selected-character snapshot: selected slot `46` points to runtime key
  `0x60000019d616da15` with `root.3=0x8158` and meta `(1,1,0)`, and selected
  slot `67` points to `0x60000019d616e836` with `root.3=0x8150` and meta
  `(1,3,0)`. Projecting both rows (`moon_worldsgrave_revert_other_add_81xx`)
  restored the full Director/Tower/Moon-LZ state; projecting either `0x8150` or
  `0x8158` alone left the Moon detail map blank of LZ/activity icons, and the
  nearby `0x954e`/`0x9558` pair was also negative. `item_kind_catalog.py` does
  not resolve `0x8150`/`0x8158` to public hashes or investment rows; treat them
  as opaque selected-character destination/progression state until the static
  package/runtime table story is understood. Bisection screenshots are under
  `captures/rpcs3/destinations/20260626-worldsgrave-bisect/`. A 2026-06-26 live
  pre-login `/debug/quests` test then
  proved the same quest/ref model for Venus: adding `A Stranger's Call`
  (`public_hash=0x077b61aa`, active raw kind `0x98dc`, selected slot `280`,
  tail selector `0x1d8b`) to `titan-light8` produced a Venus orbit card and an
  active Venus node on the Solar System Director map. A follow-up Regicide
  quest-only probe (`public_hash=0x3b110443`, active raw kind `0x980e`, selected
  slot `280`) made the quest show correctly in the client but did not unlock any
  additional Director destinations; do not generalize destination availability
  from quest presence alone. Screenshot evidence lives under
  `.d1/runlogs/venus-stranger-call-20260626-094722/`; the Regicide run was
  `.d1/runlogs/regicide-director-20260626/`. A 2026-07-26 combined follow-up
  projected seven late/finale active quest rows before login: Chamber of Night
  (`0x98c5`), Eye of a Gate Lord (`0x98e0`), The Black Garden (`0x98e6`),
  The Wakening (`0x98af`), Queen's Ransom (`0x98d8`, used for the House of
  Wolves/Skolas campaign finale), King's Fall (`0x9864`, used as the Oryx quest
  proxy), and Regicide (`0x980e`). All seven matching runtime keys appeared in
  the selected-character init, but the Director remained exactly Earth+Tower:
  `captures/rpcs3/destinations/20260726-terminal-quest-probe/baseline-director.png`
  versus
  `captures/rpcs3/destinations/20260726-terminal-quest-probe/combined-terminal-steps-director.png`.
  This confirms that arbitrary late/completed-looking quest-step presence is
  not a universal destination-unlock switch. The current model is narrower:
  the client derives availability from specific gate rows plus whatever
  coherent supporting progression rows those gates require. `The Dark Beyond`
  and `A Stranger's Call` are proven gate examples; later rows cannot be
  substituted for them, and full post-Dark-Beyond Moon LZ state additionally
  needs the opaque `0x8150`/`0x8158` pair.
  The Reef is an explicit counterexample to treating the visible active quest
  rows as the persisted map gate. In
  `captures/ps3/traffic/20260730-222358`, the user's annotated unlock moment
  coincides with a Fruit-of-the-Garden progression transition from raw kind
  `0x98e1` (public hash `0x7f355fc4`) to `0x98e2` (public hash
  `0x46a22716`), and the character first entered the Reef about a minute later.
  The next clean login in `captures/ps3/traffic/20260731-002503` persisted a
  Reef-unlocked selected-character snapshot whose visible late quest was
  `0x98e6` / The Black Garden. Four live projections bracket the mechanism:
  the full clean snapshot exposed a selectable Reef; the exact captured
  `0x98e6` row alone and the full captured post-unlock quest block at selected
  slots `278..284` both left the Tower baseline at Earth+Tower; and the clean
  Reef snapshot still exposed and opened the Reef after all seven slots and
  their runtime rows were replaced with the same character's earlier quest
  block. The selected-account `0xb5df2907` child is byte-identical before and
  after (`SHA-256
  4db2ca4c0759bc8a22fd19ecfbed20f75ce6d4b77dcd7800be424c0f7d42f98f`).
  Live bit-level bisection isolates the durable Director gate in the
  selected-character child `0xeb4b8439/0x200000000ef35ec8`. The historically
  named diagnostic entry `57` is actual source slot `62`; it is `011` (`3`) in
  Tower/Moon snapshots and `111` (`7`) in Venus and both Reef-positive
  snapshots. In the 20,416-byte layout it starts at body bit `0x1c18b` (byte
  `0x3831`, MSB-first mask `0x10`). Changing only that bit on the untouched
  Tower snapshot exposed selectable Tower, Venus, and Reef; reverting it on
  the complete 2026-07-31 Reef snapshot removed Venus and Reef while Tower,
  Moon, Mars, Vanguard, quest rows, and all other captured state remained.
  This proves sufficiency and necessity on the tested layout. The 20,338-byte
  Venus/2026-07-30 layout shifts the same packed sequence 78 bytes earlier,
  placing source slot `62` at bit `0x1bf1b` (byte `0x37e3`, mask `0x10`);
  static alignment shows value `7` there too. The historically named
  `reef_20260730_preunlock` fixture is not a negative control: fresh v2 replay
  exposed a selectable Reef. Fruit-of-the-Garden progression may be the retail
  event that updates this field, but timing alone does not prove that write.

  The true source-slot-zero anchors are long-layout bit `0x1c0d1` and
  short-layout bit `0x1be61`. The old code anchors are 15 bits late and begin
  at source slot `5`, so old diagnostic entry `N` maps to source slot `N+5`.
  The selected-character schema reserves exactly `2048` three-bit source slots
  at the corrected anchor, and the active 1.24 unlock-flag map (`0x80a5f249`,
  `ps3_investment_globals_012f_4`) consumes source slots `0..1627`. Values
  after old diagnostic entry `667` are real state: Tower-to-Moon differences
  include `677,682,685,686,696,703,793`, and Tower-to-Reef differences reach
  old entry `1501`.

  Mars is independently controlled by old diagnostic entry `65`, actual
  source slot `70`. In the 20,416-byte layout it begins at body bit `0x1c1a3`
  (byte `0x3834`, MSB-first mask `0x10`); changing only that bit from `3` to
  `7` on Tower produces the Mars reveal and a selectable Meridian Bay, while
  reverting it to `3` removes Mars from the full 2026-07-31 snapshot. Source
  slot `70` maps through public flag `0xc08af40b` to runtime ID `0x00b9`, which
  appears in the active Director compound-expression set. This closes the
  binary Mars path. The older whole-byte `0x3834` banner probe was hitting this
  same gate, not a separate reveal-only field.

  Static node-table joining maps Activity node `0x0110` / `The Dreadnaught`
  simple requirement `0x0ecf` to actual source slot `879`, but the debug mode
  named entry `879` originally changed actual slot `884`. A corrected retry
  changed actual source slot `879` at bit `0x1cb1e` / old diagnostic entry
  `874`; the 23,905-byte projection loaded cleanly but the Director remained
  Earth+Tower. Slot `879` is insufficient by itself. A corrected live retry
  set all known Taken King campaign direct-requirement source slots
  `469,470,871..880` to `7`; its 23,905-byte projection also loaded cleanly
  and left the Director at Earth+Tower. The known direct simple gates are
  therefore insufficient together. The
  old-anchor blanket `2048=7` diagnostic also left source slots `0..4`
  unchanged and overwrote five fields after the real array. Its intro-cinematic
  and Urchin result is invalid rather than a Director verdict.

  `InitializeDirectorNodeModelCont` applies simple requirements and compound
  child expressions before omitting nodes marked `0x8000`. A separate optional
  count-plus-six-short-ID array consulted by `RefreshDirectorMapModel` is not
  the top-level destination list: live PINE reads found it empty for both the
  Earth+Tower baseline and the Mars-visible source-slot-70 run. Crucible nodes
  have no simple requirement rows, so their remaining compound/other
  materialization path is still unresolved. Durable A/B screenshots are in
  `captures/rpcs3/destinations/20260731-reef-unlock/`. The reproducible
  package-table reconstruction method, relative-pointer layouts, and postfix
  opcode decoding are documented in `notes/director-unlock-tables.md`.
- `POST /debug/cutscene_play`: explicit unsupported response for standalone
  packet-triggered cutscenes. The Moon fly-in evidence points to
  Director/activity launch state, and packet-only cutscene-time injection has a
  live negative control.

`titan-light8` replays the May 29 hardware capture where the Titan is level 2,
light level 8, and the first-run cinematics are already marked played. The
checked-in replay uses the known-good May 27 clear BAP preface/login records
plus May 29 encrypted character/inventory traffic, because the raw May 29
`0x1a` session-login response was encrypted under that capture's SignOn token
pair. It is preferred for current RPCS3 runs because selecting the character
should move straight into the post-selection/orbit flow instead of replaying the
two cinematics from the older May 27 baseline.

Do not treat `captures/ps3/traffic/20260604-192525` as a no-peer/solo Tower
baseline. Later pcap review showed sustained UDP to two public `:3074` peers
before and during the selected-account activity stream:
`181.133.193.153:3074` from 19:26:58.775 to 19:27:53.344 and
`174.174.162.133:3074` from 19:27:25.722 to 19:27:53.435. The early
selected-account `0x16` branch and `body0=00000002/00000003` phase in that
capture should be analyzed as peer/world branch behavior unless a later capture
proves otherwise. Use `20260604-192525` as a peerful comparator only.

For no-peer Tower work, prefer `tower-solo-gold`, which currently resolves to
the confirmed no-peer June 8 capture
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`.
Additional confirmed no-peer comparison aliases are
`tower-solo-20260608-231100` and `tower-solo-20260608-231354`. `20260608-231100`
is no-peer evidence, but it partitions the selected-account `0x12` state
response differently from the current hardware branch, so it is not the active
replay base. Do not splice main traffic from one capture with activity traffic
from another for normal verdict runs; use splicing only as a diagnostic with
explicit branch/token rewrite notes.

Hardware run `captures/ps3/traffic/20260609-145012` is the first confirmed
local-server Tower load on a physical PS3. It used the single-capture
`tower-solo-gold` replay base for both main and activity BAP, activity
connection `1`, `-bap-replay-peer-udp-endpoint none`, and
`-bap-replay-activity-state-udp-endpoint none`, plus the
`tower-20260605-flags` compatibility profile and the selected-account
setup-derived rewriters. Treat this as the current hardware milestone and
baseline sanity artifact. The pcap shows Destiny sign-on, content, main BAP,
and activity BAP all going to the local server at `192.168.1.196`; the only
non-local flow is a tiny pre-existing TCP/5223 conversation with
AWS-like address `44.239.193.158`, most likely console/PSN background traffic.

For a temporary "killer demo" inventory proof, the server has an explicit
`-bap-demo-vault-gjallarhorn` flag. In `20260609-145012`, the post-load
postmaster, postmaster, vault interactions were selected-account inner kind
`0x12` requests at contexts `44`, `56`, and `112`. With the default ordinal
`3`, the legacy-named demo flag uses that third activity request only as a
marker, then sends the captured `20260609-154432` weapon deposit p4 update over
the registered main BAP connection. The update contains the real
`b5df2907`/`eb4b8439` vault container deltas for captured weapon runtime key
`0x60000019d4579372`; it no longer synthesizes a standalone Gjallarhorn item
row. If the client sends a real generated `0x0195` transfer request, the server
answers in-flow with the same p4 update followed by the matching `0x0b`
completion. This is intentionally scoped as demo scaffolding: it should prove
the vault UI path from captured bytes before we mutate item/container fields.
On 2026-06-10 hardware testing confirmed this path renders the captured gun in
the vault UI. The visible item was the captured Khvostov 7G-02, not a
synthesized Gjallarhorn.

The demo path now has an item-kind mutation probe. When
`--demo-vault-gjallarhorn` is used through `tools/ps3_custom_server_capture.py`,
the wrapper passes `--demo-vault-item-kind 0x8e0f` by default. That causes
`d1-server` to rewrite the captured weapon compact item-kind value from raw
`0x8e0e` to `0x8e0f` before encryption in both the primary
`0x0eb6ac38/0x60000019d4579372` runtime row and any p4 child-body item
references where the same compact value appears 17 bits before runtime item key
`0x60000019d4579372`. Use `--demo-vault-item-kind 0` to preserve the captured
Khvostov value. A hardware probe that changed only the primary runtime row still
rendered as Khvostov but with missing/corrupt stats, so future item probes
should keep all compact references coherent.

For selected-character inventory probes, `d1-server` also has explicit
character-load item-kind rewrite flags. The server can rewrite the
`0x01f8`-triggered selected-character `0x7b` inventory push by target runtime
item key, expected source compact kind, replacement compact kind, and rewrite
mode. The useful mode is `coherent`, which changes both the
`0x0eb6ac38/<item-key>` runtime row field and any `b5df2907`/`eb4b8439`
bit-packed item references where the compact kind appears 17 bits before the
same runtime key. The 2026-06-11 RPCS3 proof changed equipped primary key
`0x60000019d4484597` from `0x8e17` to Khvostov kind `0x8e0e`; the character
inventory screen then rendered the visible primary slot as `KHVOSTOV 7G-02`
instead of the baseline `MARSHAL-A`, with a full item detail card. Changing only
backpack Khvostov key `0x60000019d4579372` did not affect the visible equipped
slot, which confirms these runtime keys identify separate inventory instances.

Compact item-kind IDs are not public Bungie API hashes and should not be
treated as plug/socket hashes. Khvostov public hash `0x1cba8a98` maps to
investment tag `0x80a5e02f` through index row `0x80a58051`, while the BAP wire
raw kind `0x8e0e` schema-decodes to `0x0e0e` and is what the server must write
into `root.3`. Use the base RPCS3 package set under `USRDIR/packages` for this
mapping; the update package set under `USRDIR/a0000001/packages` has different
rows at some of the same tag IDs. Known Khvostov offsets in the base set:

The current static resolver for item identity is the active investment-manager
kind table, not the older `0x80aaNNNN` correlation. Ghidra/static disassembly
pins this path:

- `0x001cdec4` constructs the `Investment Globals Interface` manager, stores it
  at `0x01897cf0`, and installs vtable `0x013e6478`.
- `0x001ced44` copies that object to active global `0x01897cec`, stores init
  args, and calls vfunc `+8`.
- `0x002a1518` initializes the active root from the interface row. The
  2026-06-25 quest-table pass corrected the compact-kind root selector:
  the resolver uses `0x80a58000`, not adjacent row `0x80a58001`.
- The manager vfunc `+0xb4` (`0x001d0b68`, manually disassembled because
  Ghidra misses the function boundary here) resolves the investment manager
  root, reads `root+0x144`, caches/resolves the materialized body pointer in
  `DAT_01a208b8`, and returns `cache+4`. The extracted
  `0x80a58000/ref=0x8106014c` manager row has `+0x144 = 0x80a5f241`.
  Adjacent row `0x80a58001/ref=0x80801750` has `+0x144 = 0x80a5f178`, but that
  is not the active compact-kind table used by this resolver.
- The manager vfunc `+0x1fc` (`0x001cca50`) calls that accessor, bounds-checks
  the signed kind, and indexes `table + rel + 0x14 + kind*12`. It resolves the
  entry `+8` package tag through the global package table.
- The item constructor `0x00c40688` receives the descriptor halfword, stores it
  at object `+0x24`, stores descriptor `+8` at object `+0`, and resolves it
  through vfunc `+0x1fc`. Caller `0x008219cc` builds that descriptor from the
  decoded inventory/card item data.

Extracted tag `0x80a5f241` is the active 12-byte entry table:

```
u32 public_hash
u32 zero
u32 investment_item_row_tag
```

The file extracted by `tag_meta --extract-dir` has count `0x199d`, relative
offset `0x8`, and entries begin at file offset `0x20`. Entry index `idx` maps
to raw BAP kind `idx | 0x8000`; the schema-decoded value is `idx`.

The live RSP dump of `DAT_01a208b8` is byte-identical to
`ps3_investment_globals_012f_4` tag `0x80a5f241`
(`sha256=e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415`).
The old `0x80a5f178` row in `ps3_investment_globals_012f_5` is a stale
`0x187e` table. Comparing quest wire IDs against that stale row creates the
apparent offset: active `0x80a5f241` already has the quest public hashes and
active package-manager handles at the wire indices. Some active third-word
handles such as `0x80a62e14` are beyond the latest
`ps3_investment_globals_0131_5` entry table, but they are not synthetic:
`ps3_investment_globals_0131_2.pkg`, `_3.pkg`, and `_4.pkg` contain those entry
indices. Static `tag_meta` misses them because tiger-pkg indexes only one
latest package per package id, so inspect lower patch variants before treating
a live handle as absent.

Important entries in the active 1.24/Taken King package set:

- Raw `0x8e0e` / decoded index `0x0e0e`: public hash `0x1cba8a98`, row tag
  `0x80a61be2`, Khvostov 7G-02.
- Public hash `0x4bf4be3f`: decoded index `0x0825`, raw BAP kind `0x8825`,
  row tag `0x80a615f8`, Gjallarhorn.
- Public hash `0x6873ae9c`: decoded index `0x07e1`, raw BAP kind `0x87e1`,
  row tag `0x80a615b4`. This conflicts with the older empirical label that
  `0x8e17` rendered Marshal-A, so treat the `0x8e17` label as a reconciliation
  target, not as the static resolver source.

For server authoring, write the raw 16-bit kind into
`0x0eb6ac38.root.3` and into matching selected-character/container references.
Use `tools/item_kind_catalog.py --kind-table-row <extracted-0x80a5f241-row>` to
resolve public hashes to raw BAP kinds. The older `ps3_globals_0154_0.pkg`
`0x80aaNNNN` rows remain useful correlations for observed compact kinds, but
they are no longer the primary public-hash/name resolver.

- `0x80a58051`: tuple at `0x9434` is
  `1cba8a98 00000000 80a5e02f`.
- `0x80a58060`: public hash at `0x2a60`, list index `0x0a90`.
- `0x80a5e02f`: public hash at `0x20` and packed list index `0a901600` at
  `0x9c`.
- `0x80aa8de6`: candidate globals tag `0x80aa8e0e` at `0x1c8`.

The 2026-06-11 resolver audit added two useful negative results:

- `0x80a58051` tuple index is the same as the ordinal in the
  `0x80801806` investment-item same-reference class. Examples:
  Marshal-A tuple/index `2008`, Gjallarhorn `2075`, and Khvostov `3159`.
  This ordinal is not the BAP compact kind, but Charm/QuickTag evidence shows
  it is still useful as the package-side item index for names and string rows.
- Investment-row offset `0x9c` is a packed pointer into public-list data, not
  the compact kind. Khvostov has `0a901600`, whose high halfword points to
  `0x80a58060` offset `0x2a40`; the public hash appears at `+0x20`.
  Gjallarhorn has the same shape with `04eb2a00` -> `0x13ac`/`0x13cc`.
  Marshal-A does not point directly to its public hash through this same rule,
  which confirms this field is presentation/list data rather than a reliable
  identity resolver. Known Khvostov/Marshal-A investment rows contain neither
  their raw compact kinds nor full `0x80aa....` compact tags in either endian.

Charm's `delta/EOF` branch gives a concrete package-side name resolver model:
`Investment.GetInventoryItemDict()` builds `public_hash -> item_index ->
InventoryItem`, and `GetItemName()`/`GetItemType()` look up the same
`item_index` in the item string map before resolving a `StringIndexReference`.
For the local TTK package set, the ROI hard-coded Charm hashes differ, but the
same schema classes identify the equivalents:

- `0x80a58051`, ref/class `0x80801933`: public/API hash to investment item tag
  table, 3181 entries of `(public_hash, zero, item_definition_tag)`.
- `0x80a5801a`, ref/class `0x808034c7`: item-index-aligned string-row table,
  also 3181 entries. Using the `0x80a58051` indexes gives string rows
  Marshal-A `2008 -> 0x80a5d2d6`, Gjallarhorn `2075 -> 0x80a5ceac`, and
  Khvostov `3159 -> 0x80a5d2cd`.
- The string rows are ref/class `0x80803484`; their name/type/flavor fields
  use localized string hashes plus a bank/container discriminator. QuickTag's
  localized-string scan confirms the target names: Khvostov uses localized
  container `0x80a584fe`, Marshal-A `0x80a584fc`, and Gjallarhorn
  `0x80a58492`.

This means `public/API hash -> package item string-row references` is
statically understood. Rendering those references to English still requires the
localized string bank/container layer that Charm/QuickTag already handles. The
2026-06-12 active table resolver also makes `public/API hash -> raw BAP item
kind` static for the loaded 1.24 package set: look up the public hash in active
kind table `0x80a5f241`, then emit `decoded_index | 0x8000` in
`0x0eb6ac38.root.3`.

Gjallarhorn's current static identity:

- public item hash `0x4bf4be3f` (`1274330687`)
- active kind-table decoded index `0x0825`
- raw BAP item kind `0x8825`
- active table row offset `0x61dc`
- active item row tag `0x80a615f8`
- base `0x80a58051` tuple at `0x6164`: `4bf4be3f 00000000 80a5dbf3`
- base public-index tuple/item index `2075`
- base item string map `0x80a5801a` entry at `0x40f8`: string row
  `0x80a5ceac`
- string row name reference: `index_word=0x008d0000`,
  `string_hash=0x4cf4d660`
- Docker QuickTag `static_item_name` over the base package set renders
  `0x4cf4d660` with `Gjallarhorn` among its localized candidates; the row's
  bank/container discriminator is what selects the exact candidate.
- base investment row `0x80a5dbf3`, ref/class `0x80801806`, size `0x1b6`
- base investment row offset `0x20`: `4bf4be3f`
- base investment row offset `0x9c`: `04eb2a00`
- base investment row offsets `0x100/0x104`: `05000fd3`/`06000fd4`
- base investment row stat tail at `0x150`: `0a=0`, `1b=0x14`, `0b=0x28`,
  `10=0x28`, `0f=0x64`, `11=0x32`, `13=0x64`, `16=0x37`, `14=0x3c`,
  `15=0x32`, `19=0x32`, `1a=0x50`
- in the update package set, public hash `0x4bf4be3f` also appears in older
  comparison row `0x80a60f62`, but the active `0x80a5f241` third word for
  raw `0x8825` is `0x80a615f8`

Do not derive compact kinds from investment tag deltas, the `0x80a58051` tuple
index, the packed `0x9c` public-list field, `0x100/0x104` subtype pairs, or the
`0x150` stat tail. Those hypotheses were useful negative controls, but the
active `0x80a5f241` table is the static resolver.

The 2026-06-11/12 live RPCS3 item-UI table probes were useful evidence, but
their original raw-index interpretation is superseded by static disassembly.
The loaded item-card metadata tables are package-manager-backed rows and
consume normalized small selectors, not raw compact values such as `0x8e0e`.
The current direct dump
`.d1/runlogs/item-kind-probes/live-transform-20260612/table-dump-direct.txt`
should therefore be treated as provisional unless known controls validate in
the same UI state.

Static extraction shows `0x80a58086`/`0x80a58088` are
`ps3_investment_globals_012c_0.pkg` rows with ref/class `0x808034cf`. They
point onward to child rows `0x80a58527`/`0x80a58529`; those child rows are
`0x808008b9` tuning/stat-style rows and contain no public hash, investment tag,
compact raw kind, or `0x80aa....` compact tag. Manager list row `0x80a58003`
contains alternating zero/tag words; the useful selector slots are Khvostov
`0x80a58086` at slot `0x39` and Marshal-A `0x80a58088` at slot `0x3d`.

An earlier detail-card-state/provisional dump observed
`0x80a600f6..0x80a600f8` for Khvostov and `0x80a60111..0x80a60113` for
Marshal-A in an update-package table. Treat those as additional presentation or
detail metadata rows, not as the stable compact-kind-to-investment bridge. Their
payloads also do not contain the known public hashes, investment tags, raw
compact kinds, or `0x80aa....` compact tags. A cache-bypassed package search of
the same update package set found package-side public-definition control rows,
including Khvostov `0x80a61553` (`0x1cba8a98` at offset `0x30`) and Marshal-A
`0x80a60f1e` (`0x6873ae9c` at offset `0x30`). These are useful package-scan
controls, but the active `0x80a5f241` third words are Khvostov `0x80a61be2`,
Marshal-A/public `0x6873ae9c` `0x80a615b4`, and Gjallarhorn `0x80a615f8`.
No direct payload references connect the older package-scan rows to the compact
metadata rows.

A package scan found no direct full-tag bridge from investment row
`0x80a5e02f` to candidate globals row `0x80aa8e0e`; that remains true but is no
longer the resolver path. Current model:
`public hash/name -> 0x80a58051/indexed string rows` is the labeling path,
`public hash -> active 0x80a5f241 entry -> raw BAP kind` is the item identity
wire path, and `raw BAP kind -> item object fields -> small runtime selectors`
is the later client rendering path.
The Bungie public manifest/API side should be treated as label and investment
metadata only. Bungie's manifest documentation describes
`DestinyInventoryItemDefinition.hash` as the public static-definition
identifier, backed by zipped SQLite/JSON definition data; that is the
`0x1cba8a98` ID space for Khvostov, not the `0x8e0e` wire/control field. A
2026-06-11 check of `https://www.bungie.net/d1/Platform/Destiny/Manifest/`
returned `ApiKeyMissingFromRequest`, so fetching a fresh D1 public manifest
requires an API key or an archived manifest dump.
Follow-up co-occurrence scans over the same known package families also checked
little-endian variants of the public hashes, investment tags, and full compact
tags for Khvostov and Marshal-A; those produced `rows=0`, so this is not just a
missed byte-order bridge.
Another targeted scan over packages `0x012e`, `0x012f`, and `0x0154..0x0156`
looked for public/investment IDs, subtype pairs, and an `0x80aa` compact prefix.
It found no Gjallarhorn bridge row. For controls, it found investment rows with
their subtype pairs and only the known Khvostov neighbor row `0x80aa8de6`
containing `0x80aa8e0e`; no public/investment/subtype data co-located with the
compact tag.
Follow-up targeted scans found compact tags in content/static rows such as
`0x80ce1ca6` and `0x80cb82e9`, and public/investment-side IDs in large
destination/activity payloads, but no row that co-locates Khvostov or Marshal-A
public hash/investment tag with `0x80aa8e0e`/`0x80aa8e17`.
A direct package scan of the base RPCS3 package set found one additional
Gjallarhorn public-hash lead: `0x4bf4be3f` appears in
`ps3_globals_0151_0.pkg` row `0x80aa3d57`, ref/class `0x80800659`, alongside
the matching investment-side row `0x80a5804a`. Those two rows are the only
same-reference rows for `0x80800659`; the same Gjallarhorn hash-table entries
point to offset-like values that differ by a fixed `0x8960`
(`0x12140 -> 0x1aaa0`). Khvostov and Marshal-A public hashes do not appear in
that globals row, and neither row contains `0x80aa8e0e`/`0x80aa8e17`, so this
is a relocated/generated public-definition structure, not the generic compact
kind resolver.
Targeted scans of package `0x0154` for Gjallarhorn descriptor/stat constants
(`05000fd3`, `06000fd4`, `0x64`, `0x50`) produced many unrelated type-`0x41`,
asset, and tuning-row hits; raw two-byte values such as `8e0e`/`8e17` are also
too common in large rows to identify compact kinds without a structural table
context. The only useful control co-location in `0x0154` remains the known
neighbor row `0x80aa8de6` containing `0x80aa8e0e`.
A Docker-backed bounded co-occurrence scan over the known relevant package
families `0x012c`, `0x012e`, `0x012f`, and `0x0154` found exactly one
identifier co-location row: `0x80a58051`, containing Khvostov/Marshal-A public
hashes and investment tags. It did not contain either compact tag, and no
compact-tag/public-hash bridge row was found in those families.
Run `python3 tools/item_kind_catalog.py captures/ps3/traffic` to regenerate the
current empirical catalog from tracked decrypted BAP captures. As of the
2026-06-11 scan, tracked captures expose 23 distinct `0x0eb6ac38` runtime item
compact values. All non-sentinel observed values have a matching candidate
`0x80aa0000 | compact_kind` row in `ps3_globals_0154_0.pkg`; `0x0001` appears
as a sentinel and has no matching `0x80aa0001` tag. Known UI-proven weapon
entries are:

- `0x8e0e` -> `0x80aa8e0e` -> `KHVOSTOV 7G-02`; public hash
  `0x1cba8a98`, investment tag `0x80a5e02f`.
- `0x8e17` -> `0x80aa8e17` -> `MARSHAL-A`; public hash `0x6873ae9c`,
  investment tag `0x80a5dbb0`.

Raw disassembly of the item-card path explains what happens after the item
identity has already been selected, but it does not yet explain how to derive
the BAP wire value from a public hash. The code around `0x0046bae8` is
item-card/details work that materializes package descriptors from fields already
present on the item object and then calls generic descriptor/UI helpers. The
separate `0x002a2fcc -> 0x002a3174` path has the same
descriptor-materializer shape before invoking a virtual/helper call. By those
late paths, the BAP raw kind has already been normalized into a small selector
for manager-derived tables. So raw `0x8e0e` is best modeled as the BAP wire
control value; nearby rows such as `0x80aa8e0e` are useful static correlations,
not yet the public-hash resolver.
Static package extraction identifies `0x80a58000` (`investment_globals`,
ref/class `0x8106014c`) as the manager-like row matching the runtime helper
offsets. Confirmed child sources include offset `0x20` -> `0x80a58003`,
`0x48` -> `0x80a58008`, `0x170` -> `0x80a5802e`, `0x188` ->
`0x80a58030`, and `0x190` -> `0x80a58031`; there is also a sibling table source
at `+0x178`. These rows are resolved through the package manager and cached
under `DAT_01ab5150`. Simple searches of their payloads still do not reveal a
direct public/investment to raw compact-kind bridge.

A strict Docker-backed package scan on 2026-06-12 checked 34,963 rows across
`ps3_investment_globals_012c/012e/012f` and `ps3_globals_0151/0154` for a
repeated local byte relationship between known compact kinds
(`0x8e0c..0x8e10`, `0x8e17`) and their public indices, public hashes, or
investment tags. It found `rows=0`. This rules out an obvious static table row
where several known weapons co-locate BAP compact kinds with public/investment
identifiers at a fixed offset. The remaining static target is the client-side
normalization path that turns decoded BAP item data into the small indices
consumed by the manager-derived lookup tables.

A later static pass corrected one runtime-table caveat: the initializer around
`0x00428afc..0x00428b34` treats `DAT_01ab5150` as a lazy object slot and
`DAT_01ab5150+8` as a constructed flag. The old
`tools/dump_item_definition_tables.py` `+8` path is therefore only a
provisional live-memory probe unless known controls validate in the same UI
state. The arithmetic candidate `0x92dc` is also rejected: deriving it from the
runtime metadata-row spacing would imply globals tag `0x80aa92dc`, but that row
is absent from the compact globals family. Runtime RPCS3 probes also reject the
current speculative Gjallarhorn compact-kind candidates:

- `0x9fb7`: coherent rewrite applied, but the primary slot stayed blank/loading
  instead of rendering a Gjallarhorn/rocket weapon.
- `0x9fd3` and `0x9fd4`: descriptor-pair lows from Gjallarhorn's investment
  row; coherent rewrites applied, but both rendered blank/loading primary
  slots.
- `0x8fd3`: corrected raw-form descriptor-pair low for the investment row
  `0x0fd3`; coherent rewrite applied, but the primary slot rendered
  Taroudant Type 0 leg armor with 12 defense.
- `0x8fd4`: corrected raw-form descriptor-pair low for the investment row
  `0x0fd4`; coherent rewrite applied, but the primary slot rendered another
  armor-looking item, not Gjallarhorn.
- `0x92dc`: coherent rewrite applied and rendered a green placeholder-like
  icon, not Gjallarhorn.
- `0x8e5a`: coherent rewrite applied and rendered an armor/helmet-looking icon
  in the primary weapon slot, so it is not a weapon compact kind.
- `0xbd57`: low halfword from the `0x80aa3d57` Gjallarhorn public-hash bridge
  row; coherent rewrite applied, but the primary slot rendered as a corrupted
  placeholder/loading item rather than Gjallarhorn.
- `0x84eb`: weak public-list-index-derived candidate; coherent rewrite applied
  and changed the visible slot/model, but it did not render Gjallarhorn or a
  valid Gjallarhorn item card.

These probes used the same coherent character-item rewrite path that positively
changed Marshal-A `0x8e17` into Khvostov `0x8e0e`, so the negative verdicts are
about the candidate IDs, not the packet field.

A coherent rewrite of the runtime row plus selected-character references
changes the rendered item identity and preserves a normal item card. Partial
rewrites can make the card look corrupted because the runtime row and
selected-character summary disagree.

The older derived alias `tower-solo-20260601` remains useful for no-peer
comparison.
It comes from `captures/ps3/traffic/20260601-195044` and removes the first
peerful Tower attempt to expose a later no-external-UDP branch. Also pass
`-bap-replay-suppress-launch-skipped-promotion` for the solo Tower branch. The
retail capture does not send the post-`0x10` main-connection `0x7b` tail until
after the activity BAP connection has started; without this flag the local
server can send that tail immediately after `0x11`, and the physical PS3 closes
the activity TCP socket before sending `0x06`. The server still has
`-bap-replay-endpoint-launch-tail-delay` as an opt-in experiment for releasing
the deferred main `0x7b` tail by timer, but PS3 custom-server runs should leave
that delay at `0` by default. Hardware runs `20260601-211244` and
`20260601-211448` showed that a fixed `2500ms` release can fire before the
activity stream reaches the matching phase, followed almost immediately by a
main BAP `0xab` status report containing `NO CONNECTION`. The current default
implementation uses a shared BAP replay coordinator across the main and
activity TCP listeners: the main connection registers the deferred `ctx32`-
`ctx35` launch tail after `0x11`, and the activity connection releases it after
the small selected-account `0x0b` row and following `0x02` row in the early
activity `0x08/0x09` stream. In logs, look for
`bap capture replay coordinated endpoint launch tail registered`, then
`reason=activity-selected-account-marker`, followed by sent frames with
`send_reason=activity-selected-account-ordering`. If the activity marker never
arrives, the coordinator falls back to releasing at the later main
`0x02be`/launch-status poll boundary. Hardware run
`captures/ps3/traffic/20260601-212932` proved this coordinator fires at the
intended activity marker, but the client still sends a main `0xab` status
report containing `NO CONNECTION` about `130ms` after contexts `32`-`35` are
replayed. That pcap has no world-UDP attempt in the failure window, so the
current experiment is to bisect or drop those deferred tail frames with
`-bap-replay-endpoint-launch-tail-frame-limit` and
`-bap-replay-endpoint-launch-tail-frame-skip` rather than keep moving the
release timing. Follow-up runs `captures/ps3/traffic/20260601-213956`
(`frame-limit=0`) and `captures/ps3/traffic/20260601-214219`
(`frame-limit=1`) proved that the first deferred tail frame, main `ctx32`, is
sufficient to trigger the early branch. Parsed as `0x7b`, that payload is
parent type `2`, sequence `0x35`, child `token=0xe274e8af`,
`key=0x200000000ef35ec8`, three-byte body `600040`. Run
`captures/ps3/traffic/20260601-215237` then used `frame-skip=1`, replayed
`ctx33`-`ctx35` without `ctx32`, and still produced the same early main `0xab`
`NO CONNECTION` report. Static schema decode and v1.24 Ghidra RE now explain
why this tail is dangerous: `ctx32` flips a compact selected-character/activity
state field at offset `0x0a` to value `1`; `ctx33` updates a broad
selected-character/activity row with selected-account key `0xf1346a31cbca` and
state value `0x1399`; `ctx34`/`ctx35` update broad account/root state fields.
`FUN_0047dc04` applies these rows and then emits internal resource
notifications, so a valid row delta can make the client validate
activity/world connection state immediately. The current model is that
replaying any non-empty launch tail at the local no-peer marker tells the
client a connection/session transition has completed before the matching state
exists, producing `NO CONNECTION`. Dropping all four deferred tail frames
avoids the early failure but still fails later after the main `0x02be` poll,
so the forward-progress path is to keep `frame-limit=0` and debug that later
state mismatch while decoding/generating the launch-tail state instead of
blindly replaying it.

The old `frame-limit=0` June 1 path exposed a selected-account branch mismatch.
Local hardware run `captures/ps3/traffic/20260601-213956` starts its activity
selected-account sequence as `03 11 25 16 15 ...`, while the derived
`tower-solo-20260601` activity corpus starts `03 11 25 15 25 30 ...`. The
unfiltered retail capture's first Tower activity connection
(`captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl`,
`conn1`) also starts `03 11 25 16 15 ...`, proving `0x16` is a valid retail
branch packet rather than a local error by itself. However the local run is
still receiving the derived solo branch's response to the first `0x25`
(`0x01`, `0x02`, and a small `0x05` row), whereas raw retail `conn1` answered
that same branch point with only `0x01`/`0x02` before the client sent `0x16`.
Treat the current later `0x02be`/black-screen failure as a mixed
selected-account branch-state problem: we are combining live `0x16`-branch
client behavior with response rows captured from the no-`0x16` solo branch.
The next useful experiment is branch-consistent activity replay or generated
selected-account rows, not another launch-tail timer or UDP rewrite.

Keep `-bap-replay-peer-udp-endpoint none` for this work so captured player
P2P `0x2b` records stay out of local runs. Verdict runs should use the
scripted YAML flow in
`tools/input_examples/select_titan_launch_tower.yml` and the patched 1.24 EBOOT
boot path, not manual controller input. That flow reliably selects the Titan,
opens the Director, selects the Tower, clicks Launch, and opens the activity
BAP TCP connection.

Do not substitute `-bap-replay-peer-udp-endpoint zero` for `none` in Tower
verdicts. `zero` keeps the captured peer records present with zeroed sockaddrs,
which leaves the client in the peer/NAT branch and prevents the useful activity
BAP handoff. `none` rewrites the subtype-1 peer response into a no-peer shape
and remains the current baseline.

The current blocker is selected-account/activity terminal semantics plus the
post-`0x11` main-tail payload semantics in the no-peer branch. Main/activity
handoff is clean enough to advertise the local activity endpoint, defer
launch-tail records, avoid generic standalone `0x1c` promotion, coordinate
release against the activity selected-account marker, and avoid replaying the
same deferred launch-tail pushes twice.
The best hardware runs so far for this branch are
`captures/ps3/traffic/20260601-223345` and
`captures/ps3/traffic/20260601-225012`, using the derived solo main replay, raw
`20260601-195044` activity connection 1, and
`--endpoint-launch-tail-frame-limit 0`. They progress until after the ship flies
off, do not show a world/activity UDP handshake in the pcap, and fail after the
activity selected-account stream reaches terminal kind `0x0e`. In `223345`,
terminal selector `0x0d` was followed by post-terminal `0x15` and `0x25` that
replay accepted without immediate responses. Replay now treats a prior
successful selected-account `0x25` promotion as enough to generate the compact
post-terminal `0x15` state row in `minimal-*-post15-state` modes. The
`225012` rebuild retest used a fresh server binary, but its second Tower attempt
went directly from terminal `0x0e` to post-terminal `0x25` and close, so it did
not exercise the generated post-terminal `0x15` row. Treat this as stronger
evidence that the missing piece is the semantic selected-account state that
prevents the local branch from collapsing to `0x0e`, not merely a missing
post-terminal `0x15`/`0x25` status. The immediately preceding
`captures/ps3/traffic/20260601-224501` run used a stale
`.d1/bin/d1-server-current`, so it confirms the same terminal boundary but does
not test the newer replay policy. `tools/ps3_custom_server_capture.py` now
auto-builds the default server binary when Go sources are newer and records the
binary mtime in capture metadata.
Promoting live selected-account kind `0x30` as a nonterminal fallback fixed the
earlier immediate broken-pipe boundary. A later minimal-terminal fallback fixed
another replay hole: `minimal` and `terminal-status` modes now answer a live
terminal kind `0x0e` with a synthetic kind-`0x05` status even when the chosen
activity corpus has no captured terminal response burst. That moves May 29
activity connection `3` to terminal `0x0e`, minimal `0x05`, live
post-terminal `0x15`, then activity BAP close. It still does not elicit the
captured no-peer-style follow-up kind `0x23`.

Trying May 29 Tower-launch activity connection 2 as the activity replay source
did not fix the no-peer path: its captured terminal branch has no immediate
server frames after terminal `0x0e`, so the local client deferred terminal
completion and closed activity BAP about `0.13s` later.

The current YAML-driven May 29 activity replay baseline reaches the black Tower
loading screen with repeated "Contacting Destiny Servers" messages, then
disconnects with a character-server error (`weasel` in the latest observed
run). Selected-account fallback is kind-strict by default: a live request only
consumes a future captured response burst when the captured request kind
matches. Diagnostic widening such as live `0x25 -> captured 0x23` and post-
`0x2f` live `0x0f` draining captured `0x15`/`0x2d` continuation rows is opt-in
behind explicit flags. With the strict defaults, the local no-peer selected-
account sequence shares only the `03 11 25` prefix with the nearest May 29
hardware branches, then diverges into `0x0c`/`0x0d` probes and repeated `0x0f`
polling. Treat that as a protocol/semantic boundary, not an input-script
boundary.

A scripted May 29 prelaunch plus May 28 Tower-load tail hybrid retest still
ends in `porpoise`, but the main replay boundary has moved. Using May 28
activity connection `3` as the local activity replay source lets the client
enter the captured post-activity main sequence: `0x00cd`, `0x0068`, `0x12`,
several `0x2a` requests, and `0x10 -> 0x11`. The server now answers the later
post-activity `0x2a subtype=3` as `0x2b` followed by May 28 `0x7b` contexts
`173` through `176`. The activity BAP socket opens and processes selected-
account traffic through kind `0x25`, terminal kind `0x0e`, and post-terminal
kind `0x15`, then closes. Main BAP stays alive briefly and disconnects with
`porpoise`. Treat the remaining Tower blocker as activity/no-peer selected-
account terminal/post-terminal semantics, not input automation or a simple main
replay cursor miss.

The latest replay fixes suppress stale selected-account `0x0b`/`0x01`/`0x02`
fallbacks after a deferred terminal `0x0e` followed by post-terminal `0x15`,
synthesize the minimal terminal `0x05` when no captured terminal burst is
available, and prevent live `0x15`/`0x25` probes from draining mismatched
future bursts that belong to other selected-account request kinds. Together
these make the local branch closer to May 29 no-peer hardware behavior, but
still do not elicit the following live selected-account kind `0x23`; activity
BAP closes after `0x15`, then main BAP times out into the character-server
error.

A follow-up selector-rewrite probe confirmed that the local no-peer `0x30`
request uses body selector `00000000` while the May 29 captured activity
connection `3` used `00000003`. Fallback replay now annotates those response
bursts so send-time selected-account rewriting can substitute the live selector
inside replayed `0x09` frames. The scripted retest still ended in `porpoise`
and still followed `0x30 -> 0x25 -> 0x0e -> 0x15 -> close`, so this was a
replay hygiene fix rather than the Tower-load unblocker.

Targeted post-`0x30` branch replay moved the local activity boundary but did
not load Tower. Current replay can answer live `0x25` after `0x30` with the
captured `0x23` burst, prepend the missed captured `0x0f`/`0x2c` state bursts
before terminal `0x0e`, defer post-terminal `0x15`, and answer post-terminal
`0x25` with a minimal status. The client still closes activity BAP immediately
after that post-terminal status, and main BAP later times out into `porpoise`.
Treat further blind selected-account burst filling as lower value than RE of
the v1.24 selected-account handlers and the no-peer activity completion state.

A follow-up retest now defers that post-terminal `0x25` instead of fabricating
the minimal status. The scripted YAML flow still reaches the black Tower
loading/contacting screen and then ends in `porpoise`: activity BAP defers
post-terminal `0x15`, defers post-terminal `0x25`, closes almost immediately,
and main BAP times out afterward. That rules out the fabricated `0x25` status
as the primary blocker. Keep focusing on generated/RE-backed terminal `0x0e`
and no-peer selected-account completion state rather than adding more blind
post-terminal status rows.

A later control answered the earlier preterminal selected-account `0x0f` polls
with synthetic minimal kind-`0x05` statuses without advancing replay state. The
scripted Tower flow still ended in `porpoise`: the activity stream reached
`0x30`, answered the following `0x25`, answered terminal `0x0e`, answered
post-terminal `0x15`, deferred post-terminal `0x25`, then closed. That rules
out preterminal `0x0f` poll starvation as the main blocker. Treat the current
boundary as semantic no-peer selected-account completion, not input automation
or a missing simple status row.

A follow-up replay fix promoted selected-account kind `0x2f` as another real
continuation boundary. In the latest YAML-driven Tower run, activity
selected-account reached live `0x2f`, replay sent the captured `0x2f` response
burst, and post-`0x2f` `0x25`/`0x0f` traffic received richer captured rows
until that capture segment ran out. The client still sat at black Tower
loading/contacting, then disconnected from BAP and surfaced the character-
server failure. This confirms the immediate `0x2f` replay hole is fixed, but
Tower still needs generated/RE-backed no-peer selected-account continuation
state after the captured post-`0x2f` rows are exhausted. See
`progress_logs/2026-05-30-tower-load.md` for
`.d1/runlogs/server-tower-20260601-force-2f-burst.log` and flow artifacts.

A later provenance-instrumented YAML run kept the activity BAP socket alive past
the 75-second post-launch observation point, but the screen remained black. The
selected-account stream degenerated into repeated live kind-`0x0f` polls; after
capture rows ran low, replay sometimes served captured kind-`0x23` response
bursts to live `0x0f` requests. That is now the concrete Tower boundary:
input automation is working, activity BAP is not immediately dying, but replay
is still substituting incompatible captured selected-account branch rows instead
of generating the no-peer completion state the client expects.

A diagnostic `0x25`/`0x23` alignment mode allowed live `0x25` to consume
captured `0x23` after a promoted `0x2f`, but the scripted Tower run still
stayed black. That fallback is now behind
`-bap-replay-selected-account-allow-25-to-23` and defaults to false. A strict
YAML rerun with May 29 activity connection `3` still stayed black and later
`weasel`ed: the live no-peer selected-account stream shared only the initial
`03 11 25` prefix with the closest hardware branches, then inserted local
`0x0c`/`0x0d` probes and fell into long repeated `0x0f` polling. Retesting May
29 activity connection `2` also did not improve the branch. Do not treat
activity connection switching or broader cross-kind replay substitution as the
likely Tower unblocker.

The post-`0x2f` live `0x0f` continuation drain is also no longer a default
Tower baseline. It is available only through
`-bap-replay-selected-account-allow-post-2f-poll-continuation` for diagnostics.
Leaving it off gives cleaner traces: the client still reaches black Tower
loading and later `weasel`s, but the analyzer no longer reports artificial
progress from live poll requests consuming captured `0x15`/`0x2d` branch rows.

A 2026-06-01 RSP trace moved selected-account tracing to the booted 1.24
client. The plain `.d1/ps3-capture/EBOOT.elf` is stale/older
(`e14e1ced...`, 24,853,536 bytes) and should not be used for current 1.24
selected-account tracing. Use `.d1/ps3-capture/EBOOT.1.24.elf`
(`c0961b92...`, 26,181,096 bytes) or the patched RPCS3 boot ELF derived from
it.

Important caveat: a later static recheck found that the trace labels in
`tools/rpcs3_rsp_probe.py` are too strong. Breakpoints such as `0x0048e998`,
`0x00272cec`, `0x00276300`, and `0x00271494` do capture useful selected-
account register/payload snapshots, but they are not verified clean handler
entries in static disassembly. Treat the older mapping
`0x05 -> 0x00276300` and `0x0b -> 0x00271618` as provisional trace values, not
as confirmed concrete handler entry points. The next RE step is to remap the
surrounding selected-account dispatch with corrected breakpoints before
claiming exact handler semantics.

The pre-milestone Tower conclusion still holds for strict/minimal replay:
minimal selected-account statuses are not enough for Tower load. The
`20260609-145012` hardware success shows that the current replay plus
compatibility profile and setup-derived selected-account rewriters can satisfy
the physical client far enough to enter the Tower. The remaining server work is
to replace those compatibility/replay fallbacks with generated
no-peer-compatible selected-account state rows and narrower field models, not
to add more broad cross-kind replay substitution.

For RPCS3 specifically, the best long-lived protocol 2026-06-11 run is
`.d1/runlogs/rpcs3-tower-20260611-preserved15-status/`. It used the
hardware-working replay profile, `request-spans-zero-identity`, the Tower YAML
remote-pad flow, `-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`,
`-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`,
and the RPCS3-specific
`-bap-replay-activity-selected-account-status-on-preserved-nonstatus-15-polls`
mitigation. The main BAP connection reached
`0x12 -> 0x13 -> 0x2a/0x2b cluster -> 0x10/0x11`, the activity BAP connection
opened on `127.0.0.1:30001`, and the trace stayed on that same activity
connection for several minutes. A scripted remote-pad movement probe changed
the radar/navigation-marker layout, so RPCS3 is accepting in-world controls.
With WCB disabled/stale rendering, the 3D scene remained black, which was a
renderer/content-output issue rather than a protocol failure before Tower entry.

RPCS3 `Video: Write Color Buffers = true` materially improves Destiny rendering
on this machine. With that config enabled, clean run
`.d1/runlogs/rpcs3-tower-20260611-wcb-clean/` showed rendered orbit, Director,
ship launch/fly-in, and a Tower in-world HUD/radar state instead of the prior
fully black 3D scene. The Tower scene was still severely corrupted
(overbright/white framebuffer and partial geometry), and the activity BAP
connection closed by the end of the 45s observation window, so this does not
supersede `.d1/runlogs/rpcs3-tower-20260611-preserved15-status/` as the best
long-lived protocol baseline.

For the orbit/home-screen ship corruption specifically, keep both
`Video: Write Color Buffers = true` and `Video: Read Color Buffers = true`.
The 2026-06-13 RPCS3 graphics pass compared the WCB-only baseline against
WCB+RCB using the same v2 server and orbit flow. WCB-only rendered the orbit
ship as translucent/rainbow-torn geometry, while WCB+RCB rendered the ship as
solid and normally shaded. Representative screenshots are tracked at
`captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-only-corrupt.png`
and
`captures/rpcs3/graphics/20260613-ship-rendering/orbit-wcb-rcb-fixed.png`.
Additional trials did not fix the later launch-fly-in/Tower scene corruption:
RCB plus depth read/write looked like RCB alone, RCB plus framebuffer aliasing
looked like RCB alone, a broad accuracy combo made orbit worse with a
grey/magenta framebuffer band, and CPU blit disrupted the character-select
automation. Treat the remaining post-launch/Tower corruption as a separate RSX
emulation issue; representative post-launch evidence is
`captures/rpcs3/graphics/20260613-ship-rendering/post-launch-wcb-rcb-still-corrupt.png`.

Run `.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/` is the confirmed RPCS3
Tower-entry milestone. It kept WCB enabled, moved the existing
`NPUB31202_NPUB31202` cache aside for a cold rebuild, used the canonical
`tools/input_examples/select_titan_launch_tower.yml` flow, and reached the
Tower with the current hardware-working server profile. The scene still renders
incorrectly, but the user visually confirmed the client was in the Tower. The
live confirmation screenshot is
`.d1/runlogs/rpcs3-tower-20260611-wcb-cleancache/tower-confirmed-live.png`, and
the run had at least `517` decrypted BAP frames at confirmation time. Treat
remaining RPCS3 work as RSX/rendering fidelity plus selected-account stream
stability, not as a Tower-entry protocol blocker.

The first WCB diagnostic run under `.d1/runlogs/rpcs3-tower-20260611-wcb/`
timed out because the standard YAML's orbit `SET DESTINATION` image gate was
based on the previous black-screen renderer. Resuming from that stale/idle main
connection hit a different late `0xab` path and should not be treated as a
Tower protocol verdict. `tools/input_examples/select_titan_launch_tower.yml`
now uses a multi-reference `wait_image` gate for both the older black-screen
prompt and the WCB-rendered prompt; use a fresh run for Tower verdicts.

Structured `0x7b` resource-key identity rewriting is implemented for the RPCS3
zero-identity path. Earlier RPCS3 runs such as
`.d1/runlogs/rpcs3-tower-20260610-zeroid-release15/` and
`.d1/runlogs/rpcs3-tower-20260610-resource-parent-zeroid-clean/` remain useful
history, but the preserved-`0x15` status run above supersedes them as the
baseline.
Plain `request-spans` identity rewriting regresses into early `0x0c`/`0x0d`
probes, and enabling synthetic direct selected-account `0x2f` status regresses
into multiple activity retry connections.

For RPCS3 runs that boot through local HTTPS on port `8443`, the working
patched ELF/cert pairing is
`EBOOT.1.24.signon8443.signedmanifest.elf` with
`.d1/certs/capture-local/signon-wildcard.crt` and
`.d1/certs/capture-local/signon-wildcard.key`. The clean `EBOOT.BIN` rejects
the local certificate, and `EBOOT.1.24.localbootstrap8443.elf` reached TLS but
hit `nightingale` during early configuration/manifest startup in the 2026-06-10
RPCS3 tests.

The activity selected-account non-status `0x06` replay boundary should not be
released directly to a live `0x0f` poll. The current diagnostic option
`-bap-replay-activity-selected-account-release-nonstatus-06-after-polls 1`
arms the captured branch after the poll threshold and releases it only to the
next compatible live `0x06` request. This was validated in
`.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/`; it is a replay
correctness fix, not a new best Tower stability baseline.

The latest RPCS3 confirmation paired that `0x06` gating with
`-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 1`.
Run `.d1/runlogs/rpcs3-tower-20260610-15tolive-plus06/` again reached the
black in-world HUD/radar/ammo/spinner state. Its activity selected-account
stream correctly sent the captured large `0x15` response to a live `0x15`
request, then released the captured `0x06` response burst only to compatible
live `0x06` requests. After roughly another minute RPCS3 opened retry activity
sessions and displayed `baboon`, so this is still not a stable emulator Tower
session. It does narrow the replay rule: do not use
`-bap-replay-activity-selected-account-release-nonstatus-15-after-polls` for
Tower verdict runs, because that can send the large `0x15` response to a live
`0x0f` poll and regresses immediately to `porpoise`.

RPCS3 can still sit on repeated selected-account `0x0f` polls at a preserved
captured non-status `0x15` branch after the large `0x15` and compatible live
`0x06` branches have already been handled. For RPCS3 verdict runs, add
`-bap-replay-activity-selected-account-status-on-preserved-nonstatus-15-polls`.
That answers those late polls with generated minimal `0x05` status frames
without advancing the replay cursor. In
`.d1/runlogs/rpcs3-tower-20260611-preserved15-status/`, this prevented the
previous starvation/retry behavior and kept the activity connection alive while
the client accepted in-world pad input. Do not confuse this with
`-bap-replay-activity-selected-account-release-nonstatus-15-after-polls`, which
is still unsafe for Tower verdict runs because it can release the captured
large `0x15` response to a live poll.

A plain `continuity` control run without the synthetic post-terminal `0x15`
status did not improve this: that run hit a live terminal branch word `0x08`
and reset during the first terminal response write, before any post-terminal
`0x15` was logged. The synthetic `0x15` status is therefore not the primary
blocker; the earlier activity state and terminal branch selection still need to
be understood.

The live no-peer terminal request still differs from the hardware peer-branch
captures. Recent local terminal bodies have ended in small branch words such as
`0x04`, `0x05`, `0x06`, or `0x08` followed by zero peer/session fields and
trailer `ca9e9751`, whereas hardware peer-branch terminals carry nonzero
`0x00248d75 0x86d40000`-style fields and different trailers. The next useful
work is field-level selected-account decode/synthesis around terminal `0x0e`
and the following `0x15`, not more manual input tuning. See
`progress_logs/2026-05-30-tower-load.md` for the latest run history.

The Tower YAML flow is the canonical reproducer for protocol verdicts:
`tools/input_examples/select_titan_launch_tower.yml`. It now records 5s, 25s,
and 45s post-launch screenshots, and it intentionally presses Cross twice after
highlighting the Titan because a single Cross can leave the UI at character
select despite the Titan being selected. A terminal-mode `defer` control run
still ended in `porpoise`: activity selected-account proceeded
`0x30 -> 0x25 -> 0x0e -> 0x15 -> 0x25 -> close`, with main BAP timing out on
keepalives afterward. Treat manual cursor driving as unsuitable for comparing
Tower-load protocol changes.

A 2026-06-01 replay scanner fix corrected one concrete selected-account
alignment bug: after skipping a nonmatching captured `0x0f` response burst, the
fallback scanner was advancing one extra event and skipping the next captured
client request. With that fixed, the YAML-driven Tower run now answers the
second live activity `0x25` with the captured `0x0b`/`0x01`/`0x02` burst. This
is a real alignment improvement, but it does not load Tower; the run still ends
in `porpoise` after the activity socket closes and main BAP collapses through
post-activity `0xab -> 0x2a subtype=3` plus launch-tail `0x7b` records. A
diagnostic run suppressing launch promotion stalled before character select and
should not be treated as a Tower verdict. See
`progress_logs/2026-05-30-tower-load.md` for artifact paths.

A follow-up `continuity-post15-25-status` control answered the live
post-terminal `0x25` with a minimal selected-account `0x05` status. That did
not improve the Tower load: the activity BAP socket still closed almost
immediately, and main BAP timed out into `porpoise`. Treat the post-terminal
`0x25` response as insufficient by itself; the higher-value work remains
decoding/generating the selected-account state rows that make the no-peer
activity terminal semantically complete.

The selected-account `0x30` request selector rewrite is now deliberately
narrow. Hardware May 29 activity connection `3` uses body selector
`00000003`, while local no-peer uses `00000000`; a broad semantic rewrite was
replacing every `00000003` in large replayed response kind-`0x05` state bodies.
The current code only allows that semantic selector rewrite on response kind
`0x12`. A YAML retest with the large `0x05` rewrite disabled still ended in
`porpoise`, so this was replay hygiene rather than the Tower unblocker.

Next server work should replace replayed BAP rows with generated rows one
family at a time, using the capture as ground truth. The first code layer for
that is now `internal/bap/resource.go` for `0x7b` parent/child resources and
`internal/bap/schema_bits.go` for the dense schema bitstreams inside child
bodies; capture replay reserializes parsed `0x7b` frames through those models
instead of writing the raw JSONL payload bytes directly.

May 29 capture differentials added typed understanding for generated request
tokens `0x0193`, `0x01f8`, and `0x01f9`. The server can now parse/log
equip-item requests as `u16 token + u64 runtime item instance key + u8 tail`,
select-character requests as `u16 token + u64 runtime character row key + u8
tail`, and change-character requests as the captured `01 f9 00` teardown form.
Response generation for the affected `0x7b` rows should remain capture-backed
until the `0xeb4b8439`, `0x30d274d2`, and related schema bodies are decoded
further.

Other May 29 generated mutation tokens are cataloged but intentionally left
opaque for generation: `0x0192`, `0x0195`, `0x02bd`, `0x02be`, `0x0385`, and
`0x0388`. They are useful for logging and capture-diff provenance, but their
payloads are not yet stable enough for a stateful server implementation.

## Venus Mission Launch Boundary

The repeatable RPCS3 reproducer for an Ishtar Collective launch is
`tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml`.
It starts at character select and has been live-verified through the Launch
press. It uses repeated full-length Cross presses because unlock cards can
absorb short taps at low emulated frame rates. Its first action persists
`last_destination=venus` through `POST /debug/last_destination`, so it also
handles a fresh `tower-solo-gold` database without a separate curl command.
The Venus projector derives the mission projection from that destination even
though the endpoint reports the explicit projection-mode field as null. The
durable positive screenshot is
`captures/rpcs3/venus/20260731-ishtar-launch-flight-transition.png`.

The target hardware exchange is
`captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`, beginning
at frame `13812`. Its second activity selected-account heartbeat is globally
interleaved with main-session resource messages rather than flattened:

```text
activity selected-account rows 0..2
main resources 1..2, then resource 3
activity selected-account rows 3..5
main resource 4
activity selected-account row 6
```

v2 now preserves those cross-session boundaries and treats the hardware's
first Venus `0x30` refresh-inspirations request as explicitly silent. This
fixes concrete capture-order mismatches, but it is not sufficient to enter the
world.

An earlier Venus note misidentified setup-body field `E0[2:8]` as peer/session
state. It is the console MAC address: hardware contains its console MAC while
RPCS3 supplies zeros. v2 now preserves the live join field instead of copying
the hardware MAC. The actual handoff is carried by session tokens, selected-
account state, and the later activity phases.

The first activity connection now reaches its world handoff. v2 recognizes the
terminal authoritative update by its `130/c2` or live `121/b1` body shape rather
than a run-dependent ordinal. The corresponding captured burst releases the
first 53-byte world incident and marks the handoff in the session registry.

The second activity connection is a distinct world phase, not a retry. Its
hardware join is frame `13939` and returns rows
`04/398, 05/43, 00/1536, 0b/7297, 01/195, 02/5, 05/339`; frame `13960` later
releases `05/6, 0b/117, 01/195, 02/5, 05/29108`. The live client now advances
well beyond setup through membership, authoritative, and kind-`0x06` traffic.
Hardware eventually sends a compact peer-prep request at frame `14094` and
then opens a third activity connection for the mission host.

v2 classifies that third connection separately. The hardware host sends
`377`- and `100`-byte authoritative bodies before membership trailers `3` and
`4`; local RPCS3 instead sends `163`, `10`, and `13` bytes (with a retry
sibling of `171` and `13`) and its first membership trailer is `2`. The current
dispatcher matches the hardware state and authorization fixtures by body
shape, treats local trailer `2` as explicitly silent, and does not advance
mission-host state by ordinal.

The server retains one semantic projection established during this work: it
stores the live client peer record observed on the world socket and substitutes
it for the captured hardware peer in host authorization/membership rows. Run
`resume64` showed that this identity correction alone still did not produce
kind `0x20` or world UDP. Run `resume65` established the trailer/body-shape
split above.

A same-length host family from
`captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl` was also
tested. Its `163/10/13` body lengths match local RPCS3, but its selector/key
material does not. For example, the hardware Tower 13-byte request body is
`00000003a83302393b8b000000` with trailer `30c40560`, while the local Venus
body is `00000000a80200000001000000` with trailer `00a40560`. Bit-level
comparison did recover real request mirrors: the 10-byte tail/trailer appear
at bits `72/120` of the 26-byte membership row and bits `4249/4281` of the
538-byte state row; the 13-byte tail/trailer appear at bits `72/144` of the
1691-byte heartbeat membership row. The retry's 171-byte request folds the
same 55-bit fragment into body bit `1140`. These reconstructions are preserved
as focused helpers/tests in `v2/internal/bap/selected_account_rewrite.go`.

Live request-mirror controls advanced farther than raw same-length replay but
still did not enter the world. `resume69` reached a host heartbeat after the
projected 538-byte state row, accepted a projected 1691-byte membership row,
then immediately sent selected-account kind `0x0e`. Runs `resume70` through
`resume75` tested the captured post-heartbeat completion, a direct Venus
heartbeat family, changed batch boundaries, and both separate and merged
171-byte authority mirrors. Every accepting branch either retried or ended in
the same kind `0x0e`; none sent kind `0x20` or world UDP.

The June 8 solo capture has a native merged-host sequence: client 171-byte
authority plus heartbeat in one TCP batch, followed by
`05/10800, 01/302, 02/5`, then `0b/26, 01/302, 02/5`. RPCS3 waits for the state
wave before sending its heartbeat, so the exact hardware request batch cannot
be reproduced causally. `resume76`/`resume77` tested the full captured response
family; `resume78` split it across the local 171-byte request and later
heartbeat with captured delays. The client accepted all six rows and then sent
kind `0x0e` without refresh `0x30` or world UDP. That active 171-byte mapping
was removed; the merged retry and its following refresh are explicitly silent.

Static EBOOT reconstruction confirms kind `0x0e` is deliberate client logic,
not inferred TCP fallout. Function `0x002743fc` constructs the message through
the `activity_client_send_message` path, serializes it via `0x0027673c`, and
passes kind `0x0e` at `0x002745b0`. Runtime caller capture is still blocked by
the current RPCS3 GDB/RSP stub globally pausing the guest during attachment;
no dynamic source-object claim is recorded.

RPCS3 therefore still remains on the flight/loading sequence and ultimately
returns `baboon`; there is no playable Venus world yet. The next boundary is
the semantic predicate which causes the client to accept host authority and
continue to refresh `0x30`/kind `0x20`, rather than intentionally emitting
kind `0x0e`. More ordinal-only, merely length-compatible, or native-171 replay
is contradicted by the live controls. See
`progress_logs/2026-07-31-venus-mission-load.md` for the run history.

### Venus Native Peer-Prep Boundary (2026-08-06)

The preserved peer-prep snapshot has now been validated through the native
cross-activity authority boundary. Fresh RPCS3 runs do emit the exact hardware
13-byte kind-`0x15` authority on both the primary and world activity sockets.
The following world kind-`0x06` body is not fixed at hardware's 126 bytes;
observed live siblings include 43, 57, 64, 85, and 112 bytes. The reliable
phase discriminator is the world-authority latch plus the first following
world kind-`0x06`, not request length or ordinal.

With `-venus-peer-reservation-sequence`, v2 now publishes the role-correct
hardware families on their matching sockets, rewrites the embedded world
token, and echoes the complete live 60-byte peer record. A completion barrier
can hold the world batch until the primary tail is written. The final
`resume169-ordered-fast-tail` control successfully delivered primary
`0b/1769`, then `01/342,02/5`, then world
`05/47,0b/29,01/195,02/5` 12 ms later. This is a protocol advance over the
snapshot, but not a Venus load.

The local client sends primary kind `0x20`, heartbeat `0x25`, and peer-leave
`0x0e` immediately after the primary tail, before the world batch arrives; it
then sends world `0x20/0x19`. No fourth activity socket or world UDP opens and
the UI returns `porpoise`. The successful local primary head differs from the
hardware row only in the live outer token, embedded live world token, and
non-equal bytes of the exact live peer record; the tail rows differ only by the
live outer token. The remaining target is therefore earlier peer/reservation
state that makes retail wait for the paired world commit and continue with
`0x24/0x15`, not another response-timing, body-length, or raw-fixture mixture.
See `progress_logs/2026-08-06-venus-mission-load-resume.md`.

### Venus Transient World Load (2026-08-10)

The experimental reservation path now crosses the previously missing peer
boundary. After the role-ordered primary/world BAP commits, v2 publishes the
live 60-byte peer record to the UDP listener, initiates the retail-shaped peer
intro/probe sequence, completes the client-side bdDTLS handshake, derives the
live AES/HMAC material from the projected `bdSecurityKey`, and sends the first
two compact `bdConnection` payloads with hardware-relative pacing. The working
crypto candidate is
`shared28/nul-suffix/observed-overwrite/tiger/tiger/hmac-murmur-beblocks-letail-beout`
with the Tiger sequence/tag IV. Duplicate CookieAck packets must not resend the
initial data, and the 48- and 196-byte initial plaintexts need a roughly
`33 ms` gap.

Run `venus-mission-20260810-resume227-nul-paced` visibly entered the Ishtar
Collective Venus world: the Guardian view, radar, reticle, ammo HUD, and the
`Super Charged` tutorial rendered. The durable screenshot is
`captures/rpcs3/venus/20260810-ishtar-venus-world-hud.png` (SHA-256
`f6d812e7ff346346902867d4cfb41b10612419c2a3a1d1206a90031acdb0cd78`).
This is the first demonstrated Venus world load in RPCS3, but it is not yet a
stable or playable session: the activity connection closes and the client
returns `baboon` after about 15 seconds.

The next precise boundary is inside the encrypted `bdConnection` stream.
Hardware sends peer plaintext lengths `48, 196`, receives client `12, 48`, then
sends a distinct 56-byte sequence-3 payload. The current reproducer substitutes
the recovered 48-byte control payload at sequence 3, which is sufficient to
expose the world but produces only one more client control reply. A diagnostic
run that followed this with the unrelated 242-byte local state payload kept
authenticated traffic alive through client sequence 57, but still timed out
and did not improve the visual result, so that artificial loop is not retained.
Recover the hardware 56-byte plaintext and then model the subsequent compact
acknowledgement/replication stream; do not resume raw BAP timing mixtures.

### Activity-Key Projection Reassessment (2026-08-14)

v2 can now replace the captured Ishtar activity key `0x0385bdb2` in outbound
selected-account membership bitstreams with an experimental server-selected
32-bit key via `-activity-key`. The projection scans at bit granularity because
the key occurs at bit offset 1 in ordinary membership rows and at byte
boundaries in later authority rows. It is applied after the live peer/token
projections to both normal and direct sends; omitting the flag preserves the
previous replay unchanged.

The `-activity-key 0x07c2bdb2` run did put that value into five late membership
rows, but it did not change the earlier Director selector, subtype-4 `0x2b`
state, selected-character launch resources, service locator, activity-socket
topology, peer reservation, or bdDTLS corpus. A later clean render let the user
identify the transient scene as Venus. Runtime package opens were also the
Ishtar/Venus package family. The prior conclusion that this proved arbitrary
activity selection is therefore withdrawn: the rewritten field is
activity/membership metadata, but it is not a sufficient content-destination
selector by itself.

The positive evidence from that run is narrower: selected-account membership
state is server-projectable without an activity-selection client patch. It does
not prove that `patrol_plains_com01`, scenario `0x80d00042`, or the `oasis`
slice was selected. Exact arbitrary `activity + slice_set` control remains
unproven and must change the launch selector/resource family coherently, not
only the late membership key. Historical commands and the original mistaken
interpretation remain in
`progress_logs/2026-08-11-patrol-plains-oasis-server-driven.md`; the correction
and Moon comparator are in
`progress_logs/2026-08-14-moon-solo-replay-resume.md`.

### Moon Solo-Authority Launch Comparator (2026-08-14)

Use `captures/ps3/traffic/20260616-172247` as the clean Moon/The Dark Beyond
launch corpus. Its launch window has one main BAP connection, one activity BAP
connection (`conn=1`), and no peer/world UDP. The independent Moon launch in
`captures/ps3/traffic/20260616-161919` has the same TCP-only topology. This is
strong evidence that the captured console is the solo/local activity authority,
not joining another console.

The subtype-4 selector is
`08a4e2dee90d10f4b3a6a406`; its first nested value differs from Tower and
Venus, while its second nested value and response-state family match Venus:

| Launch | selector field 1 | selector field 2 | `0x2b` state | topology |
| --- | --- | --- | --- | --- |
| Tower solo | `0xfbf5a0f90d` | `0xc8cb80f605` | `d3e69c9f` | one activity TCP, no peer UDP |
| Moon/Dark Beyond | `0xa4e2dee90d` | `0xf4b3a6a406` | `465a24eb` | one activity TCP, no peer UDP |
| Venus/Ishtar | `0xcbfc95d50c` | `0xf4b3a6a406` | `465a24eb` | primary + world + mission-host TCP and peer bdDTLS UDP |

This separates two axes that the old generic `worldMissionSelected` flag
collapsed: the subtype-4 selector/resource family chooses the activity content,
while selected-account authority state and peer reservation choose the hosting
topology. Moon is content-flow-adjacent to Venus but authority/topology-adjacent
to solo Tower.

v2 now recognizes the exact Moon selector, replies with Moon frame `246`, and
projects the Moon service locator without enabling the Venus peer/world branch.
The existing `moon_full_companions` resource projection supplies the captured
pre/post-selection and four activity-prep resources. For bring-up,
`-bap-activity external` leaves the default `127.0.0.1:30001` handoff advertised
while a capture-replay listener owns that port and replays Moon `conn=1`. This
hybrid is server-driven and uses the ordinary signed-manifest ELF.

The live RPCS3 result is now positive. Director -> Moon -> The Dark Beyond
opened exactly one local activity TCP connection, emitted no peer/world UDP,
and rendered the Moon fly-in over cratered terrain. The durable proof and its
decrypted live traces are under
`captures/rpcs3/moon/20260814-dark-beyond-local-authority/`. No activity,
selector, slice-set, or destination-force EBOOT patch was used.

Two A/B results explain why the first hybrid replay diverged:

- Default selected-account request-span rewriting copied the captured console
  identity into the local request and caused RPCS3 to emit peer-reservation
  kinds `0x0c/0x0d`, behaving like a joiner despite the capture's solo
  topology. `request-spans-zero-identity` removed those requests and restored
  the local-authority path through kind `0x24` membership acknowledgements.
- With an external activity listener, v2 could not observe the activity-side
  heartbeat that normally publishes Moon's four main-BAP activity-prep
  resources. Scheduling their captured contexts `12..15` from the exact Moon
  Director selection, at +3.1 seconds, restored the missing activity kind
  `0x30`. The live main trace measured the rows at +3.216 seconds; a repeat
  measured +3.128 seconds. The primary activity connection then progressed
  through 67 selected-account requests, including `0x30`, `0x24`, `0x06`,
  `0x12`, and `0x2f`, before the finite captured tail was exhausted.

This demonstrates that Moon world initialization is coordinated across the
main and activity BAP sessions. The selector chooses the content family, the
selected-account identity/authority rows choose local versus peer hosting, and
timed main-BAP resource publication advances the activity state machine. These
are related pieces of one launch, not a wholly different Moon packet protocol
and not a single destination struct. The replay still ends after its bounded
capture and does not yet provide a stable gameplay session; that limitation is
separate from proving the server-driven Moon destination load.

### Mars Exclusion Zone Solo-Authority Load (2026-08-15)

The Exclusion Zone corpus in `captures/ps3/traffic/20260730-222358` is another
single-activity-TCP, local-authority launch. v2 now projects the exact Mars
Director selector, progression catch-up, inventory, post-Director resources,
five activity-prep resources, and the captured Mars service locator. An
external capture replayer serves activity connection `20` with
`request-spans-zero-identity`; no destination-selection EBOOT patch is used.

Live RPCS3 reached the orange Meridian Bay terrain fly-in. The final missing
transition was an activity scheduling variant: retail sends a no-response
selected-account kind `0x30` after the initial 171-byte authority/host-state
exchange, while this live run emitted an extra kind `0x0f` poll at that causal
boundary. Enabling the existing `-bap-replay-selected-account-allow-0f-as-30`
mapping restored the captured sequence and advanced the client from generic
ship flight into Mars. The replay remains finite and returned `weasel` after
the fly-in, so this proves the server-driven destination/world load but not a
stable gameplay session.

RPCS3 can also emit a compact 163-byte first authority announcement instead of
the capture's 171-byte form. The forms differ by an optional eight-byte local
endpoint record. The replay now maps only that exact compact request, when the
next captured exchange is the 171-byte host-state boundary, onto the same
large host-state response burst and advances the capture cursor normally. A
separate late-171 handler covers the observed ordering where a live kind
`0x30` precedes the 171-byte update. Both are server-side replay adaptations;
the client binary remains the ordinary SignOn/signed-manifest compatibility
ELF.

Durable evidence is under
`captures/rpcs3/mars/20260815-exclusion-zone-local-authority/`:

- `exclusion-zone-launch-card.png` shows the exact Meridian Bay, Mars story
  activity selected;
- `mars-flyin.png` shows the ship over the rendered orange Mars terrain;
- `main-bap.jsonl` and `activity-bap.jsonl` preserve the decrypted live
  exchange.
